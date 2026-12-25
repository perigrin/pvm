// ABOUTME: The position-dependent scanners: variables, words, numbers, and the ambiguous punctuation.
// ABOUTME: What / < & and x mean depends on the expect state, which is why they live together.

package lexer

import (
	"bytes"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// scanVariable lexes a sigil and its name.
//
// The `$#` forms are the trap this exists for, and t/base/lex.t line 10 is
// the canonical case. Measured with B::Concise:
//
//	$ perl -MO=Concise,-exec -e '$x = $#[0];'
//	3  <#> aelemfast[*#] s
//
//	$ perl -e '@# = (42); print $#[0]'
//	42
//
// So `$#[0]` is element 0 of the array `@#`: the sigil is `$`, the NAME is
// `#`, and `[0]` is an ordinary subscript. It is NOT "$# followed by a
// subscript" -- there is no last-index term in it at all. The spec's gloss
// and this issue's own text both said otherwise, and both were wrong.
//
// The contrast: `$#x` IS last-index-of-@x, one lexeme. Same two opening
// bytes; what follows decides.
func scanVariable(l *lexer) bool {
	start := l.pos
	c := l.src[l.pos]
	if c != '$' && c != '@' && c != '%' {
		return false
	}

	// `%` and `@` are only sigils in term position; in operator position
	// they are modulus and... also `@` is never an operator, but `%` is, and
	// dispatching on position here is what keeps `$a % $b` from lexing as a
	// hash.
	if c == '%' && !l.expect.wantsTerm() && !l.containerTypeSigil() {
		return false
	}

	l.pos++
	// A sigil that ends the file has no name: perl 5.42 says "syntax error
	// at EOF" for `$`, `@` and `%`. Lexed as a Variable it reads back as one
	// once anything follows it -- `$;` is the subscript separator.
	if l.pos >= len(l.src) {
		l.emit(Error, start)
		return true
	}
	if l.bareSignatureSigil(start) {
		l.emit(Variable, start)
		return true
	}

	// `$#` is either last-index (`$#name`, `$#{...}`, `$#$ref`, `$#+`) or the
	// variable named `#`. toke.c's test is the byte after it:
	//
	//	if (   s[1] == '#'
	//	    && (   isIDFIRST_lazy_if_safe(s+2, PL_bufend, UTF)
	//	        || memCHRs("{$:+-@", s[2])))
	//
	// `+`, `-` and `@` are one-byte punctuation names -- `$#+` is the last
	// index of @+, measured `2` after `"ab" =~ /(a)(b)/` on 5.42.0 -- and
	// `:` begins a package-qualified one, `$#::x`. Anything else, `[`
	// included, means the name is `#`.
	if c == '$' && l.src[l.pos] == '#' {
		l.pos++
		if l.pos < len(l.src) {
			switch b := l.src[l.pos]; {
			case b == '+' || b == '-' || b == '@':
				l.pos++
			case b == '*' && l.expect == XPostDeref:
				// `$r->$#*`, the postfix last index: the star closes the
				// dereference as it does in `->@*`.
				l.pos++
			case b == '{' && !l.bracedNameFollowsAt(l.pos):
				// `$#{ EXPR }`: scan_ident finds no name, so yyl_dollar
				// emits PREREF(DOLSHARP) and the block is lexed as code,
				// as for `${ EXPR }` (-DT on `$#{ ["}"] }`, perl 94e50866).
				l.emit(DerefSigil, start)
				return true
			case isWordByte(b) || b == '{' || b == '$' || b == ':':
				l.scanVarName()
			}
		}
		l.emit(Variable, start)
		return true
	}

	// A POSTFIX SLICE: `$r->@[0,1]`, `$r->%{'a'}`. The sigil is the whole
	// token and the bracket after it is an ordinary opener, so it reaches
	// the bracket stack.
	//
	// Without this the sigil scanner took `@[` as a punctuation variable
	// named `[`. No opener was ever pushed, and the matching `]` then popped
	// whatever was underneath -- corrupting the stack for the rest of the
	// file, which is why a brace much later in postderef.t was misread.
	//
	// `@*` and `%*` are NOT this case: there the star IS the whole
	// dereference and one Variable token is right. Measured:
	//
	//	$ perl -MO=Deparse -e 'my $r=[1,2,3]; my @s = $r->@[0,1]; my @t = $r->@*;'
	//	my(@s) = @$r[0, 1];
	//	my(@t) = @$r;
	if l.expect == XPostDeref && (l.src[l.pos] == '[' || l.src[l.pos] == '{') {
		l.emit(Variable, start)
		return true
	}

	// A sigil applied to an EXPRESSION is its own token, and the expression
	// after it is lexed normally so the parser can read it.
	//
	// `${EXPR}` and `$$x` are the two shapes. Consuming them here produced
	// one Variable token spanning the whole form, and the parser then made a
	// childless leaf of it -- no interior, so nothing inside was reachable.
	if l.startsDerefExpression() {
		l.emit(DerefSigil, start)
		return true
	}

	// Whitespace and comments may stand between a sigil and its NAME, as
	// they may before a deref's brace: scan_ident runs skipspace first.
	// Measured on 5.42.0, `my $ bits = 1` declares $bits, and a `$` then a
	// comment then `b` on the next line declares $b. The token keeps the bytes between, so the source
	// round-trips. Without a name after them, the space is not reached
	// across -- scanVarName's one-byte punctuation rule stands.
	// A braced NAME after spaces the same way: `$ {^XY}` is `${^XY}` and
	// `$ { foo }` is `$foo`, measured on 5.42.0. startsDerefExpression has
	// already declined it as an expression.
	if brace := skipBlanks(l.src, l.pos); brace > l.pos && brace < len(l.src) &&
		l.src[brace] == '{' && l.bracedNameFollowsAt(brace) {
		l.pos = brace
		l.scanVarName()
		l.emit(Variable, start)
		return true
	}

	if name := l.nameAfterSpace(l.pos); name > l.pos {
		l.pos = name
		l.scanVarName()
		l.emit(Variable, start)
		return true
	}

	// Whitespace is no name: past it, perl takes one punctuation byte, so
	// `print $ ;` and `$` then a newline then `;` are each `$;` on 5.44.0.
	// Not across a newline a heredoc body starts after, and with nothing
	// there the sigil stands alone, as at EOF: FuzzParser's `<<0%$` took
	// the newline as a name, and the body after it re-read differently.
	if isSpace(l.src[l.pos]) {
		j := l.pos
		for j < len(l.src) && isSpace(l.src[j]) && (l.src[j] != '\n' || len(l.pending) == 0) {
			j++
		}
		if j < len(l.src) && !isSpace(l.src[j]) && l.src[j] < utf8.RuneSelf && !isWordByte(l.src[j]) && !byteIn(l.src[j], "{#") {
			l.pos = j + 1
			if l.src[j] == '^' && l.pos < len(l.src) && isControlVar(l.src[l.pos]) { // `$ ^R`
				l.pos++
			}
			l.emit(Variable, start)
			return true
		}
		l.emit(Error, start)
		return true
	}

	l.scanVarName()
	l.emit(Variable, start)
	return true
}

// skipBlanks returns the index of the first byte at or after i that is not
// a space or a tab.
func skipBlanks(src []byte, i int) int {
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	return i
}

// nameAfterSpace returns where an identifier starts after the whitespace and
// comments from i, or i when no whitespace or comment is there or no name
// follows them.
func (l *lexer) nameAfterSpace(i int) int {
	j := i
	for j < len(l.src) {
		switch c := l.src[j]; {
		// Not across a newline a heredoc body starts after.
		case c == '\n' && len(l.pending) > 0:
			return i
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			j++
		// skipspace runs only when a space follows the sigil, so a `#`
		// touching it is no comment: FuzzParser's `<<0%%#x` + newline took
		// `#x` and the next line as the name, and the body began a line late.
		case c == '#' && j == i:
			return i
		case c == '#':
			for j < len(l.src) && l.src[j] != '\n' {
				j++
			}
		default:
			if j == i {
				return i
			}
			r, _ := utf8.DecodeRune(l.src[j:])
			if identStart(r, l.utf8Pragma) || c >= '0' && c <= '9' && l.sigDepth != 1 { // `% 2` is %2 on 5.42.0; a signature element takes no digits
				return j
			}
			return i
		}
	}
	return i
}

// startsDerefExpression reports whether the sigil at l.pos-1 is applied to an
// expression rather than to a name. l.pos is just past the sigil.
//
// Two forms qualify, and each has a near neighbour that does NOT:
//
//	${ $h->{k} }   expression      vs  ${name}  a NAME in braces
//	$$x            deref of $x     vs  $$       the process id
//
// The brace case is decided by what follows it: an identifier that runs to
// the closing brace is a name, anything else is an expression. The sigil case
// is decided by what follows the SECOND sigil: a name makes it a dereference,
// nothing makes it the punctuation variable `$$`.
func (l *lexer) startsDerefExpression() bool {
	if l.pos >= len(l.src) {
		return false
	}

	// Whitespace may stand between the sigil and the brace. `$ {*$glob}{Keys}`
	// is a real form and appears in the corpus; checking the byte immediately
	// after the sigil missed it, and the sigil then fell back to the
	// swallowing path it was meant to replace. Measured on perl 5.42.0:
	//
	//	$ perl -e 'use Symbol qw(gensym); my $g = gensym();
	//	           $ {*$g}{K} = 5; print $ {*$g}{K};'
	//	5
	brace := l.pos
	for brace < len(l.src) && (l.src[brace] == ' ' || l.src[brace] == '\t') {
		brace++
	}
	if brace < len(l.src) && l.src[brace] == '{' {
		return !l.bracedNameFollowsAt(brace)
	}

	// `$$x` and `@$x` are dereferences; a bare `$$` is the pid, and
	// `$$ref[0]` is still a dereference of `$ref`. A second sigil with a
	// NAME after it is the whole rule -- with nothing after it there is
	// nothing to dereference.
	// Spaces may stand before the second sigil too: measured on 5.42.0,
	// `$ $name1` is `$$name1` and `@ $r` is `@$r`.
	if brace >= len(l.src) || l.src[brace] != '$' {
		return false
	}
	next := brace + 1
	return next < len(l.src) &&
		(isWordByte(l.src[next]) || l.src[next] == '{' || l.src[next] == '$')
}

// bracedNameFollowsAt reports whether `{` at brace opens a plain NAME, as in
// `${foo}` -- an identifier, optionally spaced, then the closing brace.
//
// Anything else is an expression: `${$x}`, `${ $h->{k} }`, `@{[ 1, 2 ]}`.
func (l *lexer) bracedNameFollowsAt(brace int) bool {
	// Any whitespace, as skipspace takes it: perl 5.44.0 deparses `${0\r}`
	// and `${ x` + newline + `}` as `$0` and `$x`, and FuzzParser's
	// `(${0\r},,)`, read as a deref, canon'd differently. Not across a
	// newline a heredoc body starts after.
	blank := func(c byte) bool { return isSpace(c) && (c != '\n' || len(l.pending) == 0) }
	i := brace + 1
	for i < len(l.src) && blank(l.src[i]) {
		i++
	}

	// `${^TEST}`, `${^TAINT}`, `${^UNICODE}` -- the caret control variables
	// are NAMES, and the caret is part of the name rather than an operator.
	// Splitting one into a sigil and an expression made `^TEST` a term the
	// parser had to guess at, which is what TestLexDotTGoldenStream caught.
	caret := i < len(l.src) && l.src[i] == '^'
	if caret {
		i++
		// A caret, one of [ ] \ ^ ?, then word characters, as scan_ident: `${^^}`, `$#{^[}`, `${^^x}`.
		if i < len(l.src) && strings.IndexByte("[]\\^?", l.src[i]) >= 0 {
			i++
		} else if i < len(l.src) && isWordByte(l.src[i]) && !isControlVar(l.src[i]) {
			return false // perl -c refuses `${^r}` and `${^1}`
		}
	}

	// The name is scan_ident's identifier, package separators included
	// (`${x::y}`, `$#{x'y}`); a leading `::` opens a block there (`${::x}`).
	// A caret name is word characters only: perl -c refuses `${^W::x}`.
	nameStart := i
	if !caret && i < len(l.src) && l.src[i] != ':' {
		save := l.pos
		l.pos = i
		l.scanIdentRunes()
		i, l.pos = l.pos, save
	}
	for i < len(l.src) && isWordByte(l.src[i]) { // a digit name, `${1}`
		i++
	}
	if i == nameStart && !caret { // a bare caret is the variable `^` (perl -c accepts `$#{^}`, `${ ^ }`)
		return false
	}
	for i < len(l.src) && blank(l.src[i]) {
		i++
	}
	return i < len(l.src) && l.src[i] == '}'
}

// scanVarName consumes an identifier, a punctuation variable, or a braced
// name after a sigil; every caller has already ruled out a braced name the
// file ends inside.
func (l *lexer) scanVarName() {
	if l.pos >= len(l.src) {
		return
	}
	switch c := l.src[l.pos]; {
	case c == '\'':
		// `$'` is the postmatch variable: the apostrophe is the whole name
		// -- unless an identifier start follows, when it is the old package
		// separator naming main. toke.c's parse_ident takes it at the first
		// position as at any other; measured, `$main::b = 5; print $'b`
		// prints 5. So comp/package.t:17's `$'b` is `$main::b`.
		//
		// Only while feature apostrophe_as_package_separator is on, as for
		// the interior separator in scanIdentRunes. From the 5.41 bundle
		// `$'b` is `$'` and a bareword, a syntax error in every spelling but
		// a repeat: `use v5.42; $'x3` deparses as `$' x 3`.
		l.pos++
		if l.pos < len(l.src) && !l.noApostropheSeparator {
			r, _ := utf8.DecodeRune(l.src[l.pos:])
			if identStart(r, l.utf8Pragma) {
				l.scanIdentRunes()
			}
		}
	case c == ':' && l.leadingPackageSeparator():
		// `$::x` is `$main::x`. scanIdentRunes requires a leading identifier
		// byte and `:` is not one, so this lexed as `Variable("$:")` -- a
		// punctuation variable named `:` -- followed by stray tokens. A
		// plausible wrong answer rather than an error, which is why nothing
		// caught it.
		//
		// Measured: `our $x = 5; print $::x` prints 5.
		//
		// `$:` ALONE is a real punctuation variable, the format line-break
		// set, so the two colons and a name after them are all required --
		// see leadingPackageSeparator.
		l.pos += 2
		l.scanIdentRunes()
	case c >= '0' && c <= '9':
		// A digit name is the whole run of digits: scan_ident's parse_ident
		// runs with STOP_AT_FIRST_NON_DIGIT. Measured on 5.42.0, `@119797`
		// is one array and `$10` the tenth capture.
		for l.pos < len(l.src) && l.src[l.pos] >= '0' && l.src[l.pos] <= '9' {
			l.pos++
		}
	case l.scanIdentRunes():
		// Consumed by the identifier scanner, which handles both package
		// separators and the utf8-widened class.
	case c == '{':
		// A braced NAME: `${name}`, `${^TAINT}`. Reached only when
		// startsDerefExpression has already declined, so the braces here are
		// punctuation around an identifier and the match can be shallow.
		depth := 0
		for l.pos < len(l.src) {
			if l.src[l.pos] == '{' {
				depth++
			} else if l.src[l.pos] == '}' {
				depth--
				l.pos++
				if depth == 0 {
					return
				}
				continue
			}
			l.pos++
		}
	case c == '^' && l.caretNameFollows():
		// A caret control variable: `$^O`, `$^W`, `$^_`. The caret and the
		// character after it are ONE name, which is the same rule
		// bracedNameFollowsAt already applies to `${^TAINT}` -- the braced
		// spelling was repaired when TestLexDotTGoldenStream caught
		// `${^TEST}` splitting, and this bare one was left behind.
		//
		// Without this the punctuation-variable case below took one byte,
		// so `$^O` lexed as `Variable($^)` and a separate `Word(O)`. Most
		// spellings still yielded a parseable tree -- `my $x = $^O;`
		// canonicalised to `$^;O()` with Unknown=0 -- so no node count
		// reported it.
		//
		// Measured: `perl -MO=Deparse -e 'my $x = $^O;'` -> `my $x = $^O;`
		l.pos += 2
	case c == '$':
		// `$$` followed by a name is a dereference -- `$$ref`, `@$ref` --
		// and otherwise it is the process id, a whole name on its own.
		// toke.c's scan_ident takes the dereference only when an identifier
		// start, a digit, another `$`, a `{` or `::` follows:
		//
		//	if (*s == '$' && s[1]
		//	    && (   isIDFIRST_lazy_if_safe(s+1, PL_bufend, is_utf8)
		//	        || isDIGIT_A((U8)s[1]) || s[1] == '$' || s[1] == '{'
		//	        || memBEGINs(s+1, ..., "::")) )
		//
		// Recursing unconditionally took the NEXT byte as a punctuation name,
		// so `$$,`, `$$;`, `$$)` and even `$$ ` each lexed as one variable
		// that swallowed a comma, a terminator, a closer or a space.
		// Measured, `my @a = ($$, 1)` has two elements.
		l.pos++
		if l.pos < len(l.src) {
			n := l.src[l.pos]
			if isWordByte(n) || n == '$' || n == '{' ||
				n == ':' && l.pos+1 < len(l.src) && l.src[l.pos+1] == ':' {
				l.scanVarName()
			}
		}
	default:
		// A punctuation variable: $_, $0, $!, $@, $/ and the rest. One byte.
		l.pos++
	}
}

// caretNameFollows reports whether the `^` at the cursor begins a caret
// control variable rather than standing as the punctuation variable `$^`.
//
// A character must follow, and it must be one perl folds into the name.
// Measured on perl 5.42.0 by compiling `my $x = $^C;` for every C:
//
//	$^A .. $^Z   compile     every uppercase letter
//	$^_  $^^     compile
//	$^[          compiles    the caret form of a control character
//	$^a .. $^z   Bareword found where operator expected
//	$^0 .. $^9   Number found where operator expected
//
// So a LOWERCASE letter is not part of the name -- perl reads `$^` and then a
// bareword. Digits behave the same. The rule is therefore toke.c's
// isCONTROLVAR, the uppercase range plus one of `[ \ ] ^ _ ?` (perl -c at
// 94e50866 accepts `$^]`, `$^\` and `$^?` too), not "any identifier byte":
// widening it to the identifier class would swallow the word after a bare `$^`.
//
// `$^` ALONE is real -- the format top-of-page name -- which is why the
// character after the caret is required. This is the same shape as
// leadingPackageSeparator below, where `$:` alone is also a real variable.
func (l *lexer) caretNameFollows() bool {
	if l.pos+1 >= len(l.src) {
		return false
	}
	return isControlVar(l.src[l.pos+1])
}

// isControlVar is toke.c's isCONTROLVAR: the byte after a caret that makes
// one control character of the two, as in `$^R`, `$^?` and `*^]`.
func isControlVar(c byte) bool {
	return c >= 'A' && c <= 'Z' || byteIn(c, "[\\]^_?")
}

// leadingPackageSeparator reports whether `::` at the cursor introduces a
// package-qualified name, as the `$::x` shorthand for `$main::x`.
//
// Both colons AND a name are required. `$:` is the format line-break
// variable and `$::` with nothing after it is not a name perl accepts, so
// taking either would trade one wrong answer for another.
func (l *lexer) leadingPackageSeparator() bool {
	if l.pos+1 >= len(l.src) || l.src[l.pos+1] != ':' {
		return false
	}
	// TWO COLONS ARE ENOUGH, and nothing after them needs checking.
	//
	// This used to require a word byte at pos+2, which admitted `$::x` and
	// refused the BARE main stash -- `$::{n}`, `%::`, `@::`. There the package
	// name is empty and the name ends AT the second colon, so there is no word
	// byte to find, and requiring one let `$:` (a real punctuation variable,
	// the format line-break set) take the first colon and stranded the second
	// as an Operator: `$::{n}` lexed as `Variable($:) Operator(:) ...`.
	//
	// Measured 5.42.0 -- all three are the main stash:
	//
	//	perl -MO=Deparse -e 'our $n = 5; my $r = $::{n};'
	//	  ->  my $r = $main::{'n'};
	//	perl -MO=Deparse -e 'my @k = keys %::;'
	//	  ->  my(@k) = keys %main::;
	//	perl -e 'print exists $::{STDOUT} ? "yes" : "no"'   ->  yes
	//
	// `$main::{n}` and `$Pkg::{n}` were already right, so only the empty
	// package name was affected -- one spelling of a rule repaired and its
	// sibling left, the same shape as `${^TAINT}` being right while `$^O` was
	// wrong.
	//
	// A first fix listed the openers `{ [ :` and still left `keys %::;`
	// refusing, because a `;` ends the name as surely as a subscript does.
	// Inverting that to "anything but a word byte" then made both branches
	// unconditional, which is the measurement's real answer: a scalar named
	// `$:` cannot be followed by a second colon and still be `$:`, so the
	// second colon alone settles it.
	//
	// `$:` ALONE still stays one token, because this guard is never reached
	// without that second colon.
	return true
}

// scanWord lexes a bareword or keyword.
//
// Whether a word is a keyword, a function name or a bareword string cannot be
// decided here -- it needs the symbol table and the parser -- so the lexer
// reports Word and leaves the classification alone.
func scanWord(l *lexer) bool {
	start := l.pos
	// The repeat operator touching its count: `"ab"x4` is `x` then `4`.
	// toke.c splits it before keyword lookup, in operator position only:
	//
	//	case 'x':
	//	    if (isDIGIT(s[1]) && PL_expect == XOPERATOR) {
	//	        s++;
	//	        Mop(OP_REPEAT);
	//	    }
	//
	// Before keyword lookup, so no declaration changes it: measured on
	// 5.42.0, `sub x4 {9} my $x = "ab" x4;` still repeats. The count is left
	// for scanNumber.
	if l.expect == XOperator && l.src[start] == 'x' &&
		start+1 < len(l.src) && l.src[start+1] >= '0' && l.src[start+1] <= '9' {
		l.pos++
		l.emit(Word, start)
		return true
	}
	if !l.scanIdentRunes() {
		return false
	}
	l.keywordBeforeApostrophe(start)
	l.takeRepeatAssign(start)
	// `use utf8` widens the class for everything after it, so the pragma has
	// to be noticed as it is lexed rather than in a prepass.
	l.notePragma(start)
	l.emit(Word, start)
	return true
}

// keywordBeforeApostrophe ends a word at an apostrophe that follows a
// keyword: the apostrophe opens a string there. toke.c's yyl_keylookup scans
// the first word WITHOUT package parts and looks it up; only a non-keyword
// goes on to yyl_just_a_word, where `'` joins a package name. So `print'x'`
// prints and `eval'f()'` evals, while `foo'bar` is `foo::bar`. A `::` comes
// first in toke.c too, so a word already qualified with one is left alone.
func (l *lexer) keywordBeforeApostrophe(start int) {
	word := string(l.src[start:l.pos])
	i := strings.IndexByte(word, '\'')
	if i <= 0 || strings.Contains(word[:i], "::") || !perlKeywords[word[:i]] {
		return
	}
	l.pos = start + i
}

// takeRepeatAssign extends a just-scanned `x` into the `x=` operator.
//
// `x=` is the thirteenth compound assignment and the ONLY one perl spells
// with a letter; the other twelve are punctuation, so the operator scanner
// that forms `+=` and `.=` from punctuation runs never reaches this one.
// Measured before this existed, `$t x= 2` lexed as `Word(x) Operator(=)` --
// a Word where an operator belongs, which the parser reported as
// trailing_tokens.
//
// The kind stays WORD, which the caller's emit supplies. That is the kind
// this lexer gives every word-shaped operator (`x`, `cmp`, `and`), and the
// glossary's `word-shaped operator` category is Word plus
// `parse.IsWordShapedOperator` -- which already answers yes for `x=`, reading
// it out of the precedence table at level 9. A Word also leaves a TERM
// expected, which is what an operator wants next.
//
// OPERATOR POSITION ONLY, and the fat comma is why. Measured 5.42.0:
//
//	$ perl -MO=Deparse -e 'my %h = (x=>1);'          my(%h) = ('x', 1);
//	$ perl -MO=Deparse -e 'my $t; my @a=($t x=> 2);' syntax error near "$t x"
//
// In term position `x=>1` is the autoquoted bareword `x` and a `=>`; in
// operator position perl has already formed `x=` and the `>` is then junk,
// which is what the error reports. So the expect state decides, exactly as
// it decides `/` and `<`, and no `=>` exclusion is needed on top of it.
//
// ONE `=`, never two. Measured, `x==` is a syntax error and `x=~ 3` applies
// `x=` to `~3`:
//
//	$ perl -e 'my $s="ab"; $s x=~ 3;'  ->  $s x= 18446744073709551612
//
// Both readings are perl having formed `x=` and lexed the rest separately,
// so the scanner stops after the first `=`.
//
// EXACTLY the word `x`. `$t xx= 2` is the identifier `xx`, and `$tx= 2` is
// the variable `$tx` -- scanVariable claims that one before this is reached.
func (l *lexer) takeRepeatAssign(start int) {
	if l.expect.wantsTerm() {
		return
	}
	if l.pos != start+1 || l.src[start] != 'x' {
		return
	}
	if l.pos >= len(l.src) || l.src[l.pos] != '=' {
		return
	}
	l.pos++
}

// scanVString lexes the `v`-prefixed spelling of a v-string: `v65.66.67`.
//
// It runs BEFORE scanWord, because `v65` is a legal identifier and the word
// scanner claimed it -- leaving `Word(v65) Operator(.) Number(66.67)`, a
// concatenation of a bareword with a number where perl has one string. The
// parser cannot see that: it receives a valid expression and returns no
// Unknown node.
//
// ONE DOT is enough when the `v` is there, and that asymmetry is the whole
// rule. Measured 5.42.0, the same single dot lands in two categories and
// the prefix is the only difference:
//
//	$ perl -e 'my $v = v5.36; print length($v)'   2
//	$ perl -e 'print 5.36'                        5.36
//
// Two characters, so `v5.36` is a string of ordinals; bare `5.36` is the
// float it looks like, which is why `scanNumber` still needs two dots and
// this needs one.
//
// A dot is STILL required. Perl reads bare `v5` as a v-string too --
// measured, `length(v5)` is 1 -- but `v5` with no dot is also an ordinary
// identifier here, and claiming it would take every `v`-plus-digits
// bareword with it. That is a third gap, not this one. After the module of a
// `use` or `no` it is the version (see afterUseModule).
//
// LOWERCASE ONLY, and an earlier revision accepted `V` as well. Measured
// on 5.42.0, capital V is never a v-string:
//
//	$ perl -e 'my $v = V5.36; print "[$v]"'
//	[V536]
//	$ perl -Mstrict -e 'my $v = V5.36; print $v'
//	Bareword "V5" not allowed while "strict subs" in use
//	$ perl -e 'use V5.36; print "ok"'
//	Can't locate V5.pm in @INC
//
// `V5.36` is the bareword `V5` concatenated with `.36`, and `use V5.36`
// LOADS A MODULE. Accepting it here made `noteSignatures` read a module
// load as a feature-gating version and turn signatures on -- the silent
// change of meaning this scanner exists to get right.
func scanVString(l *lexer) bool {
	if l.src[l.pos] != 'v' {
		return false
	}
	if l.sawPackageName && l.attrArgDepth == 0 {
		return scanStrictVString(l)
	}
	if !l.expect.wantsTerm() && l.attrArgDepth == 0 {
		return false
	}
	start := l.pos
	l.pos++
	if l.pos >= len(l.src) || !isDigit(l.src[l.pos]) {
		l.pos = start
		return false
	}
	dots := l.scanNumberRun()
	// A dot with no digit after it is not the v-string's: `v10.v257` is
	// `v10 . v257`, measured on 5.42.0 to deparse as "\n\x{101}".
	if l.src[l.pos-1] == '.' {
		l.pos--
		dots--
	}
	if dots < 1 && !(oneVString.Match(l.src[start:]) && l.afterUseModule(len(l.toks))) {
		l.pos = start
		return false
	}
	l.emit(Quote, start)
	return true
}

// oneVString is a v-string of one part where toke.c's S_force_version takes it: `use Foo v1 'a';`, not `use Foo v1, 2;`.
var oneVString = regexp.MustCompile(`^v[0-9][0-9_]*([\s\v;{}]|$)`)

// afterUseModule reports whether the last significant token before toks[i] is the module name of a `use` or `no`.
func (l *lexer) afterUseModule(i int) bool {
	name := l.significantBefore(i)
	if name < 1 || l.toks[name].Kind != Word {
		return false
	}
	kw := l.significantBefore(name)
	return kw >= 0 && l.toks[kw].Kind == Word &&
		(string(l.src[l.toks[kw].Start:l.toks[kw].End]) == "use" || string(l.src[l.toks[kw].Start:l.toks[kw].End]) == "no")
}

// strictVString is a dotted version as prescan_version (vutil.c) reads one
// strictly.
var strictVString = regexp.MustCompile(`^v(0|[1-9][0-9]*)(\.[0-9]{1,3}){2,}([\s;:{}]|$)`)

// scanStrictVString lexes the version after a package or class name, which
// toke.c's force_strict_version forces: `package Foo v1.2.3;`. One it refuses
// is left to the scanners after it.
func scanStrictVString(l *lexer) bool {
	m := strictVString.FindSubmatchIndex(l.src[l.pos:])
	if m == nil {
		return false
	}
	start := l.pos
	l.pos += m[6] // up to the byte after it
	l.emit(Quote, start)
	return true
}

// isDigit reports whether c is an ASCII decimal digit.
func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// startsLeadingDecimal reports whether the cursor sits on a `.` that
// begins a numeric literal written with no digit before the point.
//
// Two conditions, and POSITION is the load-bearing one. A digit must
// follow, so `.` alone and `..` are untouched -- but a digit following is
// not sufficient, because `$a .5` is concatenation. Measured 5.42.0, the
// same four bytes parse two ways with nothing but context between them:
//
//	my $r = $a .5;     ->  my $r = $a . '5';    concatenation
//	print $a .5        ->  print $a 0.5;       filehandle and a number
//
// The second prints nothing, because `$a` lands in print's filehandle
// slot. So the rule is the expect state, the same mechanism §3.2 uses for
// a leading `%`, `<`, `&` and `/`: where a TERM is expected nothing else
// can start with a dot, and where an OPERATOR is expected a dot is
// concatenation regardless of what follows.
// ONE version-string exception survives, measured rather than defensive
// and found by a test rather than anticipated. It was TWO until
// `scanVString` began claiming a one-dot `v5.36` whole; the paragraphs
// below record which one went and why, because a count in a header that
// disagrees with the code beneath it is how a comment starts lying.
//
// `use v5.36` USED TO reach here with a term expected and a digit
// following, because `v5` lexed as an ordinary Word -- so without the
// first guard the `.36` became one Number and `pendingVersionMajor` never
// saw the Operator it reassembles the version from. The feature bundle
// then did not turn on, which silently changes what the rest of the file
// means: `use v5.36` enables signatures, and `sub g ($a, $b)` is a
// PROTOTYPE without it.
//
// It no longer reaches here. `scanVString` claims ONE dot as of 01a0dc26,
// so `v5.36` is one Quote before the number scanner sees a dot at all,
// and the guard below has no caller left that needs it: measured, both
// `internal/lexer` and `internal/parse` stay green without it. It is kept
// for one commit rather than deleted in the same change that stranded it,
// the way `continuesVersionString`'s Number branch was.
//
// `require(v5.5.630)` needs the second. `pendingVersionMajor` clears on
// the Number it pairs with, so by the third part it is already zero and
// the first guard no longer applies. What rules it out is that the
// previous token is a Number with no space before the dot: a v-string's
// parts are adjacent, and a leading decimal never follows a number
// directly. `(1,.5)` is a real leading decimal and its previous token is
// the comma, not the 1.
func startsLeadingDecimal(l *lexer) bool {
	return l.src[l.pos] == '.' &&
		l.expect.wantsTerm() &&
		!continuesVersionString(l) &&
		l.pos+1 < len(l.src) &&
		isDigit(l.src[l.pos+1])
}

// continuesVersionString reports whether the dot at the cursor separates
// two parts of a v-string such as `v5.36` or `v5.5.630`.
//
// ADJACENCY is the whole rule: a v-string's parts touch, so the token
// before the dot ends exactly where the dot begins. `(1,.5)` is a real
// leading decimal and the token before its dot is the comma; `5 . .5`
// has a space. Neither is adjacent to a digit-bearing token.
//
// The predecessor is a WORD, and only a word. An earlier revision also
// accepted a `Number`, because the two dots of `v5.5.630` had different
// predecessors when that run arrived as three tokens. `scanVString` now
// claims a two-dot run whole, so nothing reaches a second dot here:
// measured, `foo.5.6` lexes as `Word(foo) Quote(.5.6)` and
// `v5.5.630` as one `Quote`.
//
// The Number branch was deleted rather than left with a comment
// promising a test, which is what it had become -- its only witness was
// the `v5.5.630` row in `scanrows_test.go`, and that row now exercises
// `scanVString` instead. Deleting it changes no suite: `internal/lexer`
// and `internal/parse` are green without it.
//
// Checking `pendingVersionMajor` instead would still be wrong, for the
// original reason: it would miss every v-string outside a `use`, because
// `noteSignatures` returns early unless a `use` is pending, so
// `require(v5.5.630)` never sets it.
func continuesVersionString(l *lexer) bool {
	if len(l.toks) == 0 {
		return false
	}
	prev := l.toks[len(l.toks)-1]
	if prev.End != l.pos {
		return false
	}
	if prev.Kind != Word {
		return false
	}
	_, ok := versionPrefix(string(l.src[prev.Start:prev.End]))
	return ok
}

// scanNumber lexes an integer or float literal, or the v-string that a
// second decimal point turns the same digits into. The exotic forms --
// `0x_1234`, `0x0p0` -- are §0.13 rank 9 and belong to a later issue; this
// covers what the M0 corpus reaches.
//
// DOT COUNTING is what separates the two kinds, and it cannot be decided
// before the run has been scanned: `65.66` is a float and `65.66.67` is the
// three-character string `ABC`, and they are the same bytes up to the second
// point. Measured 5.42.0:
//
//	$ perl -e 'my $n = 65.66; print $n'          65.66
//	$ perl -e 'my $v = 65.66.67; print $v'       ABC
//	$ perl -e 'my $x = 5.42.0; print $x+0'       0
//
// The last is the category claim: perl holds a string of ordinals, so `+0`
// is 0 rather than 5.42. GLOSSARY.md records the decision under "numeric
// literal" -- a v-string is not in that category.
func scanNumber(l *lexer) bool {
	c := l.src[l.pos]
	if !isDigit(c) && !startsLeadingDecimal(l) {
		return false
	}
	start := l.pos
	// Digits after a sub's sigil are its name, as `$0`'s are a
	// variable's: perl 5.44.0 compiles `goto&0` and `&0` as calls of the sub
	// named `0`. Read as a number, `goto&0` was `goto &` and then `0`. A
	// longer name may not start with `0`: `&01` is "Numeric variables with
	// more than one digit may not start with '0'", so it stays a refusal.
	if l.afterFuncSigil() {
		end := start
		for end < len(l.src) && isDigit(l.src[end]) {
			end++
		}
		if c != '0' || end-start == 1 {
			l.pos = end
			l.emit(Word, start)
			return true
		}
	}
	dots := l.scanNumberRun()
	// One dot is a float; two make a v-string, which this lexer spells as a
	// Quote because that is its kind for a string. `internal/conformance/
	// categories.go` reads a Quote with no operator name as the glossary's
	// "string literal", and `v` is not a quote-operator name.
	if dots >= 2 {
		l.emit(Quote, start)
		return true
	}
	l.emit(Number, start)
	return true
}

// scanNumberRun advances the cursor over one numeric run and reports how
// many decimal points it contained.
//
// Shared with scanVString, which differs only in the `v` it consumes first.
func (l *lexer) scanNumberRun() int {
	dots, exponent := 0, false
	start := l.pos
	// A RADIX PREFIX rules the exponent sign out, because `e` is a hex
	// digit there rather than an exponent marker. Measured 5.42.0:
	// `print 0x1e-1` is 29, so that `-` is subtraction.
	hex := l.pos+1 < len(l.src) && l.src[l.pos] == '0' &&
		(l.src[l.pos+1] == 'x' || l.src[l.pos+1] == 'X')
	// Octal too, spelled `0o17`, `017` or `0_17`: `01.1p0` is an octal
	// float, and so is `0_.4p1`, which perl 5.44.0 prints as 1.
	radix := hex || l.pos+1 < len(l.src) && l.src[l.pos] == '0' &&
		(byteIn(l.src[l.pos+1], "bBoO_") || isDigit(l.src[l.pos+1]))
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		switch {
		case c == '.':
			// A DOUBLE dot is the range operator, not part of the literal.
			// `1..5` is three tokens; consuming the dots gave one
			// Number("1..5") and the range was gone before the parser saw
			// it.
			//
			// `$a..$b` was never affected, so only literal endpoints broke
			// -- and the cost is measured: `my @r = (1..5)` infers @r as
			// Str, because `internal/infer/infer.go:645-659` matches the
			// anonymous `.` before ever seeing `..` (§4.14.2).
			//
			// One dot still belongs to the number: `1.5` is a float, and
			// perl takes `1_000.5` and `1.5e10` whole.
			if l.pos+1 < len(l.src) && l.src[l.pos+1] == '.' {
				return dots
			}
			// And one the number cannot take is the concatenation: after an
			// exponent, after a version's last digits (`1.2.3."x"`, toke.c's
			// scan_vstring takes a dot only before a digit), and after a
			// radix literal with no fraction (`0x30.""`).
			if exponent || dots > 0 && !(l.pos+1 < len(l.src) && isDigit(l.src[l.pos+1])) ||
				radix && !radixFraction(l.src, l.pos+1, hex) {
				return dots
			}
			dots++
		case isWordByte(c):
			// A radix float's exponent is `p`, and it takes a sign the way a
			// decimal `e` does: perl 5.44.0 prints 7.5 for `0xfp-1` and 1.75
			// for `07p-2`.
			if radix && (c == 'p' || c == 'P') &&
				l.pos+2 < len(l.src) &&
				(l.src[l.pos+1] == '-' || l.src[l.pos+1] == '+') &&
				isDigit(l.src[l.pos+2]) {
				l.pos += 2
				exponent = true
				continue
			}
			exponent = exponent || radix && (c == 'p' || c == 'P')
			// The SIGN OF AN EXPONENT is part of the literal, and this is
			// the only place a sign ever is. Measured 5.42.0:
			//
			//	$ perl -e 'print 5e-1'   0.5
			//	$ perl -e 'print 5e'     Bareword found where operator
			//	                         expected (Missing operator
			//	                         before "e"?)
			//
			// So `Number("5e")` is a token perl would reject, which is
			// what makes the old split wrong rather than merely different.
			// The sign belongs to the `e`, with only underscores between:
			// `5-1` is arithmetic, and so is the second `-` of `5e-1-1`.
			if !hex && (c == 'e' || c == 'E') {
				if end := exponentEnd(l.src, l.pos); end > 0 {
					l.pos = end
					exponent = true
					continue
				}
			}
			// A radix literal takes only its digits, `_`, the `p` of a
			// float and its prefix letter, so `07x3` is `07 x 3`: perl
			// 5.44.0 prints 777 for it, 777 for `0_7x3` and 111 for
			// `0b1x3`, and 5.42.0 prints 11111 for `0x1x5.6`.
			if radix && !isDigit(c) && !(hex && byteIn(c, "abcdefABCDEF")) && c != '_' && c != 'p' && c != 'P' &&
				!(l.pos == start+1 && byteIn(c, "xXbBoO")) {
				return dots
			}
			// A DECIMAL takes no other letter (toke.c:13142-13144), so
			// `5x3` is `5 x 3` and `1if $b` is `1 if $b`, measured on
			// 5.42.0, and an `e` that does not start an exponent ends the
			// number before it: `0e+A` and `1e_+_A` are syntax errors on
			// 5.44.0, and taking `0e` whole read it differently from its
			// canon `0e + A`. A radix literal's letters are its digits and
			// prefix, and stay.
			if !radix && !isDigit(c) && c != '_' {
				return dots
			}
		default:
			return dots
		}
		l.pos++
	}
	return dots
}

