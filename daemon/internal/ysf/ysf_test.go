// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (c) 2026 Fernando Francisco Azevedo (PU2TQF)

package ysf

import (
	"bytes"
	"testing"

	"github.com/fernandofatech/qrv-hotspot/daemon/internal/ambe"
)

// The golden frames were produced with an independent reference implementation (FICH and payload
// encoders), so this one is checked against it bit for bit.

var fichGolden = [5][FICHLen]byte{
	{0x00, 0x35, 0x78, 0xA4, 0xD6, 0x00, 0x2D, 0xBC, 0x31, 0xBA, 0x00, 0x31, 0x60, 0xE3, 0x17, 0x00,
		0x21, 0xE0, 0x74, 0x0C, 0x00, 0x0F, 0xD3, 0x04, 0x00},
	{0x31, 0x25, 0x00, 0xAD, 0xF1, 0xCF, 0xBE, 0xB3, 0x93, 0xA4, 0x4B, 0x93, 0xF1, 0xEF, 0x51, 0x4F,
		0xD1, 0x11, 0x6D, 0x43, 0x84, 0xCC, 0x71, 0xCE, 0x04},
	{0xC3, 0x97, 0x38, 0x02, 0xC5, 0x41, 0xC0, 0x6C, 0x03, 0x01, 0x4C, 0x07, 0x10, 0x0C, 0xD6, 0x8A,
		0x68, 0x60, 0x0A, 0x6F, 0xC3, 0xC2, 0x90, 0x0E, 0xAC},
	{0x12, 0xFA, 0xD6, 0xDE, 0x99, 0xCC, 0x07, 0x48, 0x0F, 0x3D, 0x41, 0xE7, 0x24, 0x58, 0xD2, 0x42,
		0xC9, 0x26, 0x6B, 0x33, 0x58, 0x26, 0x5B, 0x05, 0x2C},
	{0x30, 0xE8, 0xE0, 0xAD, 0x5F, 0xC3, 0x82, 0x63, 0x93, 0xB9, 0x41, 0xE4, 0x91, 0xE2, 0x39, 0x4C,
		0xEA, 0x61, 0x66, 0xDE, 0x8A, 0x11, 0x31, 0xCC, 0xE3},
}

// Field bytes of the five FICH vectors (before the CRC)
var fichRaw = [5]FICH{
	{0x00, 0x07, 0x02, 0x00}, {0x40, 0x1F, 0x02, 0x00}, {0x80, 0x07, 0x16, 0x00},
	{0x4D, 0x6E, 0x48, 0x25}, {0x40, 0x09, 0x17, 0x00},
}

var headerFrame = Frame{
	0xD4, 0x71, 0xC9, 0x63, 0x4D, 0x00, 0x35, 0x78, 0xA4, 0xD6, 0x00, 0x2D, 0xBC, 0x31, 0xBA, 0x00,
	0x31, 0x60, 0xE3, 0x17, 0x00, 0x21, 0xE0, 0x74, 0x0C, 0x00, 0x0F, 0xD3, 0x04, 0x00, 0xF3, 0xF8,
	0xFB, 0x44, 0x17, 0x53, 0x11, 0x81, 0x58, 0xDF, 0x23, 0x63, 0xC0, 0x17, 0x60, 0x7F, 0x1C, 0x88,
	0xB8, 0xA5, 0xE0, 0x43, 0x4A, 0x93, 0x26, 0xFF, 0x93, 0xB9, 0xA8, 0x5A, 0xBA, 0x46, 0x92, 0x10,
	0x14, 0xBE, 0xE1, 0xAF, 0x2C, 0xD3, 0x7A, 0xBD, 0x1C, 0x9C, 0x75, 0x75, 0xA8, 0xF7, 0x7F, 0xB8,
	0x11, 0x10, 0xF2, 0xC6, 0x68, 0xEF, 0x08, 0x3E, 0xE8, 0xA3, 0xF9, 0x9A, 0x8F, 0x3D, 0xEF, 0x0E,
	0x84, 0x25, 0x1E, 0x49, 0x94, 0x64, 0x25, 0xBA, 0x06, 0x3A, 0x57, 0x0E, 0x32, 0xA1, 0xB3, 0x13,
	0x73, 0xF6, 0x0D, 0xFB, 0xD5, 0x89, 0x01, 0x93,
}

