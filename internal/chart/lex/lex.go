// ABOUTME: The thin chart/lex: lexer.Tokenize up front, trivia to the next significant token, one table lookup per token.
// ABOUTME: Heredoc bodies go to their openers; a token no class admits, or an opener with no body, gets the empty set and the first such byte is kept.

// Package lex is the chart's lexer (spec §5.2, "A thin chart/lex"): the
// production lexer runs up front with its own expect machine, and each
// significant token is mapped to a terminal-set id through the compiled
// token table. Nothing grammar-specific is decided here.
package lex

import (
	"bytes"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/lexer"
)

// Lex is Map over Tokenize's tokens of src.
func Lex(src []byte, tt *grammar.TokenTable, hints ...Hint) (*Stream, int) {
	return Map(src, tokenize(src, BOM(src), lexer.StartState(), hints, tt), tt, hints...)
}

// LexDecoded is Lex for a source decoded from UTF-16 (Decode), which perl lexes with `use utf8` on from byte 0: Map
// over the tokens of lexer.TokenizeUTF8's state. Its offsets are into src, the decoded text.
func LexDecoded(src []byte, tt *grammar.TokenTable, hints ...Hint) (*Stream, int) {
	return Map(src, tokenize(src, 0, lexer.StartStateUTF8(), hints, tt), tt, hints...)
}

// Tokenize is src's tokens, a whole file, as lexer.Tokenize lexes it but for signatures, class and state, which are what the
// file's statements and hints turn on, block by block (hook). It reads no hint's Replaced, which Lex does. A UTF-8 byte order mark at byte 0 is dropped as perl's
// toke.c swallow_bom drops it, with no other effect (use utf8 stays off). Every token's offset is into src.
func Tokenize(src []byte, hints ...Hint) []lexer.Token {
	return tokenize(src, BOM(src), lexer.StartState(), hints, nil)
}

// BOM is the width of the UTF-8 byte order mark src opens with, 0 where it opens with none.
func BOM(src []byte) int {
	if bytes.HasPrefix(src, []byte{0xEF, 0xBB, 0xBF}) {
		return 3
	}
	return 0
}

// Map maps raw, src's tokens, through tt. It returns the stream, which
// shares raw rather than copying it, and the byte of the first token no class
// admits, or -1. Trivia attaches to the next significant token, and each
// heredoc body to the waiting opener whose tag its terminator line spells.
// hints are the feature calls the loader read behind the file's use statements and BEGIN blocks, in Pos order: each
// applies from the first token at or after its Pos to the end of the block that token is in.
func Map(src []byte, raw []lexer.Token, tt *grammar.TokenTable, hints ...Hint) (*Stream, int) {
	return mapTokens(src, raw, tt, nil, false, hints, nil)
}

// MapTyped is Map for typed Perl, a .tpm declaration file's tokens (lexer.TokenizeTyped), adjusted for what a
// declaration adds: the signatures feature is on from the first token, as TokenizeTyped lexes it, and a word after
// my, our or state is kept, since there it is a type (`our IO::Handle $x`), never a typed my's class name that toke.c
// consumes. Map's callers never take it, so a .pl file's tokens are unchanged.
func MapTyped(src []byte, raw []lexer.Token, tt *grammar.TokenTable) (*Stream, int) {
	return mapTokens(src, raw, tt, nil, true, nil, nil)
}

// Trace is what Map read and decided of each significant token of a file under one table: the view it interned, the
// class it gave the token, and whether the token is a heredoc opener whose body never came.
type Trace struct {
	views   []grammar.TokenView
	classes []grammar.Neighbour
	opened  map[int]bool
	// starred are the tokens whose class reads the table: a `*` (Glob) and a word x (Repeat), which Intern decides by
	// whether the table marks the class before them Completes. Repeat is read only by the next `*` or x's completes,
	// which is starred itself, so starring x is conservative, not needed for soundness.
	starred []int
}

// NewTrace is Map over raw, src's tokens, under tt, and its trace, whose tokens are the stream's.
func NewTrace(src []byte, raw []lexer.Token, tt *grammar.TokenTable) (*Stream, *Trace) {
	tr := &Trace{opened: map[int]bool{}}
	s, _ := mapTokens(src, raw, tt, tr, false, nil, nil)
	return s, tr
}

// View is the view Map interned for significant token k.
func (tr *Trace) View(k int) *grammar.TokenView { return &tr.views[k] }

// pred is the class of the token before significant token k.
func (tr *Trace) pred(k int) *grammar.Neighbour {
	if k == 0 {
		return &grammar.Boundary
	}
	return &tr.classes[k-1]
}

// Holds is whether Map maps the file under tt as it did under the trace's table. Every input to Map's state (the
// features, scopes, stashes, the typed my's it drops) and to each view is the raw tokens and the classes before them,
// and Intern decides a class from its view and the class before it alone, except Glob and Repeat; so if tt decides
// Glob on every `*` as the trace's table did, every class, view and token follows by induction. Repeat feeds only the
// next `*` or x's completes; checking it too, on x, is a conservative choice.
func (tr *Trace) Holds(tt *grammar.TokenTable) bool {
	var it grammar.Token
	for _, k := range tr.starred {
		if tt.Intern(&tr.views[k], tr.pred(k), &it); it.N != tr.classes[k] {
			return false
		}
	}
	return true
}

// Set is the terminal set Map gives significant token k under tt, where tr.Holds(tt): k and its neighbours interned
// under tt, then looked up.
func (tr *Trace) Set(tt *grammar.TokenTable, k int) int {
	if tr.opened[k] {
		return 0
	}
	var its [4]grammar.Token
	class := func(j int) int {
		if j < 0 || j >= len(tr.views) {
			return tt.Edge
		}
		tt.Intern(&tr.views[j], tr.pred(j), &its[j-k+2])
		return its[j-k+2].Class
	}
	p2, p1, next := class(k-2), class(k-1), class(k+1)
	class(k)
	return tt.Lookup(&its[2], p2, p1, next)
}

