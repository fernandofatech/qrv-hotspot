// Package system wraps what ce-pid needs from the OS: systemd units of the radio programs, host
// facts for the screen and the DMR ID database that turns IDs into callsigns.
package system

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Units are shown on the System page; gateways of disabled modes stay stopped.
var Units = []string{"ce-mmdvmhost", "ce-dmrgateway", "ce-dstargateway", "ce-ysfgateway", "ce-p25gateway",
	"ce-nxdngateway", "ce-dapnetgateway", "ce-aprsgateway", "mosquitto"}

func Systemctl(args ...string) (string, error) {
	out, err := exec.Command("systemctl", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func UnitState(u string) string {
	s, _ := Systemctl("is-active", u)
	return s
}

func Restart(units ...string) error {
	for _, u := range units {
		if out, err := Systemctl("restart", u); err != nil {
			return fmt.Errorf("%s: %v %s", u, err, out)
		}
	}
	return nil
}

// Apply makes the running gateways match the enabled modes: the ones in on are enabled and
// restarted (they read new .ini files), the ones in off are stopped and disabled, then MMDVM-Host
// restarts last so it finds its gateways listening.
func Apply(on, off []string) error {
	var errs []string
	if len(off) > 0 {
		Systemctl(append([]string{"disable", "--now"}, off...)...)
	}
	if len(on) > 0 {
		Systemctl(append([]string{"enable"}, on...)...)
		for _, u := range on {
			if out, err := Systemctl("restart", u); err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v %s", u, err, out))
			}
		}
	}
	if out, err := Systemctl("restart", "ce-mmdvmhost"); err != nil {
		errs = append(errs, fmt.Sprintf("ce-mmdvmhost: %v %s", err, out))
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// Ensure starts the gateways that should run and stops the others without restarting the ones
// already up (used when ce-pid starts, so a daemon restart does not drop the network links).
func Ensure(on, off []string) {
	if len(off) > 0 {
		Systemctl(append([]string{"disable", "--now"}, off...)...)
	}
	if len(on) > 0 {
		Systemctl(append([]string{"enable", "--now"}, on...)...)
	}
}

type Host struct {
	Hostname string            `json:"hostname"`
	IPs      []string          `json:"ips"`
	Model    string            `json:"model"`
	TempC    float64           `json:"temp_c"`
	Load     string            `json:"load"`
	MemMB    int               `json:"mem_available_mb"`
	Uptime   int               `json:"uptime_s"`
	Units    map[string]string `json:"units"`
}

func HostInfo() Host {
	h := Host{Units: map[string]string{}}
	h.Hostname, _ = os.Hostname()
	h.IPs = LocalIPs()
	if b, err := os.ReadFile("/proc/device-tree/model"); err == nil {
		h.Model = strings.TrimRight(string(b), "\x00\n")
	}
	if b, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		v, _ := strconv.Atoi(strings.TrimSpace(string(b)))
		h.TempC = float64(v) / 1000
	}
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		f := strings.Fields(string(b))
		if len(f) >= 3 {
			h.Load = strings.Join(f[:3], " ")
		}
	}
	if f, err := os.Open("/proc/meminfo"); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if strings.HasPrefix(sc.Text(), "MemAvailable:") {
				kb, _ := strconv.Atoi(strings.Fields(sc.Text())[1])
				h.MemMB = kb / 1024
			}
		}
		f.Close()
	}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		v, _ := strconv.ParseFloat(strings.Fields(string(b))[0], 64)
		h.Uptime = int(v)
	}
	for _, u := range Units {
		h.Units[u] = UnitState(u)
	}
	return h
}

func LocalIPs() []string {
	var ips []string
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				ips = append(ips, n.IP.String())
			}
		}
	}
	return ips
}

// IDs is the DMR ID → callsign/name/country table (RadioID user list).
type IDs struct {
	mu     sync.RWMutex
	m      map[string][3]string
	byCall map[string]string
	Path   string // DMRIds.dat for MMDVM-Host (id<TAB>call<TAB>name)
	CSV    string // cached RadioID CSV
}

const radioidURL = "https://radioid.net/static/user.csv"

