// ABOUTME: Decode reads a source perl takes as UTF-16 into UTF-8, as toke.c's swallow_bom does, and maps its bytes back.
// ABOUTME: A source perl does not decode comes back as it was; README.md's lex/ entry states the detection rule.

package lex

import (
	"bytes"
	"sort"
	"unicode/utf8"
)

// Decode is src, a whole file, as perl 5.42.0's toke.c swallow_bom reads it. A file opening with the UTF-16 byte
// order mark FF FE (little-endian) or FE FF (big-endian), or, with none, one whose first line, through the first 0A
// byte, is four bytes or more and opens xx 00 yy 00 (little-endian) or 00 xx 00 yy (big-endian), is decoded to UTF-8:
// dec is the text after the mark, and pos has len(dec)+1 entries, the offset in src of the UTF-16 character each byte
// of dec came from (every byte of a multibyte character maps to where its code units start), and of the end of the
// last. Any other src is returned as it was with a nil pos, for the caller to lex as it is.
//
// bad is -1 unless perl refuses the file: the offset in src to refuse at, with dec and pos nil. perl refuses a
// UTF-32 mark (FF FE with two NULs after it, the end of the first line counting as one, or 00 00 FE FF), a surrogate
// without its partner, and a decoded text opening with U+FEFF, which it does not take as a second mark. An odd final
// byte is dropped, as perl drops it.
func Decode(src []byte) (dec []byte, pos []int32, bad int) {
	big, skip, form := utf16Form(src)
	switch form {
	case notUTF16:
		return src, nil, -1
	case isUTF32:
		return nil, nil, 0
	}
	dec = make([]byte, 0, (len(src)-skip)*3/2)
	pos = make([]int32, 0, cap(dec)+1)
	unit := func(i int) rune {
		if big {
			return rune(src[i])<<8 | rune(src[i+1])
		}
		return rune(src[i+1])<<8 | rune(src[i])
	}
	i := skip
	for i+1 < len(src) {
		at, r := i, unit(i)
		i += 2
		if r >= 0xD800 && r <= 0xDFFF {
			if r >= 0xDC00 || i+1 >= len(src) || unit(i) < 0xDC00 || unit(i) > 0xDFFF {
				return nil, nil, at
			}
			r, i = 0x10000+(r-0xD800)<<10+unit(i)-0xDC00, i+2
		}
		n := len(dec)
		dec = utf8.AppendRune(dec, r)
		for ; n < len(dec); n++ {
			pos = append(pos, int32(at))
		}
	}
	pos = append(pos, int32(i))
	if bytes.HasPrefix(dec, []byte{0xEF, 0xBB, 0xBF}) {
		return nil, nil, int(pos[0])
	}
	return dec, pos, -1
}

const (
	notUTF16 = iota
	isUTF16
	isUTF32
)

// utf16Form is how swallow_bom reads src's first bytes: whether it is UTF-16, its byte order, and the width of the
// mark. Bytes past the first line read as NUL, as the buffer perl looks at ends in one.
func utf16Form(src []byte) (big bool, skip, form int) {
	n := len(src)
	if i := bytes.IndexByte(src, '\n'); i >= 0 {
		n = i + 1
	}
	at := func(i int) byte {
		if i < n {
			return src[i]
		}
		return 0
	}
	if n == 0 {
		return false, 0, notUTF16
	}
	switch src[0] {
	case 0xFF:
		if at(1) != 0xFE {
			return false, 0, notUTF16
		}
		if at(2) == 0 && at(3) == 0 {
			return false, 0, isUTF32
		}
		return false, 2, isUTF16
	case 0xFE:
		if at(1) == 0xFF {
			return true, 2, isUTF16
		}
	case 0xEF:
	case 0:
		if n > 3 {
			if at(1) == 0 {
				if at(2) == 0xFE && at(3) == 0xFF {
					return false, 0, isUTF32
				}
			} else if at(2) == 0 && at(3) != 0 {
				return true, 0, isUTF16
			}
		}
	default:
		if n > 3 && at(1) == 0 && at(2) != 0 && at(3) == 0 {
			return false, 0, isUTF16
		}
	}
	return false, 0, notUTF16
}

// Forward is the offset in Decode's dec of the character at offset off of the file it decoded: the first byte of dec
// whose pos is off or later, so that an offset at a character's first code unit, or the file's end, maps exactly.
func Forward(pos []int32, off int) int {
	return sort.Search(len(pos)-1, func(i int) bool { return int(pos[i]) >= off })
}
