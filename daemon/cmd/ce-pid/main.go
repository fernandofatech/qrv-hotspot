// ce-pid: the QRV Hotspot daemon. Reads MMDVM-Host and DMRGateway over MQTT, keeps the call
// history, writes their configuration, drives the OLED and serves the web app and its API.
package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/catalog"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/logfile"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/mqtt"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/notify"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/screen"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/state"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/system"
)

var version = "dev"

//go:embed all:web
var webFS embed.FS

type logRing struct {
	mu    sync.Mutex
	lines []string
	hub   logHub
}

func (l *logRing) add(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	line := time.Now().Format("15:04:05 ") + s
	l.lines = append(l.lines, line)
	l.hub.send(line)
	if len(l.lines) > 400 {
		l.lines = l.lines[len(l.lines)-400:]
	}
}

func (l *logRing) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.lines...)
}

type netStatus struct {
	mu     sync.Mutex
	state  string // connecting | ok | failed
	detail string
	since  time.Time
}

func (n *netStatus) set(st, detail string) {
	n.mu.Lock()
	if n.state != st {
		n.since = time.Now()
	}
	n.state, n.detail = st, detail
	n.mu.Unlock()
}

func (n *netStatus) get() (string, string, time.Time) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.state, n.detail, n.since
}

// gwNames maps each gateway's MQTT name to the mode it serves.
var gwNames = map[string]string{"dmr-gateway": "DMR", "dstar-gateway": "D-Star", "ysf-gateway": "YSF",
	"p25-gateway": "P25", "nxdn-gateway": "NXDN", "dapnet-gateway": "POCSAG", "aprs-gateway": "APRS"}

var gwUnits = map[string]string{"DMR": "ce-dmrgateway", "D-Star": "ce-dstargateway", "YSF": "ce-ysfgateway",
	"P25": "ce-p25gateway", "NXDN": "ce-nxdngateway", "POCSAG": "ce-dapnetgateway", "APRS": "ce-aprsgateway", "M17": "ce-m17gateway"}

type gwStatus struct {
	State  string    `json:"state"` // ok | connecting | failed | idle | ""
	Line   string    `json:"line"`
	Target string    `json:"target"` // reflector or talkgroup linked now, from the gateway's JSON
	At     time.Time `json:"at"`
	JSON   bool      `json:"-"` // state came from the JSON link message: log lines no longer override it
}

type gwTable struct {
	mu sync.Mutex
	m  map[string]gwStatus
}

// classify reads one gateway log line and returns a link state when the line says something
// about the network (the messages are plain English from the upstream programs).
func classify(line string) string {
	l := strings.ToLower(line)
	switch {
	case strings.Contains(l, "logged into the master successfully"), strings.Contains(l, "linked to"),
		strings.Contains(l, "connected to"), strings.Contains(l, "login successful"),
		strings.Contains(l, "logged in"), strings.Contains(l, "now linked"), strings.Contains(l, "link established"):
		if strings.Contains(l, "disconnected") || strings.Contains(l, "unlinked") || strings.Contains(l, "not linked") {
			return "idle"
		}
		return "ok"
	case strings.Contains(l, "failed"), strings.Contains(l, "timed out"), strings.Contains(l, "timeout"),
		strings.Contains(l, "unable to"), strings.Contains(l, "cannot"), strings.Contains(l, "closing down"),
		strings.Contains(l, "error"):
		return "failed"
	case strings.Contains(l, "unlinked"), strings.Contains(l, "disconnect"), strings.Contains(l, "not linked"):
		return "idle"
	case strings.Contains(l, "linking to"), strings.Contains(l, "connecting"), strings.Contains(l, "opening"):
		return "connecting"
	}
	return ""
}

