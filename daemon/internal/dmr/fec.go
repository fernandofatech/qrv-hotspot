package dmr

import "math/bits"

// polyRem returns the remainder of data(x)*x^r divided by g(x), where data
// has k bits (MSB = highest degree) and g has degree r (bit r set). This is
// the parity of a systematic cyclic (or shortened cyclic) code.
func polyRem(data uint32, k int, g uint32, r int) uint32 {
	v := data << uint(r)
	for i := k + r - 1; i >= r; i-- {
		if v>>uint(i)&1 != 0 {
			v ^= g << uint(i-r)
		}
	}
	return v & (1<<uint(r) - 1)
}

func parity32(v uint32) uint32 { return uint32(bits.OnesCount32(v) & 1) }

// ---------------------------------------------------------------------------
// Golay (20,8) — slot type (ETSI TS 102 361-1 B.3.1).
//
// The code is the cyclic Golay (23,12) code with generator polynomial
// g(x) = x^11 + x^10 + x^6 + x^5 + x^4 + x^2 + 1, shortened to (19,8) and
// extended with an overall even parity bit. Codeword layout (MSB first):
// 8 data bits, 11 remainder bits, 1 parity bit. Minimum distance is 8, so the
// decoder corrects up to 3 bit errors.

const golayPoly = 0xC75

var golay2087Table [256]uint32

func init() {
	for d := 0; d < 256; d++ {
		r := polyRem(uint32(d), 8, golayPoly, 11)
		cw := uint32(d)<<11 | r
		golay2087Table[d] = cw<<1 | parity32(cw)
	}
	for d := 0; d < 128; d++ {
		r := polyRem(uint32(d), 7, qrPoly, 8)
		cw := uint32(d)<<8 | r
		qr1676Table[d] = uint16(cw<<1 | parity32(cw))
	}
	initHamming()
	initGF()
}

// Golay2087Encode returns the 20-bit codeword for 8 data bits.
func Golay2087Encode(data byte) uint32 { return golay2087Table[data] }

// Golay2087Decode decodes a 20-bit codeword by minimum distance. It returns
// the data byte, the number of corrected bit errors and ok=false when more
// than 3 bits are in error.
func Golay2087Decode(cw uint32) (data byte, errs int, ok bool) {
	cw &= 0xFFFFF
	best, bestD := 0, 21
	for d := 0; d < 256; d++ {
		if dist := bits.OnesCount32(cw ^ golay2087Table[d]); dist < bestD {
			best, bestD = d, dist
		}
	}
	return byte(best), bestD, bestD <= 3
}

// ---------------------------------------------------------------------------
// Quadratic residue (16,7,6) — EMB (ETSI TS 102 361-1 B.3.2).
//
// The cyclic QR (17,9) code with generator g(x) = x^8 + x^5 + x^4 + x^3 + 1,
// shortened to (15,7) and extended with an even parity bit. Layout: 7 data
// bits, 8 remainder bits, 1 parity bit. Corrects up to 2 bit errors.

const qrPoly = 0x139

var qr1676Table [128]uint16

// QR1676Encode returns the 16-bit codeword for 7 data bits.
func QR1676Encode(data byte) uint16 { return qr1676Table[data&0x7F] }

// QR1676Decode decodes a 16-bit codeword by minimum distance, returning the
// 7 data bits, the number of corrected errors and ok=false when more than 2
// bits are in error.
func QR1676Decode(cw uint16) (data byte, errs int, ok bool) {
	best, bestD := 0, 17
	for d := 0; d < 128; d++ {
		if dist := bits.OnesCount16(cw ^ qr1676Table[d]); dist < bestD {
			best, bestD = d, dist
		}
	}
	return byte(best), bestD, bestD <= 2
}

// ---------------------------------------------------------------------------
// Hamming codes (ETSI TS 102 361-1 B.3.4, B.3.5).
//
// Hamming (15,11,3) is the cyclic Hamming code with g(x) = x^4 + x + 1;
// Hamming (13,9,3) is the same code shortened by two bits; Hamming (16,11,4)
// is the (15,11,3) code extended with an even parity bit. Layout: data bits
// first (MSB first), then the remainder bits, then (for 16,11) the parity bit.

const hammingPoly = 0x13

// hammingSyn15/hammingSyn13 map a syndrome s to
// the bit position (from the MSB, 0-based) of the single error giving that
// syndrome in a 15- or 13-bit codeword, or -1.
var hammingSyn15, hammingSyn13 [16]int

func initHamming() {
	for s := range hammingSyn15 {
		hammingSyn15[s], hammingSyn13[s] = -1, -1
	}
	for i := 0; i < 15; i++ {
		hammingSyn15[syndromeOf(1<<uint(14-i))] = i
	}
	for i := 0; i < 13; i++ {
		hammingSyn13[syndromeOf(1<<uint(12-i))] = i
	}
}

// syndromeOf returns cw(x) mod g(x) for the Hamming generator.
func syndromeOf(cw uint32) uint32 {
	for i := 31; i >= 4; i-- {
		if cw>>uint(i)&1 != 0 {
			cw ^= hammingPoly << uint(i-4)
		}
	}
	return cw & 0xF
}

// Hamming15113Encode returns the 15-bit codeword for 11 data bits.
func Hamming15113Encode(data uint16) uint16 {
	d := uint32(data) & 0x7FF
	return uint16(d<<4 | polyRem(d, 11, hammingPoly, 4))
}

