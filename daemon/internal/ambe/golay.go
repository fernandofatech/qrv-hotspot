// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (c) 2026 Fernando Francisco Azevedo (PU2TQF)

package ambe

import "math/bits"

// Golay(24,12): the (23,12) cyclic code with g(x) = x^11 + x^10 + x^6 + x^5 + x^4 + x^2 + 1 plus an
// overall parity bit. Code word = data(12) | check(11) | parity(1).
const golayGen = 0xC75

// golayRemainder returns v23 mod g(x) for v23 < 2^23.
func golayRemainder(v23 uint32) uint32 {
	for bit := 22; bit >= 11; bit-- {
		if v23&(1<<bit) != 0 {
			v23 ^= golayGen << (bit - 11)
		}
	}
	return v23 & 0x7FF
}

// golayTable maps each syndrome to its error pattern of weight 0-3 (the code is perfect: every
// syndrome has exactly one).
var golayTable = func() *[2048]uint32 {
	var t [2048]uint32
	for i := 0; i < 23; i++ {
		a := uint32(1) << i
		t[golayRemainder(a)] = a
		for j := i + 1; j < 23; j++ {
			b := a | uint32(1)<<j
			t[golayRemainder(b)] = b
			for k := j + 1; k < 23; k++ {
				c := b | uint32(1)<<k
				t[golayRemainder(c)] = c
			}
		}
	}
	return &t
}()

// Golay24Encode returns the 24-bit Golay(24,12) code word of the low 12 bits of data.
func Golay24Encode(data uint16) uint32 {
	d := uint32(data & 0xFFF)
	cw23 := d<<11 | golayRemainder(d<<11)
	cw24 := cw23 << 1
	if bits.OnesCount32(cw23)&1 == 1 {
		cw24 |= 1
	}
	return cw24
}

// Golay24Decode corrects up to 3 bit errors in a 24-bit code word and returns the 12 data bits.
// ok is false when the word was judged uncorrectable: the syndrome was heavy and the corrected
// word has odd parity (four errors are detected by the overall parity bit).
func Golay24Decode(code uint32) (data uint16, ok bool) {
	cw23 := (code >> 1) & 0x7FFFFF
	syndrome := golayRemainder(cw23)
	fixed := (code ^ golayTable[syndrome]<<1) & 0xFFFFFF
	data = uint16(fixed >> 12)
	ok = bits.OnesCount32(syndrome) < 3 || bits.OnesCount32(fixed)&1 == 0
	return data, ok
}
