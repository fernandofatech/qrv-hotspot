package geo

import "testing"

func TestLocate(t *testing.T) {
	iso, la, _, ok := Locate("Sao Paulo", "Brazil")
	if !ok || iso != "BR" || la > -21 {
		t.Fatal(iso, la, ok)
	}
	if iso, _, _, ok := Locate("", "Germany"); !ok || iso != "DE" {
		t.Fatal(iso)
	}
	if iso, la, _, ok := Locate("Texas", "United States"); !ok || iso != "US" || la != 31.5 {
		t.Fatal(iso, la)
	}
}
