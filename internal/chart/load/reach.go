// ABOUTME: Whether a module's import may have changed @INC or %INC, or ended the program, so that perl may not miss a
// ABOUTME: module the loader does not find after it: read from the tokens of its body and of every sub it calls.

package load

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/lexer"
)

// reach is what a sub may do to @INC: why it may change it or end the program, "" where nothing in its own body does,
// and the subs it runs.
type reach struct {
	why  string
	runs []callee
}

// callee is a sub a body runs: module's sub, module's load for "", or, for no module, the sub of that qualified name in
// the same file.
type callee struct{ module, sub string }

// leavesINC is whether loading and importing module leaves @INC and %INC's other modules as they were: Exporter and
// perl's own pragmas but lib.
func leavesINC(module string) bool {
	return module != "lib" && (module == "Exporter" || module == "Exporter::Heavy" || module == "Config" || module == "builtin" || module == "experimental" || module == "overloading" ||
		pragmaSubs[module] != nil || natives[module] || quietPragmas[module] || pragmas[module])
}

// putInINC does what the %INC writes of module's top level, whose file st is, do: each puts a module there, as a BEGIN
// block's does, its package compiled to the end. One the load has read already stands.
func (s *session) putInINC(st *statements, module string) {
	for _, e := range st.top {
		name := strings.ReplaceAll(strings.TrimSuffix(e.path, ".pm"), "/", "::")
		switch held := s.read[name]; {
		case e.kind == guardEffect && slices.ContainsFunc(e.inner, func(e effect) bool { return e.kind == incEffect }):
			s.unknown(module + "'s top level: a %INC write under a file test")
		case e.kind != incEffect:
		case e.why != "":
			s.unknown(module + "'s top level: " + e.why)
		case strings.HasSuffix(e.path, ".pm") && name != module && (held == nil || held.facts == nil):
			s.written[name] = st
		}
	}
}

// imported notes what the import, or at a no the unimport, that u has run may have done to @INC, facts being u's
// module's.
func (s *session) imported(u use, facts *Facts) {
	if isEmptyList(u.list, u.listGiven) || leavesINC(u.module) || u.module == "lib" {
		return // none is called, or use has read it
	}
	why := ""
	if facts.Builder || facts.Declared && strings.HasPrefix(u.module, "Test::") {
		why = skips(u.list)
	}
	if why == "" {
		method := "import"
		if u.no || u.method == "unimport" {
			method = "unimport"
		}
		why = s.runs(facts, u.module, method, map[callee]bool{})
	}
	if why != "" {
		s.unknown(u.module + "'s import " + why)
		texts := []string{}
		for _, module := range append([]string{u.module}, facts.bases...) {
			src, _ := s.find(module)
			texts = append(texts, string(src))
		}
		for _, it := range u.list {
			texts = append(texts, "'"+it.str+"'")
		}
		s.namesFilter(texts...)
	}
}

// named is a module's name in a string, alone and no method's, or loaded by the code it holds, filtering what a filter's source has, and
// importing the require and import of a module whose name is computed.
var (
	named     = regexp.MustCompile(`\b(?:use|require)\s+([A-Za-z_]\w*(?:::\w+)*)|->can\(\s*['"]\w+|['"]([A-Za-z_]\w*(?:::\w+)*)(?:\.pm)?['"]`)
	filtering = regexp.MustCompile(`\bfilter_add\b|\bFilter::(?:Simple|Util::Call)\b`)
	importing = regexp.MustCompile(`(?s)\brequire[\s(]*(?:\$\w+|"[^"\s]*\$[^"\s]*\.pm")[\s)]*;.{0,200}?\$\w+\s*->\s*import\b`)
)

// namesFilter notes the top-level file's statement now being resolved where texts, code it runs and the loader does
// not follow, name a module whose source installs a filter, or import one whose name is computed.
// shortcut: a computed name in a string eval is not seen, and only the named module's own source is looked at; follow
// more where a filter loaded so turns up.
func (s *session) namesFilter(texts ...string) {
	if s.nested > 0 {
		return
	}
	seen := map[string]bool{}
	for _, text := range texts {
		if importing.MatchString(text) {
			s.res.filters = append(s.res.filters, s.top)
			return
		}
		for _, m := range named.FindAllStringSubmatch(text, -1) {
			name := m[1] + m[2]
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			if src, _ := s.find(name); filtering.Match(src) {
				s.res.filters = append(s.res.filters, s.top)
				return
			}
		}
	}
}

