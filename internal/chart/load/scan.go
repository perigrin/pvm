// ABOUTME: A file's use statements and the package in force at each, found in its token stream as lex.Map finds a use.
// ABOUTME: An import list is read as RD reads it: literal names, quoted strings, qw, lists of them; anything else is computed.

package load

import (
	"strings"

	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/lexer"
)

// tok is one significant token: its kind, text and bytes.
type tok struct {
	kind       lexer.Kind
	text       string
	start, end int
}

// file is a source's significant tokens and its `use` statements, in order.
type file struct {
	src []byte
	// decoded is whether src is a UTF-16 source Decode has decoded, which perl lexes with use utf8 on from byte 0.
	decoded bool
	// pos is Decode's map of src's bytes to the UTF-16 file's, nil where src was no UTF-16 source.
	pos  []int32
	toks []tok
	uses []use
	// class is whether the class feature is in force at each token, as lex.Map finds it, an import's hints included:
	// without it, class, field and method are sub calls
	class []bool
}

// use is one `use` statement: the module ("" for `use VERSION`), the version written after the module or in its
// place, the import list's items, whether a list is written at all, the byte its statement ends at, the package in
// force there, and its first token's index. importer is, for a BEGIN block's `CLASS->import`, which requires nothing,
// the statements of the file that runs it; nil for a use. method is, for a `CLASS->import` or `->unimport` call rather
// than a use statement, which it calls.
type use struct {
	tried           bool // in an eval, which outlives a module not found
	module, version string
	list            []item
	listGiven       bool
	method          string
	end             int
	pkg             string
	at              int
	importer        *statements
	// top is a loaded module's top-level call, whose hints tagTop reads, so it applies none
	top bool
	// no is a `no` statement: it loads the module as `use` does and calls its unimport, importing nothing
	no bool
	// refused is why the chart refuses the file before the statement ends, "" where it holds it
	refused string
}

// scan lexes src plainly and finds its `use` and `no` statements (scanAs), for a file the loader has no path of, under
// the default features.
func scan(src []byte) *file { return scanAs(src, &lex.Stream{Raw: lex.Tokenize(src)}, false) }

// scanAs finds the `use` and `no` statements among the tokens of s, a path of src (the path the loader decided): the
// word `use` or `no` followed by a module name, a version or a v-string, as RD's parseUse and lex.Map read one. decoded
// is whether src is a decoded UTF-16 source.
func scanAs(src []byte, s *lex.Stream, decoded bool) *file {
	f := &file{src: src, decoded: decoded}
	f.class = classes(s)
	for _, t := range s.Raw {
		if lexer.IsTrivia(t.Kind) || t.Kind == lexer.HeredocBody {
			continue
		}
		f.toks = append(f.toks, tok{t.Kind, string(src[t.Start:t.End]), t.Start, t.End})
	}
	pkgs := f.packages()
	for k, t := range f.toks {
		if t.kind != lexer.Word || t.text != "use" && t.text != "no" || k+1 >= len(f.toks) {
			continue
		}
		if k > 0 && (f.toks[k-1].text == "->" || f.toks[k-1].text == "sub") {
			continue
		}
		next := f.toks[k+1]
		if !(next.kind == lexer.Word || next.kind == lexer.Number || next.kind == lexer.Quote && isVString(next.text)) {
			continue
		}
		f.uses = append(f.uses, f.use(k, pkgs))
	}
	return f
}

