// ABOUTME: The identifier character class, and the `use utf8` pragma that widens it.
// ABOUTME: §0.13 rank 1 — 34 corpus files, every one of them a lexer failure rather than a grammar one.

package lexer

import (
	"strings"
	"unicode/utf8"

	"unicode"
)

// identStart reports whether r may begin an identifier.
//
// perldata.pod:179-180 gives perl's rule as an INTERSECTION:
//
//	(\p{Word} & \p{XID_Start}) + [_]
//
// A restriction of XID, not an extension of it. This matters because an
// earlier draft of the issue said "XID with perl-specific additions, and the
// additions are where the corpus files live" -- which would have sent the
// implementer hunting for extensions that do not exist. All 34 corpus files
// use plain XID letters.
//
// Without the pragma the class is ASCII only. See the measurement in the
// body: perl rejects every high byte, Latin-1 letters included.
func identStart(r rune, utf8Pragma bool) bool {
	if r == '_' {
		return true
	}
	if r < utf8.RuneSelf {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	}
	// Without the pragma NO high byte may appear in an identifier. Measured
	// on perl 5.42 against raw bytes in a file, which is the only way to ask
	// the question honestly:
	//
	//	my $F\xC3\xB8  ->  Unrecognized character \xC3
	//	my $F\xE9      ->  Unrecognized character \xE9
	//
	// Both rejected, and \xE9 is Latin-1 `é`. An earlier draft of this file
	// allowed Latin-1 letters through on the strength of `perl -e 'my $á'`
	// failing in the COMPILER rather than the lexer -- but that error came
	// after the lexer had already refused the byte, so it proved the
	// opposite of what it appeared to.
	if !utf8Pragma {
		return false
	}
	return isWordLetter(r) && isXIDStart(r)
}

// isWordLetter reports whether r is a letter as \p{Word} counts one: the L
// categories and Nl, the letter numbers, which \p{Word} takes through
// Alphabetic. Measured on 5.42.0, `use utf8; my $ⅷ = 8;` names $ⅷ.
func isWordLetter(r rune) bool {
	return unicode.IsLetter(r) || unicode.Is(unicode.Nl, r)
}

// identContinue reports whether r may appear after the first character.
//
//	(\p{Word} & \p{XID_Continue})*
func identContinue(r rune, utf8Pragma bool) bool {
	if r == '_' {
		return true
	}
	if r < utf8.RuneSelf {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
	}
	if !utf8Pragma {
		return false
	}
	return (isWordLetter(r) || unicode.IsDigit(r)) && isXIDContinue(r)
}

// isXIDStart and isXIDContinue approximate the Unicode XID properties with
// the tables the standard library ships.
//
// Go has no unicode.XID_Start table. The difference from L+Nl+Other_ID_Start
// is a handful of characters that are excluded for normalisation stability,
// none of which appear in the corpus; treating the L categories as XID is
// therefore right for every file this milestone measures and wrong only in
// cases nothing tests. Recorded rather than hidden: if a corpus file ever
// turns up needing the exact table, this is the function to fix.
func isXIDStart(r rune) bool {
	return unicode.IsOneOf([]*unicode.RangeTable{
		unicode.L, unicode.Nl, unicode.Other_ID_Start,
	}, r) && !unicode.Is(unicode.Pattern_Syntax, r)
}

func isXIDContinue(r rune) bool {
	if isXIDStart(r) {
		return true
	}
	return unicode.IsOneOf([]*unicode.RangeTable{
		unicode.Mn, unicode.Mc, unicode.Nd, unicode.Pc, unicode.Other_ID_Continue,
	}, r)
}

