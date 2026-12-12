// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (c) 2026 Fernando Francisco Azevedo (PU2TQF)

package ysf

import "strings"

// PadCallsign upper-cases s, pads it with spaces and cuts it at 10 bytes: "pu2tqf" -> "PU2TQF    ".
func PadCallsign(s string) [CallsignLen]byte {
	var out [CallsignLen]byte
	for i := range out {
		if i < len(s) {
			c := s[i]
			if c >= 'a' && c <= 'z' {
				c -= 'a' - 'A'
			}
			out[i] = c
		} else {
			out[i] = ' '
		}
	}
	return out
}

// FieldString turns a 10-byte field from a frame or packet into a printable string without leading
// or trailing spaces. Non-printable bytes become '?'. Only the first 10 bytes of b are used.
func FieldString(b []byte) string {
	if len(b) > CallsignLen {
		b = b[:CallsignLen]
	}
	out := make([]byte, len(b))
	for i, c := range b {
		if c >= 0x20 && c < 0x7F {
			out[i] = c
		} else {
			out[i] = '?'
		}
	}
	return strings.Trim(string(out), " ")
}

// BaseCallsign returns the callsign for a database lookup: "PU2TQF/MOB" or "pu2tqf-nd" -> "PU2TQF".
// It returns "" when the field is not a callsign (all spaces, "*****", "ALL", fewer than 3
// characters, or no digit or no letter).
func BaseCallsign(s string) string {
	s = strings.TrimLeft(s, " ")
	if i := strings.IndexAny(s, "/- _."); i >= 0 {
		s = s[:i]
	}
	s = strings.ToUpper(s)
	digit, letter := false, false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9':
			digit = true
		case c >= 'A' && c <= 'Z':
			letter = true
		default:
			return ""
		}
	}
	if len(s) < 3 || !digit || !letter {
		return ""
	}
	return s
}
