// ABOUTME: What psc's batch commands analyse a file with: the chart, its loader on the invocation's @INC, and infer.
// ABOUTME: It turns a refused file, a module perl cannot locate and an import that was not read into diagnostics.

package psc

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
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
			Known: len(own) > 0},
		opts:    opts,
		indexes: map[string]*infer.NodeProjectIndex{},
		cache:   load.NewModuleCache(),
	}, why
}

// analyze is the analysis of the file at path, whose text is source, with its #! line's -I ahead of the run's.
func (c *chartChecker) analyze(path string, source []byte) (*infer.NodeFileAnalysis, error) {
	inc := c.inc
	inc.Include = withShebang(source, c.perlPath, inc.Include)
	key := strings.Join(inc.Include, "\x00")
	idx := c.indexes[key]
	if idx == nil {
		idx = infer.NewNodeProjectIndex(inc)
		idx.Options, idx.Cache = c.opts, c.cache
		c.indexes[key] = idx
	}
	return idx.AnalyzeSource(path, source)
}

// check is what psc check reports of the file at path, in source order. A file the chart refuses gives its refusal
// and nothing else.
func (c *chartChecker) check(path string, source []byte) ([]infer.Diagnostic, error) {
	res, err := c.analyze(path, source)
	var refused *infer.NodeRefusal
	switch {
	case errors.As(err, &refused):
		return []infer.Diagnostic{refusal(refused)}, nil
	case err != nil:
		return nil, err
	}
	diags := append(loaderDiagnostics(res.Loaded), res.Diagnostics...)
	slices.SortStableFunc(diags, func(a, b infer.Diagnostic) int { return cmp.Compare(a.StartByte, b.StartByte) })
	return diags, nil
}

// refusal is the diagnostic for a file the chart refuses. After an import that was not read it is a note, since what
// that import brings may be why (perigrin, 2026-12-24: "accepted with a note unless we know exactly why perl would
// reject something").
func refusal(r *infer.NodeRefusal) infer.Diagnostic {
	d := infer.Diagnostic{StartByte: uint32(r.Byte), EndByte: uint32(r.Byte + 1), Severity: infer.Error, Code: CodeSyntax,
		Message: "syntax error: perl's grammar allows nothing here that starts like this"}
	if len(r.Undeclared) > 0 {
		d.Message = fmt.Sprintf("syntax error: nothing declares `%s` before it is used here", r.Undeclared[0])
	}
	for _, u := range r.Loaded.Unread {
		if u.Pos <= r.Byte && u.Module != "" {
			d.Severity = infer.Info
			d.Message = fmt.Sprintf("psc cannot read the file past this point; %s was not read (%s) and may bring what is missing", u.Module, u.Reason)
		}
	}
	d.Message += "; nothing else in the file was checked"
	return d
}

// loaderDiagnostics are perl's compile errors at the file's imports, and a note for each import not read in full.
func loaderDiagnostics(l *load.Result) []infer.Diagnostic {
	var out []infer.Diagnostic
	failed := map[int]bool{}
	for _, e := range l.Errors {
		failed[e.Pos] = true
		out = append(out, infer.Diagnostic{StartByte: uint32(e.Pos - 1), EndByte: uint32(e.Pos), Severity: infer.Error,
			Code: CodeMissingModule, Message: e.Message})
	}
	type place struct {
		pos    int
		module string
	}
	noted := map[place]bool{}
	for _, u := range l.Unread {
		at := place{u.Pos, u.Module}
		if failed[u.Pos] || noted[at] {
			continue
		}
		noted[at] = true
		out = append(out, infer.Diagnostic{StartByte: uint32(max(u.Pos-1, 0)), EndByte: uint32(u.Pos), Severity: infer.Info,
			Code: CodeUnreadImport, Message: fmt.Sprintf("what %s brings here is not known in full: %s", u.Module, u.Reason)})
	}
	return out
}
