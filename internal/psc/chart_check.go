// ABOUTME: What psc's batch commands analyse a file with: the chart, its loader on the invocation's @INC, and the analysis.
// ABOUTME: It turns a refused file, a module perl cannot locate and an import that was not read into diagnostics.

package psc

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/perl"
	reports "tamarou.com/pvm/internal/source"
)

// Codes of the diagnostics psc makes of what the chart and its loader say of a file.
const (
	CodeSyntax        = "syntax"         // the chart refuses the file
	CodeMissingModule = "missing-module" // perl's compile error at a use
	CodeUnreadImport  = "unread-import"  // the loader could not read all an import brings
	// CodeLoopChangesArray is a change of the array a loop runs over.
	CodeLoopChangesArray = "loop-changes-array"
)

// chartChecker analyses the files of one run. Files with the same @INC share an index, so a module both use is read
// once.
type chartChecker struct {
	perlPath string
	inc      load.INC
	opts     Options
	indexes  map[string]*analyzer
	cache    *load.ModuleCache // the indexes'
	verbose  bool              // whether a note that rests on something unread ends with the loader's whole reason
	stop     func() error      // the indexes'
	now      func() time.Time  // nil for the real time
}

func (c *chartChecker) time() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

// newChartChecker is the checker for the files under target, on @INC as incRoots gives it, with why as incRoots'.
func newChartChecker(target string, include []string, opts Options) (c *chartChecker, why string) {
	perlPath, why := targetPerl(target)
	// perl.INC is PERL5LIB's entries, then the perl's own directories.
	own := perl.INC(perlPath, "")
	all := perl.INC(perlPath, os.Getenv("PERL5LIB"))
	return &chartChecker{
		perlPath: perlPath,
		inc: load.INC{Include: perl.Expand(perlPath, include), PERL5LIB: all[:len(all)-len(own)], Default: own,
			Known: len(own) > 0, Version: dollarBracket(perl.Version(perlPath))},
		opts:    opts,
		indexes: map[string]*analyzer{},
		cache:   load.NewModuleCache(),
	}, why
}

// dollarBracket is `$]` of the perl whose Config.pm says version: "5.042000" for "5.42.0", "" where it is no version.
func dollarBracket(version string) string {
	var major, minor, patch int
	if _, err := fmt.Sscanf(version, "%d.%d.%d", &major, &minor, &patch); err != nil {
		return ""
	}
	return fmt.Sprintf("%d.%03d%03d", major, minor, patch)
}

// analyze is the analysis of the file at path, whose text is source.
func (c *chartChecker) analyze(path string, source []byte) (*analysis, error) {
	return c.index(source).AnalyzeSource(path, source)
}

// index is what analyses a file whose text is source, with its #! line's -I ahead of the run's.
func (c *chartChecker) index(source []byte) *analyzer {
	inc := c.inc
	inc.Include = withShebang(source, c.perlPath, inc.Include)
	key := strings.Join(inc.Include, "\x00")
	idx := c.indexes[key]
	if idx == nil {
		idx = newAnalyzer(inc)
		idx.Options, idx.Cache = c.opts, c.cache
		c.indexes[key] = idx
	}
	idx.Stop = c.stop // which recover changes
	return idx
}

// errDiagnostics is what a command returns once it has printed what is wrong with a file.
var errDiagnostics = errors.New("diagnostics found")

// refusalError is analyze's err for a command that needs the whole file: a refusal is printed to w as check words it,
// and is errDiagnostics.
func refusalError(w io.Writer, path string, source []byte, err error) error {
	var refused *reports.Refusal
	if !errors.As(err, &refused) {
		return err
	}
	d := refusal(refused, source)
	d.Message += uncheckedRest
	fmt.Fprintln(w, reports.FormatDiagnostic(printable(path), source, d))
	return errDiagnostics
}