// mapTokens is Map, recording into tr when it is not nil; typed is MapTyped's. class is whether the prefix keyword at a
// byte, before a sub and after a word no keyword names, is decided to be the class of an indirect object (`foo async sub
// { 1 };` is `'async'->foo(sub { 1 })` where nothing declares foo); nil for none.
func mapTokens(src []byte, raw []lexer.Token, tt *grammar.TokenTable, tr *Trace, typed bool, hints []Hint, class func(at int) bool) (*Stream, int) {
	// text views src without copying it; nothing Map returns holds a string, so
	// the view lives only as long as this call, during which src is not written.
	text := unsafe.String(unsafe.SliceData(src), len(src))
	// Tokens is sized to the significant tokens rather than to raw, a third of which is trivia.
	sig := 0
	for _, t := range raw {
		if !lexer.IsTrivia(t.Kind) && t.Kind != lexer.HeredocBody {
			sig++
		}
	}
	s := &Stream{Raw: raw, Tokens: make([]Token, 0, sig)}
	first := -1
	// slots holds the last token and the one being interned, alternately, so
	// neither is copied (see grammar.TokenTable.Intern).
	var slots [2]grammar.Token
	pred, p2, p1 := &grammar.Boundary, tt.Edge, tt.Edge
	c := caches.Get().(*grammar.LookupCache)
	defer caches.Put(c)
	// done looks up the last token, now that its next neighbour's class is known.
	done := func(next int) {
		n := len(s.Tokens) - 1
		last, cur := &s.Tokens[n], &slots[n&1]
		last.TerminalSet = c.Lookup(tt, cur, p2, p1, next)
		if last.TerminalSet == 0 && first < 0 {
			first = raw[last.Index].Start
		}
		p2, p1 = p1, cur.Class
	}
	var opens []int // heredoc openers whose bodies have not come yet
	// on is the features in force, from the default bundle: toke.c reads isa and say as keywords only with their
	// feature on (keywords.c), and Map gives them a plain word's reading with it off (featureReading). A use or no
	// statement sets them (featuresAfter), and a hint call from its Pos, for the rest of its block, and the block's }
	// restores them from scopes; each change is recorded for resolve (Stream.Features).
	on := Features{On: defaultBundle}
	if typed {
		on.On |= FeatureSignatures
		s.Features = append(s.Features, FeatureChange{0, on}) // in force from the first token
	}
	scopes := make([]Features, 0, 16)
	var st stashes
	var kw declaredWords
	var bare []int   // prefix keywords with no sub after them
	minusIn := false // whether the last token is a minus right after a subscript's {
	for i, t := range raw {
		switch {
		case lexer.IsTrivia(t.Kind):
			continue
		case t.Kind == lexer.HeredocBody && len(s.Tokens) > 0:
			// A body goes to the first waiting opener whose tag its terminator line spells. Any other body's opener is
			// inside a quote-like (`"@{[ <<EOF ]}"`), one token to the lexer.
			// shortcut: that body goes to the token before it, not to the quote-like holding its opener, which only
			// Stream.Body and the tdt pairing read; upgrade when the lexer marks the quote-likes that open heredocs
			// (v0.1 01a1af25-7fc7-7e37-9fd8-ebf632fd461c).
			o, end := len(s.Tokens)-1, terminator(text[t.Start:t.End])
			for j, w := range opens {
				if r := raw[s.Tokens[w].Index]; tag(text[r.Start:r.End]) == end {
					o, opens = w, append(opens[:j], opens[j+1:]...)
					break
				}
			}
			s.Bodies = append(s.Bodies, Body{o, t})
			continue
		}
		for ; len(hints) > 0 && hints[0].Pos <= t.Start; hints = hints[1:] {
			if h := hints[0]; len(h.Stashes) > 0 {
				for _, n := range h.Stashes {
					st.any = st.any || n == AnyStash
					st.add(n)
				}
				continue
			} else if len(h.Replaced) > 0 {
				continue // the lexer's alone
			} else if len(h.Keywords) > 0 {
				kw.set(h.Keywords)
				continue
			}
			on = on.Call(hints[0].On, hints[0].Features)
			s.Features = append(s.Features, FeatureChange{len(s.Tokens), on}) // in force at this token, not after it
		}
		word := t.Kind == lexer.Word
		declared := NoKeyword
		if word && len(kw.on) > 0 {
			declared = kw.at(raw, i, text, pred, pred.Brace == grammar.BraceSubscript || st.brace || minusIn)
			if declared == PrefixKeyword {
				// after a word no keyword names it may be the class of an indirect object, whose method that word is
				method := pred.Kind == lexer.Word && !lexer.IsKeyword(pred.Text)
				if !kw.prefixes(raw, i, text, st.prev, on.On&FeatureClass != 0) {
					if !method { // perl refuses it before anything but a sub, but for such a class (`new async(1)`)
						bare = append(bare, len(s.Tokens))
					}
				} else if !method || class == nil || !class(t.Start) {
					if method {
						s.unsure = append(s.unsure, t.Start)
					}
					// shortcut: the lexer still reads the sub's parentheses by the signatures feature, so where it is off
					// `async sub f ($$)` and `async sub f ($x)`, which perl refuses, are accepted; upgrade if one is found.
					// the sub after it is declared as it would be without it, so it has no token
					kw.keep(raw[significant(raw, i)].Start, declared)
					continue
				}
			}
		}
		minusIn = pred.Brace == grammar.BraceSubscript && is(raw, i, text, lexer.Operator, "-")
		if word && !typed && st.prev != "" && st.typedClass(t, text, on) {
			st.prev = "" // one class name alone
			continue     // toke.c consumes a typed my's class name (KEY_my's PL_in_my_stash) and emits no token for it
		}
		if word || t.Kind == lexer.Variable {
			st.note(raw, i, text, on, pred)
		} else {
			st.prev, st.brace = "", t.Kind == lexer.Operator && t.End-t.Start == 1 && text[t.Start] == '{' && sigilled(pred)
		}
		reading, was := byte(0), on
		switch n := t.End - t.Start; t.Kind {
		case lexer.Operator:
			if n == 1 && text[t.Start] == '{' {
				kw.open(len(scopes))
				scopes = append(scopes, on)
			}
		case lexer.CloseBracket:
			if text[t.Start] == '}' && len(scopes) > 0 {
				on, scopes = scopes[len(scopes)-1], scopes[:len(scopes)-1]
				kw.close(len(scopes))
			}
		case lexer.Word:
			switch w := text[t.Start:t.End]; {
			case n == 3 && w == "use" || n == 2 && w == "no":
				on = featuresAfter(raw, i, text, on)
			case n == 3 && w == "isa":
				reading = featureReading(on, FeatureIsa)
			case n == 3 && w == "say":
				reading = featureReading(on, FeatureSay)
			}
		}
		switch declared {
		case TermKeyword:
			reading = termReading
			kw.keep(t.Start, declared)
		case StatementKeyword:
			reading = statementReading
			kw.keep(t.Start, declared)
		}
		s.change(was, on)
		t.TermFollows = t.TermFollows || t.Kind == lexer.Variable && lopScalar(raw, i, text, s.Tokens)
		it := &slots[len(s.Tokens)&1]
		lc, bl := false, false // both are a word's
		if word {
			lc, bl = lineColon(raw, i, text), blanks(raw, i, text)
		}
		var v grammar.TokenView
		if t.Kind == lexer.Operator && t.End-t.Start == 1 && text[t.Start] == '*' {
			v.PunctName = punctName(raw, significant(raw, i), text)
		}
		intern(tt, text, t, lc, bl, reading, pred, &v, it)
		if tr != nil {
			if t.Kind == lexer.Operator && v.Text == "*" || word && v.Text == "x" {
				tr.starred = append(tr.starred, len(s.Tokens))
			}
			tr.views, tr.classes = append(tr.views, v), append(tr.classes, it.N)
		}
		if len(s.Tokens) > 0 {
			done(it.Class)
		}
		if t.Kind == lexer.HeredocOpen {
			opens = append(opens, len(s.Tokens))
		}
		s.Tokens = append(s.Tokens, Token{Index: i})
		pred = &it.N
	}
	if len(s.Tokens) > 0 {
		done(tt.Edge)
	}
	// An opener whose body never came is a heredoc perl cannot find the terminator of: no class admits it. toke.c croaks
	// there and internal/lexer does not (v0.1 01a1af7c-3b8b), so its files are on lex-unmapped-known.txt.
	// Nor does any admit a prefix keyword with no sub after it.
	for _, o := range append(opens, bare...) {
		s.Tokens[o].TerminalSet = 0
		if tr != nil {
			tr.opened[o] = true
		}
		if b := raw[s.Tokens[o].Index].Start; first < 0 || b < first {
			first = b
		}
	}
	s.Stashes, s.Declared = st.made, kw.read
	return s, first
}

