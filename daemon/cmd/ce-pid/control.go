package main

// Everything the web app can do besides reading the state: switch talkgroups and reflectors on every
// mode, manage BrandMeister talkgroups, profiles, diagnostics, live logs, backup, Wi-Fi and power.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/geo"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/state"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/system"
)

// ---------- replies of the upstream programs to MQTT commands ----------

type replies struct {
	mu      sync.Mutex
	waiters map[string][]chan string // topic prefix -> waiting requests
}

func (r *replies) wait(src string) chan string {
	ch := make(chan string, 1)
	r.mu.Lock()
	if r.waiters == nil {
		r.waiters = map[string][]chan string{}
	}
	r.waiters[src] = append(r.waiters[src], ch)
	r.mu.Unlock()
	return ch
}

func (r *replies) deliver(src, msg string) {
	r.mu.Lock()
	ws := r.waiters[src]
	delete(r.waiters, src)
	r.mu.Unlock()
	for _, ch := range ws {
		ch <- msg
	}
}

// command sends text to "<program>/command" and returns its "<program>/response" (or "" on timeout;
// several gateways do not answer link commands and only log them).
func (a *app) command(program, text string, timeout time.Duration) (string, error) {
	ch := a.resp.wait(program)
	if err := a.mq.Publish(program+"/command", []byte(text)); err != nil {
		return "", err
	}
	select {
	case m := <-ch:
		return m, nil
	case <-time.After(timeout):
		return "", nil
	}
}

// ---------- log stream ----------

type logHub struct {
	mu   sync.Mutex
	subs map[chan string]bool
}

func (h *logHub) sub() chan string {
	ch := make(chan string, 200)
	h.mu.Lock()
	if h.subs == nil {
		h.subs = map[chan string]bool{}
	}
	h.subs[ch] = true
	h.mu.Unlock()
	return ch
}

func (h *logHub) unsub(ch chan string) {
	h.mu.Lock()
	delete(h.subs, ch)
	h.mu.Unlock()
}

func (h *logHub) send(line string) {
	h.mu.Lock()
	for ch := range h.subs {
		select {
		case ch <- line:
		default:
		}
	}
	h.mu.Unlock()
}

// ---------- modem description ----------

var modemRe = regexp.MustCompile(`(?i)description:\s*(.+)$`)

func (a *app) seeModem(line string) {
	if m := modemRe.FindStringSubmatch(line); m != nil && strings.Contains(strings.ToLower(line), "protocol version") {
		a.modemMu.Lock()
		a.modemInfo = strings.TrimSpace(m[1])
		a.modemMu.Unlock()
	}
}

func (a *app) recoverModem(dir string) {
	files, _ := filepath.Glob(filepath.Join(dir, "MMDVM-*.log"))
	sort.Strings(files)
	for i := len(files) - 1; i >= 0 && i >= len(files)-3; i-- {
		b, err := os.ReadFile(files[i])
		if err != nil {
			continue
		}
		for _, l := range strings.Split(string(b), "\n") {
			a.seeModem(l)
		}
		a.modemMu.Lock()
		ok := a.modemInfo != ""
		a.modemMu.Unlock()
		if ok {
			return
		}
	}
}

func (a *app) modemDesc() string {
	a.modemMu.Lock()
	defer a.modemMu.Unlock()
	return a.modemInfo
}

// ---------- BrandMeister ----------

const bmAPI = "https://api.brandmeister.network/v2"

func (a *app) bmDevice() int {
	for _, n := range a.cfg.Get().Networks {
		if n.Enabled && n.Kind == "brandmeister" {
			if n.ID != 0 {
				return n.ID
			}
			return a.cfg.Get().DMRID
		}
	}
	return 0
}

func (a *app) bmCall(method, path string, body any) ([]byte, int, error) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, bmAPI+path, rd)
	req.Header.Set("User-Agent", "QRV-Hotspot")
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if k := a.cfg.Get().BMAPIKey; k != "" && (method != "GET" || strings.Contains(path, "/action/")) {
		req.Header.Set("Authorization", "Bearer "+k)
	}
	cl := &http.Client{Timeout: 15 * time.Second}
	resp, err := cl.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return b, resp.StatusCode, nil
}

type bmTG struct {
	TG   int    `json:"tg"`
	Slot int    `json:"slot"`
	Name string `json:"name,omitempty"`
	Kind string `json:"kind"` // static | dynamic | timed
}

