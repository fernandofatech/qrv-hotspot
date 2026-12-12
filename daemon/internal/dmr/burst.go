package dmr

import "math/bits"

// BurstBits is the number of bits in a DMR burst.
const BurstBits = 264

// Burst is a 264-bit DMR burst, bit 0 being the most significant bit of
// byte 0. Bits 0-107 and 156-263 carry the payload, bits 108-155 the centre
// field (sync, or EMB plus an embedded signalling fragment).
type Burst [33]byte

// Bit returns bit i (0..263) of the burst.
func (b *Burst) Bit(i int) bool {
	return b[i>>3]&(0x80>>uint(i&7)) != 0
}

// SetBit sets bit i (0..263) of the burst to v.
func (b *Burst) SetBit(i int, v bool) {
	m := byte(0x80 >> uint(i&7))
	if v {
		b[i>>3] |= m
	} else {
		b[i>>3] &^= m
	}
}

// bitsAt returns n (<= 64) bits starting at bit position start, MSB first.
func (b *Burst) bitsAt(start, n int) uint64 {
	var v uint64
	for i := 0; i < n; i++ {
		v <<= 1
		if b.Bit(start + i) {
			v |= 1
		}
	}
	return v
}

// setBitsAt writes the low n bits of v at bit position start, MSB first.
func (b *Burst) setBitsAt(start, n int, v uint64) {
	for i := 0; i < n; i++ {
		b.SetBit(start+i, v>>uint(n-1-i)&1 != 0)
	}
}

// Payload returns the 216 payload bits (bits 0-107 followed by 156-263) as
// a bit slice, one bool per bit.
func (b *Burst) Payload() []bool {
	out := make([]bool, 0, 216)
	for i := 0; i < 108; i++ {
		out = append(out, b.Bit(i))
	}
	for i := 156; i < 264; i++ {
		out = append(out, b.Bit(i))
	}
	return out
}

// SetPayload writes 216 payload bits (as returned by Payload).
func (b *Burst) SetPayload(p []bool) {
	for i := 0; i < 108; i++ {
		b.SetBit(i, p[i])
	}
	for i := 0; i < 108; i++ {
		b.SetBit(156+i, p[108+i])
	}
}

// Center returns the 48 centre bits 108-155 (sync, or EMB + fragment).
func (b *Burst) Center() uint64 { return b.bitsAt(108, 48) }

// SetCenter writes the 48 centre bits 108-155.
func (b *Burst) SetCenter(v uint64) { b.setBitsAt(108, 48, v) }

// Sync patterns (48 bits) from ETSI TS 102 361-1 clause 9.1.1.
const (
	SyncBSVoice uint64 = 0x755FD7DF75F7
	SyncBSData  uint64 = 0xDFF57D75DF5D
	SyncMSVoice uint64 = 0x7F7D5DD57DFD
	SyncMSData  uint64 = 0xD5D7F77FD757
)

// SyncKind identifies a detected sync pattern.
type SyncKind int

// Detected sync kinds.
const (
	SyncNone SyncKind = iota
	SyncKindBSVoice
	SyncKindBSData
	SyncKindMSVoice
	SyncKindMSData
)

func (s SyncKind) String() string {
	return [...]string{"none", "bs-voice", "bs-data", "ms-voice", "ms-data"}[s]
}

// IsVoice reports whether s is a voice sync.
func (s SyncKind) IsVoice() bool { return s == SyncKindBSVoice || s == SyncKindMSVoice }

// IsData reports whether s is a data sync.
func (s SyncKind) IsData() bool { return s == SyncKindBSData || s == SyncKindMSData }

// SyncTolerance is the default number of bit errors accepted by DetectSync.
const SyncTolerance = 4

// DetectSyncPattern compares a 48-bit value with the four sync patterns and
// returns the closest one if it is within maxErrors bit errors, together
// with the number of differing bits.
func DetectSyncPattern(v uint64, maxErrors int) (SyncKind, int) {
	pats := [...]struct {
		p uint64
		k SyncKind
	}{
		{SyncBSVoice, SyncKindBSVoice}, {SyncBSData, SyncKindBSData},
		{SyncMSVoice, SyncKindMSVoice}, {SyncMSData, SyncKindMSData},
	}
	best, bestD := SyncNone, 49
	for _, p := range pats {
		if d := bits.OnesCount64((v ^ p.p) & 0xFFFFFFFFFFFF); d < bestD {
			best, bestD = p.k, d
		}
	}
	if bestD > maxErrors {
		return SyncNone, bestD
	}
	return best, bestD
}

// DetectSync looks for a sync pattern in the centre of the burst, accepting
// up to SyncTolerance bit errors.
func (b *Burst) DetectSync() SyncKind {
	k, _ := DetectSyncPattern(b.Center(), SyncTolerance)
	return k
}

// SetSync writes a 48-bit sync pattern into the centre of the burst.
func (b *Burst) SetSync(pattern uint64) { b.SetCenter(pattern) }

// AMBEFrame is one opaque 72-bit vocoder frame (FEC included).
type AMBEFrame [9]byte

// ambePos maps bit k (0..215) of the three concatenated AMBE frames to its
// burst bit position: frame 1 = bits 0-71, frame 2 = bits 72-107 and
// 156-191, frame 3 = bits 192-263.
func ambePos(k int) int {
	if k < 108 {
		return k
	}
	return k + 48
}

// AMBE extracts the three 72-bit AMBE frames of a voice burst.
func (b *Burst) AMBE() [3]AMBEFrame {
	var out [3]AMBEFrame
	for k := 0; k < 216; k++ {
		if b.Bit(ambePos(k)) {
			f, j := k/72, k%72
			out[f][j>>3] |= 0x80 >> uint(j&7)
		}
	}
	return out
}

// SetAMBE writes three 72-bit AMBE frames into the payload of a voice burst.
func (b *Burst) SetAMBE(frames [3]AMBEFrame) {
	for k := 0; k < 216; k++ {
		f, j := k/72, k%72
		b.SetBit(ambePos(k), frames[f][j>>3]&(0x80>>uint(j&7)) != 0)
	}
}
