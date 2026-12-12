package dmr

import "errors"

// Link Control Start/Stop values of the EMB field (ETSI TS 102 361-1
// clause 9.3.3).
const (
	LCSSSingle    = 0 // single fragment (or no embedded LC)
	LCSSFirst     = 1 // first fragment of an embedded LC
	LCSSLast      = 2 // last fragment
	LCSSContinued = 3 // continuation fragment
)

// EMB is the embedded signalling field of voice bursts B..F.
type EMB struct {
	ColorCode uint8 // 0..15
	PI        bool  // privacy indicator
	LCSS      uint8 // 0..3
}

func (e EMB) data() byte {
	d := e.ColorCode<<3 | (e.LCSS & 3)
	if e.PI {
		d |= 0x04
	}
	return d & 0x7F
}

// SetEMB writes the QR(16,7,6)-encoded EMB into bits 108-115 and 148-155.
func (b *Burst) SetEMB(e EMB) {
	cw := QR1676Encode(e.data())
	b.setBitsAt(108, 8, uint64(cw>>8))
	b.setBitsAt(148, 8, uint64(cw&0xFF))
}

// EMB decodes the EMB field of a voice burst B..F. ok is false if the
// codeword has more than 2 bit errors.
func (b *Burst) EMB() (e EMB, ok bool) {
	cw := uint16(b.bitsAt(108, 8)<<8 | b.bitsAt(148, 8))
	d, _, ok := QR1676Decode(cw)
	return EMB{ColorCode: d >> 3, PI: d&0x04 != 0, LCSS: d & 3}, ok
}

// EmbeddedFragment returns the 32-bit embedded signalling fragment (bits
// 116-147) of a voice burst B..F.
func (b *Burst) EmbeddedFragment() uint32 { return uint32(b.bitsAt(116, 32)) }

// SetEmbeddedFragment writes the 32-bit embedded signalling fragment.
func (b *Burst) SetEmbeddedFragment(f uint32) { b.setBitsAt(116, 32, uint64(f)) }

// Embedded LC (ETSI TS 102 361-1 B.2.1).
//
// The 72 LC bits and a 5-bit checksum (sum of the 9 LC bytes modulo 31) are
// placed in a 16 x 8 bit matrix: rows 0..6 hold 11 information bits followed
// by 5 Hamming (16,11,4) parity bits, row 7 holds the even parity of each
// column. Rows 0 and 1 carry 11 LC bits each; rows 2..6 carry 10 LC bits
// followed by one checksum bit (checksum MSB in row 2). The matrix is sent
// column by column (column 0 rows 0..7 first) as four 32-bit fragments in
// voice bursts B, C, D and E with LCSS first, continued, continued, last.

// EmbeddedLCSS is the LCSS of each of the four embedded LC fragments.
var EmbeddedLCSS = [4]uint8{LCSSFirst, LCSSContinued, LCSSContinued, LCSSLast}

// NullFragment is the embedded fragment sent in voice burst F (LCSS 0)
// when no other single-fragment signalling is carried.
const NullFragment uint32 = 0

func lcChecksum(b [9]byte) uint8 {
	s := 0
	for _, v := range b {
		s += int(v)
	}
	return uint8(s % 31)
}

// EncodeEmbeddedLC returns the four 32-bit fragments carrying lc.
func EncodeEmbeddedLC(lc LC) [4]uint32 { return EncodeEmbeddedLCBytes(lc.Bytes()) }

// EncodeEmbeddedLCBytes returns the four 32-bit fragments carrying 9 raw LC
// bytes (any FLCO, e.g. talker alias blocks).
func EncodeEmbeddedLCBytes(lb [9]byte) [4]uint32 {
	cs := lcChecksum(lb)
	var m [8][16]bool
	k := 0
	lcBit := func() bool {
		v := lb[k>>3]&(0x80>>uint(k&7)) != 0
		k++
		return v
	}
	for r := 0; r < 7; r++ {
		n := 11
		if r >= 2 {
			n = 10
			m[r][10] = cs>>uint(6-r)&1 != 0 // row 2 -> bit 4 ... row 6 -> bit 0
		}
		for c := 0; c < n; c++ {
			m[r][c] = lcBit()
		}
		var v uint16
		for c := 0; c < 11; c++ {
			v <<= 1
			if m[r][c] {
				v |= 1
			}
		}
		cw := Hamming16114Encode(v)
		for j := 0; j < 5; j++ {
			m[r][11+j] = cw>>uint(4-j)&1 != 0
		}
	}
	for c := 0; c < 16; c++ {
		p := false
		for r := 0; r < 7; r++ {
			p = p != m[r][c]
		}
		m[7][c] = p
	}
	var out [4]uint32
	i := 0
	for c := 0; c < 16; c++ {
		for r := 0; r < 8; r++ {
			if m[r][c] {
				out[i/32] |= 1 << uint(31-i%32)
			}
			i++
		}
	}
	return out
}

