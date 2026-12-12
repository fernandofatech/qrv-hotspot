package dmr

import (
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

// loadCapture reads testdata/tg91.dmrd, a real DMRGateway -> MMDVMHost
// capture of BrandMeister TG 91: records of big-endian float64 unix time,
// u16 length, then the raw DMRD packet.
func loadCapture(t testing.TB) []*Packet {
	t.Helper()
	data, err := os.ReadFile("testdata/tg91.dmrd")
	if err != nil {
		t.Fatalf("read capture: %v", err)
	}
	var out []*Packet
	for len(data) > 0 {
		if len(data) < 10 {
			t.Fatalf("truncated record header")
		}
		n := int(binary.BigEndian.Uint16(data[8:10]))
		data = data[10:]
		if len(data) < n {
			t.Fatalf("truncated record")
		}
		p, err := ParsePacket(data[:n])
		if err != nil {
			t.Fatalf("parse record %d: %v", len(out), err)
		}
		out = append(out, p)
		data = data[n:]
	}
	return out
}

// superframe is the voice bursts A..F of one superframe, in capture order.
type superframe struct {
	stream uint32
	pkts   []*Packet
}

// superframes groups the voice packets of the capture, starting a new group
// at each voice sync burst or stream change.
func superframes(ps []*Packet) []superframe {
	var out []superframe
	for _, p := range ps {
		if !p.IsVoice() {
			continue
		}
		if p.FrameType == FrameVoiceSync || len(out) == 0 || out[len(out)-1].stream != p.StreamID {
			out = append(out, superframe{stream: p.StreamID})
		}
		sf := &out[len(out)-1]
		sf.pkts = append(sf.pkts, p)
	}
	return out
}

// complete reports whether the superframe has bursts A..F in order.
func (sf superframe) complete() bool {
	if len(sf.pkts) != 6 {
		return false
	}
	for i, p := range sf.pkts {
		if p.VoiceIndex() != i {
			return false
		}
	}
	return true
}

func TestCaptureInventory(t *testing.T) {
	ps := loadCapture(t)
	if len(ps) != 1954 {
		t.Errorf("packets = %d, want 1954", len(ps))
	}
	counts := map[string]int{}
	for _, p := range ps {
		switch p.FrameType {
		case FrameDataSync:
			counts[fmt.Sprintf("data%d", p.DataType)]++
		case FrameVoiceSync:
			counts["A"]++
		case FrameVoice:
			counts[string(rune('A'+p.DataType))]++
		}
		if !p.HasSignal {
			t.Errorf("packet without BER/RSSI")
		}
		if got, err := ParsePacket(p.Build()); err != nil || *got != *p {
			t.Fatalf("Build/Parse round trip changed the packet")
		}
	}
	if counts["data1"] != 17 || counts["data2"] != 5 || counts["A"] != 321 {
		t.Errorf("unexpected inventory %v", counts)
	}
	t.Logf("inventory: %v", counts)
}

func TestCaptureHeadersAndTerminators(t *testing.T) {
	n := 0
	for _, p := range loadCapture(t) {
		if p.FrameType != FrameDataSync {
			continue
		}
		if p.Burst.DetectSync() != SyncKindBSData || p.Burst.Center() != SyncBSData {
			t.Errorf("data burst without exact BS data sync: %012x", p.Burst.Center())
		}
		lc, st, err := ParseLCBurst(&p.Burst)
		if err != nil {
			t.Fatalf("seq %d: %v", p.Seq, err)
		}
		if st.DataType != p.DataType {
			t.Errorf("slot type data type %d, DMRD says %d", st.DataType, p.DataType)
		}
		// Check the raw codeword too, without any correction.
		payload, ok := BPTCDecode(&p.Burst)
		if !ok {
			t.Errorf("BPTC check failed")
		}
		mask, _ := rsMask(st.DataType)
		for i := 0; i < 3; i++ {
			payload[9+i] ^= mask[i]
		}
		if !RS129Check(payload) {
			t.Errorf("RS(12,9) syndrome not zero")
		}
		if lc.Src != p.Src || lc.Dst != p.Dst {
			t.Errorf("LC src/dst %d/%d, packet %d/%d", lc.Src, lc.Dst, p.Src, p.Dst)
		}
		if lc.FLCO != FLCOGroupVoice || p.Private {
			t.Errorf("expected group call, FLCO %d", lc.FLCO)
		}
		re, err := BuildLCBurst(lc, st.ColorCode, st.DataType)
		if err != nil {
			t.Fatal(err)
		}
		if re != p.Burst {
			t.Errorf("re-encoded burst differs:\n got %x\nwant %x", re, p.Burst)
		}
		n++
	}
	if n != 22 {
		t.Errorf("checked %d data bursts, want 22", n)
	}
}

// streamLCs returns the header LC of every stream in the capture.
func streamLCs(t *testing.T, ps []*Packet) map[uint32]LC {
	out := map[uint32]LC{}
	for _, p := range ps {
		if p.FrameType == FrameDataSync && p.DataType == DataTypeVoiceLCHeader {
			lc, _, err := ParseLCBurst(&p.Burst)
			if err != nil {
				t.Fatal(err)
			}
			out[p.StreamID] = lc
		}
	}
	return out
}

// TestCaptureEmbedded checks every EMB and reassembles the embedded LC of
// each complete superframe.
//
// Network note: BrandMeister replaces the embedded voice LC of some
// superframes with a talker alias block (FLCO 4..7). Those decode correctly
// but naturally differ from the header LC; they are counted separately.
func TestCaptureEmbedded(t *testing.T) {
	ps := loadCapture(t)
	hdr := streamLCs(t, ps)
	var nVoice, nAlias int
	for _, p := range ps {
		if p.FrameType == FrameVoiceSync {
			if p.Burst.Center() != SyncBSVoice {
				t.Errorf("voice A without exact BS voice sync: %012x", p.Burst.Center())
			}
			continue
		}
		if p.FrameType != FrameVoice {
			continue
		}
		e, ok := p.Burst.EMB()
		if !ok {
			t.Fatalf("EMB of seq %d does not decode", p.Seq)
		}
		if e.ColorCode != 1 || e.PI {
			t.Errorf("unexpected EMB %+v", e)
		}
		want := LCSSSingle
		if p.DataType >= 1 && p.DataType <= 4 {
			want = int(EmbeddedLCSS[p.DataType-1])
		}
		if int(e.LCSS) != want {
			t.Errorf("burst %c LCSS %d, want %d", 'A'+p.DataType, e.LCSS, want)
		}
		if p.DataType == 5 && p.Burst.EmbeddedFragment() != NullFragment {
			t.Errorf("burst F fragment %08x, want null", p.Burst.EmbeddedFragment())
		}
	}
	for _, sf := range superframes(ps) {
		if !sf.complete() {
			continue
		}
		var frags [4]uint32
		for i := 0; i < 4; i++ {
			frags[i] = sf.pkts[1+i].Burst.EmbeddedFragment()
		}
		lb, err := DecodeEmbeddedLCBytes(frags)
		if err != nil {
			t.Fatalf("embedded LC of stream %08x: %v", sf.stream, err)
		}
		lc := ParseLC(lb)
		if isVoiceFLCO(lc.FLCO) {
			nVoice++
			if h, ok := hdr[sf.stream]; ok && lc != h {
				t.Errorf("embedded LC %v != header LC %v", lc, h)
			}
		} else {
			nAlias++
			if lc.FLCO < 4 || lc.FLCO > 7 {
				t.Errorf("unexpected embedded FLCO %d", lc.FLCO)
			}
		}
		if EncodeEmbeddedLCBytes(lb) != frags {
			t.Errorf("re-encoded embedded LC differs")
		}
	}
	// The capture alternates voice LC and talker alias superframes.
	if nVoice < 150 || nAlias < 150 {
		t.Errorf("only %d embedded voice LCs and %d talker alias blocks", nVoice, nAlias)
	}
	t.Logf("embedded LCs: %d voice LC, %d talker alias", nVoice, nAlias)
}

// TestCaptureVoiceRebuild rebuilds every voice burst from its extracted AMBE
// frames plus regenerated sync, EMB and embedded fragment. In complete
// superframes the fragments come from the superframe's own embedded LC
// (voice LC or talker alias).
//
// Network note: the capture has a few incomplete superframes (bursts lost
// between BrandMeister and DMRGateway, or a stream starting/ending mid
// superframe). Their embedded LC cannot be reassembled, and BrandMeister may
// have put a talker alias there instead of the voice LC, so when the header
// LC fragment does not match, the 32 fragment bits (116-147) are excluded
// and the rest of the burst (AMBE, sync/EMB) must still match.
func TestCaptureVoiceRebuild(t *testing.T) {
	ps := loadCapture(t)
	hdr := streamLCs(t, ps)
	var full, fragOnly, partial int
	var fragMask Burst
	for i := 116; i < 148; i++ {
		fragMask.SetBit(i, true)
	}
	for _, sf := range superframes(ps) {
		var frags [4]uint32
		if sf.complete() {
			for i := 0; i < 4; i++ {
				frags[i] = sf.pkts[1+i].Burst.EmbeddedFragment()
			}
			lb, err := DecodeEmbeddedLCBytes(frags)
			if err != nil {
				t.Fatal(err)
			}
			frags = EncodeEmbeddedLCBytes(lb)
		} else {
			partial++
			frags = EncodeEmbeddedLC(hdr[sf.stream])
		}
		for _, p := range sf.pkts {
			b := VoiceBurst(p.VoiceIndex(), p.Burst.AMBE(), 1, frags)
			if b == p.Burst {
				full++
				continue
			}
			same := !sf.complete()
			for i := range b {
				if (b[i]^p.Burst[i])&^fragMask[i] != 0 {
					same = false
				}
			}
			if !same {
				t.Errorf("stream %08x burst %c rebuilt differently:\n got %x\nwant %x",
					sf.stream, 'A'+p.VoiceIndex(), b, p.Burst)
			}
			fragOnly++
		}
	}
	if fragOnly > 4*partial {
		t.Errorf("%d fragment-only differences for %d partial superframes", fragOnly, partial)
	}
	t.Logf("rebuilt %d voice bursts bit-identically, %d identical except the embedded fragment (%d partial superframes)",
		full, fragOnly, partial)
}

// TestCaptureDecoder runs each stream through the StreamDecoder.
func TestCaptureDecoder(t *testing.T) {
	ps := loadCapture(t)
	decs := map[uint32]*StreamDecoder{}
	var order []uint32
	voice := map[uint32]int{}
	for _, p := range ps {
		d := decs[p.StreamID]
		if d == nil {
			d = &StreamDecoder{}
			decs[p.StreamID] = d
			order = append(order, p.StreamID)
		}
		if err := d.Add(p); err != nil {
			t.Fatal(err)
		}
		if p.IsVoice() {
			voice[p.StreamID]++
		}
	}
	for _, id := range order {
		d := decs[id]
		if d.Source != LCHeader || d.Errors != 0 {
			t.Errorf("stream %08x: source %v, errors %d", id, d.Source, d.Errors)
		}
		if len(d.Frames) != 3*voice[id] {
			t.Errorf("stream %08x: %d frames for %d bursts", id, len(d.Frames), voice[id])
		}
		t.Logf("stream %08x: %v, %d AMBE frames, ended=%v, %d talker alias blocks",
			id, d.LC, len(d.Frames), d.Ended, len(d.OtherEmbedded))
	}
}

// TestCaptureLateEntry drops the data bursts and checks that the LC is
// recovered from the embedded LC.
func TestCaptureLateEntry(t *testing.T) {
	ps := loadCapture(t)
	hdr := streamLCs(t, ps)
	decs := map[uint32]*StreamDecoder{}
	for _, p := range ps {
		if p.FrameType == FrameDataSync {
			continue
		}
		d := decs[p.StreamID]
		if d == nil {
			d = &StreamDecoder{}
			decs[p.StreamID] = d
		}
		if err := d.Add(p); err != nil {
			t.Fatal(err)
		}
	}
	for id, d := range decs {
		if d.Source != LCEmbedded || d.LC != hdr[id] {
			t.Errorf("stream %08x: late entry gave %v from %v, want %v", id, d.LC, d.Source, hdr[id])
		}
	}
}
