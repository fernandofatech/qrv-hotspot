// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (c) 2026 Fernando Francisco Azevedo (PU2TQF)

// Package ambe converts AMBE+2 speech frames between the DMR and the YSF V/D mode 2 ("DN") forward
// error correction without a vocoder.
//
// Both modes carry the same codec, AMBE+2 at 2450 bit/s of speech (49 bits every 20 ms). Only the
// FEC around those 49 bits differs:
//
//	49 speech bits = a (12 bits) + b (12 bits) + c (25 bits)
//
//	DMR (72 bits per 20 ms, ETSI TS 102 361-1, the "3600x2450" FEC):
//	  a -> Golay(24,12)                                24 bits
//	  b -> Golay(23,12), XOR a 23-bit PRNG seeded by a   23 bits
//	  c -> sent as it is                                 25 bits
//	  the 72 bits are spread over the frame by a fixed 4-way interleave
//	  three 72-bit frames per 60 ms burst: 108 bits | 48 sync/EMB | 108 bits
//
//	YSF V/D mode 2 (104 bits per 20 ms, the VCH of each of the 5 blocks of a 100 ms frame):
//	  a, b and the first 3 bits of c: 27 bits, each sent three times (81 bits, majority vote)
//	  the other 22 bits of c once, then one zero bit -> 104 bits
//	  whitened with the data channel PN sequence, then interleaved 26 x 4
//
// A conversion undoes one FEC and redoes the other, so speech quality is untouched. V/D mode 1,
// voice FR (IMBE) and data FR frames cannot be converted this way.
//
// The PRNG and the interleave are generated from their definitions (the AMBE 3600x2450 c1
// modulation and the 26 x 4 interleave). The test vectors were cross-checked against an independent
// YSF2DMR implementation.
package ambe

import "math/bits"

// Sizes of one 20 ms frame in each form, and how many frames a YSF frame / DMR burst carries.
const (
	VCHBytes         = 13 // YSF V/D mode 2 VCH, 104 bits
	DMRBytes         = 9  // DMR AMBE+2 frame, 72 bits
	YSFVoicePerFrame = 5  // VCH blocks per 100 ms YSF frame
	DMRVoicePerBurst = 3  // AMBE frames per 60 ms DMR burst
)

// Frame is one AMBE+2 2450 speech frame (20 ms, 49 bits), split the way both FECs see it.
type Frame struct {
	A uint16 // 12 bits, most important
	B uint16 // 12 bits
	C uint32 // 25 bits (bit 24 first)
}

// Uint64 packs the 49 bits as a<<37 | b<<25 | c.
func (f Frame) Uint64() uint64 {
	return uint64(f.A&0xFFF)<<37 | uint64(f.B&0xFFF)<<25 | uint64(f.C&0x1FFFFFF)
}

// FrameFromUint64 is the inverse of Frame.Uint64 (bits above 49 are ignored).
func FrameFromUint64(v uint64) Frame {
	return Frame{A: uint16(v>>37) & 0xFFF, B: uint16(v>>25) & 0xFFF, C: uint32(v) & 0x1FFFFFF}
}

// DMR is a 72-bit AMBE+2 frame as placed in a DMR voice burst (MSB first).
type DMR [DMRBytes]byte

// VCH is a 104-bit YSF V/D mode 2 voice channel block as sent on the air.
type VCH [VCHBytes]byte

// ---- bits, MSB first ----

func getBit(p []byte, i int) uint32 { return uint32(p[i>>3]>>(7-uint(i&7))) & 1 }

func setBit(p []byte, i int, v uint32) {
	m := byte(0x80) >> uint(i&7)
	if v&1 != 0 {
		p[i>>3] |= m
	} else {
		p[i>>3] &^= m
	}
}

