package dmr

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestPacketRoundTrip(t *testing.T) {
	p := &Packet{Seq: 7, Src: 0x123456, Dst: 91, RepeaterID: 724123401, Slot: 2, Private: false,
		FrameType: FrameVoice, DataType: 3, StreamID: 0xDEADBEEF, HasSignal: true, BER: 5, RSSI: 60}
	for i := range p.Burst {
		p.Burst[i] = byte(i * 7)
	}
	b := p.Build()
	if len(b) != PacketLen || b[15] != 0x83 {
		t.Fatalf("len %d flags %02x", len(b), b[15])
	}
	got, err := ParsePacket(b)
	if err != nil || *got != *p {
		t.Fatalf("round trip: %+v %v", got, err)
	}
	p.HasSignal, p.BER, p.RSSI = false, 0, 0
	p.Slot, p.Private, p.FrameType, p.DataType = 1, true, FrameDataSync, DataTypeTerminatorLC
	b = p.Build()
	if len(b) != PacketLenShort || b[15] != 0x62 {
		t.Fatalf("short len %d flags %02x", len(b), b[15])
	}
	if got, err = ParsePacket(b); err != nil || *got != *p {
		t.Fatalf("short round trip: %+v %v", got, err)
	}
	if _, err := ParsePacket([]byte("DMRA0000")); err != ErrNotDMRD {
		t.Errorf("non-DMRD: %v", err)
	}
	if _, err := ParsePacket(b[:40]); err == nil {
		t.Errorf("short packet accepted")
	}
	if !bytes.Equal(b[:4], []byte("DMRD")) {
		t.Errorf("magic")
	}
}

func TestBurstBits(t *testing.T) {
	var b Burst
	b.SetBit(0, true)
	b.SetBit(263, true)
	if b[0] != 0x80 || b[32] != 0x01 || !b.Bit(0) || !b.Bit(263) || b.Bit(1) {
		t.Fatalf("bit ops: %x", b)
	}
	b.SetBit(0, false)
	if b[0] != 0 {
		t.Fatal("clear bit")
	}
	b.SetCenter(SyncBSVoice)
	if b.Center() != SyncBSVoice || b[13] != 0x07 || b[19] != 0x70 {
		t.Fatalf("centre: %x", b)
	}
	r := rand.New(rand.NewSource(4))
	var src Burst
	r.Read(src[:])
	p := src.Payload()
	var dst Burst
	dst.SetPayload(p)
	dst.SetCenter(src.Center())
	if dst != src {
		t.Fatal("payload/centre round trip")
	}
}

func TestSyncDetection(t *testing.T) {
	for _, c := range []struct {
		p uint64
		k SyncKind
	}{{SyncBSVoice, SyncKindBSVoice}, {SyncBSData, SyncKindBSData}, {SyncMSVoice, SyncKindMSVoice}, {SyncMSData, SyncKindMSData}} {
		var b Burst
		b.SetSync(c.p)
		if b.DetectSync() != c.k {
			t.Errorf("%012x not detected as %v", c.p, c.k)
		}
		v := c.p ^ 1 ^ 1<<20 ^ 1<<33 ^ 1<<47 // 4 bit errors
		if k, d := DetectSyncPattern(v, SyncTolerance); k != c.k || d != 4 {
			t.Errorf("%012x with 4 errors: %v %d", c.p, k, d)
		}
		if k, _ := DetectSyncPattern(v^1<<10^1<<11, SyncTolerance); k != SyncNone {
			t.Errorf("%012x with 6 errors still detected as %v", c.p, k)
		}
	}
	if k, _ := DetectSyncPattern(0, SyncTolerance); k != SyncNone {
		t.Errorf("zero detected as %v", k)
	}
}

func TestAMBEPlacement(t *testing.T) {
	var f [3]AMBEFrame
	f[0][0] = 0x80  // frame 1 bit 0 -> burst bit 0
	f[1][4] = 0x08  // frame 2 bit 36 -> burst bit 72+36+48 = 156
	f[1][4] |= 0x10 // frame 2 bit 35 -> burst bit 107
	f[2][8] = 0x01  // frame 3 bit 71 -> burst bit 263
	var b Burst
	b.SetAMBE(f)
	for i := 0; i < 264; i++ {
		want := i == 0 || i == 107 || i == 156 || i == 263
		if b.Bit(i) != want {
			t.Fatalf("bit %d = %v", i, b.Bit(i))
		}
	}
	r := rand.New(rand.NewSource(5))
	for n := 0; n < 100; n++ {
		for i := range f {
			r.Read(f[i][:])
		}
		var b Burst
		b.SetSync(SyncBSVoice)
		b.SetAMBE(f)
		if b.AMBE() != f || b.Center() != SyncBSVoice {
			t.Fatal("AMBE round trip disturbed data or sync")
		}
	}
}