// lopScalar is whether raw[i] is a scalar after which toke.c may read a + or - as the unary operator, a term after the
// scalar (yyl_dollar's `print $fh -1` branch, which internal/lexer marks TermFollows only after its own handle takers
// and with nothing but whitespace before the operator): a space right after the scalar, then, past any whitespace and
// comments, a + or - that neither a space nor = follows, where the scalar directly follows a word (`CORE::say $x -1`)
// or a keyword's ( (`die($x -1)`). return is an OLDLOP and grep is excepted by name, so neither ever does it. before
// is the tokens before raw[i]. The answer may be yes where toke.c's is no; it is never no where toke.c's is yes.
func lopScalar(raw []lexer.Token, i int, text string, before []Token) bool {
	t, k := raw[i], len(before)-1
	if text[t.Start] != '$' || k < 0 || t.End == len(text) || !space(text[t.End]) {
		return false
	}
	n := significant(raw, i)
	if !is(raw, n, text, lexer.Operator, "-") && !is(raw, n, text, lexer.Operator, "+") ||
		raw[n].End == len(text) || space(text[raw[n].End]) || text[raw[n].End] == '=' {
		return false
	}
	p := raw[before[k].Index]
	paren := k > 0 && p.Kind == lexer.Operator && text[p.Start:p.End] == "("
	if paren {
		p = raw[before[k-1].Index]
	}
	w := strings.TrimPrefix(text[p.Start:p.End], "CORE::")
	return p.Kind == lexer.Word && w != "return" && w != "grep" && (!paren || lexer.IsKeyword(w))
}

// space is toke.c's isSPACE.
func space(c byte) bool { return c == ' ' || c >= '\t' && c <= '\r' }

// punctName is whether raw[n] is a glob's name no word is: one punctuation byte, a caret name (`^R`), or digits, which
// internal/lexer emits as a Number.
func punctName(raw []lexer.Token, n int, text string) bool {
	if n < len(raw) && raw[n].Kind == lexer.Number {
		return globDigits(text[raw[n].Start:raw[n].End])
	}
	if n >= len(raw) || raw[n].Kind != lexer.Word {
		return false
	}
	c := text[raw[n].Start]
	return (raw[n].End-raw[n].Start == 1 || c == '^') && c < 0x80 && (unicode.IsPunct(rune(c)) || unicode.IsSymbol(rune(c))) && c != '_'
}

// stashes are the packages a file has made so far, as far as its tokens show, and the significant word before the
// current token: what a typed my's class name needs (typedClass).
type stashes struct {
	made map[string]bool
	any  bool   // something not read may have made any other (AnyStash)
	prev string // the last significant token's text if it was a Word, else ""
	// brace is whether the last significant token was a `{` right after a sigil or a cast (`$`, `@`, `%`, `&` or a
	// glob's `*`), which opens a name where a word and its `}` are all it holds (`@{Foo::x}`, `&{Foo::bar}`).
	brace bool
}

