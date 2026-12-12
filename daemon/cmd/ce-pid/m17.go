package main

// M17: M17Gateway (G4KLX) has no MQTT, so ce-pid follows its daily log file for the link state and
// sends link commands to its UDP remote-command port. The radio side is the M17 build of MMDVM-Host
// (config.CoreBinary), which does publish the calls over MQTT like the other modes.

import (
	"bufio"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/config"
)

const m17Remote = "127.0.0.1:6076"

// m17Command sends one remote command and returns the reply ("" for commands without one).
func m17Command(cmd string, wait time.Duration) (string, error) {
	c, err := net.Dial("udp", m17Remote)
	if err != nil {
		return "", err
	}
	defer c.Close()
	if _, err := c.Write([]byte(cmd)); err != nil {
		return "", err
	}
	if wait <= 0 {
		return "", nil
	}
	c.SetReadDeadline(time.Now().Add(wait))
	b := make([]byte, 256)
	n, err := c.Read(b)
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(string(b[:n])), nil
}

// m17Link links to "M17-XXX C" (empty target: unlink).
func m17Link(target string) (string, error) {
	cmd := "Reflector"
	if target != "" {
		r := config.M17Startup(target)
		if r == "" {
			return "", errBadTarget
		}
		cmd = "Reflector " + r
	}
	_, err := m17Command(cmd, 0)
	return cmd, err
}

type badTarget struct{}

func (badTarget) Error() string { return "M17 reflector like M17-M17 C" }

var errBadTarget = badTarget{}

var (
	m17LinkedRe   = regexp.MustCompile(`(?i)(?:linked to|switched to reflector)\s+(\S+(?:\s\S)?)`)
	m17UnlinkedRe = regexp.MustCompile(`(?i)unlinked from|link failed|linking rejected`)
)

// m17Line turns one M17Gateway log line into the mode's link state.
func (a *app) m17Line(line string) {
	a.logs.add("m17-gateway: " + line)
	switch {
	case m17UnlinkedRe.MatchString(line):
		st := "idle"
		if strings.Contains(strings.ToLower(line), "failed") || strings.Contains(strings.ToLower(line), "rejected") {
			st = "failed"
		}
		a.gws.setLink("M17", st, line, "")
	case strings.Contains(strings.ToLower(line), "relinking"):
		a.gws.setLink("M17", "connecting", line, a.gws.get("M17").Target)
	default:
		if m := m17LinkedRe.FindStringSubmatch(line); m != nil {
			st := "ok"
			if strings.Contains(strings.ToLower(line), "switched to") {
				st = "connecting"
			}
			a.gws.setLink("M17", st, line, strings.TrimSpace(m[1]))
		}
	}
}

// followM17 tails the newest M17Gateway-*.log in dir and survives the daily rotation.
func (a *app) followM17(dir string, stop chan struct{}) {
	var f *os.File
	var cur string
	var rd *bufio.Reader
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-stop:
			if f != nil {
				f.Close()
			}
			return
		case <-t.C:
		}
		if !a.cfg.Get().Modes.M17.Enabled {
			continue
		}
		files, _ := filepath.Glob(filepath.Join(dir, "M17Gateway-*.log"))
		if len(files) == 0 {
			continue
		}
		newest := files[len(files)-1]
		if newest != cur {
			if f != nil {
				f.Close()
			}
			nf, err := os.Open(newest)
			if err != nil {
				continue
			}
			// First file after start: read the last part once so the state is right at once.
			if cur == "" {
				if st, err := nf.Stat(); err == nil && st.Size() > 64<<10 {
					nf.Seek(st.Size()-64<<10, io.SeekStart)
				}
			}
			f, cur, rd = nf, newest, bufio.NewReader(nf)
		}
		for {
			line, err := rd.ReadString('\n')
			if line != "" && strings.HasSuffix(line, "\n") {
				if l := strings.TrimSpace(line); l != "" {
					a.m17Line(l)
				}
			}
			if err != nil {
				break
			}
		}
	}
}

// m17Firmware tells whether the modem firmware can do M17: MMDVM_HS from 1.6 on, MMDVM boards from
// 1.4.something (a full MMDVM with M17 reports "M17" capability; we accept any non-HS description).
// Unknown modem: true (do not block a modem we cannot read yet).
func m17Firmware(desc string) (ok bool, version string) {
	if desc == "" {
		return true, ""
	}
	m := regexp.MustCompile(`v(\d+)\.(\d+)\.(\d+)`).FindStringSubmatch(desc)
	if m == nil {
		return true, ""
	}
	version = m[0]
	if !strings.Contains(strings.ToUpper(desc), "MMDVM_HS") && !strings.Contains(strings.ToUpper(desc), "ZUMSPOT") &&
		!strings.Contains(strings.ToUpper(desc), "NANO") && !strings.Contains(strings.ToUpper(desc), "SKYBRIDGE") {
		return true, version
	}
	maj, _ := strconv.Atoi(m[1])
	min, _ := strconv.Atoi(m[2])
	return maj > 1 || (maj == 1 && min >= 6), version
}