// scanIdentRunes consumes an identifier at the cursor, including both package
// separators, and reports whether it consumed anything.
//
// BOTH separators. §2.6.3 and §2.15 item 4; §0.13 rank 10. `$main'a` is
// `$main::a`, measured:
//
//	$ perl -e '$main::a = 5; print $main'"'"'a'
//	5
//
// The apostrophe separates only BETWEEN identifier characters, which is what
// keeps `$'` -- the postmatch variable -- from being read as the start of a
// package name. Both appear on one corpus line, comp/package.t:17:
//
//	$main'a = $'b;
func (l *lexer) scanIdentRunes() bool {
	started := l.pos
	first := true
	for l.pos < len(l.src) {
		// A LEADING `::` elides `main`: `::ok(1)` is `main::ok(1)`. A name
		// byte after the colons is required, because perl reads a bare `::`
		// as the bareword string `'::'` -- measured,
		// `perl -MO=Deparse -e 'my $x = ::;'` prints `my $x = '::';` -- so
		// there is a real reading to preserve rather than a name to take.
		// This is the same condition `scanVarName`'s
		// leadingPackageSeparator already applies to the sigil spelling
		// `$::x`; only the two paths through this scanner, a bareword and
		// the name after a `&` function sigil, were left behind.
		// The byte after the colons must be one that can START a name, not
		// merely one a name may contain: `::1` is `'::'` then `1` in perl,
		// measured -- `perl -MO=Deparse -e '::1;'` prints `'???';`, the
		// bareword string, not a call. scanVarName's leadingPackageSeparator
		// tests isWordByte, which admits a digit, and reading the same
		// condition here turned `::1` into one Word.
		if first && l.src[l.pos] == ':' && l.leadingNameStartFollows() {
			l.pos += 2
			first = false
			continue
		}

		// So does a leading `'` in a declared name: `sub 'Hello'_he_said`.
		if first && l.declNameApostrophe() {
			l.pos++
			first = false
			continue
		}

		// A separator joins two name parts. `::` always; `'` only when a name
		// character follows, or `$'` would start a package name and swallow
		// the rest of the line. The apostrophe can only ever be INTERIOR:
		// a leading one opens a string, measured --
		// `perl -e "'ok(1);"` is `Can't find string terminator`.
		if !first {
			if l.src[l.pos] == ':' && l.pos+1 < len(l.src) && l.src[l.pos+1] == ':' {
				l.pos += 2
				continue
			}
			if l.src[l.pos] == '\'' && l.pos+1 < len(l.src) && !l.noApostropheSeparator {
				r, _ := utf8.DecodeRune(l.src[l.pos+1:])
				if identStart(r, l.utf8Pragma) {
					l.pos++
					continue
				}
			}
		}

		r, size := utf8.DecodeRune(l.src[l.pos:])
		if r == utf8.RuneError && size <= 1 {
			break
		}
		ok := identContinue(r, l.utf8Pragma)
		if first {
			ok = identStart(r, l.utf8Pragma)
		}
		if !ok {
			break
		}
		l.pos += size
		first = false
	}
	return l.pos > started
}

// IsName reports whether s is one name as scanIdentRunes reads one, under
// `use utf8`'s wider class: `f`, `Foo::Bar`, `::foo`, `foo'bar`, `café`,
// and `Foo::` with its trailing separator. A consumer asks it of text the
// lexer has already taken as a word, so the wider class only admits what
// the pragma let through.
func IsName(s string) bool {
	l := &lexer{src: []byte(s), utf8Pragma: true}
	return l.scanIdentRunes() && l.pos == len(s)
}

// leadingNameStartFollows reports whether the `::` at the cursor introduces a
// name -- both colons, then a byte that can START one.
//
// A name-START byte, not any name byte. `::1` is the bareword string `'::'`
// followed by `1` in perl, so admitting a digit here would make one Word out
// of two tokens. That is the one place this differs from scanVarName's
// leadingPackageSeparator, which tests isWordByte for the sigil spelling.
func (l *lexer) leadingNameStartFollows() bool {
	if l.pos+2 >= len(l.src) || l.src[l.pos+1] != ':' {
		return false
	}
	r, _ := utf8.DecodeRune(l.src[l.pos+2:])
	return identStart(r, l.utf8Pragma)
}

// declNameApostrophe reports whether the cursor is on a `'` that begins the
// name after `sub` or `format`, with an identifier start after it. toke.c
// scans those names with scan_word, whose parse_ident reads such a `'` as
// `::` in the first position as in any other: `sub 'Hello'_he_said` declares
// Hello::_he_said, measured on 5.42.0. Anywhere else it opens a string.
func (l *lexer) declNameApostrophe() bool {
	if l.src[l.pos] != '\'' || l.pos+1 >= len(l.src) || l.noApostropheSeparator {
		return false
	}
	afterFormat := false
	if i := l.significantBefore(len(l.toks)); l.sawFormatWord && i >= 0 {
		afterFormat = string(l.src[l.toks[i].Start:l.toks[i].End]) == "format"
	}
	if !l.sawSubWord && !afterFormat {
		return false
	}
	r, _ := utf8.DecodeRune(l.src[l.pos+1:])
	return identStart(r, l.utf8Pragma)
}

