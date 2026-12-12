package dmr

import (
	"math/rand"
	"testing"
)

func randomFrames(r *rand.Rand, n int) []AMBEFrame {
	out := make([]AMBEFrame, n)
	for i := range out {
		r.Read(out[i][:])
	}
	return out
}

func TestBuildStream(t *testing.T) {
	r := rand.New(rand.NewSource(9))
	silence := AMBEFrame{0xB9, 0xE8, 0x81, 0x52, 0x61, 0x73, 0x00, 0x2A, 0x6B}
	cfg := StreamConfig{Slot: 2, Src: 3225843, Dst: 91, Group: true, ColorCode: 1,
		StreamID: 0x01020304, RepeaterID: 724000101, Silence: silence, StartSeq: 250}
	frames := randomFrames(r, 3*13+1) // 14 bursts, last one padded
	pkts, err := BuildStream(cfg, frames)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkts) != DefaultHeaderCount+14+1 {
		t.Fatalf("%d packets", len(pkts))
	}
	for i, p := range pkts {
		if p.Seq != uint8(250+i) {
			t.Errorf("packet %d seq %d", i, p.Seq)
		}
		raw := p.Build()
		q, err := ParsePacket(raw)
		if err != nil || *q != *p {
			t.Fatalf("packet %d does not round trip", i)
		}
		if q.Slot != 2 || q.Private || q.StreamID != cfg.StreamID || q.Src != cfg.Src || q.Dst != cfg.Dst {
			t.Errorf("packet %d header fields %+v", i, q)
		}
	}
	if pkts[0].FrameType != FrameDataSync || pkts[0].DataType != DataTypeVoiceLCHeader ||
		pkts[len(pkts)-1].DataType != DataTypeTerminatorLC || pkts[len(pkts)-1].FrameType != FrameDataSync {
		t.Error("header/terminator placement")
	}
	for i, p := range pkts[DefaultHeaderCount : DefaultHeaderCount+14] {
		if p.VoiceIndex() != i%6 || (i%6 == 0) != (p.FrameType == FrameVoiceSync) {
			t.Errorf("voice burst %d: frametype %v dt %d", i, p.FrameType, p.DataType)
		}
	}

	var d StreamDecoder
	for _, p := range pkts {
		q, _ := ParsePacket(p.Build())
		if err := d.Add(q); err != nil {
			t.Fatal(err)
		}
	}
	want := NewVoiceLC(cfg.Src, cfg.Dst, true)
	if d.Source != LCHeader || d.LC != want || !d.Ended || d.Errors != 0 {
		t.Fatalf("decoder: %v %v ended %v errors %d", d.LC, d.Source, d.Ended, d.Errors)
	}
	if len(d.Frames) != 42 {
		t.Fatalf("%d frames", len(d.Frames))
	}
	for i, f := range frames {
		if d.Frames[i] != f {
			t.Fatalf("frame %d differs", i)
		}
	}
	if d.Frames[40] != silence || d.Frames[41] != silence {
		t.Error("padding is not the silence frame")
	}

	// Late entry: skip the headers and the first two bursts.
	var late StreamDecoder
	for _, p := range pkts[DefaultHeaderCount+2:] {
		late.Add(p)
	}
	if late.Source != LCEmbedded || late.LC != want {
		t.Fatalf("late entry: %v from %v", late.LC, late.Source)
	}
	if err := late.Add(&Packet{StreamID: 99}); err != ErrOtherStream {
		t.Errorf("other stream: %v", err)
	}
}

func TestBuildStreamPrivateAndHeaders(t *testing.T) {
	cfg := StreamConfig{Slot: 1, Src: 1, Dst: 2, Group: false, HeaderCount: 3}
	pkts, err := BuildStream(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkts) != 4 {
		t.Fatalf("%d packets", len(pkts))
	}
	lc, st, err := ParseLCBurst(&pkts[0].Burst)
	if err != nil || lc.FLCO != FLCOUnitToUnit || st.ColorCode != 0 || !pkts[0].Private || pkts[0].Slot != 1 {
		t.Fatalf("private header: %v %+v %v", lc, st, err)
	}
	if _, err := BuildStream(StreamConfig{Slot: 3}, nil); err == nil {
		t.Error("slot 3 accepted")
	}
}
