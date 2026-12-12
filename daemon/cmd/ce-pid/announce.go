package main

// Voice announcement: when a network station ends a DMR call, the hotspot spells its callsign to
// the radio on the same slot (never to the network), from DMRGateway's AMBE+2 clips.

import (
	"log"
	"math/rand"
	"path/filepath"
	"strings"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/ambe"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/dmr"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/notify"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/state"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/voice"
)

// AudioDir holds <lang>.ambe/.indx (installed by bench/deploy.sh from share/dmr-audio).
var AudioDir = filepath.Join(config.ShareDir, "dmr-audio")

type announcer struct {
	a     *app
	proxy *dmrProxy
	clips map[string]*voice.Clips
	busy  chan struct{}
}

func (n *announcer) clipsFor(lang string) *voice.Clips {
	if lang == "" {
		lang = "pt_PT"
	}
	if c, ok := n.clips[lang]; ok {
		return c
	}
	c, err := voice.Load(AudioDir, lang)
	if err != nil {
		log.Printf("announce: %v", err)
		c = nil
	}
	n.clips[lang] = c
	return c
}

// wanted applies the settings to a finished call.
func announceWanted(s config.Settings, c state.Call) bool {
	an := s.Announce
	if !an.Enabled || c.Mode != "DMR" || c.Source == "rf" || c.Data || c.Callsign == "" || c.Result == "rejected" {
		return false
	}
	if strings.EqualFold(strings.SplitN(c.Callsign, "-", 2)[0], s.Callsign) {
		return false
	}
	if an.FavOnly && !notify.IsFavorite(s.Notify, c.Callsign) {
		return false
	}
	min := an.MinSec
	if min <= 0 {
		min = 5
	}
	return c.Duration >= float64(min)
}

func (n *announcer) onEnd(c state.Call) {
	s := n.a.cfg.Get()
	if !announceWanted(s, c) || n.proxy == nil {
		return
	}
	select {
	case n.busy <- struct{}{}: // one announcement at a time; extra ones are dropped
	default:
		return
	}
	defer func() { <-n.busy }()
	clips := n.clipsFor(s.Announce.Lang)
	if clips == nil {
		return
	}
	frames := clips.Spell(c.Callsign, [9]byte(ambe.DMRSilence), 4)
	if len(frames) == 0 {
		return
	}
	slot := c.Slot
	if slot == 0 {
		slot = 2
	}
	dst := uint32(9)
	if c.Group {
		if v, err := parseUint(c.Dst); err == nil {
			dst = v
		}
	}
	tx := newTxStream(dmr.StreamConfig{Slot: int(slot), Src: uint32(s.DMRID), Dst: dst, Group: true,
		ColorCode: uint8(s.ColorCode), StreamID: rand.Uint32(), RepeaterID: uint32(s.DMRID)})
	pkts := append([][]byte(nil), tx.Header()...)
	for i := 0; i < len(frames); i += 3 {
		var b [3][9]byte
		for j := 0; j < 3; j++ {
			if i+j < len(frames) {
				b[j] = frames[i+j]
			} else {
				b[j] = [9]byte(ambe.DMRSilence)
			}
		}
		pkts = append(pkts, tx.Voice(b))
	}
	pkts = append(pkts, tx.Terminator()...)
	time.Sleep(700 * time.Millisecond) // let MMDVM-Host close the call it just heard
	if n.proxy.Play(slot, pkts, 1500*time.Millisecond) {
		log.Printf("announce: %s on TS%d (%d frames)", c.Callsign, slot, len(frames))
	} else {
		log.Printf("announce: %s skipped or cut, the slot was busy", c.Callsign)
	}
}

func parseUint(s string) (uint32, error) {
	var v uint32
	for _, r := range strings.TrimSpace(s) {
		if r < '0' || r > '9' {
			return 0, errNotNumber
		}
		v = v*10 + uint32(r-'0')
	}
	return v, nil
}

type strErr string

func (e strErr) Error() string { return string(e) }

const errNotNumber = strErr("not a number")