// radixFraction is whether src[pos:], after the dot of a hex, octal or binary literal, is that literal's fraction:
// digits of its base and then the exponent toke.c requires (scan_num's hexfp), without which the dot concatenates.
// shortcut: a binary literal's fraction may hold any octal digit here, where perl then concatenates; upgrade if a
// file has `0b1.2p1`.
func radixFraction(src []byte, pos int, hex bool) bool {
	for pos < len(src) && (src[pos] == '_' || '0' <= src[pos] && src[pos] <= '7' ||
		hex && bytes.IndexByte([]byte("89abcdefABCDEF"), src[pos]) >= 0) {
		pos++
	}
	return pos < len(src) && (src[pos] == 'p' || src[pos] == 'P')
}

// exponentEnd reports where the exponent prefix starting at src[pos], an `e`
// or `E`, ends, and 0 when it is not one. The prefix is the marker, any
// underscores, an optional sign and any underscores again, and it counts only
// when a digit follows. Measured on 5.44.0, Deparse gives `1e_+_1`, `1e__+1`,
// `1e+_1` and `1e_1` as 10, and `1e_-_1` as 0.1, while `1e_`, `1e_+_` and
// `1e+_` are "Bareword found where operator expected" before the `e`.
func exponentEnd(src []byte, pos int) int {
	i := pos + 1
	for i < len(src) && src[i] == '_' {
		i++
	}
	if i < len(src) && (src[i] == '+' || src[i] == '-') {
		i++
		for i < len(src) && src[i] == '_' {
			i++
		}
	}
	if i < len(src) && isDigit(src[i]) {
		return i
	}
	return 0
}

