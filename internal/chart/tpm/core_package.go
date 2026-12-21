// ABOUTME: CORE, CORE.tpm's package read once with the committed grammar: perl's builtins and operators, typed.
// ABOUTME: The one table a consumer types a builtin call or an operator from; nothing keeps a second beside it.

package tpm

import (
	"errors"
	"fmt"
	"sync"

	"tamarou.com/pvm/internal/parse"
)

// CORE is the package CORE that CORE.tpm, as embedded at build, declares: each builtin's typed signatures by name in
// Signatures, and each operator in Operators. It is read once per process, with the committed grammar, and a CORE.tpm
// that grammar reads with an error is that error.
var CORE = sync.OnceValues(func() (*Package, error) {
	src, ok := parse.DeclarationFile("CORE")
	if !ok {
		return nil, errors.New("CORE.tpm is not embedded")
	}
	f, err := ReadFacts(src)
	if err == nil && len(f.Errors) > 0 {
		err = errors.Join(f.Errors...)
	}
	if err != nil {
		return nil, fmt.Errorf("CORE.tpm: %w", err)
	}
	if f.Packages["CORE"] == nil {
		return nil, errors.New("CORE.tpm declares no package CORE")
	}
	return f.Packages["CORE"], nil
})
