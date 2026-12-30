// ABOUTME: The analysis that psc asks: internal/infer, for each build without the tag flow.
// ABOUTME: analysis_flow.go has the same names over internal/flow; the rest of psc knows neither.

//go:build !flow

package psc

import (
	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/types"
)

type (
	// Options is what the user asks the analysis to warn of.
	Options = infer.Options
	// analysis is what is found of one file, and analyzer what finds it, for the files with one @INC.
	analysis = infer.NodeFileAnalysis
	analyzer = infer.NodeProjectIndex
	// Symbol is a name that a file declares.
	Symbol     = infer.Symbol
	symbolKind = infer.SymbolKind
	// Type is the type at a place of a file, and noType what stands for none.
	Type = types.Type
)

const (
	symVariable   = infer.SymVariable
	symSubroutine = infer.SymSubroutine
	symPackage    = infer.SymPackage
	noType        = types.Unknown
)

func newAnalyzer(inc load.INC) *analyzer { return infer.NewNodeProjectIndex(inc) }

// parseTree is a's parse as one tree.
func parseTree(a *analysis) (*cst.CST, error) { return a.CST(a.SPPF) }

// settled is the reading that n, a node of several, is settled on.
func settled(a *analysis, n cst.SPPFNode) (int, bool) {
	r, ok := a.Settled[n.ID()]
	return r, ok
}

// neverReturns is whether n is a call that never comes back, and writesLoopVar whether the foreach loop n may write its
// variable.
func neverReturns(a *analysis, n cst.SPPFNode) bool  { return a.NoReturn[n.ID()] }
func writesLoopVar(a *analysis, n cst.SPPFNode) bool { return a.LoopVarWritten[n.ID()] }