// Hamming15113Decode corrects up to one bit error in a 15-bit codeword and
// returns the 11 data bits and whether a correction was made. A single
// error is always correctable for this perfect code.
func Hamming15113Decode(cw uint16) (data uint16, corrected bool) {
	c := uint32(cw) & 0x7FFF
	if s := syndromeOf(c); s != 0 {
		c ^= 1 << uint(14-hammingSyn15[s])
		corrected = true
	}
	return uint16(c >> 4), corrected
}

// Hamming1393Encode returns the 13-bit codeword for 9 data bits.
func Hamming1393Encode(data uint16) uint16 {
	d := uint32(data) & 0x1FF
	return uint16(d<<4 | polyRem(d, 9, hammingPoly, 4))
}

// Hamming1393Decode corrects one bit error in a 13-bit codeword. ok is false
// when the syndrome points outside the shortened codeword (more than one
// error).
func Hamming1393Decode(cw uint16) (data uint16, corrected, ok bool) {
	c := uint32(cw) & 0x1FFF
	if s := syndromeOf(c); s != 0 {
		p := hammingSyn13[s]
		if p < 0 {
			return uint16(c >> 4), false, false
		}
		c ^= 1 << uint(12-p)
		corrected = true
	}
	return uint16(c >> 4), corrected, true
}

// Hamming16114Encode returns the 16-bit codeword for 11 data bits.
func Hamming16114Encode(data uint16) uint16 {
	c := uint32(Hamming15113Encode(data))
	return uint16(c<<1 | parity32(c))
}

// Hamming16114Decode corrects one and detects two bit errors in a 16-bit
// codeword. ok is false for an uncorrectable (double) error.
func Hamming16114Decode(cw uint16) (data uint16, corrected, ok bool) {
	c := uint32(cw)
	s := syndromeOf(c >> 1)
	odd := parity32(c) == 1
	switch {
	case s == 0 && !odd:
		return uint16(c >> 5), false, true
	case s == 0 && odd:
		return uint16(c >> 5), true, true // error in the parity bit
	case s != 0 && odd:
		c ^= 1 << uint(15-hammingSyn15[s])
		return uint16(c >> 5), true, true
	}
	return uint16(c >> 5), false, false
}

// ---------------------------------------------------------------------------
// Reed-Solomon (12,9) over GF(2^8) — full LC (ETSI TS 102 361-1 B.3.6).
//
// Field polynomial x^8 + x^4 + x^3 + x^2 + 1; generator polynomial
// (x - a)(x - a^2)(x - a^3). Byte 0 of the codeword is the highest-degree
// coefficient. With three parity symbols the decoder corrects one byte.

var gfExp [512]byte
var gfLog [256]int
var rsGen [4]byte // x^3 + g2 x^2 + g1 x + g0, rsGen[i] = coefficient of x^i

func initGF() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = i
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
	// Build the generator: start with 1, multiply by (x + a^i), i = 1..3.
	g := []byte{1} // g[i] = coefficient of x^i
	for i := 1; i <= 3; i++ {
		ng := make([]byte, len(g)+1)
		for j, c := range g {
			ng[j+1] ^= c
			ng[j] ^= gfMul(c, gfExp[i])
		}
		g = ng
	}
	copy(rsGen[:], g)
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[gfLog[a]+gfLog[b]]
}

func gfDiv(a, b byte) byte {
	if a == 0 {
		return 0
	}
	return gfExp[gfLog[a]+255-gfLog[b]]
}

// RS129Parity returns the three RS(12,9) parity bytes for 9 data bytes.
func RS129Parity(data [9]byte) [3]byte {
	var r [3]byte // r[0] = coefficient of x^2
	for _, d := range data {
		fb := d ^ r[0]
		r[0] = r[1] ^ gfMul(fb, rsGen[2])
		r[1] = r[2] ^ gfMul(fb, rsGen[1])
		r[2] = gfMul(fb, rsGen[0])
	}
	return r
}

// rsSyndromes evaluates the codeword at a^1..a^3.
func rsSyndromes(cw *[12]byte) (s [3]byte) {
	for i := 0; i < 3; i++ {
		a := gfExp[i+1]
		var v byte
		for _, c := range cw {
			v = gfMul(v, a) ^ c
		}
		s[i] = v
	}
	return s
}

// RS129Check reports whether a 12-byte codeword has a zero syndrome.
func RS129Check(cw [12]byte) bool {
	s := rsSyndromes(&cw)
	return s == [3]byte{}
}

// RS129Correct corrects up to one erroneous byte in place. It returns the
// number of corrected bytes and ok=false if the codeword is uncorrectable.
func RS129Correct(cw *[12]byte) (corrected int, ok bool) {
	s := rsSyndromes(cw)
	if s == [3]byte{} {
		return 0, true
	}
	if s[0] == 0 || s[1] == 0 {
		return 0, false
	}
	// Single error of value e at degree j: S_i = e * X^i with X = a^j.
	x := gfDiv(s[1], s[0])
	if gfMul(s[1], x) != s[2] {
		return 0, false
	}
	j := gfLog[x]
	if j > 11 {
		return 0, false
	}
	e := gfDiv(s[0], x)
	cw[11-j] ^= e
	return 1, true
}
