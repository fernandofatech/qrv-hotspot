package catalog

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Reflector lists per mode. The gateways read the same files (same JSON shape), so the daemon
// keeps them fresh for both the gateways and the web app.
type Ref struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country,omitempty"`
	Desc    string `json:"desc,omitempty"`
}

type Reflectors struct {
	DataDir string
	mu      sync.RWMutex
	lists   map[string][]Ref
	tgNames map[string]string
}

// TGName is the BrandMeister name of a talkgroup ("" when unknown).
func (r *Reflectors) TGName(tg string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.tgNames[tg]
}

const pistarUK = "https://www.pistar.uk/downloads/"

type source struct{ mode, url, file string }

func (r *Reflectors) sources() []source {
	return []source{
		{"ysf", pistarUK + "YSFHosts.json", filepath.Join(r.DataDir, "YSFHosts.json")},
		{"p25", pistarUK + "P25Hosts.json", filepath.Join(r.DataDir, "P25Hosts.json")},
		{"nxdn", pistarUK + "NXDNHosts.json", filepath.Join(r.DataDir, "NXDNHosts.json")},
		{"dstar", pistarUK + "DStar_Hosts.json", filepath.Join(r.DataDir, "dstar", "DStar_Hosts.json")},
		{"", "https://radioid.net/static/nxdn.csv", filepath.Join(r.DataDir, "NXDN.csv")},
		{"xlx", pistarUK + "XLXHosts.txt", filepath.Join(r.DataDir, "XLXHosts.txt")},
		{"m17", pistarUK + "M17_Hosts.txt", filepath.Join(r.DataDir, "M17Hosts.txt")},
		{"bmtg", "https://api.brandmeister.network/v2/talkgroup", filepath.Join(r.DataDir, "bm_talkgroups.json")},
	}
}

func download(url, path string) error {
	cl := &http.Client{Timeout: 2 * time.Minute}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "QRV-Hotspot (github.com/fernandofatech/qrv-hotspot)")
	resp, err := cl.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.Create(path + ".tmp")
	if err != nil {
		return err
	}
	n, err := io.Copy(f, resp.Body)
	f.Close()
	if err != nil || n < 1000 {
		os.Remove(path + ".tmp")
		return fmt.Errorf("%s: short download (%d bytes)", url, n)
	}
	return os.Rename(path+".tmp", path)
}

// Refresh downloads files older than maxAge and reloads the lists. Empty local files for the
// gateways' private lists are created so they do not complain.
func (r *Reflectors) Refresh(maxAge time.Duration) error {
	var errs []string
	for _, s := range r.sources() {
		if st, err := os.Stat(s.file); err == nil && time.Since(st.ModTime()) < maxAge {
			continue
		}
		if err := download(s.url, s.file); err != nil {
			errs = append(errs, err.Error())
		}
	}
	for _, f := range []string{"P25HostsLocal.txt", "NXDNHostsLocal.txt", "M17HostsLocal.txt"} {
		p := filepath.Join(r.DataDir, f)
		if _, err := os.Stat(p); err != nil {
			os.WriteFile(p, []byte("# local hosts: name address port\n"), 0o644)
		}
	}
	os.MkdirAll(filepath.Join(r.DataDir, "dstar-custom"), 0o755)
	r.Load()
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

func (r *Reflectors) Load() {
	lists := map[string][]Ref{}
	names := map[string]string{}
	for _, s := range r.sources() {
		if s.mode == "" {
			continue
		}
		b, err := os.ReadFile(s.file)
		if err != nil {
			continue
		}
		switch s.mode {
		case "bmtg":
			json.Unmarshal(b, &names)
			var out []Ref
			for id, n := range names {
				out = append(out, Ref{ID: id, Name: n})
			}
			sort.Slice(out, func(i, j int) bool {
				return len(out[i].ID) < len(out[j].ID) || len(out[i].ID) == len(out[j].ID) && out[i].ID < out[j].ID
			})
			lists["dmr"] = out
			continue
		case "xlx": // "000;1.2.3.4;4004" lines
			var out []Ref
			for _, line := range strings.Split(string(b), "\n") {
				f := strings.Split(strings.TrimSpace(line), ";")
				if len(f) < 2 || strings.HasPrefix(f[0], "#") || f[0] == "" {
					continue
				}
				out = append(out, Ref{ID: f[0], Name: "XLX" + f[0]})
			}
			lists["xlx"] = out
			continue
		case "m17": // "M17-BRA<TAB>host<TAB>port" lines, the format M17Gateway reads
			var out []Ref
			for _, line := range strings.Split(string(b), "\n") {
				f := strings.Fields(line)
				if len(f) < 3 || strings.HasPrefix(f[0], "#") {
					continue
				}
				out = append(out, Ref{ID: f[0], Name: f[0]})
			}
			sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
			lists["m17"] = out
			continue
		}
		var doc struct {
			Reflectors []map[string]any `json:"reflectors"`
		}
		if json.Unmarshal(b, &doc) != nil {
			continue
		}
		var out []Ref
		for _, h := range doc.Reflectors {
			id := fmt.Sprint(h["designator"])
			if s.mode == "dstar" {
				id = fmt.Sprint(h["name"])
			}
			if id == "" || id == "<nil>" {
				continue
			}
			name := str(h["name"])
			if s.mode == "ysf" {
				// YSFGateway names a reflector "<country>-<name>" (or "XX-<name>") cut to 16
				// characters, and the Startup key is matched against that.
				prefix := str(h["country"]) + "-"
				if b, _ := h["use_xx_prefix"].(bool); b {
					prefix = "XX-"
				}
				name = prefix + name
				if len(name) > 16 {
					name = name[:16]
				}
				name = strings.TrimRight(name, " ")
			}
			out = append(out, Ref{ID: id, Name: name, Country: str(h["country"]), Desc: str(h["description"])})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
		lists[s.mode] = out
	}
	r.mu.Lock()
	r.lists = lists
	r.tgNames = names
	r.mu.Unlock()
}

func str(v any) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

// List returns the reflectors of a mode, filtered by q (id, name or country) when given.
func (r *Reflectors) List(mode, q string) []Ref {
	r.mu.RLock()
	defer r.mu.RUnlock()
	all := r.lists[mode]
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return all
	}
	var out []Ref
	for _, x := range all {
		if strings.Contains(strings.ToLower(x.ID+" "+x.Name+" "+x.Country+" "+x.Desc), q) {
			out = append(out, x)
		}
	}
	return out
}
