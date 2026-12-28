// ABOUTME: Parse, the consumer's entry to a parse: a source under a scope the caller gives, read as an SPPF.
// ABOUTME: It wraps the committed grammar, the embedded tables and forest.Parse, so no consumer imports them.

package cst

import (
	"sync"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

// committedGrammar is the committed grammar, perly.y's, that the embedded tables are built from, loaded once.
var committedGrammar = sync.OnceValues(func() (*grammar.Grammar, error) {
	g, _, err := grammar.Committed()
	return g, err
})

// Parse parses src under scope with the committed grammar's embedded tables and is the SPPF over its forest; where the
// chart refuses src it is nil and the refusal. The error is the embedded grammar or tables failing to load, never src.
// Parse never loads a module: the caller passes the scope, typically load.Load(src).Scope(), and what the loader could
// not read (its result's Unread) and resolve's loader gaps are given only where the caller went through the loader. A
// zero scope parses src as if nothing were imported.
func Parse(src []byte, scope forest.Scope) (*SPPF, forest.Refusal, error) {
	return ParseFrom(nil, src, scope, nil)
}

// ParseFrom is Parse for a caller that may have f, the forest forest.Parse gives src under scope (load's Resolved); a nil
// f has src parsed. The parse ends with the error stop gives as soon as it gives one; a nil stop never does. stop is asked
// from the parse's own goroutine, every few hundred steps of it.
func ParseFrom(f *forest.Forest, src []byte, scope forest.Scope, stop func() error) (_ *SPPF, ref forest.Refusal, err error) {
	tab, err := recognize.Embedded()
	if err != nil {
		return nil, forest.Refusal{}, err
	}
	g, err := committedGrammar()
	if err != nil {
		return nil, forest.Refusal{}, err
	}
	if f == nil {
		st := lex.NewStop(stop)
		defer st.Caught(&err)
		if f, ref = forest.ParseWith(tab, recognize.New(tab, recognize.Options{Stop: st}), src, scope); f == nil {
			return nil, ref, nil
		}
	}
	return NewSPPF(g, tab, f), forest.Refusal{}, nil
}
