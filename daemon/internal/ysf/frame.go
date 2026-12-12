// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (c) 2026 Fernando Francisco Azevedo (PU2TQF)

// Package ysf handles Yaesu System Fusion (C4FM) frames and the YSF network packets.
//
// Written from the structure of the air interface; the test vectors were produced with an
// independent reference implementation, so both agree bit for bit.
//
// A YSF frame is 120 bytes (100 ms on air): 5 bytes sync, 25 bytes FICH, 90 bytes payload
// (5 blocks of 18 bytes: data channel DCH + voice channel VCH).
//
//   - FICH: 4 bytes of fields + CRC-CCITT, four Golay(24,12) words, rate 1/2 K=5 convolutional
//     code, interleaved over 100 dibits.
//   - Header / terminator / V/D mode 1 / FR data: the DCH of each block is 9 bytes (CSD1 in the
//     first half, CSD2 in the second): 20 bytes whitened + CRC, convolutional code, 9x20 interleave.
//   - V/D mode 2: the DCH is 5 bytes per block: 10 bytes whitened + CRC, 5x20 interleave. Frame
//     number 0 carries the destination, 1 the source callsign, 2 downlink, 3 uplink. The 13-byte
//     VCH follows the DCH in each block (see package ambe for its content).
//
// Network (YSFReflector protocol, UDP):
//
//	"YSFP" + callsign(10)  poll, every 5 s; the reflector answers with "YSFP" + its name
//	"YSFU" + callsign(10)  unlink
//	"YSFD" + gateway(10) + source(10) + destination(10) + counter/end(1) + frame(120) = 155 bytes
//	      byte 34: bit 0 = end of transmission, bits 7-1 = frame counter (0-127)
package ysf

import (
	"github.com/fernandofatech/qrv-hotspot/daemon/internal/ambe"
)

// Sizes and offsets of a YSF frame.
const (
	FrameBytes    = 120
	SyncLen       = 5
	FICHLen       = 25
	PayloadOffset = SyncLen + FICHLen // 30
	CallsignLen   = 10
	FrameMS       = 100
	VoicePerFrame = ambe.YSFVoicePerFrame
)

// Sync is the 40-bit frame sync.
var Sync = [SyncLen]byte{0xD4, 0x71, 0xC9, 0x63, 0x4D}

// whitening is the fixed PN sequence of the data channel.
var whitening = [20]byte{0x93, 0xD7, 0x51, 0x21, 0x9C, 0x2F, 0x6C, 0xD0, 0xEF, 0x0F,
	0xF8, 0x3D, 0xF1, 0x73, 0x20, 0x94, 0xED, 0x1E, 0x7C, 0xD8}

// Frame is a full 120-byte YSF frame, starting with the sync.
type Frame [FrameBytes]byte

// FICH frame information (FI).
const (
	FIHeader     = 0
	FIComms      = 1
	FITerminator = 2
	FITest       = 3
)

// FICH data type (DT).
const (
	DTVD1     = 0 // V/D mode 1 (DN, AMBE 3600x2450 with half rate data)
	DTDataFR  = 1
	DTVD2     = 2 // V/D mode 2 (DN, AMBE+2 2450 with full rate data channel)
	DTVoiceFR = 3 // voice FR (VW, IMBE)
)

// FICH call mode (CM).
const (
	CMGroup1     = 0
	CMGroup2     = 1
	CMIndividual = 3
)

// FICH message route (MR).
const (
	MRDirect  = 0
	MRNotBusy = 1
	MRBusy    = 2
)

// FICH holds the four field bytes of a frame information channel (the CRC is added on encode).
// Unknown bits are kept as they are.
type FICH [4]byte

func (f FICH) FI() uint8   { return f[0] >> 6 & 3 }  // frame information
func (f FICH) CS() uint8   { return f[0] >> 4 & 3 }  // callsign field type
func (f FICH) CM() uint8   { return f[0] >> 2 & 3 }  // call mode
func (f FICH) BN() uint8   { return f[0] & 3 }       // block number
func (f FICH) BT() uint8   { return f[1] >> 6 & 3 }  // block total
func (f FICH) FN() uint8   { return f[1] >> 3 & 7 }  // frame number
func (f FICH) FT() uint8   { return f[1] & 7 }       // frame total
func (f FICH) DT() uint8   { return f[2] & 3 }       // data type
func (f FICH) VoIP() bool  { return f[2]&0x04 != 0 } // came over the internet
func (f FICH) MR() uint8   { return f[2] >> 3 & 3 }  // message route
func (f FICH) Dev() bool   { return f[2]&0x40 != 0 } // low deviation
func (f FICH) DGID() uint8 { return f[3] & 0x7F }    // digital group ID