// check is what psc check reports of the file at path: what open does, and past a syntax error what recover can read.
func (c *chartChecker) check(path string, source []byte) ([]reports.Diagnostic, error) {
	deadline := c.time().Add(checkLimit)
	_, refused, diags, err := c.open(path, source)
	if refused != nil {
		rec, stopped := c.rest(path, source, refused, diags, deadline)
		switch {
		case stopped != nil:
			return nil, stopped
		case rec == nil:
			diags[len(diags)-1].Message += uncheckedRest
		default:
			diags = byPlace(append([]reports.Diagnostic{rec.first}, rec.diags...))
		}
	}
	if c.verbose {
		for i, d := range diags {
			if d.Unread.Reason != "" {
				diags[i].Message += " (" + d.Unread.Reason + ")"
			}
		}
	}
	return diags, err
}

// rest is what recover reads of source, which r refuses, before deadline, with what open reported of it, diags. It is nil
// where that cannot be read in time.
func (c *chartChecker) rest(path string, source []byte, r *reports.Refusal, diags []reports.Diagnostic, deadline time.Time) (*recovered, error) {
	rec, err := c.recover(path, source, r, deadline)
	if errors.Is(err, errTooLong) {
		return nil, nil
	}
	if rec == nil {
		return nil, err
	}
	last := len(diags) - 1
	rec.first = diags[last]
	rec.first.Message += rec.unchecked(source)
	rec.diags = merged(diags[:last], rec.diags)
	return rec, nil
}

// merged is diags with more, less each of those at a byte where diags, of the text read further, has one: that says more.
func merged(more, diags []reports.Diagnostic) []reports.Diagnostic {
	out := slices.DeleteFunc(slices.Clone(more), func(d reports.Diagnostic) bool {
		return slices.ContainsFunc(diags, func(g reports.Diagnostic) bool { return g.StartByte == d.StartByte })
	})
	return byPlace(append(out, diags...))
}

// byPlace sorts diags by where they start.
func byPlace(diags []reports.Diagnostic) []reports.Diagnostic {
	slices.SortStableFunc(diags, func(a, b reports.Diagnostic) int { return cmp.Compare(a.StartByte, b.StartByte) })
	return diags
}

// uncheckedRest ends what a command says of a file the chart refuses.
const uncheckedRest = "; nothing else in the file was checked"

// open is the analysis of the file at path, or the chart's refusal of it, and what check reports of it, the refusal last.
func (c *chartChecker) open(path string, source []byte) (*analysis, *reports.Refusal, []reports.Diagnostic, error) {
	return c.read(path, source, &blanked{})
}

// read is open of the file at path whose text, less b, is source.
func (c *chartChecker) read(path string, source []byte, b *blanked) (*analysis, *reports.Refusal, []reports.Diagnostic, error) {
	res, err := c.index(source).AnalyzeBlanked(path, source, b.names, b.unread)
	var refused *reports.Refusal
	switch {
	case errors.As(err, &refused):
		return nil, refused, append(slices.DeleteFunc(importErrors(refused.Loaded), func(d reports.Diagnostic) bool { return int(d.StartByte) > refused.Byte }), refusal(refused, source)), nil
	case err != nil:
		return nil, nil, nil, err
	}
	for i, d := range res.Diagnostics {
		if d.Unread.Module != "" {
			res.Diagnostics[i].Suggestion = settles(d.Unread, "correct the call; where it is meant for perl's own builtin, write that as `CORE::hex($x)` for `hex($x)`, and psc knows which sub is called")
		}
		if d.Code == reports.CodeAmbiguous && d.Suggestion == "" {
			res.Diagnostics[i].Suggestion = "write it in a form that has one reading: `Foo->new(1)` for `new Foo (1)`, or parentheses, as in `f(g(1))` for `f g(1)` and `(sub :lvalue { 1 })`"
		}
	}
	undeclared, loaded := res.Undeclared, res.Loaded
	if b.names != nil {
		undeclared, loaded = b.without(res)
	}
	diags := append(append(loaderDiagnostics(undeclared, loaded, source), c.unsearched(res.Loaded)...), res.Diagnostics...)
	diags = append(diags, loopChanges(res, source)...)
	return res, nil, byPlace(diags), nil
}