// emptyImportList reports whether the word just read is followed by an empty list, `()` or `qw()`, with which
// `use` calls no import.
func (l *lexer) emptyImportList() bool {
	i := skipSpaceAndPodFrom(l.src, l.pos)
	qw := i+1 < len(l.src) && l.src[i] == 'q' && l.src[i+1] == 'w'
	if qw {
		i = skipSpaceAndPodFrom(l.src, i+2)
	}
	if i >= len(l.src) {
		return false
	}
	closer := map[byte]byte{'(': ')', '[': ']', '{': '}', '<': '>'}[l.src[i]]
	if closer == 0 || !qw && l.src[i] != '(' {
		return false
	}
	i = skipSpaceAndPodFrom(l.src, i+1)
	return i < len(l.src) && l.src[i] == closer
}

// pragmaScope is the bytes and utf8 state in force before the first change made at bracket depth depth.
type pragmaScope struct {
	depth       int
	bytes, utf8 bool
}

// setScopedPragma sets `use bytes` and an explicit `use utf8` for a TokenizeUTF8 lexer, to the end of the enclosing
// block as perl scopes them. A decoded source reads as UTF-8 unless `use bytes` is in force and `use utf8` is not,
// where perl reads it as bytes (`use bytes; my $é` dies on 5.42.0, `use bytes; use utf8; my $é` does not).
func (l *lexer) setScopedPragma(bytes, utf8 bool) {
	if n := len(l.pragmaScopes); n == 0 || l.pragmaScopes[n-1].depth != len(l.brackets) {
		l.pragmaScopes = append(l.pragmaScopes, pragmaScope{len(l.brackets), l.bytesPragma, l.utf8Scoped})
	}
	l.bytesPragma, l.utf8Scoped = bytes, utf8
	l.utf8Pragma = utf8 || !bytes
}

// closePragmaScope restores the bytes and utf8 state a block that has just closed changed.
func (l *lexer) closePragmaScope() {
	for n := len(l.pragmaScopes); n > 0 && l.pragmaScopes[n-1].depth > len(l.brackets); n-- {
		top := l.pragmaScopes[n-1]
		l.pragmaScopes = l.pragmaScopes[:n-1]
		l.bytesPragma, l.utf8Scoped = top.bytes, top.utf8
		l.utf8Pragma = top.utf8 || !top.bytes
	}
}

// notePragma watches for `use utf8` and `no utf8` as they are lexed.
//
// The pragma is file-level here, deliberately. It is lexically scoped in
// perl, but spec §2.3.1 says "a file-level flag is a reasonable v1 with a
// recorded limitation", and block scoping needs a brace stack plus the
// ability to tell a real `{` from one inside a string -- neither of which
// exists yet. An earlier draft of this issue demanded block scoping and would
// have blocked on two later issues.
//
// LIMITATION, recorded: a `no utf8` inside a block turns the pragma off for
// the rest of the FILE rather than the rest of the block. No corpus file does
// that; when one does, this is where scoping goes.
func (l *lexer) notePragma(start int) {
	word := string(l.src[start:l.pos])
	switch word {
	case "use":
		l.pendingPragma = 1
	case "no":
		l.pendingPragma = 2
	case "utf8":
		switch {
		case l.utf8Always:
			// only a `use` or `no` calls import or unimport: `require utf8` does not
			if l.pendingPragma != 0 && !l.emptyImportList() {
				l.setScopedPragma(l.bytesPragma, l.pendingPragma == 1)
			}
		case l.pendingPragma == 1:
			l.utf8Pragma = true
		case l.pendingPragma == 2:
			l.utf8Pragma = false
		}
		l.pendingPragma = 0
	case "bytes":
		// `use bytes ()` and `use bytes qw()` call no import, so they turn nothing on.
		if l.utf8Always && l.pendingPragma != 0 && !l.emptyImportList() {
			l.setScopedPragma(l.pendingPragma == 1, l.utf8Scoped)
		}
		l.pendingPragma = 0
	case "feature", "experimental":
		// `use feature 'signatures'`: the pragma stays pending so the quoted
		// feature name after it is still seen by noteSignatures.
		// `use experimental` enables what `use feature` would, and `no
		// experimental` disables it. Measured on perl 5.44.0:
		//
		//	use experimental "signatures"; sub f (%o) { keys %o }   padhv in f
		//	use experimental "signatures"; no experimental "signatures";
		//	sub f (%o) { keys %o }                                  rv2hv in f
	default:
		// A version bundle keeps the pragma pending too. `use v5.36;` USED
		// TO lex its version as Word("v5") Operator(".") Number(36), so
		// clearing here hid the minor half from noteSignatures -- which is
		// exactly what it did until this case was added. `scanVString` now
		// emits one Quote, handled by the `case Quote:` arm below, so this
		// path is reached only by a `v`-prefixed word with NO dot.
		if _, isVersion := versionPrefix(word); isVersion {
			return
		}
		l.pendingPragma = 0
	}
}

