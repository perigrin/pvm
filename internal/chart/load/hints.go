// ABOUTME: The hint calls a module's import makes on its caller's compiling scope, tagged from its .tpm or its forest.
// ABOUTME: Applied at each use that calls import: feature, strict and warnings, flags, transitive imports, lexical exports.

package load

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/lexer"
)

// Hint is one hint call in force from Pos, the end of the use or BEGIN block that makes it, in Package: Pragma
// imported (On) or unimported with Args as the call names them, Module the module whose import makes it (the pragma's
// own for a direct call). Flag is the use list's flag that selected it.
type Hint struct {
	tpm.Hint
	Module  string
	Pos     int
	Package string
}

// call is one import call a module's import makes on the compiling scope: class's import or unimport with list (args
// where the list is the caller's own or otherwise computed), selected by the use list's flag ("" for any), maybe where
// only some readings of the module's forest make it or its statement reads more than one way.
type call struct {
	class, method   string
	list            []item
	listGiven, args bool
	flag            string
	maybe           bool
}

// gap is a hint call the loader cannot tag, why, where the use list's flag selects it ("" for any).
type gap struct{ why, flag string }

// lexExport is one name a module's import exports lexically through builtin::export_lexically, with the prototype of
// the sub it names where known.
type lexExport struct {
	name, proto string
	known       bool
	flag        string
	maybe       bool
}

// tags are what a module's import does to the compiling scope, as hintsOf applies them.
type tags struct {
	calls   []call
	gaps    []gap
	lexical []lexExport
}

// declaredTags are a `.tpm`'s :hint attributes as calls.
func declaredTags(hs []tpm.Hint) tags {
	var t tags
	for _, h := range hs {
		if tpm.UntaggedPragmas[h.Pragma] {
			t.gaps = append(t.gaps, gap{why: "its .tpm declares that its import sets " + h.Pragma + "'s hints, which the loader does not tag", flag: h.Flag})
			continue
		}
		c := call{class: h.Pragma, method: "import", flag: h.Flag}
		if !h.On {
			c.method = "unimport"
		}
		if len(h.Args) > 0 {
			c.list, c.listGiven = []item{{kind: qw, names: h.Args}}, true
		}
		t.calls = append(t.calls, c)
	}
	return t
}

// useHints applies the tags of the module u locates to the scope at u: its import's hint calls, those of each import
// it calls in turn, and its lexical exports, each where the use list selects it; what is not tagged is unread. A use
// with an empty list calls no import (on 5.42.0, `use A ()` leaves A's `feature->import("say")` off), and a hint
// pragma's own use is the lexer's.
func (s *session) useHints(sc *fileScope, u use, facts *Facts) {
	if isEmptyList(u.list, u.listGiven) {
		return
	}
	names, literal := flagNames(u.list, u.listGiven)
	s.applyTags(sc, u, facts.tags, names, literal, facts.Declared)
}

// loaded applies the load tags of the module e holds at u, the first time it is loaded: perl 5.42.0 runs a module's
// top level once, with the scope that first requires it compiling.
func (s *session) loaded(sc *fileScope, e *entry, u use) {
	if !e.loaded {
		e.loaded = true
		s.applyTags(sc, u, e.facts.loadTags, nil, true, false)
	}
}

// applyTags applies t to the scope at u, as hintsOf resolves them against the use list's names;
// declared is whether a `.tpm` declares the names of the module's import, so that a gap is one of hints alone.
func (s *session) applyTags(sc *fileScope, u use, t tags, names []string, literal, declared bool) {
	hs, gaps, lex := s.hintsOf(u.module, t, names, literal, nil)
	for _, h := range hs {
		h.Module, h.Pos, h.Package = u.module, u.end, u.pkg
		sc.hints = append(sc.hints, h)
	}
	for _, why := range gaps {
		sc.unread = append(sc.unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: why, Hints: declared})
	}
	for _, x := range lex {
		sc.decls = append(sc.decls, Decl{Name: x.name, Prototype: x.proto, PrototypeKnown: x.known, Lexical: true, Module: u.module, Pos: u.end, Package: u.pkg})
		if !x.known {
			sc.unread = append(sc.unread, Unread{Module: u.module, Name: x.name, Pos: u.end, Package: u.pkg,
				Reason: fmt.Sprintf("%s's import exports %s lexically, and its prototype is not read", u.module, x.name)})
		}
	}
}

