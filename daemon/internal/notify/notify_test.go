package notify

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/state"
)

func TestQuiet(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 12, h, m, 0, 0, time.Local) }
	for _, c := range []struct {
		w    string
		t    time.Time
		want bool
	}{{"23:00-07:00", at(23, 30), true}, {"23:00-07:00", at(6, 59), true}, {"23:00-07:00", at(7, 0), false},
		{"12:00-13:00", at(12, 30), true}, {"12:00-13:00", at(14, 0), false}, {"", at(1, 0), false}} {
		if got := InQuiet(c.w, c.t); got != c.want {
			t.Errorf("%s %v = %v", c.w, c.t, got)
		}
	}
}

func TestFilters(t *testing.T) {
	s := config.Defaults()
	s.Callsign = "PU2TQF"
	s.Notify = config.Notify{Telegram: true, BotToken: "x", ChatID: "1", TGs: "724, 7242", Favorites: "py2abc"}
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.Local)
	c := state.Call{Mode: "DMR", Callsign: "PU2XYZ", Dst: "91", Group: true, Duration: 10}
	if Wanted(s, c, false, now) {
		t.Error("TG 91 is not on the list")
	}
	c.Dst = "7242"
	if !Wanted(s, c, false, now) {
		t.Error("TG 7242 is on the list")
	}
	c.Duration = 1
	if Wanted(s, c, false, now) {
		t.Error("short call")
	}
	c.Callsign, c.Dst = "PY2ABC", "91"
	if !Wanted(s, c, false, now) {
		t.Error("favorite always passes")
	}
	c.Callsign, c.Duration, c.Dst = "PU2TQF", 20, "724"
	if Wanted(s, c, false, now) {
		t.Error("own calls are off by default")
	}
	if Wanted(s, state.Call{Callsign: "PU2XYZ", Dst: "724", Duration: 9}, true, now) {
		t.Error("at start not asked for")
	}
}

func TestSend(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		got = r.URL.Path + " " + r.Form.Get("chat_id") + " " + r.Form.Get("text")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	s := config.Defaults()
	s.Callsign = "PU2TQF"
	s.Notify = config.Notify{Telegram: true, BotToken: "TOKEN", ChatID: "42"}
	nf := New(func() config.Settings { return s }, func(tg string) string { return map[string]string{"724": "Brasil"}[tg] })
	nf.API = srv.URL
	c := state.Call{Mode: "DMR", Callsign: "PY2ABC", Name: "Ana", City: "Campinas", State: "Sao Paulo",
		Country: "Brazil", Dst: "724", Group: true, Duration: 12, Slot: 2}
	nf.Call(c, false)
	if !strings.Contains(got, "/botTOKEN/sendMessage 42") || !strings.Contains(got, "TG 724 Brasil") || !strings.Contains(got, "🇧🇷") {
		t.Fatalf("got %q", got)
	}
	got = ""
	nf.Call(c, false)
	if got != "" {
		t.Error("same station twice in a minute")
	}
}