func (f *FICH) SetFI(v uint8)   { f[0] = f[0]&0x3F | (v&3)<<6 }
func (f *FICH) SetCS(v uint8)   { f[0] = f[0]&0xCF | (v&3)<<4 }
func (f *FICH) SetCM(v uint8)   { f[0] = f[0]&0xF3 | (v&3)<<2 }
func (f *FICH) SetBN(v uint8)   { f[0] = f[0]&0xFC | v&3 }
func (f *FICH) SetBT(v uint8)   { f[1] = f[1]&0x3F | (v&3)<<6 }
func (f *FICH) SetFN(v uint8)   { f[1] = f[1]&0xC7 | (v&7)<<3 }
func (f *FICH) SetFT(v uint8)   { f[1] = f[1]&0xF8 | v&7 }
func (f *FICH) SetDT(v uint8)   { f[2] = f[2]&0xFC | v&3 }
func (f *FICH) SetMR(v uint8)   { f[2] = f[2]&0xC7 | (v&3)<<3 }
func (f *FICH) SetDGID(v uint8) { f[3] = f[3]&0x80 | v&0x7F }
func (f *FICH) SetVoIP(on bool) { f.flag(0x04, on) }
func (f *FICH) SetDev(on bool)  { f.flag(0x40, on) }

func (f *FICH) flag(m byte, on bool) {
	if on {
		f[2] |= m
	} else {
		f[2] &^= m
	}
}

// AddSync writes the frame sync.
func (fr *Frame) AddSync() { copy(fr[:SyncLen], Sync[:]) }

// FICH decodes the frame information channel. ok is false when the Golay or CRC check failed.
func (fr *Frame) FICH() (f FICH, ok bool) {
	p := fr[SyncLen:]
	var s0, s1 [100]byte
	for i := 0; i < 100; i++ {
		n := ilvPos(i, 5)
		s0[i], s1[i] = getBit(p, n), getBit(p, n+1)
	}
	var dec [13]byte
	convDecode(s0[:], s1[:], dec[:], 96)
	var w [4]uint16
	for k := range w {
		cw := uint32(dec[3*k])<<16 | uint32(dec[3*k+1])<<8 | uint32(dec[3*k+2])
		if w[k], ok = ambe.Golay24Decode(cw); !ok {
			return f, false
		}
	}
	b := [6]byte{
		byte(w[0] >> 4), byte(w[0]<<4&0xF0 | w[1]>>8&0x0F), byte(w[1]),
		byte(w[2] >> 4), byte(w[2]<<4&0xF0 | w[3]>>8&0x0F), byte(w[3]),
	}
	if !CheckCRC(b[:]) {
		return f, false
	}
	copy(f[:], b[:4])
	return f, true
}

// SetFICH encodes f (plus its CRC) into the frame information channel.
func (fr *Frame) SetFICH(f FICH) {
	var b [6]byte
	copy(b[:], f[:])
	AddCRC(b[:])
	w := [4]uint16{
		uint16(b[0])<<4 | uint16(b[1]>>4), uint16(b[1]&0x0F)<<8 | uint16(b[2]),
		uint16(b[3])<<4 | uint16(b[4]>>4), uint16(b[4]&0x0F)<<8 | uint16(b[5]),
	}
	var bits [13]byte
	for k := range w {
		cw := ambe.Golay24Encode(w[k])
		bits[3*k], bits[3*k+1], bits[3*k+2] = byte(cw>>16), byte(cw>>8), byte(cw)
	}
	var conv [25]byte
	convEncode(bits[:], 100, conv[:]) // 96 bits + 4 zero tail bits
	p := fr[SyncLen:]
	for i := 0; i < 100; i++ {
		n := ilvPos(i, 5)
		setBit(p, n, getBit(conv[:], 2*i))
		setBit(p, n+1, getBit(conv[:], 2*i+1))
	}
}

// ---- Data channel ----
// blockBytes = 9 (CSD, 20 data bytes) or 5 (V/D mode 2, 10 data bytes); offset = where the first
// block starts inside the payload (0, or 9 for CSD2). Blocks repeat every 18 bytes.