// use reads the `use` statement whose word is token k.
func (f *file) use(k int, pkgs []string) use {
	u := use{at: k, no: f.toks[k].text == "no"}
	j := k + 1
	if t := f.toks[j]; t.kind == lexer.Word && !isVWord(t.text) {
		// `'` is the old package separator: perl 5.42.0 locates `use Q'R` as Q/R.pm, the Q::R module
		u.module = strings.ReplaceAll(t.text, "'", "::")
		j++
		// `use MODULE VERSION LIST`: a bare number or v-string not followed by a comma (RD's parseUse).
		if u.module != "if" && j < len(f.toks) {
			// a one-part v-string lexes as a word: on 5.42.0, `use strict v99;` requires strict v99.0.0
			if v := f.toks[j]; (v.kind == lexer.Number && isVersionNumber(v.text) || v.kind == lexer.Quote && isVString(v.text) || v.kind == lexer.Word && isVWord(v.text)) &&
				(j+1 >= len(f.toks) || f.toks[j+1].text != ",") {
				u.version = v.text
				j++
			}
		}
	}
	end := j
	for depth := 0; end < len(f.toks); end++ {
		t := f.toks[end]
		if depth == 0 && (t.kind == lexer.Semicolon || t.text == "}") {
			break
		}
		switch {
		case t.kind == lexer.Operator && (t.text == "(" || t.text == "[" || t.text == "{"):
			depth++
		case t.kind == lexer.CloseBracket:
			depth--
		}
	}
	if u.module == "" && j < len(f.toks) {
		// `use VERSION`: the version is the module's place, and the list RD reads is the version itself.
		u.version = f.toks[j].text
		j++
	}
	if end > j {
		u.list, u.listGiven = items(f.toks[j:end]), true
	}
	switch {
	case end < len(f.toks) && f.toks[end].kind == lexer.Semicolon:
		u.end = f.toks[end].end
	default:
		u.end = f.toks[end-1].end
	}
	u.pkg = pkgs[k]
	return u
}

// version is the $VERSION a module's source first assigns a literal, `our $VERSION = '1.04';` or `$strict::VERSION =
// "1.14";` as perl 5.42.0's pragmas do; "" where none is.
func (f *file) version(pkg string) string {
	for k := 0; k+3 < len(f.toks); k++ {
		if t := f.toks[k]; t.kind != lexer.Variable || t.text != "$VERSION" && t.text != "$"+pkg+"::VERSION" ||
			f.toks[k+1].text != "=" || f.toks[k+3].kind != lexer.Semicolon {
			continue
		}
		switch v := f.toks[k+2]; {
		case v.kind == lexer.Number:
			return v.text
		case v.kind == lexer.Quote && len(v.text) > 1 && (v.text[0] == '"' || v.text[0] == '\''):
			return v.text[1 : len(v.text)-1]
		}
		return ""
	}
	return ""
}

// classes is whether the class feature is in force at each significant token of s.
func classes(s *lex.Stream) []bool {
	var out []bool
	k := 0 // the first of s.Tokens at or after a token: Map drops a typed my's class name
	for i, t := range s.Raw {
		if lexer.IsTrivia(t.Kind) || t.Kind == lexer.HeredocBody {
			continue
		}
		for k < len(s.Tokens) && s.Tokens[k].Index < i {
			k++
		}
		out = append(out, s.FeaturesAt(k).On&lex.FeatureClass != 0)
	}
	return out
}

// reclassed is whether s, f's tokens under other features, changes the class feature at a word it gates.
func (f *file) reclassed(s *lex.Stream) bool {
	for k, on := range classes(s) {
		if t := f.toks[k]; on != f.class[k] && t.kind == lexer.Word && (t.text == "class" || t.text == "field" || t.text == "method") {
			return true
		}
	}
	return false
}

// packages is the package in force at each token: `package NAME;` to the end of its block, `package NAME {` for its
// block, and `class` the same where its feature is on.
func (f *file) packages() []string {
	return f.packagesFrom("main")
}

