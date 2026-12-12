package config

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Modes holds everything beyond DMR. Each mode has the MMDVM-Host side (enable + RF parameters) and
// one upstream G4KLX gateway that links it to a network. An MMDVM_HS hat (ADF7021) handles D-Star,
// DMR, YSF, P25, NXDN and POCSAG; FM and AX.25 need a full MMDVM board and are left out on purpose.
type Modes struct {
	DStar  DStar  `json:"dstar"`
	YSF    YSF    `json:"ysf"`
	P25    P25    `json:"p25"`
	NXDN   NXDN   `json:"nxdn"`
	POCSAG POCSAG `json:"pocsag"`
	APRS   APRS   `json:"aprs"`
	M17    M17    `json:"m17"`
}

// M17 needs a modem firmware with M17 (MMDVM_HS 1.6 or newer) and the M17 build of the radio core:
// G4KLX took M17 out of MMDVM-Host in 2025, so QRV ships the last official build that has it
// (MMDVM-Host-M17) and runs it only while M17 is on.
type M17 struct {
	Enabled   bool   `json:"enabled"`
	CAN       int    `json:"can"`       // Channel Access Number 0..15
	Reflector string `json:"reflector"` // startup reflector and module, e.g. "M17-M17 C"; empty = none
	Revert    bool   `json:"revert"`    // go back to the startup reflector after inactivity
}

type DStar struct {
	Enabled   bool   `json:"enabled"`
	Module    string `json:"module"`    // A/B/C/D: B is the usual 70 cm hotspot module
	Reflector string `json:"reflector"` // e.g. "REF001 C", "XLX307 B", "DCS002 S", empty = none
	IrcDDB    bool   `json:"ircddb"`    // callsign routing over ircDDB (openquad.net)
}

type YSF struct {
	Enabled    bool   `json:"enabled"`
	Startup    string `json:"startup"` // reflector designator or name, e.g. "Brazil" or "00460"; FCS: "FCS00490"
	Revert     bool   `json:"revert"`  // go back to the startup reflector after inactivity
	Inactive   int    `json:"inactivity_min"`
	WiresXPass bool   `json:"wiresx_passthrough"`
}

type P25 struct {
	Enabled bool   `json:"enabled"`
	NAC     int    `json:"nac"`    // 293 is the common hotspot NAC
	Static  string `json:"static"` // comma separated talkgroups linked at start, e.g. "10200"
}

type NXDN struct {
	Enabled bool   `json:"enabled"`
	RAN     int    `json:"ran"`
	Static  string `json:"static"` // comma separated talkgroups, e.g. "65000"
}

type POCSAG struct {
	Enabled   bool   `json:"enabled"`
	Frequency int    `json:"frequency"` // Hz, DAPNET uses 439.9875 MHz in most of the world
	Server    string `json:"server"`
	AuthKey   string `json:"auth_key"` // from hampager.de, secret
}

type APRS struct {
	Enabled  bool   `json:"enabled"`
	Server   string `json:"server"`
	Suffix   string `json:"suffix"` // SSID shown on aprs.fi, e.g. "Y" for YSF, default per mode
	Passcode int    `json:"passcode,omitempty"`
}

func defaultModes() Modes {
	return Modes{
		DStar:  DStar{Module: "B", IrcDDB: true},
		YSF:    YSF{Inactive: 10},
		P25:    P25{NAC: 293},
		NXDN:   NXDN{RAN: 1},
		POCSAG: POCSAG{Frequency: 439987500, Server: "dapnet.afu.rwth-aachen.de"},
		APRS:   APRS{Server: "rotate.aprs2.net"},
	}
}

// APRSPasscode is the public APRS-IS hash of a callsign (no secret involved).
func APRSPasscode(call string) int {
	call = strings.ToUpper(strings.SplitN(call, "-", 2)[0])
	h := 0x73e2
	for i := 0; i+1 < len(call); i += 2 {
		h ^= int(call[i]) << 8
		h ^= int(call[i+1])
	}
	if len(call)%2 == 1 {
		h ^= int(call[len(call)-1]) << 8
	}
	return h & 0x7fff
}

