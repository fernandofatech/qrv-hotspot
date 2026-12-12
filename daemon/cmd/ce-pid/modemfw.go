package main

// Modem firmware: back up and flash the STM32 of a GPIO hat (MMDVM_HS_Hat, Dual Hat and clones) from
// the web app, with the log shown live. The STM32 ROM bootloader is entered with BOOT0 (GPIO 20) high
// and a pulse on RESET (GPIO 21), the same pins the hat makers document. The ROM bootloader cannot
// be erased, so a failed flash is always recoverable by flashing again (or the backup).

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/system"
)

type fwImage struct {
	File    string `json:"file"`
	Board   string `json:"board"`   // prefix of the modem description, e.g. "MMDVM_HS_Hat"
	TCXO    string `json:"tcxo"`    // "14.7456" or "12.2880"
	Version string `json:"version"` // e.g. "v1.6.1"
	Source  string `json:"source"`  // upstream commit it was built from
	M17     bool   `json:"m17"`
	Match   bool   `json:"match"` // fits the modem that is connected now
}

type fwJob struct {
	mu      sync.Mutex
	Running bool      `json:"running"`
	Step    string    `json:"step"`
	OK      bool      `json:"ok"`
	Error   string    `json:"error,omitempty"`
	Log     []string  `json:"log"`
	At      time.Time `json:"at"`
	Backup  string    `json:"backup,omitempty"`
}

func (j *fwJob) add(a *app, s string) {
	j.mu.Lock()
	j.Log = append(j.Log, s)
	if len(j.Log) > 300 {
		j.Log = j.Log[len(j.Log)-300:]
	}
	j.mu.Unlock()
	a.logs.add("modem-fw: " + s)
}

var fwDescRe = regexp.MustCompile(`^([A-Za-z0-9_]+?)-v(\d+\.\d+\.\d+).*?(\d+\.\d+)MHz`)

// modemBoard splits "MMDVM_HS_Hat-v1.5.2 20201108 14.7456MHz ADF7021 ..." into board, version, TCXO.
func modemBoard(desc string) (board, version, tcxo string) {
	if m := fwDescRe.FindStringSubmatch(desc); m != nil {
		return m[1], "v" + m[2], m[3]
	}
	return "", "", ""
}

func (a *app) fwImages() []fwImage {
	dir := "/opt/ce-pi/share/firmware"
	b, err := os.ReadFile(filepath.Join(dir, "firmware.json"))
	if err != nil {
		return nil
	}
	var list []fwImage
	json.Unmarshal(b, &list)
	board, _, tcxo := modemBoard(a.modemDesc())
	for i := range list {
		list[i].Match = board != "" && strings.EqualFold(list[i].Board, board) &&
			strings.HasPrefix(strings.TrimRight(list[i].TCXO, "0"), strings.TrimRight(tcxo, "0"))
	}
	return list
}

func pin(n int, high bool) error {
	v := "dl"
	if high {
		v = "dh"
	}
	return exec.Command("pinctrl", "set", fmt.Sprint(n), "op", v).Run()
}