// packagesFrom is packages with def in force before any package statement: "" tells a file's own default package,
// the requiring one for a required file, from an explicit `package main`.
func (f *file) packagesFrom(def string) []string {
	out := make([]string, len(f.toks))
	cur, stack, pending := def, []string{}, ""
	for k, t := range f.toks {
		out[k] = cur
		switch {
		case t.kind == lexer.Operator && t.text == "{":
			stack = append(stack, cur)
			if pending != "" {
				cur, pending = pending, ""
			}
		case t.kind == lexer.CloseBracket && t.text == "}":
			if n := len(stack); n > 0 {
				cur, stack = stack[n-1], stack[:n-1]
			}
		case t.kind == lexer.Word && (t.text == "package" || t.text == "class" && f.class[k]) && f.statementStart(k) &&
			k+1 < len(f.toks) && f.toks[k+1].kind == lexer.Word:
			name, j := f.toks[k+1].text, k+2
			for args := false; j < len(f.toks); j++ { // a version and attributes, each with its arguments (`:isa(BASE)`)
				h := f.toks[j]
				if !args && h.kind != lexer.Number && !(h.kind == lexer.Quote && isVString(h.text)) && h.text != ":" &&
					!(h.kind == lexer.Word && f.toks[j-1].text == ":") && !(h.text == "(" && f.toks[j-2].text == ":") {
					break
				}
				args = h.text == "(" || args && h.text != ")"
			}
			switch {
			case j < len(f.toks) && f.toks[j].kind == lexer.Semicolon:
				cur = name
			case j < len(f.toks) && f.toks[j].text == "{":
				pending = name
			}
		}
	}
	return out
}

// typedMy is whether the file writes a typed my, our or state (`my Foo $x`).
func (f *file) typedMy() bool {
	for k, t := range f.toks[:max(0, len(f.toks)-1)] {
		if t.kind == lexer.Word && (t.text == "my" || t.text == "our" || t.text == "state") && f.toks[k+1].kind == lexer.Word &&
			f.toks[k+1].text != "sub" && f.toks[k+1].text != "method" {
			return true
		}
	}
	return false
}

// mayDie is whether loading the file may die by code of its own the loader reads as quiet: a die or an exit outside a
// sub's body, or a perl version it requires above 5.42.
func (f *file) mayDie() bool {
	for k := 0; k < len(f.toks); k++ {
		t := f.toks[k]
		if t.kind != lexer.Word || k > 0 && f.toks[k-1].text == "->" || k+1 < len(f.toks) && f.toks[k+1].text == "=>" {
			continue
		}
		switch t.text {
		case "sub", "method":
			for k < len(f.toks) && f.toks[k].text != "{" && f.toks[k].text != ";" {
				k++
			}
			for depth := 0; k < len(f.toks); k++ {
				if f.toks[k].kind == lexer.Operator && f.toks[k].text == "{" {
					depth++
				} else if f.toks[k].kind == lexer.CloseBracket && f.toks[k].text == "}" {
					depth--
				}
				if depth == 0 {
					break
				}
			}
		case "die", "exit":
			return true
		case "require", "use":
			if k+1 < len(f.toks) {
				version := f.toks[k+1].text
				if !strings.Contains(version, ".") {
					version += ".0" // `use 7;`
				}
				if major, minor, ok := perlVersion(version); ok && (major > 5 || major == 5 && minor > 42) {
					return true
				}
			}
		}
	}
	return false
}

// statementStart is whether token k begins a statement: the file's first, or after a `;`, a `{` or a `}`, or after the
// label of one (`L: package P;`).
func (f *file) statementStart(k int) bool {
	if k == 0 {
		return true
	}
	p := f.toks[k-1]
	return p.kind == lexer.Semicolon || p.text == "{" || p.text == "}" ||
		p.text == ":" && k > 1 && f.toks[k-2].kind == lexer.Word && f.statementStart(k-2)
}

// isVersionNumber is whether a number is one perl 5.42.0 reads as a module's version: digits with at most one '.' and
// '_', starting with a digit, and no 0 followed by another digit before a '.'. On 5.42.0, `use strict .5;`, `01.14`,
// `00.5`, `1e3` and `0x10` are "Unknown 'strict' tag(s)", an import list, where `use strict 0.5;`, `01`, `00` and `0_1`
// compile and `use strict 007;` is "strict version 7 required".
func isVersionNumber(text string) bool {
	return text != "" && text[0] >= '0' && text[0] <= '9' && strings.Trim(text, "0123456789._") == "" &&
		strings.Count(text, ".") <= 1 && !(text[0] == '0' && len(text) > 1 && text[1] >= '0' && text[1] <= '9' && strings.Contains(text, "."))
}

