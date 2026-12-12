package main

// The codeplug: a list of named channels, each one a mode and a target (talkgroup, reflector,
// room). Recalling a channel is one link command, no restart, unlike a memory (profile), which
// swaps the whole configuration. The front panel steps through it in MEM mode, and it imports
// and exports as CSV.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type channel struct {
	Name   string `json:"name"`
	Mode   string `json:"mode"`   // DMR | XLX | D-Star | YSF | P25 | NXDN
	Target string `json:"target"` // TG number, "DCS001 C", "Brazil", "00002", "493 E"
}

var cpModes = map[string]bool{"DMR": true, "XLX": true, "D-Star": true, "YSF": true, "P25": true, "NXDN": true, "M17": true}

func (a *app) codeplugPath() string { return filepath.Join(a.dataDir, "codeplug.json") }

func (a *app) codeplug() []channel {
	var cp []channel
	if b, err := os.ReadFile(a.codeplugPath()); err == nil && json.Unmarshal(b, &cp) == nil {
		return cp
	}
	return a.defaultCodeplug()
}

// defaultCodeplug starts from what the hotspot is linked to now plus a few well known channels.
func (a *app) defaultCodeplug() []channel {
	s := a.cfg.Get()
	cp := []channel{}
	add := func(name, mode, target string) {
		target = strings.TrimSpace(target)
		if target == "" {
			return
		}
		for _, c := range cp {
			if c.Mode == mode && strings.EqualFold(c.Target, target) {
				return
			}
		}
		cp = append(cp, channel{name, mode, target})
	}
	if s.DMR {
		add("BRASIL", "DMR", "724")
		add("WORLD", "DMR", "91")
		add("PARROT", "DMR", "9990")
	}
	if s.XLX.Enabled && s.XLX.Startup > 0 {
		add(fmt.Sprintf("XLX%d", s.XLX.Startup), "XLX", fmt.Sprintf("%d %s", s.XLX.Startup, s.XLX.Module))
	}
	if m := s.Modes.YSF; m.Enabled {
		add(strings.ToUpper(m.Startup), "YSF", m.Startup)
		if s.CrossMode.Enabled {
			add("YSF2DMR", "YSF", "00002")
		}
	}
	if m := s.Modes.DStar; m.Enabled {
		add(strings.ToUpper(m.Reflector), "D-Star", m.Reflector)
	}
	if m := s.Modes.P25; m.Enabled {
		for _, tg := range strings.FieldsFunc(m.Static, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
			add("P25 "+tg, "P25", tg)
		}
	}
	if m := s.Modes.M17; m.Enabled && m.Reflector != "" {
		add(strings.ToUpper(m.Reflector), "M17", strings.ToUpper(m.Reflector))
	}
	if m := s.Modes.NXDN; m.Enabled {
		for _, tg := range strings.FieldsFunc(m.Static, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
			add("NXDN "+tg, "NXDN", tg)
		}
	}
	return cp
}

func validCodeplug(cp []channel) ([]channel, error) {
	if len(cp) > 250 {
		return nil, fmt.Errorf("at most 250 channels")
	}
	out := make([]channel, 0, len(cp))
	for i, c := range cp {
		c.Name, c.Target = strings.TrimSpace(c.Name), strings.TrimSpace(c.Target)
		if !cpModes[c.Mode] {
			return nil, fmt.Errorf("channel %d: mode %q", i+1, c.Mode)
		}
		if c.Target == "" || len(c.Target) > 40 || len(c.Name) > 24 {
			return nil, fmt.Errorf("channel %d: target 1-40 chars, name up to 24", i+1)
		}
		if c.Mode == "DMR" || c.Mode == "P25" || c.Mode == "NXDN" {
			if _, err := strconv.Atoi(c.Target); err != nil {
				return nil, fmt.Errorf("channel %d: talkgroup must be a number", i+1)
			}
		}
		if c.Name == "" {
			c.Name = c.Target
		}
		out = append(out, c)
	}
	return out, nil
}

func (a *app) codeplugRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/codeplug", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, a.codeplug()) })
	mux.HandleFunc("POST /api/codeplug", a.admin(func(w http.ResponseWriter, r *http.Request) {
		var cp []channel
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&cp); err != nil {
			http.Error(w, "bad json: "+err.Error(), 400)
			return
		}
		cp, err := validCodeplug(cp)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		b, _ := json.MarshalIndent(cp, "", " ")
		if err := os.WriteFile(a.codeplugPath(), b, 0o644); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]any{"ok": true, "channels": len(cp)})
	}))
}