// DecodeEmbeddedLC decodes four fragments (in B, C, D, E order),
// correcting single errors per row, and verifies the column parity and the
// checksum.
func DecodeEmbeddedLC(frags [4]uint32) (LC, error) {
	lb, err := DecodeEmbeddedLCBytes(frags)
	if err != nil {
		return LC{}, err
	}
	return ParseLC(lb), nil
}

// DecodeEmbeddedLCBytes is DecodeEmbeddedLC returning the 9 raw LC bytes.
func DecodeEmbeddedLCBytes(frags [4]uint32) ([9]byte, error) {
	var m [8][16]bool
	i := 0
	for c := 0; c < 16; c++ {
		for r := 0; r < 8; r++ {
			m[r][c] = frags[i/32]>>uint(31-i%32)&1 != 0
			i++
		}
	}
	for r := 0; r < 7; r++ {
		var v uint16
		for c := 0; c < 16; c++ {
			v <<= 1
			if m[r][c] {
				v |= 1
			}
		}
		d, corrected, ok := Hamming16114Decode(v)
		if !ok {
			return [9]byte{}, ErrLCCheck
		}
		if corrected {
			cw := Hamming16114Encode(d)
			for c := 0; c < 16; c++ {
				m[r][c] = cw>>uint(15-c)&1 != 0
			}
		}
	}
	for c := 0; c < 16; c++ {
		p := false
		for r := 0; r < 8; r++ {
			p = p != m[r][c]
		}
		if p {
			return [9]byte{}, ErrLCCheck
		}
	}
	var lb [9]byte
	var cs uint8
	k := 0
	for r := 0; r < 7; r++ {
		n := 11
		if r >= 2 {
			n = 10
			if m[r][10] {
				cs |= 1 << uint(6-r)
			}
		}
		for c := 0; c < n; c++ {
			if m[r][c] {
				lb[k>>3] |= 0x80 >> uint(k&7)
			}
			k++
		}
	}
	if lcChecksum(lb) != cs {
		return [9]byte{}, ErrLCCheck
	}
	return lb, nil
}

// ErrNoEmbeddedLC is returned by EmbeddedLCAssembler.Add while no complete
// LC has been gathered yet.
var ErrNoEmbeddedLC = errors.New("dmr: embedded LC incomplete")

// EmbeddedLCAssembler gathers embedded LC fragments from consecutive voice
// bursts using the LCSS sequence first, continued, continued, last.
type EmbeddedLCAssembler struct {
	frags [4]uint32
	n     int
}

// Reset discards any partially assembled LC.
func (a *EmbeddedLCAssembler) Reset() { a.n = 0 }

// Add feeds the EMB and fragment of one voice burst. It returns the LC when
// a "last" fragment completes a four-fragment sequence that decodes
// correctly, ErrNoEmbeddedLC while still gathering, or ErrLCCheck when a
// complete sequence fails its checks.
func (a *EmbeddedLCAssembler) Add(e EMB, frag uint32) (LC, error) {
	lb, err := a.AddBytes(e, frag)
	if err != nil {
		return LC{}, err
	}
	return ParseLC(lb), nil
}

// AddBytes is Add returning the 9 raw LC bytes.
func (a *EmbeddedLCAssembler) AddBytes(e EMB, frag uint32) ([9]byte, error) {
	switch e.LCSS {
	case LCSSFirst:
		a.frags[0], a.n = frag, 1
	case LCSSContinued:
		if a.n == 0 || a.n >= 3 {
			a.n = 0
			break
		}
		a.frags[a.n] = frag
		a.n++
	case LCSSLast:
		if a.n != 3 {
			a.n = 0
			break
		}
		a.frags[3] = frag
		a.n = 0
		return DecodeEmbeddedLCBytes(a.frags)
	default:
		// Single-fragment signalling does not interrupt an embedded LC
		// sequence in practice, but burst F follows E, so just ignore it.
	}
	return [9]byte{}, ErrNoEmbeddedLC
}
