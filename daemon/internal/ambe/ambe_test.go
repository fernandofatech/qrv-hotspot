// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (c) 2026 Fernando Francisco Azevedo (PU2TQF)

package ambe

import "testing"

// The golden values were produced with an independent YSF2DMR implementation (its PRNG table, its
// YSF silence frame and one speech frame converted by it), and the converter was compared with it on
// 2000 random frames in both directions, bit for bit.

// rng is the same LCG as the C++ host tests.
type rng uint32

func (s *rng) next() uint32 { *s = *s*1103515245 + 12345; return uint32(*s) >> 8 }

func (s *rng) frame() Frame {
	return Frame{A: uint16(s.next() & 0xFFF), B: uint16(s.next() & 0xFFF), C: s.next() & 0x1FFFFFF}
}

func flip(p []byte, bit int) { p[bit>>3] ^= 0x80 >> uint(bit&7) }

func TestPRNG(t *testing.T) {
	for _, c := range []struct {
		a    uint16
		want uint32
	}{{0, 0x216623}, {1, 0x0CEB7F}, {4095, 0x059F84}} {
		if got := PRNG23(c.a); got != c.want {
			t.Errorf("PRNG23(%d) = %06X, want %06X", c.a, got, c.want)
		}
	}
}

func TestGolden(t *testing.T) {
	ysfSilence := VCH{0x7B, 0xB2, 0x8E, 0x43, 0x36, 0xE4, 0xA2, 0x39, 0x78, 0x49, 0x33, 0x68, 0x33}
	if v := EncodeVCH(Silence); v != ysfSilence || VCHSilence != ysfSilence {
		t.Errorf("silence VCH = % X", v)
	}
	s, votes := DecodeVCH(ysfSilence)
	if votes != 0 {
		t.Errorf("silence votes = %d", votes)
	}
	if d := EncodeDMR(s); d != DMRSilence {
		t.Errorf("silence DMR = % X", d)
	}
	f := Frame{A: 0xA5C, B: 0x3F1, C: 0x1234567}
	wantVCH := VCH{0x1D, 0xFE, 0x15, 0x71, 0x1C, 0x5C, 0x3B, 0xA1, 0xB5, 0x08, 0x3B, 0xF1, 0xBF}
	wantDMR := DMR{0xF5, 0xA1, 0x68, 0x0F, 0x8D, 0x03, 0xD4, 0xA5, 0xD5}
	if v := EncodeVCH(f); v != wantVCH {
		t.Errorf("EncodeVCH = % X", v)
	}
	if d := EncodeDMR(f); d != wantDMR {
		t.Errorf("EncodeDMR = % X", d)
	}
	if d, _ := VCHToDMR(wantVCH); d != wantDMR {
		t.Errorf("VCHToDMR = % X", d)
	}
	if v, ok := DMRToVCH(wantDMR); !ok || v != wantVCH {
		t.Errorf("DMRToVCH = % X %v", v, ok)
	}
}

func TestFrameRoundTrip(t *testing.T) {
	r := rng(12345)
	for i := 0; i < 500; i++ {
		f := r.frame()
		if g, _ := DecodeVCH(EncodeVCH(f)); g != f {
			t.Fatalf("VCH round trip %+v -> %+v", f, g)
		}
		if g, ok := DecodeDMR(EncodeDMR(f)); !ok || g != f {
			t.Fatalf("DMR round trip %+v -> %+v", f, g)
		}
		if g := FrameFromUint64(f.Uint64()); g != f {
			t.Fatalf("Uint64 round trip %+v -> %+v", f, g)
		}
	}
}

// 49 bits -> DMR 72 -> 49 -> YSF 104 -> 49, identical at every step
func TestCrossRoundTrip(t *testing.T) {
	r := rng(777)
	for i := 0; i < 2000; i++ {
		bits49 := uint64(r.next())<<25 ^ uint64(r.next())
		bits49 &= 1<<49 - 1
		f := FrameFromUint64(bits49)
		g, ok := DecodeDMR(EncodeDMR(f))
		if !ok || g != f {
			t.Fatalf("DMR leg: %+v -> %+v", f, g)
		}
		h, votes := DecodeVCH(EncodeVCH(g))
		if votes != 0 || h.Uint64() != bits49 {
			t.Fatalf("YSF leg: %013X -> %013X", bits49, h.Uint64())
		}
		// and the direct converters agree
		v, _ := DMRToVCH(EncodeDMR(f))
		if d, _ := VCHToDMR(v); d != EncodeDMR(f) {
			t.Fatalf("DMR -> VCH -> DMR changed the frame")
		}
	}
}