func (g *gwTable) see(mode, line string) {
	st := classify(line)
	if st == "" {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.m == nil {
		g.m = map[string]gwStatus{}
	}
	old := g.m[mode]
	if old.JSON && st != "failed" {
		old.Line = line
		g.m[mode] = old
		return
	}
	g.m[mode] = gwStatus{State: st, Line: line, Target: old.Target, At: time.Now()}
}

// link reads {"link":{"action":"linking|unlinked|failed|relinking","reflector":"..."|"talkgroup":n}},
// published (retained) by the YSF, P25, NXDN and D-Star gateways.
func (g *gwTable) link(mode string, payload []byte) {
	var m struct {
		Link *struct {
			Action    string          `json:"action"`
			Reason    string          `json:"reason"`
			Reflector string          `json:"reflector"`
			Talkgroup json.RawMessage `json:"talkgroup"`
		} `json:"link"`
	}
	if json.Unmarshal(payload, &m) != nil || m.Link == nil {
		return
	}
	l := m.Link
	target := strings.TrimSpace(l.Reflector)
	if target == "" && len(l.Talkgroup) > 0 {
		target = "TG " + strings.Trim(string(l.Talkgroup), `"`)
	}
	st := map[string]string{"linking": "ok", "unlinked": "idle", "failed": "failed", "relinking": "connecting"}[l.Action]
	if st == "" {
		return
	}
	if st == "idle" {
		target = ""
	}
	// D-Star announces "linking" when it starts trying; the link is up only with reason "established".
	if mode == "D-Star" && l.Action == "linking" && l.Reason != "established" {
		st = "connecting"
	}
	g.mu.Lock()
	if g.m == nil {
		g.m = map[string]gwStatus{}
	}
	g.m[mode] = gwStatus{State: st, Line: l.Action + " " + target + " (" + l.Reason + ")", Target: target, At: time.Now(), JSON: true}
	g.mu.Unlock()
}

// setLink sets a mode's state from a gateway that has no JSON (M17Gateway).
func (g *gwTable) setLink(mode, st, line, target string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.m == nil {
		g.m = map[string]gwStatus{}
	}
	g.m[mode] = gwStatus{State: st, Line: line, Target: target, At: time.Now(), JSON: true}
}

func (g *gwTable) get(mode string) gwStatus {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.m[mode]
}

type app struct {
	cfg       *config.Store
	store     *state.Store
	ids       *system.IDs
	cat       *catalog.Catalog
	refl      *catalog.Reflectors
	gws       gwTable
	mq        *mqtt.Client
	logs      logRing
	files     *logfile.Writer
	net       netStatus
	etcDir    string
	dataDir   string
	authF     string
	resp      replies
	hub       *logHub
	modemMu   sync.Mutex
	modemInfo string
	plan      *planner
	notifier  *notify.Notifier
	xmode     *crossMode
	proxy     *dmrProxy
}

func main() {
	listen := flag.String("listen", ":80", "HTTP listen address")
	etc := flag.String("etc", "/etc/ce-pi", "configuration directory")
	data := flag.String("data", "/var/lib/ce-pi", "data directory")
	broker := flag.String("mqtt", "127.0.0.1:1883", "MQTT broker")
	logDir := flag.String("logdir", "/var/log/qrv", "daily MMDVM-*.log / DMRGateway-*.log files (empty = none)")
	render := flag.Bool("render", false, "write the .ini files from the settings and exit")
	imp := flag.String("import", "", "import an existing MMDVMHost,DMRGateway ini pair into the settings and exit")
	flag.Parse()

	os.MkdirAll(*etc, 0o755)
	os.MkdirAll(*data, 0o755)
	cfg, err := config.Load(filepath.Join(*etc, "settings.json"))
	if err != nil {
		log.Fatalf("settings: %v", err)
	}
	if *imp != "" {
		parts := strings.SplitN(*imp, ",", 2)
		gw := ""
		if len(parts) == 2 {
			gw = parts[1]
		}
		s, err := config.ImportMMDVM(parts[0], gw)
		if err != nil {
			log.Fatalf("import: %v", err)
		}
		if err := cfg.Save(s); err != nil {
			log.Fatalf("import: %v", err)
		}
		pub, _ := json.MarshalIndent(config.Public(s), "", "  ")
		fmt.Println(string(pub))
		return
	}
	if *render {
		ch, err := config.Write(cfg.Get(), *etc, *data)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("written:", ch)
		return
	}

	a := &app{cfg: cfg, etcDir: *etc, dataDir: *data, authF: filepath.Join(*etc, "admin.pass")}
	a.files = &logfile.Writer{Dir: *logDir}
	if *logDir != "" {
		config.LogDir = *logDir
	}
	a.ids = &system.IDs{Path: filepath.Join(*data, "DMRIds.dat"), CSV: filepath.Join(*data, "radioid-users.csv")}
	a.cat = &catalog.Catalog{Path: filepath.Join(*data, "DMR_Hosts.txt")}
	a.refl = &catalog.Reflectors{DataDir: *data}
	a.store = state.New(filepath.Join(*data, "history"), func(id string) (string, string, string, string, string) {
		p, _ := a.ids.Person(id)
		return p.Call, p.Name, p.City, p.State, p.Country
	})
	a.net.set("connecting", "")
	if *logDir != "" {
		a.recoverDMR(*logDir)
		a.recoverModem(*logDir)
	}
	a.hub = &a.logs.hub

	go func() {
		for range time.Tick(30 * time.Second) {
			a.store.Sweep(time.Duration(cfg.Get().Timeout+60) * time.Second)
		}
	}()
	go func() {
		a.ids.Load()
		a.cat.Load()
		a.refl.Load()
		for {
			if err := a.ids.Refresh(24 * time.Hour); err != nil {
				log.Printf("dmr ids: %v", err)
			}
			if err := a.refl.Refresh(24 * time.Hour); err != nil {
				log.Printf("reflectors: %v", err)
			}
			if err := a.cat.Refresh(24 * time.Hour); err != nil {
				log.Printf("hosts: %v", err)
			}
			time.Sleep(6 * time.Hour)
		}
	}()

	if !*render {
		go system.Ensure(config.GatewayUnits(cfg.Get()))
	}
	name := cfg.Get().MQTTName
	topics := []string{name + "/json", name + "/log", name + "/response"}
	for g := range gwNames {
		topics = append(topics, g+"/log", g+"/json", g+"/response")
	}
	a.mq = &mqtt.Client{Addr: *broker, ClientID: "ce-pid", Topics: topics, OnMsg: a.onMQTT}
	stop := make(chan struct{})
	go a.mq.Run(stop)
	a.startExtras(stop)
	if *logDir != "" {
		go a.followM17(*logDir, stop)
	}
	sc := &screen.Screen{Store: a.store, Config: cfg, Status: a.shortStatus, TGName: a.refl.TGName}
	go sc.Run(stop)

	log.Printf("ce-pid %s (%s) listening on %s", version, runtime.GOARCH, *listen)
	log.Fatal(http.ListenAndServe(*listen, a.routes()))
}

func (a *app) onMQTT(topic string, payload []byte) {
	src := topic
	if i := strings.Index(topic, "/"); i > 0 {
		src = topic[:i]
	}
	switch {
	case strings.HasSuffix(topic, "/json") && gwNames[src] == "":
		a.store.Handle(payload)
	case strings.HasSuffix(topic, "/json"):
		a.gws.link(gwNames[src], payload)
	case strings.HasSuffix(topic, "/log"), strings.HasSuffix(topic, "/response"):
		line := strings.TrimSpace(string(payload))
		if strings.HasSuffix(topic, "/response") {
			a.resp.deliver(src, line)
		}
		if src == name0(a) {
			a.seeModem(line)
		}
		a.logs.add(src + ": " + line)
		a.files.Write(src, line)
		if mode := gwNames[src]; mode != "" {
			a.gws.see(mode, line)
		}
		if src == "dmr-gateway" {
			a.dmrLine(line)
		}
	}
}

// modeStatus is the "pill" of every mode: enabled, gateway running, network linked, on air now.
func (a *app) modeStatus(cfg config.Settings) []map[string]any {
	m := cfg.Modes
	en := map[string]bool{"DMR": cfg.DMR, "D-Star": m.DStar.Enabled, "YSF": m.YSF.Enabled, "P25": m.P25.Enabled,
		"NXDN": m.NXDN.Enabled, "POCSAG": m.POCSAG.Enabled, "APRS": m.APRS.Enabled, "M17": m.M17.Enabled}
	target := map[string]string{"D-Star": m.DStar.Reflector, "YSF": m.YSF.Startup, "P25": m.P25.Static,
		"NXDN": m.NXDN.Static, "POCSAG": "DAPNET", "APRS": m.APRS.Server, "M17": m.M17.Reflector}
	for _, n := range cfg.Networks {
		if n.Enabled {
			target["DMR"] = n.Name
			break
		}
	}
	snap := a.store.Snapshot(0)
	var out []map[string]any
	for _, mode := range []string{"DMR", "D-Star", "YSF", "P25", "NXDN", "M17", "POCSAG", "APRS"} {
		g := a.gws.get(mode)
		state := g.State
		if mode == "DMR" {
			state, g.Line, g.At = a.net.get()
		}
		onAir := false
		for _, c := range snap.Active {
			if c.Mode == mode {
				onAir = true
			}
		}
		tg := target[mode]
		if g.Target != "" {
			tg = g.Target
		}
		out = append(out, map[string]any{"mode": mode, "enabled": en[mode], "unit": system.UnitState(gwUnits[mode]),
			"link": state, "detail": g.Line, "since": g.At, "target": tg, "active": snap.Mode == mode || onAir})
	}
	return out
}

func (a *app) dmrLine(line string) {
	l := strings.ToLower(line)
	switch {
	case strings.Contains(l, "logged into the master successfully"):
		a.net.set("ok", line)
	case strings.Contains(l, "login to the master has failed"),
		strings.Contains(l, "connection to the master has timed out"),
		strings.Contains(l, "master is closing down"):
		a.net.set("failed", line)
	case strings.Contains(l, "opening dmr network"):
		a.net.set("connecting", line)
	}
}

// recoverDMR reads the tail of the newest DMRGateway log so a restart of ce-pid alone (the gateway
// keeps its login) does not show the network as "connecting" until the next login.
func (a *app) recoverDMR(dir string) {
	files, _ := filepath.Glob(filepath.Join(dir, "DMRGateway-*.log"))
	if len(files) == 0 {
		return
	}
	sort.Strings(files)
	f, err := os.Open(files[len(files)-1])
	if err != nil {
		return
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() > 256<<10 {
		f.Seek(st.Size()-256<<10, 0)
	}
	b, _ := io.ReadAll(f)
	for _, line := range strings.Split(string(b), "\n") {
		a.dmrLine(line)
	}
}

func (a *app) shortStatus() string {
	st, _, _ := a.net.get()
	n := "NET"
	for _, x := range a.cfg.Get().Networks {
		if x.Enabled {
			f := strings.Fields(x.Name)
			n = strings.ToUpper(x.Name)
			if len(f) >= 2 {
				n = strings.ToUpper(f[0][:min(2, len(f[0]))]) + " " + f[1]
			}
			break
		}
	}
	switch st {
	case "ok":
		return n
	case "failed":
		return n + " X"
	}
	return n + " .."
}

// ---- auth: one admin password (PBKDF2) for anything that changes the hotspot ----

func hashPass(p string, salt []byte) string {
	k, _ := pbkdf2.Key(sha256.New, p, salt, 100000, 32)
	return hex.EncodeToString(salt) + ":" + hex.EncodeToString(k)
}

func (a *app) checkPass(p string) bool {
	b, err := os.ReadFile(a.authF)
	if err != nil {
		return false
	}
	stored := strings.TrimSpace(string(b))
	parts := strings.SplitN(stored, ":", 2)
	if len(parts) != 2 {
		return false
	}
	salt, _ := hex.DecodeString(parts[0])
	return subtle.ConstantTimeCompare([]byte(hashPass(p, salt)), []byte(stored)) == 1
}

func (a *app) hasPass() bool { _, err := os.Stat(a.authF); return err == nil }

func (a *app) admin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.hasPass() {
			_, p, ok := r.BasicAuth()
			if !ok || !a.checkPass(p) {
				// The web app shows its own login; the browser's Basic prompt only for clients that are not it.
				if r.Header.Get("X-QRV") == "" {
					w.Header().Set("WWW-Authenticate", `Basic realm="QRV Hotspot"`)
				}
				http.Error(w, "login required", http.StatusUnauthorized)
				return
			}
		}
		h(w, r)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(sub))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	}))

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"name": "ce-pid", "version": version, "arch": runtime.GOARCH,
			"ids": a.ids.Count(), "has_password": a.hasPass()})
	})
	mux.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) {
		st, detail, since := a.net.get()
		cfg := a.cfg.Get()
		netName := ""
		for _, n := range cfg.Networks {
			if n.Enabled {
				netName = n.Name
				break
			}
		}
		writeJSON(w, map[string]any{
			"snapshot": a.store.Snapshot(30), "host": system.HostInfo(), "version": version,
			"network": map[string]any{"name": netName, "state": st, "detail": detail, "since": since},
			"modes":   a.modeStatus(cfg),
			"modem":   a.modemDesc(),
			"station": map[string]any{"callsign": cfg.Callsign, "dmr_id": cfg.DMRID, "tx_freq": cfg.TXFreq,
				"rx_freq": cfg.RXFreq, "color_code": cfg.ColorCode, "duplex": cfg.Duplex,
				"language": cfg.Language, "location": cfg.Location},
		})
	})
	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no streaming", 500)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Accel-Buffering", "no")
		ch := a.store.Subscribe()
		defer a.store.Unsubscribe(ch)
		b, _ := json.Marshal(a.store.Snapshot(20))
		fmt.Fprintf(w, "data: %s\n\n", b)
		fl.Flush()
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case b := <-ch:
				fmt.Fprintf(w, "data: %s\n\n", b)
			case <-tick.C: // keeps the live call timer moving
				if len(a.store.Snapshot(0).Active) > 0 {
					b, _ := json.Marshal(a.store.Snapshot(20))
					fmt.Fprintf(w, "data: %s\n\n", b)
				} else {
					fmt.Fprint(w, ": ping\n\n")
				}
			}
			fl.Flush()
		}
	})
	mux.HandleFunc("GET /api/history", func(w http.ResponseWriter, r *http.Request) {
		days, _ := strconv.Atoi(r.URL.Query().Get("days"))
		if days < 1 || days > 366 {
			days = 7
		}
		writeJSON(w, a.store.History(days, r.URL.Query().Get("q")))
	})
	mux.HandleFunc("GET /api/networks", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, a.cat.All())
	})
	mux.HandleFunc("GET /api/reflectors/{mode}", func(w http.ResponseWriter, r *http.Request) {
		l := a.refl.List(r.PathValue("mode"), r.URL.Query().Get("q"))
		if len(l) > 400 {
			l = l[:400]
		}
		writeJSON(w, l)
	})
	mux.HandleFunc("GET /api/lookup/{id}", func(w http.ResponseWriter, r *http.Request) {
		c, n, co := a.ids.Lookup(r.PathValue("id"))
		writeJSON(w, map[string]string{"callsign": c, "name": n, "country": co})
	})
	mux.HandleFunc("GET /api/settings", a.admin(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, config.Public(a.cfg.Get()))
	}))
	mux.HandleFunc("POST /api/settings", a.admin(func(w http.ResponseWriter, r *http.Request) {
		var s config.Settings
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&s); err != nil {
			http.Error(w, "bad json: "+err.Error(), 400)
			return
		}
		s = config.MergeSecrets(s, a.cfg.Get())
		if s.Modes.M17.Enabled && !a.cfg.Get().Modes.M17.Enabled {
			if ok, v := m17Firmware(a.modemDesc()); !ok {
				http.Error(w, "M17: the modem firmware "+v+" has no M17. Update the modem firmware first (System > Modem firmware).", 400)
				return
			}
		}
		changed, restartErr, err := a.applySettings(s)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, map[string]any{"saved": true, "changed": changed, "restart_error": restartErr})
	}))
	mux.HandleFunc("POST /api/password", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Current, New string }
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req)
		if a.hasPass() && !a.checkPass(req.Current) {
			http.Error(w, "current password is wrong", 403)
			return
		}
		if len(req.New) < 6 {
			http.Error(w, "at least 6 characters", 400)
			return
		}
		salt := make([]byte, 16)
		rand.Read(salt)
		if err := os.WriteFile(a.authF, []byte(hashPass(req.New, salt)+"\n"), 0o600); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/command", a.admin(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Command string }
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req)
		allowed := map[string]bool{"mode": true, "enable": true, "disable": true, "cw": true,
			"reload": true, "status": true, "page": true}
		f := strings.Fields(req.Command)
		if len(f) == 0 || !allowed[f[0]] {
			http.Error(w, "command not allowed", 400)
			return
		}
		if err := a.mq.Publish(a.cfg.Get().MQTTName+"/command", []byte(req.Command)); err != nil {
			http.Error(w, err.Error(), 503)
			return
		}
		writeJSON(w, map[string]bool{"sent": true})
	}))
	mux.HandleFunc("POST /api/restart", a.admin(func(w http.ResponseWriter, r *http.Request) {
		a.net.set("connecting", "")
		if err := system.Apply(config.GatewayUnits(a.cfg.Get())); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("GET /api/logs", a.admin(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, a.logs.all())
	}))
	a.controlRoutes(mux)
	a.extrasRoutes(mux)
	a.codeplugRoutes(mux)
	return mux
}

func name0(a *app) string { return a.cfg.Get().MQTTName }