// Unit names, mode by mode. ce-mmdvmhost and ce-pid always run.
func GatewayUnits(s Settings) (on, off []string) {
	add := func(cond bool, u string) {
		if cond {
			on = append(on, u)
		} else {
			off = append(off, u)
		}
	}
	add(s.DMR, "ce-dmrgateway")
	add(s.Modes.DStar.Enabled, "ce-dstargateway")
	add(s.Modes.YSF.Enabled, "ce-ysfgateway")
	add(s.Modes.YSF.Enabled, "ce-ysfparrot")
	add(s.Modes.P25.Enabled, "ce-p25gateway")
	add(s.Modes.P25.Enabled, "ce-p25parrot")
	add(s.Modes.NXDN.Enabled, "ce-nxdngateway")
	add(s.Modes.NXDN.Enabled, "ce-nxdnparrot")
	add(s.Modes.POCSAG.Enabled && s.Modes.POCSAG.AuthKey != "", "ce-dapnetgateway")
	add(s.Modes.APRS.Enabled, "ce-aprsgateway")
	add(s.Modes.M17.Enabled, "ce-m17gateway")
	return
}

func mqttSection(w *ini, name string) {
	w.sec("MQTT")
	w.kv("Address", "127.0.0.1")
	w.kv("Port", 1883)
	w.kv("Keepalive", 60)
	w.kv("Auth", 0)
	w.kv("Name", name)
}

func logSection(w *ini) {
	w.sec("Log")
	w.kv("DisplayLevel", 0)
	w.kv("MQTTLevel", 2)
}

func infoSection(w *ini, s Settings, withPower bool) {
	w.sec("Info")
	w.kv("RXFrequency", s.RXFreq)
	w.kv("TXFrequency", s.TXFreq)
	if withPower {
		w.kv("Power", s.Power)
	}
	w.kv("Latitude", s.Latitude)
	w.kv("Longitude", s.Longitude)
	w.kv("Height", s.Height)
	w.kv("Name", oneLine(s.Location))
	w.kv("Description", oneLine(s.Description))
}

func aprsSection(w *ini, s Settings, suffix string) {
	w.sec("APRS")
	w.kv("Enable", b01(s.Modes.APRS.Enabled))
	w.kv("Description", oneLine(s.Description))
	w.kv("Suffix", suffix)
}

func oneLine(v string) string { return strings.ReplaceAll(strings.ReplaceAll(v, "\n", " "), "\r", " ") }

// YSFGatewayINI: System Fusion and FCS reflectors.
func YSFGatewayINI(s Settings, dataDir, shareDir string) string {
	var w ini
	w.comment(header)
	w.sec("General")
	w.kv("Callsign", s.Callsign)
	w.kv("Suffix", "RPT")
	w.kv("Id", s.DMRID)
	w.kv("RptAddress", "127.0.0.1")
	w.kv("RptPort", 3200)
	w.kv("LocalAddress", "127.0.0.1")
	w.kv("LocalPort", 4200)
	w.kv("WiresXCommandPassthrough", b01(s.Modes.YSF.WiresXPass))
	w.kv("Debug", 0)
	w.kv("Daemon", 0)
	infoSection(&w, s, true)
	logSection(&w)
	aprsSection(&w, s, "Y")
	mqttSection(&w, "ysf-gateway")
	w.sec("Network")
	if st := strings.TrimSpace(s.Modes.YSF.Startup); st != "" {
		w.kv("Startup", st)
	}
	inact := s.Modes.YSF.Inactive
	if inact <= 0 {
		inact = 10
	}
	w.kv("InactivityTimeout", inact)
	w.kv("Revert", b01(s.Modes.YSF.Revert))
	w.kv("Debug", 0)
	w.sec("YSF Network")
	w.kv("Enable", 1)
	w.kv("Port", 42000)
	w.kv("Hosts", filepath.Join(dataDir, "YSFHosts.json"))
	w.kv("ReloadTime", 60)
	w.kv("ParrotAddress", "127.0.0.1")
	w.kv("ParrotPort", 42012)
	if s.CrossMode.Enabled {
		// Room 00002 "YSF2DMR" of YSFGateway: ce-pid answers there and bridges to BrandMeister.
		w.kv("YSF2DMRAddress", "127.0.0.1")
		w.kv("YSF2DMRPort", 42013)
	}
	w.sec("FCS Network")
	w.kv("Enable", 1)
	w.kv("Rooms", filepath.Join(shareDir, "FCSRooms.txt"))
	w.kv("Port", 42001)
	w.sec("GPSD")
	w.kv("Enable", 0)
	w.sec("Remote Commands")
	w.kv("Enable", 1)
	return w.String()
}

