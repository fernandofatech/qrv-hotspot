// Package state turns the MMDVM-Host JSON events (MQTT topic <name>/json) into what the screen
// and the web app show: the current call per mode/slot, last heard, today's numbers and history.
package state

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Call is one transmission heard by the hotspot, from the radio (rf) or the network.
type Call struct {
	Mode     string    `json:"mode"`
	Slot     int       `json:"slot,omitempty"`
	Source   string    `json:"source"` // rf | network
	SrcID    string    `json:"src_id"`
	Callsign string    `json:"callsign"`
	Name     string    `json:"name,omitempty"`
	Country  string    `json:"country,omitempty"`
	City     string    `json:"city,omitempty"`
	State    string    `json:"state,omitempty"`
	Alias    string    `json:"alias,omitempty"` // DMR talker alias
	Dst      string    `json:"dst"`
	Group    bool      `json:"group"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end,omitempty"`
	Duration float64   `json:"duration"`
	BER      float64   `json:"ber"`
	Loss     float64   `json:"loss"`
	RSSI     float64   `json:"rssi,omitempty"`
	Data     bool      `json:"data,omitempty"`
	Active   bool      `json:"active"`
	Result   string    `json:"result,omitempty"` // end | lost | timeout | rejected
}

type Today struct {
	Date     string  `json:"date"`
	Calls    int     `json:"calls"`
	RFCalls  int     `json:"rf_calls"`
	Airtime  float64 `json:"airtime_s"`
	Longest  *Call   `json:"longest,omitempty"`
	TopDst   []Count `json:"top_dst"`
	Stations int     `json:"stations"`
	dst      map[string]int
	stations map[string]bool
}

type Count struct {
	Key string `json:"key"`
	N   int    `json:"n"`
}

// Lookup resolves an id or callsign to callsign, first name, city, state and country. May be nil.
type Lookup func(id string) (call, name, city, region, country string)

type Store struct {
	mu        sync.RWMutex
	Mode      string           `json:"mode"`
	ModemOK   bool             `json:"modem_ok"`
	Active    map[string]*Call `json:"-"`
	Heard     []Call           `json:"-"`
	today     Today
	dir       string
	lookup    Lookup
	listeners map[chan []byte]bool
	LastEvent time.Time
	// OnStart and OnEnd see every voice call (kerchunks excluded from OnEnd). They run in their own
	// goroutine, so they may block (Telegram, BrandMeister API).
	OnStart, OnEnd func(Call)
	// Ignore hides calls the hotspot made itself (voice announcements) from history and hooks.
	Ignore func(Call) bool
}

const heardMax = 200

func New(dir string, lookup Lookup) *Store {
	// The modem is assumed fine: MMDVM-Host announces it only when it starts, and a restart of
	// ce-pid alone must not show it as down. Mode "error" is what marks it bad.
	s := &Store{Mode: "unknown", ModemOK: true, Active: map[string]*Call{}, dir: dir, lookup: lookup,
		listeners: map[chan []byte]bool{}}
	s.resetToday(time.Now())
	if dir != "" {
		os.MkdirAll(dir, 0o755)
		s.loadDay(time.Now())
	}
	return s
}

func (s *Store) resetToday(t time.Time) {
	s.today = Today{Date: t.Format("2006-01-02"), dst: map[string]int{}, stations: map[string]bool{}}
}

func str(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case nil:
		return ""
	}
	return fmt.Sprint(v)
}

func num(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	}
	return 0
}

// Handle takes one JSON message from MMDVM-Host.
func (s *Store) Handle(payload []byte) {
	var msg map[string]map[string]any
	if json.Unmarshal(payload, &msg) != nil {
		return
	}
	s.mu.Lock()
	s.LastEvent = time.Now()
	changed := false
	for cat, ev := range msg {
		switch cat {
		case "MMDVM":
			if m := str(ev["mode"]); m != "" {
				s.Mode = m
				s.ModemOK = m != "error"
				changed = true
				// MMDVM-Host goes idle only after the end of every call (hang time), and is idle
				// right after a restart: anything still open lost its end message.
				if m == "idle" || m == "lockout" || m == "error" {
					s.closeAll("lost", "")
				} else {
					s.closeAll("lost", m)
				}
			}
		case "Modem":
			s.ModemOK = true
			changed = true
		case "RSSI", "BER":
			key := keyOf(str(ev["mode"]), int(num(ev["slot"])))
			if c := s.Active[key]; c != nil {
				if cat == "RSSI" {
					c.RSSI = num(ev["value"])
				} else {
					c.BER = num(ev["value"])
				}
				changed = true
			}
		case "Text": // DMR talker alias, D-Star/YSF slow data text
			key := keyOf(str(ev["mode"]), int(num(ev["slot"])))
			if c := s.Active[key]; c != nil {
				if v := strings.TrimSpace(str(ev["value"])); v != "" {
					c.Alias = v
					changed = true
				}
			}
		case "POCSAG":
			changed = s.pageEvent(ev) || changed
		case "D-Star", "DMR", "YSF", "P25", "NXDN", "M17", "FM":
			changed = s.voiceEvent(cat, ev) || changed
		}
	}
	s.mu.Unlock()
	if changed {
		s.broadcast()
	}
}