// isVString is RD's: a version a `use` takes, `v5.36` or `1.2.3`.
func isVString(text string) bool {
	if strings.HasPrefix(text, "v") && len(text) > 1 && text[1] >= '0' && text[1] <= '9' {
		return true
	}
	return strings.Count(text, ".") >= 2 && text[0] >= '0' && text[0] <= '9'
}

// isVWord is whether a word is a v-string of one part, which lexes as a word: on 5.42.0 `use v5;`, `no v7;` and `use
// v5_;` check perl's version, where `use v5x;` and `use v5::x;` are "Can't locate". `package Foo v5;` is no version.
func isVWord(text string) bool {
	return len(text) > 1 && text[0] == 'v' && text[1] >= '0' && text[1] <= '9' && strings.Trim(text[1:], "0123456789_") == ""
}

// item is one element of an import list as RD's listItems reads it: a word, a quoted string (str), a qw list
// (names), a parenthesised list, an anonymous array or hash (kids), `@{ $EXPORT_TAGS{KEY} }` (tagRef, key in str),
// or anything else.
type item struct {
	kind  itemKind
	str   string
	names []string
	kids  []item
	toks  []tok // the tokens it was read from
	named bool  // a => follows it, which quotes a word before it
}

type itemKind int

const (
	other itemKind = iota
	word
	str
	qw
	paren
	array
	hash
	tagRef
	computedStr // a qq body that interpolates
)

// items reads a token run as a comma (or fat comma) separated list of items, each keeping its tokens.
func items(ts []tok) []item {
	var out []item
	start, depth := 0, 0
	for k := 0; k <= len(ts); k++ {
		if k < len(ts) {
			t := ts[k]
			switch {
			case t.kind == lexer.Operator && (t.text == "(" || t.text == "[" || t.text == "{"):
				depth++
				continue
			case t.kind == lexer.CloseBracket:
				depth--
				continue
			case !(depth == 0 && t.kind == lexer.Operator && (t.text == "," || t.text == "=>")):
				continue
			}
		}
		if k > start {
			it := oneItem(ts[start:k])
			it.toks, it.named = ts[start:k], k < len(ts) && ts[k].text == "=>"
			out = append(out, it)
		}
		start = k + 1
	}
	return out
}

// oneItem reads one element's tokens.
func oneItem(ts []tok) item {
	if len(ts) > 1 && ts[0].kind == lexer.Operator && ts[0].text == "+" {
		return oneItem(ts[1:]) // a unary + changes nothing: `use feature +'say'`
	}
	if len(ts) == 1 {
		t := ts[0]
		switch t.kind {
		case lexer.Word:
			return item{kind: word, str: t.text}
		case lexer.Quote:
			return quoteItem(t.text)
		}
		return item{}
	}
	open, last := ts[0], ts[len(ts)-1]
	if last.kind == lexer.CloseBracket && open.kind == lexer.Operator && closes(open.text, last.text) && matched(ts) {
		inner := items(ts[1 : len(ts)-1])
		switch open.text {
		case "(":
			return item{kind: paren, kids: inner}
		case "[":
			return item{kind: array, kids: inner}
		default:
			return item{kind: hash, kids: inner}
		}
	}
	// @{ $EXPORT_TAGS{KEY} }
	if len(ts) == 7 && ts[0].text == "@" && ts[1].text == "{" && ts[2].text == "$EXPORT_TAGS" && ts[3].text == "{" &&
		ts[5].text == "}" && ts[6].text == "}" {
		k := oneItem(ts[4:5])
		if k.kind == word || k.kind == str {
			return item{kind: tagRef, str: k.str}
		}
	}
	return item{}
}

// matched is whether ts's first bracket closes at its last token.
func matched(ts []tok) bool {
	depth := 0
	for k, t := range ts {
		switch {
		case t.kind == lexer.Operator && (t.text == "(" || t.text == "[" || t.text == "{"):
			depth++
		case t.kind == lexer.CloseBracket:
			depth--
			if depth == 0 && k != len(ts)-1 {
				return false
			}
		}
	}
	return depth == 0
}