// refusal is the diagnostic for a file the chart refuses. After an import that was not read, or not in full, it is a
// note where that import may bring what the file is refused for want of (perigrin, 2026-12-24: "accepted with a note
// unless we know exactly why perl would reject something"). A bracket still open where the code ends is an error all
// the same after a module that was found (issue 80670419), but where a source filter may have rewritten the source or
// the bracket may stand in a quote.
// shortcut: a sub an import brings with a parser of its own (perl's keyword API) may read an unpaired bracket too, and
// no list of those modules is kept; make it a note after one if one turns up.
func refusal(r *reports.Refusal, src []byte) reports.Diagnostic {
	why, open := refusedAt(r, src)
	found := "if a sub is missing, " + declaring("foo") + "; syntax that a module adds cannot be declared, and `perl -c` says whether perl accepts the file"
	if len(r.Undeclared) > 0 {
		found = supplying([]use{{name: r.Undeclared[0], feature: load.FeatureOf(r.Undeclared[0])}})
	}
	d := reports.Diagnostic{StartByte: uint32(r.Byte), EndByte: uint32(r.Byte + 1), Severity: reports.Error, Code: CodeSyntax,
		Message: "syntax error: " + why}
	var from []load.Unread
	for _, u := range r.Loaded.Unread {
		if u.Pos <= r.Byte && u.Module != "" && (open && r.Loaded.MayFilter(u) || (!open || mayQuote(r.Loaded, u, src)) && r.Loaded.MayNeed(src, u, r.Byte)) {
			from = append(from, u)
		}
	}
	if len(from) > 0 {
		from = likeliest(from)
		d.Severity, d.Suggestion, d.Unread = reports.Info, settles(from[0], found), from[0]
		d.Message = fmt.Sprintf("psc cannot read the file past this point: %s, unless %s, allows it", why, load.Causes(from, src))
	}
	return d
}

// likeliest are those of us that a note names: the nearest one's statement, or the nearest's that a module not found
// leaves unread, which the user can put right. us is not empty.
func likeliest(us []load.Unread) []load.Unread {
	best := slices.MaxFunc(us, func(a, b load.Unread) int {
		if (a.Missing() != "") != (b.Missing() != "") {
			return map[bool]int{true: 1, false: -1}[a.Missing() != ""]
		}
		return cmp.Compare(a.Pos, b.Pos)
	})
	out := []load.Unread{best}
	for _, u := range us {
		if u.Pos == best.Pos && u.Module != best.Module {
			out = append(out, u)
		}
	}
	return out
}

// mayQuote is whether src has a `<` or a `/` read as an operator after a word that u may bring as a sub: perl then reads
// a here-document, a glob or a pattern there, whatever brackets it holds.
func mayQuote(l *load.Result, u load.Unread, src []byte) bool {
	if u.Packages {
		return false // every sub it brings is known
	}
	toks, raw := l.File.Stream.Tokens, l.File.Stream.Raw
	tok := func(i int) lexer.Token {
		if i < 0 {
			return lexer.Token{}
		}
		return raw[toks[i].Index]
	}
	text := func(i int) string { return string(src[tok(i).Start:tok(i).End]) }
	for i := 1; i < len(toks); i++ {
		if tok(i-1).Start < u.Pos || tok(i-1).Kind != lexer.Word || tok(i).Kind != lexer.Operator || !strings.ContainsAny(text(i)[:1], "</") ||
			tok(i-2).Kind == lexer.FuncSigil || text(i-2) == "->" {
			continue
		}
		word := text(i - 1)
		at := strings.LastIndex(word, "::")
		switch {
		case at >= 0 && u.Module != word[:at] && u.Package != word[:at], u.Name != "" && u.Name[strings.LastIndex(u.Name, ":")+1:] != word[at+1:]:
		case u.Hints && !load.FeatureGated(word), lexer.IsKeyword(word) && !load.FeatureGated(word):
		case slices.ContainsFunc(l.Decls, func(d load.Decl) bool { return d.Name == word }):
		default:
			return true
		}
	}
	return false
}

