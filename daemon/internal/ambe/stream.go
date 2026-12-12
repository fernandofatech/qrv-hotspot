// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (c) 2026 Fernando Francisco Azevedo (PU2TQF)

package ambe

// FIFO buffers speech frames between the two rates (5 per 100 ms on YSF, 3 per 60 ms on DMR).
// The zero value is an empty FIFO holding up to FIFOCap frames (0.64 s).
type FIFO struct {
	f           [FIFOCap]Frame
	head, count int
}

// FIFOCap is the capacity of a FIFO.
const FIFOCap = 32

// Len returns the number of buffered frames.
func (q *FIFO) Len() int { return q.count }

// Clear empties the FIFO.
func (q *FIFO) Clear() { q.head, q.count = 0, 0 }

// Push appends v; it returns false (dropping v) when the FIFO is full.
func (q *FIFO) Push(v Frame) bool {
	if q.count == FIFOCap {
		return false
	}
	q.f[(q.head+q.count)%FIFOCap] = v
	q.count++
	return true
}

// Pop removes the oldest frame; ok is false when the FIFO is empty.
func (q *FIFO) Pop() (v Frame, ok bool) {
	if q.count == 0 {
		return Frame{}, false
	}
	v = q.f[q.head]
	q.head = (q.head + 1) % FIFOCap
	q.count--
	return v, true
}

// popOrSilence returns the oldest frame, or Silence when the FIFO is empty.
func (q *FIFO) popOrSilence() Frame {
	if v, ok := q.Pop(); ok {
		return v
	}
	return Silence
}

// YSFToDMR re-times the voice of YSF V/D mode 2 frames into DMR bursts (RF -> network). It only
// produces the 3 AMBE frames of each burst and the burst letter; building the burst itself (sync,
// EMB, embedded LC) is left to the DMR layer.
type YSFToDMR struct {
	fifo FIFO
	n    uint8 // next burst of the superframe: 0 = A (voice sync) .. 5 = F
}

// Reset starts a new call.
func (s *YSFToDMR) Reset() { s.fifo.Clear(); s.n = 0 }

// Pending returns the number of buffered speech frames.
func (s *YSFToDMR) Pending() int { return s.fifo.Len() }

// PutFrame queues the 5 VCH of one YSF frame and returns how many majority votes were needed.
// When 0.64 s of speech is already queued, the extra frames are lost.
func (s *YSFToDMR) PutFrame(vch [YSFVoicePerFrame]VCH) (votes int) {
	for _, v := range vch {
		f, n := DecodeVCH(v)
		votes += n
		s.fifo.Push(f)
	}
	return votes
}

// NextBurst returns the voice of the next burst once 3 speech frames are waiting. burst is the
// superframe position, 0 (A) .. 5 (F). With flush (the call ends) it pads with silence and then
// keeps returning silent bursts until the superframe is complete, so the terminator follows an F.
// ok is false when there is nothing to send now.
func (s *YSFToDMR) NextBurst(flush bool) (voice [DMRVoicePerBurst]DMR, burst uint8, ok bool) {
	if s.fifo.Len() < DMRVoicePerBurst && !(flush && (s.fifo.Len() > 0 || s.n != 0)) {
		return voice, 0, false
	}
	for k := range voice {
		voice[k] = EncodeDMR(s.fifo.popOrSilence())
	}
	burst = s.n
	s.n = (s.n + 1) % 6
	return voice, burst, true
}

// DMRToYSF re-times the voice of DMR bursts into YSF V/D mode 2 frames (network -> RF).
type DMRToYSF struct {
	fifo FIFO
	fn   uint8
}

// FrameTotal is the highest frame number (FT) of the YSF V/D mode 2 frames produced: FN runs 0..6.
const FrameTotal = 6

// Reset starts a new call.
func (s *DMRToYSF) Reset() { s.fifo.Clear(); s.fn = 0 }

// Pending returns the number of buffered speech frames.
func (s *DMRToYSF) Pending() int { return s.fifo.Len() }

// PutBurst queues the 3 AMBE frames of one DMR voice burst and returns how many failed the
// Golay check on a (they are queued anyway).
func (s *DMRToYSF) PutBurst(voice [DMRVoicePerBurst]DMR) (bad int) {
	for _, d := range voice {
		f, ok := DecodeDMR(d)
		if !ok {
			bad++
		}
		s.fifo.Push(f)
	}
	return bad
}

// NextFrame returns the 5 VCH of the next YSF frame and its frame number (0..FrameTotal) once 5
// speech frames are waiting; with flush, a partial frame is padded with silence.
func (s *DMRToYSF) NextFrame(flush bool) (vch [YSFVoicePerFrame]VCH, fn uint8, ok bool) {
	if s.fifo.Len() < YSFVoicePerFrame && !(flush && s.fifo.Len() > 0) {
		return vch, 0, false
	}
	for j := range vch {
		vch[j] = EncodeVCH(s.fifo.popOrSilence())
	}
	fn = s.fn
	s.fn = (s.fn + 1) % (FrameTotal + 1)
	return vch, fn, true
}
