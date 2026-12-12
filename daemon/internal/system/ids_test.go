package system

import (
	"os"
	"runtime"
	"testing"
)

func TestIDsReal(t *testing.T) {
	csv := os.Getenv("QRV_RADIOID_CSV")
	if csv == "" {
		t.Skip("set QRV_RADIOID_CSV to a radioid user.csv")
	}
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	d := &IDs{CSV: csv}
	if err := d.Load(); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	t.Logf("%d ids, heap %.1f MB", d.Count(), float64(after.HeapAlloc-before.HeapAlloc)/1e6)
	p, ok := d.Person("7245465")
	if !ok || p.Call != "PU2TQF" || p.Country == "" {
		t.Fatalf("by id: %+v", p)
	}
	q, ok := d.Person("pu2tqf/mob")
	if !ok || q.Call != "PU2TQF" {
		t.Fatalf("by call: %+v", q)
	}
	t.Logf("%+v", p)
}