func idGateway(w *ini, s Settings, dataDir, kind string) {
	w.sec("Id Lookup")
	if kind == "nxdn" {
		w.kv("Name", filepath.Join(dataDir, "NXDN.csv"))
	} else {
		w.kv("Name", filepath.Join(dataDir, "DMRIds.dat"))
	}
	w.kv("Time", 24)
	w.sec("Voice")
	w.kv("Enabled", 0)
}

// P25GatewayINI: P25 talkgroups; Static are linked at start.
func P25GatewayINI(s Settings, dataDir string) string {
	var w ini
	w.comment(header)
	w.sec("General")
	w.kv("Callsign", s.Callsign)
	w.kv("RptAddress", "127.0.0.1")
	w.kv("RptPort", 32010)
	w.kv("LocalPort", 42020)
	w.kv("Debug", 0)
	w.kv("Daemon", 0)
	infoSection(&w, s, false)
	aprsSection(&w, s, "P")
	idGateway(&w, s, dataDir, "p25")
	logSection(&w)
	mqttSection(&w, "p25-gateway")
	w.sec("Network")
	w.kv("Port", 42010)
	w.kv("HostsFile1", filepath.Join(dataDir, "P25Hosts.json"))
	w.kv("HostsFile2", filepath.Join(dataDir, "P25HostsLocal.txt"))
	w.kv("ReloadTime", 60)
	w.kv("ParrotAddress", "127.0.0.1")
	w.kv("ParrotPort", 42011)
	if st := cleanList(s.Modes.P25.Static); st != "" {
		w.kv("Static", st)
	}
	w.kv("RFHangTime", 120)
	w.kv("NetHangTime", 60)
	w.kv("Debug", 0)
	w.sec("GPSD")
	w.kv("Enable", 0)
	w.sec("Remote Commands")
	w.kv("Enable", 1)
	return w.String()
}

// NXDNGatewayINI: NXDN talkgroups.
func NXDNGatewayINI(s Settings, dataDir string) string {
	var w ini
	w.comment(header)
	w.sec("General")
	w.kv("Callsign", s.Callsign)
	w.kv("Suffix", "NXDN")
	w.kv("RptProtocol", "Icom")
	w.kv("RptAddress", "127.0.0.1")
	w.kv("RptPort", 14021)
	w.kv("LocalPort", 14020)
	w.kv("Debug", 0)
	w.kv("Daemon", 0)
	infoSection(&w, s, true)
	idGateway(&w, s, dataDir, "nxdn")
	aprsSection(&w, s, "N")
	logSection(&w)
	mqttSection(&w, "nxdn-gateway")
	w.sec("Network")
	w.kv("Port", 14050)
	w.kv("HostsFile1", filepath.Join(dataDir, "NXDNHosts.json"))
	w.kv("HostsFile2", filepath.Join(dataDir, "NXDNHostsLocal.txt"))
	w.kv("ReloadTime", 60)
	w.kv("ParrotAddress", "127.0.0.1")
	w.kv("ParrotPort", 42021)
	if st := cleanList(s.Modes.NXDN.Static); st != "" {
		w.kv("Static", st)
	}
	w.kv("RFHangTime", 120)
	w.kv("NetHangTime", 60)
	w.kv("Debug", 0)
	w.sec("GPSD")
	w.kv("Enable", 0)
	w.sec("Remote Commands")
	w.kv("Enable", 1)
	return w.String()
}

