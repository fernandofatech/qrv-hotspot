package dmr

// BPTC(196,96) — block product turbo code for full data bursts
// (ETSI TS 102 361-1 B.1.1).
//
// The 196 deinterleaved bits are: one unused bit (index 0) followed by a
// 13 x 15 matrix in row-major order. Rows 0..8 carry 11 information bits and
// 4 Hamming (15,11,3) parity bits; rows 9..12 carry the Hamming (13,9,3)
// parity of each of the 15 columns. The 99 information positions hold three
// reserved bits R(2..0) followed by the 96 payload bits, MSB of byte 0 first.
//
// Interleaving: deinterleaved bit i is transmitted at position
// (i * 181) mod 196. The transmitted bits occupy burst bits 0-97 and 166-263.

// bptcPos returns the burst bit position of transmitted BPTC bit t (0..195).
func bptcPos(t int) int {
	if t < 98 {
		return t
	}
	return t + 68
}

// bptcExtract returns the 196 deinterleaved bits of a data burst.
func bptcExtract(b *Burst) [196]bool {
	var d [196]bool
	for i := 0; i < 196; i++ {
		d[i] = b.Bit(bptcPos(i * 181 % 196))
	}
	return d
}

// bptcInsert interleaves 196 bits into a data burst.
func bptcInsert(b *Burst, d *[196]bool) {
	for i := 0; i < 196; i++ {
		b.SetBit(bptcPos(i*181%196), d[i])
	}
}

func matIdx(row, col int) int { return 1 + 15*row + col }

// BPTCEncode encodes 12 payload bytes into the 196-bit BPTC field of b,
// leaving the slot type and sync bits untouched.
func BPTCEncode(b *Burst, payload [12]byte) {
	var d [196]bool
	// Information bits: 3 reserved zeros, then the payload.
	k := 0
	for r := 0; r < 9; r++ {
		for c := 0; c < 11; c++ {
			if r == 0 && c < 3 {
				continue
			}
			d[matIdx(r, c)] = payload[k>>3]&(0x80>>uint(k&7)) != 0
			k++
		}
	}
	// Row parity.
	for r := 0; r < 9; r++ {
		var v uint16
		for c := 0; c < 11; c++ {
			v <<= 1
			if d[matIdx(r, c)] {
				v |= 1
			}
		}
		cw := Hamming15113Encode(v)
		for j := 0; j < 4; j++ {
			d[matIdx(r, 11+j)] = cw>>uint(3-j)&1 != 0
		}
	}
	// Column parity (also covers the row parity columns).
	for c := 0; c < 15; c++ {
		var v uint16
		for r := 0; r < 9; r++ {
			v <<= 1
			if d[matIdx(r, c)] {
				v |= 1
			}
		}
		cw := Hamming1393Encode(v)
		for j := 0; j < 4; j++ {
			d[matIdx(9+j, c)] = cw>>uint(3-j)&1 != 0
		}
	}
	bptcInsert(b, &d)
}

// BPTCDecode extracts the 12 payload bytes from the BPTC field of b,
// correcting single bit errors in each column and row (iterated a few
// times). ok is false if uncorrectable errors remain.
func BPTCDecode(b *Burst) (payload [12]byte, ok bool) {
	d := bptcExtract(b)
	clean := false
	for pass := 0; pass < 3 && !clean; pass++ {
		clean = true
		for c := 0; c < 15; c++ {
			var v uint16
			for r := 0; r < 13; r++ {
				v <<= 1
				if d[matIdx(r, c)] {
					v |= 1
				}
			}
			if syndromeOf(uint32(v)) == 0 {
				continue
			}
			clean = false
			p := hammingSyn13[syndromeOf(uint32(v))]
			if p >= 0 {
				d[matIdx(p, c)] = !d[matIdx(p, c)]
			}
		}
		for r := 0; r < 9; r++ { // parity rows 9..12 are only column-protected
			var v uint16
			for c := 0; c < 15; c++ {
				v <<= 1
				if d[matIdx(r, c)] {
					v |= 1
				}
			}
			if s := syndromeOf(uint32(v)); s != 0 {
				clean = false
				p := hammingSyn15[s]
				d[matIdx(r, p)] = !d[matIdx(r, p)]
			}
		}
	}
	// Final check over all rows and columns.
	ok = true
	for r := 0; r < 9 && ok; r++ {
		var v uint32
		for c := 0; c < 15; c++ {
			v <<= 1
			if d[matIdx(r, c)] {
				v |= 1
			}
		}
		ok = syndromeOf(v) == 0
	}
	for c := 0; c < 15 && ok; c++ {
		var v uint32
		for r := 0; r < 13; r++ {
			v <<= 1
			if d[matIdx(r, c)] {
				v |= 1
			}
		}
		ok = syndromeOf(v) == 0
	}
	k := 0
	for r := 0; r < 9; r++ {
		for c := 0; c < 11; c++ {
			if r == 0 && c < 3 {
				continue
			}
			if d[matIdx(r, c)] {
				payload[k>>3] |= 0x80 >> uint(k&7)
			}
			k++
		}
	}
	return payload, ok
}

// SlotType is the slot type field of a data burst: colour code and data
// type, protected by Golay (20,8).
type SlotType struct {
	ColorCode uint8 // 0..15
	DataType  uint8 // 0..15
}

// SetSlotType writes the Golay-encoded slot type into bits 98-107 and
// 156-165 of the burst.
func (b *Burst) SetSlotType(st SlotType) {
	cw := Golay2087Encode(st.ColorCode<<4 | st.DataType&0x0F)
	b.setBitsAt(98, 10, uint64(cw>>10))
	b.setBitsAt(156, 10, uint64(cw&0x3FF))
}

// SlotType decodes the slot type of a data burst. ok is false if the Golay
// codeword has more than 3 bit errors.
func (b *Burst) SlotType() (st SlotType, ok bool) {
	cw := uint32(b.bitsAt(98, 10)<<10 | b.bitsAt(156, 10))
	v, _, ok := Golay2087Decode(cw)
	return SlotType{ColorCode: v >> 4, DataType: v & 0x0F}, ok
}
