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
var hereTag = regexp.MustCompile(`^<<(?:~?(?:[A-Za-z_\\]|[ \t]*["'` + "`" + `]))`)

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
	for i := range p.toks {
		t := &p.toks[i]
		prev := ""
		if i > 0 {
			prev = p.toks[i-1].text
		}
		if t.text == "filter_add" || strings.HasSuffix(t.text, "::filter_add") ||
			strings.HasPrefix(t.text, "Filter::") && (prev == "use" || prev == "require") {
			return fmt.Errorf("line %d: %s may rewrite the source before perl reads it", p.lineOf(i), t.text)
		}
		if !isWord(t.text) || !lexer.IsName(t.text) || prev == "->" || prev == "&" || prev == "sub" || strings.HasPrefix(t.sym, "KW_") {
			continue
		}
		at := p.raw[t.raw].Start
		if i+1 < len(p.toks) && (p.toks[i+1].text == "=>" || prev == "{" && p.toks[i+1].text == "}") {
			continue // a string, whatever subs there are
		}
		k := slices.IndexFunc(brought, func(u load.Unread) bool { return mayBring(l, u, t.text, at) })
		if k < 0 {
			continue
		}
		t.unsure = true
		if i+1 < len(p.toks) && t.rule != "indirob" { // not after print's filehandle, where a term starts whatever it is
			if what := opens(p.src[p.raw[p.toks[i+1].raw].Start:]); what != "" {
				return fmt.Errorf("line %d: psc cannot tell whether %s starts after `%s`, which may come from %s", p.lineOf(i), what, t.text,
					brought[k].Cause())
			}
		}
	}
	return nil
}

func (p *program) lineOf(i int) int {
	return 1 + bytes.Count(p.src[:p.raw[p.toks[i].raw].Start], []byte("\n"))
}

// mayBring is whether u may give the word at byte at a meaning that psc does not know.
func mayBring(l *load.Result, u load.Unread, word string, at int) bool {
	pkg, name := "", word
	if i := strings.LastIndex(word, "::"); i >= 0 {
		pkg, name = word[:i], word[i+2:]
	}
	switch {
	case u.Pos > at, pkg != "" && u.Module != pkg && u.Package != pkg,
		u.Name != "" && u.Name[strings.LastIndex(u.Name, ":")+1:] != name,
		(u.Hints || lexer.IsKeyword(word)) && !load.FeatureGated(word):
		return false
	}
	known := func(d load.Decl) bool {
		return (d.Name == word || d.Name == name && pkg == "") && d.PrototypeKnown && d.Pos <= at
	}
	return !slices.ContainsFunc(l.Decls, known) && !slices.ContainsFunc(l.Defined, known)
}

// opens is what perl may read at the start of rest where a term may stand, and psc or perl an operator where none may.
func opens(rest []byte) string {
	line, _, _ := bytes.Cut(rest, []byte("\n"))
	switch c := rest[0]; {
	case hereTag.Match(rest):
		return "a here-document"
	case c == '<' && !bytes.HasPrefix(rest, []byte("<<")) && bytes.IndexByte(line, '>') > 0 && !bytes.HasPrefix(rest, []byte("<=")):
		return "a glob"
	case (c == '/' || c == '?') && bytes.IndexByte(rest[1:], c) >= 0:
		return "a pattern"
	}
	return ""
}