// scanAngle lexes `<FH>` in term position, and reports false in operator
// position so the caller emits a comparison operator instead.
//
// Spec §3.2: the same `<` is a readline where a value is expected and a
// comparison where one just ended.
func scanAngle(l *lexer) bool {
	if l.src[l.pos] != '<' || !l.expect.wantsTerm() {
		return false
	}
	// `<<>>` is the 5.22 double diamond, which reads every argument as a
	// filename and never as a command. Checked first because its inner `<>`
	// would otherwise close the scan at the second `<`.
	if l.pos+3 < len(l.src) && l.src[l.pos+1] == '<' &&
		l.src[l.pos+2] == '>' && l.src[l.pos+3] == '>' {
		start := l.pos
		l.pos += 4
		l.emit(Readline, start)
		return true
	}

	// A readline's contents are a filehandle name, a scalar, or nothing --
	// and a GLOB's are a shell pattern, which is neither. Measured:
	//
	//	$ perl -MO=Deparse -e 'my @g = <*.c>; my @h = <~/x>;'
	//	my(@g) = glob('*.c');
	//	my(@h) = glob('~/x');
	//
	// Both are the same token to the lexer; which one it is depends on the
	// contents, and the parser can read those. What matters here is only
	// where the form ENDS.
	//
	// A newline ends the candidate: `$a < $b` on one line and `$c > $d` on
	// the next must not join into one token across them. Everything else is
	// permitted, because perl accepts `<a b>` -- a glob pattern with a space
	// in it -- as readily as `<*.c>`.
	j := l.pos + 1
	for j < len(l.src) && l.src[j] != '>' && l.src[j] != '\n' {
		j++
	}
	l.peekEnd = max(l.peekEnd, j+1)
	if j >= len(l.src) || l.src[j] != '>' {
		return false
	}
	start := l.pos
	l.pos = j + 1
	l.emit(Readline, start)
	return true
}