// startStashes are the stashes the pinned perl (94e50866) starts with, measured by `my X $f;` under perl -c.
var startStashes = map[string]bool{"main": true, "UNIVERSAL": true, "CORE": true, "CORE::GLOBAL": true,
	"Internals": true, "utf8": true, "re": true, "version": true, "PerlIO": true, "PerlIO::Layer": true, "Regexp": true,
	"DB": true, "DynaLoader": true, "Exporter": true, "constant": true, "IO": true, "IO::File": true,
	"IO::Seekable": true, "IO::Handle": true, "Tie": true, "Tie::Hash": true, "Tie::Hash::NamedCapture": true,
	"mro": true, "builtin": true}

// typedClass is whether t is a typed my's class name: a word after my, our or state (its feature on) other than
// sub or method, naming a stash that exists. toke.c croaks "No such class" for any other, so that word is kept and,
// with no reading the grammar takes there, refuses.
// shortcut: a stash made other than by package, class, use, no, require or a symbol's qualified name in code before it
// (an interpolated "$Foo::x", an s///e replacement, a print's filehandle `print Foo::x "a"`) is not seen, so that typed
// my is refused; upgrade when a corpus shows one. What the modules a file loads make, the loader's hints say.
func (st *stashes) typedClass(t lexer.Token, text string, on Features) bool {
	if t.Kind != lexer.Word || st.prev != "my" && st.prev != "our" && (st.prev != "state" || on.On&FeatureState == 0) {
		return false
	}
	w := text[t.Start:t.End]
	if strings.HasPrefix(w, "::") {
		return false // perl reads `my ::Foo` as a syntax error
	}
	w = stashName(strings.TrimSuffix(w, "::")) // `my Foo::` is Foo, `my main::::` the stash named "" (main::::)
	return w != "sub" && w != "method" && (st.any || w == "__PACKAGE__" || startStashes[w] || st.made[w])
}

// versionEnds reports whether a v-string whose word ends at end is a version, as toke.c's S_force_version decides:
// it walks digits, _ and . past the word (`v5_1. 1` is the version `v5_1.`), then wants an isSPACE_A byte, ;, {, }
// or the end of the source. Any other byte (`require v5_1, 1`) leaves it a module name.
func versionEnds(text string, end int) bool {
	for end < len(text) && (text[end] >= '0' && text[end] <= '9' || text[end] == '_' || text[end] == '.') {
		end++
	}
	return end >= len(text) || strings.IndexByte(" \t\n\v\f\r;{}", text[end]) >= 0
}

// stashName is the stash a qualified name n names, as perl reads it: ' is ::, and one leading :: and then any number
// of main:: name nothing more (`::main::main::Foo'Bar` is Foo::Bar, `main::::Foo` is ::Foo, inside the stash named
// "", and `Foo::` is a stash inside Foo).
func stashName(n string) string {
	n = strings.TrimPrefix(strings.ReplaceAll(n, "'", "::"), "::")
	for strings.HasPrefix(n, "main::") {
		n = n[6:]
	}
	return n
}

// add records stash n and each stash it is nested in.
func (st *stashes) add(n string) {
	if st.made == nil {
		st.made = map[string]bool{}
	}
	for k := 0; k <= len(n); k++ {
		if k == len(n) || strings.HasPrefix(n[k:], "::") {
			st.made[n[:k]] = true // "" too: main:: is in no stash, so only main::::'s parts name it
		}
	}
}

// sigilled is whether pred, a token's predecessor, is a sigil or a cast: `$`, `@`, `%`, `&` or a glob's `*`.
func sigilled(pred *grammar.Neighbour) bool {
	return pred.Kind == lexer.FuncSigil || pred.Kind == lexer.DerefSigil ||
		pred.Kind == lexer.Operator && pred.Text == "*" && pred.Glob // the grammar's glob-sigil test
}

// note records the stashes raw[i], a word or a variable, makes, each with every stash it is nested in: the name after
// package, class (its feature on), use, no or require, and each
// package a qualified name passes through where perl makes a symbol of it -- a variable (`$Foo::x`, `$ Foo::x`), a
// word after a sigil (`&Foo::bar`, a glob's `*Foo::x`), a word alone in the braces after a sigil or cast
// (`@{Foo::x}`, `*{ Foo::x }`), a word called with ( (`Foo::bar()`), a word before -> that no method name follows
// (`Foo::bar->[0]`, `Foo::bar->@*`), or a sub's or format's name (`sub Foo::bar`, `format Foo::x =`). A bareword, class or method name
// (`Foo::bar;`, `Foo::Bar->x`, `Foo::bar->$m`, `$x->Foo::bar()`) makes none. Neighbours are significant tokens, so
// whitespace, comments and POD between them do not count. pred is the class of the token before raw[i].
func (st *stashes) note(raw []lexer.Token, i int, text string, on Features, pred *grammar.Neighbour) {
	t := raw[i]
	tx := text[t.Start:t.End]
	prev, brace := st.prev, st.brace
	st.prev, st.brace = "", false
	if t.Kind == lexer.Word {
		st.prev = strings.TrimPrefix(tx, "CORE::") // toke.c reads CORE::kw as kw
	}
	if t.Kind == lexer.Word && (prev == "package" || prev == "use" || prev == "no" || prev == "require" ||
		prev == "class" && on.On&FeatureClass != 0) &&
		!(prev != "package" && prev != "class" && len(tx) > 1 && tx[0] == 'v' && tx[1] >= '0' && tx[1] <= '9' &&
			strings.Trim(tx[1:], "0123456789_") == "" && versionEnds(text, t.End)) {
		// a v-string after use, no or require is a version, not a module
		st.add(stashName(tx))
	}
	if !qualified(tx) {
		return
	}
	if t.Kind == lexer.Word && !(sigilled(pred) || prev == "sub" || prev == "format") {
		n := significant(raw, i)
		switch {
		case pred.Kind == lexer.Operator && pred.Text == "->":
			return // a method's name
		case brace && tx[0] != ':' && is(raw, n, text, lexer.CloseBracket, "}"):
			// scan_ident reads `{Foo::x}` as the name; `{::Foo::x}` is a block holding a string
		case is(raw, n, text, lexer.Operator, "("):
		case is(raw, n, text, lexer.Operator, "->"):
			if m := significant(raw, n); m < len(raw) && (raw[m].Kind == lexer.Word ||
				raw[m].Kind == lexer.Variable && text[raw[m].Start] == '$' && text[raw[m].End-1] != '*') {
				return // a class name: a method (`->m`, `->$m`, `->${...}`) follows, where a deref (`->$*`) does not
			}
		default:
			return // a bareword
		}
	}
	// the symbol's stash is all of its name before the last ::
	name := strings.ReplaceAll(strings.TrimRight(strings.TrimLeft(tx, "$@%&*#{ \t\n"), "} \t\n"), "'", "::")
	if k := strings.LastIndex(name, "::"); k > 0 { // `$::x` is main's
		st.add(stashName(name[:k]))
	}
}