func (a *app) bmProfile() (map[string]any, error) {
	id := a.bmDevice()
	if id == 0 {
		return nil, fmt.Errorf("no BrandMeister network enabled")
	}
	b, code, err := a.bmCall("GET", fmt.Sprintf("/device/%d/profile", id), nil)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("BrandMeister: HTTP %d", code)
	}
	var p map[string][]map[string]any
	json.Unmarshal(b, &p)
	var tgs []bmTG
	for kind, key := range map[string]string{"static": "staticSubscriptions", "dynamic": "dynamicSubscriptions", "timed": "timedSubscriptions"} {
		for _, s := range p[key] {
			tg, _ := strconv.Atoi(fmt.Sprint(s["talkgroup"]))
			slot, _ := strconv.Atoi(fmt.Sprint(s["slot"]))
			if tg == 0 {
				continue
			}
			tgs = append(tgs, bmTG{TG: tg, Slot: slot, Kind: kind, Name: a.refl.TGName(strconv.Itoa(tg))})
		}
	}
	sort.Slice(tgs, func(i, j int) bool {
		return tgs[i].Kind > tgs[j].Kind || tgs[i].Kind == tgs[j].Kind && tgs[i].TG < tgs[j].TG
	})
	dev := map[string]any{}
	if b2, c2, err := a.bmCall("GET", fmt.Sprintf("/device/%d", id), nil); err == nil && c2 == 200 {
		json.Unmarshal(b2, &dev)
	}
	return map[string]any{"device": id, "talkgroups": tgs, "has_key": a.cfg.Get().BMAPIKey != "",
		"master": dev["lastKnownMaster"], "status": dev["status"], "hardware": dev["hardware"], "firmware": dev["firmware"]}, nil
}

// ---------- live map feed ----------

// grid4 returns the 4-character Maidenhead square and its centre: the map never shows the exact QTH.
func grid4(lat, lon float64) (string, float64, float64) {
	if lat == 0 && lon == 0 || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return "", 0, 0
	}
	la, lo := lat+90, lon+180
	A, B := int(lo/20), int(la/10)
	c, d := int(math.Mod(lo, 20)/2), int(math.Mod(la, 10))
	g := fmt.Sprintf("%c%c%d%d", 'A'+A, 'A'+B, c, d)
	return g, float64(B*10+d) + 0.5 - 90, float64(A*20+c*2) + 1 - 180
}

type liveCall struct {
	ID       string   `json:"id"`
	Callsign string   `json:"callsign"`
	Name     string   `json:"name,omitempty"`
	City     string   `json:"city,omitempty"`
	State    string   `json:"state,omitempty"`
	Country  string   `json:"country,omitempty"`
	Mode     string   `json:"mode"`
	TG       string   `json:"tg,omitempty"`
	TGName   string   `json:"tgname,omitempty"`
	Group    bool     `json:"group"`
	Slot     int      `json:"slot,omitempty"`
	RF       bool     `json:"rf"`
	Alias    string   `json:"alias,omitempty"`
	Dur      float64  `json:"dur"`
	Ago      int      `json:"ago"`
	BER      float64  `json:"ber,omitempty"`
	Data     bool     `json:"data,omitempty"`
	Result   string   `json:"result,omitempty"`
	ISO      string   `json:"iso,omitempty"`
	Lat      *float64 `json:"lat,omitempty"`
	Lon      *float64 `json:"lon,omitempty"`
}

func (a *app) toLive(c state.Call, now time.Time) liveCall {
	lc := liveCall{ID: c.SrcID, Callsign: c.Callsign, Name: c.Name, City: c.City, State: c.State, Country: c.Country,
		Mode: c.Mode, TG: c.Dst, Group: c.Group, Slot: c.Slot, RF: c.Source == "rf", Alias: c.Alias,
		Dur: math.Round(c.Duration*10) / 10, BER: c.BER, Data: c.Data, Result: c.Result}
	if c.Mode == "DMR" && c.Group {
		lc.TGName = a.refl.TGName(c.Dst)
	}
	if iso, la, lo, ok := geo.Locate(c.State, c.Country); ok {
		lc.ISO, lc.Lat, lc.Lon = iso, &la, &lo
	}
	ref := c.End
	if c.Active || ref.IsZero() {
		ref = c.Start
	}
	if !c.Active {
		lc.Ago = int(now.Sub(ref).Seconds())
	}
	return lc
}

