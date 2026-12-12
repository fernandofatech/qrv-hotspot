package state

import (
	"testing"
	"time"
)

func TestCallLifecycle(t *testing.T) {
	s := New("", func(id string) (string, string, string, string, string) {
		if id == "7245465" {
			return "PU2TQF", "Fernando", "Sao Bernardo Do Campo", "Sao Paulo", "Brazil"
		}
		return "", "", "", "", ""
	})
	s.Handle([]byte(`{"MMDVM":{"mode":"DMR"}}`))
	s.Handle([]byte(`{"DMR":{"timestamp":"x","mode":"voice","slot":2,"source":"rf","action":"start","src_id":7245465,"group":"yes","dst_id":91}}`))
	snap := s.Snapshot(5)
	if len(snap.Active) != 1 || snap.Active[0].Callsign != "PU2TQF" || snap.Active[0].Dst != "91" || !snap.Active[0].Group {
		t.Fatalf("active: %+v", snap.Active)
	}
	s.Handle([]byte(`{"BER":{"mode":"DMR","slot":2,"value":1.5}}`))
	s.Handle([]byte(`{"DMR":{"slot":2,"source":"rf","action":"end","duration":4.2,"ber":0.8,"loss":0}}`))
	snap = s.Snapshot(5)
	if len(snap.Active) != 0 || len(snap.Heard) != 1 {
		t.Fatalf("after end: %+v", snap)
	}
	c := snap.Heard[0]
	if c.Duration != 4.2 || c.BER != 0.8 || c.Name != "Fernando" || snap.Today.Calls != 1 || snap.Today.RFCalls != 1 {
		t.Fatalf("heard: %+v today %+v", c, snap.Today)
	}
	if snap.Mode != "DMR" {
		t.Fatal("mode")
	}
}

func TestKerchunkIgnored(t *testing.T) {
	s := New("", nil)
	s.Handle([]byte(`{"DMR":{"slot":2,"source":"network","action":"start","src_id":1,"dst_id":9}}`))
	s.Handle([]byte(`{"DMR":{"slot":2,"source":"network","action":"end","duration":0.2}}`))
	if len(s.Snapshot(5).Heard) != 0 {
		t.Fatal("kerchunk should not be listed")
	}
}

func TestOrphanClosedOnIdle(t *testing.T) {
	s := New(t.TempDir(), nil)
	s.Handle([]byte(`{"MMDVM":{"mode":"D-Star"}}`))
	s.Handle([]byte(`{"D-Star":{"action":"start","source":"network","src_callsign":"PU2TQF","dst_callsign":"CQCQCQ"}}`))
	time.Sleep(600 * time.Millisecond)
	s.Handle([]byte(`{"MMDVM":{"mode":"idle"}}`)) // MMDVM-Host restarted, no "end"
	snap := s.Snapshot(5)
	if len(snap.Active) != 0 || len(snap.Heard) != 1 || snap.Heard[0].Result != "lost" {
		t.Fatalf("orphan not closed: %+v", snap)
	}
}
