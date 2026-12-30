// ABOUTME: The analysis that psc asks in a build with the tag flow: internal/flow, to hold it to internal/infer.
// ABOUTME: `go build -tags flow -o DIR/psc ./cmd/psc` makes that psc, and cmd/compare runs the two over the same files.

//go:build flow

package psc

import (
	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/flow"
)

// Options is what the user asks the analysis to warn of. Strict asks for nothing here: the option goes at the switch.
type Options struct {
	Strict, WarnLossyCoercion, WarnPossibleUndef, WarnPossibleMismatch bool
}

type (
	analysis = flow.Analysis
	// Symbol is a name that a file declares.
	Symbol     = flow.Symbol
	symbolKind = flow.SymbolKind
	// Type is the type at a place of a file, as it is written, and noType what stands for none.
	Type = string
)

const (
	symVariable   = flow.SymVariable
	symSubroutine = flow.SymSubroutine
	symPackage    = flow.SymPackage
	noType        = ""
)

// analyzer finds what there is to say of files with one @INC.
type analyzer struct {
	Options Options
	Cache   *load.ModuleCache
	Stop    func() error
	inc     load.INC
}

func newAnalyzer(inc load.INC) *analyzer { return &analyzer{inc: inc} }

func (z *analyzer) AnalyzeSource(path string, src []byte) (*analysis, error) {
	return z.AnalyzeBlanked(path, src, nil, nil)
}

// AnalyzeBlanked is AnalyzeSource where some of the file's text is blanked in src, which held the names untrusted and the
// imports unread.
func (z *analyzer) AnalyzeBlanked(path string, src []byte, untrusted map[string]bool, unread []load.Unread) (*analysis, error) {
	return flow.Options{
		WarnLossyCoercion: z.Options.WarnLossyCoercion, WarnPossibleUndef: z.Options.WarnPossibleUndef,
		WarnPossibleMismatch: z.Options.WarnPossibleMismatch, Untrusted: untrusted, Unread: unread, Stop: z.Stop,
	}.Analyze(path, src, z.Cache, z.inc)
}

func parseTree(a *analysis) (*cst.CST, error)         { return a.CST() }
func settled(a *analysis, n cst.SPPFNode) (int, bool) { return a.Settled(n) }
func neverReturns(a *analysis, n cst.SPPFNode) bool   { return a.NeverReturns(n) }
func writesLoopVar(a *analysis, n cst.SPPFNode) bool  { return a.WritesLoopVar(n) }