// fileTests are the 27 letters that make `-X` a file-test operator.
//
// perl returns UNIOP for them (toke.c:6255-6261 FTST), so they bind exactly
// like a named unary. The set was measured rather than transcribed: a letter
// is a filetest iff `my $v = -L $f;` compiles to an `ft*` op.
//
//	$ perl -MO=Concise -e 'my $f="/etc"; my $v = -o $f;'   fteowned
//	$ perl -MO=Concise -e 'my $f="/etc"; my $v = -n $f;'   method_named "n"
//
// The 25 letters Deparse renders back as `-L $f`, plus `o` and `O`, which are
// filetests that Deparse spells `-O` for both. `a h i j m n q v y` and the
// remaining capitals are NOT in the family, and `-n $f` is the shape they all
// take: negate applied to a method call.
var fileTests = map[byte]bool{
	'e': true, 'f': true, 'd': true, 'r': true, 'w': true, 'x': true,
	's': true, 'z': true, 'l': true, 'p': true, 'S': true, 'b': true,
	'c': true, 't': true, 'u': true, 'g': true, 'k': true, 'T': true,
	'B': true, 'A': true, 'M': true, 'C': true, 'o': true, 'R': true,
	'W': true, 'X': true, 'O': true,
}

// IsFileTest reports whether text is a whole file-test operator, `-e` and the
// rest of the 27.
//
// Exported because the parser needs the same answer and this is where the
// table lives: two copies of a 27-entry set is two things to keep in step.
func IsFileTest(text string) bool {
	return len(text) == 2 && text[0] == '-' && fileTests[text[1]]
}

