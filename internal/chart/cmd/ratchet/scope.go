// ABOUTME: The ratchet's one scope builder: the chart's own scope from its loader, for the verdicts and the oracle alike.
// ABOUTME: Also the load the ratchet counts, which stops at a compile error in an import.

package main

import (
	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/load"
)

// loadCounted is the load of src the ratchet counts: of a file with a compile error at an import, which perl refuses,
// the error alone, so that its verdict is the parse under an empty scope whatever the loader reads past the error.
func loadCounted(src []byte, inc load.INC) *load.Result {
	res := load.LoadINC(src, inc)
	if res.Error != nil {
		return &load.Result{Loaded: res.Loaded, File: res.File, Error: res.Error, Errors: res.Errors}
	}
	return res
}

// chartScope is the chart's own scope for src (M1a §5.5, K10): the loader over it, on the invocation's @INC inc, each declaration and library operator from its position, in its package, as load gives them,
// and each module the load refused as "module\treason". chartInputs and the oracle's chart subject both read it; a var
// so a test can see that.
var chartScope = func(src []byte, inc load.INC) (forest.Scope, []string) {
	res := loadCounted(src, inc)
	sc := res.Scope()
	var refused []string
	for _, r := range res.Refused {
		refused = append(refused, r.Module+"\t"+r.Reason)
	}
	return sc, refused
}
