// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (c) 2026 Fernando Francisco Azevedo (PU2TQF)

package ysf

import "github.com/fernandofatech/qrv-hotspot/daemon/internal/ambe"

// VD2FrameTotal is the frame total (FT) of the V/D mode 2 frames built here: FN runs 0..6.
const VD2FrameTotal = ambe.FrameTotal

// NetFICH is the FICH of the V/D mode 2 frames built for the radio: group call, callsign field type
// 2, frame total 6, marked as coming over the internet (VoIP, message route busy).
func NetFICH(fi, fn uint8, lowDeviation bool) FICH {
	var f FICH
	f.SetFI(fi)
	f.SetCS(2)
	f.SetCM(CMGroup1)
	f.SetFN(fn)
	f.SetFT(VD2FrameTotal)
	f.SetDT(DTVD2)
	f.SetVoIP(true)
	f.SetMR(MRBusy)
	f.SetDev(lowDeviation)
	return f
}

// destField pads dst, or returns ten '*' (all stations) when dst is empty.
func destField(dst string) [CallsignLen]byte {
	if dst == "" {
		return [CallsignLen]byte{'*', '*', '*', '*', '*', '*', '*', '*', '*', '*'}
	}
	return PadCallsign(dst)
}

func buildHC(fi uint8, src, dst string, lowDeviation bool) *Frame {
	fr := new(Frame)
	fr.AddSync()
	fr.SetFICH(NetFICH(fi, 0, lowDeviation))
	var csd1, csd2 [20]byte
	d, s := destField(dst), PadCallsign(src)
	copy(csd1[:10], d[:])
	copy(csd1[10:], s[:])
	for i := range csd2 {
		csd2[i] = ' '
	}
	fr.SetCSD(0, csd1)
	fr.SetCSD(1, csd2)
	return fr
}

// BuildHeader builds a V/D mode 2 header frame: sync, FICH, CSD1 = destination + source, CSD2 blank.
// An empty dst becomes "**********".
func BuildHeader(src, dst string, lowDeviation bool) *Frame {
	return buildHC(FIHeader, src, dst, lowDeviation)
}

// BuildTerminator builds the terminator frame matching BuildHeader.
func BuildTerminator(src, dst string, lowDeviation bool) *Frame {
	return buildHC(FITerminator, src, dst, lowDeviation)
}

// BuildVoice builds V/D mode 2 communication frame fn (0..6): sync, FICH, the 5 VCH and the data
// channel for this frame number (0 destination, 1 source, 2 downlink, e.g. "TG 91"; others blank).
func BuildVoice(fn uint8, src, dst, down string, vch [VoicePerFrame]ambe.VCH, lowDeviation bool) *Frame {
	fr := new(Frame)
	fr.AddSync()
	fr.SetFICH(NetFICH(FIComms, fn, lowDeviation))
	var dch [CallsignLen]byte
	switch fn {
	case 0:
		dch = destField(dst)
	case 1:
		dch = PadCallsign(src)
	case 2:
		dch = PadCallsign(down)
	default:
		dch = PadCallsign("")
	}
	fr.SetVD2DCH(dch)
	fr.SetVoice(vch)
	return fr
}