// DAPNETGatewayINI: pages from DAPNET (hampager.de) sent over POCSAG.
func DAPNETGatewayINI(s Settings) string {
	var w ini
	w.comment(header)
	w.sec("General")
	w.kv("Callsign", strings.ToLower(s.Callsign))
	w.kv("RptAddress", "127.0.0.1")
	w.kv("RptPort", 3800)
	w.kv("LocalAddress", "127.0.0.1")
	w.kv("LocalPort", 4800)
	w.kv("Daemon", 0)
	logSection(&w)
	mqttSection(&w, "dapnet-gateway")
	w.sec("Filters")
	w.sec("DAPNET")
	srv := s.Modes.POCSAG.Server
	if srv == "" {
		srv = "dapnet.afu.rwth-aachen.de"
	}
	w.kv("Address", srv)
	w.kv("Port", 43434)
	w.kv("AuthKey", s.Modes.POCSAG.AuthKey)
	w.kv("Debug", 0)
	return w.String()
}

// APRSGatewayINI: one APRS-IS connection shared by all gateways.
func APRSGatewayINI(s Settings) string {
	var w ini
	w.comment(header)
	suffix := s.Modes.APRS.Suffix
	if suffix == "" {
		suffix = "10"
	}
	w.sec("General")
	w.kv("Callsign", s.Callsign+"-"+suffix)
	w.kv("Debug", 0)
	w.kv("Daemon", 0)
	w.sec("APRS-IS")
	srv := s.Modes.APRS.Server
	if srv == "" {
		srv = "rotate.aprs2.net"
	}
	w.kv("Server", srv)
	w.kv("Port", 14580)
	pc := s.Modes.APRS.Passcode
	if pc == 0 {
		pc = APRSPasscode(s.Callsign)
	}
	w.kv("Password", pc)
	logSection(&w)
	mqttSection(&w, "aprs-gateway")
	return w.String()
}

// DStarGatewayINI: D-Star reflectors (REF/XRF/DCS/XLX) and ircDDB, hotspot type.
func DStarGatewayINI(s Settings, dataDir, shareDir string) string {
	var w ini
	w.comment(header)
	d := s.Modes.DStar
	mod := strings.ToUpper(strings.TrimSpace(d.Module))
	if mod == "" {
		mod = "B"
	}
	w.sec("General")
	w.kv("Type", "Hotspot")
	w.kv("Callsign", s.Callsign)
	w.kv("Address", "")
	w.kv("HBAddress", "127.0.0.1")
	w.kv("HBPort", 20010)
	w.kv("Latitude", s.Latitude)
	w.kv("Longitude", s.Longitude)
	w.kv("Description1", oneLine(s.Location))
	w.kv("Description2", oneLine(s.Description))
	w.kv("URL", s.URL)
	lang := map[string]string{"pt": "Portugues", "es": "Espanol", "fr": "Francais", "it": "Italiano",
		"nl": "Nederlands_NL", "de": "Deutsch"}[s.Language]
	if lang == "" {
		lang = "English_US"
	}
	w.kv("Language", lang)
	w.kv("Voice", 1)
	w.sec("IRCDDB 1")
	w.kv("Enabled", b01(d.IrcDDB))
	w.kv("Hostname", "ircv4.openquad.net")
	w.kv("Username", "")
	w.kv("Password", "")
	for i := 2; i <= 4; i++ {
		w.sec(fmt.Sprintf("IRCDDB %d", i))
		w.kv("Enabled", 0)
	}
	w.sec("Repeater 1")
	w.kv("Enabled", 1)
	w.kv("Band", mod)
	w.kv("Callsign", "")
	w.kv("Address", "127.0.0.1")
	w.kv("Port", 20011)
	w.kv("Type", "HB")
	ref := strings.ToUpper(strings.TrimSpace(d.Reflector))
	w.kv("Reflector", ref)
	w.kv("ReflectorAtStartup", map[bool]string{true: "true", false: "false"}[ref != ""])
	w.kv("ReflectorReconnect", "30")
	w.kv("Frequency", fmt.Sprintf("%.4f", float64(s.TXFreq)/1e6))
	w.kv("Offset", fmt.Sprintf("%.4f", float64(s.RXFreq-s.TXFreq)/1e6))
	w.kv("RangeKm", 1)
	w.kv("Latitude", s.Latitude)
	w.kv("Longitude", s.Longitude)
	w.kv("AGL", s.Height)
	w.kv("Description1", oneLine(s.Location))
	w.kv("Description2", oneLine(s.Description))
	w.kv("URL", s.URL)
	for i := 2; i <= 4; i++ {
		w.sec(fmt.Sprintf("Repeater %d", i))
		w.kv("Enabled", 0)
	}
	w.sec("APRS")
	w.kv("Enabled", b01(s.Modes.APRS.Enabled))
	w.kv("PositionSource", "Fixed")
	w.sec("Log")
	w.kv("MQTTLevel", 2)
	w.kv("DisplayLevel", 0)
	w.kv("LogIRCDDBTraffic", "false")
	w.sec("MQTT")
	w.kv("Address", "127.0.0.1")
	w.kv("Port", 1883)
	w.kv("Keepalive", 60)
	w.kv("Authenticate", "false")
	w.kv("Name", "dstar-gateway")
	w.sec("Paths")
	w.kv("Data", shareDir+"/dstargateway/")
	w.sec("Hosts Files")
	w.kv("HostsFiles", dataDir+"/dstar/")
	w.kv("ReloadTimer", 72)
	w.kv("CustomHostsfiles", dataDir+"/dstar-custom/")
	for _, sec := range []string{"Dextra", "D-Plus", "DCS", "XLX"} {
		w.sec(sec)
		w.kv("Enabled", 1)
		if sec == "Dextra" || sec == "D-Plus" {
			w.kv("MaxDongles", 5)
		}
	}
	w.sec("D-Rats")
	w.kv("Enabled", 0)
	w.sec("Remote Commands")
	w.kv("Enabled", 1)
	w.sec("Access Control")
	w.kv("WhiteList", "")
	w.kv("BlackList", "")
	w.kv("RestrictList", "")
	w.sec("Daemon")
	w.kv("Daemon", 0)
	return w.String()
}