// IsTrivia reports whether a kind carries no syntax: whitespace, a comment, a
// pod block, or a data section.
//
// Exported for the same reason as IsFileTest, and with a worse history. This
// set was restated in FOUR places -- `parse.isTrivia`, `fidelity.go`,
// `canon_test.go` and `use_test.go` -- and when `DataSection` joined it, three
// were updated and the fourth was not. A TIER_2 gate found the divergence;
// nothing in the suite did, because `firstWordOf`'s walk cannot reach a data
// section today and the drift was latent.
//
// The test copies live in `package parse_test`, which is why they could not
// call `parse.isTrivia` and restated it instead. That package boundary is the
// mechanism, so the predicate belongs HERE, beside the Kind it tests, where
// every caller can reach it.
//
// `HeredocBody` is deliberately absent. It was measured as trivia under
// 01a0c13f and rejected: canon must emit a body's bytes, and dropping them
// produced `my $h = <<"EOT";print($h);`, which does not compile. A body is a
// child of the statement that opened it, not trivia.
func IsTrivia(k Kind) bool {
	switch k {
	case Whitespace, Comment, Pod, DataSection:
		return true
	}
	return false
}

// scanFileTest lexes `-e`, `-d`, `-M` and the rest of the family as ONE
// operator whose text includes the minus.
//
// perlop's named-unary level holds the whole family, so this is one rule for
// 27 spellings. Before it existed the lexer emitted `Operator(-) Word(e)` and
// left the minus undecided -- and a bare `-` in front of a word has not said
// which of perl's three readings it meant.
//
// THE EXPECT STATE IS NOT THE GUARD, which is where this differs from
// `takeRepeatAssign`. There is no subtraction reading to protect: measured
// 5.42.0, a filetest where a term has already been read is a SYNTAX ERROR,
// not a minus.
//
//	$ perl -e 'my $x = 1 -e "/etc";'   syntax error at -e line 1, near "1 -e "
//	$ perl -e 'my ($a,$b); $a-e$b;'    syntax error at -e line 1, near "$a-e"
//
// perl formed `-e` in both and then had nowhere to put it. The one spelling
// that compiles does so only because `print` takes an indirect filehandle,
// and the `-e` is STILL one operator there:
//
//	$ perl -MO=Concise -e 'my ($a,$b); print $a -e $b;'
//	  rv2gv <- $a        $a is the filehandle
//	  ftis  <- $b        and `-e $b` the filetest
//
// So the scanner claims `-X` wherever it appears and never consults
// `l.expect`. Three boundaries decide it instead, each measured:
//
// EXACTLY ONE LETTER, not the head of a longer word. `-e1` and `-ee` deparse
// as `-$f->e1` and `-$f->ee`, method calls on a negated scalar, and `-exists`
// is the builtin `exists` negated. So the letter must not be followed by an
// identifier byte.
//
// ADJACENT, with no space. This is the sharpest one, because all the bytes of
// a filetest are present:
//
//	$ perl -MO=Deparse -e 'my $f="/etc"; print - e $f;'
//	print -$f->e;
//
// NOT IN FRONT OF A FAT COMMA. `-bareword` is the string `"-bareword"`, and
// that reading survives when the bareword is a filetest letter:
//
//	$ perl -MO=Deparse -e 'my $x = { -e => 1 };'
//	my $x = {'-e', 1};
//
// which is why the `=>` lookahead is here and not in the parser. It is the
// one place a following token, rather than the two bytes themselves, decides.
//
// An absent operand needs no rule: `$_="/etc"; print -e;` deparses as
// `print -e $_`, so the operator is whole with nothing after it.
func scanFileTest(l *lexer) bool {
	if l.src[l.pos] != '-' || l.pos+1 >= len(l.src) {
		return false
	}
	if !fileTests[l.src[l.pos+1]] {
		return false
	}
	// One letter only: a longer word is a method name, not a filetest.
	after := l.pos + 2
	if after < len(l.src) && isWordByte(l.src[after]) {
		return false
	}
	// `-e => 1` autoquotes the whole thing as a string key.
	if l.barewordOpFollows(after) {
		return false
	}
	start := l.pos
	l.pos = after
	l.emit(Operator, start)
	return true
}

