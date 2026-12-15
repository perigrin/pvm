// ABOUTME: POD, __END__/__DATA__ and format bodies: three line-oriented modes.
// ABOUTME: All three end at a line rather than a delimiter, which is why they share a file.

package lexer

import "bytes"

// scanPod lexes a POD block: a `=word` line where a statement could start,
// through `=cut` inclusive.
//
// "Where a statement could start" is the expect state. t/base/lex.t:491-505
// puts `=pod` immediately after a line ending in `map{`, and perl accepts it
// -- measured, the map still returns 42 -- because a `{` leaves a statement
// expected (§3.1.4, XSTATE).
func scanPod(l *lexer) bool {
	if l.src[l.pos] != '=' || !l.atLineStart() {
		return false
	}
	if !l.expect.wantsTerm() {
		return false // `=` in expression position is assignment
	}
	// A directive is `=` followed by an identifier: `=pod`, `=head1`, `=cute`.
	// A bare `=` at line start is still assignment.
	if l.pos+1 >= len(l.src) || !isAsciiLetter(l.src[l.pos+1]) {
		return false
	}

	start := l.pos
	for l.pos < len(l.src) {
		lineStart := l.pos
		lineEnd := lineStart + lineLen(l.src[lineStart:])
		line := l.src[lineStart:lineEnd]
		l.pos = lineEnd
		if l.pos < len(l.src) {
			l.pos++ // the newline
		}
		if isPodCut(line) {
			l.emit(Pod, start)
			return true
		}
	}
	// POD that runs to EOF without `=cut` is still POD -- perl accepts it --
	// so this is Pod rather than UnknownRest.
	l.emit(Pod, start)
	return true
}

// isPodCut implements spec §2.5.1's three-conjunct rule: a line terminates
// POD when it starts `=cut` AND what follows is not an identifier character.
//
// t/base/lex.t:590-630 is a battery built to break a prefix match: `=cute`,
// `=cut2` and `=cut_` all look like `=cut` and none of them terminates.
// Measured -- a file whose POD opens at `=cute` and closes at a later `=cut`
// prints the statements on both sides, so `=cute` was inside the block.
func isPodCut(line []byte) bool {
	if !bytes.HasPrefix(line, []byte("=cut")) {
		return false
	}
	rest := line[len("=cut"):]
	if len(rest) == 0 {
		return true
	}
	return !isWordByte(rest[0])
}

// scanDataSection lexes `__END__` or `__DATA__` and everything after it.
//
// The rest of the file is data, not Perl. One trivia token, so the bytes
// still round-trip while nothing tries to lex `) not ( perl $$$` as code.
//
// The marker need not begin its line. toke.c ends the program at the
// keyword wherever it is read as one, so a statement may start with it
// after a `;` on the same line: measured on perl 5.44.0, `print "a\n";
// __END__ not code` prints "a" and Deparse shows the data section.
func scanDataSection(l *lexer) bool {
	if !l.atLineStart() && l.expect != XState {
		return false
	}
	// CORE::__DATA__ is the same keyword; toke.c reaches KEY___DATA__
	// through the CORE:: lookup as well.
	rest := bytes.TrimPrefix(l.src[l.pos:], []byte("CORE::"))
	prefix := len(l.src[l.pos:]) - len(rest)
	var marker []byte
	switch {
	case bytes.HasPrefix(rest, []byte("__END__")):
		marker = []byte("__END__")
	case bytes.HasPrefix(rest, []byte("__DATA__")):
		marker = []byte("__DATA__")
	default:
		return false
	}
	// The marker owns its whole line, so `__END__x` is an identifier.
	after := l.pos + prefix + len(marker)
	if after < len(l.src) && isWordByte(l.src[after]) {
		return false
	}
	// Nor is the word the keyword where perl reads it as a name: measured
	// on perl 5.44.0, `__END__::foo(1)` calls __END__::foo, `__END__ => 1`
	// quotes the word, and `__END__: print "b"` is a label. A `=>` on a
	// later line still leaves the marker data.
	rest = l.src[after:]
	if bytes.HasPrefix(rest, []byte("::")) {
		return false
	}
	if bytes.HasPrefix(bytes.TrimLeft(rest, " \t"), []byte("=>")) {
		return false
	}
	// The label's `:` may follow a blank, and only `::` straight after the
	// word is a package separator: `__END__ : print "b"` is a label, and
	// `__END__ ::foo()` the data section.
	if label := bytes.TrimLeft(rest, " \t"); len(label) > 0 && label[0] == ':' &&
		(len(rest) == 0 || rest[0] == ':' || len(label) == 1 || label[1] != ':') {
		return false
	}
	// A heredoc whose body has not started yet owns the next line, so a
	// marker after its opener is not the end of the file there: measured,
	// `print <<A; __END__` then `x` and `A` prints the body. That shape is
	// left to the code path, as it was before the mid-line marker.
	if !l.atLineStart() && len(l.pending) > 0 {
		return false
	}

	start := l.pos
	l.pos = len(l.src)
	l.emit(DataSection, start)
	return true
}

