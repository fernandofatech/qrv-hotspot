package dmr

import (
	"errors"
	"fmt"
)

// DefaultHeaderCount is the number of voice LC header bursts sent before
// the voice when StreamConfig.HeaderCount is zero.
const DefaultHeaderCount = 2

// StreamConfig describes an outgoing voice call.
type StreamConfig struct {
	Slot       int // 1 or 2
	Src, Dst   uint32
	Group      bool
	ColorCode  uint8
	StreamID   uint32
	RepeaterID uint32
	// HeaderCount is the number of voice LC header bursts; 0 means
	// DefaultHeaderCount.
	HeaderCount int
	// Silence is the AMBE frame used to pad the last voice burst to three
	// frames. The caller supplies it (it depends on the vocoder FEC layer).
	Silence AMBEFrame
	// StartSeq is the DMRD sequence number of the first packet.
	StartSeq uint8
	// LC overrides the link control derived from Src/Dst/Group when set.
	LC *LC
}

func (c *StreamConfig) lc() LC {
	if c.LC != nil {
		return *c.LC
	}
	return NewVoiceLC(c.Src, c.Dst, c.Group)
}

// VoiceBurst builds voice burst n (0..5 = A..F) of a superframe carrying the
// given AMBE frames and embedded LC fragments: A gets the BS voice sync,
// B..E the EMB with LCSS 1,3,3,2 and fragments 0..3, F the EMB with LCSS 0
// and the null fragment.
func VoiceBurst(n int, frames [3]AMBEFrame, cc uint8, frags [4]uint32) Burst {
	var b Burst
	b.SetAMBE(frames)
	switch {
	case n == 0:
		b.SetSync(SyncBSVoice)
	case n >= 1 && n <= 4:
		b.SetEMB(EMB{ColorCode: cc, LCSS: EmbeddedLCSS[n-1]})
		b.SetEmbeddedFragment(frags[n-1])
	default:
		b.SetEMB(EMB{ColorCode: cc, LCSS: LCSSSingle})
		b.SetEmbeddedFragment(NullFragment)
	}
	return b
}

// BuildStream produces the DMRD packets of a complete voice call: the voice
// LC headers, superframes A..F carrying the AMBE frames three per burst (the
// last burst padded with cfg.Silence) and a terminator with LC. Sequence
// numbers increment from cfg.StartSeq.
func BuildStream(cfg StreamConfig, frames []AMBEFrame) ([]*Packet, error) {
	if cfg.Slot != 1 && cfg.Slot != 2 {
		return nil, fmt.Errorf("dmr: invalid slot %d", cfg.Slot)
	}
	lc := cfg.lc()
	hdrs := cfg.HeaderCount
	if hdrs <= 0 {
		hdrs = DefaultHeaderCount
	}
	seq := cfg.StartSeq
	var out []*Packet
	add := func(ft FrameType, dt uint8, b Burst) {
		out = append(out, &Packet{
			Seq: seq, Src: cfg.Src & 0xFFFFFF, Dst: cfg.Dst & 0xFFFFFF, RepeaterID: cfg.RepeaterID,
			Slot: cfg.Slot, Private: !cfg.Group, FrameType: ft, DataType: dt,
			StreamID: cfg.StreamID, Burst: b, HasSignal: true,
		})
		seq++
	}
	hdr, err := BuildLCBurst(lc, cfg.ColorCode, DataTypeVoiceLCHeader)
	if err != nil {
		return nil, err
	}
	for i := 0; i < hdrs; i++ {
		add(FrameDataSync, DataTypeVoiceLCHeader, hdr)
	}
	frags := EncodeEmbeddedLC(lc)
	for i, n := 0, 0; i < len(frames); i, n = i+3, (n+1)%6 {
		var f [3]AMBEFrame
		for j := 0; j < 3; j++ {
			if i+j < len(frames) {
				f[j] = frames[i+j]
			} else {
				f[j] = cfg.Silence
			}
		}
		b := VoiceBurst(n, f, cfg.ColorCode, frags)
		if n == 0 {
			add(FrameVoiceSync, 0, b)
		} else {
			add(FrameVoice, uint8(n), b)
		}
	}
	term, err := BuildLCBurst(lc, cfg.ColorCode, DataTypeTerminatorLC)
	if err != nil {
		return nil, err
	}
	add(FrameDataSync, DataTypeTerminatorLC, term)
	return out, nil
}

// LCSource tells where a StreamDecoder obtained its link control.
type LCSource int

// LC sources.
const (
	LCNone       LCSource = iota
	LCHeader              // voice LC header burst
	LCEmbedded            // embedded LC in voice bursts B..E (late entry)
	LCTerminator          // terminator with LC
)

func (s LCSource) String() string {
	return [...]string{"none", "header", "embedded", "terminator"}[s]
}

// ErrOtherStream is returned by StreamDecoder.Add for a packet whose stream
// ID differs from the first packet seen.
var ErrOtherStream = errors.New("dmr: packet belongs to another stream")

// StreamDecoder recovers the link control and the AMBE frames of one
// incoming voice stream from its DMRD packets, fed in order.
type StreamDecoder struct {
	StreamID uint32
	started  bool

	// LC is the voice call link control, valid when Source != LCNone.
	LC     LC
	Source LCSource
	// Frames holds the AMBE frames in order, three per voice burst.
	Frames []AMBEFrame
	// OtherEmbedded collects embedded LCs that are not voice call LCs
	// (for example talker alias blocks, FLCO 4..7), as raw bytes.
	OtherEmbedded [][9]byte
	// Ended is set once a terminator with LC was seen.
	Ended bool
	// Errors counts bursts whose signalling failed to decode.
	Errors int

	asm EmbeddedLCAssembler
}

func isVoiceFLCO(flco uint8) bool { return flco == FLCOGroupVoice || flco == FLCOUnitToUnit }

// Add feeds one packet of the stream.
func (d *StreamDecoder) Add(p *Packet) error {
	if !d.started {
		d.started, d.StreamID = true, p.StreamID
	} else if p.StreamID != d.StreamID {
		return ErrOtherStream
	}
	switch p.FrameType {
	case FrameDataSync:
		if p.DataType != DataTypeVoiceLCHeader && p.DataType != DataTypeTerminatorLC {
			return nil
		}
		lc, _, err := ParseLCBurst(&p.Burst)
		if err != nil {
			d.Errors++
			return err
		}
		if p.DataType == DataTypeTerminatorLC {
			d.Ended = true
			if d.Source == LCNone {
				d.LC, d.Source = lc, LCTerminator
			}
		} else if d.Source != LCHeader {
			d.LC, d.Source = lc, LCHeader
		}
	case FrameVoiceSync, FrameVoice:
		f := p.Burst.AMBE()
		d.Frames = append(d.Frames, f[0], f[1], f[2])
		if p.FrameType == FrameVoiceSync {
			d.asm.Reset()
			return nil
		}
		e, ok := p.Burst.EMB()
		if !ok {
			d.Errors++
			d.asm.Reset()
			return nil
		}
		lb, err := d.asm.AddBytes(e, p.Burst.EmbeddedFragment())
		switch {
		case err == nil:
			lc := ParseLC(lb)
			if !isVoiceFLCO(lc.FLCO) {
				d.OtherEmbedded = append(d.OtherEmbedded, lb)
			} else if d.Source == LCNone {
				d.LC, d.Source = lc, LCEmbedded
			}
		case errors.Is(err, ErrLCCheck):
			d.Errors++
		}
	}
	return nil
}