// noteSignatures tracks whether the signatures feature is on, which decides
// whether a `(` after `sub NAME` is a prototype or a signature.
//
// Four spellings turn it on, and the first three appear in the corpus:
//
//	use v5.36;            implied by the version bundle, 5.35+
//	use 5.036;            the same bundle, numeric spelling
//	use feature 'signatures';
//	use feature ':5.36';  the feature bundle, 5.35+
//
// The bundles start at 5.35, the development series 5.36 came from:
// feature.pm's $feature::feature_bundle{"5.35"} names signatures and
// {"5.34"} does not, and on perl 5.44.0 `use 5.035; sub f (%o) { keys %o }`
// makes %o a lexical where `use 5.034` does not.
//
// `no feature` is what turns it back OFF, in either spelling of its argument:
//
//	no feature 'signatures';
//	no feature ':5.36';      the bundle, which NAMES signatures
//
// A VERSION ASSERTION IS NOT ONE OF THEM, and that is the asymmetry here.
// `no v5.36` and `no 5.036` reach this function as the same Word/Quote shapes
// that `use v5.36` does, but `no VERSION` demands perl be OLDER than that
// version and touches no feature at all. Measured 5.42.0:
//
//	perl -e 'use v5.36; no v5.36;'
//	  Perls since v5.36.0 too modern--this is v5.42.0, stopped at -e line 1.
//	perl -MO=Deparse -e 'use v5.36; no 5.036;'
//	  use feature ':5.36';        <- untouched
//	  sub BEGIN { no 5.036; }
//
// So `use` and `no` are not mirror images: the version arms below turn the
// feature ON under `use` and do NOTHING under `no`, while only the
// quoted-feature arm has both directions. The `:5.36` bundle earns its false
// path because perl expands it and names signatures in the expansion --
// deparsing `no feature ":5.36"` prints `no feature 'current_sub', ...,
// 'signatures', ...` -- so turning it off is perl's statement, not our
// inference.
//
// File-level rather than lexically scoped, like utf8Pragma and for the same
// reason: block scoping is reachable now that a brace stack exists, but it is
// a behaviour change with its own corpus effect and belongs in its own commit.
// File-level is enough for the case that found the missing false path:
// `adjacency-07_subroutines` re-enables with `use feature "signatures"` on the
// line after the sub, so the toggle is already written at file scope there.
//
// LIMITATION, recorded: a `no feature "signatures"` inside a block turns the
// feature off for the rest of the FILE rather than the rest of the block. When
// a corpus file does that, this is where scoping goes.
func (l *lexer) noteSignatures(k Kind, start int) {
	if l.pendingPragma != 1 && l.pendingPragma != 2 {
		return
	}
	text := string(l.src[start:l.pos])
	// A version is a bundle only under `use`. Under `no` it is a version
	// assertion about the running perl, which the docstring measures, so the
	// Word and Number arms and the version half of the Quote arm are reached
	// under `use` alone. One guard rather than four, because every assignment
	// they make is `signatures = true` and none of them has a false path.
	useSpelling := l.pendingPragma == 1
	switch k {
	case Word:
		if !useSpelling {
			return
		}
		// A version bundle DID NOT arrive as one token: `use v5.36;` lexed
		// as Word("v5") Operator(".") Number(36), because `v5` is a valid
		// identifier and the lexer had no reason to know better. So the
		// major part was remembered here and the minor read from the Number
		// that follows.
		//
		// `scanVString` now claims any `v`-prefixed run with a dot, so no
		// version reaches this arm and the pending-major machinery has no
		// live caller. Tracked by 01a0dc74 rather than deleted here.
		if maj, ok := versionPrefix(text); ok {
			l.pendingVersionMajor = maj
			return
		}
		if v, ok := versionAtLeast(text, 5, 35); ok && v {
			l.signatures = true
		}
	case Number:
		if !useSpelling {
			return
		}
		// The minor half of a split `v5.36`, or a whole `use 5.036;`.
		if l.pendingVersionMajor > 0 {
			if l.pendingVersionMajor > 5 || (l.pendingVersionMajor == 5 && minorAtLeast(text, 35)) {
				l.signatures = true
			}
			l.pendingVersionMajor = 0
			return
		}
		// An underscore in a numeric literal is a separator perl drops:
		// `use 5.035_001` is 5.035001, measured padhv on 5.44.0.
		text = padDecimalVersion(strings.ReplaceAll(text, "_", ""))
		if v, ok := versionAtLeast(text, 5, 35); ok && v {
			l.signatures = true
		}
		l.noteApostropheBundle(text)
	case Quote:
		// A v-string version: `use v5.36;` and `use v5.42.0;` are each ONE
		// token, because the `v` makes a v-string and `scanVString` takes
		// it whole. (An earlier revision said TWO DOTS make a string,
		// which was true while `scanVString` declined on one; it now
		// claims `v5.36` as well.) Without this the
		// bundle never turns on and `sub g ($a, $b)` becomes a PROTOTYPE --
		// the same silent change of meaning the split `v5.36` path guards
		// against, reached by the other spelling.
		//
		// `versionAtLeast` already reads a leading `v` and stops at the
		// second dot, so `v5.42.0` needs no parser of its own. It reports
		// ok=false for a quote that is not a version, which is how
		// `use feature 'signatures'` below still reaches its own test.
		//
		// `no v5.36` reaches this arm with the SAME token shape, and it is a
		// version assertion rather than a bundle, so the version half is
		// `use`-only. Returning either way is what keeps a v-string from
		// falling through to the feature-name test below.
		if v, ok := versionAtLeast(text, 5, 35); ok {
			if v && useSpelling {
				l.signatures = true
			}
			if useSpelling {
				l.noteApostropheBundle(text)
			}
			return
		}

		// `use feature 'signatures';` and `no feature 'signatures';`. The
		// only arm with both directions, and the shape is utf8's two cases
		// above.
		//
		// A FEATURE BUNDLE -- `feature ':5.36'` -- is the same question asked
		// with a version, and it reaches here rather than the version test
		// above because `versionAtLeast` declines on the leading colon.
		// `featureBundleHasSignatures` strips the colon and asks the same
		// 5.36 threshold, which is the threshold perl uses. Measured 5.42.0,
		// against the bundle either side of it:
		//
		//	use v5.36; no feature ":5.34"; sub g ($) {...} print g 1, 2
		//	  Too many arguments ...      <- still a SIGNATURE, :5.34 has none
		//	use v5.36; no feature ":5.36"; sub g ($) {...} print g 1, 2
		//	  g[1]2                       <- a prototype again
		//	use v5.36; no feature ":5.40"; ...  g[1]2
		//
		// The same boundary the version arms already encode, because a
		// bundle IS the version's feature set: deparsing
		// `no feature ":5.36"` prints an expansion naming `'signatures'`,
		// and `use feature ":5.10"` prints only `'say', 'state', 'switch'`.
		if containsWord(text, "signatures") || featureBundleHasSignatures(text) {
			l.signatures = useSpelling
		}
		if useSpelling && containsWord(text, "class") {
			l.classSyntax = true
		}
		// shortcut: only a list naming `class` sets or clears it, so
		// `use feature ':all'` and a bare `no feature` leave it as it was.
		// Upgrade when the lexer reads feature bundles whole.
		if containsWord(text, "class") {
			l.classFeature = useSpelling
		}
		if containsWord(text, "apostrophe_as_package_separator") {
			l.noApostropheSeparator = !useSpelling
		}
	case Operator:
		// The `.` between the halves; keep the pending major.
		if text == "." {
			return
		}
		l.pendingVersionMajor = 0
	}
}

