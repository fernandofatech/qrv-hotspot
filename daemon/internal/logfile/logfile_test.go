package logfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWrite(t *testing.T) {
	d := t.TempDir()
	w := &Writer{Dir: d}
	w.Write("mmdvm", "M: 2026-12-12 16:35:12.033 DMR Slot 2, received network end of voice transmission from PD2EMC to TG 91, 12.0 seconds, 0% packet loss, BER: 0.0%\n")
	w.Write("dmr-gateway", "M: 2026-12-12 16:35:30.116 BM_7242_Brazil, Logged into the master successfully")
	day := time.Now().UTC().Format("2006-01-02")
	b, err := os.ReadFile(filepath.Join(d, "MMDVM-"+day+".log"))
	if err != nil || !strings.HasSuffix(string(b), "BER: 0.0%\n") || strings.Count(string(b), "\n") != 1 {
		t.Fatalf("mmdvm file: %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(d, "DMRGateway-"+day+".log")); err != nil {
		t.Fatal(err)
	}
}