func (a *app) flashModem(img fwImage, j *fwJob) {
	dir := "/opt/ce-pi/share/firmware"
	port := a.cfg.Get().Modem.Port
	fail := func(step string, err error) {
		j.mu.Lock()
		j.Running, j.OK, j.Error = false, false, step+": "+err.Error()
		j.mu.Unlock()
		j.add(a, "FAILED at "+step+": "+err.Error())
	}
	step := func(s string) {
		j.mu.Lock()
		j.Step = s
		j.mu.Unlock()
		j.add(a, "== "+s)
	}
	run := func(name string, args ...string) error {
		out, err := exec.Command(name, args...).CombinedOutput()
		for _, l := range strings.Split(strings.ReplaceAll(string(out), "\r", "\n"), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				j.add(a, l)
			}
		}
		return err
	}
	enter := func() error {
		if err := pin(20, true); err != nil {
			return err
		}
		pin(21, false)
		time.Sleep(100 * time.Millisecond)
		pin(21, true)
		time.Sleep(500 * time.Millisecond)
		return nil
	}
	leave := func() {
		pin(20, false)
		pin(21, false)
		time.Sleep(100 * time.Millisecond)
		pin(21, true)
	}

	step("stopping the radio core")
	system.Systemctl("stop", "ce-mmdvmhost")
	defer func() {
		leave()
		time.Sleep(time.Second)
		system.Systemctl("start", "ce-mmdvmhost")
		j.add(a, "radio core started again")
	}()

	step("entering the STM32 bootloader")
	if err := enter(); err != nil {
		fail("bootloader", fmt.Errorf("pinctrl: %v", err))
		return
	}
	backup := filepath.Join(a.dataDir, "firmware-backup-"+time.Now().Format("20060102-150405")+".bin")
	step("backing up the current firmware to " + backup)
	if err := run("stm32flash", "-r", backup, port); err != nil {
		fail("backup", err)
		return
	}
	j.mu.Lock()
	j.Backup = backup
	j.mu.Unlock()
	leave()
	time.Sleep(300 * time.Millisecond)
	enter()

	step("writing " + img.File + " (" + img.Version + ")")
	if err := run("stm32flash", "-v", "-w", filepath.Join(dir, img.File), "-g", "0x0", port); err != nil {
		fail("write", err)
		return
	}
	j.mu.Lock()
	j.Running, j.OK, j.Step = false, true, "done"
	j.mu.Unlock()
	j.add(a, "firmware written and verified")
}

func (a *app) modemFWRoutes(mux *http.ServeMux, readJSON func(http.ResponseWriter, *http.Request, any) bool) {
	job := &fwJob{}
	mux.HandleFunc("GET /api/modem/firmware", a.admin(func(w http.ResponseWriter, r *http.Request) {
		desc := a.modemDesc()
		board, ver, tcxo := modemBoard(desc)
		m17, _ := m17Firmware(desc)
		job.mu.Lock()
		j := map[string]any{"running": job.Running, "step": job.Step, "ok": job.OK, "error": job.Error,
			"log": append([]string(nil), job.Log...), "backup": job.Backup}
		job.mu.Unlock()
		_, errFlash := exec.LookPath("stm32flash")
		writeJSON(w, map[string]any{"modem": desc, "board": board, "version": ver, "tcxo": tcxo, "m17": m17,
			"port": a.cfg.Get().Modem.Port, "images": a.fwImages(), "tool": errFlash == nil, "job": j})
	}))
	mux.HandleFunc("POST /api/modem/firmware", a.admin(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			File    string `json:"file"`
			Confirm string `json:"confirm"` // must be "FLASH"
			Force   bool   `json:"force"`   // flash an image made for another board/TCXO
		}
		if !readJSON(w, r, &req) {
			return
		}
		if req.Confirm != "FLASH" {
			http.Error(w, `type FLASH to confirm`, 400)
			return
		}
		if !strings.HasPrefix(a.cfg.Get().Modem.Port, "/dev/ttyAMA") && !strings.HasPrefix(a.cfg.Get().Modem.Port, "/dev/serial") {
			http.Error(w, "only GPIO hats on the Pi UART can be flashed here", 400)
			return
		}
		var img *fwImage
		for _, x := range a.fwImages() {
			if x.File == req.File {
				x := x
				img = &x
			}
		}
		if img == nil {
			http.Error(w, "unknown image", 400)
			return
		}
		if !img.Match && !req.Force {
			http.Error(w, "this image is for "+img.Board+" "+img.TCXO+" MHz, not for the modem connected now", 400)
			return
		}
		job.mu.Lock()
		if job.Running {
			job.mu.Unlock()
			http.Error(w, "already flashing", 409)
			return
		}
		job.Running, job.OK, job.Error, job.Log, job.At, job.Backup = true, false, "", nil, time.Now(), ""
		job.mu.Unlock()
		go a.flashModem(*img, job)
		writeJSON(w, map[string]any{"started": true})
	}))
}