// scanAmp lexes `&` as a function sigil in term position.
//
// §0.13 rank 7, 3 corpus files. Spec §3.2's `&` row: operator position yields
// `&&` or bitwise-and, term position yields `&name`.
func scanAmp(l *lexer) bool {
	if l.src[l.pos] != '&' || !l.expect.wantsTerm() {
		return false
	}
	// `&&` is an operator even where a term is expected -- it is the
	// low-precedence form. Only a single `&` before a name is a sigil.
	if l.pos+1 < len(l.src) && l.src[l.pos+1] == '&' {
		return false
	}
	start := l.pos
	l.pos++
	l.emit(FuncSigil, start)
	return true
}

// scanComment lexes `#` to end of line. Trivia, and therefore a token.
func scanComment(l *lexer) bool {
	if l.src[l.pos] != '#' {
		return false
	}
	start := l.pos
	for l.pos < len(l.src) && l.src[l.pos] != '\n' {
		l.pos++
	}
	l.emit(Comment, start)
	return true
}

// operators is checked longest-first so `<=>` is not read as `<=` then `>`.
var operators = []string{
	"<=>", "**=", "||=", "&&=", "//=", "...", "<<=", ">>=", "^^=",
	"=~", "!~", "->", "++", "--", "**", "==", "!=", "<=", ">=",
	"&&", "||", "^^", "//", "..", "::", "+=", "-=", "*=", "/=", ".=",
	"%=", "^=", "|=", "&=", "=>", "<<", ">>",
	"+", "-", "*", "/", "%", ".", ",", "=", "<", ">", "!", "?", ":",
	"&", "|", "^", "~", "(", ")", "[", "]", "{", "}", "\\",
}

// bitwiseStringOps are the `bitwise` feature's string operators and their
// assignments, longest first. See scanOperator for why they are not in the
// operators table.
var bitwiseStringOps = []string{"&.=", "|.=", "^.=", "&.", "|.", "^.", "~."}

// positionalOps are the operators the operators table leaves out because
// what they lex as depends on position: `~~` is two `~` in term position
// (see scanOperator), and `x=` is the word `x` and a `=` there (see
// takeRepeatAssign). A declaration's name is always the operator.
var positionalOps = []string{"~~", "x="}

// scanOperatorName lexes the symbol a typed-Perl operator declaration is
// named by, `sub + :infix(ADD) (Num $x, Num $y) Num;` (RFC 0001, "Operator
// declarations"), as the Word a sub's name is. Only in a `.tpm`: in perl,
// measured on 5.42.0, `sub + { 1 }` is "Illegal declaration of anonymous
// subroutine". A bracket after `sub` still opens a signature or a body,
// and a colon an attribute. A comma is the comma operator's name: perl has
// no `sub ,`, measured on 5.42.0, `(sub, 1)` being "Illegal declaration of
// anonymous subroutine". A library's operator may be one non-ASCII symbol,
// `sub ⊕ :infix ...`, as an operator plugin may register one; see
// symbolRune.
func scanOperatorName(l *lexer) bool {
	if !l.typed || !l.sawSubWord {
		return false
	}
	if n := l.symbolRune(); n > 0 {
		start := l.pos
		l.pos += n
		l.emit(Word, start)
		return true
	}
	// A file test is one name, `sub -e :prefix ...`, as scanFileTest reads it
	// in code: one letter of the 27 and no word byte after it.
	if end := l.pos + 2; end <= len(l.src) && IsFileTest(string(l.src[l.pos:end])) && (end == len(l.src) || !isWordByte(l.src[end])) {
		start := l.pos
		l.pos = end
		l.emit(Word, start)
		return true
	}
	for _, ops := range [][]string{positionalOps, bitwiseStringOps, operators} {
		for _, op := range ops {
			if !strings.HasPrefix(string(l.src[l.pos:min(l.pos+len(op), len(l.src))]), op) {
				continue
			}
			if strings.ContainsAny(op, "()[]{}:") {
				return false
			}
			start := l.pos
			l.pos += len(op)
			l.emit(Word, start)
			return true
		}
	}
	return false
}