func (a *app) liveFeed() map[string]any {
	cfg := a.cfg.Get()
	snap := a.store.Snapshot(25)
	now := time.Now()
	out := map[string]any{"callsign": cfg.Callsign, "mode": snap.Mode, "today": snap.Today}
	if g, la, lo := grid4(cfg.Latitude, cfg.Longitude); g != "" {
		out["me"] = map[string]any{"grid": g, "lat": la, "lon": lo}
	}
	st, _, _ := a.net.get()
	for _, n := range cfg.Networks {
		if n.Enabled {
			out["net"] = n.Name
			out["net_state"] = st
			break
		}
	}
	if len(snap.Active) > 0 {
		c := snap.Active[0]
		out["active"] = true
		out["current"] = a.toLive(c, now)
		out["elapsed"] = now.Sub(c.Start).Seconds()
	}
	var heard []liveCall
	for _, c := range snap.Heard {
		heard = append(heard, a.toLive(c, now))
	}
	out["heard"] = heard
	out["meters"] = a.meters()
	return out
}

// ---------- profiles ----------

var profileRe = regexp.MustCompile(`^[\p{L}\p{N} _.-]{1,40}$`)

func (a *app) profileDir() string { return filepath.Join(a.etcDir, "profiles") }

func (a *app) profiles() []map[string]any {
	files, _ := filepath.Glob(filepath.Join(a.profileDir(), "*.json"))
	cur, _ := os.ReadFile(filepath.Join(a.etcDir, "profile.current"))
	var out []map[string]any
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".json")
		var s config.Settings
		b, _ := os.ReadFile(f)
		json.Unmarshal(b, &s)
		st, _ := os.Stat(f)
		modes := []string{}
		if s.DMR {
			modes = append(modes, "DMR")
		}
		for m, on := range map[string]bool{"D-Star": s.Modes.DStar.Enabled, "YSF": s.Modes.YSF.Enabled, "P25": s.Modes.P25.Enabled,
			"NXDN": s.Modes.NXDN.Enabled, "POCSAG": s.Modes.POCSAG.Enabled} {
			if on {
				modes = append(modes, m)
			}
		}
		sort.Strings(modes)
		net := ""
		for _, n := range s.Networks {
			if n.Enabled {
				net = n.Name
				break
			}
		}
		out = append(out, map[string]any{"name": name, "current": string(cur) == name, "modes": modes, "network": net,
			"freq": s.TXFreq, "saved": st.ModTime()})
	}
	sort.Slice(out, func(i, j int) bool { return fmt.Sprint(out[i]["name"]) < fmt.Sprint(out[j]["name"]) })
	return out
}

// applySettings saves, writes the .ini files and makes the gateways match. Used by the settings page,
// profile switching and restore.
func (a *app) applySettings(s config.Settings) (changed []string, restartErr string, err error) {
	old := a.cfg.Get()
	if err = a.cfg.Save(s); err != nil {
		return nil, "", err
	}
	if changed, err = config.Write(s, a.etcDir, a.dataDir); err != nil {
		return nil, "", err
	}
	if len(changed) > 0 {
		a.net.set("connecting", "")
		if e := system.Apply(config.GatewayUnits(s)); e != nil {
			restartErr = e.Error()
		}
	}
	// A different radio core (M17 on/off): if it keeps failing, go back to the old settings.
	if config.CoreBinary(old) != config.CoreBinary(s) && !coreRevert.Load() {
		go a.watchCore(old, s)
	}
	// The DMR proxy and the cross-mode bridge start with ce-pid: restart it when they change.
	if old.DMRProxy() != s.DMRProxy() || old.CrossMode != s.CrossMode ||
		(s.CrossMode.Enabled && (old.ColorCode != s.ColorCode || old.DMRID != s.DMRID)) {
		changed = append(changed, "ce-pid")
		go func() {
			time.Sleep(1500 * time.Millisecond) // let the HTTP answer go out
			log.Print("restarting for the DMR proxy / cross-mode change")
			os.Exit(0) // systemd (Restart=always) brings ce-pid back with the new settings
		}()
	}
	return changed, restartErr, nil
}

