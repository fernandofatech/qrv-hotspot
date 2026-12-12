package voice

import "testing"

func TestSpell(t *testing.T) {
	for _, lang := range []string{"pt_PT", "en_GB"} {
		c, err := Load("../../../share/dmr-audio", lang)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range []string{"A", "Z", "0", "9"} {
			if !c.Has(w) {
				t.Errorf("%s: no clip for %s", lang, w)
			}
		}
		var sil [FrameLen]byte
		got := c.Spell("PU2TQF-Y", sil, 3)
		want := 0
		for _, ch := range "PU2TQF" {
			want += len(c.Word(string(ch)))
		}
		want += 5 * 3
		if len(got) != want {
			t.Errorf("%s: %d frames, want %d", lang, len(got), want)
		}
	}
}
