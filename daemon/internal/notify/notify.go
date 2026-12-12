// Package notify reports traffic to Telegram: who talked, from where, on which talkgroup and for
// how long. It filters by talkgroup, favorites, minimum length and quiet hours, and never sends the
// same station twice in a minute.
package notify

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/geo"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/state"
)

type Notifier struct {
	Settings func() config.Settings
	TGName   func(tg string) string // talkgroup name, may be nil
	API      string                 // https://api.telegram.org (tests point it elsewhere)

	mu     sync.Mutex
	recent map[string]time.Time // callsign+dst -> last sent
	window []time.Time          // sends in the last minute
	Sent   int
	Last   string // last error, "" when fine
}

func New(settings func() config.Settings, tgName func(string) string) *Notifier {
	return &Notifier{Settings: settings, TGName: tgName, API: "https://api.telegram.org", recent: map[string]time.Time{}}
}

// Flag turns an ISO country code into its emoji flag.
func Flag(iso string) string {
	if len(iso) != 2 {
		return ""
	}
	iso = strings.ToUpper(iso)
	return string(rune(0x1F1E6+int(iso[0]-'A'))) + string(rune(0x1F1E6+int(iso[1]-'A')))
}

func list(v string) []string {
	var out []string
	for _, x := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == ';' || r == '\n' }) {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, strings.ToUpper(x))
		}
	}
	return out
}