// PRNG23 returns the 23-bit scrambling sequence for b (bit 22 first) seeded by the 12 bits of a:
// x starts at 16*a and steps x = (173x + 13849) mod 65536; each step yields the top bit of x.
func PRNG23(a uint16) uint32 {
	x, out := 16*uint32(a&0xFFF), uint32(0)
	for i := 0; i < 23; i++ {
		x = (173*x + 13849) & 0xFFFF
		out = out<<1 | x>>15
	}
	return out
}

// ---- DMR 72-bit frame ----
// The 72 bits are read in 18 groups of 4; a's 24 code bits fill the first position of every group and
// then the second position of the first 6 groups, b and c continue the same way.

func dmrPosA(i int) int { // 24 bits
	if i < 18 {
		return 4 * i
	}
	return 1 + 4*(i-18)
}

func dmrPosB(i int) int { // 23 bits
	if i < 12 {
		return 25 + 4*i
	}
	return 2 + 4*(i-12)
}

func dmrPosC(i int) int { // 25 bits
	if i < 7 {
		return 46 + 4*i
	}
	return 3 + 4*(i-7)
}

// EncodeDMR applies the DMR AMBE+2 FEC and interleave to f.
func EncodeDMR(f Frame) DMR {
	var out DMR
	a24 := Golay24Encode(f.A)
	b23 := Golay24Encode(f.B)>>1 ^ PRNG23(f.A)
	for i := 0; i < 24; i++ {
		setBit(out[:], dmrPosA(i), a24>>(23-i))
	}
	for i := 0; i < 23; i++ {
		setBit(out[:], dmrPosB(i), b23>>(22-i))
	}
	for i := 0; i < 25; i++ {
		setBit(out[:], dmrPosC(i), f.C>>(24-i))
	}
	return out
}

// DecodeDMR recovers the 49 speech bits from a DMR AMBE+2 frame. Golay(24,12) on a and Golay(23,12)
// on b each correct up to 3 bit errors. ok is false when a could not be corrected (the frame is then
// likely garbled; f still holds the best guess).
func DecodeDMR(d DMR) (f Frame, ok bool) {
	var a24, b23, c25 uint32
	for i := 0; i < 24; i++ {
		a24 = a24<<1 | getBit(d[:], dmrPosA(i))
	}
	for i := 0; i < 23; i++ {
		b23 = b23<<1 | getBit(d[:], dmrPosB(i))
	}
	for i := 0; i < 25; i++ {
		c25 = c25<<1 | getBit(d[:], dmrPosC(i))
	}
	a, ok := Golay24Decode(a24)
	b23 ^= PRNG23(a)
	// Golay(23,12): the (24,12) decoder with a made-up parity bit corrects the same 3 errors.
	b, _ := Golay24Decode(b23<<1 | uint32(bits.OnesCount32(b23)&1))
	return Frame{A: a & 0xFFF, B: b & 0xFFF, C: c25 & 0x1FFFFFF}, ok
}

// ---- YSF V/D mode 2 VCH ----

// vchWhitening is the first 13 bytes of the YSF data channel PN sequence.
var vchWhitening = [VCHBytes]byte{0x93, 0xD7, 0x51, 0x21, 0x9C, 0x2F, 0x6C, 0xD0, 0xEF, 0x0F, 0xF8, 0x3D, 0xF1}

// vchPos: bit i of the de-interleaved word is sent at position (i mod 26) * 4 + i / 26.
func vchPos(i int) int { return (i%26)*4 + i/26 }

// EncodeVCH applies the YSF V/D mode 2 voice FEC, whitening and interleave to f.
func EncodeVCH(f Frame) VCH {
	var w [VCHBytes]byte
	// 27 protected bits, three copies each: a (12), b (12), the top 3 bits of c
	for i := 0; i < 27; i++ {
		var v uint32
		switch {
		case i < 12:
			v = uint32(f.A >> (11 - i))
		case i < 24:
			v = uint32(f.B >> (23 - i))
		default:
			v = f.C >> (24 - (i - 24))
		}
		setBit(w[:], 3*i, v)
		setBit(w[:], 3*i+1, v)
		setBit(w[:], 3*i+2, v)
	}
	for i := 0; i < 22; i++ { // the other 22 bits of c; bit 103 stays 0
		setBit(w[:], 81+i, f.C>>(21-i))
	}
	for i := range w {
		w[i] ^= vchWhitening[i]
	}
	var out VCH
	for i := 0; i < 104; i++ {
		setBit(out[:], vchPos(i), getBit(w[:], i))
	}
	return out
}

