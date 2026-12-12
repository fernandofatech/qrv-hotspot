// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (c) 2026 Fernando Francisco Azevedo (PU2TQF)

package ysf

import (
	"strconv"
	"strings"
)

// Network packet sizes.
const (
	DataPacketLen = 155 // "YSFD" + 3 callsigns + counter/end + frame
	PollLen       = 14  // "YSFP"/"YSFU" + callsign
)

// PacketType is the kind of a YSF network packet, from its 4-byte tag.
type PacketType uint8

const (
	PacketUnknown PacketType = iota
	PacketPoll               // "YSFP"
	PacketUnlink             // "YSFU"
	PacketData               // "YSFD", at least 155 bytes
	PacketStatus             // "YSFS"
	PacketOptions            // "YSFO"
	PacketInfo               // "YSFI"
)

// TypeOf classifies a received packet.
func TypeOf(pkt []byte) PacketType {
	if len(pkt) < 4 || pkt[0] != 'Y' || pkt[1] != 'S' || pkt[2] != 'F' {
		return PacketUnknown
	}
	switch pkt[3] {
	case 'P':
		return PacketPoll
	case 'U':
		return PacketUnlink
	case 'D':
		if len(pkt) >= DataPacketLen {
			return PacketData
		}
	case 'S':
		return PacketStatus
	case 'O':
		return PacketOptions
	case 'I':
		return PacketInfo
	}
	return PacketUnknown
}

func buildShort(kind byte, callsign string) []byte {
	cs := PadCallsign(callsign)
	return append([]byte{'Y', 'S', 'F', kind}, cs[:]...)
}

// BuildPoll returns the 14-byte "YSFP" poll packet (the callsign is padded here).
func BuildPoll(callsign string) []byte { return buildShort('P', callsign) }

// BuildUnlink returns the 14-byte "YSFU" unlink packet.
func BuildUnlink(callsign string) []byte { return buildShort('U', callsign) }

// DataPacket is a parsed "YSFD" packet.
type DataPacket struct {
	Gateway, Source, Dest string // trimmed, see FieldString
	Counter               uint8  // 0-127
	End                   bool   // end of transmission
	Frame                 Frame  // copy of the 120-byte frame
}

// BuildData returns the 155-byte "YSFD" packet. counter wraps at 128.
func BuildData(gateway, source, dest string, fr *Frame, counter uint8, end bool) []byte {
	out := make([]byte, DataPacketLen)
	copy(out, "YSFD")
	g, s, d := PadCallsign(gateway), PadCallsign(source), PadCallsign(dest)
	copy(out[4:], g[:])
	copy(out[14:], s[:])
	copy(out[24:], d[:])
	out[34] = (counter&0x7F)<<1 | b2u(end)
	copy(out[35:], fr[:])
	return out
}

// ParseData parses a "YSFD" packet; ok is false when pkt is not one (or is short).
func ParseData(pkt []byte) (p DataPacket, ok bool) {
	if TypeOf(pkt) != PacketData {
		return p, false
	}
	p.Gateway = FieldString(pkt[4:14])
	p.Source = FieldString(pkt[14:24])
	p.Dest = FieldString(pkt[24:34])
	p.Counter = pkt[34] >> 1
	p.End = pkt[34]&1 != 0
	copy(p.Frame[:], pkt[35:35+FrameBytes])
	return p, true
}

func b2u(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}

// ---- Reflector list (YSF_Hosts.txt: "id;name;description;host;port;...") ----

// Reflector is one entry of the reflector list. Fields are cut at the sizes the firmware used.
type Reflector struct {
	ID   uint32 // 1-99999
	Name string // "BR-Brasil-Link", country prefix first by convention (max 16)
	Desc string // max 14
	Host string // max 47
	Port uint16
}

func field(s string, max int) string {
	s = strings.TrimLeft(s, " ")
	s = strings.TrimRight(s, " \r")
	if len(s) > max {
		s = s[:max]
	}
	return s
}

// leadingInt parses the leading decimal digits of s (like atol, without sign); 0 when there are none.
func leadingInt(s string) int64 {
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	if n == 0 || n > 18 {
		return 0
	}
	v, _ := strconv.ParseInt(s[:n], 10, 64)
	return v
}

// ParseHostLine parses one line of the list (without the newline). ok is false for comments, empty
// or broken lines.
func ParseHostLine(line string) (r Reflector, ok bool) {
	if line == "" || line[0] == '#' {
		return r, false
	}
	f := strings.SplitN(line, ";", 6)
	if len(f) < 5 {
		return r, false
	}
	num := field(f[0], 11)
	if num == "" {
		return r, false
	}
	for i := 0; i < len(num); i++ {
		if num[i] < '0' || num[i] > '9' {
			return r, false
		}
	}
	id := leadingInt(num)
	if id <= 0 || id > 99999 {
		return r, false
	}
	r.Name, r.Desc, r.Host = field(f[1], 16), field(f[2], 14), field(f[3], 47)
	port := leadingInt(field(f[4], 11))
	if r.Name == "" || r.Host == "" || port <= 0 || port > 65535 {
		return Reflector{}, false
	}
	r.ID, r.Port = uint32(id), uint16(port)
	return r, true
}

// CountryPrefix returns the upper-case country prefix of a reflector name ("BR-Brasil-Link" -> "BR"),
// or "" when the name has none.
func CountryPrefix(name string) string {
	isAlpha := func(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
	if len(name) < 3 || !isAlpha(name[0]) || !isAlpha(name[1]) || name[2] != '-' {
		return ""
	}
	return strings.ToUpper(name[:2])
}