// refusedAt says which token of src the chart refused and what stands before it, from the tokens the loader read. An
// open bracket is named where the code ends, or where it is no block's, which a statement inside does not end.
// open is whether the code ends with one open.
func refusedAt(r *reports.Refusal, src []byte) (why string, open bool) {
	if len(r.Undeclared) > 0 {
		return fmt.Sprintf("nothing declares `%s` before it is used here", r.Undeclared[0]), false
	}
	const unknown = "perl's grammar does not allow what is here"
	if r.Loaded.File == nil || r.Loaded.File.Stream == nil || r.Loaded.File.Pos != nil {
		return unknown, false
	}
	raw := r.Loaded.File.Stream.Raw
	var before, at *lexer.Token
	var brackets []lexer.Token
	for _, tok := range r.Loaded.File.Stream.Tokens {
		t := &raw[tok.Index]
		if t.Start >= r.Byte {
			at = t
			break
		}
		if t.Kind == lexer.CloseBracket && len(brackets) > 0 {
			brackets = brackets[:len(brackets)-1]
		} else if t.Kind == lexer.Operator && t.End == t.Start+1 && strings.IndexByte("([{", src[t.Start]) >= 0 {
			brackets = append(brackets, *t)
		}
		before = t
	}
	show := func(t *lexer.Token) string {
		line, _, more := strings.Cut(string(src[t.Start:t.End]), "\n")
		text := []rune(strings.Map(func(c rune) rune {
			if !unicode.IsPrint(c) {
				return ' '
			}
			return c
		}, line))
		if len(text) > 30 {
			text, more = text[:30], true
		}
		if more {
			return "`" + string(text) + "...`"
		}
		return "`" + string(text) + "`"
	}
	opener, opened := byte(0), ""
	if n := len(brackets); n > 0 {
		o := brackets[n-1]
		opener = src[o.Start]
		opened = fmt.Sprintf("the `%c` opened on line %d", opener, 1+bytes.Count(src[:o.Start], []byte("\n")))
	}
	switch {
	case at != nil && at.Start != r.Byte:
		return unknown, false // the loader split the text otherwise
	case at == nil && before == nil:
		return "the code ends here", false
	case at == nil && opened != "":
		return fmt.Sprintf("the code ends after %s, and %s is still open", show(before), opened), true
	case at == nil:
		return "the code ends after " + show(before), false
	case at.Kind == lexer.Error:
		return fmt.Sprintf("perl knows no character \\x%02X here", src[at.Start]), false
	case at.Kind == lexer.UnknownRest:
		return "what starts with " + show(at) + " here has no end", false
	case at.Kind == lexer.HeredocOpen && (raw[len(raw)-1].Kind == lexer.UnknownRest ||
		!slices.ContainsFunc(raw, func(t lexer.Token) bool { return t.Kind == lexer.HeredocBody && t.Start > at.Start })):
		return "the here-document " + show(at) + " has no end", false
	case at.Kind == lexer.CloseBracket && opened == "":
		return show(at) + " closes nothing: no bracket is open here", false
	case at.Kind == lexer.CloseBracket && src[at.Start] != map[byte]byte{'(': ')', '[': ']', '{': '}'}[opener]:
		return show(at) + " cannot close " + opened, false
	case before == nil:
		return "a file cannot start with " + show(at), false
	case at.Kind != lexer.CloseBracket && opened != "" && !brackets[len(brackets)-1].OpensBlock:
		return fmt.Sprintf("%s cannot follow %s here, and %s is still open", show(at), show(before), opened), false
	}
	return show(at) + " cannot follow " + show(before) + " here", false
}

// declaring is how a file tells psc of name, which an import may bring: perl 5.42.0 runs the program as before, but warns
// "Prototype mismatch" where the line and the sub differ in prototype, and an `our` after a lexical import hides it.
func declaring(name string) string {
	where := ", in the same package"
	if strings.Contains(name, "::") {
		where = "" // it spells its package
	}
	if strings.ContainsAny(name[:1], "$@%") {
		return fmt.Sprintf("write `our %s;` before what brings it%s", name, where)
	}
	return fmt.Sprintf("write `sub %s;` before what brings it%s, with the sub's prototype if it has one, as in `sub %s($$);`", name, where, name)
}

// use is a name a file uses at byte at that nothing read declares: a word that feature gives a meaning, or where that
// is "" what an import may bring, from the likeliest before it.
type use struct {
	name, feature string
	at            int
	from          []load.Unread
	others        bool // whether another import above may bring it too
}

