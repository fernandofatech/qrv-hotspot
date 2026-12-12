#!/usr/bin/env python3
"""Builds web/qrv-lcd.woff, the 5x7 pixel font of the hotspot screens, for the browser display.

Source bitmaps: the classic 5x7 font of Adafruit GFX (glcdfont.c, BSD licence, (c) 2012 Adafruit
Industries; see web/fonts-LICENSE.txt). ASCII is taken as is; accented Latin letters are composed
here from the base letter and a 2-row accent, as the ESP32 screen does.
usage: tools/make_lcd_font.py <glcdfont.c> <out.woff>
"""
import re, sys
from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen

src, out = sys.argv[1], sys.argv[2]
data = [int(x, 16) for x in re.findall(r"0x([0-9A-Fa-f]{2})", open(src).read())]
U = 100  # font units per pixel; cell is 6 px wide, rows 0..6 are the glyph, row 7 the cedilla

def glyph_rows(code):
    cols = data[code * 5: code * 5 + 5]
    return [[(cols[c] >> r) & 1 for c in range(5)] for r in range(8)]

ACC = {  # rows -2,-1 (uppercase) or 0,1 (lowercase)
    "acute": ["...#.", "..#.."], "grave": [".#...", "..#.."], "circ": ["..#..", ".#.#."],
    "tilde": [".##.#", "#.##."], "uml": [".....", ".#.#."], "ring": ["..#..", ".#.#."],
}
LATIN = {}
for base, marks in {"a": "acute grave circ tilde uml ring", "e": "acute grave circ uml", "i": "acute grave circ uml",
                    "o": "acute grave circ tilde uml", "u": "acute grave circ uml", "n": "tilde", "y": "acute uml"}.items():
    for m in marks.split():
        name = {"acute": "ACUTE", "grave": "GRAVE", "circ": "CIRCUMFLEX", "tilde": "TILDE", "uml": "DIAERESIS", "ring": "RING ABOVE"}[m]
        for b in (base, base.upper()):
            import unicodedata
            try:
                ch = unicodedata.lookup("LATIN %s LETTER %s WITH %s" % ("SMALL" if b.islower() else "CAPITAL", b.upper(), name))
            except KeyError:
                continue
            LATIN[ch] = (b, m)

def pixels(ch):
    """list of (col,row) set pixels; row may be negative (accents over capitals)."""
    if ch in LATIN:
        b, m = LATIN[ch]
        rows = glyph_rows(ord(b))
        px = [(c, r) for r in range(8) for c in range(5) if rows[r][c]]
        top = -2 if b.isupper() else 0
        if b.islower():
            px = [(c, r) for c, r in px if r >= 2]  # dotless i, room for the accent
        for i, line in enumerate(ACC[m]):
            px += [(c, top + i) for c, v in enumerate(line) if v == "#"]
        return px
    if ch in "çÇ":
        rows = glyph_rows(ord("c" if ch == "ç" else "C"))
        px = [(c, r) for r in range(8) for c in range(5) if rows[r][c]]
        return [p for p in px if p[1] < 7] + [(2, 7), (3, 7)]
    if ch == "°":
        return [(1, 0), (2, 0), (0, 1), (3, 1), (1, 2), (2, 2)]
    if ch == "·":
        return [(2, 3)]
    if ch == "•":
        return [(1, 2), (2, 2), (1, 3), (2, 3), (3, 2), (3, 3), (2, 1), (2, 4)]
    o = ord(ch)
    rows = glyph_rows(o)
    return [(c, r) for r in range(8) for c in range(5) if rows[r][c]]

chars = [chr(c) for c in range(32, 127)] + sorted(LATIN) + list("çÇ°·•")
names = {ch: "u%04X" % ord(ch) for ch in chars}
fb = FontBuilder(U * 8, isTTF=True)
fb.setupGlyphOrder([".notdef"] + [names[c] for c in chars])
fb.setupCharacterMap({ord(c): names[c] for c in chars})
glyphs, metrics = {}, {}
def build(px):
    pen = TTGlyphPen(None)
    for c, r in px:
        x0, y1 = c * U, (7 - r) * U          # baseline under row 6
        y0 = y1 - U
        pen.moveTo((x0, y0)); pen.lineTo((x0, y1)); pen.lineTo((x0 + U, y1)); pen.lineTo((x0 + U, y0)); pen.closePath()
    return pen.glyph()
glyphs[".notdef"] = build([(c, r) for c in range(5) for r in range(7) if c in (0, 4) or r in (0, 6)])
metrics[".notdef"] = (6 * U, 0)
for ch in chars:
    glyphs[names[ch]] = build(pixels(ch) if ch != " " else [])
    metrics[names[ch]] = (6 * U, 0)
fb.setupGlyf(glyphs)
fb.setupHorizontalMetrics(metrics)
fb.setupHorizontalHeader(ascent=9 * U, descent=-1 * U)
fb.setupNameTable({"familyName": "QRV LCD", "styleName": "Regular",
                   "copyright": "Bitmaps from Adafruit GFX glcdfont (BSD, (c) 2012 Adafruit Industries)"})
fb.setupOS2(sTypoAscender=9 * U, sTypoDescender=-1 * U, usWinAscent=9 * U, usWinDescent=1 * U)
fb.setupPost(isFixedPitch=1)
fb.font.flavor = "woff"
fb.save(out)
print(out, len(chars), "glyphs")