// pragmaHint is a direct call of a hint pragma's import or unimport, a BEGIN block's or a module top level's, as a
// hint; ok is false, and why says why, where its list is computed.
func pragmaHint(u use) (h Hint, why string) {
	h = Hint{Hint: tpm.Hint{Pragma: u.module, On: u.method == "import"}, Module: u.module, Pos: u.end, Package: u.pkg}
	if u.listGiven && !isEmptyList(u.list, true) {
		names, ok := flagNames(u.list, true)
		if !ok {
			return h, fmt.Sprintf("%s->%s's list is computed", u.module, u.method)
		}
		h.Args = names
	}
	return h, ""
}

// hintsOf resolves a module's tags against a use list: names where literal. seen are the modules whose import is
// already being resolved, so an import that calls back into one of them is perl's endless recursion and a gap. A hint
// call that may not be made is a gap too, its hints absent.
func (s *session) hintsOf(module string, t tags, names []string, literal bool, seen []string) (hs []Hint, gaps []string, lex []lexExport) {
	selected := func(flag, what string) bool {
		switch {
		case flag == "":
			return true
		case !literal:
			gaps = append(gaps, fmt.Sprintf("%s's import tests its list for %s, and the use list is computed, so %s is not read", module, flag, what))
			return false
		}
		return slices.Contains(names, flag)
	}
	unsure := func(c call) string {
		return fmt.Sprintf("%s's import calls %s->%s at a statement that reads more than one way", module, c.class, c.method)
	}
	for _, g := range t.gaps {
		if selected(g.flag, "a hint call") {
			gaps = append(gaps, g.why)
		}
	}
	for _, x := range t.lexical {
		if selected(x.flag, "a lexical export") {
			lex = append(lex, x)
		}
	}
	for _, c := range t.calls {
		if !selected(c.flag, c.class+"->"+c.method) {
			continue
		}
		if tpm.Pragmas[c.class] {
			h, why := pragmaHint(use{module: c.class, method: c.method, list: c.list, listGiven: c.listGiven})
			switch {
			case c.maybe:
				gaps = append(gaps, unsure(c))
			case c.args:
				gaps = append(gaps, fmt.Sprintf("%s's import passes a computed list to %s->%s", module, c.class, c.method))
			case why != "":
				gaps = append(gaps, why)
			default:
				h.Flag = c.flag
				hs = append(hs, h)
			}
			continue
		}
		switch e := s.module(c.class); {
		case c.method != "import":
			gaps = append(gaps, fmt.Sprintf("%s's import calls %s->%s, which is not read", module, c.class, c.method))
		case slices.Contains(seen, c.class) || c.class == module:
			gaps = append(gaps, fmt.Sprintf("%s's import calls %s's, which calls it back: perl 5.42.0 does not return", module, c.class))
		case e.facts == nil:
			gaps = append(gaps, fmt.Sprintf("%s's import calls %s's, which is not read: %s", module, c.class, e.reason))
		default:
			var sub []string
			lit := !c.args
			if c.listGiven {
				sub, lit = flagNames(c.list, true)
				lit = lit && !c.args
			}
			h, g, x := s.hintsOf(c.class, e.facts.tags, sub, lit, append(seen, module))
			if c.maybe && len(h) > 0 {
				h, gaps = nil, append(gaps, unsure(c))
			}
			for i := range x {
				x[i].maybe = x[i].maybe || c.maybe
			}
			hs, gaps, lex = append(hs, h...), append(gaps, g...), append(lex, x...)
		}
	}
	return hs, gaps, lex
}

