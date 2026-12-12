// Package config keeps the hotspot settings (one JSON file) and writes the configuration files of
// MMDVM-Host and DMRGateway from them. The .ini files are generated, never edited by hand.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type Network struct {
	Name     string `json:"name"` // shown to the user, e.g. "BrandMeister 7242 Brazil"
	Kind     string `json:"kind"` // brandmeister | tgif | freedmr | systemx | adn | dmrplus | custom
	Address  string `json:"address"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	Options  string `json:"options,omitempty"` // RPTO string for FreeDMR-style networks
	ID       int    `json:"id,omitempty"`      // DMR ID used on this network (with hotspot suffix)
	Enabled  bool   `json:"enabled"`
}

type Modem struct {
	Port      string `json:"port"`
	Speed     int    `json:"speed"`
	TXInvert  bool   `json:"tx_invert"`
	RXInvert  bool   `json:"rx_invert"`
	PTTInvert bool   `json:"ptt_invert"`
	TXDelay   int    `json:"tx_delay"`
	RXOffset  int    `json:"rx_offset"`
	TXOffset  int    `json:"tx_offset"`
	RXLevel   int    `json:"rx_level"`
	TXLevel   int    `json:"tx_level"`
	RFLevel   int    `json:"rf_level"`
}

type Display struct {
	Type    string `json:"type"` // none | ssd1306 | sh1106
	Bus     int    `json:"bus"`
	Address int    `json:"address"`
	Rotate  bool   `json:"rotate"`
	Bright  int    `json:"brightness"`
}

// XLX is the DMR link to an XLX reflector through DMRGateway (TG 6 by default, module change by
// private call to 64000+module).
type XLX struct {
	Enabled bool   `json:"enabled"`
	Startup int    `json:"startup"` // reflector number, e.g. 493
	Module  string `json:"module"`  // A-Z
	TG      int    `json:"tg"`      // talkgroup that carries the XLX (default 6)
}

// Announce speaks the callsign of the station that just talked, on the radio only (not to the
// network), from the DMR voice clips of DMRGateway (AMBE+2, letters and digits).
type Announce struct {
	Enabled bool   `json:"enabled"`
	Lang    string `json:"lang"`     // pt_PT | en_GB
	MinSec  int    `json:"min_sec"`  // only after calls at least this long (0 = 5 s)
	FavOnly bool   `json:"fav_only"` // only favorites (Notify.Favorites)
}

// CrossMode bridges C4FM (YSF, room 00002 of YSFGateway) and one BrandMeister talkgroup, with no
// vocoder: both carry AMBE+2. It logs in to BrandMeister as an extra hotspot of yours.
type CrossMode struct {
	Enabled bool `json:"enabled"`
	TG      int  `json:"tg"`     // BrandMeister talkgroup heard and spoken on (static on that device)
	Suffix  int  `json:"suffix"` // hotspot suffix of the bridge device, e.g. 16 -> 724546516 (0 = 16)
}

// BridgeID is the DMR ID the cross-mode logs in with.
func (s Settings) BridgeID() int {
	suf := s.CrossMode.Suffix
	if suf <= 0 || suf > 99 {
		suf = 16
	}
	return s.DMRID*100 + suf
}

// Notify says who hears about traffic, and when: Telegram, plus the browser (favorites).
type Notify struct {
	Telegram  bool   `json:"telegram"`
	BotToken  string `json:"bot_token,omitempty"` // from @BotFather, secret
	ChatID    string `json:"chat_id"`
	TGs       string `json:"tgs"`       // comma separated talkgroups/reflectors to report; empty = all
	Favorites string `json:"favorites"` // callsigns always reported, and highlighted in the browser
	MinSec    int    `json:"min_sec"`   // shorter calls are ignored (0 = 3 s)
	AtStart   bool   `json:"at_start"`  // report when the call starts instead of when it ends
	Own       bool   `json:"own"`       // also report your own transmissions
	Quiet     string `json:"quiet"`     // "23:00-07:00": no Telegram in this window (favorites too)
}

// SchedItem keeps one static talkgroup on BrandMeister during a weekly window.
type SchedItem struct {
	Days string `json:"days"` // "1-5", "0,6" or "" for every day (0 = Sunday)
	From string `json:"from"` // "07:00"
	To   string `json:"to"`   // "09:30"; To < From crosses midnight
	TG   int    `json:"tg"`
}

// TGPlan automates talkgroups on BrandMeister (it needs the API key).
type TGPlan struct {
	Schedule []SchedItem `json:"schedule"`
	FollowRF bool        `json:"follow_rf"` // one TG at a time: the TG you key up becomes the only static
	IdleMin  int         `json:"idle_min"`  // drop dynamic TGs after this many minutes without traffic
}

func (s Settings) rfHang() int {
	if s.RFModeHang <= 0 {
		return 300
	}
	return s.RFModeHang
}

func (s Settings) netHang() int {
	if s.NetModeHang <= 0 {
		return 5
	}
	return s.NetModeHang
}

func (s Settings) selfOnly() int { return b01(!s.OpenAccess) }

type Settings struct {
	Callsign    string    `json:"callsign"`
	DMRID       int       `json:"dmr_id"`
	RXFreq      int       `json:"rx_freq"` // Hz
	TXFreq      int       `json:"tx_freq"` // Hz
	ColorCode   int       `json:"color_code"`
	Duplex      bool      `json:"duplex"`
	Power       int       `json:"power_w"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	Height      int       `json:"height_m"`
	Location    string    `json:"location"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Timeout     int       `json:"timeout_s"`
	CWID        bool      `json:"cw_id"`
	Modem       Modem     `json:"modem"`
	DMR         bool      `json:"dmr"`
	Networks    []Network `json:"networks"`
	Modes       Modes     `json:"modes"`
	OpenAccess  bool      `json:"open_access"`   // false = only your own ID may key up the hotspot (SelfOnly)
	RFModeHang  int       `json:"rf_mode_hang"`  // s the hotspot stays in a mode after you talk (0 = 300)
	NetModeHang int       `json:"net_mode_hang"` // s after network traffic (0 = 5)
	XLX         XLX       `json:"xlx"`
	BMAPIKey    string    `json:"bm_api_key,omitempty"` // BrandMeister SelfCare API key (secret)
	Display     Display   `json:"display"`
	Language    string    `json:"language"`
	MQTTName    string    `json:"mqtt_name"`
	Notify      Notify    `json:"notify"`
	TGPlan      TGPlan    `json:"tg_plan"`
	Announce    Announce  `json:"announce"`
	CrossMode   CrossMode `json:"cross_mode"`
	Metrics     bool      `json:"metrics"` // /metrics for Prometheus, without login (counts only)
}

func Defaults() Settings {
	return Settings{
		Callsign: "N0CALL", RXFreq: 433000000, TXFreq: 433000000, ColorCode: 1, Power: 1,
		Location: "", Description: "QRV Hotspot", URL: "https://hotspot.moretes.com", Timeout: 180,
		Modem: Modem{Port: "/dev/ttyAMA0", Speed: 115200, TXInvert: true, TXDelay: 100,
			RXLevel: 50, TXLevel: 50, RFLevel: 100},
		DMR:      true,
		Modes:    defaultModes(),
		Display:  Display{Type: "ssd1306", Bus: 1, Address: 0x3c, Rotate: true, Bright: 128},
		Language: "en", MQTTName: "mmdvm",
	}
}

var callRe = regexp.MustCompile(`^[A-Z0-9]{3,8}$`)
var dstarRefRe = regexp.MustCompile(`^(REF|XRF|DCS|XLX)[0-9A-Z]{3} ?[A-Z]$`)

// ShareDir holds read-only data shipped with the gateways (FCS rooms, D-Star audio).
var ShareDir = "/opt/ce-pi/share"

// LogDir is where ce-pid keeps the daily logs; M17Gateway writes its own file there.
var LogDir = "/var/log/qrv"

// Validate refuses values that would make MMDVM-Host refuse to start or transmit out of band.
func (s *Settings) Validate() error {
	s.Callsign = strings.ToUpper(strings.TrimSpace(s.Callsign))
	if !callRe.MatchString(s.Callsign) {
		return errors.New("callsign: 3 to 8 letters and digits")
	}
	if s.DMRID != 0 && (s.DMRID < 1000000 || s.DMRID > 999999999) {
		return errors.New("DMR ID: 7 digits (9 with a hotspot suffix)")
	}
	for _, f := range []int{s.RXFreq, s.TXFreq} {
		if !(f >= 144000000 && f <= 148000000) && !(f >= 219000000 && f <= 225000000) &&
			!(f >= 420000000 && f <= 475000000) && !(f >= 842000000 && f <= 950000000) {
			return fmt.Errorf("frequency %d Hz outside the modem bands", f)
		}
	}
	if s.ColorCode < 0 || s.ColorCode > 15 {
		return errors.New("colour code: 0 to 15")
	}
	if s.Timeout < 0 || s.Timeout > 3600 {
		return errors.New("timeout: 0 to 3600 s")
	}
	m := &s.Modes
	if m.DStar.Enabled {
		if len(s.Callsign) > 7 {
			return errors.New("D-Star: callsign up to 7 characters")
		}
		m.DStar.Module = strings.ToUpper(strings.TrimSpace(m.DStar.Module))
		if m.DStar.Module == "" {
			m.DStar.Module = "B"
		}
		if !strings.Contains("ABCD", m.DStar.Module) || len(m.DStar.Module) != 1 {
			return errors.New("D-Star: module A, B, C or D")
		}
		if r := strings.TrimSpace(m.DStar.Reflector); r != "" && !dstarRefRe.MatchString(strings.ToUpper(r)) {
			return errors.New("D-Star: reflector like REF001 C, XLX307 B or DCS002 S")
		}
	}
	if m.P25.Enabled && (m.P25.NAC < 0 || m.P25.NAC > 4095) {
		return errors.New("P25: NAC 0 to 4095")
	}
	if m.NXDN.Enabled && (m.NXDN.RAN < 0 || m.NXDN.RAN > 63) {
		return errors.New("NXDN: RAN 0 to 63")
	}
	if m.POCSAG.Enabled {
		f := m.POCSAG.Frequency
		if !(f >= 144000000 && f <= 148000000) && !(f >= 420000000 && f <= 475000000) {
			return errors.New("POCSAG: frequency outside the modem bands")
		}
	}
	if m.M17.Enabled {
		if m.M17.CAN < 0 || m.M17.CAN > 15 {
			return errors.New("M17: CAN 0 to 15")
		}
		if r := strings.TrimSpace(m.M17.Reflector); r != "" && M17Startup(r) == "" {
			return errors.New("M17: reflector like M17-M17 C")
		}
		if len(s.Callsign) > 9 {
			return errors.New("M17: callsign up to 9 characters")
		}
	}
	if (m.P25.Enabled || m.NXDN.Enabled || m.YSF.Enabled) && s.DMRID == 0 {
		return errors.New("YSF, P25 and NXDN need your DMR ID")
	}
	return nil
}

type Store struct {
	mu   sync.Mutex
	path string
	s    Settings
}

func Load(path string) (*Store, error) {
	st := &Store{path: path, s: Defaults()}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	return st, json.Unmarshal(b, &st.s)
}

func (st *Store) Get() Settings {
	st.mu.Lock()
	defer st.mu.Unlock()
	s := st.s
	s.Networks = append([]Network(nil), st.s.Networks...)
	return s
}

func (st *Store) Save(s Settings) error {
	if err := s.Validate(); err != nil {
		return err
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	b, _ := json.MarshalIndent(s, "", "  ")
	os.MkdirAll(filepath.Dir(st.path), 0o755)
	tmp := st.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, st.path); err != nil {
		return err
	}
	st.s = s
	return nil
}

// Public hides secrets for the web app; an empty password on save keeps the stored one.
func Public(s Settings) Settings {
	s.Networks = append([]Network(nil), s.Networks...)
	for i := range s.Networks {
		if s.Networks[i].Password != "" {
			s.Networks[i].Password = "********"
		}
	}
	if s.Modes.POCSAG.AuthKey != "" {
		s.Modes.POCSAG.AuthKey = "********"
	}
	if s.BMAPIKey != "" {
		s.BMAPIKey = "********"
	}
	if s.Notify.BotToken != "" {
		s.Notify.BotToken = "********"
	}
	return s
}

func MergeSecrets(newS, old Settings) Settings {
	if k := newS.Modes.POCSAG.AuthKey; k == "********" || k == "" {
		newS.Modes.POCSAG.AuthKey = old.Modes.POCSAG.AuthKey
	}
	if newS.BMAPIKey == "********" {
		newS.BMAPIKey = old.BMAPIKey
	}
	if k := newS.Notify.BotToken; k == "********" || k == "" {
		newS.Notify.BotToken = old.Notify.BotToken
	}
	for i, n := range newS.Networks {
		if n.Password == "********" || n.Password == "" {
			for _, o := range old.Networks {
				if o.Name == n.Name && o.Address == n.Address {
					newS.Networks[i].Password = o.Password
				}
			}
		}
	}
	return newS
}

func b01(b bool) int {
	if b {
		return 1
	}
	return 0
}

type ini struct{ strings.Builder }

func (w *ini) sec(name string)    { fmt.Fprintf(&w.Builder, "\n[%s]\n", name) }
func (w *ini) kv(k string, v any) { fmt.Fprintf(&w.Builder, "%s=%v\n", k, v) }
func (w *ini) comment(c string)   { fmt.Fprintf(&w.Builder, "# %s\n", c) }

const header = "Generated by ce-pid (QRV Hotspot). Edits here are overwritten: change the settings in the web app."

// MMDVMHostINI writes the MMDVM-Host configuration (upstream, MQTT-only build).
func MMDVMHostINI(s Settings, dataDir string) string {
	var w ini
	w.comment(header)
	w.sec("General")
	w.kv("Callsign", s.Callsign)
	w.kv("Id", s.DMRID)
	w.kv("Timeout", s.Timeout)
	w.kv("Duplex", b01(s.Duplex))
	w.kv("RFModeHang", s.rfHang())
	w.kv("NetModeHang", s.netHang())
	w.kv("Daemon", 0)
	if CoreBinary(s) == "MMDVM-Host-M17" {
		// The 2025 core with M17 reads the frequencies from [Info]; the current one from [Modem].
		w.comment("for MMDVM-Host-M17 (2025 build): frequencies are read here")
		w.sec("Info")
		w.kv("RXFrequency", s.RXFreq)
		w.kv("TXFrequency", s.TXFreq)
		w.kv("Power", s.Power)
		w.kv("Latitude", s.Latitude)
		w.kv("Longitude", s.Longitude)
		w.kv("Height", s.Height)
		w.kv("Location", oneLine(s.Location))
		w.kv("Description", oneLine(s.Description))
		w.kv("URL", s.URL)
	}
	w.sec("Log")
	w.kv("MQTTLevel", 2)
	w.kv("DisplayLevel", 0)
	w.sec("MQTT")
	w.kv("Host", "127.0.0.1")
	w.kv("Port", 1883)
	w.kv("Auth", 0)
	w.kv("Keepalive", 60)
	w.kv("Name", s.MQTTName)
	w.sec("CW Id")
	w.kv("Enable", b01(s.CWID))
	w.kv("Time", 10)
	w.sec("DMR Id Lookup")
	w.kv("File", filepath.Join(dataDir, "DMRIds.dat"))
	w.kv("Time", 24)
	w.sec("NXDN Id Lookup")
	w.kv("File", filepath.Join(dataDir, "NXDN.csv"))
	w.kv("Time", 24)
	w.sec("Modem")
	w.kv("Protocol", "uart")
	w.kv("UARTPort", s.Modem.Port)
	w.kv("UARTSpeed", s.Modem.Speed)
	w.kv("RXFrequency", s.RXFreq)
	w.kv("TXFrequency", s.TXFreq)
	w.kv("TXInvert", b01(s.Modem.TXInvert))
	w.kv("RXInvert", b01(s.Modem.RXInvert))
	w.kv("PTTInvert", b01(s.Modem.PTTInvert))
	w.kv("TXDelay", s.Modem.TXDelay)
	w.kv("RXOffset", s.Modem.RXOffset)
	w.kv("TXOffset", s.Modem.TXOffset)
	w.kv("DMRDelay", 0)
	w.kv("RXLevel", s.Modem.RXLevel)
	w.kv("TXLevel", s.Modem.TXLevel)
	w.kv("RXDCOffset", 0)
	w.kv("TXDCOffset", 0)
	w.kv("RFLevel", s.Modem.RFLevel)
	w.kv("RSSIMappingFile", filepath.Join(dataDir, "RSSI.dat"))
	w.kv("UseCOSAsLockout", 0)
	w.kv("Trace", 0)
	w.kv("Debug", 0)
	w.sec("Transparent Data")
	w.kv("Enable", 0)
	m := s.Modes
	w.sec("D-Star")
	w.kv("Enable", b01(m.DStar.Enabled))
	mod := m.DStar.Module
	if mod == "" {
		mod = "B"
	}
	w.kv("Module", mod)
	w.kv("SelfOnly", s.selfOnly())
	w.kv("AckReply", 1)
	w.kv("AckTime", 750)
	w.kv("AckMessage", 0)
	w.kv("ErrorReply", 1)
	w.kv("RemoteGateway", 0)
	w.kv("WhiteList", "")
	w.sec("DMR")
	w.kv("Enable", b01(s.DMR))
	w.kv("Beacons", 0)
	w.kv("ColorCode", s.ColorCode)
	w.kv("SelfOnly", s.selfOnly())
	w.kv("EmbeddedLCOnly", 0)
	w.kv("DumpTAData", 1)
	w.kv("TalkerAlias", 1)
	w.kv("CallHang", 3)
	w.kv("TXHang", 4)
	w.kv("Protect", 0)
	w.sec("DMR Trunking")
	w.kv("Enable", 0)
	w.sec("System Fusion")
	w.kv("Enable", b01(m.YSF.Enabled))
	w.kv("LowDeviation", 0)
	w.kv("SelfOnly", s.selfOnly())
	w.kv("TXHang", 4)
	w.kv("RemoteGateway", 0)
	w.sec("P25")
	w.kv("Enable", b01(m.P25.Enabled))
	w.kv("NAC", m.P25.NAC)
	w.kv("SelfOnly", s.selfOnly())
	w.kv("OverrideUIDCheck", 0)
	w.kv("RemoteGateway", 0)
	w.kv("TXHang", 5)
	w.sec("NXDN")
	w.kv("Enable", b01(m.NXDN.Enabled))
	w.kv("RAN", m.NXDN.RAN)
	w.kv("SelfOnly", s.selfOnly())
	w.kv("RemoteGateway", 0)
	w.kv("TXHang", 5)
	w.sec("M17")
	w.kv("Enable", b01(m.M17.Enabled))
	w.kv("CAN", m.M17.CAN)
	w.kv("SelfOnly", s.selfOnly())
	w.kv("TXHang", 5)
	pocsag := m.POCSAG.Enabled && m.POCSAG.AuthKey != ""
	w.sec("POCSAG")
	w.kv("Enable", b01(pocsag))
	w.kv("Frequency", m.POCSAG.Frequency)
	w.sec("FM")
	w.kv("Enable", 0)
	w.sec("AX.25")
	w.kv("Enable", 0)
	w.sec("D-Star Network")
	w.kv("Enable", b01(m.DStar.Enabled))
	w.kv("LocalAddress", "127.0.0.1")
	w.kv("LocalPort", 20011)
	w.kv("GatewayAddress", "127.0.0.1")
	w.kv("GatewayPort", 20010)
	w.kv("Debug", 0)
	w.sec("DMR Network")
	w.kv("Enable", b01(s.DMR))
	w.kv("LocalAddress", "127.0.0.1")
	if s.DMRProxy() {
		w.comment("through ce-pid (voice announcements): see cmd/ce-pid/dmrproxy.go")
		w.kv("LocalPort", 62034)
		w.kv("GatewayAddress", "127.0.0.1")
		w.kv("GatewayPort", 62033)
	} else {
		w.kv("LocalPort", 62032)
		w.kv("GatewayAddress", "127.0.0.1")
		w.kv("GatewayPort", 62031)
	}
	w.kv("Jitter", 360)
	w.kv("Slot1", b01(s.Duplex))
	w.kv("Slot2", 1)
	w.kv("Debug", 0)
	net := func(name string, on bool, local, gw int) {
		w.sec(name)
		w.kv("Enable", b01(on))
		w.kv("LocalAddress", "127.0.0.1")
		w.kv("LocalPort", local)
		w.kv("GatewayAddress", "127.0.0.1")
		w.kv("GatewayPort", gw)
		if name == "NXDN Network" {
			w.kv("Protocol", "Icom")
			w.kv("Jitter", 320)
		}
		w.kv("Debug", 0)
	}
	net("System Fusion Network", m.YSF.Enabled, 3200, 4200)
	net("P25 Network", m.P25.Enabled, 32010, 42020)
	net("NXDN Network", m.NXDN.Enabled, 14021, 14020)
	net("M17 Network", m.M17.Enabled, 17011, 17010)
	net("POCSAG Network", pocsag, 3800, 4800)
	w.sec("FM Network")
	w.kv("Enable", 0)
	w.sec("Lock File")
	w.kv("Enable", 0)
	w.kv("File", "/tmp/MMDVM_Active.lck")
	w.sec("Remote Control")
	w.kv("Enable", 1)
	return w.String()
}

// DMRGatewayINI writes the DMRGateway configuration: up to five networks, the first enabled one
// carries everything (simplex hotspot: all talkgroups on slot 2).
func DMRGatewayINI(s Settings, dataDir string) string {
	var w ini
	w.comment(header)
	w.sec("General")
	w.kv("Id", s.DMRID)
	w.kv("Timeout", 10)
	w.kv("RptAddress", "127.0.0.1")
	w.kv("RptPort", 62032)
	w.kv("LocalAddress", "127.0.0.1")
	w.kv("LocalPort", 62031)
	w.kv("RuleTrace", 0)
	w.kv("Daemon", 0)
	w.kv("Debug", 0)
	w.sec("Log")
	w.kv("DisplayLevel", 0)
	w.kv("MQTTLevel", 2)
	w.sec("Voice")
	w.kv("Enabled", 0)
	w.sec("Info")
	w.kv("Callsign", s.Callsign)
	w.kv("RXFrequency", s.RXFreq)
	w.kv("TXFrequency", s.TXFreq)
	w.kv("Power", s.Power)
	w.kv("ColorCode", s.ColorCode)
	w.kv("Duplex", b01(s.Duplex))
	w.kv("Slot1", b01(s.Duplex))
	w.kv("Slot2", 1)
	w.kv("Latitude", s.Latitude)
	w.kv("Longitude", s.Longitude)
	w.kv("Height", s.Height)
	w.kv("Location", strings.ReplaceAll(s.Location, "\n", " "))
	w.kv("Description", strings.ReplaceAll(s.Description, "\n", " "))
	w.kv("URL", s.URL)
	w.sec("XLX Network")
	w.kv("Enabled", b01(s.XLX.Enabled))
	w.kv("File", filepath.Join(dataDir, "XLXHosts.txt"))
	w.kv("Port", 62030)
	w.kv("Password", "passw0rd")
	w.kv("ReloadTime", 60)
	w.kv("Slot", 2)
	tg := s.XLX.TG
	if tg == 0 {
		tg = 6
	}
	w.kv("TG", tg)
	w.kv("Base", 64000)
	if s.XLX.Startup > 0 {
		w.kv("Startup", fmt.Sprintf("%03d", s.XLX.Startup))
	}
	if m := strings.ToUpper(strings.TrimSpace(s.XLX.Module)); m != "" {
		w.kv("Module", m)
	}
	w.kv("Relink", 60)
	w.kv("UserControl", 1)
	w.kv("Debug", 0)
	n := 0
	for _, net := range s.Networks {
		if n == 5 {
			break
		}
		n++
		w.sec(fmt.Sprintf("DMR Network %d", n))
		w.kv("Enabled", b01(net.Enabled))
		w.kv("Name", strings.ReplaceAll(net.Name, " ", "_"))
		w.kv("Address", net.Address)
		w.kv("Port", net.Port)
		w.kv("Password", net.Password)
		if net.ID != 0 {
			w.kv("Id", net.ID)
		}
		if net.Options != "" {
			w.kv("Options", net.Options)
		}
		w.kv("Location", 1)
		w.kv("Debug", 0)
		if n == 1 {
			w.kv("PassAllTG", 1)
			w.kv("PassAllTG", 2)
			w.kv("PassAllPC", 1)
			w.kv("PassAllPC", 2)
		} else {
			// Extra networks get a prefix: TG 8xxxxxx etc. Kept simple: prefix n000000.
			p := n * 1000000
			w.kv("TGRewrite", fmt.Sprintf("2,%d,2,1,999999", p+1))
			w.kv("PCRewrite", fmt.Sprintf("2,%d,2,1,999999", p+1))
			w.kv("SrcRewrite", fmt.Sprintf("2,1,2,%d,999999", p+1))
		}
	}
	w.sec("GPSD")
	w.kv("Enable", 0)
	w.sec("MQTT")
	w.kv("Host", "127.0.0.1")
	w.kv("Port", 1883)
	w.kv("Keepalive", 60)
	w.kv("Auth", 0)
	w.kv("Name", "dmr-gateway")
	w.sec("Dynamic TG Control")
	w.kv("Enable", 1)
	w.sec("Remote Commands")
	w.kv("Enable", 1)
	return w.String()
}

// Write renders both files atomically. Returns which files changed.
func Write(s Settings, etcDir, dataDir string) ([]string, error) {
	files := map[string]string{
		filepath.Join(etcDir, "mmdvmhost.ini"):     MMDVMHostINI(s, dataDir),
		filepath.Join(etcDir, "dmrgateway.ini"):    DMRGatewayINI(s, dataDir),
		filepath.Join(etcDir, "ysfgateway.ini"):    YSFGatewayINI(s, dataDir, ShareDir),
		filepath.Join(etcDir, "p25gateway.ini"):    P25GatewayINI(s, dataDir),
		filepath.Join(etcDir, "nxdngateway.ini"):   NXDNGatewayINI(s, dataDir),
		filepath.Join(etcDir, "dapnetgateway.ini"): DAPNETGatewayINI(s),
		filepath.Join(etcDir, "aprsgateway.ini"):   APRSGatewayINI(s),
		filepath.Join(etcDir, "dstargateway.ini"):  DStarGatewayINI(s, dataDir, ShareDir),
		filepath.Join(etcDir, "m17gateway.ini"):    M17GatewayINI(s, dataDir, ShareDir, LogDir),
		// which radio core ce-mmdvmhost.service runs: the M17 build only while M17 is on
		filepath.Join(etcDir, "core.env"): "CORE=/opt/ce-pi/bin/" + CoreBinary(s) + "\n",
	}
	var changed []string
	for p, body := range files {
		old, _ := os.ReadFile(p)
		if string(old) == body {
			continue
		}
		if err := os.WriteFile(p+".tmp", []byte(body), 0o600); err != nil {
			return changed, err
		}
		if err := os.Rename(p+".tmp", p); err != nil {
			return changed, err
		}
		changed = append(changed, filepath.Base(p))
	}
	return changed, nil
}

// CoreBinary is the MMDVM-Host build for these settings.
func CoreBinary(s Settings) string {
	if s.Modes.M17.Enabled {
		return "MMDVM-Host-M17"
	}
	return "MMDVM-Host"
}

// DMRProxy tells whether ce-pid sits between MMDVM-Host and DMRGateway.
func (s Settings) DMRProxy() bool { return s.DMR && s.Announce.Enabled }