// skips is why a test plan, list, may end the program, "" where it does not: `skip_all`, or a key that is computed.
func skips(list []item) string {
	for _, it := range list {
		for k, t := range it.toks {
			switch {
			case strings.Contains(t.text, "skip_all"):
				return "may exit, its list naming skip_all"
			case t.kind == lexer.Variable && (t.text[0] == '@' || t.text[0] == '%') && (k == 0 || it.toks[k-1].text != "scalar"):
				return "may exit, its list being computed"
			}
		}
	}
	return ""
}

// runs is why running module's sub, facts being module's, may change @INC or end the program, "" where it does not. seen
// are the subs followed already.
// shortcut: a .tpm says nothing of @INC, so its subs are taken to leave it; upgrade when one is found that does not.
func (s *session) runs(facts *Facts, module, sub string, seen map[callee]bool) string {
	name := qualified(module, sub)
	if facts.Declared || sub == "" || seen[callee{module, name}] {
		return ""
	}
	seen[callee{module, name}] = true
	r, held := facts.reach[name]
	if r.why != "" {
		return r.why
	}
	for _, c := range r.runs {
		why := ""
		if c.module == "" {
			why = s.runs(facts, module, c.sub, seen)
		} else {
			why = s.runsIn(c.module, c.sub, seen)
		}
		if why != "" {
			return why
		}
	}
	if _, defined := facts.Subs[name]; held || defined || facts.Protos[sub] != "" {
		return ""
	}
	for _, base := range facts.bases {
		if why := s.runsIn(base, sub, seen); why != "" {
			return why
		}
	}
	return ""
}

// runsIn is runs for a module by name, one not read being why.
func (s *session) runsIn(module, sub string, seen map[callee]bool) string {
	if module == "lib" {
		return "may change @INC by lib's import"
	}
	if leavesINC(module) {
		return ""
	}
	if _, declared := s.decl(module); declared {
		return ""
	}
	e := s.read[module]
	if e == nil || e.facts == nil {
		return "runs " + module + ", which is not read"
	}
	return s.runs(e.facts, module, sub, seen)
}

// incWords are what a string of code that may change @INC or end the program holds one of.
var incWords = regexp.MustCompile(`INC|exit|\blib\b|require|\buse\b|\bdo\b|eval|import|skip_all|->|&`)

// inherited are the methods of UNIVERSAL and Exporter, which leave @INC as it is.
var inherited = map[string]bool{"can": true, "isa": true, "DOES": true, "VERSION": true, "export_to_level": true, "export_fail": true,
	"export_tags": true, "export_ok_tags": true, "require_version": true}

// tagReach reads what the subs of module's file st may do to @INC into facts.
func tagReach(st *statements, module string, facts *Facts) {
	if st.sr == nil {
		return // a cached module's statement run again
	}
	r, own := st.sr.r, map[string][]string{} // the qualified names of the file's subs, by unqualified
	for _, sub := range st.subs {
		own[base(sub.name)] = append(own[base(sub.name)], sub.name)
	}
	facts.reach = map[string]reach{}
	for _, sub := range st.subs {
		if sub.node == 0 {
			continue
		}
		open := subBody(r, int(r.f.Nodes[sub.node].From)+2)
		if open == 0 {
			continue
		}
		if x := st.reachOf(open, closer(r, open), own, facts.bases); x.why != "" || len(x.runs) > 0 {
			facts.reach[sub.name] = x
		}
	}
	for _, d := range slices.Concat(st.sc.decls, st.sc.defined) {
		name := qualified(d.Package, d.Name)
		if b := base(name); (b == "import" || b == "unimport") && !leavesINC(d.Module) && strings.HasPrefix(name, module+"::") {
			facts.reach[name] = reach{runs: []callee{{d.Module, b}}}
		}
	}
}