// flagNames are a use list's words as an import reads them: literal names and `-word` flags; literal is false where
// an item is computed. No list is no names.
func flagNames(list []item, given bool) (names []string, literal bool) {
	if !given {
		return nil, true
	}
	for _, it := range flatten(list) {
		switch got, ok := literalItem(it); {
		case ok:
			names = append(names, got...)
		case it.kind == word:
			names = append(names, it.str)
		case len(it.toks) == 2 && it.toks[0].text == "-" && it.toks[1].kind == lexer.Word:
			names = append(names, "-"+it.toks[1].text)
		default:
			return nil, false
		}
	}
	return names, true
}

// tagger reads one module's import from its forest.
type tagger struct {
	st      *statements
	module  string
	sure    map[int64]bool
	t       tags
	visited map[string]bool
	// exited is why a hint call after an exit not every run takes is a gap ("" for none); stopped is an exit every
	// run takes, after which nothing runs.
	exited  string
	stopped bool
	// depth is how many subs are being read, the body read first counting one; returned is a return every run of the
	// helper being read takes, and retExited that exited was set by one not every run takes, both ending at the helper.
	depth               int
	returned, retExited bool
	// args are the arrays holding the import's arguments: @_ and any taken whole from it.
	args map[string]bool
}

// context is what encloses a statement of the import: the flag a test selects it by, a loop, the loop variable that
// ranges over the import's arguments ("" for none), or why it may not run.
type context struct {
	flag, why, argVar string
	loop              bool
}

// sure are the spans of the file's statements in every reading of its forest as it stands, for newTagger.
func (st *statements) sure() map[int64]bool {
	fo := st.sr.r.f
	return certain(fo, fo.Root, func(n int32) bool { return fo.Nodes[n].Sym == st.sr.barestmt })
}

// newTagger is a tagger for module's forest, whose statements every reading holds are sure, args the arrays holding
// its arguments.
func newTagger(st *statements, module string, sure map[int64]bool, args ...string) *tagger {
	tg := &tagger{st: st, module: module, visited: map[string]bool{}, args: map[string]bool{}, sure: sure}
	for _, a := range args {
		tg.args[a] = true
	}
	return tg
}

// callsFilterAdd is whether toks call filter_add, a word not a sub's name.
func callsFilterAdd(toks []tok) bool {
	for k, t := range toks {
		if t.kind == lexer.Word && (t.text == "filter_add" || strings.HasSuffix(t.text, "::filter_add")) && (k == 0 || toks[k-1].text != "sub") {
			return true
		}
	}
	return false
}

// tagImport reads module's `sub import` from its forest into facts' tags: each hint call it makes, directly or through
// a sub of the module it calls, with the flag a test selects it by. Nothing is run.
func tagImport(st *statements, module string, sure map[int64]bool, facts *Facts) {
	defer func() {
		// a source filter rewrites the source after the use, which the loader does not read: Filter::Simple's
		// generated import installs one, and filter_add does
		if slices.ContainsFunc(st.f.uses, func(u use) bool { return u.module == "Filter::Simple" && !u.no }) ||
			callsFilterAdd(st.f.toks) {
			facts.tags.gaps = append(facts.tags.gaps, gap{why: module + "'s import installs a source filter, which rewrites the source after the use"})
		}
	}()
	for _, m := range [2]struct {
		name string
		t    *tags
	}{{"import", &facts.tags}, {"unimport", &facts.untags}} {
		if !slices.ContainsFunc(st.subs, func(s fileSub) bool { return s.name == module+"::"+m.name }) {
			continue
		}
		tg := newTagger(st, module, sure, "@_")
		tg.sub(module+"::"+m.name, context{})
		*m.t = tg.t
	}
}

// tagTop reads module's top level into facts' load tags, as tagImport reads its import: what it does to the scope
// that first loads it. A sub's body, a use and a BEGIN block are not its run.
func tagTop(st *statements, module string, sure map[int64]bool, facts *Facts) {
	tg := newTagger(st, module, sure)
	tg.depth = 1
	tg.block(st.sr.stmts(st.sr.r.f.Root), context{})
	facts.loadTags = tg.t
}

