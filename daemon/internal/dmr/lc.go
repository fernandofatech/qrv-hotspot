package dmr

import (
	"errors"
	"fmt"
)

// Full Link Control Opcodes (ETSI TS 102 361-2 clause 7.1).
const (
	FLCOGroupVoice = 0x00 // Group Voice Channel User
	FLCOUnitToUnit = 0x03 // Unit to Unit Voice Channel User
)

// LC is a 72-bit full link control message (ETSI TS 102 361-1 clause 9.1.6,
// TS 102 361-2 clause 7.1.1).
type LC struct {
	Protect        bool  // PF: protect flag
	FLCO           uint8 // 6 bit opcode
	FID            uint8 // feature set ID (0 = standard)
	ServiceOptions uint8
	Dst            uint32 // 24 bit group or unit address
	Src            uint32 // 24 bit source address
}

// NewVoiceLC returns the LC of a standard voice call.
func NewVoiceLC(src, dst uint32, group bool) LC {
	lc := LC{FLCO: FLCOUnitToUnit, Src: src & 0xFFFFFF, Dst: dst & 0xFFFFFF}
	if group {
		lc.FLCO = FLCOGroupVoice
	}
	return lc
}

// Group reports whether the LC is a group voice call.
func (lc LC) Group() bool { return lc.FLCO == FLCOGroupVoice }

// Bytes returns the 9 LC bytes.
func (lc LC) Bytes() [9]byte {
	var b [9]byte
	b[0] = lc.FLCO & 0x3F
	if lc.Protect {
		b[0] |= 0x80
	}
	b[1] = lc.FID
	b[2] = lc.ServiceOptions
	b[3], b[4], b[5] = byte(lc.Dst>>16), byte(lc.Dst>>8), byte(lc.Dst)
	b[6], b[7], b[8] = byte(lc.Src>>16), byte(lc.Src>>8), byte(lc.Src)
	return b
}

// ParseLC decodes 9 LC bytes.
func ParseLC(b [9]byte) LC {
	return LC{
		Protect:        b[0]&0x80 != 0,
		FLCO:           b[0] & 0x3F,
		FID:            b[1],
		ServiceOptions: b[2],
		Dst:            uint32(b[3])<<16 | uint32(b[4])<<8 | uint32(b[5]),
		Src:            uint32(b[6])<<16 | uint32(b[7])<<8 | uint32(b[8]),
	}
}

func (lc LC) String() string {
	return fmt.Sprintf("LC{flco=%d fid=%d so=%02x src=%d dst=%d}", lc.FLCO, lc.FID, lc.ServiceOptions, lc.Src, lc.Dst)
}

// rsMask returns the CRC mask applied to the RS(12,9) parity for a data type
// (ETSI TS 102 361-1 B.3.12).
func rsMask(dataType uint8) ([3]byte, error) {
	switch dataType {
	case DataTypeVoiceLCHeader:
		return [3]byte{0x96, 0x96, 0x96}, nil
	case DataTypeTerminatorLC:
		return [3]byte{0x99, 0x99, 0x99}, nil
	}
	return [3]byte{}, fmt.Errorf("dmr: data type %d does not carry a full LC", dataType)
}

// EncodeFullLC returns the 12-byte full LC (9 LC bytes + masked RS(12,9)
// parity) for a voice LC header or terminator with LC.
func EncodeFullLC(lc LC, dataType uint8) ([12]byte, error) {
	var out [12]byte
	mask, err := rsMask(dataType)
	if err != nil {
		return out, err
	}
	b := lc.Bytes()
	p := RS129Parity(b)
	copy(out[:9], b[:])
	for i := 0; i < 3; i++ {
		out[9+i] = p[i] ^ mask[i]
	}
	return out, nil
}

// ErrLCCheck is returned when a full or embedded LC fails its check.
var ErrLCCheck = errors.New("dmr: LC check failed")

// DecodeFullLC removes the data type mask, checks and (for one bad byte)
// corrects the RS(12,9) code and returns the LC.
func DecodeFullLC(full [12]byte, dataType uint8) (LC, error) {
	mask, err := rsMask(dataType)
	if err != nil {
		return LC{}, err
	}
	for i := 0; i < 3; i++ {
		full[9+i] ^= mask[i]
	}
	if _, ok := RS129Correct(&full); !ok {
		return LC{}, ErrLCCheck
	}
	var b [9]byte
	copy(b[:], full[:9])
	return ParseLC(b), nil
}

// BuildDataBurst builds a full data burst: BPTC-encoded payload, slot type
// with the given colour code and data type, and the BS data sync.
func BuildDataBurst(payload [12]byte, cc, dataType uint8) Burst {
	var b Burst
	BPTCEncode(&b, payload)
	b.SetSlotType(SlotType{ColorCode: cc, DataType: dataType})
	b.SetSync(SyncBSData)
	return b
}

// BuildLCBurst builds a voice LC header (DataTypeVoiceLCHeader) or
// terminator with LC (DataTypeTerminatorLC) burst.
func BuildLCBurst(lc LC, cc, dataType uint8) (Burst, error) {
	full, err := EncodeFullLC(lc, dataType)
	if err != nil {
		return Burst{}, err
	}
	return BuildDataBurst(full, cc, dataType), nil
}

// ParseLCBurst decodes a voice LC header or terminator burst: slot type,
// BPTC and full LC. The data type is taken from the slot type.
func ParseLCBurst(b *Burst) (LC, SlotType, error) {
	st, ok := b.SlotType()
	if !ok {
		return LC{}, st, errors.New("dmr: slot type uncorrectable")
	}
	payload, ok := BPTCDecode(b)
	if !ok {
		return LC{}, st, errors.New("dmr: BPTC uncorrectable")
	}
	lc, err := DecodeFullLC(payload, st.DataType)
	return lc, st, err
}