var vd2Fn1Frame = Frame{
	0xD4, 0x71, 0xC9, 0x63, 0x4D, 0x30, 0xD5, 0x00, 0xDC, 0x0A, 0xC3, 0xAE, 0xB3, 0x33, 0xCC, 0x41,
	0xE3, 0xF2, 0x77, 0x73, 0x4C, 0xD1, 0x10, 0x8E, 0xD1, 0x8A, 0x0C, 0x70, 0xA5, 0x1F, 0xF2, 0xCC,
	0x37, 0x6E, 0x44, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0xB4, 0x73, 0xB6, 0x06, 0xDA, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x22, 0x3C, 0x75, 0x74, 0x24, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0xF9, 0xB9, 0x17, 0xE0, 0x8D, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x6C, 0x11, 0x01, 0xD9, 0x8F, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
}

func TestFICHGolden(t *testing.T) {
	for k := range fichRaw {
		var fr Frame
		fr.AddSync()
		fr.SetFICH(fichRaw[k])
		if !bytes.Equal(fr[SyncLen:PayloadOffset], fichGolden[k][:]) {
			t.Errorf("FICH %d encode = % X", k, fr[SyncLen:PayloadOffset])
		}
		var in Frame
		copy(in[SyncLen:], fichGolden[k][:])
		if d, ok := in.FICH(); !ok || d != fichRaw[k] {
			t.Errorf("FICH %d decode = % X %v", k, d, ok)
		}
	}
	d := fichRaw[3] // comms, individual call, FN 5, FT 6, VD mode 1, MR 1, DG-ID 37, dev
	if d.FI() != FIComms || d.CM() != CMIndividual || d.FN() != 5 || d.FT() != 6 {
		t.Errorf("accessors on vector 3")
	}
	if d.DT() != DTVD1 || d.MR() != MRNotBusy || d.DGID() != 37 || !d.Dev() || d.VoIP() {
		t.Errorf("accessors on vector 3 (2)")
	}
	d = fichRaw[2]
	if d.FI() != FITerminator || !d.VoIP() || d.MR() != MRBusy || d.DT() != DTVD2 {
		t.Errorf("accessors on vector 2")
	}
	// setters rebuild the same bytes
	var s FICH
	s.SetFI(FIComms)
	s.SetCM(CMIndividual)
	s.SetCS(0)
	s.SetBN(1)
	s.SetBT(1)
	s.SetFN(5)
	s.SetFT(6)
	s.SetDT(DTVD1)
	s.SetMR(MRNotBusy)
	s.SetDev(true)
	s.SetDGID(37)
	if s != fichRaw[3] {
		t.Errorf("setters = % X, want % X", s, fichRaw[3])
	}
}

func TestFICHErrors(t *testing.T) {
	// A few flipped bits are corrected (Viterbi + Golay); garbage fails the CRC
	for _, bit := range []int{0, 17, 63, 120, 199} {
		var in Frame
		copy(in[SyncLen:], fichGolden[1][:])
		in[SyncLen+bit/8] ^= 0x80 >> uint(bit%8)
		if d, ok := in.FICH(); !ok || d.FI() != FIComms || d.FN() != 3 {
			t.Errorf("bit %d: % X %v", bit, d, ok)
		}
	}
	var junk Frame
	for i := range junk {
		junk[i] = byte(i*37 + 11)
	}
	if _, ok := junk.FICH(); ok {
		t.Error("junk FICH decoded")
	}
}

func TestCRC(t *testing.T) {
	buf := []byte{1, 2, 3, 4, 5, 6, 0, 0}
	AddCRC(buf)
	if !CheckCRC(buf) {
		t.Error("CRC check failed")
	}
	buf[2] ^= 1
	if CheckCRC(buf) {
		t.Error("CRC passed a changed buffer")
	}
}

func TestHeaderGolden(t *testing.T) {
	fr := headerFrame
	src, dst, ok := fr.HeaderCallsigns()
	if !ok || src != "PU2TQF" || dst != "**********" {
		t.Errorf("HeaderCallsigns = %q %q %v", src, dst, ok)
	}
	// Encoding the same CSD1/CSD2 reproduces the reference payload
	var enc Frame
	copy(enc[:PayloadOffset], headerFrame[:PayloadOffset])
	var csd1, csd2 [20]byte
	copy(csd1[:], "**********PU2TQF    ")
	copy(csd2[:], "                    ")
	enc.SetCSD(0, csd1)
	enc.SetCSD(1, csd2)
	if enc != headerFrame {
		t.Errorf("CSD encode differs from the golden header")
	}
	if back, ok := fr.CSD(1); !ok || back != csd2 {
		t.Errorf("CSD2 = %q %v", back, ok)
	}
}