// watchCore reverts to the previous settings when the new radio core does not stay up (for example
// a modem that refuses its configuration): systemd restarting it 3 times in 60 s.
func (a *app) watchCore(old, now config.Settings) {
	start := system.Restarts("ce-mmdvmhost")
	time.Sleep(60 * time.Second)
	if n := system.Restarts("ce-mmdvmhost") - start; n >= 3 && config.CoreBinary(a.cfg.Get()) == config.CoreBinary(now) {
		msg := fmt.Sprintf("qrv: %s restarted %d times in 60 s, going back to the previous settings", config.CoreBinary(now), n)
		log.Print(msg)
		a.logs.add(msg)
		coreRevert.Store(true) // no watch on the way back
		a.applySettings(old)
		coreRevert.Store(false)
	}
}

var coreRevert atomic.Bool

// ---------- diagnostics ----------

type diagItem struct {
	Name   string  `json:"name"`
	Target string  `json:"target"`
	OK     bool    `json:"ok"`
	RTT    float64 `json:"rtt_ms,omitempty"`
	Detail string  `json:"detail,omitempty"`
}

var rttRe = regexp.MustCompile(`= [\d.]+/([\d.]+)/`)

func probe(name, host string) diagItem {
	d := diagItem{Name: name, Target: host}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupHost(ctx, host)
	if err != nil || len(addrs) == 0 {
		d.Detail = "DNS: " + fmt.Sprint(err)
		return d
	}
	out, err := exec.CommandContext(ctx, "ping", "-c", "3", "-i", "0.3", "-W", "1", "-q", addrs[0]).CombinedOutput()
	if m := rttRe.FindStringSubmatch(string(out)); m != nil {
		d.RTT, _ = strconv.ParseFloat(m[1], 64)
		d.OK = true
		d.Detail = addrs[0]
		return d
	}
	d.Detail = addrs[0] + ": no ping reply (may be filtered)"
	d.OK = err == nil
	return d
}

func (a *app) diag() []diagItem {
	cfg := a.cfg.Get()
	type job struct{ name, host string }
	jobs := []job{{"Internet", "1.1.1.1"}, {"DNS", "radioid.net"}}
	for _, n := range cfg.Networks {
		if n.Enabled {
			jobs = append(jobs, job{n.Name, n.Address})
		}
	}
	if cfg.Modes.DStar.Enabled && cfg.Modes.DStar.IrcDDB {
		jobs = append(jobs, job{"ircDDB", "ircv4.openquad.net"})
	}
	if cfg.Modes.APRS.Enabled {
		jobs = append(jobs, job{"APRS-IS", cfg.Modes.APRS.Server})
	}
	if cfg.Modes.POCSAG.Enabled {
		jobs = append(jobs, job{"DAPNET", cfg.Modes.POCSAG.Server})
	}
	out := make([]diagItem, len(jobs))
	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Add(1)
		go func(i int, j job) { defer wg.Done(); out[i] = probe(j.name, j.host) }(i, j)
	}
	wg.Wait()
	return out
}

// ---------- Wi-Fi (NetworkManager) ----------

