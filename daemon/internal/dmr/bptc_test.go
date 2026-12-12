package dmr

import (
	"math/rand"
	"testing"
)

func TestBPTCRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(6))
	for n := 0; n < 200; n++ {
		var p [12]byte
		r.Read(p[:])
		b := BuildDataBurst(p, 3, DataTypeCSBK)
		got, ok := BPTCDecode(&b)
		if !ok || got != p {
			t.Fatalf("clean round trip failed")
		}
		st, ok := b.SlotType()
		if !ok || st != (SlotType{ColorCode: 3, DataType: DataTypeCSBK}) || b.Center() != SyncBSData {
			t.Fatalf("slot type %+v / sync", st)
		}
	}
}

func TestBPTCErrorCorrection(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	var p [12]byte
	r.Read(p[:])
	clean := BuildDataBurst(p, 1, DataTypeVoiceLCHeader)
	// Every single bit error in the 196 BPTC bits.
	for i := 0; i < 196; i++ {
		b := clean
		pos := bptcPos(i)
		b.SetBit(pos, !b.Bit(pos))
		if got, ok := BPTCDecode(&b); !ok || got != p {
			t.Fatalf("single error at transmitted bit %d not corrected", i)
		}
	}
	// Random double and triple errors (interleaving spreads them over
	// distinct rows/columns most of the time).
	fixed := 0
	for n := 0; n < 500; n++ {
		b := clean
		for _, i := range r.Perm(196)[:3] {
			pos := bptcPos(i)
			b.SetBit(pos, !b.Bit(pos))
		}
		if got, ok := BPTCDecode(&b); ok && got == p {
			fixed++
		} else if ok && got != p {
			t.Fatalf("triple error silently miscorrected")
		}
	}
	if fixed < 450 {
		t.Errorf("only %d/500 triple errors corrected", fixed)
	}
}

func TestSlotTypeErrors(t *testing.T) {
	var b Burst
	b.SetSlotType(SlotType{ColorCode: 15, DataType: DataTypeTerminatorLC})
	for _, i := range []int{98, 107, 156, 165} {
		b.SetBit(i, !b.Bit(i))
	}
	// 4 errors exceed the guaranteed capability; flip one back.
	b.SetBit(98, !b.Bit(98))
	st, ok := b.SlotType()
	if !ok || st.ColorCode != 15 || st.DataType != DataTypeTerminatorLC {
		t.Fatalf("slot type with 3 errors: %+v %v", st, ok)
	}
}

func TestFullLC(t *testing.T) {
	lc := NewVoiceLC(3225843, 91, true)
	for _, dt := range []uint8{DataTypeVoiceLCHeader, DataTypeTerminatorLC} {
		full, err := EncodeFullLC(lc, dt)
		if err != nil {
			t.Fatal(err)
		}
		got, err := DecodeFullLC(full, dt)
		if err != nil || got != lc {
			t.Fatalf("dt %d: %v %v", dt, got, err)
		}
		other := uint8(DataTypeVoiceLCHeader + DataTypeTerminatorLC - dt)
		if _, err := DecodeFullLC(full, other); err == nil {
			t.Errorf("dt %d LC accepted with the other mask", dt)
		}
		full[4] ^= 0x5A
		if got, err := DecodeFullLC(full, dt); err != nil || got != lc {
			t.Errorf("dt %d: one bad byte not corrected", dt)
		}
	}
	if _, err := EncodeFullLC(lc, DataTypeCSBK); err == nil {
		t.Error("CSBK accepted as full LC data type")
	}
	priv := NewVoiceLC(1, 2, false)
	if priv.FLCO != FLCOUnitToUnit || ParseLC(priv.Bytes()) != priv {
		t.Error("private LC")
	}
}