// Lookup takes a numeric DMR/P25/NXDN id, or a callsign (D-Star, YSF: suffixes like "/MOB" or " A"
// are cut), and returns callsign, name, country.
func (d *IDs) Lookup(id string) (string, string, string) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if id != "" && (id[0] < '0' || id[0] > '9') {
		cs := strings.ToUpper(strings.FieldsFunc(id, func(r rune) bool { return r == ' ' || r == '/' || r == '-' })[0])
		if k, ok := d.byCall[cs]; ok {
			v := d.m[k]
			return cs, v[1], v[2]
		}
		return cs, "", ""
	}
	v := d.m[id]
	return v[0], v[1], v[2]
}

func (d *IDs) index() {
	idx := make(map[string]string, len(d.m))
	for k, v := range d.m {
		if _, ok := idx[v[0]]; !ok && v[0] != "" {
			idx[v[0]] = k
		}
	}
	d.byCall = idx
}

func (d *IDs) Count() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.m)
}

// Load reads the cached CSV; Refresh downloads a new one when older than maxAge.
func (d *IDs) Load() error {
	f, err := os.Open(d.CSV)
	if err != nil {
		return d.loadDat()
	}
	defer f.Close()
	r := csv.NewReader(bufio.NewReaderSize(f, 1<<16))
	r.FieldsPerRecord = -1
	r.ReuseRecord = true
	head, err := r.Read()
	if err != nil {
		return err
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToUpper(strings.TrimSpace(h))] = i
	}
	get := func(rec []string, k string) string {
		if i, ok := col[k]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	m := make(map[string][3]string, 300000)
	var dat strings.Builder
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		id, call := get(rec, "RADIO_ID"), get(rec, "CALLSIGN")
		if id == "" || call == "" {
			continue
		}
		name := strings.TrimSpace(get(rec, "FIRST_NAME") + " " + get(rec, "LAST_NAME"))
		m[id] = [3]string{call, get(rec, "FIRST_NAME"), get(rec, "COUNTRY")}
		fmt.Fprintf(&dat, "%s\t%s\t%s\n", id, call, name)
	}
	d.mu.Lock()
	d.m = m
	d.index()
	d.mu.Unlock()
	if d.Path != "" {
		os.WriteFile(d.Path+".tmp", []byte(dat.String()), 0o644)
		os.Rename(d.Path+".tmp", d.Path)
	}
	return nil
}

func (d *IDs) Refresh(maxAge time.Duration) error {
	if st, err := os.Stat(d.CSV); err == nil && time.Since(st.ModTime()) < maxAge {
		if d.Count() == 0 {
			return d.Load()
		}
		return nil
	}
	os.MkdirAll(filepath.Dir(d.CSV), 0o755)
	cl := &http.Client{Timeout: 3 * time.Minute}
	req, _ := http.NewRequest("GET", radioidURL, nil)
	req.Header.Set("User-Agent", "hotspot-ce-pi")
	resp, err := cl.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("radioid: HTTP %d", resp.StatusCode)
	}
	tmp := d.CSV + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, resp.Body)
	f.Close()
	if err != nil || n < 1000000 {
		os.Remove(tmp)
		return fmt.Errorf("radioid: short download (%d bytes) %v", n, err)
	}
	if err := os.Rename(tmp, d.CSV); err != nil {
		return err
	}
	return d.Load()
}

// loadDat reads an existing DMRIds.dat (id TAB callsign TAB name) so names show before the first
// RadioID download finishes, e.g. right after moving from another hotspot image.
func (d *IDs) loadDat() error {
	f, err := os.Open(d.Path)
	if err != nil {
		return err
	}
	defer f.Close()
	m := make(map[string][3]string, 300000)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) < 2 || p[0] == "" || p[0][0] < '0' || p[0][0] > '9' {
			continue
		}
		name := ""
		if len(p) > 2 {
			name = strings.TrimSpace(p[2])
		}
		m[p[0]] = [3]string{strings.TrimSpace(p[1]), name, ""}
	}
	d.mu.Lock()
	d.m = m
	d.index()
	d.mu.Unlock()
	return sc.Err()
}
