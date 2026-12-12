// Package oled drives a 128×64 SSD1306 or SH1106 over Linux I2C (/dev/i2c-N) with a small
// framebuffer and text drawing. No external libraries.
package oled

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"syscall"
	"unicode"
)

const (
	W        = 128
	H        = 64
	i2cSlave = 0x0703
)

type Dev struct {
	f      *os.File
	sh1106 bool
	fb     [W * H / 8]byte
	last   [W * H / 8]byte
	sent   bool
}

func Open(bus, addr int, kind string, rotate bool, contrast int) (*Dev, error) {
	f, err := os.OpenFile(fmt.Sprintf("/dev/i2c-%d", bus), os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), i2cSlave, uintptr(addr)); e != 0 {
		f.Close()
		return nil, e
	}
	d := &Dev{f: f, sh1106: kind == "sh1106"}
	seg, com := byte(0xA0), byte(0xC0)
	if rotate {
		seg, com = 0xA1, 0xC8
	}
	if contrast < 1 || contrast > 255 {
		contrast = 128
	}
	init := []byte{0xAE, 0xD5, 0x80, 0xA8, 0x3F, 0xD3, 0x00, 0x40, 0x8D, 0x14, 0x20, 0x02,
		seg, com, 0xDA, 0x12, 0x81, byte(contrast), 0xD9, 0xF1, 0xDB, 0x40, 0xA4, 0xA6, 0xAF}
	if err := d.cmd(init...); err != nil {
		f.Close()
		return nil, err
	}
	return d, nil
}

func (d *Dev) cmd(c ...byte) error {
	if d.f == nil {
		return nil
	}
	_, err := d.f.Write(append([]byte{0x00}, c...))
	return err
}

func (d *Dev) Close() {
	if d.f == nil {
		return
	}
	d.cmd(0xAE)
	d.f.Close()
}

func (d *Dev) Clear() { d.fb = [W * H / 8]byte{} }

func (d *Dev) Pixel(x, y int, on bool) {
	if x < 0 || x >= W || y < 0 || y >= H {
		return
	}
	i := x + (y/8)*W
	if on {
		d.fb[i] |= 1 << (y % 8)
	} else {
		d.fb[i] &^= 1 << (y % 8)
	}
}

func (d *Dev) Fill(x, y, w, h int, on bool) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			d.Pixel(xx, yy, on)
		}
	}
}

// fold turns accented letters into plain ASCII so names show on the 5×7 font.
func fold(s string) string {
	repl := strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "ê", "e",
		"è", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ú", "u", "ü", "u", "ç", "c",
		"ñ", "n", "Á", "A", "À", "A", "Â", "A", "Ã", "A", "É", "E", "Ê", "E", "Í", "I", "Ó", "O",
		"Ô", "O", "Õ", "O", "Ú", "U", "Ç", "C", "Ñ", "N", "°", "o")
	s = repl.Replace(s)
	var b strings.Builder
	for _, r := range s {
		if r < 0x20 || r > 0x7e || !unicode.IsPrint(r) {
			r = '?'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Text draws at pixel (x,y) with integer scale; inverse draws dark on light. Returns the end x.
func (d *Dev) Text(x, y int, s string, scale int, inverse bool) int {
	if scale < 1 {
		scale = 1
	}
	for _, r := range fold(s) {
		g := font5x7[r-0x20]
		for cx := 0; cx < 6; cx++ {
			var col byte
			if cx < 5 {
				col = g[cx]
			}
			for cy := 0; cy < 8; cy++ {
				on := col&(1<<cy) != 0
				if inverse {
					on = !on
				}
				for sx := 0; sx < scale; sx++ {
					for sy := 0; sy < scale; sy++ {
						d.Pixel(x+cx*scale+sx, y+cy*scale+sy, on)
					}
				}
			}
		}
		x += 6 * scale
	}
	return x
}

func TextWidth(s string, scale int) int { return len(fold(s)) * 6 * scale }

// Center draws text centred horizontally.
func (d *Dev) Center(y int, s string, scale int) {
	d.Text((W-TextWidth(s, scale))/2, y, s, scale, false)
}

// Flush sends the framebuffer, skipping pages that did not change.
func (d *Dev) Flush() error {
	if d.f == nil {
		return nil
	}
	for p := 0; p < H/8; p++ {
		row := d.fb[p*W : (p+1)*W]
		if d.sent && string(row) == string(d.last[p*W:(p+1)*W]) {
			continue
		}
		col := 0
		if d.sh1106 {
			col = 2
		}
		if err := d.cmd(0xB0|byte(p), byte(col&0x0f), 0x10|byte(col>>4)); err != nil {
			return err
		}
		for off := 0; off < W; off += 32 {
			if _, err := d.f.Write(append([]byte{0x40}, row[off:off+32]...)); err != nil {
				return err
			}
		}
	}
	d.last = d.fb
	d.sent = true
	return nil
}

// Virtual returns a display with no hardware, used for previews and tests.
func Virtual() *Dev { return &Dev{} }

// PNG renders the framebuffer as a blue-on-black PNG (scale× bigger) for previews.
func (d *Dev) PNG(scale int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, W*scale, H*scale))
	for y := 0; y < H*scale; y++ {
		for x := 0; x < W*scale; x++ {
			px, py := x/scale, y/scale
			c := color.RGBA{8, 10, 14, 255}
			if d.fb[px+(py/8)*W]&(1<<(py%8)) != 0 {
				c = color.RGBA{120, 200, 255, 255}
			}
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}
