package main

import "github.com/fernandofatech/qrv-hotspot/daemon/internal/dmr"

// txStream builds one outgoing DMR voice call burst by burst (the cross-mode cannot wait for the
// whole call like dmr.BuildStream does).
type txStream struct {
	cfg   dmr.StreamConfig
	lc    dmr.LC
	frags [4]uint32
	seq   uint8
	n     int // next voice burst, 0..5 = A..F
}

func newTxStream(cfg dmr.StreamConfig) *txStream {
	lc := dmr.NewVoiceLC(cfg.Src, cfg.Dst, cfg.Group)
	return &txStream{cfg: cfg, lc: lc, frags: dmr.EncodeEmbeddedLC(lc), seq: cfg.StartSeq}
}

func (t *txStream) pkt(ft dmr.FrameType, dt uint8, b dmr.Burst) []byte {
	p := &dmr.Packet{Seq: t.seq, Src: t.cfg.Src & 0xFFFFFF, Dst: t.cfg.Dst & 0xFFFFFF, RepeaterID: t.cfg.RepeaterID,
		Slot: t.cfg.Slot, Private: !t.cfg.Group, FrameType: ft, DataType: dt, StreamID: t.cfg.StreamID, Burst: b,
		HasSignal: true}
	t.seq++
	return p.Build()
}

func (t *txStream) lcBursts(dt uint8, count int) [][]byte {
	b, err := dmr.BuildLCBurst(t.lc, t.cfg.ColorCode, dt)
	if err != nil {
		return nil
	}
	var out [][]byte
	for i := 0; i < count; i++ {
		out = append(out, t.pkt(dmr.FrameDataSync, dt, b))
	}
	return out
}

func (t *txStream) Header() [][]byte {
	return t.lcBursts(dmr.DataTypeVoiceLCHeader, dmr.DefaultHeaderCount)
}

func (t *txStream) Terminator() [][]byte { return t.lcBursts(dmr.DataTypeTerminatorLC, 1) }

func (t *txStream) Voice(frames [3][9]byte) []byte {
	var f [3]dmr.AMBEFrame
	for i := range frames {
		f[i] = dmr.AMBEFrame(frames[i])
	}
	b := dmr.VoiceBurst(t.n, f, t.cfg.ColorCode, t.frags)
	var p []byte
	if t.n == 0 {
		p = t.pkt(dmr.FrameVoiceSync, 0, b)
	} else {
		p = t.pkt(dmr.FrameVoice, uint8(t.n), b)
	}
	t.n = (t.n + 1) % 6
	return p
}