func has(xs []string, v string) bool {
	v = strings.ToUpper(strings.TrimSpace(v))
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// IsFavorite tells whether a callsign (any suffix) is on the favorites list.
func IsFavorite(n config.Notify, call string) bool {
	parts := strings.FieldsFunc(call, func(r rune) bool { return r == '-' || r == '/' || r == ' ' })
	if len(parts) == 0 {
		return false
	}
	favs := list(n.Favorites)
	return has(favs, parts[0]) || has(favs, call)
}

// InQuiet reports whether t falls in a "HH:MM-HH:MM" window (crossing midnight is fine).
func InQuiet(window string, t time.Time) bool {
	a, b, ok := strings.Cut(strings.ReplaceAll(window, " ", ""), "-")
	if !ok {
		return false
	}
	pa, e1 := time.Parse("15:04", a)
	pb, e2 := time.Parse("15:04", b)
	if e1 != nil || e2 != nil {
		return false
	}
	m := t.Hour()*60 + t.Minute()
	from, to := pa.Hour()*60+pa.Minute(), pb.Hour()*60+pb.Minute()
	if from <= to {
		return m >= from && m < to
	}
	return m >= from || m < to
}

// Wanted applies every filter except the rate limit.
func Wanted(s config.Settings, c state.Call, atStart bool, now time.Time) bool {
	n := s.Notify
	if !n.Telegram || n.BotToken == "" || n.ChatID == "" || c.Data || c.Callsign == "" {
		return false
	}
	if atStart != n.AtStart {
		return false
	}
	if c.Result == "rejected" {
		return false
	}
	if InQuiet(n.Quiet, now) {
		return false
	}
	if !n.Own && strings.EqualFold(strings.SplitN(c.Callsign, "-", 2)[0], s.Callsign) {
		return false
	}
	if IsFavorite(n, c.Callsign) {
		return true
	}
	min := n.MinSec
	if min <= 0 {
		min = 3
	}
	if !atStart && c.Duration < float64(min) {
		return false
	}
	tgs := list(n.TGs)
	return len(tgs) == 0 || has(tgs, c.Dst)
}

// Text is the message, in Telegram HTML.
func (nf *Notifier) Text(s config.Settings, c state.Call) string {
	e := html.EscapeString
	var b strings.Builder
	star := ""
	if IsFavorite(s.Notify, c.Callsign) {
		star = "⭐ "
	}
	fmt.Fprintf(&b, "%s🎙 <b>%s</b>", star, e(c.Callsign))
	if c.Name != "" {
		fmt.Fprintf(&b, " %s", e(c.Name))
	}
	where := strings.Trim(strings.Join([]string{c.City, c.State}, ", "), ", ")
	if where == "" {
		where = c.Country
	}
	iso, _, _, _ := geo.Locate(c.State, c.Country)
	if where != "" || iso != "" {
		fmt.Fprintf(&b, "\n📍 %s %s", e(where), Flag(iso))
	}
	dst := c.Dst
	if c.Mode == "DMR" {
		if c.Group {
			dst = "TG " + c.Dst
			if nf.TGName != nil {
				if name := nf.TGName(c.Dst); name != "" {
					dst += " " + name
				}
			}
		} else {
			dst = "private " + c.Dst
		}
	}
	fmt.Fprintf(&b, "\n📡 %s · %s", e(c.Mode), e(dst))
	if c.Mode == "DMR" && c.Slot > 0 {
		fmt.Fprintf(&b, " · TS%d", c.Slot)
	}
	if c.Duration > 0 {
		fmt.Fprintf(&b, " · %.0f s", c.Duration)
	}
	if c.Source == "rf" {
		b.WriteString(" · RF")
		if c.BER > 0 {
			fmt.Fprintf(&b, " BER %.1f%%", c.BER)
		}
	}
	if c.Alias != "" && !strings.EqualFold(c.Alias, c.Callsign) {
		fmt.Fprintf(&b, "\n💬 %s", e(c.Alias))
	}
	fmt.Fprintf(&b, "\n<i>%s</i>", e(s.Callsign))
	return b.String()
}

// Call is the hook for state.Store.OnStart/OnEnd.
func (nf *Notifier) Call(c state.Call, atStart bool) {
	s := nf.Settings()
	now := time.Now()
	if !Wanted(s, c, atStart, now) {
		return
	}
	key := strings.ToUpper(c.Callsign) + "|" + c.Dst
	nf.mu.Lock()
	if t, ok := nf.recent[key]; ok && now.Sub(t) < time.Minute {
		nf.mu.Unlock()
		return
	}
	keep := nf.window[:0]
	for _, t := range nf.window {
		if now.Sub(t) < time.Minute {
			keep = append(keep, t)
		}
	}
	nf.window = keep
	if len(nf.window) >= 20 {
		nf.mu.Unlock()
		return // Telegram allows ~20/min to a group; a pile-up on TG 91 must not get the bot banned
	}
	nf.window = append(nf.window, now)
	nf.recent[key] = now
	for k, t := range nf.recent {
		if now.Sub(t) > 10*time.Minute {
			delete(nf.recent, k)
		}
	}
	nf.mu.Unlock()
	nf.Send(s.Notify, nf.Text(s, c))
}

// Send posts one message; the error is also kept in Last for the status page.
func (nf *Notifier) Send(n config.Notify, text string) error {
	if n.BotToken == "" || n.ChatID == "" {
		return fmt.Errorf("bot token and chat id are required")
	}
	form := url.Values{"chat_id": {n.ChatID}, "text": {text}, "parse_mode": {"HTML"},
		"disable_web_page_preview": {"true"}}
	cl := &http.Client{Timeout: 15 * time.Second}
	resp, err := cl.PostForm(nf.API+"/bot"+n.BotToken+"/sendMessage", form)
	if err != nil {
		// the URL carries the token: report the failure without it
		err = fmt.Errorf("telegram unreachable")
	} else {
		defer resp.Body.Close()
		var r struct {
			OK          bool   `json:"ok"`
			Description string `json:"description"`
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		json.Unmarshal(b, &r)
		if !r.OK {
			err = fmt.Errorf("telegram: %s", r.Description)
		}
	}
	nf.mu.Lock()
	if err != nil {
		nf.Last = err.Error()
	} else {
		nf.Last = ""
		nf.Sent++
	}
	nf.mu.Unlock()
	return err
}

func (nf *Notifier) Status() (sent int, last string) {
	nf.mu.Lock()
	defer nf.mu.Unlock()
	return nf.Sent, nf.Last
}