// sub reads the body of the module's sub of qualified name, once.
func (tg *tagger) sub(name string, ctx context) {
	i := slices.IndexFunc(tg.st.subs, func(s fileSub) bool { return s.name == name })
	if i < 0 || tg.visited[name] {
		return
	}
	tg.visited[name] = true
	if tg.depth == 0 {
		tg.depth = 1
		tg.block(tg.st.sr.stmts(tg.st.subs[i].node), ctx)
		return
	}
	// a helper: its @_ is not the import's, and a return in it ends it alone
	args, exited := tg.args, tg.exited
	tg.args, ctx.argVar = map[string]bool{}, ""
	tg.depth++
	tg.block(tg.st.sr.stmts(tg.st.subs[i].node), ctx)
	tg.depth--
	tg.args, tg.returned = args, false
	if tg.retExited {
		tg.exited, tg.retExited = exited, false
	}
}

// block reads statements in order.
func (tg *tagger) block(stmts []int32, ctx context) {
	for _, m := range stmts {
		if tg.stopped || tg.returned {
			return
		}
		tg.statement(m, ctx)
	}
}

func (tg *tagger) gap(ctx context, why string) {
	tg.t.gaps = append(tg.t.gaps, gap{why: tg.module + ": " + why, flag: ctx.flag})
}

// may is why a hint call in ctx is not tagged, "" where it is.
func (tg *tagger) may(ctx context, line string) string {
	switch {
	case ctx.why != "":
		return ctx.why
	case tg.exited != "":
		return tg.exited
	case ctx.loop && ctx.flag == "":
		return "a hint call at line " + line + " runs once per pass of a loop"
	}
	return ""
}

// statement reads one statement of the import.
func (tg *tagger) statement(m int32, ctx context) {
	sr := tg.st.sr
	r, fo := sr.r, sr.r.f
	from, to := int(fo.Nodes[m].From), int(fo.Nodes[m].To)
	line := strconv.Itoa(r.line(from))
	maybe := !tg.sure[span(fo, m)] || ambiguous(fo, m)
	kind, child := sr.kind(m)
	switch kind {
	case "bare_statement_block", "bare_statement_package_definition":
		tg.block(sr.stmts(child), ctx)
		return
	case "bare_statement_for", "bare_statement_while", "bare_statement_until":
		in := ctx
		in.loop, in.argVar = true, tg.loopVar(from, kind)
		tg.block(sr.stmts(child), in)
		return
	case "bare_statement_if", "bare_statement_unless":
		tg.cond(sr.stmts(child), from, ctx, line)
		return
	case "bare_statement_expression":
	case "bare_statement_sub_traditional", "bare_statement_sub_signature", "bare_statement_utilize", "bare_statement_null",
		"bare_statement_package_declaration", "bare_statement_phaser", "bare_statement_format", "bare_statement_yadayada",
		"bare_statement_class_declaration", "bare_statement_field_declaration":
		return // a sub's body does not run, and a use or BEGIN block compiles with the module, not its caller
	default:
		if hintToken(r, from, to) {
			tg.gap(ctx, "line "+line+" makes a hint call inside a construct the loader does not read")
		}
		return
	}
	head := r.text(from)
	guarded := ""
	for k, depth := from, 0; k < to; k++ {
		switch t := r.text(k); {
		case r.tok(k).Kind == lexer.Operator && (t == "(" || t == "[" || t == "{"):
			depth++
		case r.tok(k).Kind == lexer.CloseBracket:
			depth--
		case depth == 0 && k > from && r.tok(k).Kind == lexer.Word && statementModifiers[t]:
			guarded = t
		}
	}
	if head == "my" {
		tg.argsFrom(from, to)
	}
	switch {
	case exits[head]:
		if head == "goto" && r.text(from+1) == "&" && strings.HasSuffix(r.text(from+2), "::import") {
			if class := strings.TrimSuffix(r.text(from+2), "::import"); class != "Exporter" {
				tg.record(ctx, line, maybe, call{class: class, method: "import", args: true})
			}
		}
		if guarded != "" || ctx.flag != "" || ctx.loop || ctx.why != "" {
			if tg.exited == "" {
				tg.exited = "a hint call after line " + line + ", whose " + head + " not every use takes"
				tg.retExited = head == "return" && tg.depth > 1
			}
			return
		}
		if head == "return" && tg.depth > 1 {
			tg.returned = true
			return
		}
		tg.stopped = true
	case r.tok(from).Kind == lexer.Word && r.text(from+1) == "->" && importMethods[r.text(from+2)] != "":
		e, why, _ := sr.expression(from, to, true, line)
		switch {
		case why != "":
			tg.gap(ctx, why)
		case e != nil:
			c := call{class: e.class, method: e.method, list: e.list, listGiven: e.listGiven}
			c.args = slices.ContainsFunc(flatten(e.list), func(it item) bool { _, ok := literalItem(it); return !ok && it.kind != word })
			tg.record(ctx, line, maybe, c)
		}
	case head == "builtin::export_lexically" || head == "export_lexically":
		tg.exportLexically(from, to, guarded, ctx, line, maybe)
	case tg.helper(from, to) != "":
		if guarded != "" {
			ctx.why = "line " + line + " calls a sub guarded by " + guarded
		}
		tg.sub(tg.helper(from, to), ctx)
	case hintToken(r, from, to):
		tg.gap(ctx, "line "+line+" makes a hint call the loader does not read (a call through a variable, or a write to $^H, %^H or ${^WARNING_BITS})")
	}
}