// noteApostropheBundle applies a `use VERSION` bundle to feature
// apostrophe_as_package_separator. A bundle replaces the feature set, so the
// version alone decides: :5.40 and earlier hold the feature, :5.41 onward do
// not. Measured 5.42.0: `use v5.40; $'x3` deparses as `$main::x3`, and
// `use v5.41; $'x3` as `$' x 3`.
func (l *lexer) noteApostropheBundle(text string) {
	if v, ok := versionAtLeast(text, 5, 41); ok {
		l.noApostropheSeparator = v
	}
}

// padDecimalVersion pads a decimal version's fraction to three digits, as
// perl reads it: `5.04` is 5.040, and `5.4` is 5.400. Measured on 5.42.0,
// `use 5.04` enables `:5.40`, and `use 5.4` dies "Perl v5.400.0 required".
// A bundle name is not a decimal version -- `:5.10` is 5.10 -- so only the
// Number arm of noteSignatures pads.
func padDecimalVersion(text string) string {
	dot := strings.IndexByte(text, '.')
	if dot < 0 || strings.Count(text, ".") != 1 {
		return text
	}
	for len(text)-dot-1 < 3 {
		text += "0"
	}
	return text
}

// versionPrefix reads the `v5` of a split `v5.36`.
func versionPrefix(text string) (int, bool) {
	if len(text) < 2 || (text[0] != 'v' && text[0] != 'V') {
		return 0, false
	}
	n := 0
	for i := 1; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return 0, false
		}
		n = n*10 + int(text[i]-'0')
	}
	return n, true
}