func TestFEC(t *testing.T) {
	r := rng(12345)
	for i := 0; i < 1000; i++ { // same sequence position as the C++ test
		r.next()
	}
	f := r.frame()
	// YSF majority vote fixes one bad copy of every protected bit: flip the on-air bit that carries
	// copy 0 of each of the 27 protected bits (de-interleaved bit 3i)
	v := EncodeVCH(f)
	for i := 0; i < 27; i++ {
		flip(v[:], vchPos(3*i))
	}
	if g, votes := DecodeVCH(v); votes != 27 || g != f {
		t.Errorf("VCH majority: votes %d, %+v != %+v", votes, g, f)
	}
	// DMR: Golay corrects 3 errors in a and 3 in b
	d := EncodeDMR(f)
	for _, b := range []int{0, 4, 1, 25, 29, 2} {
		flip(d[:], b)
	}
	if g, ok := DecodeDMR(d); !ok || g != f {
		t.Errorf("DMR Golay: %+v %v", g, ok)
	}
}

func TestGolay(t *testing.T) {
	for _, v := range []uint16{0x000, 0x001, 0x5A5, 0xFFF, 0x123} {
		cw := Golay24Encode(v)
		for _, e := range []uint32{0, 0x800002, 0x010204} {
			if out, ok := Golay24Decode(cw ^ e); !ok || out != v {
				t.Errorf("Golay24Decode(%03X ^ %06X) = %03X %v", v, e, out, ok)
			}
		}
	}
}

func TestBurstPlacement(t *testing.T) {
	r := rng(99)
	var burst [33]byte
	for i := range burst {
		burst[i] = 0x5A
	}
	var a [DMRVoicePerBurst]DMR
	for k := range a {
		for i := range a[k] {
			a[k][i] = byte(r.next())
		}
	}
	PutBurstVoice(&burst, a)
	if b := BurstVoice(&burst); b != a {
		t.Errorf("burst voice round trip")
	}
	// the 48 bits in the middle are left alone (sync / EMB)
	if burst[13]&0x0F != 0x0A || burst[14] != 0x5A || burst[18] != 0x5A || burst[19]&0xF0 != 0x50 {
		t.Errorf("middle of the burst changed: % X", burst[13:20])
	}
}

// YSF frames -> DMR bursts -> YSF frames: the speech frames come back unchanged and in order
func TestStreamRoundTrip(t *testing.T) {
	const frames = 23 // 115 speech frames: not a multiple of 3 nor of 6 x 3
	r := rng(4242)
	var sent, back []Frame
	var up YSFToDMR
	var down DMRToYSF
	up.Reset()
	down.Reset()
	bursts, lastN := 0, -1
	wantFN := uint8(0)
	drain := func(flush bool) {
		for {
			vch, fn, ok := down.NextFrame(flush)
			if !ok {
				return
			}
			if fn != wantFN {
				t.Fatalf("fn %d, want %d", fn, wantFN)
			}
			wantFN = (wantFN + 1) % (FrameTotal + 1)
			for _, v := range vch {
				g, _ := DecodeVCH(v)
				back = append(back, g)
			}
		}
	}
	take := func(voice [DMRVoicePerBurst]DMR, n uint8) {
		if int(n) != (lastN+1)%6 {
			t.Fatalf("burst %d after %d", n, lastN)
		}
		lastN = int(n)
		bursts++
		var b [33]byte
		PutBurstVoice(&b, voice)
		if bad := down.PutBurst(BurstVoice(&b)); bad != 0 {
			t.Fatalf("%d bad AMBE frames", bad)
		}
		drain(false)
	}
	for i := 0; i < frames; i++ {
		var vch [YSFVoicePerFrame]VCH
		for j := range vch {
			f := r.frame()
			sent = append(sent, f)
			vch[j] = EncodeVCH(f)
		}
		up.PutFrame(vch)
		for {
			voice, n, ok := up.NextBurst(false)
			if !ok {
				break
			}
			take(voice, n)
		}
	}
	for {
		voice, n, ok := up.NextBurst(true)
		if !ok {
			break
		}
		take(voice, n)
	}
	drain(true)
	if bursts%6 != 0 || up.n != 0 || up.Pending() != 0 {
		t.Errorf("superframe not finished: %d bursts, n %d, %d pending", bursts, up.n, up.Pending())
	}
	if bursts*3 < frames*5 || bursts*3 >= frames*5+18 {
		t.Errorf("%d bursts for %d speech frames", bursts, frames*5)
	}
	if len(back) < len(sent) || len(back)%5 != 0 {
		t.Fatalf("got %d frames back for %d", len(back), len(sent))
	}
	for i := range sent {
		if back[i] != sent[i] {
			t.Fatalf("frame %d changed", i)
		}
	}
	for i := len(sent); i < len(back); i++ {
		if back[i] != Silence {
			t.Fatalf("tail frame %d is not silence", i)
		}
	}
}

func TestFIFO(t *testing.T) {
	var q FIFO
	for i := 0; i < FIFOCap; i++ {
		if !q.Push(Frame{A: uint16(i)}) {
			t.Fatal("push failed early")
		}
	}
	if q.Push(Frame{}) {
		t.Error("push into a full FIFO")
	}
	for i := 0; i < FIFOCap; i++ {
		if f, ok := q.Pop(); !ok || f.A != uint16(i) {
			t.Fatalf("pop %d: %+v %v", i, f, ok)
		}
	}
	if _, ok := q.Pop(); ok {
		t.Error("pop from an empty FIFO")
	}
}