// ambiguous is whether the subtree under node n reads more than one way.
func ambiguous(fo *forest.Forest, n int32) bool {
	seen := map[int32]bool{}
	work := []int32{n}
	for len(work) > 0 {
		m := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[m] {
			continue
		}
		seen[m] = true
		if x := fo.Nodes[m].Alt; x != 0 && fo.Alts[x].Next != 0 {
			return true
		}
		for x := fo.Nodes[m].Alt; x != 0; x = fo.Alts[x].Next {
			for _, k := range [2]int32{fo.Alts[x].Left, fo.Alts[x].Right} {
				if k != 0 {
					work = append(work, k)
				}
			}
		}
	}
	return false
}

// exits are the words that leave the import.
var exits = map[string]bool{"return": true, "die": true, "croak": true, "confess": true, "Carp::croak": true, "Carp::confess": true, "exit": true, "goto": true}

// record tags one import call in ctx, or a gap where ctx does not decide it.
func (tg *tagger) record(ctx context, line string, maybe bool, c call) {
	if why := tg.may(ctx, line); why != "" {
		tg.gap(ctx, why)
		return
	}
	c.flag, c.maybe = ctx.flag, maybe
	tg.t.calls = append(tg.t.calls, c)
}

// cond reads an if or unless statement starting at token from: a branch `if ($var eq 'FLAG')` or `elsif` of that
// form selects its statements by FLAG; any other condition, and an else, leave them undecided.
func (tg *tagger) cond(stmts []int32, from int, ctx context, line string) {
	r := tg.st.sr.r
	type branch struct {
		open, close int
		flag, v     string
	}
	var branches []branch
	for k := from; ; {
		word := r.text(k)
		b := branch{}
		if word == "else" {
			b.open = k + 1
		} else {
			c := closer(r, k+1)
			if word != "unless" && c == k+5 {
				b.v, b.flag = flagTest(r, k+2)
			}
			b.open = c + 1
		}
		b.close = closer(r, b.open)
		branches = append(branches, b)
		if k = b.close + 1; word == "else" || r.text(k) != "elsif" && r.text(k) != "else" {
			break
		}
	}
	for _, b := range branches {
		in := ctx
		switch {
		case b.flag != "" && ctx.flag == "" && ctx.argVar != "" && b.v == ctx.argVar:
			in.flag = b.flag
		case b.flag != "" && b.v != ctx.argVar:
			in.why = "a hint call under the test at line " + line + ", not over the import's arguments"
		default:
			in.why = "a hint call under the condition at line " + line + ", which the loader does not decide"
		}
		var inside []int32
		for _, m := range stmts {
			if at := int(r.f.Nodes[m].From); b.open < at && at < b.close {
				inside = append(inside, m)
			}
		}
		tg.block(inside, in)
	}
	if len(branches) > 0 && tg.exited == "" && slices.ContainsFunc(stmts, func(m int32) bool { return exitsIn(r, m) }) {
		tg.exited = "a hint call after the condition at line " + line + ", which may leave the import"
	}
}