// symbolRune is the length of the non-ASCII symbol or punctuation
// character at the cursor, and 0 where there is none. perl has no such
// operator, but an operator plugin (XS::Parse::Infix) may register one, as
// Syntax::Operator::Elem registers `∈`, so a library's `.tpm` may declare
// one and a file that uses the library may spell it.
func (l *lexer) symbolRune() int {
	r, size := utf8.DecodeRune(l.src[l.pos:])
	if r < utf8.RuneSelf || r == utf8.RuneError || !unicode.IsSymbol(r) && !unicode.IsPunct(r) {
		return 0
	}
	return size
}

// scanOperator lexes punctuation.
func scanOperator(l *lexer) bool {
	// A `*` where a term is expected is a glob's sigil, alone: toke.c's
	// yyl_star reads `**` and `*=` only where an operator is expected, so
	// `**` and `*=` there are the globs named `*` and `=`. An attribute's
	// argument is not code: `:tighter(**)` names the operator.
	//
	// A word no keyword table settles is the exception: see afterUserWord.
	if l.src[l.pos] == '*' && l.expect != XOperator && l.expect != XPostDeref && l.attrArgDepth == 0 && !l.afterUserWord(len(l.toks), false) {
		start := l.pos
		l.pos++
		l.emit(Operator, start)
		return true
	}
	// The string-bitwise operators exist only under the `bitwise` feature,
	// and without it the `.` belongs to what follows: measured on 5.42.0,
	// `$a |.5` is `$a | 0.5` unfeatured and `$a |. 5` featured. The lexer
	// does not track that feature, so the operator is taken whenever the `.`
	// is NOT immediately followed by a digit -- which reads every spaced
	// spelling right, and `$a |.5` under the feature is the ceiling.
	for _, op := range bitwiseStringOps {
		end := l.pos + len(op)
		if end > len(l.src) || string(l.src[l.pos:end]) != op {
			continue
		}
		if op[len(op)-1] == '.' && end < len(l.src) && l.src[end] >= '0' && l.src[end] <= '9' {
			break
		}
		start := l.pos
		l.pos = end
		l.emit(Operator, start)
		return true
	}
	// `~~` is ONE operator, smartmatch, only where an operator is expected;
	// toke.c:
	//
	//	if (FEATURE_SMARTMATCH_IS_ENABLED &&
	//	    s[1] == '~' && (PL_expect == XOPERATOR || PL_expect == XTERMORDORDOR))
	//	    ... NCEop(OP_SMARTMATCH);
	//
	// In term position it is two bitwise nots, and `~~$x` -- forcing scalar
	// context -- is an idiom that must keep lexing that way. It is not in the
	// operators table for that reason: the table is position-blind. The
	// smartmatch feature is on by default and the lexer does not track it;
	// `no feature 'smartmatch'` followed by `$x ~~ $y` is the ceiling.
	// Nor after a sub's `&`, which a name or, as bitwise-and, a term follows:
	// measured on 5.44.0, `A & ~~0` is `'A' & ~~0`.
	if l.src[l.pos] == '~' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '~' &&
		(l.expect == XOperator || l.expect == XTermOrDorDor) && !l.afterFuncSigil() {
		start := l.pos
		l.pos += 2
		l.emit(Operator, start)
		return true
	}
	for _, op := range operators {
		if l.pos+len(op) > len(l.src) {
			continue
		}
		if string(l.src[l.pos:l.pos+len(op)]) == op {
			start := l.pos
			l.pos += len(op)
			// A closing bracket ends a term, so an operator follows it;
			// every other operator opens a term. Without the distinction,
			// `$x[0] <FH>` reads its angle brackets as a readline.
			kind := Operator
			if op == ")" || op == "]" || op == "}" {
				kind = CloseBracket
			}
			l.emit(kind, start)
			return true
		}
	}
	// A library's operator, `⊕`: an operator wherever it stands, which
	// the parser reads as one only where the library is in scope.
	if n := l.symbolRune(); n > 0 {
		start := l.pos
		l.pos += n
		l.emit(Operator, start)
		return true
	}
	return false
}

// scanSemicolon ends a statement, returning the machine to XSTATE.
func scanSemicolon(l *lexer) bool {
	if l.src[l.pos] != ';' {
		return false
	}
	start := l.pos
	l.pos++
	l.emit(Semicolon, start)
	return true
}

// scanBarePattern lexes `/.../` in TERM position.
//
// scanQuoteLike handles the keyword forms (`m//`, `s///`); this one has no
// keyword, so the expect state is the ONLY thing distinguishing a pattern
// from division. Spec §3.2's `/` row. Measured:
//
//	$ perl -MO=Deparse -e 'my @a=(1); my $n = @a / 2;'
//	my $n = @a / 2;
//
// t/base/lex.t:20 is the harder case, `eval '$foo{1} / 1;'` -- division,
// because a hash subscript closes a term.
//
// Bare `?...?` is deliberately absent: it was removed as a match operator in
// perl 5.22 and is a syntax error in 5.42, verified.
func scanBarePattern(l *lexer) bool {
	if l.src[l.pos] != '/' || !l.expect.wantsTerm() {
		return false
	}
	// XTERMORDORDOR wants a term, except that `//` is defined-or there:
	//
	//	if ((PL_expect == XOPERATOR || PL_expect == XTERMORDORDOR) && s[1] == '/')
	if l.expect == XTermOrDorDor && l.pos+1 < len(l.src) && l.src[l.pos+1] == '/' {
		return false
	}
	start := l.pos
	l.pos++
	if !l.scanDelimitedBody('/', 0) {
		l.emit(UnknownRest, start)
		return true
	}
	patEnd := l.pos - 1
	l.scanModifiers()
	l.emit(Quote, start)
	l.queueBlockHeredocs(start+1, patEnd, codeBlockOpeners)
	return true
}

// scanGlobName lexes the one punctuation byte after a glob's `*` (see
// globStar) as the glob's name: `*|` is the glob of `$|` as `$|` is its
// scalar. Measured on 5.42.0, every ASCII punctuation byte but `{` deparses
// as written after a term-position star -- `my $x = *|;`, `*;`, `*#`, `*"`
// -- while `$a *| $b` and `$a *, $b` are syntax errors, because there the
// star multiplies and is no globStar.
//
// Two bytes begin a longer name instead, and are left to the scanners
// that read it: `$` before a name, a `$` or a `{` (`*$x`, `*$ᕘ`, `*$$x`, `*${x}`),
// and `:` before `:` (`*::`). `{` opens `*{EXPR}`, except
// `*{^GLOBAL_PHASE}`, the glob of `${^GLOBAL_PHASE}`, whose braced caret
// name is the glob's name as well.
//
// A caret control name is scan_ident's too: `^` and one isCONTROLVAR byte
// are one name (`*^R`, `*^]`), and `*^r` is the glob `^` before a bareword.
// It and the braced caret name are read across space and comments, as
// scan_ident's skipspace reads them (`* ^R`); every other name here touches
// the star.
//
// The name is emitted as the Word a glob's identifier name is, so nothing
// reads `*(` or `*}` as a bracket, and it ends the term: an operator is
// expected after it, and `*,{IO}` subscripts the glob.
func scanGlobName(l *lexer) bool {
	start := l.pos
	star := l.significantBefore(len(l.toks))
	if !l.globStar || star < 0 {
		return false
	}
	c := l.src[start]
	if c > '~' || c == '_' || !unicode.IsPunct(rune(c)) && !unicode.IsSymbol(rune(c)) {
		return false
	}
	var next byte
	if start+1 < len(l.src) {
		next = l.src[start+1]
	}
	end := start + 1
	if c == '^' && isControlVar(next) {
		end++
	}
	switch {
	// After a word no sub declares, toke.c's star multiplies, so a caret
	// name is no name: -DT on `A *^R;` shows BAREWORD then MULOP, and `A
	// *{^R}` is a syntax error. A declared sub takes the glob, as in `sub A;
	// A *^R;`, unless its empty prototype ends the term; so does a print's
	// filehandle.
	case (c == '^' || c == '{') && l.afterUserWord(star, true) && !l.wordTakesTerm(star):
		return false
	case c == '{':
		end = l.caretBraceNameEnd(start)
		if end < 0 {
			return false
		}
	// Only a caret name stands apart from its star, and a bare `^` is one:
	// scan_ident takes the caret after skipspace whatever follows it.
	case end == start+1 && star != len(l.toks)-1 && c != '^':
		return false
	case c == '$' && (isWordByte(next) || next >= utf8.RuneSelf || next == '$' || next == '{' || next == ':'),
		c == ':' && next == ':':
		return false
	// After a word no keyword table settles, a sigil glued to a name is the
	// star's operand: measured on 5.44.0, `A*%x`, `A*@x` and `A*&x` are
	// `'A' * %x` and its kin. Only a declared sub takes the glob, and then
	// only before a repetition: `sub A {} A*%x;` is a syntax error and `sub
	// A {} A*%x3` is `A(*% x 3)`; the parser, which knows declarations,
	// declines that reading. Any other byte keeps the glob, which a declared
	// sub's argument can be (`sub A {} A *-;`); the parser refuses it after
	// a word not known to be declared (ruling R-b′).
	case byteIn(c, "%@&$") && (isWordByte(next) || next >= utf8.RuneSelf || byteIn(next, "${:")) &&
		l.afterUserWord(star, true):
		return false
	// After a closer, which the parser reads as ending a term, the star
	// multiplies: FuzzParser's `{{}*$}` is `{} * $}` with its `}` missing.
	// `#`, a quote, `;`, `}` and `*` keep the glob.
	case !byteIn(c, "#\"'`;}*") && l.closerBefore(star):
		return false
	}
	l.pos = end
	l.emit(Word, start)
	l.globStar = false
	l.expect = XOperator
	return true
}

