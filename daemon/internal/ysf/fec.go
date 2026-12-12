// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (c) 2026 Fernando Francisco Azevedo (PU2TQF)

package ysf

func getBit(p []byte, i int) byte { return (p[i>>3] >> (7 - uint(i&7))) & 1 }

func setBit(p []byte, i int, v byte) {
	m := byte(0x80) >> uint(i&7)
	if v&1 != 0 {
		p[i>>3] |= m
	} else {
		p[i>>3] &^= m
	}
}

// ---- CRC-CCITT (polynomial 0x1021, start 0, inverted), high byte first in the last two bytes ----

func crcCompute(buf []byte) uint16 {
	var crc uint16
	for _, b := range buf {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return ^crc
}

// AddCRC writes the CRC-CCITT of buf[:len(buf)-2] into the last two bytes of buf.
func AddCRC(buf []byte) {
	n := len(buf) - 2
	c := crcCompute(buf[:n])
	buf[n], buf[n+1] = byte(c>>8), byte(c)
}

// CheckCRC reports whether the last two bytes of buf hold the CRC-CCITT of the rest.
func CheckCRC(buf []byte) bool {
	n := len(buf) - 2
	c := crcCompute(buf[:n])
	return buf[n] == byte(c>>8) && buf[n+1] == byte(c)
}

// ---- Convolutional code, rate 1/2, constraint length 5 ----
//   g1 = d + d(-3) + d(-4),  g2 = d + d(-1) + d(-2) + d(-4)
// State = the last four input bits, newest in bit 3. The encoder starts in state 0 and the sender
// appends four zero bits, so the decoder ends in state 0 as well.

func convOut(state, in byte) (g1, g2 byte) {
	d1, d2, d3, d4 := (state>>3)&1, (state>>2)&1, (state>>1)&1, state&1
	return in ^ d3 ^ d4, in ^ d1 ^ d2 ^ d4
}

// convEncode codes nBits input bits of in into 2*nBits bits of out.
func convEncode(in []byte, nBits int, out []byte) {
	var state byte
	for i := 0; i < nBits; i++ {
		b := getBit(in, i)
		g1, g2 := convOut(state, b)
		setBit(out, 2*i, g1)
		setBit(out, 2*i+1, g2)
		state = b<<3 | state>>1
	}
}

const convMaxSteps = 180

// convDecode is a hard-decision Viterbi decoder: received bit pairs (s0[i], s1[i]) -> the first
// nBits input bits, written MSB first into out (zeroed here).
func convDecode(s0, s1 []byte, out []byte, nBits int) {
	pairs := len(s0)
	if pairs > convMaxSteps {
		pairs = convMaxSteps
	}
	var metric, next [16]uint16
	var choice [convMaxSteps]uint16 // bit s = which predecessor won for state s
	for s := 1; s < 16; s++ {
		metric[s] = 1000
	}
	for t := 0; t < pairs; t++ {
		for ns := 0; ns < 16; ns++ {
			in := byte(ns >> 3)
			best, bestX := uint16(0xFFFF), 0
			for x := 0; x < 2; x++ {
				ps := byte((ns&7)<<1 | x)
				g1, g2 := convOut(ps, in)
				m := metric[ps]
				if g1 != s0[t] {
					m++
				}
				if g2 != s1[t] {
					m++
				}
				if m < best {
					best, bestX = m, x
				}
			}
			next[ns] = best
			if bestX == 1 {
				choice[t] |= 1 << ns
			}
		}
		metric = next
	}
	for i := range out[:(nBits+7)/8] {
		out[i] = 0
	}
	var state byte // the tail bits bring the encoder back to 0
	for t := pairs - 1; t >= 0; t-- {
		if t < nBits {
			setBit(out, t, state>>3)
		}
		state = (state&7)<<1 | byte(choice[t]>>state)&1
	}
}

// ilvPos is where dibit i sits after the interleave of a field with the given number of rows.
func ilvPos(i, rows int) int { return (i%rows)*40 + (i/rows)*2 }