// reachOf is what tokens from to to, a sub's body, may do to @INC. An anonymous sub in it counts as run.
func (st *statements) reachOf(from, to int, own map[string][]string, bases []string) (x reach) {
	r := st.sr.r
	runs := func(module, sub string) {
		if c := (callee{module, sub}); !slices.Contains(x.runs, c) {
			x.runs = append(x.runs, c)
		}
	}
	at := func(k int, why string) reach { return reach{why: why + " at line " + strconv.Itoa(r.line(k))} }
	for k := from; k < to; k++ {
		t, prev, next := r.text(k), r.text(k-1), r.text(k+1)
		switch kind := r.tok(k).Kind; {
		case kind == lexer.Variable && base(strings.TrimLeft(t, "$@%*#{")) == "INC" && (r.written(k) || prev == "local"):
			return at(k, "may change @INC or %INC")
		case kind == lexer.FuncSigil && prev != `\` && !r.tokIs(k+1, lexer.Word), t == "->" && (next == "(" || strings.HasPrefix(next, "$")):
			return at(k, "calls a sub through a reference")
		case kind == lexer.Quote && runsCode(t) && incWords.MatchString(t):
			return at(k, "runs code in a quote")
		case kind != lexer.Word || next == "=>" ||
			prev == "{" && next == "}" && (r.tokIs(k-2, lexer.Variable) || r.text(k-2) == "->" || r.text(k-2) == "]"):
		case prev == "->":
			recv := strings.TrimSuffix(r.text(k-2), "::")
			class := r.tokIs(k-2, lexer.Word) && recv != "__PACKAGE__" && own[recv] == nil
			if r.tokIs(k-2, lexer.Quote) {
				if it := quoteItem(r.text(k - 2)); it.kind == str && !strings.ContainsAny(it.str, "$@") {
					class, recv = true, it.str
				}
			}
			name, super := strings.CutPrefix(t, "SUPER::")
			switch {
			case super:
				for _, b := range bases {
					runs(b, name)
				}
			case importMethods[t] != "" && class:
				runs(recv, importMethods[t])
			case importMethods[t] != "":
				return at(k, "calls the import of a class it computes")
			case inherited[t]:
			case class && slices.Contains(own[t], qualified(recv, t)):
				runs("", qualified(recv, t))
			case class:
				runs(recv, t)
			case own[t] != nil:
				for _, name := range own[t] {
					runs("", name)
				}
			case !lexer.IsKeyword(t):
				return at(k, "calls the method "+t+", which no sub of its file is")
			}
		case prev == "sub" || prev == "&" && r.text(k-2) == `\` || prev == "package" || next == "->" || next == "::":
		case t == "use" || t == "no":
			for k < to && r.tok(k).Kind != lexer.Semicolon {
				k++
			}
		case t == "exit" || t == "skip_all" || t == "filter_add" || strings.HasSuffix(t, "::filter_add"):
			return at(k, map[bool]string{true: "may exit", false: filters}[t == "exit" || t == "skip_all"])
		case (t == "do" || t == "eval") && next == "{":
		case t == "do":
			return at(k, "runs a file")
		case t == "eval":
			if !r.tokIs(k+1, lexer.Quote) || computedEval(r, k) || incWords.MatchString(next) {
				return at(k, "runs a string")
			}
		case t == "goto" && next != "&":
			return at(k, "calls a sub through a reference")
		case t == "require" || t == "CORE::require":
			var it item
			if r.tokIs(k+1, lexer.Quote) {
				it = quoteItem(next)
			}
			switch {
			case r.tokIs(k+1, lexer.Number) || isVString(next) || isVWord(next):
			case r.tokIs(k+1, lexer.Word) && !lexer.IsKeyword(next):
				runs(next, "")
			case it.kind == str && strings.HasSuffix(it.str, ".pm") && !strings.ContainsAny(it.str, "$@"):
				runs(strings.ReplaceAll(strings.TrimSuffix(it.str, ".pm"), "/", "::"), "")
			default:
				return at(k, "requires what it computes")
			}
		case slices.Contains(own[base(t)], qualified(st.sr.pkgAt(k), t)):
			runs("", qualified(st.sr.pkgAt(k), t))
		case strings.HasPrefix(t, "CORE::"):
		case strings.Contains(t, "::"):
			if next == "(" || prev == "&" {
				i := strings.LastIndex(t, "::")
				runs(t[:i], t[i+2:])
			}
		default:
			if d := slices.IndexFunc(st.sc.decls, func(d Decl) bool { return d.Name == t && d.Module != "BEGIN" }); d >= 0 {
				runs(st.sc.decls[d].Module, t)
			} else if (next == "(" || prev == "&") && !lexer.IsKeyword(t) {
				return at(k, "calls "+t+", which nothing read defines")
			}
		}
	}
	return x
}
