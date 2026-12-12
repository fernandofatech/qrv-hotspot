package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// readINI parses an MMDVM-style ini into section → key → first value. Format facts only: key=value
// lines under [Section] headers, '#' comments, values may be quoted.
func readINI(path string) (map[string]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]map[string]string{}
	sec := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || l[0] == '#' || l[0] == ';' {
			continue
		}
		if l[0] == '[' && strings.HasSuffix(l, "]") {
			sec = l[1 : len(l)-1]
			if out[sec] == nil {
				out[sec] = map[string]string{}
			}
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok || sec == "" {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"`)
		if _, dup := out[sec][k]; !dup {
			out[sec][k] = v
		}
	}
	return out, sc.Err()
}

func atoi(s string) int { n, _ := strconv.Atoi(strings.TrimSpace(s)); return n }
func atof(s string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f
}

// ImportMMDVM builds settings from an existing MMDVMHost + DMRGateway configuration (the files any
// MMDVM hotspot image keeps, e.g. /etc/mmdvmhost and /etc/dmrgateway). Only values, no code.
func ImportMMDVM(hostPath, gwPath string) (Settings, error) {
	s := Defaults()
	h, err := readINI(hostPath)
	if err != nil {
		return s, err
	}
	g := h["General"]
	s.Callsign = strings.ToUpper(g["Callsign"])
	s.DMRID = atoi(g["Id"])
	if v := atoi(g["Timeout"]); v > 0 {
		s.Timeout = v
	}
	s.Duplex = g["Duplex"] == "1"
	if info := h["Info"]; info != nil {
		s.RXFreq, s.TXFreq = atoi(info["RXFrequency"]), atoi(info["TXFrequency"])
		s.Latitude, s.Longitude = atof(info["Latitude"]), atof(info["Longitude"])
		s.Location, s.Description, s.URL = info["Location"], info["Description"], info["URL"]
		s.Power = atoi(info["Power"])
		s.Height = atoi(info["Height"])
	}
	m := h["Modem"]
	if v := atoi(m["RXFrequency"]); v > 0 {
		s.RXFreq = v
	}
	if v := atoi(m["TXFrequency"]); v > 0 {
		s.TXFreq = v
	}
	if p := m["UARTPort"]; p != "" {
		s.Modem.Port = p
	} else if p := m["Port"]; p != "" {
		s.Modem.Port = p
	}
	s.Modem.TXInvert = m["TXInvert"] == "1"
	s.Modem.RXInvert = m["RXInvert"] == "1"
	s.Modem.PTTInvert = m["PTTInvert"] == "1"
	s.Modem.TXDelay = atoi(m["TXDelay"])
	s.Modem.RXOffset, s.Modem.TXOffset = atoi(m["RXOffset"]), atoi(m["TXOffset"])
	if v := atoi(m["RXLevel"]); v > 0 {
		s.Modem.RXLevel = v
	}
	if v := atoi(m["TXLevel"]); v > 0 {
		s.Modem.TXLevel = v
	}
	if v := atoi(m["RFLevel"]); v > 0 {
		s.Modem.RFLevel = v
	}
	if d := h["DMR"]; d != nil {
		s.DMR = d["Enable"] != "0"
		s.ColorCode = atoi(d["ColorCode"])
	}
	s.CWID = h["CW Id"]["Enable"] == "1"
	if o := h["OLED"]; o != nil {
		switch o["Type"] {
		case "6":
			s.Display.Type = "sh1106"
		default:
			s.Display.Type = "ssd1306"
		}
		s.Display.Rotate = o["Rotate"] == "1"
		if b := atoi(o["Brightness"]); b > 0 {
			s.Display.Bright = b
		}
	}
	if g := h["General"]["Display"]; g != "" && !strings.EqualFold(g, "OLED") {
		s.Display.Type = "none"
	}
	if gwPath != "" {
		if gw, err := readINI(gwPath); err == nil {
			if info := gw["Info"]; info != nil {
				if s.Location == "" {
					s.Location = info["Location"]
				}
				if s.Latitude == 0 {
					s.Latitude, s.Longitude = atof(info["Latitude"]), atof(info["Longitude"])
				}
				if s.Power == 0 {
					s.Power = atoi(info["Power"])
				}
				if s.Description == "" {
					s.Description = info["Description"]
				}
			}
			for i := 1; i <= 9; i++ {
				n := gw["DMR Network "+strconv.Itoa(i)]
				if n == nil || n["Address"] == "" {
					continue
				}
				s.Networks = append(s.Networks, Network{
					Name: strings.ReplaceAll(n["Name"], "_", " "), Kind: kind(n["Name"]),
					Address: n["Address"], Port: atoi(n["Port"]), Password: n["Password"],
					Options: n["Options"], ID: atoi(n["Id"]), Enabled: n["Enabled"] == "1",
				})
			}
			// The enabled network goes first: it carries all talkgroups.
			for i, n := range s.Networks {
				if n.Enabled && i > 0 {
					s.Networks[0], s.Networks[i] = s.Networks[i], s.Networks[0]
					break
				}
			}
		}
	}
	if s.Power == 0 {
		s.Power = 1
	}
	return s, nil
}

func kind(name string) string {
	n := strings.ToUpper(name)
	switch {
	case strings.HasPrefix(n, "BM"):
		return "brandmeister"
	case strings.HasPrefix(n, "TGIF"):
		return "tgif"
	case strings.Contains(n, "FREEDMR"):
		return "freedmr"
	case strings.HasPrefix(n, "SYSTEMX"):
		return "systemx"
	case strings.HasPrefix(n, "DMR+"):
		return "dmrplus"
	}
	return "custom"
}