// qualified is whether s holds :: or ', a package separator; a byte loop, as the words it reads are short.
func qualified(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '\'' || s[i] == ':' && i+1 < len(s) && s[i+1] == ':' {
			return true
		}
	}
	return false
}

// significant is the index of the first significant token after raw[i], len(raw) if none.
func significant(raw []lexer.Token, i int) int {
	for i++; i < len(raw) && (lexer.IsTrivia(raw[i].Kind) || raw[i].Kind == lexer.HeredocBody); i++ {
	}
	return i
}

// is is whether raw[n] exists and is a token of kind k spelling s.
func is(raw []lexer.Token, n int, text string, k lexer.Kind, s string) bool {
	return n < len(raw) && raw[n].Kind == k && text[raw[n].Start:raw[n].End] == s
}

// caches lends each Map call its own LookupCache, so concurrent calls never share one, and a cache keeps its
// answers from one file to the next.
var caches = sync.Pool{New: func() any { return new(grammar.LookupCache) }}

// tag is a heredoc opener's terminator without an indent: `<<"EOF"`, `<<~ EOF`, `<<\EOF` and `<<'  EOF'` are all EOF.
func tag(opener string) string {
	return strings.TrimLeft(strings.Trim(strings.TrimLeft(opener, "<~ \t\\"), "\"'`"), " \t")
}

// terminator is a heredoc body's last line, the one that ended it, without its line break or an indent.
func terminator(body string) string {
	body = strings.TrimSuffix(strings.TrimSuffix(body, "\n"), "\r")
	return strings.TrimLeft(body[strings.LastIndexByte(body, '\n')+1:], " \t")
}

// plainReading is the reading featureReading gives a word whose feature is off: a plain word's alone.
const plainReading = 'p'

// termReading and statementReading are those of a word a declaration makes a keyword of that kind.
const (
	termReading      = 't'
	statementReading = 's'
)

// featureReading is the reading of a word toke.c decides by feature f, under on: plainReading with f off, 0 (its
// keyword's) with f on.
func featureReading(on Features, f Feature) byte {
	if on.On&f == 0 {
		return plainReading
	}
	return 0
}

// intern interns t's key in tt into it, given its predecessor's class, writing the view it reads into v; reading is
// featureReading's for a word decided by a feature, a declared keyword's for one, else 0.
func intern(tt *grammar.TokenTable, text string, t lexer.Token, lc, bl bool, reading byte, pred *grammar.Neighbour, v *grammar.TokenView, it *grammar.Token) {
	tx := text[t.Start:t.End]
	switch reading {
	case plainReading:
		tx = grammar.PlainIsa
	case termReading:
		tx = grammar.TermKeyword
	case statementReading:
		tx = grammar.StatementKeyword
	}
	if t.LexSub && lexer.IsKeyword(tx) {
		tx = grammar.PlainWord
	}
	var next byte // 0 at the end of the file, which ends a version as toke.c's NUL does
	if t.Kind == lexer.Number && t.End < len(text) {
		next = text[t.End]
	}
	// v is written field by field: a literal is built aside and copied with wide loads, which stall on its narrow stores.
	p, g := prefix(t.Kind, tx, next), (lc || t.Kind == lexer.Variable) && global(t.Kind, text[t.Start:t.End])
	if t.Kind == lexer.Number && pred.Kind == lexer.Operator && pred.Text == "*" && globDigits(tx) {
		p = grammar.GlobDigits // a glob's name if the * is a glob's sigil, which the table decides
	}
	if p == grammar.CoreQualified {
		tx = tx[6:] // toke.c's yyl_key_core reads CORE::kw as kw; decided before v is written, which reading v back would stall
	}
	v.Kind, v.Text, v.OpensBlock, v.TermFollows, v.Prefix = t.Kind, tx, t.OpensBlock, t.TermFollows, p
	v.Global, v.LineColon, v.Blanks = g, lc, bl
	tt.Intern(v, pred, it)
}

// Feature is a set of the features feature.pm names that the chart reads, one bit each, and the utf8 pragma.
type Feature uint32