func (fr *Frame) dchDecode(offset, blockBytes int, out []byte) bool {
	p := fr[PayloadOffset+offset:]
	var dch [45]byte
	for i := 0; i < 5; i++ {
		copy(dch[i*blockBytes:(i+1)*blockBytes], p[i*18:i*18+blockBytes])
	}
	pairs := blockBytes * 20 // 9 -> 180, 5 -> 100 dibits
	s0, s1 := make([]byte, pairs), make([]byte, pairs)
	for i := 0; i < pairs; i++ {
		n := ilvPos(i, blockBytes)
		s0[i], s1[i] = getBit(dch[:], n), getBit(dch[:], n+1)
	}
	var dec [23]byte
	dataBytes := len(out)
	convDecode(s0, s1, dec[:], (dataBytes+2)*8)
	if !CheckCRC(dec[:dataBytes+2]) {
		return false
	}
	for i := range out {
		out[i] = dec[i] ^ whitening[i]
	}
	return true
}

func (fr *Frame) dchEncode(offset, blockBytes int, in []byte) {
	var raw [23]byte
	for i, b := range in {
		raw[i] = b ^ whitening[i]
	}
	AddCRC(raw[:len(in)+2]) // the zero byte after it gives the encoder its tail bits
	pairs := blockBytes * 20
	var conv, dch [45]byte
	convEncode(raw[:], pairs, conv[:])
	for i := 0; i < pairs; i++ {
		n := ilvPos(i, blockBytes)
		setBit(dch[:], n, getBit(conv[:], 2*i))
		setBit(dch[:], n+1, getBit(conv[:], 2*i+1))
	}
	p := fr[PayloadOffset+offset:]
	for i := 0; i < 5; i++ {
		copy(p[i*18:i*18+blockBytes], dch[i*blockBytes:(i+1)*blockBytes])
	}
}

// CSD decodes the data channel of a header, terminator, V/D mode 1 or FR data frame: half 0 is CSD1
// (destination + source), half 1 is CSD2 (downlink + uplink). ok is false on a CRC failure.
func (fr *Frame) CSD(half int) (csd [20]byte, ok bool) {
	ok = fr.dchDecode(csdOffset(half), 9, csd[:])
	return csd, ok
}

// SetCSD encodes one half of the CSD data channel (see CSD).
func (fr *Frame) SetCSD(half int, csd [20]byte) { fr.dchEncode(csdOffset(half), 9, csd[:]) }

func csdOffset(half int) int {
	if half != 0 {
		return 9
	}
	return 0
}

// VD2DCH decodes the V/D mode 2 data channel: one 10-byte callsign field.
func (fr *Frame) VD2DCH() (dch [10]byte, ok bool) {
	ok = fr.dchDecode(0, 5, dch[:])
	return dch, ok
}

// SetVD2DCH encodes the V/D mode 2 data channel.
func (fr *Frame) SetVD2DCH(dch [10]byte) { fr.dchEncode(0, 5, dch[:]) }

// vchOffset: in V/D mode 2 each 18-byte block is 5 bytes of data channel then the 13-byte VCH.
func vchOffset(j int) int { return PayloadOffset + 18*j + 5 }

// Voice returns the 5 VCH blocks of a V/D mode 2 frame.
func (fr *Frame) Voice() (vch [VoicePerFrame]ambe.VCH) {
	for j := range vch {
		copy(vch[j][:], fr[vchOffset(j):])
	}
	return vch
}

// SetVoice writes the 5 VCH blocks of a V/D mode 2 frame.
func (fr *Frame) SetVoice(vch [VoicePerFrame]ambe.VCH) {
	for j := range vch {
		copy(fr[vchOffset(j):], vch[j][:])
	}
}

// HeaderCallsigns returns the source and destination of a header (or terminator) frame from CSD1.
func (fr *Frame) HeaderCallsigns() (src, dst string, ok bool) {
	csd, ok := fr.CSD(0)
	if !ok {
		return "", "", false
	}
	return FieldString(csd[CallsignLen:]), FieldString(csd[:CallsignLen]), true
}

// PrepareNetFrame readies a network frame for the modem: clean sync, and the FICH marked as coming
// over the internet (VoIP, message route busy, deviation flag). It returns false when the FICH could
// not be decoded (the frame is then unchanged apart from the sync).
func (fr *Frame) PrepareNetFrame(lowDeviation bool) bool {
	fr.AddSync()
	f, ok := fr.FICH()
	if !ok {
		return false
	}
	f.SetVoIP(true)
	f.SetMR(MRBusy)
	f.SetDev(lowDeviation)
	fr.SetFICH(f)
	return true
}