func closes(open, shut string) bool {
	return open == "(" && shut == ")" || open == "[" && shut == "]" || open == "{" && shut == "}"
}

// quoteItem reads a quote-like token as RD's literalNameList does: qw's words, a single- or double-quoted string's
// body as written, a q or qq body, a qq body with `$` or `@` computed.
func quoteItem(text string) item {
	if body, ok := strings.CutPrefix(text, "qw"); ok {
		if body = strings.TrimLeft(body, " \t\n"); len(body) >= 2 && !isWordByte(body[0]) {
			return item{kind: qw, names: strings.Fields(body[1 : len(body)-1])}
		}
	}
	if len(text) >= 2 && (text[0] == '\'' || text[0] == '"') && text[len(text)-1] == text[0] {
		return item{kind: str, str: text[1 : len(text)-1]}
	}
	if body, interp, ok := genericQuoteBody(text); ok {
		if interp && strings.ContainsAny(body, "$@") {
			return item{kind: computedStr}
		}
		return item{kind: str, str: body}
	}
	return item{}
}

// quoteBody is a quote-like's body, for a feature list: its text inside the delimiters.
func quoteBody(text string) string {
	it := quoteItem(text)
	if it.kind == qw {
		return strings.Join(it.names, " ")
	}
	return it.str
}

// genericQuoteBody is RD's: a q or qq quote's body and whether it is qq.
func genericQuoteBody(text string) (body string, interp, ok bool) {
	rest, found := strings.CutPrefix(text, "qq")
	interp = found
	if !found {
		if rest, found = strings.CutPrefix(text, "q"); !found {
			return "", false, false
		}
	}
	rest = strings.TrimLeft(rest, " \t\n")
	if len(rest) < 2 {
		return "", false, false
	}
	open := rest[0]
	shut := open
	switch open {
	case '(':
		shut = ')'
	case '[':
		shut = ']'
	case '{':
		shut = '}'
	case '<':
		shut = '>'
	}
	if isWordByte(open) || rest[len(rest)-1] != shut {
		return "", false, false
	}
	return rest[1 : len(rest)-1], interp, true
}

func isWordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// literalNames is RD's literalNameList over a list of items: every item a quoted string, a qw, or a parenthesised
// list of them; ok is false otherwise. An empty `()` is not a literal list, as RD's List with no children is not.
func literalNames(its []item) (names []string, ok bool) {
	if len(its) == 0 {
		return nil, false
	}
	for _, it := range its {
		got, ok := literalItem(it)
		if !ok {
			return nil, false
		}
		names = append(names, got...)
	}
	return names, true
}

func literalItem(it item) ([]string, bool) {
	switch it.kind {
	case str:
		return []string{it.str}, true
	case qw:
		return it.names, true
	case paren:
		return literalNames(it.kids)
	}
	return nil, false
}

// flatten is RD's listItems: a list's items with parenthesised lists opened.
func flatten(its []item) []item {
	var out []item
	for _, it := range its {
		if it.kind == paren {
			out = append(out, flatten(it.kids)...)
			continue
		}
		out = append(out, it)
	}
	return out
}

// constantName is RD's: an item naming one constant, a quoted string or a bare word.
func constantName(it item) (string, bool) {
	if got, ok := literalItem(it); ok && len(got) == 1 {
		return got[0], true
	}
	if it.kind == word {
		return it.str, true
	}
	return "", false
}

// isEmptyList is whether a use list is given and one literally empty element: `()`, `qw()`, `(())`. perl 5.42.0
// deparses `use M qw()` and `use M (())` as `use M ()`, but imports M's defaults for `use M ((),())` and `use M (), ()`.
func isEmptyList(list []item, given bool) bool {
	if !given || len(list) != 1 {
		return false
	}
	it := list[0]
	return it.kind == qw && len(it.names) == 0 || it.kind == paren && (len(it.kids) == 0 || isEmptyList(it.kids, true))
}
