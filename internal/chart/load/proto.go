// ABOUTME: SCRATCH PROTOTYPE, never merged: the loader's hint tags, for A's start measurements.
// ABOUTME: Tags each use of a module and each BEGIN block with the feature hint calls its import makes on the caller.

package load

import (
	"strings"
	"sync"

	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/lexer"
)

// HintTags is the prototype's tags over src: for each use of a module the lexer does not read natively, and each
// BEGIN block, keyed by the byte of its use or BEGIN token, what its import does to the caller's features. A use the
// loader cannot tag (its module not found, or nesting too deep) has no entry, so the lexer takes it as absent.
func HintTags(src []byte, dirs []string) map[int]lex.Tag {
	t := &tagger{sess: newSession(dirs, func(string) ([]byte, bool) { return nil, false }), memo: map[string]tagMemo{}}
	text := string(src)
	toks := significantTokens(src)
	hints := map[int]lex.Tag{}
	for i := 0; i < len(toks); i++ {
		tk := toks[i]
		if tk.Kind != lexer.Word {
			continue
		}
		switch text[tk.Start:tk.End] {
		case "use":
			if i+1 >= len(toks) || toks[i+1].Kind != lexer.Word {
				continue
			}
			m := text[toks[i+1].Start:toks[i+1].End]
			if m == "feature" || m == "experimental" || lex.QuietPragma(m) {
				continue
			}
			end := i + 2
			for end < len(toks) && toks[end].Kind != lexer.Semicolon {
				end++
			}
			args := toks[i+2 : end]
			if m == "if" {
				if tag, ok := t.useIf(args, text); ok {
					hints[tk.Start] = tag
				}
				continue
			}
			if emptyImport(args, text) {
				hints[tk.Start] = lex.Tag{} // no import call
				continue
			}
			if tag, ok := t.module(m, 0); ok {
				hints[tk.Start] = tag
			}
		case "BEGIN":
			if i+1 < len(toks) && is(toks[i+1], text, "{") {
				close := matching(toks, i+1, text)
				hints[tk.Start] = t.scan(toks[i+2:close], text, -1, 0)
			}
		}
	}
	return hints
}

// tagMemo is one module's tag, ok false where it could not be tagged.
type tagMemo struct {
	tag lex.Tag
	ok  bool
}

type tagger struct {
	sess *session
	memo map[string]tagMemo
}

var findMu sync.Mutex

// module is the tag of module's import: from its source, found as the loader finds it.
func (t *tagger) module(name string, depth int) (lex.Tag, bool) {
	if m, ok := t.memo[name]; ok {
		return m.tag, m.ok
	}
	t.memo[name] = tagMemo{} // a cycle tags nothing
	if depth > 6 {
		return lex.Tag{}, false
	}
	findMu.Lock()
	src, _ := t.sess.find(name)
	findMu.Unlock()
	if src == nil {
		return lex.Tag{}, false
	}
	text := string(src)
	toks := significantTokens(src)
	var tag lex.Tag
	found := false
	for i := 0; i+2 < len(toks); i++ {
		if is(toks[i], text, "sub") && is(toks[i+1], text, "import") && is(toks[i+2], text, "{") {
			found = true
			close := matching(toks, i+2, text)
			tag = merge(tag, t.scan(toks[i+3:close], text, 0, depth))
		}
	}
	if !found {
		// No import of its own: a parent's runs, as perl's method resolution finds it.
		for _, p := range parents(toks, text) {
			if p == "Exporter" || lex.QuietPragma(p) {
				continue
			}
			if pt, ok := t.module(p, depth+1); ok {
				tag = merge(tag, pt)
			}
		}
	}
	t.memo[name] = tagMemo{tag, true}
	return tag, true
}

// scan is the tag of the hint calls in toks: a call at brace depth base+0 is made on every path (definite); any
// deeper, or base -1 meaning a BEGIN block's top level counts as definite too, is maybe.
func (t *tagger) scan(toks []lexer.Token, text string, base, depth int) lex.Tag {
	var tag lex.Tag
	d := 0
	for i := 0; i < len(toks); i++ {
		switch {
		case is(toks[i], text, "{"):
			d++
			continue
		case is(toks[i], text, "}"):
			d--
			continue
		}
		if i+2 >= len(toks) || !is(toks[i+1], text, "->") {
			continue
		}
		class := className(toks[i], text)
		method := text[toks[i+2].Start:toks[i+2].End]
		into := strings.HasSuffix(method, "::into") || strings.HasSuffix(method, "::out_of")
		off := strings.HasPrefix(method, "unimport")
		if class == "" || !strings.HasPrefix(method, "import") && !off {
			continue
		}
		definite := d == 0
		for j := i + 3; j < len(toks) && toks[j].Kind != lexer.Semicolon && !is(toks[j], text, "}"); j++ {
			if w := text[toks[j].Start:toks[j].End]; toks[j].Kind == lexer.Word &&
				(w == "if" || w == "unless" || w == "for" || w == "foreach" || w == "and" || w == "or") {
				definite = false // a postfix condition or loop
			}
		}
		var call lex.Tag
		switch {
		case class == "feature" || class == "experimental":
			names, literal := callArgs(toks[i+3:], text, into)
			if !literal {
				call.Maybe = lex.FeatureAll
				break
			}
			for _, n := range names {
				f, _ := lex.FeaturesNamed(n)
				if off {
					call.Off |= f
				} else {
					call.On |= f
				}
			}
		case off || lex.QuietPragma(class):
			continue
		default:
			mt, ok := t.module(class, depth+1)
			if !ok {
				continue
			}
			call = mt
		}
		if !definite {
			call = lex.Tag{Maybe: call.On | call.Off | call.Maybe}
		}
		tag = merge(tag, call)
	}
	return tag
}

