// oled-preview writes PNGs of the OLED pages with sample data, for docs and review.
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/oled"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/screen"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/state"
)

func main() {
	out := "."
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	d := oled.Virtual()
	screen.Splash(d)
	os.WriteFile(out+"/oled-splash.png", d.PNG(4), 0o644)

	cfg := config.Defaults()
	cfg.Callsign, cfg.TXFreq, cfg.RXFreq, cfg.ColorCode = "PU2TQF", 433065000, 433065000, 1
	s := &screen.Screen{Status: func() string { return "BR 7242" }}
	snap := state.Snapshot{Mode: "DMR"}
	snap.Today.Calls = 37
	d.Clear()
	s.DrawIdle(d, cfg, snap)
	os.WriteFile(out+"/oled-idle.png", d.PNG(4), 0o644)

	c := state.Call{Mode: "DMR", Slot: 2, Source: "network", Callsign: "PD2EMC", Name: "Einstein",
		Country: "Netherlands", Dst: "91", Group: true, Duration: 12, Start: time.Now()}
	d.Clear()
	s.DrawCall(d, c)
	os.WriteFile(out+"/oled-call-net.png", d.PNG(4), 0o644)
	c = state.Call{Mode: "DMR", Slot: 2, Source: "rf", Callsign: "PU2TQF", Name: "Fernando", Country: "Brazil",
		Dst: "7242", Group: true, Duration: 4, BER: 0.4}
	d.Clear()
	s.DrawCall(d, c)
	os.WriteFile(out+"/oled-call-rf.png", d.PNG(4), 0o644)

	// sheet with all four
	names := []string{"oled-splash", "oled-idle", "oled-call-net", "oled-call-rf"}
	g, w, h := 16, oled.W*4, oled.H*4
	sheet := image.NewRGBA(image.Rect(0, 0, 2*w+3*g, 2*h+3*g))
	draw.Draw(sheet, sheet.Bounds(), &image.Uniform{color.RGBA{40, 44, 52, 255}}, image.Point{}, draw.Src)
	for i, n := range names {
		b, _ := os.ReadFile(out + "/" + n + ".png")
		im, _ := png.Decode(bytes.NewReader(b))
		x, y := g+(i%2)*(w+g), g+(i/2)*(h+g)
		draw.Draw(sheet, image.Rect(x, y, x+w, y+h), im, image.Point{}, draw.Src)
	}
	f, _ := os.Create(out + "/oled-telas.png")
	png.Encode(f, sheet)
	f.Close()
}
