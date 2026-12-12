// Package logfile writes the log lines MMDVM-Host and DMRGateway publish over MQTT into daily files
// named like the ones those programs used to write themselves (MMDVM-YYYY-MM-DD.log, UTC date), so
// tools that follow those files (metrics collectors, rsyslog/Loki, dashboards) keep working.
package logfile

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Writer struct {
	Dir      string
	KeepDays int

	mu    sync.Mutex
	files map[string]*os.File // root -> open file
	days  map[string]string   // root -> date of the open file
}

// Root names per MQTT source, matching the old file names.
var roots = map[string]string{"mmdvm": "MMDVM", "dmr-gateway": "DMRGateway", "ysf-gateway": "YSFGateway",
	"p25-gateway": "P25Gateway", "nxdn-gateway": "NXDNGateway", "dstar-gateway": "DStarGateway",
	"dapnet-gateway": "DAPNETGateway", "aprs-gateway": "APRSGateway", "m17-gateway": "M17Gateway"}

func (w *Writer) Write(source, line string) {
	if w == nil || w.Dir == "" {
		return
	}
	root, ok := roots[source]
	if !ok {
		root = source
	}
	day := time.Now().UTC().Format("2006-01-02")
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.files == nil {
		w.files, w.days = map[string]*os.File{}, map[string]string{}
	}
	f := w.files[root]
	if f == nil || w.days[root] != day {
		if f != nil {
			f.Close()
		}
		os.MkdirAll(w.Dir, 0o755)
		nf, err := os.OpenFile(filepath.Join(w.Dir, fmt.Sprintf("%s-%s.log", root, day)), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return
		}
		w.files[root], w.days[root] = nf, day
		f = nf
		go w.prune()
	}
	line = strings.TrimRight(line, "\r\n")
	f.WriteString(line + "\n")
}

// prune deletes daily files older than KeepDays (default 7) to spare the SD card.
func (w *Writer) prune() {
	keep := w.KeepDays
	if keep <= 0 {
		keep = 7
	}
	for _, root := range roots {
		m, _ := filepath.Glob(filepath.Join(w.Dir, root+"-*.log"))
		sort.Strings(m)
		for len(m) > keep {
			os.Remove(m[0])
			m = m[1:]
		}
	}
}
