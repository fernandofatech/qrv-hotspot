package dmr

import (
	"math/rand"
	"testing"
)

func TestEMB(t *testing.T) {
	for cc := uint8(0); cc < 16; cc++ {
		for lcss := uint8(0); lcss < 4; lcss++ {
			for _, pi := range []bool{false, true} {
				e := EMB{ColorCode: cc, PI: pi, LCSS: lcss}
				var b Burst
				b.SetEmbeddedFragment(0xFFFFFFFF)
				b.SetEMB(e)
				b.SetBit(110, !b.Bit(110))
				b.SetBit(150, !b.Bit(150))
				got, ok := b.EMB()
				if !ok || got != e || b.EmbeddedFragment() != 0xFFFFFFFF {
					t.Fatalf("%+v -> %+v %v", e, got, ok)
				}
			}
		}
	}
}

func TestEmbeddedLC(t *testing.T) {
	r := rand.New(rand.NewSource(8))
	for n := 0; n < 500; n++ {
		var lb [9]byte
		r.Read(lb[:])
		frags := EncodeEmbeddedLCBytes(lb)
		got, err := DecodeEmbeddedLCBytes(frags)
		if err != nil || got != lb {
			t.Fatalf("clean: %x %v", got, err)
		}
		// One error in each Hamming row is corrected: flip one bit in each
		// of rows 0..6 (bit index = column*8 + row).
		bad := frags
		for row := 0; row < 7; row++ {
			i := r.Intn(16)*8 + row
			bad[i/32] ^= 1 << uint(31-i%32)
		}
		if got, err := DecodeEmbeddedLCBytes(bad); err != nil || got != lb {
			t.Fatalf("row errors not corrected: %v", err)
		}
		// An error in the column parity row is detected.
		bad = frags
		i := r.Intn(16)*8 + 7
		bad[i/32] ^= 1 << uint(31-i%32)
		if _, err := DecodeEmbeddedLCBytes(bad); err != ErrLCCheck {
			t.Fatalf("parity row error not detected")
		}
	}
}

func TestEmbeddedLCChecksum(t *testing.T) {
	lc := NewVoiceLC(3225843, 91, true)
	lb := lc.Bytes()
	frags := EncodeEmbeddedLC(lc)
	// The checksum is the sum of the 9 LC bytes modulo 31; a double error
	// inside one row must be rejected.
	if want := uint8((0 + 0 + 0 + 0 + 0 + 91 + 0x31 + 0x38 + 0xF3) % 31); lcChecksum(lb) != want {
		t.Errorf("checksum %d, want %d", lcChecksum(lb), want)
	}
	bad := frags
	for _, i := range []int{0*8 + 2, 3*8 + 2} { // two errors in row 2
		bad[i/32] ^= 1 << uint(31-i%32)
	}
	if _, err := DecodeEmbeddedLC(bad); err != ErrLCCheck {
		t.Errorf("double error in a row not detected")
	}
}

func TestEmbeddedLCAssembler(t *testing.T) {
	lc := NewVoiceLC(1234567, 724, true)
	frags := EncodeEmbeddedLC(lc)
	var a EmbeddedLCAssembler
	// Partial sequence first (late entry in the middle of a superframe).
	if _, err := a.Add(EMB{LCSS: LCSSContinued}, frags[2]); err != ErrNoEmbeddedLC {
		t.Fatal(err)
	}
	if _, err := a.Add(EMB{LCSS: LCSSLast}, frags[3]); err != ErrNoEmbeddedLC {
		t.Fatal(err)
	}
	a.Add(EMB{LCSS: LCSSSingle}, NullFragment)
	for i := 0; i < 4; i++ {
		got, err := a.Add(EMB{ColorCode: 1, LCSS: EmbeddedLCSS[i]}, frags[i])
		if i < 3 && err != ErrNoEmbeddedLC {
			t.Fatalf("fragment %d: %v", i, err)
		}
		if i == 3 && (err != nil || got != lc) {
			t.Fatalf("assembled %v %v", got, err)
		}
	}
	// A missing continuation resets the sequence.
	a.Add(EMB{LCSS: LCSSFirst}, frags[0])
	a.Add(EMB{LCSS: LCSSContinued}, frags[1])
	if _, err := a.Add(EMB{LCSS: LCSSLast}, frags[3]); err != ErrNoEmbeddedLC {
		t.Fatalf("incomplete sequence: %v", err)
	}
}
