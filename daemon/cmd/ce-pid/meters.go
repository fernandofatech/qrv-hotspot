package main

// Meters for the front panel: RF signal (RSSI/BER of the radio on the input), transmit power,
// Wi-Fi / Ethernet link, CPU temperature, load, memory and uptime. Everything here is cheap
// (procfs reads); the only command (nmcli, for the SSID) is cached for a minute.

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/state"
)

type rfSignal struct {
	RSSI int     `json:"rssi,omitempty"` // dBm
	BER  float64 `json:"ber,omitempty"`  // %
	Call string  `json:"call,omitempty"`
	Ago  int     `json:"ago"` // seconds since the reading
	Live bool    `json:"live"`
}

var (
	ssidMu   sync.Mutex
	ssidVal  string
	ssidWhen time.Time
)

func wifiSSID() string {
	ssidMu.Lock()
	defer ssidMu.Unlock()
	if time.Since(ssidWhen) < time.Minute {
		return ssidVal
	}
	ssidWhen = time.Now()
	ssidVal = ""
	if out, err := exec.Command("nmcli", "-t", "-f", "ACTIVE,SSID", "dev", "wifi").Output(); err == nil {
		for _, l := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(l, "yes:") {
				ssidVal = strings.TrimPrefix(l, "yes:")
				break
			}
		}
	}
	return ssidVal
}

// defaultIface is the interface of the default route with the lowest metric.
func defaultIface() string {
	f, err := os.Open("/proc/net/route")
	if err != nil {
		return ""
	}
	defer f.Close()
	best, bestMetric := "", 1<<30
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		x := strings.Fields(sc.Text())
		if len(x) < 7 || x[1] != "00000000" {
			continue
		}
		if m, _ := strconv.Atoi(x[6]); m < bestMetric {
			best, bestMetric = x[0], m
		}
	}
	return best
}

// wireless reads signal (dBm) and link quality (0..100) of the first wireless interface.
func wireless() (iface string, dbm, quality int) {
	b, err := os.ReadFile("/proc/net/wireless")
	if err != nil {
		return
	}
	for _, l := range strings.Split(string(b), "\n")[2:] {
		x := strings.Fields(l)
		if len(x) < 4 {
			continue
		}
		q, _ := strconv.ParseFloat(strings.TrimSuffix(x[2], "."), 64)
		s, _ := strconv.ParseFloat(strings.TrimSuffix(x[3], "."), 64)
		return strings.TrimSuffix(x[0], ":"), int(s), int(q * 100 / 70)
	}
	return
}

func (a *app) meters() map[string]any {
	cfg := a.cfg.Get()
	out := map[string]any{}

	link := map[string]any{"route": defaultIface()}
	if wi, dbm, q := wireless(); wi != "" {
		link["wifi"] = map[string]any{"iface": wi, "dbm": dbm, "quality": q, "ssid": wifiSSID()}
	}
	out["link"] = link

	if b, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		v, _ := strconv.Atoi(strings.TrimSpace(string(b)))
		out["temp_c"] = float64(v/100) / 10
	}
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			out["load"], _ = strconv.ParseFloat(f[0], 64)
		}
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "MemAvailable:") {
				kb, _ := strconv.Atoi(strings.Fields(l)[1])
				out["mem_mb"] = kb / 1024
			}
		}
	}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		v, _ := strconv.ParseFloat(strings.Fields(string(b))[0], 64)
		out["uptime_s"] = int(v)
	}

	out["tx"] = map[string]any{"rf_level": cfg.Modem.RFLevel, "power_w": cfg.Power, "tx_hz": cfg.TXFreq, "rx_hz": cfg.RXFreq,
		"duplex": cfg.Duplex, "cc": cfg.ColorCode}

	// RF input: live from the DMR proxy while a radio transmits, otherwise the last RF call.
	var sig rfSignal
	if a.proxy != nil {
		if r, ber, at := a.proxy.signal(); !at.IsZero() && time.Since(at) < 3*time.Second {
			sig = rfSignal{RSSI: r, BER: ber, Live: true}
		}
	}
	if !sig.Live {
		var last *state.Call
		for _, c := range a.store.Snapshot(40).Heard {
			if c.Source == "rf" {
				c := c
				last = &c
				break
			}
		}
		if last != nil {
			sig = rfSignal{RSSI: int(last.RSSI), BER: last.BER, Call: last.Callsign, Ago: int(time.Since(last.End).Seconds())}
		} else {
			sig.Ago = -1
		}
	}
	out["rf"] = sig
	return out
}