func nmcli(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "nmcli", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func splitNM(line string) []string { // nmcli -t escapes ":" as "\:"
	var out []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		if line[i] == '\\' && i+1 < len(line) {
			cur.WriteByte(line[i+1])
			i++
			continue
		}
		if line[i] == ':' {
			out = append(out, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(line[i])
	}
	return append(out, cur.String())
}

// ---------- routes ----------

func (a *app) controlRoutes(mux *http.ServeMux) {
	readJSON := func(w http.ResponseWriter, r *http.Request, v any) bool {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
			http.Error(w, "bad json: "+err.Error(), 400)
			return false
		}
		return true
	}
	a.modemFWRoutes(mux, readJSON)

	mux.HandleFunc("GET /api/live", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, a.liveFeed()) })

	// One endpoint for every link change. mode: DMR | XLX | D-Star | YSF | P25 | NXDN; action: link | unlink.
	mux.HandleFunc("POST /api/control", a.admin(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Mode, Action, Target string }
		if !readJSON(w, r, &req) {
			return
		}
		cfg := a.cfg.Get()
		t := strings.TrimSpace(req.Target)
		var program, cmd string
		switch req.Mode {
		case "YSF":
			program = "ysf-gateway"
			switch {
			case req.Action == "unlink":
				cmd = "UnLink"
			case strings.HasPrefix(strings.ToUpper(t), "FCS"):
				cmd = "LinkFCS " + strings.ToUpper(t)
			default:
				cmd = "LinkYSF " + t
			}
		case "P25", "NXDN":
			program = map[string]string{"P25": "p25-gateway", "NXDN": "nxdn-gateway"}[req.Mode]
			tg := "9999"
			if req.Action != "unlink" {
				if _, err := strconv.Atoi(t); err != nil {
					http.Error(w, "talkgroup must be a number", 400)
					return
				}
				tg = t
			}
			cmd = "TalkGroup " + tg
		case "D-Star":
			program = "dstar-gateway"
			mod := cfg.Modes.DStar.Module
			if mod == "" {
				mod = "B"
			}
			rpt := fmt.Sprintf("%-7s%s", cfg.Callsign, mod)
			if req.Action == "unlink" {
				cur := a.gws.get("D-Star").Target
				if cur == "" {
					cur = t
				}
				proto := map[string]string{"REF": "DPlus", "DCS": "DCS", "XRF": "DExtra", "XLX": "DExtra"}[strings.ToUpper(cur + "   ")[:3]]
				cmd = fmt.Sprintf("Unlink %s %s %s", strings.ReplaceAll(rpt, " ", "_"), proto, strings.ReplaceAll(fmt.Sprintf("%-8s", cur), " ", "_"))
			} else {
				t = strings.ToUpper(t)
				if len(t) == 6 { // "XLX307" without module: use C
					t += " C"
				}
				ref := strings.ReplaceAll(t, " ", "")
				if len(ref) == 7 {
					ref = ref[:6] + " " + ref[6:]
				}
				cmd = fmt.Sprintf("Link %s fixed %s", strings.ReplaceAll(rpt, " ", "_"), strings.ReplaceAll(fmt.Sprintf("%-8s", ref), " ", "_"))
			}
		case "XLX":
			program = "dmr-gateway"
			if req.Action == "unlink" {
				cmd = "unlink xlx"
			} else {
				f := strings.Fields(strings.ToUpper(strings.TrimPrefix(strings.ToUpper(t), "XLX")))
				if len(f) == 0 {
					http.Error(w, "XLX number needed, e.g. 493 E", 400)
					return
				}
				cmd = "link xlx " + strings.Join(f, " ")
			}
		case "M17":
			target := t
			if req.Action == "unlink" {
				target = ""
			}
			sent, err := m17Link(target)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			a.logs.add("qrv: m17-gateway <- " + sent)
			writeJSON(w, map[string]any{"ok": true, "sent": sent})
			return
		case "DMR-NET": // switch DMRGateway networks on and off without a restart
			program = "dmr-gateway"
			n, err := strconv.Atoi(t)
			if err != nil || n < 1 || n > 5 {
				http.Error(w, "network 1..5", 400)
				return
			}
			cmd = map[bool]string{true: "disable", false: "enable"}[req.Action == "unlink"] + fmt.Sprintf(" net%d", n)
		default:
			http.Error(w, "unknown mode", 400)
			return
		}
		reply, err := a.command(program, cmd, 3*time.Second)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		a.logs.add("qrv: " + program + " <- " + cmd)
		writeJSON(w, map[string]any{"ok": true, "sent": cmd, "reply": reply})
	}))

	// BrandMeister: linked talkgroups (public) and changes (need the SelfCare API key).
	mux.HandleFunc("GET /api/bm", func(w http.ResponseWriter, r *http.Request) {
		p, err := a.bmProfile()
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		writeJSON(w, p)
	})
	mux.HandleFunc("POST /api/bm", a.admin(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Action string `json:"action"` // add | remove | drop
			TG     int    `json:"tg"`
			Slot   int    `json:"slot"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		if a.cfg.Get().BMAPIKey == "" {
			http.Error(w, "BrandMeister API key missing (Settings > DMR)", 400)
			return
		}
		id := a.bmDevice()
		if req.Slot == 0 {
			req.Slot = 2
			if !a.cfg.Get().Duplex {
				req.Slot = 0 // simplex hotspots use slot 0 on BrandMeister
			}
		}
		var (
			b    []byte
			code int
			err  error
		)
		switch req.Action {
		case "add":
			b, code, err = a.bmCall("POST", fmt.Sprintf("/device/%d/talkgroup", id), map[string]int{"slot": req.Slot, "group": req.TG})
		case "remove":
			b, code, err = a.bmCall("DELETE", fmt.Sprintf("/device/%d/talkgroup/%d/%d", id, req.Slot, req.TG), nil)
		case "drop":
			b, code, err = a.bmCall("GET", fmt.Sprintf("/device/%d/action/dropDynamicGroups/%d", id, req.Slot), nil)
		default:
			http.Error(w, "action add | remove | drop", 400)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		if code >= 300 {
			http.Error(w, fmt.Sprintf("BrandMeister HTTP %d: %s", code, strings.TrimSpace(string(b))), 502)
			return
		}
		a.logs.add(fmt.Sprintf("qrv: BrandMeister %s TG %d slot %d", req.Action, req.TG, req.Slot))
		writeJSON(w, map[string]any{"ok": true})
	}))

	// Profiles: whole settings saved under a name, switched in one click.
	mux.HandleFunc("GET /api/profiles", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, a.profiles()) })
	mux.HandleFunc("POST /api/profiles", a.admin(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Name, Action string }
		if !readJSON(w, r, &req) {
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if !profileRe.MatchString(req.Name) {
			http.Error(w, "name: letters, digits, space, _ . - (40)", 400)
			return
		}
		f := filepath.Join(a.profileDir(), req.Name+".json")
		switch req.Action {
		case "save":
			os.MkdirAll(a.profileDir(), 0o700)
			b, _ := json.MarshalIndent(a.cfg.Get(), "", "  ")
			if err := os.WriteFile(f, b, 0o600); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			os.WriteFile(filepath.Join(a.etcDir, "profile.current"), []byte(req.Name), 0o600)
			writeJSON(w, map[string]any{"ok": true})
		case "apply":
			b, err := os.ReadFile(f)
			if err != nil {
				http.Error(w, "no such profile", 404)
				return
			}
			s := config.Defaults()
			if err := json.Unmarshal(b, &s); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			// the admin password and language stay with the device
			s.Language = a.cfg.Get().Language
			changed, rerr, err := a.applySettings(s)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			os.WriteFile(filepath.Join(a.etcDir, "profile.current"), []byte(req.Name), 0o600)
			a.logs.add("qrv: profile " + req.Name + " applied")
			writeJSON(w, map[string]any{"ok": true, "changed": changed, "restart_error": rerr})
		case "delete":
			os.Remove(f)
			writeJSON(w, map[string]any{"ok": true})
		default:
			http.Error(w, "action save | apply | delete", 400)
		}
	}))

	mux.HandleFunc("GET /api/diag", a.admin(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, a.diag()) }))

	// Live log stream (fetch + ReadableStream on the page, so the Basic auth header goes along).
	mux.HandleFunc("GET /api/logs/stream", a.admin(func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no streaming", 500)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Accel-Buffering", "no")
		for _, l := range a.logs.all() {
			fmt.Fprintf(w, "data: %s\n\n", strings.ReplaceAll(l, "\n", " "))
		}
		fl.Flush()
		ch := a.hub.sub()
		defer a.hub.unsub(ch)
		ping := time.NewTicker(20 * time.Second)
		defer ping.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case l := <-ch:
				fmt.Fprintf(w, "data: %s\n\n", strings.ReplaceAll(l, "\n", " "))
				fl.Flush()
			case <-ping.C:
				fmt.Fprint(w, ": ping\n\n")
				fl.Flush()
			}
		}
	}))

	mux.HandleFunc("GET /api/logs/download", a.admin(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="qrv-log-%s.txt"`, time.Now().Format("20060102-1504")))
		for _, l := range a.logs.all() {
			fmt.Fprintln(w, l)
		}
	}))

	// Backup: settings + profiles in one JSON file. Restore takes the same file.
	mux.HandleFunc("GET /api/backup", a.admin(func(w http.ResponseWriter, r *http.Request) {
		profs := map[string]json.RawMessage{}
		files, _ := filepath.Glob(filepath.Join(a.profileDir(), "*.json"))
		for _, f := range files {
			b, _ := os.ReadFile(f)
			profs[strings.TrimSuffix(filepath.Base(f), ".json")] = b
		}
		cfg := a.cfg.Get()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="qrv-%s-%s.json"`, cfg.Callsign, time.Now().Format("20060102")))
		json.NewEncoder(w).Encode(map[string]any{"qrv_backup": 1, "created": time.Now(), "settings": cfg, "profiles": profs})
	}))
	mux.HandleFunc("POST /api/restore", a.admin(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Backup   int                        `json:"qrv_backup"`
			Settings config.Settings            `json:"settings"`
			Profiles map[string]json.RawMessage `json:"profiles"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		if req.Backup != 1 {
			http.Error(w, "not a QRV backup file", 400)
			return
		}
		os.MkdirAll(a.profileDir(), 0o700)
		for n, b := range req.Profiles {
			if profileRe.MatchString(n) {
				os.WriteFile(filepath.Join(a.profileDir(), n+".json"), b, 0o600)
			}
		}
		changed, rerr, err := a.applySettings(req.Settings)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, map[string]any{"ok": true, "changed": changed, "restart_error": rerr})
	}))

	// Power and maintenance.
	mux.HandleFunc("POST /api/system", a.admin(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Action string }
		if !readJSON(w, r, &req) {
			return
		}
		switch req.Action {
		case "reboot", "poweroff":
			writeJSON(w, map[string]any{"ok": true})
			go func() { time.Sleep(time.Second); exec.Command("systemctl", req.Action).Run() }()
		case "update_lists":
			go func() {
				a.refl.Refresh(0)
				a.cat.Refresh(0)
				a.ids.Refresh(0)
				a.logs.add("qrv: host lists and RadioID updated")
			}()
			writeJSON(w, map[string]any{"ok": true})
		case "restart_modem": // re-initialises the modem and re-enters the enabled modes
			if e := system.Restart("ce-mmdvmhost"); e != nil {
				http.Error(w, e.Error(), 500)
				return
			}
			a.logs.add("qrv: modem reset from the panel")
			writeJSON(w, map[string]any{"ok": true})
		case "restart_all":
			on, off := config.GatewayUnits(a.cfg.Get())
			if e := system.Apply(on, off); e != nil {
				http.Error(w, e.Error(), 500)
				return
			}
			writeJSON(w, map[string]any{"ok": true})
		default:
			http.Error(w, "action reboot | poweroff | update_lists | restart_modem | restart_all", 400)
		}
	}))

	mux.HandleFunc("GET /api/wifi", a.admin(func(w http.ResponseWriter, r *http.Request) {
		out := map[string]any{}
		if s, err := nmcli("-t", "-f", "ACTIVE,SSID,SIGNAL,SECURITY,CHAN", "dev", "wifi", "list", "--rescan", "auto"); err == nil {
			var nets []map[string]any
			seen := map[string]bool{}
			for _, l := range strings.Split(s, "\n") {
				f := splitNM(l)
				if len(f) < 5 || f[1] == "" || seen[f[1]] {
					continue
				}
				seen[f[1]] = true
				sig, _ := strconv.Atoi(f[2])
				nets = append(nets, map[string]any{"active": f[0] == "yes", "ssid": f[1], "signal": sig, "security": f[3], "channel": f[4]})
			}
			out["networks"] = nets
		} else {
			out["error"] = s
		}
		if s, err := nmcli("-t", "-f", "NAME,TYPE", "connection", "show"); err == nil {
			var saved []string
			for _, l := range strings.Split(s, "\n") {
				if f := splitNM(l); len(f) == 2 && strings.Contains(f[1], "wireless") {
					saved = append(saved, f[0])
				}
			}
			out["saved"] = saved
		}
		writeJSON(w, out)
	}))
	mux.HandleFunc("POST /api/wifi", a.admin(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ SSID, Password, Action string }
		if !readJSON(w, r, &req) {
			return
		}
		var out string
		var err error
		switch req.Action {
		case "forget":
			out, err = nmcli("connection", "delete", "id", req.SSID)
		default: // add a network NetworkManager will use when in range; does not drop the current link
			args := []string{"connection", "add", "type", "wifi", "con-name", req.SSID, "ssid", req.SSID, "connection.autoconnect", "yes"}
			if req.Password != "" {
				args = append(args, "wifi-sec.key-mgmt", "wpa-psk", "wifi-sec.psk", req.Password)
			}
			nmcli("connection", "delete", "id", req.SSID)
			out, err = nmcli(args...)
		}
		if err != nil {
			http.Error(w, out, 500)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	}))

	mux.HandleFunc("GET /api/tg/{id}", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"tg": r.PathValue("id"), "name": a.refl.TGName(r.PathValue("id"))})
	})
	mux.HandleFunc("GET /api/person/{id}", func(w http.ResponseWriter, r *http.Request) {
		p, ok := a.ids.Person(r.PathValue("id"))
		writeJSON(w, map[string]any{"found": ok, "person": p})
	})
}