func cleanList(v string) string {
	var out []string
	for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		ok := true
		for _, c := range f {
			if c < '0' || c > '9' {
				ok = false
			}
		}
		if ok {
			out = append(out, f)
		}
	}
	return strings.Join(out, ",")
}

// M17GatewayINI: M17 reflectors. M17Gateway has no MQTT: it logs to a file that ce-pid follows and
// takes link commands on UDP 6076.
func M17GatewayINI(s Settings, dataDir, shareDir, logDir string) string {
	var w ini
	w.comment(header)
	w.sec("General")
	w.kv("Callsign", s.Callsign)
	w.kv("Suffix", "H")
	w.kv("RptAddress", "127.0.0.1")
	w.kv("RptPort", 17011)
	w.kv("LocalPort", 17010)
	w.kv("Debug", 0)
	w.kv("Daemon", 0)
	infoSection(&w, s, true)
	w.sec("Log")
	w.kv("DisplayLevel", 0)
	w.kv("FileLevel", 2)
	w.kv("FilePath", logDir)
	w.kv("FileRoot", "M17Gateway")
	w.kv("FileRotate", 1)
	w.sec("Voice")
	w.kv("Enabled", 1)
	w.kv("Language", "en_GB")
	w.kv("Directory", filepath.Join(shareDir, "m17-audio"))
	w.sec("APRS")
	w.kv("Enable", 0)
	w.sec("Network")
	w.kv("Port", 17000)
	w.kv("HostsFile1", filepath.Join(dataDir, "M17Hosts.txt"))
	w.kv("HostsFile2", filepath.Join(dataDir, "M17HostsLocal.txt"))
	w.kv("ReloadTime", 60)
	if r := M17Startup(s.Modes.M17.Reflector); r != "" {
		w.kv("Startup", r)
	}
	w.kv("Revert", b01(s.Modes.M17.Revert))
	w.kv("HangTime", 240)
	w.kv("Debug", 0)
	w.sec("Remote Commands")
	w.kv("Enable", 1)
	w.kv("Port", 6076)
	return w.String()
}

// M17Startup turns "M17-M17 C" or "m17-m17c" into the gateway's "M17-M17_C" form ("" if invalid).
func M17Startup(v string) string {
	v = strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(v), " ", ""), "_", ""))
	if len(v) < 4 || len(v) > 8 {
		return ""
	}
	mod := v[len(v)-1]
	if mod < 'A' || mod > 'Z' {
		return ""
	}
	return v[:len(v)-1] + "_" + string(mod)
}