// supplying is how a file supplies what uses name itself, spelled out for the first of each kind.
func supplying(uses []use) string {
	var parts []string
	seen := map[string]bool{}
	for _, u := range uses {
		kind, part := "sub", fmt.Sprintf("if `%s` does come from there, %s", u.name, declaring(u.name))
		switch {
		case u.feature != "":
			kind, part = "feature", fmt.Sprintf("for `%s`, write `use feature '%s';`", u.name, u.feature)
		case strings.ContainsAny(u.name[:1], "$@%"):
			kind = "variable"
		}
		if !seen[kind] {
			seen[kind] = true
			parts = append(parts, part)
		}
	}
	if len(uses) > len(parts) {
		parts = append(parts, "likewise for the others")
	}
	return strings.Join(parts, "; ")
}

// settles is what would settle a note that rests on u: finding its module, or found where that is found already.
func settles(u load.Unread, found string) string {
	m := u.Missing()
	switch {
	case strings.HasPrefix(m, "./") || strings.HasPrefix(m, "../"):
		return "run psc from the directory perl runs in"
	case strings.ContainsAny(m, "./"):
		return fmt.Sprintf("name the directory %s is in with -I", m)
	case m != "":
		return fmt.Sprintf("install %s, or name its directory with -I", m)
	}
	return found
}