// minorAtLeast reads the `36` of a split `v5.36`, or the `036` of `5.036`.
func minorAtLeast(text string, want int) bool {
	n, digits := 0, 0
	for i := 0; i < len(text); i++ {
		if text[i] == '.' {
			break
		}
		if text[i] < '0' || text[i] > '9' {
			return false
		}
		n = n*10 + int(text[i]-'0')
		digits++
	}
	if digits >= 3 {
		n /= 10
	}
	return n >= want
}

// versionAtLeast parses `v5.36`, `5.036` and `5.36` and reports whether the
// version is at least major.minor.
func versionAtLeast(text string, major, minor int) (bool, bool) {
	s := text
	if len(s) > 0 && (s[0] == 'v' || s[0] == 'V') {
		s = s[1:]
	}
	dot := -1
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			dot = i
			break
		}
		if s[i] < '0' || s[i] > '9' {
			return false, false
		}
	}
	if dot <= 0 {
		return false, false
	}
	maj := 0
	for i := 0; i < dot; i++ {
		maj = maj*10 + int(s[i]-'0')
	}
	rest := s[dot+1:]
	min := 0
	digits := 0
	for i := 0; i < len(rest); i++ {
		if rest[i] == '.' {
			break
		}
		if rest[i] < '0' || rest[i] > '9' {
			return false, false
		}
		if digits < 3 {
			min = min*10 + int(rest[i]-'0')
		}
		digits++
	}
	// `5.036` writes the minor in three digits; `v5.36` in two. Both mean 36.
	// Only the first three digits of a decimal fraction count, so `5.036001`
	// is 5.36 too; measured, `use 5.042;` turns on the :5.42 bundle.
	if maj != major {
		return maj > major, true
	}
	return min >= minor, true
}

// featureBundleHasSignatures reports whether a quoted `feature` argument is a
// version bundle whose feature set includes signatures.
//
// A bundle is a version behind a colon -- `':5.36'` -- so this reads off the
// colon and hands the rest to versionAtLeast, which already knows the 5.35
// threshold. Measured 5.42.0 (see the call site for the runs): `:5.34` does
// not name signatures and `:5.36` and later do.
//
// The text still carries its quote delimiters, so the colon is at index 1 and
// not index 0. It is required to be THERE rather than merely somewhere:
// a feature name is `\w+` and a bundle is `:V.NN`, so a colon anywhere else
// means the string is neither. Searching loosely made `"a:5.36"` a bundle,
// which is not a thing perl accepts.
func featureBundleHasSignatures(text string) bool {
	if len(text) < 2 || text[1] != ':' {
		return false
	}
	rest := text[2:]
	// Stop at the closing delimiter, so `":5.36"` hands over `5.36` and not
	// `5.36"`. versionAtLeast wants digits and dots only.
	end := 0
	for end < len(rest) && (rest[end] == '.' || (rest[end] >= '0' && rest[end] <= '9')) {
		end++
	}
	ok, isVersion := versionAtLeast(rest[:end], 5, 35)
	return isVersion && ok
}

// containsWord reports whether s holds word as a whole token, so that
// `'signatures'` matches and `'no_signatures'` does not.
func containsWord(s, word string) bool {
	for i := 0; i+len(word) <= len(s); i++ {
		if s[i:i+len(word)] != word {
			continue
		}
		beforeOK := i == 0 || !isWordByte(s[i-1])
		j := i + len(word)
		afterOK := j == len(s) || !isWordByte(s[j])
		if beforeOK && afterOK {
			return true
		}
	}
	return false
}
