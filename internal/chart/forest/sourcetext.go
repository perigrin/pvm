// ABOUTME: What the oracle subject reads from source text: perl's line numbering, and whether a literal interpolates code.
// ABOUTME: perlLines follows toke.c's #line directives; interpolatesCode errs towards code, which costs a hedge.

package forest

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"tamarou.com/pvm/internal/lexer"
)

// perlLines numbers src's lines as perl does. For each physical line i
// (1-based; index 0 is unused), line[i] is the line perl records for it and
// own[i] is whether perl still attributes it to file, the path perl was
// given.
//
// A `#line N "name"` directive renumbers what follows it, and a name other
// than file moves what follows into another file -- which the oracle's
// CvFILE filter then leaves out of this file's sites. perl's lexer looks for
// one (toke.c S_incline) at the start of every line it reaches while
// skipping whitespace and comments, and at every line of POD; it never
// looks inside a string, a heredoc body or a regex. So a directive is a
// Comment token starting its line, or a line inside a Pod token.
//
// The forest's own spans stay physical: this is the oracle's numbering.
func perlLines(src []byte, file string) (line []int, own []bool) {
	starts := lineStarts(src)
	directives := map[int]string{}
	for _, tok := range lexer.Tokenize(src) {
		switch tok.Kind {
		case lexer.Comment:
			if tok.Start == 0 || src[tok.Start-1] == '\n' {
				directives[lineAt(starts, tok.Start)] = strings.TrimSuffix(string(src[tok.Start:tok.End]), "\n")
			}
		case lexer.Pod:
			at := tok.Start
			for _, text := range strings.SplitAfter(string(src[tok.Start:tok.End]), "\n") {
				if strings.HasPrefix(text, "#") {
					directives[lineAt(starts, at)] = strings.TrimSuffix(text, "\n")
				}
				at += len(text)
			}
		}
	}

	line = make([]int, len(starts)+1)
	own = make([]bool, len(starts)+1)
	n, inFile := 0, true
	for i := 1; i <= len(starts); i++ {
		n++
		line[i], own[i] = n, inFile
		if num, name, ok := lineDirective(directives[i]); ok {
			n = num - 1
			if name != "" {
				inFile = name == file
			}
		}
	}
	return line, own
}

// lineDirective reads one line as toke.c's S_incline does: `#`, optional
// blanks, `line`, at least one blank, the number, then optionally a name --
// quoted, which may hold blanks, or bare up to the next space -- and nothing
// after it but blanks. Anything else is an ordinary comment. An unclosed
// quote is part of a bare name, and `""` names no file.
func lineDirective(text string) (num int, name string, ok bool) {
	s, found := strings.CutPrefix(text, "#")
	if !found {
		return 0, "", false
	}
	s, found = strings.CutPrefix(strings.TrimLeft(s, " \t"), "line")
	if !found || s == "" || (s[0] != ' ' && s[0] != '\t') {
		return 0, "", false
	}
	s = strings.TrimLeft(s, " \t")
	digits := len(s) - len(strings.TrimLeft(s, "0123456789"))
	if digits == 0 {
		return 0, "", false
	}
	num, err := strconv.Atoi(s[:digits])
	s = s[digits:]
	if err != nil || (s != "" && !strings.ContainsRune(" \t\r", rune(s[0]))) {
		return 0, "", false
	}
	s = strings.TrimLeft(s, " \t")
	rest := ""
	if quoted, found := strings.CutPrefix(s, `"`); found && strings.Contains(quoted, `"`) {
		name, rest, _ = strings.Cut(quoted, `"`)
	} else {
		end := strings.IndexAny(s, " \t\n\r\f\v")
		if end < 0 {
			end = len(s)
		}
		name, rest = s[:end], s[end:]
	}
	if strings.TrimLeft(rest, " \t\r\f") != "" {
		return 0, "", false
	}
	return num, name, true
}

// interpolatesCode reports whether an interpolating literal's bytes hold an
// expression rather than a plain variable: a `${ ... }` or `@{ ... }` block
// around anything but a name, or a variable followed by a subscript or a
// dereferencing arrow. Measured on 5.42.0, perl reports no marker for `"$x"`,
// `"@a"`, `"${x}"` or `"$x->method"` (the arrow is text there), and the five
// markers turn up only once there is code.
//
// Deliberately conservative: `"$a[0]"` hedges though perl folds it to
// aelemfast, because a false positive costs a hedge and a false negative is silence over bytes perl found something in.
func interpolatesCode(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++ // an escaped byte is literal
		case '$', '@':
			if codeAfterSigil(s[i+1:]) {
				return true
			}
		}
	}
	return false
}

// codeAfterSigil reads what follows an interpolating `$` or `@`.
func codeAfterSigil(rest string) bool {
	rest = strings.TrimLeft(rest, "$#") // `$$r`, `$#a`, `$#{...}`
	if strings.HasPrefix(rest, "{") {
		end := matchingBrace(rest)
		if end < 0 {
			return true // unclosed: whatever it holds, it is not a name
		}
		inner := strings.TrimLeft(strings.TrimSpace(rest[1:end]), "$^")
		if inner == "" || strings.IndexFunc(inner, func(r rune) bool {
			return r != ':' && (r >= utf8.RuneSelf || !isWordByte(byte(r)))
		}) >= 0 {
			return true
		}
		rest = rest[end+1:]
	} else {
		name := len(rest) - len(strings.TrimLeft(rest, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_:"))
		if name == 0 {
			return false // `$)`, `/x$/`, `mail@`: no variable here
		}
		rest = rest[name:]
	}
	if rest != "" && (rest[0] == '[' || rest[0] == '{') {
		return true
	}
	if after, ok := strings.CutPrefix(rest, "->"); ok && after != "" &&
		strings.ContainsRune("[{@$%", rune(after[0])) {
		return true
	}
	return false
}

// matchingBrace returns the index of the `}` closing the `{` at s[0], or -1.
func matchingBrace(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}
