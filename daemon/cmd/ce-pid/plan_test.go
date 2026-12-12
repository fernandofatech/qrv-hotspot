package main

import (
	"testing"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
)

func TestSchedTG(t *testing.T) {
	items := []config.SchedItem{
		{Days: "1-5", From: "07:00", To: "09:00", TG: 7242},
		{Days: "5", From: "22:00", To: "02:00", TG: 91},
		{Days: "", From: "12:00", To: "13:00", TG: 724},
	}
	at := func(d, h, m int) time.Time { return time.Date(2026, 12, d, h, m, 0, 0, time.Local) } // 7 Dec 2026 = Monday
	for _, c := range []struct {
		t    time.Time
		want int
	}{
		{at(7, 7, 30), 7242}, {at(7, 9, 0), 0}, {at(13, 7, 30), 0}, // Sunday 13th: no weekday item
		{at(11, 23, 0), 91}, {at(12, 1, 0), 91}, // Friday night spills into Saturday
		{at(12, 23, 0), 0}, {at(13, 12, 15), 724},
	} {
		if got := schedTG(items, c.t); got != c.want {
			t.Errorf("%v: got %d want %d", c.t, got, c.want)
		}
	}
}