// unsearched is a note at the first import of a module that was not found, where the project's perl is known but not its
// library directories: there it is no error, since perl may have the module in one of them.
func (c *chartChecker) unsearched(l *load.Result) []reports.Diagnostic {
	if c.perlPath == "" || c.inc.Known {
		return nil
	}
	var missing []load.Unread
	for _, u := range l.Unread {
		if u.Missing() != "" && !u.Hints && !slices.ContainsFunc(missing, func(m load.Unread) bool { return m.Missing() == u.Missing() }) {
			missing = append(missing, u)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	first, more := missing[0], ""
	if n := len(missing) - 1; n > 0 {
		more = fmt.Sprintf(" (or %d more after it)", n)
	}
	return []reports.Diagnostic{{StartByte: uint32(first.Pos - 1), EndByte: uint32(first.Pos), Severity: reports.Info, Code: CodeUnreadImport,
		Message:    fmt.Sprintf("%s%s is not found, and no Config.pm says which library directories %s has", first.Missing(), more, c.perlPath),
		Suggestion: settles(first, "")}}
}

// importErrors are perl's compile errors at the file's imports.
func importErrors(l *load.Result) []reports.Diagnostic {
	var out []reports.Diagnostic
	for _, e := range l.Errors {
		out = append(out, reports.Diagnostic{StartByte: uint32(e.Pos - 1), EndByte: uint32(e.Pos), Severity: reports.Error,
			Code: CodeMissingModule, Message: e.Message})
	}
	return out
}

// loaderDiagnostics are perl's compile errors at the file's imports, and a note at the first name the file uses and
// nothing read declares, where an import not read in full may bring it: one for all the names the nearest such import, or
// BEGIN block, before each may bring. A module not found where perl may look elsewhere is a note at its first import,
// whether the file turns on it or not; any other import not read that nothing in the file turns on gets none.
func loaderDiagnostics(undeclared []reports.Undeclared, loaded *load.Result, source []byte) []reports.Diagnostic {
	out := importErrors(loaded)
	failed := map[int]bool{}
	noted := map[string]bool{}
	for _, e := range loaded.Errors {
		failed[e.Pos] = true
		noted[e.Module] = true // the error says it
	}
	for _, u := range loaded.Withheld {
		failed[u.Pos] = true
		if !noted[u.Module] {
			noted[u.Module] = true
			why, more, _ := strings.Cut(strings.TrimPrefix(u.Reason, elsewhere), ": ")
			if what, _, _ := strings.Cut(more, ": "); what != "" && (strings.HasPrefix(why, "line ") || strings.HasSuffix(why, "'s top level")) {
				why += ": " + what // a place alone says nothing
			}
			if strings.HasPrefix(u.Reason, elsewhere) {
				why = elsewhere + why
			}
			out = append(out, reports.Diagnostic{StartByte: uint32(u.Pos - 1), EndByte: uint32(u.Pos), Severity: reports.Info,
				Code: CodeUnreadImport, Message: u.Module + " is " + why, Kept: u.Module + " is not found", Suggestion: settles(u, ""), Unread: u})
		}
	}
	var uses []use
	explained := map[int]bool{} // where one of uses is
	said := map[string]bool{}   // the names in uses, each with its package: the first note says what settles all
	for _, u := range undeclared {
		if len(u.From) == 0 {
			continue
		}
		explained[u.Byte] = true
		key := u.Package + " " + u.Name
		if !said[key] && !slices.ContainsFunc(u.From, func(g load.Unread) bool { return failed[g.Pos] }) { // perl's error, or the note, at the import says it
			said[key] = true
			from := likeliest(u.From)
			uses = append(uses, use{name: u.Name, at: u.Byte, from: from,
				others: slices.ContainsFunc(u.From, func(g load.Unread) bool { return g.Pos != from[0].Pos })})
		}
	}
	for _, u := range loaded.Unread {
		if !u.Supplied || explained[u.Pos] {
			continue
		}
		from := u
		for _, f := range loaded.Unread {
			if f.Module == u.Module && !f.Supplied && f.Pos <= u.Pos {
				from = f
			}
		}
		if !failed[from.Pos] {
			word := cmp.Or(u.Name, bareWordAt(source, u.Pos))
			s := use{name: word, at: u.Pos, from: []load.Unread{from}}
			if u.Hints {
				s.feature = load.FeatureOf(word)
			}
			uses = append(uses, s)
		}
	}
	slices.SortStableFunc(uses, func(a, b use) int { return cmp.Compare(a.at, b.at) })
	causes := map[int][]use{} // by where the import ends
	var order []int
	for _, u := range uses {
		pos := u.from[0].Pos
		if causes[pos] == nil {
			order = append(order, pos)
		}
		if !slices.ContainsFunc(causes[pos], func(o use) bool { return o.name == u.name }) {
			causes[pos] = append(causes[pos], u)
		}
	}
	for _, pos := range order {
		all := causes[pos]
		u, them := all[0], "it"
		if len(all) > 1 {
			them = "they"
		}
		cause, others := load.Causes(u.from, source), ""
		if slices.ContainsFunc(all, func(o use) bool { return o.others }) {
			others = ", or another import above"
		}
		names := ""
		for _, u := range all {
			names += "`" + u.name + "`"
		}
		msg := fmt.Sprintf("psc cannot tell what %s; %s may come from ", listed(all), them)
		out = append(out, reports.Diagnostic{StartByte: uint32(u.at), EndByte: uint32(u.at + len(u.name)), Severity: reports.Info,
			Code: CodeUnreadImport, Message: msg + cause + others, Kept: msg + load.WithoutLine(cause) + others,
			Suggestion: settles(u.from[0], supplying(all)), Unread: u.from[0], Names: names})
	}
	return out
}

// elsewhere starts the reason of a module not found where perl may find it, before what may change where perl looks.
const elsewhere = "not found, but perl may look elsewhere: "

// listed is "`a` is", or "`a`, `b` and `c` are", with at most three of uses named.
func listed(uses []use) string {
	const most = 3
	var out []string
	for _, n := range uses[:min(most, len(uses))] {
		out = append(out, "`"+n.name+"`")
	}
	if n := len(uses) - most; n > 0 {
		out = append(out, fmt.Sprintf("%d more", n))
	}
	if len(out) == 1 {
		return out[0] + " is"
	}
	return strings.Join(out[:len(out)-1], ", ") + " and " + out[len(out)-1] + " are"
}

// bareWordAt is the word of source at byte at, without a package or a quote after it.
func bareWordAt(source []byte, at int) string {
	n := bytes.IndexFunc(source[at:], func(c rune) bool { return c != '_' && !unicode.IsLetter(c) && !unicode.IsDigit(c) })
	if n < 0 {
		n = len(source) - at
	}
	return string(source[at : at+n])
}