// DecodeVCH recovers the 49 speech bits from a YSF V/D mode 2 VCH. votes is the number of the 27
// triplets whose copies disagreed and needed the majority vote (0 on a clean frame).
func DecodeVCH(v VCH) (f Frame, votes int) {
	var w [VCHBytes]byte
	for i := 0; i < 104; i++ {
		setBit(w[:], i, getBit(v[:], vchPos(i)))
	}
	for i := range w {
		w[i] ^= vchWhitening[i]
	}
	var bits27 uint32
	for i := 0; i < 27; i++ {
		n := getBit(w[:], 3*i) + getBit(w[:], 3*i+1) + getBit(w[:], 3*i+2)
		if n == 1 || n == 2 {
			votes++
		}
		bit := uint32(0)
		if n >= 2 {
			bit = 1
		}
		bits27 = bits27<<1 | bit
	}
	var low22 uint32
	for i := 0; i < 22; i++ {
		low22 = low22<<1 | getBit(w[:], 81+i)
	}
	f.A = uint16(bits27>>15) & 0xFFF
	f.B = uint16(bits27>>3) & 0xFFF
	f.C = (bits27&7)<<22 | low22
	return f, votes
}

// DMRToVCH converts one 20 ms frame from DMR to YSF form. ok is DecodeDMR's verdict.
func DMRToVCH(d DMR) (v VCH, ok bool) {
	f, ok := DecodeDMR(d)
	return EncodeVCH(f), ok
}

// VCHToDMR converts one 20 ms frame from YSF to DMR form; votes as in DecodeVCH.
func VCHToDMR(v VCH) (d DMR, votes int) {
	f, votes := DecodeVCH(v)
	return EncodeDMR(f), votes
}

// ---- DMR burst placement ----

// burstVoicePos maps voice bit k (0-215) to its position in the 264-bit burst: bits 0-107 and
// 156-263, the sync / EMB and embedded data sit between.
func burstVoicePos(k int) int {
	if k < 108 {
		return k
	}
	return k + 48
}

// BurstVoice extracts the 3 AMBE frames of a 33-byte DMR voice burst.
func BurstVoice(burst *[33]byte) [DMRVoicePerBurst]DMR {
	var out [DMRVoicePerBurst]DMR
	for f := range out {
		for i := 0; i < 72; i++ {
			setBit(out[f][:], i, getBit(burst[:], burstVoicePos(f*72+i)))
		}
	}
	return out
}

// PutBurstVoice writes 3 AMBE frames into a 33-byte DMR voice burst, leaving the 48 middle bits
// (sync / EMB) untouched.
func PutBurstVoice(burst *[33]byte, voice [DMRVoicePerBurst]DMR) {
	for f := range voice {
		for i := 0; i < 72; i++ {
			setBit(burst[:], burstVoicePos(f*72+i), getBit(voice[f][:], i))
		}
	}
}

// ---- Silence ----

// DMRSilence is the standard DMR AMBE+2 silence frame (the one MMDVM-based software sends).
var DMRSilence = DMR{0xB9, 0xE8, 0x81, 0x52, 0x61, 0x73, 0x00, 0x2A, 0x6B}

// VCHSilence is DMRSilence converted to YSF V/D mode 2 form (also what YSF2DMR sends as silence).
var VCHSilence = VCH{0x7B, 0xB2, 0x8E, 0x43, 0x36, 0xE4, 0xA2, 0x39, 0x78, 0x49, 0x33, 0x68, 0x33}

// Silence is the silence frame as 49 speech bits.
var Silence, _ = DecodeDMR(DMRSilence)