// pageEvent records a POCSAG/DAPNET page as a short entry in the heard list.
func (s *Store) pageEvent(ev map[string]any) bool {
	now := time.Now()
	c := Call{Mode: "POCSAG", Source: "network", Start: now, End: now, Data: true,
		SrcID: str(ev["ric"]), Callsign: "RIC " + str(ev["ric"]), Name: str(ev["message"]), Dst: "page", Result: "end"}
	s.finish(c)
	return true
}

// closeAll ends the open calls whose mode is not keep (all when keep is empty).
func (s *Store) closeAll(result, keep string) {
	now := time.Now()
	for k, c := range s.Active {
		if keep != "" && c.Mode == keep {
			continue
		}
		delete(s.Active, k)
		c.Active, c.End, c.Result = false, now, result
		c.Duration = now.Sub(c.Start).Seconds()
		s.finish(*c)
	}
}

// Sweep closes calls open for longer than max (an end message lost while MMDVM-Host was busy).
func (s *Store) Sweep(max time.Duration) {
	s.mu.Lock()
	changed := false
	now := time.Now()
	for k, c := range s.Active {
		if now.Sub(c.Start) > max {
			delete(s.Active, k)
			c.Active, c.End, c.Result = false, now, "timeout"
			c.Duration = now.Sub(c.Start).Seconds()
			s.finish(*c)
			changed = true
		}
	}
	s.mu.Unlock()
	if changed {
		s.broadcast()
	}
}

func keyOf(mode string, slot int) string { return fmt.Sprintf("%s/%d", mode, slot) }

func (s *Store) voiceEvent(cat string, ev map[string]any) bool {
	slot := int(num(ev["slot"]))
	key := keyOf(cat, slot)
	action := str(ev["action"])
	now := time.Now()
	switch action {
	case "start", "late_entry":
		c := &Call{Mode: cat, Slot: slot, Source: str(ev["source"]), Start: now, Active: true,
			Group: str(ev["group"]) != "no", Data: str(ev["mode"]) == "data"}
		// DMR/P25/NXDN use numeric ids; D-Star and YSF use callsigns (schema of MMDVM-Host).
		c.SrcID = strings.TrimSpace(first(str(ev["src_id"]), str(ev["src_callsign"]), str(ev["source_cs"]), str(ev["source_callsign"])))
		c.Dst = strings.TrimSpace(first(str(ev["dst_id"]), str(ev["reflector"]), str(ev["dst_callsign"]), str(ev["destination_cs"])))
		if dg := str(ev["dg-id"]); cat == "YSF" && dg != "" && c.Dst == "" {
			c.Dst = "DG-ID " + dg
		}
		if g, ok := ev["group"].(bool); ok {
			c.Group = g
		}
		if cat == "D-Star" || cat == "YSF" {
			c.Group = true
		}
		c.Callsign = first(str(ev["src_info"]), c.SrcID)
		if s.lookup != nil && c.SrcID != "" {
			if cs, name, city, region, country := s.lookup(c.SrcID); cs != "" {
				c.Callsign, c.Name, c.City, c.State, c.Country = cs, name, city, region, country
			}
		}
		if s.Ignore != nil && s.Ignore(*c) {
			return false
		}
		s.Active[key] = c
		if s.OnStart != nil {
			go s.OnStart(*c)
		}
		return true
	case "end", "lost", "timeout", "rejected", "invalid":
		c := s.Active[key]
		if c == nil {
			return false
		}
		delete(s.Active, key)
		c.Active = false
		c.End = now
		c.Result = action
		if d := num(ev["duration"]); d > 0 {
			c.Duration = d
		} else {
			c.Duration = now.Sub(c.Start).Seconds()
		}
		if v, ok := ev["ber"]; ok {
			c.BER = num(v)
		}
		if v, ok := ev["loss"]; ok {
			c.Loss = num(v)
		}
		s.finish(*c)
		return true
	case "csbk":
		return false
	}
	return false
}