// exitsIn is whether statement m holds an exit word.
func exitsIn(r *forestReader, m int32) bool {
	for k := int(r.f.Nodes[m].From); k < int(r.f.Nodes[m].To); k++ {
		if r.tok(k).Kind == lexer.Word && exits[r.text(k)] {
			return true
		}
	}
	return false
}

// closer is the token closing the bracket token open opens, the stream's end where none does.
func closer(r *forestReader, open int) int {
	depth := 0
	for k := open; k < len(r.s.Tokens); k++ {
		switch t := r.text(k); {
		case r.tok(k).Kind == lexer.Operator && (t == "(" || t == "[" || t == "{"):
			depth++
		case r.tok(k).Kind == lexer.CloseBracket:
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return len(r.s.Tokens)
}

// flagTest is the variable and string of a condition `$var eq 'FLAG'` or `'FLAG' eq $var` at tokens k to k+2, ""
// for any other.
func flagTest(r *forestReader, k int) (v, flag string) {
	if r.text(k+1) != "eq" {
		return "", ""
	}
	for _, j := range [2]int{k, k + 2} {
		other := k + 2 - (j - k)
		if r.tok(j).Kind == lexer.Quote && r.tok(other).Kind == lexer.Variable {
			if it := quoteItem(r.text(j)); it.kind == str && !(r.text(j)[0] == '"' && strings.ContainsAny(it.str, "$@")) {
				return r.text(other), it.str
			}
		}
	}
	return "", ""
}

// loopVar is the variable a loop statement at token from ranges over the import's arguments by, "" where it does
// not: `for [my] [$v] (@args)` ($_ where none is named) or `while (my $v = shift [@args])`, @args an array of tg.args.
func (tg *tagger) loopVar(from int, kind string) string {
	r := tg.st.sr.r
	k := from + 1
	if kind == "bare_statement_for" {
		if t := r.text(k); t == "my" || t == "our" || t == "state" {
			k++
		}
		v := "$_"
		if r.tok(k).Kind == lexer.Variable && strings.HasPrefix(r.text(k), "$") {
			v, k = r.text(k), k+1
		}
		if r.text(k) == "(" && closer(r, k) == k+2 && tg.args[r.text(k+1)] {
			return v
		}
		return ""
	}
	if kind != "bare_statement_while" || r.text(k) != "(" {
		return ""
	}
	if r.text(k+1) == "my" {
		k++
	}
	v, c := r.text(k+1), closer(r, from+1)
	if r.tok(k+1).Kind != lexer.Variable || r.text(k+2) != "=" || r.text(k+3) != "shift" {
		return ""
	}
	if c == k+4 && tg.args["@_"] || c == k+5 && tg.args[r.text(k+4)] {
		return v
	}
	return ""
}

// argsFrom adds to tg.args the array a `my (..., @a) = ARGS` or `my @a = ARGS` statement over tokens from to to takes
// whole from an array of the import's arguments.
func (tg *tagger) argsFrom(from, to int) {
	r := tg.st.sr.r
	if r.text(to-1) == ";" {
		to--
	}
	if to-from < 4 || r.text(to-2) != "=" || !tg.args[r.text(to-1)] {
		return
	}
	if last := r.text(to - 3); r.tok(to-3).Kind == lexer.Variable && strings.HasPrefix(last, "@") {
		tg.args[last] = true
	} else if last == ")" && r.tok(to-4).Kind == lexer.Variable && strings.HasPrefix(r.text(to-4), "@") {
		tg.args[r.text(to-4)] = true
	}
}

// helper is the qualified name of the module's own sub a statement calls, `name(...)`, `&name(...)` or
// `__PACKAGE__->name(...)`; "" for none.
func (tg *tagger) helper(from, to int) string {
	r := tg.st.sr.r
	name := ""
	switch {
	case r.text(from) == "&" && r.tok(from+1).Kind == lexer.Word:
		name = r.text(from + 1)
	case (r.text(from) == "__PACKAGE__" || r.text(from) == tg.module) && r.text(from+1) == "->" && r.tok(from+2).Kind == lexer.Word:
		name = r.text(from + 2)
	case r.tok(from).Kind == lexer.Word && (r.text(from+1) == "(" || from+1 >= to || r.text(from+1) == ";"):
		name = r.text(from)
	default:
		return ""
	}
	if !strings.Contains(name, "::") {
		name = tg.module + "::" + name
	}
	if slices.ContainsFunc(tg.st.subs, func(s fileSub) bool { return s.name == name }) {
		return name
	}
	return ""
}

// exportLexically tags `builtin::export_lexically(NAME => \&sub, ...)`: each sub name a lexical export with the
// prototype the module gives the sub, a variable's name nothing the parse reads, anything else a gap.
func (tg *tagger) exportLexically(from, to int, guarded string, ctx context, line string, maybe bool) {
	r := tg.st.sr.r
	if guarded != "" {
		ctx.why = "an export_lexically guarded by " + guarded
	}
	rest := r.toks(from+1, to)
	if len(rest) > 0 && rest[len(rest)-1].text == ";" {
		rest = rest[:len(rest)-1]
	}
	if len(rest) < 2 || rest[0].text != "(" || !matched(rest) || rest[len(rest)-1].text != ")" {
		tg.gap(ctx, "line "+line+": an export_lexically whose list is computed")
		return
	}
	its := items(rest[1 : len(rest)-1])
	if len(its)%2 != 0 {
		tg.gap(ctx, "line "+line+": an export_lexically whose list is computed")
		return
	}
	if why := tg.may(ctx, line); why != "" {
		tg.gap(ctx, why)
		return
	}
	for i := 0; i < len(its); i += 2 {
		name, ok := constantName(its[i])
		if !ok {
			tg.gap(ctx, "line "+line+": an export_lexically of a computed name")
			continue
		}
		if strings.ContainsAny(name[:1], "$@%") {
			continue // a variable: nothing the parse reads
		}
		name = strings.TrimPrefix(name, "&")
		x := lexExport{name: name, flag: ctx.flag, maybe: maybe}
		if ts := its[i+1].toks; len(ts) == 3 && ts[0].text == "\\" && ts[1].text == "&" && ts[2].kind == lexer.Word {
			for _, s := range tg.st.subs {
				if s.name == ts[2].text || s.name == tg.module+"::"+ts[2].text {
					x.proto, x.known = s.proto, true
				}
			}
		}
		tg.t.lexical = append(tg.t.lexical, x)
	}
}

// hintToken is whether tokens from to to hold what may set a hint unread: an import or unimport not the statement's
// own head call (a base's through SUPER:: included), $^H, %^H or ${^WARNING_BITS}, or export_lexically.
func hintToken(r *forestReader, from, to int) bool {
	for k := from; k < to; k++ {
		t := r.text(k)
		switch {
		case t == "->" && importMethods[r.text(k+1)] != "" && k > from+1:
			return true
		case t == "->" && importMethods[r.text(k+1)] != "" && r.tok(from).Kind != lexer.Word:
			return true
		case t == "->" && (strings.HasSuffix(r.text(k+1), "::import") || strings.HasSuffix(r.text(k+1), "::unimport")):
			return true
		case r.tok(k).Kind == lexer.Variable && (strings.Contains(t, "^H") || strings.Contains(t, "^WARNING_BITS")):
			return true
		case strings.HasSuffix(t, "export_lexically"):
			return true
		}
	}
	return false
}

// experimental542 is what experimental.pm 0.035's import reads of perl 5.42.0: the experimental:: warning categories
// in %warnings::Offsets (warnings) and %warnings::NoOp (noop), the features in %feature::feature, the names it knows
// (%min_version), those removed by 5.42.0 (%removed_in_version) and %additional's pairs.
var experimental542 = struct {
	warnings, noop, features, known, removed map[string]bool
	additional                               map[string][]string
}{
	warnings: wordSet(`args_array_with_signatures builtin class declared_refs defer extra_paired_delimiters keyword_all
		keyword_any private_use re_strict refaliasing regex_sets try uniprop_wildcards vlb`),
	noop: wordSet(`alpha_assertions bitwise const_attr for_list isa lexical_subs postderef script_run signatures smartmatch`),
	features: wordSet(`apostrophe_as_package_separator bareword_filehandles bitwise class current_sub declared_refs defer
		evalbytes extra_paired_delimiters fc indirect isa keyword_all keyword_any module_true multidimensional postderef_qq
		refaliasing say signatures smartmatch state switch try unicode_eval unicode_strings`),
	known: wordSet(`args_array_with_signatures array_base autoderef bitwise builtin const_attr current_sub declared_refs
		defer evalbytes extra_paired_delimiters fc for_list isa lexical_topic lexical_subs postderef postderef_qq refaliasing
		regex_sets say smartmatch signatures state switch try unicode_eval unicode_strings win32_perlio`),
	removed:    wordSet(`array_base autoderef lexical_topic win32_perlio`),
	additional: map[string][]string{"postderef": {"postderef_qq"}, "switch": {"smartmatch"}, "declared_refs": {"refaliasing"}},
}

func wordSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(words) {
		set[w] = true
	}
	return set
}

// experimental evaluates `use experimental LIST` or `no experimental LIST` on perl 5.42.0 as experimental.pm 0.035's
// _enable and _disable do: a name it croaks on is a gap, and the hints before it stand.
func (s *session) experimental(sc *fileScope, u use) {
	x := experimental542
	hint := func(pragma string, on bool, arg string) {
		sc.hints = append(sc.hints, Hint{Hint: tpm.Hint{Pragma: pragma, On: on, Args: []string{arg}}, Module: u.module, Pos: u.end, Package: u.pkg})
	}
	gap := func(why string) {
		sc.unread = append(sc.unread, Unread{Module: u.module, Pos: u.end, Package: u.pkg, Reason: why})
	}
	if len(u.list) == 0 || isEmptyList(u.list, u.listGiven) {
		return
	}
	names, ok := literalNames(u.list)
	if !ok {
		gap("experimental's list is computed")
		return
	}
	var apply func(name string) bool
	apply = func(name string) bool {
		switch {
		case x.warnings[name]:
			hint("warnings", u.no, "experimental::"+name)
			if x.features[name] {
				hint("feature", !u.no, name)
			}
		case x.features[name]:
			hint("feature", !u.no, name)
		case x.noop[name] && !u.no:
		case u.no:
			// _disable carps at a name it does not know and goes on
			return true
		case !x.known[name]:
			gap("experimental croaks: Can't enable unknown feature " + name)
			return false
		case x.removed[name]:
			gap("experimental croaks: experimental feature " + name + " has been removed from perl")
			return false
		default:
			return true
		}
		for _, more := range x.additional[name] {
			if !apply(more) {
				return false
			}
		}
		return true
	}
	for _, name := range names {
		if !apply(name) {
			return
		}
	}
}
