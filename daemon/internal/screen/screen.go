// Package screen draws the hotspot pages on the 128×64 OLED: the idle page (callsign, mode,
// network, frequency, IP, clock) and the call page (who is talking, where, for how long).
package screen

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/oled"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/state"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/system"
)

type Screen struct {
	Store    *state.Store
	Config   *config.Store
	Status   func() string          // short network status, e.g. "BM 7242 ok"
	TGName   func(tg string) string // talkgroup name for the call page, may be nil
	dev      *oled.Dev
	lastCall *state.Call
	lastSeen time.Time
}

func mhz(hz int) string { return fmt.Sprintf("%.3f", float64(hz)/1e6) }

func dstText(c state.Call) string {
	if c.Mode == "DMR" {
		if c.Group {
			return "TG " + c.Dst
		}
		return "PC " + c.Dst
	}
	return c.Dst
}

func (s *Screen) drawIdle(d *oled.Dev, cfg config.Settings, snap state.Snapshot) {
	d.Clear()
	d.Center(0, cfg.Callsign, 2)
	mode := snap.Mode
	if mode == "" || mode == "unknown" {
		mode = "start"
	}
	d.Text(0, 18, strings.ToUpper(mode), 1, false)
	st := ""
	if s.Status != nil {
		st = s.Status()
	}
	d.Text(oled.W-oled.TextWidth(st, 1), 18, st, 1, false)
	d.Text(0, 28, mhz(cfg.TXFreq)+" CC"+fmt.Sprint(cfg.ColorCode), 1, false)
	ip := "no network"
	if ips := system.LocalIPs(); len(ips) > 0 {
		ip = ips[0]
	}
	d.Text(0, 38, ip, 1, false)
	if s.lastCall != nil && time.Since(s.lastSeen) < 30*time.Minute {
		c := s.lastCall
		d.Text(0, 48, "last "+c.Callsign+" "+dstText(*c), 1, false)
	}
	now := time.Now().Format("15:04")
	d.Fill(0, 56, oled.W, 8, false)
	d.Text(oled.W-oled.TextWidth(now, 1), 56, now, 1, false)
	d.Text(0, 56, fmt.Sprintf("%d today", snap.Today.Calls), 1, false)
}

func (s *Screen) drawCall(d *oled.Dev, c state.Call) {
	d.Clear()
	src := "NET"
	if c.Source == "rf" {
		src = "RF"
	}
	head := c.Mode
	if c.Slot > 0 {
		head += fmt.Sprintf(" TS%d", c.Slot)
	}
	d.Fill(0, 0, oled.W, 9, true)
	d.Text(1, 1, head, 1, true)
	d.Text(oled.W-oled.TextWidth(src, 1)-1, 1, src, 1, true)
	scale := 3
	if oled.TextWidth(c.Callsign, 3) > oled.W {
		scale = 2
	}
	d.Center(12, c.Callsign, scale)
	y := 12 + 8*scale + 2
	cut := func(v string) string {
		if len(v) > 21 {
			return v[:21]
		}
		return v
	}
	where := c.City
	if c.State != "" && where != "" {
		where += ", " + c.State
	}
	if where == "" {
		where = c.Country
	}
	if c.Name != "" {
		d.Center(y, cut(c.Name), 1)
		y += 9
	}
	if where != "" && y <= 47 {
		d.Center(y, cut(where), 1)
	}
	dst := dstText(c)
	if s.TGName != nil && c.Mode == "DMR" && c.Group {
		if n := s.TGName(c.Dst); n != "" {
			dst += " " + n
		}
	}
	info0 := fmt.Sprintf("%.0fs", c.Duration)
	if max := (oled.W - oled.TextWidth(info0, 1) - 4) / 6; len(dst) > max && max > 3 {
		dst = dst[:max]
	}
	d.Text(0, 56, dst, 1, false)
	info := fmt.Sprintf("%.0fs", c.Duration)
	if c.BER > 0 {
		info = fmt.Sprintf("%.1f%% %s", c.BER, info)
	}
	if c.Data {
		info = "SMS/data"
	}
	d.Text(oled.W-oled.TextWidth(info, 1), 56, info, 1, false)
}

// Run redraws twice a second until stop closes. Without a display it returns at once.
func (s *Screen) Run(stop <-chan struct{}) {
	cfg := s.Config.Get()
	if cfg.Display.Type == "" || cfg.Display.Type == "none" {
		return
	}
	d, err := oled.Open(cfg.Display.Bus, cfg.Display.Address, cfg.Display.Type, cfg.Display.Rotate, cfg.Display.Bright)
	if err != nil {
		log.Printf("display: %v (running without it)", err)
		return
	}
	s.dev = d
	defer d.Close()
	Splash(d)
	d.Flush()
	time.Sleep(2500 * time.Millisecond)
	t := time.NewTicker(500 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
		}
		cfg = s.Config.Get()
		snap := s.Store.Snapshot(1)
		if len(snap.Heard) > 0 {
			h := snap.Heard[0]
			s.lastCall = &h
			s.lastSeen = h.End
		}
		if len(snap.Active) > 0 {
			s.drawCall(d, snap.Active[0])
		} else {
			s.drawIdle(d, cfg, snap)
		}
		if err := d.Flush(); err != nil {
			log.Printf("display: %v", err)
		}
	}
}

// Splash is the boot page: the QRV name, big.
func Splash(d *oled.Dev) {
	d.Clear()
	d.Center(6, "QRV", 4)
	d.Center(42, "hotspot", 1)
	d.Center(54, "na escuta / on air", 1)
}

// Exported for previews.
func (s *Screen) DrawIdle(d *oled.Dev, cfg config.Settings, snap state.Snapshot) {
	s.drawIdle(d, cfg, snap)
}
func (s *Screen) DrawCall(d *oled.Dev, c state.Call) { s.drawCall(d, c) }