// The features the chart reads: isa and say here, the rest in resolve; and utf8, a pragma rather than a feature.
const (
	FeatureIsa Feature = 1 << iota
	FeatureSignatures
	FeatureTry
	FeatureDefer
	FeatureClass
	FeatureState
	FeatureSwitch
	FeatureCurrentSub
	FeatureFc
	FeatureEvalbytes
	FeatureKeywordAny
	FeatureKeywordAll
	FeatureIndirect
	FeatureBarewordFilehandles
	FeatureSay
	FeatureSmartmatch
	FeatureApostrophe // apostrophe_as_package_separator
	FeatureUTF8
	featureAll = FeatureApostrophe<<1 - 1 // every feature, as :all names them; utf8 is none
	// defaultBundle is perl 5.42.0's default feature bundle, of the features the chart reads: on before any use
	// VERSION, after a bare `no feature`, and after a use VERSION below 5.9.5.
	defaultBundle = FeatureIndirect | FeatureBarewordFilehandles | FeatureSmartmatch | FeatureApostrophe
)

// Features is the features on at a byte: every other is off. What the loader could not read of an import is taken as
// absent, its gap at the use, so none is in doubt.
type Features struct{ On Feature }

// featureNames are the features by the names feature.pm and experimental.pm take.
var featureNames = map[string]Feature{"isa": FeatureIsa, "signatures": FeatureSignatures, "try": FeatureTry,
	"defer": FeatureDefer, "class": FeatureClass, "state": FeatureState, "switch": FeatureSwitch,
	"current_sub": FeatureCurrentSub, "fc": FeatureFc, "evalbytes": FeatureEvalbytes, "keyword_any": FeatureKeywordAny,
	"keyword_all": FeatureKeywordAll, "indirect": FeatureIndirect, "bareword_filehandles": FeatureBarewordFilehandles,
	"say": FeatureSay, "smartmatch": FeatureSmartmatch, "apostrophe_as_package_separator": FeatureApostrophe,
	":all": featureAll, ":default": defaultBundle}

// bundle is the features of feature.pm's bundle for version v (minor*1000+patch, as version reads it), as use VERSION
// and :5.m name it; the :5.10 bundle applies from 5.9.5, as feature.pm's `$feature_bundle{"5.9.5"}` does, and the
// default bundle below it. The bundles are perl 5.42.0's (`perl -e 'require feature; print
// "@{$feature::feature_bundle{"5.36"}}"'`).
func bundle(v int) Feature {
	m := v / 1000
	if v < 9005 {
		return defaultBundle
	}
	f := FeatureState | FeatureSay
	if m < 35 {
		f |= FeatureSwitch | FeatureIndirect
	}
	if m < 37 {
		f |= FeatureBarewordFilehandles
	}
	if m < 41 {
		f |= FeatureSmartmatch | FeatureApostrophe
	}
	if m >= 15 {
		f |= FeatureCurrentSub | FeatureFc | FeatureEvalbytes
	}
	if m >= 35 {
		f |= FeatureIsa | FeatureSignatures
	}
	if m >= 39 {
		f |= FeatureTry
	}
	return f
}

// featuresAfter is the features in force after the use or no statement at raw[i], given on before it, as feature.pm
// and experimental.pm set them: a feature or experimental statement turns on (use) or off (no) each feature it names,
// and each of a bundle's (:all, :5.36); a bare `no feature` returns to the default bundle; use VERSION replaces them
// with its version's bundle; and use utf8 and no utf8 turn the pragma on and off, which none of the others touches.
// What any other module's import, a BEGIN block or a list item that is no quoted name changes is the loader's to read
// (Map's hints), or a gap there.
// shortcut: a feature turned on in a string eval is not seen; upgrade if a corpus file needs one.
func featuresAfter(raw []lexer.Token, i int, text string, on Features) Features {
	use := text[raw[i].Start] == 'u'
	j := i + 1
	for j < len(raw) && lexer.IsTrivia(raw[j].Kind) {
		j++
	}
	if j == len(raw) {
		return on
	}
	w := text[raw[j].Start:raw[j].End]
	switch k := raw[j].Kind; {
	case k == lexer.Word && (w == "feature" || w == "experimental"):
		given := false // a list, () and qw() included, which calls no import where it is empty
		after := false // after a value, where a + is addition; before one it changes nothing (`+'say'`)
		for j++; j < len(raw) && raw[j].Kind != lexer.Semicolon && !is(raw, j, text, lexer.CloseBracket, "}"); j++ {
			switch k := raw[j].Kind; {
			case lexer.IsTrivia(k) || k == lexer.Number: // a version: `use feature 1.89 'say'`
				continue
			case is(raw, j, text, lexer.Operator, "+") && !after:
				continue
			case is(raw, j, text, lexer.Operator, ",") || is(raw, j, text, lexer.Operator, "=>") ||
				is(raw, j, text, lexer.Operator, "(") || is(raw, j, text, lexer.CloseBracket, ")"):
				given, after = true, is(raw, j, text, lexer.CloseBracket, ")")
				continue
			case k != lexer.Quote:
				return on // `use feature @f`, whose gap is the loader's
			}
			given, after = true, true
			for _, f := range strings.FieldsFunc(quoted(text[raw[j].Start:raw[j].End]), notName) {
				on = on.named(use, f)
			}
		}
		if !given && !use && w == "feature" {
			return utf8Of(on, Features{On: defaultBundle}) // `no feature` returns to the default bundle
		}
	case k == lexer.Word && w == "utf8":
		if n := significant(raw, j); n < len(raw) && text[raw[n].Start:raw[n].End] == "(" {
			return on // `use utf8 ()` calls no import
		}
		if use {
			on.On |= FeatureUTF8
		} else {
			on.On &^= FeatureUTF8
		}
	case use && (k == lexer.Number || k == lexer.Quote && (w[0] == 'v' || '0' <= w[0] && w[0] <= '9')):
		on = utf8Of(on, Features{On: bundle(version(w))})
	}
	return on
}

// utf8Of is f with utf8 as it is in on.
func utf8Of(on, f Features) Features {
	f.On = f.On&^FeatureUTF8 | on.On&FeatureUTF8
	return f
}

// quoted is a quote-like's contents: its text without the operator's letters and the delimiters.
func quoted(s string) string {
	s = strings.TrimLeft(s, "qw")
	if len(s) < 2 {
		return ""
	}
	return s[1 : len(s)-1]
}