func first(v ...string) string {
	for _, x := range v {
		if x != "" {
			return x
		}
	}
	return ""
}

func (s *Store) finish(c Call) {
	if c.Duration < 0.5 && c.Result != "rejected" && c.Mode != "POCSAG" {
		return // kerchunks are noise
	}
	s.Heard = append([]Call{c}, s.Heard...)
	if len(s.Heard) > heardMax {
		s.Heard = s.Heard[:heardMax]
	}
	s.count(c)
	s.persist(c)
	if s.OnEnd != nil {
		go s.OnEnd(c)
	}
}

func (s *Store) count(c Call) {
	if d := c.Start.Format("2006-01-02"); d != s.today.Date {
		s.resetToday(c.Start)
	}
	t := &s.today
	t.Calls++
	if c.Source == "rf" {
		t.RFCalls++
	}
	t.Airtime += c.Duration
	if t.Longest == nil || c.Duration > t.Longest.Duration {
		cc := c
		t.Longest = &cc
	}
	t.dst[c.Dst]++
	t.stations[c.Callsign] = true
}

func (s *Store) persist(c Call) {
	if s.dir == "" {
		return
	}
	f, err := os.OpenFile(filepath.Join(s.dir, c.Start.Format("2006-01-02")+".jsonl"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(c)
	f.Write(append(b, '\n'))
}

func (s *Store) loadDay(t time.Time) {
	f, err := os.Open(filepath.Join(s.dir, t.Format("2006-01-02")+".jsonl"))
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var c Call
		if json.Unmarshal(sc.Bytes(), &c) == nil {
			s.Heard = append([]Call{c}, s.Heard...)
			s.count(c)
		}
	}
	if len(s.Heard) > heardMax {
		s.Heard = s.Heard[:heardMax]
	}
}

// History returns calls from the saved days, newest first, optionally filtered by callsign/id/dst.
func (s *Store) History(days int, q string) []Call {
	q = strings.ToUpper(strings.TrimSpace(q))
	var out []Call
	for i := 0; i < days; i++ {
		d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		f, err := os.Open(filepath.Join(s.dir, d+".jsonl"))
		if err != nil {
			continue
		}
		var day []Call
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var c Call
			if json.Unmarshal(sc.Bytes(), &c) != nil {
				continue
			}
			if q == "" || strings.Contains(strings.ToUpper(c.Callsign), q) || c.SrcID == q || c.Dst == q {
				day = append(day, c)
			}
		}
		f.Close()
		for j := len(day) - 1; j >= 0; j-- {
			out = append(out, day[j])
		}
		if len(out) > 2000 {
			break
		}
	}
	return out
}

type Snapshot struct {
	Mode    string `json:"mode"`
	ModemOK bool   `json:"modem_ok"`
	Active  []Call `json:"active"`
	Heard   []Call `json:"heard"`
	Today   Today  `json:"today"`
	Updated string `json:"updated"`
}

func (s *Store) Snapshot(heard int) Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snap := Snapshot{Mode: s.Mode, ModemOK: s.ModemOK, Updated: time.Now().Format(time.RFC3339)}
	for _, c := range s.Active {
		cc := *c
		cc.Duration = time.Since(c.Start).Seconds()
		snap.Active = append(snap.Active, cc)
	}
	sort.Slice(snap.Active, func(i, j int) bool { return snap.Active[i].Slot < snap.Active[j].Slot })
	if heard > len(s.Heard) {
		heard = len(s.Heard)
	}
	snap.Heard = append([]Call(nil), s.Heard[:heard]...)
	t := s.today
	t.Stations = len(t.stations)
	for k, n := range t.dst {
		t.TopDst = append(t.TopDst, Count{k, n})
	}
	sort.Slice(t.TopDst, func(i, j int) bool { return t.TopDst[i].N > t.TopDst[j].N })
	if len(t.TopDst) > 5 {
		t.TopDst = t.TopDst[:5]
	}
	snap.Today = t
	return snap
}

// Subscribe returns a channel that gets a JSON snapshot on every change (for Server-Sent Events).
func (s *Store) Subscribe() chan []byte {
	ch := make(chan []byte, 4)
	s.mu.Lock()
	s.listeners[ch] = true
	s.mu.Unlock()
	return ch
}

func (s *Store) Unsubscribe(ch chan []byte) {
	s.mu.Lock()
	delete(s.listeners, ch)
	s.mu.Unlock()
}

func (s *Store) broadcast() {
	b, _ := json.Marshal(s.Snapshot(20))
	s.mu.RLock()
	defer s.mu.RUnlock()
	for ch := range s.listeners {
		select {
		case ch <- b:
		default:
		}
	}
}