// useIf is `use if COND, MODULE => LIST`'s tag: the condition is not evaluated, so whatever the module's import
// would do may happen.
func (t *tagger) useIf(args []lexer.Token, text string) (lex.Tag, bool) {
	for i, a := range args {
		if is(a, text, ",") || is(a, text, "=>") {
			if i+1 >= len(args) {
				return lex.Tag{}, false
			}
			m := className(args[i+1], text)
			var tag lex.Tag
			switch {
			case m == "feature" || m == "experimental":
				names, literal := callArgs(args[i+2:], text, false)
				if !literal {
					return lex.Tag{Maybe: lex.FeatureAll}, true
				}
				for _, n := range names {
					f, _ := lex.FeaturesNamed(n)
					tag.Maybe |= f
				}
				return tag, true
			case m == "":
				return lex.Tag{}, false
			case lex.QuietPragma(m):
				return lex.Tag{}, true
			}
			mt, ok := t.module(m, 1)
			return lex.Tag{Maybe: mt.On | mt.Off | mt.Maybe}, ok
		}
	}
	return lex.Tag{}, false
}

func merge(a, b lex.Tag) lex.Tag {
	a.On, a.Off, a.Maybe = a.On|b.On, a.Off|b.Off, a.Maybe|b.Maybe
	return a
}

// callArgs are the names a call's literal arguments hold, from the token after its method; literal is false where
// any argument is not a literal string (the target of an into call excepted).
func callArgs(toks []lexer.Token, text string, into bool) (names []string, literal bool) {
	literal = true
	paren := len(toks) > 0 && is(toks[0], text, "(")
	if paren {
		toks = toks[1:]
	}
	first := true
	for _, a := range toks {
		if paren && is(a, text, ")") || !paren && (a.Kind == lexer.Semicolon || is(a, text, "}")) ||
			a.Kind == lexer.Word && (text[a.Start:a.End] == "if" || text[a.Start:a.End] == "unless" || text[a.Start:a.End] == "for") {
			break
		}
		if is(a, text, ",") || is(a, text, "=>") {
			first = false
			continue
		}
		if into && first {
			continue
		}
		if a.Kind == lexer.Quote {
			names = append(names, lex.QuotedNames(text[a.Start:a.End])...)
			continue
		}
		literal = false
	}
	return names, literal
}

// parents are the classes a module names as its bases: use parent, use base, and @ISA assigned a literal list.
func parents(toks []lexer.Token, text string) []string {
	var out []string
	for i := 0; i+1 < len(toks); i++ {
		w := text[toks[i].Start:toks[i].End]
		isISA := toks[i].Kind == lexer.Variable && strings.HasSuffix(w, "ISA")
		if !(is(toks[i], text, "use") && (is(toks[i+1], text, "parent") || is(toks[i+1], text, "base"))) && !isISA {
			continue
		}
		for j := i + 1; j < len(toks) && toks[j].Kind != lexer.Semicolon; j++ {
			if toks[j].Kind != lexer.Quote {
				continue
			}
			for _, n := range lex.QuotedNames(text[toks[j].Start:toks[j].End]) {
				if n != "-norequire" {
					out = append(out, n)
				}
			}
		}
	}
	return out
}

// className is a class named by a word or a quoted string, "" for anything else.
func className(tk lexer.Token, text string) string {
	w := text[tk.Start:tk.End]
	switch tk.Kind {
	case lexer.Word:
		return w
	case lexer.Quote:
		if (w[0] == '\'' || w[0] == '"') && len(w) > 2 {
			return w[1 : len(w)-1]
		}
	}
	return ""
}

// emptyImport is whether a use's arguments are an empty list after an optional version: no import call.
func emptyImport(args []lexer.Token, text string) bool {
	if len(args) > 0 && args[0].Kind == lexer.Number {
		args = args[1:]
	}
	return len(args) == 2 && is(args[0], text, "(") && is(args[1], text, ")")
}

func significantTokens(src []byte) []lexer.Token {
	var out []lexer.Token
	for _, t := range lexer.Tokenize(src) {
		if !lexer.IsTrivia(t.Kind) && t.Kind != lexer.HeredocBody {
			out = append(out, t)
		}
	}
	return out
}

func is(tk lexer.Token, text, s string) bool {
	return tk.End-tk.Start == len(s) && text[tk.Start:tk.End] == s
}

// matching is the index of the } closing the { at toks[open], or len(toks).
func matching(toks []lexer.Token, open int, text string) int {
	d := 0
	for i := open; i < len(toks); i++ {
		switch {
		case is(toks[i], text, "{"):
			d++
		case is(toks[i], text, "}"):
			d--
			if d == 0 {
				return i
			}
		}
	}
	return len(toks)
}
