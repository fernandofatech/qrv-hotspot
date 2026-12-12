package main

// Talkgroup automation on BrandMeister (schedule, one TG at a time, idle drop), Telegram reports
// and the Prometheus endpoint. Everything here hangs off state.Store.OnStart/OnEnd.

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/notify"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/state"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/voice"
)

type planner struct {
	a       *app
	mu      sync.Mutex
	path    string
	SchedTG int       `json:"sched_tg"`  // static TG the schedule added (0 = none)
	Follow  int       `json:"follow_tg"` // TG that "one TG at a time" holds
	LastRF  time.Time `json:"last_rf"`
	Dropped bool      `json:"dropped"` // idle drop already done since the last RF call
	Events  []string  `json:"events"`  // recent actions, newest first
}

func (p *planner) note(f string, v ...any) {
	msg := time.Now().Format("15:04:05 ") + fmt.Sprintf(f, v...)
	log.Print("plan: " + msg[9:])
	p.Events = append([]string{msg}, p.Events...)
	if len(p.Events) > 30 {
		p.Events = p.Events[:30]
	}
}

func (p *planner) save() {
	b, _ := json.Marshal(p)
	os.WriteFile(p.path, b, 0o644)
}

func (a *app) bmSlot() int {
	if a.cfg.Get().Duplex {
		return 2
	}
	return 0 // simplex hotspots use slot 0 on BrandMeister
}

func (a *app) bmReady() bool { return a.bmDevice() != 0 && a.cfg.Get().BMAPIKey != "" }

func (a *app) bmDo(action string, tg int) error {
	id, slot := a.bmDevice(), a.bmSlot()
	var code int
	var err error
	switch action {
	case "add":
		_, code, err = a.bmCall("POST", fmt.Sprintf("/device/%d/talkgroup", id), map[string]int{"slot": slot, "group": tg})
	case "remove":
		_, code, err = a.bmCall("DELETE", fmt.Sprintf("/device/%d/talkgroup/%d/%d", id, slot, tg), nil)
	case "drop":
		_, code, err = a.bmCall("GET", fmt.Sprintf("/device/%d/action/dropDynamicGroups/%d", id, slot), nil)
	}
	if err == nil && code >= 300 {
		err = fmt.Errorf("HTTP %d", code)
	}
	return err
}

// schedTG is the talkgroup the schedule wants now (0 = none).
func schedTG(items []config.SchedItem, t time.Time) int {
	m := t.Hour()*60 + t.Minute()
	for _, it := range items {
		if it.TG <= 0 || !dayMatch(it.Days, int(t.Weekday()), t, it) {
			continue
		}
		from, ok1 := hm(it.From)
		to, ok2 := hm(it.To)
		if !ok1 || !ok2 {
			continue
		}
		if from <= to && m >= from && m < to {
			return it.TG
		}
		if from > to && (m >= from || m < to) {
			return it.TG
		}
	}
	return 0
}

func hm(v string) (int, bool) {
	t, err := time.Parse("15:04", strings.TrimSpace(v))
	if err != nil {
		return 0, false
	}
	return t.Hour()*60 + t.Minute(), true
}

// dayMatch reads "1-5", "0,6", "" (every day). A window that crosses midnight belongs to the day
// it starts on, so Friday 22:00-02:00 still runs at 01:00 on Saturday.
func dayMatch(days string, wd int, t time.Time, it config.SchedItem) bool {
	if strings.TrimSpace(days) == "" {
		return true
	}
	from, _ := hm(it.From)
	to, _ := hm(it.To)
	if from > to && t.Hour()*60+t.Minute() < to {
		wd = (wd + 6) % 7
	}
	for _, part := range strings.Split(days, ",") {
		part = strings.TrimSpace(part)
		if a, b, ok := strings.Cut(part, "-"); ok {
			x, e1 := strconv.Atoi(a)
			y, e2 := strconv.Atoi(b)
			if e1 == nil && e2 == nil && wd >= x && wd <= y {
				return true
			}
		} else if n, err := strconv.Atoi(part); err == nil && n == wd {
			return true
		}
	}
	return false
}

