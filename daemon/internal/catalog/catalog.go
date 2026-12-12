// Package catalog lists the DMR networks a user can pick: a short built-in list plus the public
// DMR_Hosts.txt (name, address, password, port) downloaded and cached.
package catalog

import (
	"bufio"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Host struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Address  string `json:"address"`
	Port     int    `json:"port"`
	Password string `json:"password,omitempty"` // public passwords only (hosts file)
}

const hostsURL = "https://www.pistar.uk/downloads/DMR_Hosts.txt"

// Built-in: networks people pick first; the password of BrandMeister is personal (SelfCare).
var builtin = []Host{
	{"BrandMeister 7242 Brazil", "brandmeister", "7242.master.brandmeister.network", 62031, ""},
	{"BrandMeister 7241 Brazil", "brandmeister", "7241.master.brandmeister.network", 62031, ""},
	{"BrandMeister 3102 USA", "brandmeister", "3102.master.brandmeister.network", 62031, ""},
	{"BrandMeister 2042 Netherlands", "brandmeister", "2042.master.brandmeister.network", 62031, ""},
	{"TGIF", "tgif", "tgif.network", 62031, "passw0rd"},
}

type Catalog struct {
	mu    sync.RWMutex
	hosts []Host
	Path  string
}

func kind(name string) string {
	n := strings.ToUpper(name)
	switch {
	case strings.HasPrefix(n, "BM_"):
		return "brandmeister"
	case strings.HasPrefix(n, "TGIF"):
		return "tgif"
	case strings.HasPrefix(n, "FREEDMR") || strings.HasPrefix(n, "FDMR"):
		return "freedmr"
	case strings.HasPrefix(n, "SYSTEMX"):
		return "systemx"
	case strings.HasPrefix(n, "ADN"):
		return "adn"
	case strings.HasPrefix(n, "DMR+"):
		return "dmrplus"
	case strings.HasPrefix(n, "XLX"):
		return "xlx"
	}
	return "other"
}

func parse(sc *bufio.Scanner) []Host {
	var out []Host
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || l[0] == '#' {
			continue
		}
		f := strings.Fields(l)
		if len(f) < 5 {
			continue
		}
		port, err := strconv.Atoi(f[4])
		if err != nil || strings.HasPrefix(f[2], "127.") {
			continue
		}
		pw := f[3]
		if pw == "none" {
			pw = ""
		}
		out = append(out, Host{Name: strings.ReplaceAll(f[0], "_", " "), Kind: kind(f[0]),
			Address: f[2], Port: port, Password: pw})
	}
	return out
}

func (c *Catalog) Load() {
	f, err := os.Open(c.Path)
	if err != nil {
		return
	}
	defer f.Close()
	h := parse(bufio.NewScanner(f))
	c.mu.Lock()
	c.hosts = h
	c.mu.Unlock()
}

func (c *Catalog) Refresh(maxAge time.Duration) error {
	if st, err := os.Stat(c.Path); err == nil && time.Since(st.ModTime()) < maxAge {
		c.Load()
		return nil
	}
	cl := &http.Client{Timeout: time.Minute}
	req, _ := http.NewRequest("GET", hostsURL, nil)
	req.Header.Set("User-Agent", "hotspot-ce-pi")
	resp, err := cl.Do(req)
	if err != nil {
		c.Load()
		return err
	}
	defer resp.Body.Close()
	f, err := os.Create(c.Path + ".tmp")
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		w.WriteString(sc.Text() + "\n")
	}
	w.Flush()
	f.Close()
	os.Rename(c.Path+".tmp", c.Path)
	c.Load()
	return nil
}

func (c *Catalog) All() []Host {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := append([]Host(nil), builtin...)
	seen := map[string]bool{}
	for _, h := range builtin {
		seen[h.Address] = true
	}
	for _, h := range c.hosts {
		if !seen[h.Address+strconv.Itoa(h.Port)] && !seen[h.Address] {
			out = append(out, h)
			seen[h.Address+strconv.Itoa(h.Port)] = true
		}
	}
	return out
}
