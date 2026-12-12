package config

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	s := Defaults()
	s.Callsign, s.DMRID, s.TXFreq, s.RXFreq = "pu2tqf", 7245465, 433065000, 433065000
	s.Networks = []Network{{Name: "BrandMeister 7242 Brazil", Address: "7242.master.brandmeister.network", Port: 62031, Password: "x", ID: 724546515, Enabled: true}}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	h := MMDVMHostINI(s, "/var/lib/ce-pi")
	for _, want := range []string{"Callsign=PU2TQF", "Id=7245465", "TXFrequency=433065000", "UARTPort=/dev/ttyAMA0", "[MQTT]", "Name=mmdvm", "Slot1=0"} {
		if !strings.Contains(h, want) {
			t.Errorf("mmdvmhost.ini missing %q", want)
		}
	}
	g := DMRGatewayINI(s, "/var/lib/ce-pi")
	for _, want := range []string{"[DMR Network 1]", "Address=7242.master.brandmeister.network", "Id=724546515", "PassAllTG=2", "Name=BrandMeister_7242_Brazil"} {
		if !strings.Contains(g, want) {
			t.Errorf("dmrgateway.ini missing %q", want)
		}
	}
}

func TestValidate(t *testing.T) {
	s := Defaults()
	s.TXFreq = 100000000
	if s.Validate() == nil {
		t.Fatal("out of band frequency accepted")
	}
	s = Defaults()
	s.Callsign = "a b"
	if s.Validate() == nil {
		t.Fatal("bad callsign accepted")
	}
}

func TestSecrets(t *testing.T) {
	old := Defaults()
	old.Networks = []Network{{Name: "BM", Address: "a", Password: "secret"}}
	pub := Public(old)
	if pub.Networks[0].Password != "********" {
		t.Fatal("password leaked")
	}
	if MergeSecrets(pub, old).Networks[0].Password != "secret" {
		t.Fatal("password lost on save")
	}
}
