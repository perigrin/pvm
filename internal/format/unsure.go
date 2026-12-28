// ABOUTME: What may make psc read a program as another than perl does: a word from a module not read, or a source filter.
// ABOUTME: The check cannot see either, since psc would read the formatted text wrongly in the same way.

package format

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/lexer"
)

// hereTag is a here-document's opener.
var hereTag = regexp.MustCompile(`^<<~?(?:\\?[\pL_]\w*|[ \t]*(?:"[^"\n]*"|'[^'\n]*'|` + "`[^`\n]*`" + `))`)

// findUnsure marks the words of p that l does not say the meaning of, and is why p stays as it is: after such a word a
// here-document, a pattern or a glob may start where psc reads an operator, or the other way round.
func (p *program) findUnsure(l *load.Result) error {
	var brought []load.Unread
	for _, u := range l.Unread {
		if u.Filter() {
			return fmt.Errorf("%s may rewrite the source before perl reads it", u.Module)
		}
		if !u.Packages {
			brought = append(brought, u)
		}
	}
	type scope struct {
		end int // the token that ends it
		pkg string
	}
	pkg, outer := "main", []scope{} // the package here, and those to go back to
	own := map[string]int{}         // the token from which the file's own sub of a name is known
	for i := range p.toks {
		t := &p.toks[i]
		for n := len(outer) - 1; n >= 0 && outer[n].end <= i; n-- {
			pkg, outer = outer[n].pkg, outer[:n]
		}
		prev, next := "", ""
		if i > 0 {
			prev = p.toks[i-1].text
		}
		if i+1 < len(p.toks) {
			next = p.toks[i+1].text
		}
		switch {
		case t.sym == "KW_PACKAGE" || t.sym == "KW_CLASS":
			if to := p.statement(i); p.toks[to].kind == block {
				outer = append(outer, scope{p.toks[to].mate, pkg})
			}
			pkg = next
		case t.kind == block:
			outer = append(outer, scope{t.mate, pkg})
		case t.rule == "subname" && t.sym != "PRIVATEREF": // which is a lexical one
			from := p.statement(i)
			if p.toks[from].kind == block {
				from = p.toks[from].mate // a call in its own body does not know it
			}
			if name := qualified(pkg, t.text); own[name] == 0 {
				own[name] = from
			}
			continue
		}
		if t.text == "filter_add" || strings.HasSuffix(t.text, "::filter_add") ||
			strings.HasPrefix(t.text, "Filter::") && (prev == "use" || prev == "require") {
			return fmt.Errorf("line %d: %s may rewrite the source before perl reads it", p.lineOf(i), t.text)
		}
		if what, _ := opens(p.src[p.raw[t.raw].Start:]); t.text == "<" && what != "" && p.peeked(i) {
			return fmt.Errorf("line %d: psc cannot tell whether %s starts after `%s`; write brackets or a comma after it", p.lineOf(i), what, prev)
		}
		if !isWord(t.text) || !lexer.IsName(t.text) || prev == "->" || prev == "&" || strings.HasPrefix(t.sym, "KW_") {
			continue
		}
		if next == "=>" || prev == "{" && next == "}" {
			continue // a string, whatever subs there are
		}
		if t.text == "_" && len(prev) == 2 && prev[0] == '-' {
			continue // the file last tested
		}
		if strings.HasPrefix(t.text, "CORE::") {
			continue // a builtin, whatever subs there are
		}
		at, name := p.raw[t.raw].Start, qualified(pkg, t.text)
		known := func(d load.Decl) bool {
			return !d.Lexical && qualified(d.Package, d.Name) == name && d.PrototypeKnown && d.Pos <= at
		}
		if from := own[name]; from > 0 && from < i || slices.ContainsFunc(l.Decls, known) || slices.ContainsFunc(l.Defined, known) {
			continue
		}
		k := slices.IndexFunc(brought, func(u load.Unread) bool { return mayBring(u, t.text, at) })
		if whole := qualified("", t.text) == name; !whole {
			if k < 0 {
				continue
			}
			t.unsure = true
		}
		if next == "" || t.rule == "indirob" { // after print's filehandle a term starts whatever it is
			continue
		}
		if what, fix := opens(p.src[p.raw[p.toks[i+1].raw].Start:]); what != "" {
			from := "which psc does not find"
			if k >= 0 {
				from = "which may come from " + brought[k].Cause()
			}
			fix = "write " + strings.ReplaceAll(fix, "%s", t.text)
			if k >= 0 && brought[k].Missing() != "" && brought[k].Missing()[0] != '.' { // a ./file is not looked for in -I
				fix = "pass its directory with -I, or " + fix
			}
			return fmt.Errorf("line %d: psc cannot tell whether %s starts after `%s`, %s; %s", p.lineOf(i), what, t.text, from, fix)
		}
	}
	return nil
}

// statement is the token that ends the declaration at token i, or that opens its block.
func (p *program) statement(i int) int {
	for ; i+1 < len(p.toks) && p.toks[i].text != ";" && p.toks[i].kind != block; i++ {
		if p.toks[i].kind != noBracket {
			i = p.toks[i].mate
		}
	}
	return i
}

// qualified is the whole name of the sub that name is in package pkg.
func qualified(pkg, name string) string {
	name = strings.ReplaceAll(name, "'", "::")
	switch i := strings.Index(name, "::"); {
	case i < 0:
		return pkg + "::" + name
	case i == 0:
		return "main" + name
	}
	return name
}

func (p *program) lineOf(i int) int {
	return 1 + bytes.Count(p.src[:p.raw[p.toks[i].raw].Start], []byte("\n"))
}

// mayBring is whether u may give the word at byte at a meaning. It may define a sub of any package.
func mayBring(u load.Unread, word string, at int) bool {
	return u.Pos <= at && (u.Name == "" || last(u.Name) == last(word)) &&
		(!u.Hints && !lexer.IsKeyword(word) || load.FeatureGated(word))
}

// last is a name without its package.
func last(name string) string { return name[strings.LastIndex(name, ":")+1:] }

// opens is what perl may read at the start of rest where a term may stand, and psc or perl an operator where none may,
// and how to write it after the word so that both read a term.
func opens(rest []byte) (what, fix string) {
	line, _, _ := bytes.Cut(rest, []byte("\n"))
	tag := hereTag.Find(rest)
	switch c := rest[0]; {
	case tag != nil:
		return "a here-document", "%s(" + string(tag) + ")"
	case c == '<' && !bytes.HasPrefix(rest, []byte("<<")) && bytes.IndexByte(line, '>') > 0 && !bytes.HasPrefix(rest, []byte("<=")):
		return "a glob", "%s() or %s(…)"
	case c == '/' && bytes.IndexByte(rest[1:], c) >= 0:
		return "a pattern", "%s() or %s(…)"
	}
	return "", ""
}
