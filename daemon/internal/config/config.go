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
	Name     string `json:"name"`     // shown to the user, e.g. "BrandMeister 7242 Brazil"
	Kind     string `json:"kind"`     // brandmeister | tgif | freedmr | systemx | adn | dmrplus | custom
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
	Display     Display   `json:"display"`
	Language    string    `json:"language"`
	MQTTName    string    `json:"mqtt_name"`
}

func Defaults() Settings {
	return Settings{
		Callsign: "N0CALL", RXFreq: 433000000, TXFreq: 433000000, ColorCode: 1, Power: 1,
		Location: "", Description: "QRV Hotspot", URL: "https://hotspot.moretes.com", Timeout: 180,
		Modem: Modem{Port: "/dev/ttyAMA0", Speed: 115200, TXInvert: true, TXDelay: 100,
			RXLevel: 50, TXLevel: 50, RFLevel: 100},
		DMR:      true,
		Display:  Display{Type: "ssd1306", Bus: 1, Address: 0x3c, Rotate: true, Bright: 128},
		Language: "en", MQTTName: "mmdvm",
	}
}

var callRe = regexp.MustCompile(`^[A-Z0-9]{3,8}$`)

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
	return s
}

func MergeSecrets(newS, old Settings) Settings {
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

func (w *ini) sec(name string)          { fmt.Fprintf(&w.Builder, "\n[%s]\n", name) }
func (w *ini) kv(k string, v any)       { fmt.Fprintf(&w.Builder, "%s=%v\n", k, v) }
func (w *ini) comment(c string)         { fmt.Fprintf(&w.Builder, "# %s\n", c) }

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
	w.kv("RFModeHang", 10)
	w.kv("NetModeHang", 3)
	w.kv("Daemon", 0)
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
	w.sec("D-Star")
	w.kv("Enable", 0)
	w.sec("DMR")
	w.kv("Enable", b01(s.DMR))
	w.kv("Beacons", 0)
	w.kv("ColorCode", s.ColorCode)
	w.kv("EmbeddedLCOnly", 0)
	w.kv("DumpTAData", 1)
	w.kv("TalkerAlias", 1)
	w.kv("CallHang", 3)
	w.kv("TXHang", 4)
	w.kv("Protect", 0)
	w.sec("DMR Trunking")
	w.kv("Enable", 0)
	w.sec("System Fusion")
	w.kv("Enable", 0)
	w.sec("P25")
	w.kv("Enable", 0)
	w.sec("NXDN")
	w.kv("Enable", 0)
	w.sec("POCSAG")
	w.kv("Enable", 0)
	w.sec("FM")
	w.kv("Enable", 0)
	w.sec("D-Star Network")
	w.kv("Enable", 0)
	w.sec("DMR Network")
	w.kv("Enable", b01(s.DMR))
	w.kv("LocalAddress", "127.0.0.1")
	w.kv("LocalPort", 62032)
	w.kv("GatewayAddress", "127.0.0.1")
	w.kv("GatewayPort", 62031)
	w.kv("Jitter", 360)
	w.kv("Slot1", b01(s.Duplex))
	w.kv("Slot2", 1)
	w.kv("Debug", 0)
	w.sec("System Fusion Network")
	w.kv("Enable", 0)
	w.sec("P25 Network")
	w.kv("Enable", 0)
	w.sec("NXDN Network")
	w.kv("Enable", 0)
	w.sec("POCSAG Network")
	w.kv("Enable", 0)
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
	w.kv("Enabled", 0)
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
	w.kv("Enable", 0)
	return w.String()
}

// Write renders both files atomically. Returns which files changed.
func Write(s Settings, etcDir, dataDir string) ([]string, error) {
	files := map[string]string{
		filepath.Join(etcDir, "mmdvmhost.ini"):  MMDVMHostINI(s, dataDir),
		filepath.Join(etcDir, "dmrgateway.ini"): DMRGatewayINI(s, dataDir),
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
