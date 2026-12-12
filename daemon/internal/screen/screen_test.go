package screen

import (
	"os"
	"testing"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/oled"
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/state"
)

// TestCallPage draws the call page; QRV_PNG=dir writes it out for a look.
func TestCallPage(t *testing.T) {
	s := &Screen{TGName: func(tg string) string { return map[string]string{"7242": "Sao Paulo"}[tg] }}
	d := oled.Virtual()
	s.drawCall(d, state.Call{Mode: "DMR", Slot: 2, Source: "network", Callsign: "PY2ABC", Name: "Ana",
		City: "São Bernardo do Campo", State: "SP", Dst: "7242", Group: true, Duration: 12})
	if dir := os.Getenv("QRV_PNG"); dir != "" {
		os.WriteFile(dir+"/oled-call.png", d.PNG(4), 0o644)
	}
}
