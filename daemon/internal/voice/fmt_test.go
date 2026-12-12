package voice

import (
	"testing"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/ambe"
)

// The clips must be DMR-placed AMBE+2: decoding and re-encoding gives the same 9 bytes when the
// Golay words carry no errors (studio audio has none).
func TestClipsAreDMRAMBE(t *testing.T) {
	c, err := Load("../../../share/dmr-audio", "pt_PT")
	if err != nil {
		t.Fatal(err)
	}
	same, total := 0, 0
	for _, w := range []string{"A", "P", "7", "linkedto"} {
		for _, f := range c.Word(w) {
			total++
			fr, ok := ambe.DecodeDMR(ambe.DMR(f))
			if ok && ambe.EncodeDMR(fr) == ambe.DMR(f) {
				same++
			}
		}
	}
	t.Logf("%d/%d frames re-encode identically", same, total)
	if same*10 < total*9 {
		t.Fatalf("only %d/%d frames are clean DMR AMBE", same, total)
	}
}