func notName(r rune) bool {
	return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '(' || r == ')'
}

// version is a Perl 5 version (`v5.36`, `5.36.0`, `5.036`, `5.036_000`) as minor*1000+patch, or -1; a bundle's (`:5.36`) reads as `v5.36`.
// A decimal version's minor is the first three digits after its point and its patch the next three; a dotted one's, the
// second and third parts.
func version(v string) int {
	dotted := strings.HasPrefix(v, "v") || strings.Count(v, ".") > 1
	parts := strings.Split(strings.ReplaceAll(strings.TrimPrefix(v, "v"), "_", ""), ".")
	if len(parts) < 2 || parts[0] != "5" {
		return -1
	}
	m, p := parts[1], "0"
	if dotted && len(parts) > 2 {
		p = parts[2]
	} else if !dotted {
		m += "000000"
		m, p = m[:3], m[3:6]
	}
	n, err := strconv.Atoi(m)
	q, perr := strconv.Atoi(p)
	if err != nil || perr != nil {
		return -1
	}
	return n*1000 + q
}

// keywords are the words CORE:: may qualify, looked up only for a word that opens with CORE::.
var keywords = func() map[string]bool {
	m := map[string]bool{}
	for _, k := range lexer.Keywords() {
		m[k] = true
	}
	return m
}()

// global is whether a word, or a `$` variable, is no plain name (a variable's name as varName gives it): it has a package separator or another
// character an identifier lacks (`$1`, `$^W`, `$'`), or it is the variable `$_`. A `my` declares only plain names.
func global(k lexer.Kind, tx string) bool {
	switch k {
	case lexer.Word:
		return !plainName(tx)
	case lexer.Variable:
		if len(tx) < 2 || tx[0] != '$' {
			return false
		}
		n := varName(tx[1:])
		return n == "_" || !plainName(n)
	}
	return false
}

// varName is a variable's name without the whitespace and comments after its sigil and without braces, with the
// whitespace inside them: the lexer keeps `${ e }` and `$ e` as one token, which perl reads as `$e`.
func varName(s string) string {
	const blank = " \t\n\r\f\v"
	s = skipBlank(s)
	if len(s) > 1 && s[0] == '{' && s[len(s)-1] == '}' {
		s = strings.TrimRight(skipBlank(s[1:len(s)-1]), blank)
	}
	return s
}

// skipBlank is s without the blanks and the `#...` comments, each to its newline, that open it.
func skipBlank(s string) string {
	for {
		for s != "" && (s[0] == ' ' || s[0]-'\t' <= '\r'-'\t') { // strings.TrimLeft's cutset scan cost more than the name
			s = s[1:]
		}
		i := strings.IndexByte(s, '\n')
		if s == "" || s[0] != '#' || i < 0 {
			return s
		}
		s = s[i+1:]
	}
}

// plainName is whether s is a letter or _ (or a UTF-8 byte) and then those and digits: an identifier.
func plainName(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b != '_' && b|0x20-'a' >= 26 && b < 0x80 && (i == 0 || b-'0' >= 10) {
			return false
		}
	}
	return s != ""
}

// lineColon is whether raw[i], a word, is followed by a one-byte colon with at most one whitespace token,
// holding no newline, between: toke.c labels a word only when the colon is on its line.
func lineColon(raw []lexer.Token, i int, src string) bool {
	if raw[i].Kind != lexer.Word {
		return false
	}
	j := i + 1
	if j < len(raw) && raw[j].Kind == lexer.Whitespace && !strings.Contains(src[raw[j].Start:raw[j].End], "\n") {
		j++
	}
	return j < len(raw) && raw[j].Kind == lexer.Operator && raw[j].End-raw[j].Start == 1 && src[raw[j].Start] == ':'
}

// blanks is whether raw[i], a word, is a plain name that a closing bracket follows, and that only spaces or tabs
// separate from the token on either side and, when that is a minus, from the one before it: where toke.c's
// yyl_leftcurly (toke.c:6656-6679) forces a word to a string. It reads the gaps between tokens, not the bytes.
func blanks(raw []lexer.Token, i int, src string) bool {
	if raw[i].Kind != lexer.Word {
		return false
	}
	// Most words fail here, before any gap is read.
	k := i + 1
	if k < len(raw) && raw[k].Kind == lexer.Whitespace {
		k++
	}
	if k >= len(raw) || raw[k].Kind != lexer.CloseBracket || skipBlanks(raw, i+1, 1, src) < 0 {
		return false
	}
	j := skipBlanks(raw, i-1, -1, src)
	if j >= 0 && raw[j].Kind == lexer.Operator && src[raw[j].Start:raw[j].End] == "-" {
		j = skipBlanks(raw, j-1, -1, src)
	}
	return j >= -1 && plainName(src[raw[i].Start:raw[i].End])
}

// skipBlanks is the index of the token past raw[j], a whitespace token of spaces and tabs, stepping by step, or j
// itself when raw[j] is not one; -2 when the token reached is other trivia (a newline, a comment), and -1 when the file's edge is.
func skipBlanks(raw []lexer.Token, j, step int, src string) int {
	if j >= 0 && j < len(raw) && raw[j].Kind == lexer.Whitespace && strings.Trim(src[raw[j].Start:raw[j].End], " \t") == "" {
		j += step
	}
	if j >= 0 && j < len(raw) && lexer.IsTrivia(raw[j].Kind) {
		return -2
	}
	return j
}

// globDigits is whether tx is what scan_ident reads as a glob's name after `*`: decimal digits, no leading 0 but 0.
func globDigits(tx string) bool {
	if tx == "" || len(tx) > 1 && tx[0] == '0' {
		return false
	}
	for i := 0; i < len(tx); i++ {
		if tx[i] < '0' || tx[i] > '9' {
			return false
		}
	}
	return true
}

