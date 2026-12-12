package system

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Person is one RadioID entry.
type Person struct {
	Call    string `json:"callsign"`
	Name    string `json:"name,omitempty"`
	City    string `json:"city,omitempty"`
	State   string `json:"state,omitempty"`
	Country string `json:"country,omitempty"`
}

// IDs is the DMR/NXDN ID → person table (RadioID user list, ~320k entries). It is kept compact for a
// 512 MB board: every entry is one "call\x1fname\x1fcity\x1fstate\x1fcountry" record in a single byte
// slab, found through two sorted index slices (by id and by callsign).
type IDs struct {
	mu    sync.RWMutex
	slab  []byte
	ids   []uint32 // sorted ids
	offs  []uint32 // offset in slab, same order as ids
	calls []uint32 // record numbers sorted by callsign
	Path  string   // DMRIds.dat written for MMDVM-Host (id<TAB>call<TAB>name)
	CSV   string   // cached RadioID CSV
}

const radioidURL = "https://radioid.net/static/user.csv"

func (d *IDs) rec(i int) Person {
	o := d.offs[i]
	end := o
	for end < uint32(len(d.slab)) && d.slab[end] != '\n' {
		end++
	}
	f := strings.Split(string(d.slab[o:end]), "\x1f")
	for len(f) < 5 {
		f = append(f, "")
	}
	return Person{Call: f[0], Name: f[1], City: f[2], State: f[3], Country: f[4]}
}

func (d *IDs) callOf(i int) string {
	o := d.offs[i]
	end := o
	for end < uint32(len(d.slab)) && d.slab[end] != 0x1f && d.slab[end] != '\n' {
		end++
	}
	return string(d.slab[o:end])
}

// Person returns the entry of a numeric id, or of a callsign (D-Star, YSF: suffixes such as "/MOB",
// "-7" or " A" are cut). ok is false when unknown; Call is still filled with the cleaned callsign.
func (d *IDs) Person(id string) (Person, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Person{}, false
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if id[0] < '0' || id[0] > '9' {
		cs := strings.ToUpper(strings.FieldsFunc(id, func(r rune) bool { return r == ' ' || r == '/' || r == '-' })[0])
		j := sort.Search(len(d.calls), func(k int) bool { return d.callOf(int(d.calls[k])) >= cs })
		if j < len(d.calls) && d.callOf(int(d.calls[j])) == cs {
			return d.rec(int(d.calls[j])), true
		}
		return Person{Call: cs}, false
	}
	n, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return Person{}, false
	}
	j := sort.Search(len(d.ids), func(k int) bool { return d.ids[k] >= uint32(n) })
	if j < len(d.ids) && d.ids[j] == uint32(n) {
		return d.rec(j), true
	}
	return Person{}, false
}

// Lookup is the short form used by the call store: callsign, first name, country.
func (d *IDs) Lookup(id string) (string, string, string) {
	p, _ := d.Person(id)
	return p.Call, p.Name, p.Country
}

func (d *IDs) Count() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.ids)
}

type idEntry struct {
	id  uint32
	rec string
}

func (d *IDs) install(entries []idEntry) {
	sort.Slice(entries, func(i, j int) bool { return entries[i].id < entries[j].id })
	var slab []byte
	ids := make([]uint32, 0, len(entries))
	offs := make([]uint32, 0, len(entries))
	for i, e := range entries {
		if i > 0 && e.id == entries[i-1].id {
			continue
		}
		ids = append(ids, e.id)
		offs = append(offs, uint32(len(slab)))
		slab = append(slab, e.rec...)
		slab = append(slab, '\n')
	}
	nd := &IDs{slab: slab, ids: ids, offs: offs}
	calls := make([]uint32, len(ids))
	for i := range calls {
		calls[i] = uint32(i)
	}
	sort.SliceStable(calls, func(a, b int) bool { return nd.callOf(int(calls[a])) < nd.callOf(int(calls[b])) })
	d.mu.Lock()
	d.slab, d.ids, d.offs, d.calls = slab, ids, offs, calls
	d.mu.Unlock()
}

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == 0x1f || r == '\t' {
			return ' '
		}
		return r
	}, strings.TrimSpace(s))
}

// Load reads the cached CSV (or an old DMRIds.dat when there is no CSV yet).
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
			return clean(rec[i])
		}
		return ""
	}
	entries := make([]idEntry, 0, 330000)
	var dat strings.Builder
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		id, call := get(rec, "RADIO_ID"), strings.ToUpper(get(rec, "CALLSIGN"))
		n, perr := strconv.ParseUint(id, 10, 32)
		if perr != nil || call == "" {
			continue
		}
		first := get(rec, "FIRST_NAME")
		entries = append(entries, idEntry{uint32(n), call + "\x1f" + first + "\x1f" + get(rec, "CITY") + "\x1f" +
			get(rec, "STATE") + "\x1f" + get(rec, "COUNTRY")})
		fmt.Fprintf(&dat, "%s\t%s\t%s\n", id, call, strings.TrimSpace(first+" "+get(rec, "LAST_NAME")))
	}
	d.install(entries)
	if d.Path != "" {
		os.WriteFile(d.Path+".tmp", []byte(dat.String()), 0o644)
		os.Rename(d.Path+".tmp", d.Path)
	}
	return nil
}

// Refresh downloads a new RadioID list when the cached one is older than maxAge.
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
	req.Header.Set("User-Agent", "QRV-Hotspot")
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

// loadDat reads an existing DMRIds.dat so names show before the first RadioID download finishes.
func (d *IDs) loadDat() error {
	f, err := os.Open(d.Path)
	if err != nil {
		return err
	}
	defer f.Close()
	entries := make([]idEntry, 0, 330000)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) < 2 {
			continue
		}
		n, err := strconv.ParseUint(p[0], 10, 32)
		if err != nil {
			continue
		}
		name := ""
		if len(p) > 2 {
			if f := strings.Fields(clean(p[2])); len(f) > 0 {
				name = f[0]
			}
		}
		entries = append(entries, idEntry{uint32(n), strings.ToUpper(clean(p[1])) + "\x1f" + name + "\x1f\x1f\x1f"})
	}
	d.install(entries)
	return sc.Err()
}