func TestVD2Golden(t *testing.T) {
	fr := vd2Fn1Frame
	if cs, ok := fr.VD2DCH(); !ok || string(cs[:]) != "PY2ABC    " {
		t.Errorf("VD2DCH = %q %v", cs, ok)
	}
	var enc Frame
	copy(enc[:PayloadOffset], vd2Fn1Frame[:PayloadOffset])
	enc.SetVD2DCH(PadCallsign("PY2ABC"))
	if enc != vd2Fn1Frame {
		t.Errorf("VD2 encode differs from the golden frame")
	}
	if f, ok := fr.FICH(); !ok || f.FN() != 1 || f.DT() != DTVD2 {
		t.Errorf("FICH = % X %v", f, ok)
	}
}

func TestCallsigns(t *testing.T) {
	if p := PadCallsign("pu2tqf"); string(p[:]) != "PU2TQF    " {
		t.Errorf("PadCallsign = %q", p)
	}
	if p := PadCallsign("ABCDEFGHIJKLM"); string(p[:]) != "ABCDEFGHIJ" {
		t.Errorf("PadCallsign long = %q", p)
	}
	if s := FieldString([]byte("  PY2XX   ")); s != "PY2XX" {
		t.Errorf("FieldString = %q", s)
	}
	if s := FieldString([]byte{'A', 0x01, 'B', ' ', ' ', ' ', ' ', ' ', ' ', ' '}); s != "A?B" {
		t.Errorf("FieldString bad = %q", s)
	}
	for in, want := range map[string]string{
		"PU2TQF/MOB": "PU2TQF", "pu2tqf-nd": "PU2TQF", "**********": "", "ALL": "", "": "",
	} {
		if got := BaseCallsign(in); got != want {
			t.Errorf("BaseCallsign(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPackets(t *testing.T) {
	poll := BuildPoll("pu2tqf")
	if string(poll) != "YSFPPU2TQF    " || len(poll) != PollLen || TypeOf(poll) != PacketPoll {
		t.Errorf("poll = %q", poll)
	}
	un := BuildUnlink("PU2TQF")
	if string(un) != "YSFUPU2TQF    " || TypeOf(un) != PacketUnlink {
		t.Errorf("unlink = %q", un)
	}

	hf := headerFrame
	pkt := BuildData("PU2TQF", "PY2ABC", "ALL", &hf, 77, true)
	if len(pkt) != DataPacketLen || string(pkt[:34]) != "YSFDPU2TQF    PY2ABC    ALL       " {
		t.Errorf("data header = %q", pkt[:34])
	}
	if pkt[34] != 77<<1|1 || !bytes.Equal(pkt[35:], headerFrame[:]) {
		t.Errorf("data counter/frame")
	}
	p, ok := ParseData(pkt)
	if !ok || p.Gateway != "PU2TQF" || p.Source != "PY2ABC" || p.Dest != "ALL" || p.Counter != 77 || !p.End ||
		p.Frame != headerFrame {
		t.Errorf("ParseData = %+v %v", p, ok)
	}
	pkt = BuildData("PU2TQF", "PY2ABC", "ALL", &hf, 200, false) // counter wraps at 128
	if p, ok = ParseData(pkt); !ok || p.Counter != 200&0x7F || p.End {
		t.Errorf("wrapped counter = %d %v", p.Counter, p.End)
	}
	if _, ok = ParseData(pkt[:154]); ok {
		t.Error("short packet parsed")
	}
	if TypeOf([]byte("YSFS")) != PacketStatus || TypeOf([]byte("DMRD")) != PacketUnknown {
		t.Error("TypeOf")
	}

	// Network frame for the modem: FICH gets VoIP + busy, voice untouched
	fr := vd2Fn1Frame
	copy(fr[:5], []byte{0, 0, 0, 0, 0}) // sync lost on the way
	if !fr.PrepareNetFrame(false) || !bytes.Equal(fr[:5], Sync[:]) {
		t.Fatal("PrepareNetFrame")
	}
	if f, ok := fr.FICH(); !ok || !f.VoIP() || f.MR() != MRBusy || f.Dev() || f.FN() != 1 {
		t.Errorf("prepared FICH = % X %v", f, ok)
	}
	if cs, ok := fr.VD2DCH(); !ok || string(cs[:]) != "PY2ABC    " {
		t.Errorf("prepared DCH = %q", cs)
	}
}

func TestHostList(t *testing.T) {
	r, ok := ParseHostLine("72350;BR-Brasil-Link;Brasil;ysf.example.org;42000;001;")
	if !ok || r != (Reflector{72350, "BR-Brasil-Link", "Brasil", "ysf.example.org", 42000}) {
		t.Errorf("ParseHostLine = %+v %v", r, ok)
	}
	if r, ok = ParseHostLine("00001;Parrot;Parrot;1.2.3.4;42020;000;http://x\r"); !ok || r.ID != 1 {
		t.Errorf("parrot = %+v %v", r, ok)
	}
	for _, bad := range []string{"# comment", "", "abc;Name;Desc;host;42000;", "12345;Name;Desc;host;0;", "12345;Name;Desc"} {
		if _, ok := ParseHostLine(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
	if CountryPrefix("BR-Brasil-Link") != "BR" || CountryPrefix("Parrot") != "" {
		t.Error("CountryPrefix")
	}
}

// rng is the same LCG as the C++ host tests.
type rng uint32

func (s *rng) next() uint32 { *s = *s*1103515245 + 12345; return uint32(*s) >> 8 }

func (s *rng) vch() ambe.VCH {
	return ambe.EncodeVCH(ambe.Frame{A: uint16(s.next() & 0xFFF), B: uint16(s.next() & 0xFFF), C: s.next() & 0x1FFFFFF})
}

func TestVoicePlacement(t *testing.T) {
	r := rng(5)
	var fr Frame
	var vin [VoicePerFrame]ambe.VCH
	for j := range vin {
		for i := range vin[j] {
			vin[j][i] = byte(r.next())
		}
	}
	fr.SetVoice(vin)
	if fr.Voice() != vin {
		t.Error("voice round trip")
	}
	if fr[30] != 0 || fr[35] != vin[0][0] || fr[53] != vin[1][0] || fr[107] != vin[4][0] {
		t.Error("VCH offsets")
	}
}

func TestBuildFrames(t *testing.T) {
	fr := BuildHeader("PU2ABC", "", false)
	if !bytes.Equal(fr[:5], Sync[:]) {
		t.Error("sync")
	}
	f, ok := fr.FICH()
	if !ok || f.FI() != FIHeader || f.DT() != DTVD2 || f.CS() != 2 || f.CM() != CMGroup1 {
		t.Errorf("header FICH = % X %v", f, ok)
	}
	if f.FT() != 6 || f.FN() != 0 || !f.VoIP() || f.MR() != MRBusy || f.Dev() {
		t.Errorf("header FICH (2) = % X", f)
	}
	if src, dst, ok := fr.HeaderCallsigns(); !ok || src != "PU2ABC" || dst != "**********" {
		t.Errorf("header callsigns %q %q", src, dst)
	}
	fr = BuildTerminator("1234567", "ALL", true)
	if f, ok := fr.FICH(); !ok || f.FI() != FITerminator || !f.Dev() {
		t.Errorf("terminator FICH = % X %v", f, ok)
	}
	if src, dst, ok := fr.HeaderCallsigns(); !ok || src != "1234567" || dst != "ALL" {
		t.Errorf("terminator callsigns %q %q", src, dst)
	}

	r := rng(12345)
	var vin [VoicePerFrame]ambe.VCH
	for j := range vin {
		vin[j] = r.vch()
	}
	want := []string{"**********", "PU2ABC", "TG 91", "", "", "", ""}
	for fn := uint8(0); fn <= VD2FrameTotal; fn++ {
		fr := BuildVoice(fn, "PU2ABC", "", "TG 91", vin, false)
		if f, ok := fr.FICH(); !ok || f.FI() != FIComms || f.FN() != fn || f.DT() != DTVD2 {
			t.Errorf("fn %d FICH = % X %v", fn, f, ok)
		}
		dch, ok := fr.VD2DCH()
		if s := FieldString(dch[:]); !ok || s != want[fn] {
			t.Errorf("fn %d DCH = %q %v", fn, s, ok)
		}
		if fr.Voice() != vin {
			t.Errorf("fn %d: the data channel touched the voice", fn)
		}
	}
}