// scanAmpName lexes the one punctuation byte after a sub's `&` as the
// sub's name, as scanGlobName does after a glob's `*`: toke.c's scan_ident
// takes it, so `&!` calls the sub named `!` and an operator follows it.
// Measured on 5.44.0, `A*&!*&%` is `'A' * &! * &%`; with the `!` lexed as
// an operator, the `*` after it read as a glob. `{` and `$` begin a longer
// name, as `::` and `'` before a word do, and `#` a comment; a lone `:`
// is a name, `&:;` compiling on 5.44.0 (FuzzParser's `&:*$%%(%A0`). A caret
// control name is one name, as after a glob's star: `&^R`, `&{^R}`.
func scanAmpName(l *lexer) bool {
	start := l.pos
	// An attribute's argument is not code: `:tighter(&)` names the operator.
	if !l.afterFuncSigil() || l.attrArgDepth != 0 {
		return false
	}
	// Nor after a word no keyword table settles, whose `&` is bitwise-and if
	// the word is undeclared: `FOO&~BAR` is `'FOO' & ~BAR`. The parser, which
	// knows declarations, reads the rest.
	if l.afterUserWord(l.significantBefore(len(l.toks)), true) {
		return false
	}
	c := l.src[start]
	if c > '~' || c == '_' || !unicode.IsPunct(rune(c)) && !unicode.IsSymbol(rune(c)) || byteIn(c, "$#") {
		return false
	}
	if next := start + 1; (c == ':' || c == '\'') && next < len(l.src) && (l.src[next] == ':' || isWordByte(l.src[next])) {
		return false
	}
	end := start + 1
	switch {
	case c == '{':
		if end = l.caretBraceNameEnd(start); end < 0 {
			return false
		}
	case c == '^' && end < len(l.src) && isControlVar(l.src[end]):
		end++
	}
	l.pos = end
	l.emit(Word, start)
	l.expect = XOperator
	return true
}

// afterFuncSigil reports whether the last significant token is a sub's `&`,
// whose name may stand apart from it: perl 5.44.0 deparses `& 0;` and `&
// !;` as `&0;` and `&!;`.
func (l *lexer) afterFuncSigil() bool { return l.afterFuncSigilAt(len(l.toks)) }

// afterFuncSigilAt is afterFuncSigil for the tokens before toks[i].
func (l *lexer) afterFuncSigilAt(i int) bool {
	j := l.significantBefore(i)
	return j >= 0 && l.toks[j].Kind == FuncSigil
}

// caretBraceNameEnd returns the end of the braced caret name `{^NAME}` at
// start, as bracedNameFollowsAt reads it, or -1 where there is none.
func (l *lexer) caretBraceNameEnd(start int) int {
	i := start + 1
	for i < len(l.src) && isSpace(l.src[i]) {
		i++
	}
	if i >= len(l.src) || l.src[i] != '^' || !l.bracedNameFollowsAt(start) {
		return -1
	}
	return i + bytes.IndexByte(l.src[i:], '}') + 1
}

// scanPostDerefStar lexes `&*` and `**` after `->` as the whole postfix
// dereference they are, one Variable each, as `->@*` is: `$r->&*` is `&$r`
// and `$r->**` is `*$r`, measured on 5.42.0. Elsewhere `&` is the function
// sigil and `**` is exponentiation.
func scanPostDerefStar(l *lexer) bool {
	if l.expect != XPostDeref || l.pos+1 >= len(l.src) || l.src[l.pos+1] != '*' {
		return false
	}
	if c := l.src[l.pos]; c != '&' && c != '*' {
		return false
	}
	start := l.pos
	l.pos += 2
	l.emit(Variable, start)
	return true
}

// afterUserWord reports whether the last significant token before toks[i]
// is a word that is not a perl keyword: a bareword, a constant or a user
// sub, whose expect state the lexer leaves at XTerm only as a hedge (see
// expect.go). perl decides with the symbol table, and an undeclared word is
// a value, so its `**` and `*=` are operators: measured on 5.42.0 with
// -MO=Deparse, `pi ** 2` is `'pi' ** 2` and `pi *= 2` is `'pi' *= 2`. A declared sub
// takes a glob there instead -- `sub foo; foo **2` is "Number found where
// operator expected" -- and the parser, which knows declarations, refuses
// it. A keyword keeps the split: `print **2` is the same error.
//
// With xIsWord, `x` counts as a user word too: where a term is read it is a
// bareword, and measured on 5.44.0, `x*&;` is `'x' * &;`. After a term it
// is the repetition, `((),)x*!` repeating by the glob `*!`. The `**` and
// `*=` rules leave it out, so `x**;` keeps its glob.
func (l *lexer) afterUserWord(i int, xIsWord bool) bool {
	j := l.significantBefore(i)
	if j < 0 || l.toks[j].Kind != Word {
		return false
	}
	w := string(l.src[l.toks[j].Start:l.toks[j].End])
	if w == "x" {
		return xIsWord && !l.endsTerm(l.significantBefore(j))
	}
	return !perlKeywords[w]
}

// wordTakesTerm reports whether toke.c expects a term after the word before
// toks[i]: a sub the file declared before it with no empty prototype, or a
// print's filehandle (`print STDOUT *^R`). A lexical sub in scope is
// declared by its bare name.
// shortcut: a sub declared other than by a `sub NAME` the lexer has read (an
// import, `use subs`, a glob assignment or eval at BEGIN time) is undeclared
// here. Upgrade when the lexer reads what BEGIN time declares.
func (l *lexer) wordTakesTerm(i int) bool {
	j := l.significantBefore(i)
	w := string(l.src[l.toks[j].Start:l.toks[j].End])
	niladic, declared := l.subs[l.qualify(w)]
	// shortcut: constSubs is the file's, by bare name, read here and by
	// declaredNiladic, so a sub of either kind takes another's empty
	// prototype whatever its scope (`sub A() {1} { my sub A {} A *^R; }` and
	// `{ my sub A() {1} } sub A {} A *^R;` are refused). Upgrade both sites
	// when constSubs is keyed by the declaration perl resolves the name to.
	if !strings.Contains(w, "::") && !strings.Contains(w, "'") && l.lexSubInScope(w) {
		niladic, declared = l.constSubs[w], true
	}
	return declared && !niladic || l.inHandleSlot(j)
}

// closerBefore reports whether the last significant token before toks[i] is
// a closing bracket.
func (l *lexer) closerBefore(i int) bool {
	j := l.significantBefore(i)
	return j >= 0 && l.toks[j].Kind == CloseBracket
}

// endsTerm reports whether toks[k] ends a term, so that an operator follows
// it: a variable, a literal, a closer, or a word no keyword table settles.
// After a keyword, an operator or nothing, a term is read: perl 5.44.0
// deparses `1x x*$(` as a product of `$(`, the second `x` a bareword.
func (l *lexer) endsTerm(k int) bool {
	if k < 0 {
		return false
	}
	switch t := l.toks[k]; t.Kind {
	case Variable, Number, Quote, Readline, CloseBracket, HeredocOpen:
		return true
	case Word:
		// `x` is a bareword, so a term, where a term is read: FuzzParser's
		// `(x--*y)` is `x-- * y`.
		w := string(l.src[t.Start:t.End])
		if w == "x" {
			return !l.endsTerm(l.significantBefore(k))
		}
		// The glob `**` split after a word is read by the parser as the
		// operator `**` when a term follows, so it ends no term:
		// FuzzParser's `x**x*(x&"` is `x ** x * (x & "...`.
		if j := l.significantBefore(k); w == "*" && j == k-1 && l.toks[j].Kind == Operator && l.toks[j].End == t.Start &&
			l.src[l.toks[j].Start] == '*' {
			return false
		}
		return !perlKeywords[w]
	}
	return false
}
