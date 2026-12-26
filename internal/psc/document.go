// ABOUTME: Document, an open buffer's text plus its line table (spec §6.2).
// ABOUTME: Converts byte offsets to and from LSP positions in UTF-16 code units (§6.6).

package psc

import (
	"bytes"
	"sort"
	"unicode/utf8"
)

// Document is the text of one open buffer and the byte offset of each line
// start: Lines[0] == 0, and only '\n' starts a line. Offsets are bytes
// inside; LSP positions are UTF-16 code units, converted only here. It is
// never changed once made.
type Document struct {
	Text  []byte
	Lines []int32
}

// NewDocument indexes a copy of text's lines.
func NewDocument(text []byte) *Document {
	d := &Document{Text: bytes.Clone(text), Lines: []int32{0}}
	for i, c := range d.Text {
		if c == '\n' {
			d.Lines = append(d.Lines, int32(i+1))
		}
	}
	return d
}

// lineEnd is the offset where line's content ends: before its '\n' and a
// '\r' ahead of that. A lone '\r', even at the end of the text, is an
// ordinary byte (§6.2.1).
func (d *Document) lineEnd(line int) int {
	if line+1 == len(d.Lines) {
		return len(d.Text)
	}
	end := int(d.Lines[line+1]) - 1
	if end > int(d.Lines[line]) && d.Text[end-1] == '\r' {
		end--
	}
	return end
}

// utf16Width is the UTF-16 code units of r: two for a surrogate pair.
func utf16Width(r rune) int {
	if r > 0xFFFF {
		return 2
	}
	return 1
}

// ByteToPosition is the LSP position of byte offset off. An offset past the
// end is the end, one inside a character is that character's start, and one
// in a line ending is the end of the line's content.
func (d *Document) ByteToPosition(off uint32) lspPosition {
	o := min(int(off), len(d.Text))
	line := sort.Search(len(d.Lines), func(i int) bool { return int(d.Lines[i]) > o }) - 1
	o = min(o, d.lineEnd(line))
	col := 0
	for i := int(d.Lines[line]); i < o; {
		r, size := utf8.DecodeRune(d.Text[i:])
		if i+size > o {
			break
		}
		col += utf16Width(r)
		i += size
	}
	return lspPosition{Line: line, Character: col}
}

// PositionToByte is the byte offset of LSP position p. Out-of-range input is
// clamped, never rejected, since editors send stale positions: a negative
// line is offset 0, a line past the last is the end, a negative column is
// the line's start, a column past its end is its end, and a column between
// the halves of a surrogate pair is that character's start.
func (d *Document) PositionToByte(p lspPosition) uint32 {
	if p.Line < 0 {
		return 0
	}
	if p.Line >= len(d.Lines) {
		return uint32(len(d.Text))
	}
	end := d.lineEnd(p.Line)
	i, units := int(d.Lines[p.Line]), 0
	for i < end {
		r, size := utf8.DecodeRune(d.Text[i:end])
		units += utf16Width(r)
		if units > p.Character {
			break
		}
		i += size
	}
	return uint32(i)
}
