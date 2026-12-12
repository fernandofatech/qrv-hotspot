package config

import (
	"strings"
	"testing"
)

func TestAPRSPasscode(t *testing.T) {
	// Known public values of the APRS-IS hash.
	for call, want := range map[string]int{"N0CALL": 13023, "n0call-10": 13023} {
		if got := APRSPasscode(call); got != want {
			t.Errorf("%s: %d, want %d", call, got, want)
		}
	}
}

func TestModesRender(t *testing.T) {
	s := Defaults()
	s.Callsign, s.DMRID, s.TXFreq, s.RXFreq = "PU2TQF", 7245465, 433065000, 433065000
	s.Modes.DStar = DStar{Enabled: true, Module: "b", Reflector: "xlx307 b", IrcDDB: true}
	s.Modes.YSF = YSF{Enabled: true, Startup: "Brazil"}
	s.Modes.P25 = P25{Enabled: true, NAC: 293, Static: "10200, x, 10300"}
	s.Modes.NXDN = NXDN{Enabled: true, RAN: 1, Static: "65000"}
	s.Modes.POCSAG = POCSAG{Enabled: true, Frequency: 439987500, AuthKey: "k"}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	h := MMDVMHostINI(s, "/d")
	for _, want := range []string{"[D-Star]\nEnable=1\nModule=B", "[System Fusion]\nEnable=1", "NAC=293", "RAN=1",
		"[POCSAG]\nEnable=1\nFrequency=439987500", "[D-Star Network]\nEnable=1", "[P25 Network]\nEnable=1"} {
		if !strings.Contains(h, want) {
			t.Errorf("mmdvmhost.ini missing %q", want)
		}
	}
	if y := YSFGatewayINI(s, "/d", "/s"); !strings.Contains(y, "Startup=Brazil") || !strings.Contains(y, "Hosts=/d/YSFHosts.json") {
		t.Error("ysf ini")
	}
	if p := P25GatewayINI(s, "/d"); !strings.Contains(p, "Static=10200,10300") {
		t.Error("p25 static")
	}
	if d := DStarGatewayINI(s, "/d", "/s"); !strings.Contains(d, "Reflector=XLX307 B") || !strings.Contains(d, "Band=B") {
		t.Errorf("dstar ini")
	}
	on, _ := GatewayUnits(s)
	if len(on) != 9 { // dmr, dstar, ysf+parrot, p25+parrot, nxdn+parrot, dapnet
		t.Errorf("units on: %v", on)
	}
	pub := Public(s)
	if pub.Modes.POCSAG.AuthKey != "********" || MergeSecrets(pub, s).Modes.POCSAG.AuthKey != "k" {
		t.Error("dapnet key masking")
	}
}

func TestModesValidate(t *testing.T) {
	s := Defaults()
	s.Callsign, s.DMRID = "PU2TQF", 7245465
	s.Modes.DStar = DStar{Enabled: true, Module: "Z"}
	if s.Validate() == nil {
		t.Error("bad module accepted")
	}
	s.Modes.DStar = DStar{Enabled: true, Module: "B", Reflector: "HELLO"}
	if s.Validate() == nil {
		t.Error("bad reflector accepted")
	}
}