func (p *planner) tick() {
	a := p.a
	cfg := a.cfg.Get()
	if !a.bmReady() {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	want := schedTG(cfg.TGPlan.Schedule, time.Now())
	if want != p.SchedTG {
		if p.SchedTG != 0 && p.SchedTG != p.Follow {
			if err := a.bmDo("remove", p.SchedTG); err != nil {
				p.note("schedule: remove TG %d failed: %v", p.SchedTG, err)
				return
			}
			p.note("schedule: TG %d off", p.SchedTG)
		}
		if want != 0 {
			if err := a.bmDo("add", want); err != nil {
				p.note("schedule: add TG %d failed: %v", want, err)
				return
			}
			p.note("schedule: TG %d on", want)
		}
		p.SchedTG = want
		p.save()
	}
	if n := cfg.TGPlan.IdleMin; n > 0 && !p.Dropped && !p.LastRF.IsZero() && time.Since(p.LastRF) > time.Duration(n)*time.Minute {
		if err := a.bmDo("drop", 0); err != nil {
			p.note("idle: drop failed: %v", err)
			return
		}
		p.Dropped = true
		p.note("idle %d min: dynamic talkgroups dropped", n)
		p.save()
	}
}

// skipTG are talkgroups that must never become static: unlink, parrot, info and XLX.
var skipTG = map[string]bool{"4000": true, "9990": true, "9999": true, "4999": true, "5000": true, "6": true, "0": true}

func (p *planner) onEnd(c state.Call) {
	if c.Source != "rf" || c.Mode != "DMR" {
		return
	}
	p.mu.Lock()
	p.LastRF, p.Dropped = time.Now(), false
	p.mu.Unlock()
	cfg := p.a.cfg.Get()
	tg, err := strconv.Atoi(c.Dst)
	if !cfg.TGPlan.FollowRF || !c.Group || err != nil || skipTG[c.Dst] || !p.a.bmReady() || c.Duration < 1 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if tg == p.Follow {
		return
	}
	// One TG at a time: the TG just keyed becomes the only static one, and the dynamic ones go.
	if prof, err := p.a.bmProfile(); err == nil {
		if tgs, ok := prof["talkgroups"].([]bmTG); ok {
			for _, t := range tgs {
				if t.Kind == "static" && t.TG != tg {
					p.a.bmDo("remove", t.TG)
				}
			}
		}
	}
	if err := p.a.bmDo("add", tg); err != nil {
		p.note("one TG: add TG %d failed: %v", tg, err)
		return
	}
	p.a.bmDo("drop", 0)
	p.note("one TG: TG %d is now the only one", tg)
	p.Follow = tg
	p.save()
}

func (a *app) startExtras(stop chan struct{}) {
	p := &planner{a: a, path: filepath.Join(a.dataDir, "plan.json")}
	if b, err := os.ReadFile(p.path); err == nil {
		json.Unmarshal(b, p)
	}
	a.plan = p
	a.notifier = notify.New(a.cfg.Get, a.refl.TGName)
	a.store.OnStart = func(c state.Call) { a.notifier.Call(c, true) }
	cfg := a.cfg.Get()
	an := &announcer{a: a, clips: map[string]*voice.Clips{}, busy: make(chan struct{}, 1)}
	if cfg.DMRProxy() {
		if px, err := startDMRProxy(stop); err != nil {
			log.Printf("dmr proxy: %v (announcements off)", err)
		} else {
			an.proxy = px
			a.proxy = px
			own := strconv.Itoa(cfg.DMRID)
			a.store.Ignore = func(c state.Call) bool {
				return c.Mode == "DMR" && c.Source == "network" && c.SrcID == own && px.Playing()
			}
		}
	}
	if cfg.CrossMode.Enabled {
		if x, err := a.startCrossMode(stop); err != nil {
			log.Printf("cross-mode: %v", err)
		} else {
			a.xmode = x
		}
	}
	a.store.OnEnd = func(c state.Call) {
		a.notifier.Call(c, false)
		p.onEnd(c)
		an.onEnd(c)
	}
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			p.tick()
			select {
			case <-stop:
				return
			case <-t.C:
			}
		}
	}()
}