// scanFormatBody lexes the picture lines of a `format NAME =` declaration,
// ending at a lone `.` on its own line.
//
// §0.13 rank 3: 8 corpus files, 3 in T2. Spec §2.13, §2.15 item 16; perl's
// LEX_FORMLINE. The body is the same SHAPE as a heredoc -- line-oriented,
// terminated by a sentinel line -- which is why §0.13 groups them.
//
// Picture lines are not Perl. `@<<<<< @>>>>>` would otherwise lex as an
// array sigil followed by left shifts, and `$a,     $b` on the next line is
// the argument list rather than an expression.
func scanFormatBody(l *lexer) bool {
	if !l.inFormat {
		return false
	}
	l.inFormat = false
	// A `format =` with nothing after it: the declaration ended at EOF, so
	// there is no body to take. Returning true here would emit a zero-width
	// token and trip the forward-progress guard.
	//
	// Found by the fuzzer on its first run, from the seed `format =\n`, and
	// found LOUDLY rather than as a hang -- which is the entire argument for
	// making invariant 4 structural instead of relying on a timeout.
	if l.pos >= len(l.src) {
		return false
	}

	start := l.pos
	// argsNext: the line before was a picture line with a field in it, so
	// this one holds the values -- perlform's alternation of picture and
	// argument lines.
	argsNext := false
	for l.pos < len(l.src) {
		lineStart := l.pos
		lineEnd := lineStart + lineLen(l.src[lineStart:])
		line := l.src[lineStart:lineEnd]
		if trimmed := bytes.TrimLeft(line, " \t"); argsNext && bytes.HasPrefix(trimmed, []byte("{")) {
			// "The expressions may be spread out to more than one line if
			// enclosed in braces" (perlform). The block is Perl, so a
			// `.` inside it -- a nested format's own end, in
			// t/op/write.t:1938 -- is not this body's.
			lineStart = l.skipFormatArgumentBlock(lineStart + len(line) - len(trimmed))
			lineEnd = lineStart + lineLen(l.src[lineStart:])
			line = nil
		}
		l.pos = lineEnd
		if l.pos < len(l.src) {
			l.pos++
		}
		if bytes.Equal(bytes.TrimRight(line, " \t"), []byte(".")) {
			l.emit(FormatBody, start)
			return true
		}
		argsNext = !argsNext && len(line) > 0 && line[0] != '#' && bytes.ContainsAny(line, "@^")
	}
	l.emit(UnknownRest, start)
	return true
}

// skipFormatArgumentBlock lexes the braced argument block opening at open
// with a lexer of its own, and returns where its closing brace is. Its
// tokens are the body's bytes and are not emitted; the block's end is all
// the body needs.
func (l *lexer) skipFormatArgumentBlock(open int) int {
	sub := &lexer{src: l.src, pos: open, expect: XState, utf8Pragma: l.utf8Pragma, utf8Always: l.utf8Always, bytesPragma: l.bytesPragma, utf8Scoped: l.utf8Scoped, noApostropheSeparator: l.noApostropheSeparator, barewordOps: l.barewordOps}
	for sub.pos < len(sub.src) {
		scanOne(sub)
		if n := len(sub.toks); n > 0 && sub.toks[n-1].Kind == CloseBracket && len(sub.brackets) == 0 {
			return sub.toks[n-1].Start
		}
	}
	return len(l.src)
}

// noteFormat watches for the `=` that ends a `format NAME =` line, so the
// next line begins the picture body.
//
// The declaration is ordinary tokens; only what follows the newline is
// special, which is the same deferral heredocs need.
func (l *lexer) noteFormat(k Kind, start int) {
	switch {
	case k == Word && string(l.src[start:l.pos]) == "format":
		l.sawFormatWord = true
	case k == Operator && l.sawFormatWord && string(l.src[start:l.pos]) == "=":
		l.sawFormatWord = false
		l.pendingFormat = true
	case k == Whitespace || k == Comment:
		// Trivia does not end the declaration.
	case k == Word:
		// The format's name, between `format` and `=`.
	default:
		l.sawFormatWord = false
	}
}

// atLineStart reports whether the cursor is at the beginning of a line.
// POD, __END__ and format bodies are all line-oriented, so all three ask.
func (l *lexer) atLineStart() bool {
	return l.pos == 0 || l.src[l.pos-1] == '\n'
}

// lineLen returns the length of the first line in b, excluding its newline.
func lineLen(b []byte) int {
	if i := bytes.IndexByte(b, '\n'); i >= 0 {
		return i
	}
	return len(b)
}
