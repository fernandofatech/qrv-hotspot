// Package voice spells words with the DMR voice clips of DMRGateway (Audio/<lang>.ambe + .indx,
// G4KLX, GPL-2.0): each clip is a run of 9-byte AMBE+2 frames as they sit in a DMR voice burst.
package voice

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

const FrameLen = 9

type Clips struct {
	Lang   string
	frames [][FrameLen]byte
	index  map[string][2]int // word -> start frame, length
}

// Load reads <dir>/<lang>.ambe and <dir>/<lang>.indx.
func Load(dir, lang string) (*Clips, error) {
	raw, err := os.ReadFile(filepath.Join(dir, lang+".ambe"))
	if err != nil {
		return nil, err
	}
	if len(raw)%FrameLen != 0 {
		return nil, fmt.Errorf("%s.ambe: %d bytes is not a whole number of frames", lang, len(raw))
	}
	c := &Clips{Lang: lang, index: map[string][2]int{}}
	for i := 0; i+FrameLen <= len(raw); i += FrameLen {
		var f [FrameLen]byte
		copy(f[:], raw[i:])
		c.frames = append(c.frames, f)
	}
	fh, err := os.Open(filepath.Join(dir, lang+".indx"))
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 3 {
			continue
		}
		start, e1 := strconv.Atoi(f[1])
		n, e2 := strconv.Atoi(f[2])
		if e1 != nil || e2 != nil || start < 0 || n <= 0 || start+n > len(c.frames) {
			continue
		}
		c.index[f[0]] = [2]int{start, n}
	}
	if len(c.index) == 0 {
		return nil, fmt.Errorf("%s.indx: no entries", lang)
	}
	return c, nil
}

// Has reports whether a word (e.g. "A", "7", "linkedto") has a clip.
func (c *Clips) Has(w string) bool { _, ok := c.index[w]; return ok }

// Word returns the frames of one clip.
func (c *Clips) Word(w string) [][FrameLen]byte {
	e, ok := c.index[w]
	if !ok {
		return nil
	}
	return c.frames[e[0] : e[0]+e[1]]
}

// Spell turns a callsign into frames: one clip per letter or digit, with 'gap' silence frames
// between them. Suffixes after '-' or '/' and unknown characters are skipped.
func (c *Clips) Spell(callsign string, silence [FrameLen]byte, gap int) [][FrameLen]byte {
	callsign = strings.ToUpper(strings.TrimSpace(callsign))
	if i := strings.IndexAny(callsign, "-/ "); i > 0 {
		callsign = callsign[:i]
	}
	var out [][FrameLen]byte
	for _, r := range callsign {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		w := c.Word(string(r))
		if w == nil {
			continue
		}
		if len(out) > 0 {
			for i := 0; i < gap; i++ {
				out = append(out, silence)
			}
		}
		out = append(out, w...)
	}
	return out
}
