// ABOUTME: Gives package forest's own tests the loader's Scope and Parse, which only package forest_test can import.
// ABOUTME: So those tests resolve a source under the scope the product resolves it under.

package forest_test

import (
	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
)

func init() {
	forest.LoadScope = func(src []byte, cwd string, dirs ...string) forest.Scope {
		return load.LoadINC(src, load.INC{Include: dirs, Cwd: cwd}).Scope()
	}
	forest.LoadParse = func(tab *grammar.Tables, src []byte, dirs ...string) (*forest.Forest, forest.Refusal) {
		return load.Load(src, dirs...).Parse(tab, src)
	}
}
