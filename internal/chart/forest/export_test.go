// ABOUTME: What the tests of package forest_test reach inside forest.
// ABOUTME: The switch that has the fix-up guess no reading, to compare what it gives with and without.

package forest

import "tamarou.com/pvm/internal/chart/grammar"

// SetUnguessed sets unguessed.
func SetUnguessed(on bool) { unguessed = on }

// LoadScope is the loader's Scope of src, dirs its -I and cwd its working directory, and LoadParse the loader's Parse of
// it, which reads src again with what an import it could not read may have brought. load_scope_test.go sets both from
// package forest_test, since this package's own tests cannot import load, which imports it.
var (
	LoadScope func(src []byte, cwd string, dirs ...string) Scope
	LoadParse func(tab *grammar.Tables, src []byte, dirs ...string) (*Forest, Refusal)
)
