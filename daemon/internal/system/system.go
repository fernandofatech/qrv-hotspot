// Package system wraps what ce-pid needs from the OS: systemd units of the radio programs, host
// facts for the screen and the DMR ID database that turns IDs into callsigns.
package system

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Units are shown on the System page; gateways of disabled modes stay stopped.
var Units = []string{"ce-mmdvmhost", "ce-dmrgateway", "ce-dstargateway", "ce-ysfgateway", "ce-p25gateway",
	"ce-nxdngateway", "ce-m17gateway", "ce-dapnetgateway", "ce-aprsgateway", "mosquitto"}

func Systemctl(args ...string) (string, error) {
	out, err := exec.Command("systemctl", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func UnitState(u string) string {
	s, _ := Systemctl("is-active", u)
	return s
}

func Restart(units ...string) error {
	for _, u := range units {
		if out, err := Systemctl("restart", u); err != nil {
			return fmt.Errorf("%s: %v %s", u, err, out)
		}
	}
	return nil
}

// Apply makes the running gateways match the enabled modes: the ones in on are enabled and
// restarted (they read new .ini files), the ones in off are stopped and disabled, then MMDVM-Host
// restarts last so it finds its gateways listening.
func Apply(on, off []string) error {
	var errs []string
	if len(off) > 0 {
		Systemctl(append([]string{"disable", "--now"}, off...)...)
	}
	if len(on) > 0 {
		Systemctl(append([]string{"enable"}, on...)...)
		for _, u := range on {
			if out, err := Systemctl("restart", u); err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v %s", u, err, out))
			}
		}
	}
	if out, err := Systemctl("restart", "ce-mmdvmhost"); err != nil {
		errs = append(errs, fmt.Sprintf("ce-mmdvmhost: %v %s", err, out))
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// Ensure starts the gateways that should run and stops the others without restarting the ones
// already up (used when ce-pid starts, so a daemon restart does not drop the network links).
func Ensure(on, off []string) {
	if len(off) > 0 {
		Systemctl(append([]string{"disable", "--now"}, off...)...)
	}
	if len(on) > 0 {
		Systemctl(append([]string{"enable", "--now"}, on...)...)
	}
}

type Host struct {
	Hostname string            `json:"hostname"`
	IPs      []string          `json:"ips"`
	Model    string            `json:"model"`
	TempC    float64           `json:"temp_c"`
	Load     string            `json:"load"`
	MemMB    int               `json:"mem_available_mb"`
	Uptime   int               `json:"uptime_s"`
	Units    map[string]string `json:"units"`
}

func HostInfo() Host {
	h := Host{Units: map[string]string{}}
	h.Hostname, _ = os.Hostname()
	h.IPs = LocalIPs()
	if b, err := os.ReadFile("/proc/device-tree/model"); err == nil {
		h.Model = strings.TrimRight(string(b), "\x00\n")
	}
	if b, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		v, _ := strconv.Atoi(strings.TrimSpace(string(b)))
		h.TempC = float64(v) / 1000
	}
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		f := strings.Fields(string(b))
		if len(f) >= 3 {
			h.Load = strings.Join(f[:3], " ")
		}
	}
	if f, err := os.Open("/proc/meminfo"); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if strings.HasPrefix(sc.Text(), "MemAvailable:") {
				kb, _ := strconv.Atoi(strings.Fields(sc.Text())[1])
				h.MemMB = kb / 1024
			}
		}
		f.Close()
	}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		v, _ := strconv.ParseFloat(strings.Fields(string(b))[0], 64)
		h.Uptime = int(v)
	}
	for _, u := range Units {
		h.Units[u] = UnitState(u)
	}
	return h
}

func LocalIPs() []string {
	var ips []string
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
				ips = append(ips, n.IP.String())
			}
		}
	}
	return ips
}

// Restarts is how many times systemd restarted a unit since it was started by hand.
func Restarts(u string) int {
	s, _ := Systemctl("show", u, "-p", "NRestarts", "--value")
	n := 0
	fmt.Sscan(s, &n)
	return n
}