// versionShape is a Number's version class for the key, which drops its text: grammar.VersionStrict
// for one toke.c's force_strict_version reads as a version (0 or a digit run without a leading zero,
// then an optional . and digits), grammar.VersionLax for the rest of what force_version reads (a
// digit, then digits, _ and .), and 0 for any other. Both need the byte after the number, next, to be
// whitespace, ;, {, } or the end of the file: a number that something else follows is a term to toke.c,
// whatever its digits (`use lib 1.2, 3`).
func versionShape(tx string, next byte) byte {
	if next != 0 && next != ';' && next != '{' && next != '}' && next != ' ' && (next < '\t' || next > '\r') {
		return 0
	}
	if tx == "" || tx[0] < '0' || tx[0] > '9' {
		return 0
	}
	strict, dots := true, 0
	for i := 0; i < len(tx); i++ {
		switch c := tx[i]; {
		case c >= '0' && c <= '9':
		case c == '.':
			dots++
			strict = strict && i+1 < len(tx) && dots == 1
		case c == '_':
			strict = false
		default:
			return 0
		}
	}
	// a leading zero is strict only alone before the point
	if strict && tx[0] == '0' && len(tx) > 1 && tx[1] != '.' {
		strict = false
	}
	if strict {
		return grammar.VersionStrict
	}
	return grammar.VersionLax
}

// constantDoubleQuote is whether toke.c's yyl_dblquote leaves a "…" OP_CONST: it holds no $, @, \ or non-ASCII
// byte once scan_str has dropped the \ of an escaped ".
func constantDoubleQuote(tx string) bool {
	for i := 1; i < len(tx)-1; i++ {
		switch c := tx[i]; {
		case c == '\\' && tx[i+1] == '"':
			i++
		case c == '$', c == '@', c == '\\', c >= 0x80:
			return false
		}
	}
	return true
}

// constantHeredoc is whether S_scan_heredoc makes an opener OP_CONST: its tag quoted with ', or with \ (`<<\E`).
func constantHeredoc(tx string) bool {
	tx = strings.TrimPrefix(tx[2:], "~")
	return strings.HasPrefix(tx, `\`) || strings.HasPrefix(strings.TrimLeft(tx, " \t"), "'")
}

// IsReadlineTerm reports whether a Readline token's text is `<FH>`, `<$fh>` or `<>`.
//
// Angle-delimited is not enough -- `<*.c>` is a GLOB, a different op, and
// reporting a readline there is a claim perl contradicts. Measured on 5.42.0:
//
//	<>          readline      <*.c>       glob
//	<$fh>       readline      <$h{x}>     glob
//	<FH>        readline      <a b>       glob
//	<STDIN>     readline
//	<My::Handle> readline
//
// The rule perl applies: readline iff the content is empty, a plain
// `$scalar`, or a bareword identifier. Anything else -- a subscript, a
// space, a metacharacter -- is a glob pattern.
func IsReadlineTerm(text string) bool {
	if len(text) < 2 || text[0] != '<' || text[len(text)-1] != '>' {
		return false
	}
	inner := text[1 : len(text)-1]
	if inner == "" {
		return true // <>
	}
	if inner[0] == '$' {
		inner = inner[1:]
		if inner == "" {
			return false // `<$>` is not a handle
		}
	}
	// A bareword identifier, `::` allowed for a package-qualified handle.
	//
	// Runes, not bytes. `use utf8` widens the identifier class, and
	// t/uni/readline.t reads `<hòฟ>` -- which perl compiles to readline,
	// measured. An ASCII-only loop calls that a glob and loses the site.
	// A single `:` is accepted, not only `::`. Measured: `<a:b>` compiles to
	// readline, so perl's rule here is looser than its rule for a package
	// name and this follows perl rather than the tidier guess.
	for _, r := range inner {
		switch {
		case r == '_' || r == ':':
		case r < utf8.RuneSelf:
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
				return false
			}
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			return false
		}
	}
	return true
}

// prefix is a variable's sigil (`#` for `$#`), a quote's class (its opening
// quote, or its operator: `Q` for qq, `y` for tr), grammar.ConstantString for a "…", heredoc opener or readline
// toke.c returns as THING, a number's versionShape or grammar.PackageName for a word ending in ::; 0 for anything else.
// shortcut: a readline's name is read as IsReadlineTerm reads it, non-ASCII letters included, where toke.c takes
// them only under use utf8; upgrade if a file globs a non-ASCII name without it.
func prefix(k lexer.Kind, tx string, next byte) byte {
	switch {
	case k == lexer.Number:
		return versionShape(tx, next)
	case k == lexer.Variable && len(tx) > 2 && tx[:2] == "$#":
		return '#'
	case k == lexer.Variable && tx != "":
		return tx[0]
	case k == lexer.Word && len(tx) > 2 && tx[len(tx)-1] == ':' && tx[len(tx)-2] == ':':
		return grammar.PackageName
	case k == lexer.Word && tx[0] == 'C' && len(tx) > 6 && tx[:6] == "CORE::" && keywords[tx[6:]]:
		return grammar.CoreQualified
	case k == lexer.HeredocOpen && constantHeredoc(tx), k == lexer.Readline && (tx == "<<>>" || IsReadlineTerm(tx)),
		k == lexer.Quote && tx != "" && tx[0] == '"' && constantDoubleQuote(tx):
		return grammar.ConstantString
	case k != lexer.Quote || tx == "":
		return 0
	}
	n := 0
	for n < len(tx) && 'a' <= tx[n] && tx[n] <= 'z' {
		n++
	}
	switch tx[:n] {
	case "":
		return tx[0]
	case "qq":
		return 'Q'
	case "qw":
		return 'w'
	case "qr":
		return 'r'
	case "qx":
		return 'x'
	case "tr":
		return 'y'
	}
	return tx[0] // q, m, s, y
}