func (a *app) extrasRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/plan", a.admin(func(w http.ResponseWriter, r *http.Request) {
		p := a.plan
		p.mu.Lock()
		defer p.mu.Unlock()
		sent, last := a.notifier.Status()
		cfg := a.cfg.Get()
		writeJSON(w, map[string]any{"plan": p, "bm_ready": a.bmReady(), "now_tg": schedTG(cfg.TGPlan.Schedule, time.Now()),
			"telegram": map[string]any{"sent": sent, "error": last, "configured": cfg.Notify.BotToken != "" && cfg.Notify.ChatID != ""}})
	}))
	mux.HandleFunc("POST /api/notify/test", a.admin(func(w http.ResponseWriter, r *http.Request) {
		cfg := a.cfg.Get()
		c := state.Call{Mode: "DMR", Callsign: cfg.Callsign, Name: "QRV", Dst: "91", Group: true, Duration: 5,
			Source: "network", City: cfg.Location}
		if err := a.notifier.Send(cfg.Notify, "✅ Test\n"+a.notifier.Text(cfg, c)); err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	}))
	mux.HandleFunc("GET /api/crossmode", a.admin(func(w http.ResponseWriter, r *http.Request) {
		if a.xmode == nil {
			writeJSON(w, map[string]any{"enabled": false})
			return
		}
		st := a.xmode.status()
		st["enabled"] = true
		writeJSON(w, st)
	}))
	mux.HandleFunc("GET /metrics", a.metrics)
}

// metrics is the Prometheus text format: counts and states, never callsigns of other people.
func (a *app) metrics(w http.ResponseWriter, r *http.Request) {
	cfg := a.cfg.Get()
	if !cfg.Metrics {
		http.Error(w, "metrics off (Settings > System)", 404)
		return
	}
	snap := a.store.Snapshot(200)
	var b strings.Builder
	g := func(name, help string, v any, labels ...string) {
		fmt.Fprintf(&b, "# HELP qrv_%s %s\n# TYPE qrv_%s gauge\n", name, help, name)
		l := ""
		if len(labels) > 0 {
			l = "{" + strings.Join(labels, ",") + "}"
		}
		fmt.Fprintf(&b, "qrv_%s%s %v\n", name, l, v)
	}
	g("up", "ce-pid is running", 1, fmt.Sprintf(`version=%q`, version), fmt.Sprintf(`callsign=%q`, cfg.Callsign))
	g("modem_ok", "the modem answers", b2i(snap.ModemOK))
	g("active_calls", "calls in progress", len(snap.Active))
	var calls, rf, secs float64
	byMode := map[string]int{}
	for _, c := range snap.Heard {
		if c.Start.Format("2006-01-02") != time.Now().Format("2006-01-02") {
			continue
		}
		calls++
		secs += c.Duration
		byMode[c.Mode]++
		if c.Source == "rf" {
			rf++
		}
	}
	g("calls_today", "calls heard today (last 200)", calls)
	g("rf_calls_today", "calls from your radio today", rf)
	g("airtime_today_seconds", "seconds of traffic today", fmt.Sprintf("%.0f", secs))
	b.WriteString("# HELP qrv_calls_today_by_mode calls today per mode\n# TYPE qrv_calls_today_by_mode gauge\n")
	for m, n := range byMode {
		fmt.Fprintf(&b, "qrv_calls_today_by_mode{mode=%q} %d\n", m, n)
	}
	sent, last := a.notifier.Status()
	g("telegram_sent_total", "Telegram reports sent since start", sent)
	g("telegram_error", "last Telegram send failed", b2i(last != ""))
	a.plan.mu.Lock()
	g("plan_schedule_tg", "static TG held by the schedule", a.plan.SchedTG)
	a.plan.mu.Unlock()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.Write([]byte(b.String()))
}

func b2i(v bool) int {
	if v {
		return 1
	}
	return 0
}
