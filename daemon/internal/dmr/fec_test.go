package dmr

import (
	"math/bits"
	"math/rand"
	"testing"
)

// flip returns v with n distinct random bits (of width w) inverted.
func flip(r *rand.Rand, v uint32, w, n int) uint32 {
	for _, i := range r.Perm(w)[:n] {
		v ^= 1 << uint(i)
	}
	return v
}

func TestGolay2087(t *testing.T) {
	// Known slot type codewords from the capture: CC 1 with data types 1 and 2.
	if got := Golay2087Encode(0x11); got != 0x11B8C {
		t.Errorf("Golay(0x11) = %05x, want 11b8c", got)
	}
	if got := Golay2087Encode(0x12); got != 0x12A59 {
		t.Errorf("Golay(0x12) = %05x, want 12a59", got)
	}
	// Minimum distance 8.
	minD := 20
	for a := 0; a < 256; a++ {
		for b := a + 1; b < 256; b++ {
			if d := bits.OnesCount32(Golay2087Encode(byte(a)) ^ Golay2087Encode(byte(b))); d < minD {
				minD = d
			}
		}
	}
	if minD != 8 {
		t.Errorf("Golay(20,8) minimum distance %d, want 8", minD)
	}
	r := rand.New(rand.NewSource(1))
	for d := 0; d < 256; d++ {
		cw := Golay2087Encode(byte(d))
		for n := 0; n <= 3; n++ {
			got, errs, ok := Golay2087Decode(flip(r, cw, 20, n))
			if !ok || got != byte(d) || errs != n {
				t.Fatalf("data %02x with %d errors: got %02x errs %d ok %v", d, n, got, errs, ok)
			}
		}
		if _, _, ok := Golay2087Decode(flip(r, cw, 20, 4)); ok {
			t.Fatalf("data %02x with 4 errors decoded as ok", d)
		}
	}
}

func TestQR1676(t *testing.T) {
	// EMB codewords from the capture (CC 1, PI 0, LCSS 0..3).
	for d, want := range map[byte]uint16{0x08: 0x11E2, 0x09: 0x1391, 0x0A: 0x1507, 0x0B: 0x1774} {
		if got := QR1676Encode(d); got != want {
			t.Errorf("QR(%02x) = %04x, want %04x", d, got, want)
		}
	}
	minD := 16
	for a := 0; a < 128; a++ {
		for b := a + 1; b < 128; b++ {
			if d := bits.OnesCount16(QR1676Encode(byte(a)) ^ QR1676Encode(byte(b))); d < minD {
				minD = d
			}
		}
	}
	if minD != 6 {
		t.Errorf("QR(16,7) minimum distance %d, want 6", minD)
	}
	r := rand.New(rand.NewSource(2))
	for d := 0; d < 128; d++ {
		cw := uint32(QR1676Encode(byte(d)))
		for n := 0; n <= 2; n++ {
			got, errs, ok := QR1676Decode(uint16(flip(r, cw, 16, n)))
			if !ok || got != byte(d) || errs != n {
				t.Fatalf("data %02x with %d errors: got %02x errs %d ok %v", d, n, got, errs, ok)
			}
		}
		if _, _, ok := QR1676Decode(uint16(flip(r, cw, 16, 3))); ok {
			t.Fatalf("data %02x with 3 errors decoded as ok", d)
		}
	}
}

// TestHammingEquations checks the cyclic construction against the explicit
// parity equations of the (15,11,3) code (data bit 0 = MSB).
func TestHammingEquations(t *testing.T) {
	eq := [4][]int{
		{0, 1, 2, 3, 5, 7, 8},
		{1, 2, 3, 4, 6, 8, 9},
		{2, 3, 4, 5, 7, 9, 10},
		{0, 1, 2, 4, 6, 7, 10},
	}
	for d := uint16(0); d < 2048; d++ {
		cw := Hamming15113Encode(d)
		for j, e := range eq {
			p := uint16(0)
			for _, i := range e {
				p ^= d >> uint(10-i) & 1
			}
			if cw>>uint(3-j)&1 != p {
				t.Fatalf("data %03x parity %d mismatch", d, j)
			}
		}
	}
}

func TestHamming15113(t *testing.T) {
	for d := uint16(0); d < 2048; d++ {
		cw := Hamming15113Encode(d)
		if got, c := Hamming15113Decode(cw); got != d || c {
			t.Fatalf("clean %03x: got %03x corrected %v", d, got, c)
		}
		for i := 0; i < 15; i++ {
			if got, c := Hamming15113Decode(cw ^ 1<<uint(i)); got != d || !c {
				t.Fatalf("%03x bit %d: got %03x corrected %v", d, i, got, c)
			}
		}
	}
}

func TestHamming1393(t *testing.T) {
	for d := uint16(0); d < 512; d++ {
		cw := Hamming1393Encode(d)
		if got, c, ok := Hamming1393Decode(cw); got != d || c || !ok {
			t.Fatalf("clean %03x: got %03x", d, got)
		}
		for i := 0; i < 13; i++ {
			if got, c, ok := Hamming1393Decode(cw ^ 1<<uint(i)); got != d || !c || !ok {
				t.Fatalf("%03x bit %d: got %03x corrected %v ok %v", d, i, got, c, ok)
			}
		}
	}
}

func TestHamming16114(t *testing.T) {
	for d := uint16(0); d < 2048; d++ {
		cw := Hamming16114Encode(d)
		if got, c, ok := Hamming16114Decode(cw); got != d || c || !ok {
			t.Fatalf("clean %03x: got %03x", d, got)
		}
		for i := 0; i < 16; i++ {
			if got, c, ok := Hamming16114Decode(cw ^ 1<<uint(i)); got != d || !c || !ok {
				t.Fatalf("%03x bit %d: got %03x corrected %v ok %v", d, i, got, c, ok)
			}
			for j := i + 1; j < 16; j++ {
				if _, _, ok := Hamming16114Decode(cw ^ 1<<uint(i) ^ 1<<uint(j)); ok {
					t.Fatalf("%03x bits %d,%d: double error not detected", d, i, j)
				}
			}
		}
	}
}

func TestRS129(t *testing.T) {
	// Generator (x+a)(x+a^2)(x+a^3) over GF(2^8)/0x11D.
	if rsGen != [4]byte{0x40, 0x38, 0x0E, 0x01} {
		t.Errorf("RS generator %x", rsGen)
	}
	r := rand.New(rand.NewSource(3))
	for n := 0; n < 2000; n++ {
		var data [9]byte
		r.Read(data[:])
		var cw [12]byte
		copy(cw[:], data[:])
		p := RS129Parity(data)
		copy(cw[9:], p[:])
		if !RS129Check(cw) {
			t.Fatalf("fresh codeword fails check")
		}
		// One bad byte: corrected.
		bad := cw
		pos := r.Intn(12)
		bad[pos] ^= byte(1 + r.Intn(255))
		if RS129Check(bad) {
			t.Fatalf("corrupted codeword passes check")
		}
		if c, ok := RS129Correct(&bad); !ok || c != 1 || bad != cw {
			t.Fatalf("single byte error at %d not corrected", pos)
		}
		// Two bad bytes: never "corrected" into a codeword silently.
		bad = cw
		ps := r.Perm(12)
		bad[ps[0]] ^= byte(1 + r.Intn(255))
		bad[ps[1]] ^= byte(1 + r.Intn(255))
		if _, ok := RS129Correct(&bad); ok {
			t.Fatalf("double byte error reported as correctable")
		}
	}
}
