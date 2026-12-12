// Package dmr implements the DMR air-interface framing layer described in
// ETSI TS 102 361-1: the 264-bit burst layout, sync patterns, slot type,
// BPTC(196,96), full link control with RS(12,9), the EMB field, embedded
// link control and the placement of the three 72-bit AMBE frames in a voice
// burst. It also parses and builds the "DMRD" packets used by the
// MMDVM/Homebrew repeater network protocol.
//
// AMBE frames are treated as opaque 72-bit values ([9]byte); the vocoder FEC
// lives in a separate package.
//
// Written from the ETSI definitions; licensed GPL-2.0-or-later.
package dmr

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// DMRD packet sizes.
const (
	// PacketLen is the length of a DMRD packet carrying BER and RSSI.
	PacketLen = 55
	// PacketLenShort is the length of a DMRD packet without BER and RSSI.
	PacketLenShort = 53
)

// FrameType is the frame type field of the DMRD flags byte (bits 5-4).
type FrameType uint8

// Frame types of a DMRD packet.
const (
	FrameVoice     FrameType = 0 // voice burst B..F (data type field = voice sequence)
	FrameVoiceSync FrameType = 1 // voice burst A, carrying the voice sync pattern
	FrameDataSync  FrameType = 2 // data burst (data type field = slot type data type)
)

func (f FrameType) String() string {
	switch f {
	case FrameVoice:
		return "voice"
	case FrameVoiceSync:
		return "voice-sync"
	case FrameDataSync:
		return "data-sync"
	}
	return fmt.Sprintf("frametype(%d)", uint8(f))
}

// Data types carried in the slot type field (ETSI TS 102 361-1 clause 9.3.6).
const (
	DataTypePIHeader      = 0
	DataTypeVoiceLCHeader = 1
	DataTypeTerminatorLC  = 2
	DataTypeCSBK          = 3
	DataTypeMBCHeader     = 4
	DataTypeMBCCont       = 5
	DataTypeDataHeader    = 6
	DataTypeRate12        = 7
	DataTypeRate34        = 8
	DataTypeIdle          = 9
	DataTypeRate1         = 10
)

// Packet is a decoded DMRD network packet.
type Packet struct {
	Seq        uint8
	Src        uint32 // 24 bit source radio ID
	Dst        uint32 // 24 bit destination (talkgroup or radio ID)
	RepeaterID uint32
	Slot       int  // 1 or 2
	Private    bool // true for a unit-to-unit (private) call, false for group
	FrameType  FrameType
	// DataType is the slot type data type for FrameDataSync, or the voice
	// sequence 0..5 (A..F) for voice frames.
	DataType uint8
	StreamID uint32
	Burst    Burst
	// HasSignal reports whether BER and RSSI were present (55 byte packet).
	HasSignal bool
	BER       uint8
	RSSI      uint8
}

// ErrNotDMRD is returned by ParsePacket for data that is not a DMRD packet.
var ErrNotDMRD = errors.New("dmr: not a DMRD packet")

// Flags returns the DMRD flags byte for the packet.
func (p *Packet) Flags() byte {
	var f byte
	if p.Slot == 2 {
		f |= 0x80
	}
	if p.Private {
		f |= 0x40
	}
	f |= byte(p.FrameType&3) << 4
	f |= p.DataType & 0x0F
	return f
}

// ParsePacket decodes a DMRD packet of 53 or 55 bytes.
func ParsePacket(b []byte) (*Packet, error) {
	if len(b) < 4 || string(b[:4]) != "DMRD" {
		return nil, ErrNotDMRD
	}
	if len(b) != PacketLen && len(b) != PacketLenShort {
		return nil, fmt.Errorf("dmr: DMRD packet length %d, want %d or %d", len(b), PacketLenShort, PacketLen)
	}
	p := &Packet{
		Seq:        b[4],
		Src:        uint32(b[5])<<16 | uint32(b[6])<<8 | uint32(b[7]),
		Dst:        uint32(b[8])<<16 | uint32(b[9])<<8 | uint32(b[10]),
		RepeaterID: binary.BigEndian.Uint32(b[11:15]),
		StreamID:   binary.BigEndian.Uint32(b[16:20]),
	}
	f := b[15]
	p.Slot = 1
	if f&0x80 != 0 {
		p.Slot = 2
	}
	p.Private = f&0x40 != 0
	p.FrameType = FrameType(f>>4) & 3
	p.DataType = f & 0x0F
	copy(p.Burst[:], b[20:53])
	if len(b) == PacketLen {
		p.HasSignal = true
		p.BER = b[53]
		p.RSSI = b[54]
	}
	return p, nil
}

// Build encodes the packet. The result is 55 bytes when HasSignal is set,
// 53 bytes otherwise.
func (p *Packet) Build() []byte {
	n := PacketLenShort
	if p.HasSignal {
		n = PacketLen
	}
	b := make([]byte, n)
	copy(b, "DMRD")
	b[4] = p.Seq
	b[5], b[6], b[7] = byte(p.Src>>16), byte(p.Src>>8), byte(p.Src)
	b[8], b[9], b[10] = byte(p.Dst>>16), byte(p.Dst>>8), byte(p.Dst)
	binary.BigEndian.PutUint32(b[11:15], p.RepeaterID)
	b[15] = p.Flags()
	binary.BigEndian.PutUint32(b[16:20], p.StreamID)
	copy(b[20:53], p.Burst[:])
	if p.HasSignal {
		b[53] = p.BER
		b[54] = p.RSSI
	}
	return b
}

// IsVoice reports whether the packet carries a voice burst (A..F).
func (p *Packet) IsVoice() bool {
	return p.FrameType == FrameVoice || p.FrameType == FrameVoiceSync
}

// VoiceIndex returns the voice burst index 0..5 (A..F) of a voice packet.
func (p *Packet) VoiceIndex() int {
	if p.FrameType == FrameVoiceSync {
		return 0
	}
	return int(p.DataType)
}
