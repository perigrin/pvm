// ABOUTME: What psc's batch commands analyse a file with: the chart, its loader on the invocation's @INC, and infer.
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
	"strconv"
	"strings"
	"unicode"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/perl"
)

// Codes of the diagnostics psc makes of what the chart and its loader say of a file.
const (
	CodeSyntax        = "syntax"         // the chart refuses the file
	CodeMissingModule = "missing-module" // perl's compile error at a use
	CodeUnreadImport  = "unread-import"  // the loader could not read all an import brings
)

// chartChecker analyses the files of one run. Files with the same @INC share an index, so a module both use is read
// once.
type chartChecker struct {
	perlPath string
	inc      load.INC
	opts     infer.Options
	indexes  map[string]*infer.NodeProjectIndex
	cache    *load.ModuleCache // the indexes'
	stop     func() error      // the indexes'
}

// newChartChecker is the checker for the files under target, on @INC as incRoots gives it, with why as incRoots'.
func newChartChecker(target string, include []string, opts infer.Options) (c *chartChecker, why string) {
	perlPath, why := targetPerl(target)
	// perl.INC is PERL5LIB's entries, then the perl's own directories.
	own := perl.INC(perlPath, "")
	all := perl.INC(perlPath, os.Getenv("PERL5LIB"))
	return &chartChecker{
		perlPath: perlPath,
		inc: load.INC{Include: perl.Expand(perlPath, include), PERL5LIB: all[:len(all)-len(own)], Default: own,
			Known: len(own) > 0, Version: dollarBracket(perl.Version(perlPath))},
		opts:    opts,
		indexes: map[string]*infer.NodeProjectIndex{},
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

// analyze is the analysis of the file at path, whose text is source, with its #! line's -I ahead of the run's.
func (c *chartChecker) analyze(path string, source []byte) (*infer.NodeFileAnalysis, error) {
	inc := c.inc
	inc.Include = withShebang(source, c.perlPath, inc.Include)
	key := strings.Join(inc.Include, "\x00")
	idx := c.indexes[key]
	if idx == nil {
		idx = infer.NewNodeProjectIndex(inc)
		idx.Options, idx.Cache, idx.Stop = c.opts, c.cache, c.stop
		c.indexes[key] = idx
	}
	return idx.AnalyzeSource(path, source)
}

// errDiagnostics is what a command returns once it has printed what is wrong with a file.
var errDiagnostics = errors.New("diagnostics found")

// refusalError is analyze's err for a command that needs the whole file: a refusal is printed to w as check words it,
// and is errDiagnostics.
func refusalError(w io.Writer, path string, source []byte, err error) error {
	var refused *infer.NodeRefusal
	if !errors.As(err, &refused) {
		return err
	}
	d := refusal(refused, source)
	d.Message += uncheckedRest
	fmt.Fprintln(w, infer.FormatDiagnostic(printable(path), source, d))
	return errDiagnostics
}

// check is what psc check reports of the file at path, in source order. A file the chart refuses gives its refusal
// and nothing else, but for perl's errors at the imports before it, which perl gives first.
func (c *chartChecker) check(path string, source []byte) ([]infer.Diagnostic, error) {
	res, diags, err := c.open(path, source)
	if err == nil && res == nil {
		diags[len(diags)-1].Message += uncheckedRest
	}
	return diags, err
}

// uncheckedRest ends what a command says of a file the chart refuses.
const uncheckedRest = "; nothing else in the file was checked"

// open is the analysis of the file at path and what check reports of it, the refusal last. The analysis of a file the
// chart refuses is nil.
func (c *chartChecker) open(path string, source []byte) (*infer.NodeFileAnalysis, []infer.Diagnostic, error) {
	res, err := c.analyze(path, source)
	var refused *infer.NodeRefusal
	switch {
	case errors.As(err, &refused):
		return nil, append(slices.DeleteFunc(importErrors(refused.Loaded), func(d infer.Diagnostic) bool { return int(d.StartByte) > refused.Byte }), refusal(refused, source)), nil
	case err != nil:
		return nil, nil, err
	}
	for i, d := range res.Diagnostics {
		if d.Code == infer.CodeAmbiguous && d.Suggestion == "" {
			res.Diagnostics[i].Suggestion = "write it in a form that has one reading: `Foo->new(1)` for `new Foo (1)`, or parentheses, as in `f(g(1))` for `f g(1)` and `(sub :lvalue { 1 })`"
		}
	}
	diags := append(append(loaderDiagnostics(res), c.unsearched(res.Loaded)...), gathered(res.Diagnostics, source)...)
	slices.SortStableFunc(diags, func(a, b infer.Diagnostic) int { return cmp.Compare(a.StartByte, b.StartByte) })
	return res, diags, nil
}

// gathered is the diags of source with one note for all those that rest on the same unread import: the first in the
// file, which says where the others are and what would settle them.
func gathered(diags []infer.Diagnostic, source []byte) []infer.Diagnostic {
	first, more, lines := map[load.Unread]int{}, map[int]int{}, map[int][]string{}
	var out []infer.Diagnostic
	slices.SortStableFunc(diags, func(a, b infer.Diagnostic) int { return cmp.Compare(a.StartByte, b.StartByte) })
	for _, d := range diags {
		if d.Unread.Module != "" {
			if i, ok := first[d.Unread]; ok {
				more[i]++
				if line := strconv.Itoa(1 + bytes.Count(source[:d.StartByte], []byte("\n"))); !slices.Contains(lines[i], line) {
					lines[i] = append(lines[i], line)
				}
				continue
			}
			first[d.Unread], d.Suggestion = len(out), settles(d.Unread)
		}
		out = append(out, d)
	}
	for i, n := range more {
		at := "line " + lines[i][0]
		if last := len(lines[i]) - 1; last > 0 {
			at = "lines " + strings.Join(lines[i][:last], ", ") + " and " + lines[i][last]
		}
		out[i].Message += fmt.Sprintf(" (and %d more, at %s)", n, at) // Kept has none of it
	}
	return out
}

// refusal is the diagnostic for a file the chart refuses. After an import that was not read, or not in full, it is a
// note where that import may bring what the file is refused for want of (perigrin, 2026-12-24: "accepted with a note unless we know exactly why perl would
// reject something").
func refusal(r *infer.NodeRefusal, src []byte) infer.Diagnostic {
	d := infer.Diagnostic{StartByte: uint32(r.Byte), EndByte: uint32(r.Byte + 1), Severity: infer.Error, Code: CodeSyntax,
		Message: "syntax error: " + refusedAt(r, src)}
	if len(r.Undeclared) > 0 {
		d.Message = fmt.Sprintf("syntax error: nothing declares `%s` before it is used here", r.Undeclared[0])
	}
	for _, u := range r.Loaded.Unread {
		if u.Pos <= r.Byte && u.Module != "" && r.Loaded.MayNeed(src, u, r.Byte) {
			d.Severity, d.Suggestion = infer.Info, settles(u)
			d.Message = fmt.Sprintf("psc cannot read the file past this point; %s was not read (%s) and may bring what is missing", u.Module, u.Reason)
		}
	}
	return d
}

// refusedAt says which token of src the chart refused and what stands before it, from the tokens the loader read. An
// open bracket is named where the code ends, or where it is no block's, which a statement inside does not end.
func refusedAt(r *infer.NodeRefusal, src []byte) string {
	const unknown = "perl's grammar does not allow what is here"
	if r.Loaded.File == nil || r.Loaded.File.Stream == nil || r.Loaded.File.Pos != nil {
		return unknown
	}
	raw := r.Loaded.File.Stream.Raw
	var before, at *lexer.Token
	var open []lexer.Token
	for _, tok := range r.Loaded.File.Stream.Tokens {
		t := &raw[tok.Index]
		if t.Start >= r.Byte {
			at = t
			break
		}
		if t.Kind == lexer.CloseBracket && len(open) > 0 {
			open = open[:len(open)-1]
		} else if t.Kind == lexer.Operator && t.End == t.Start+1 && strings.IndexByte("([{", src[t.Start]) >= 0 {
			open = append(open, *t)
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
	if n := len(open); n > 0 {
		o := open[n-1]
		opener = src[o.Start]
		opened = fmt.Sprintf("the `%c` opened on line %d", opener, 1+bytes.Count(src[:o.Start], []byte("\n")))
	}
	switch {
	case at != nil && at.Start != r.Byte:
		return unknown // the loader split the text otherwise
	case at == nil && before == nil:
		return "the code ends here"
	case at == nil && opened != "":
		return fmt.Sprintf("the code ends after %s, and %s is still open", show(before), opened)
	case at == nil:
		return "the code ends after " + show(before)
	case at.Kind == lexer.Error:
		return fmt.Sprintf("perl knows no character \\x%02X here", src[at.Start])
	case at.Kind == lexer.UnknownRest:
		return "what starts with " + show(at) + " here has no end"
	case at.Kind == lexer.HeredocOpen && (raw[len(raw)-1].Kind == lexer.UnknownRest ||
		!slices.ContainsFunc(raw, func(t lexer.Token) bool { return t.Kind == lexer.HeredocBody && t.Start > at.Start })):
		return "the here-document " + show(at) + " has no end"
	case at.Kind == lexer.CloseBracket && opened == "":
		return show(at) + " closes nothing: no bracket is open here"
	case at.Kind == lexer.CloseBracket && src[at.Start] != map[byte]byte{'(': ')', '[': ']', '{': '}'}[opener]:
		return show(at) + " cannot close " + opened
	case before == nil:
		return "a file cannot start with " + show(at)
	case at.Kind != lexer.CloseBracket && opened != "" && !open[len(open)-1].OpensBlock:
		return fmt.Sprintf("%s cannot follow %s here, and %s is still open", show(at), show(before), opened)
	}
	return show(at) + " cannot follow " + show(before) + " here"
}

// settles is what would tell psc what u's module brings.
func settles(u load.Unread) string {
	file := strings.ContainsAny(u.Module, "./")
	switch {
	case u.NotFound() && (strings.HasPrefix(u.Module, "./") || strings.HasPrefix(u.Module, "../")):
		return "run psc from the directory perl runs in"
	case u.NotFound() && file:
		return fmt.Sprintf("name the directory %s is in with -I", u.Module)
	case u.NotFound():
		return fmt.Sprintf("install %s, or name its directory with -I", u.Module)
	case u.Conditional || u.Module == "if" || u.Module == "BEGIN":
		return "load the module with a plain `use` and the names it is to bring"
	case file:
		return "declare the sub before it is used, as `sub foo;` does"
	}
	return fmt.Sprintf("a declaration file, %s.tpm, would say what it brings; PVM does not read one of your own yet", strings.ReplaceAll(u.Module, "::", "/"))
}

// unsearched is a note at the first import of a module that was not found, where the project's perl is known but not its
// library directories: there it is no error, since perl may have the module in one of them.
func (c *chartChecker) unsearched(l *load.Result) []infer.Diagnostic {
	if c.perlPath == "" || c.inc.Known {
		return nil
	}
	var missing []load.Unread
	for _, u := range l.Unread {
		if u.NotFound() && !u.Hints && !slices.ContainsFunc(missing, func(m load.Unread) bool { return m.Module == u.Module }) {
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
	return []infer.Diagnostic{{StartByte: uint32(first.Pos - 1), EndByte: uint32(first.Pos), Severity: infer.Info, Code: CodeUnreadImport,
		Message:    fmt.Sprintf("%s%s is not found, and no Config.pm says which library directories %s has", first.Module, more, c.perlPath),
		Suggestion: settles(first)}}
}

// importErrors are perl's compile errors at the file's imports.
func importErrors(l *load.Result) []infer.Diagnostic {
	var out []infer.Diagnostic
	for _, e := range l.Errors {
		out = append(out, infer.Diagnostic{StartByte: uint32(e.Pos - 1), EndByte: uint32(e.Pos), Severity: infer.Error,
			Code: CodeMissingModule, Message: e.Message})
	}
	return out
}

// loaderDiagnostics are perl's compile errors at the file's imports, and a note at a name the file uses and nothing read
// declares, where an import not read in full may bring it: one for all the names the same imports may bring. A module not
// found where perl may look elsewhere is a note at its first import, whether the file turns on it or not; any other
// import not read that nothing in the file turns on gets none.
func loaderDiagnostics(res *infer.NodeFileAnalysis) []infer.Diagnostic {
	out := importErrors(res.Loaded)
	failed := map[int]bool{}
	for _, e := range res.Loaded.Errors {
		failed[e.Pos] = true
	}
	note := func(at int, name, msg, kept string, from load.Unread) {
		out = append(out, infer.Diagnostic{StartByte: uint32(at), EndByte: uint32(at + len(name)), Severity: infer.Info,
			Code: CodeUnreadImport, Message: msg, Kept: kept, Suggestion: settles(from)})
	}
	noted := map[string]bool{}
	for _, e := range res.Loaded.Errors {
		noted[e.Module] = true // the error says it
	}
	for _, u := range res.Loaded.Withheld {
		failed[u.Pos] = true
		if !noted[u.Module] {
			noted[u.Module] = true
			out = append(out, infer.Diagnostic{StartByte: uint32(u.Pos - 1), EndByte: uint32(u.Pos), Severity: infer.Info,
				Code: CodeUnreadImport, Message: u.Module + " is " + u.Reason, Kept: u.Module + " is not found", Suggestion: settles(u)})
		}
	}
	type group struct {
		first infer.Undeclared
		names map[string]bool
	}
	groups, order := map[string]*group{}, []*group{}
	explained := map[int]bool{} // where a name of a group is
	for _, u := range res.Undeclared {
		if len(u.From) == 0 {
			continue
		}
		explained[u.Byte] = true
		if slices.ContainsFunc(u.From, func(g load.Unread) bool { return failed[g.Pos] }) {
			continue // perl's error, or the note, at the import says it
		}
		key := fmt.Sprint(u.From)
		if groups[key] == nil {
			groups[key] = &group{u, map[string]bool{}}
			order = append(order, groups[key])
		}
		groups[key].names[u.Name] = true
	}
	for _, g := range order {
		msg := fmt.Sprintf("nothing psc read declares `%s`", g.first.Name)
		if n := len(g.names) - 1; n > 0 {
			msg += fmt.Sprintf(" (or %d more after it)", n)
		}
		var mods []string
		for _, m := range g.first.From {
			if !slices.Contains(mods, m.Module) {
				mods = append(mods, m.Module)
			}
		}
		msg += "; it may come from " + strings.Join(mods, " or ") + ", not read in full"
		note(g.first.Byte, g.first.Name, msg+": "+g.first.From[0].Reason, msg, g.first.From[0])
	}
	for _, u := range res.Loaded.Unread {
		if u.Supplied && !explained[u.Pos] {
			from := u
			if i := slices.IndexFunc(res.Loaded.Unread, func(f load.Unread) bool { return f.Module == u.Module && !f.Supplied }); i >= 0 {
				from = res.Loaded.Unread[i]
			}
			note(u.Pos, u.Name, u.Reason, "", from)
		}
	}
	return out
}
