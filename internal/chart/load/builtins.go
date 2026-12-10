// ABOUTME: use builtin, its version bundles and use VERSION from 5.39: builtin:: functions imported lexically.
// ABOUTME: The prototypes are the chart's copy of RD's interpreterSubs entries, held equal to them until RD goes.

package load

import (
	"strconv"
	"strings"
)

// builtins are builtin.c's functions by name, with RD's prototypes for them (interpreterSubs in
// internal/parse/shape.go): a copy, until M6 deletes RD with it (perigrin: "Chart copy until RD goes (Recommended)").
// TestLoaderBuiltinsMatchRD, in internal/parse, holds it equal to RD's builtin:: entries.
var builtins = map[string]string{
	"true": "()", "false": "()",
	"inf": "()", "nan": "()",
	"is_bool": "($)", "weaken": "($)",
	"unweaken": "($)", "is_weak": "($)",
	"blessed": "($)", "refaddr": "($)",
	"reftype": "($)", "ceil": "($)",
	"floor": "($)", "is_tainted": "($)",
	"trim": "($)", "stringify": "($)",
	"created_as_string": "($)", "created_as_number": "($)",
	"load_module":      "($)",
	"indexed":          "(@)",
	"export_lexically": "",
}

// Builtins is a copy of the loader's builtin:: table, each function by its qualified name, for the equality test
// against RD's.
func Builtins() map[string]string {
	out := map[string]string{}
	for name, proto := range builtins {
		out["builtin::"+name] = proto
	}
	return out
}

// builtinBundle is what a version bundle imports, RD's: every builtin builtin.c does not mark NO_BUNDLE. Measured on
// 5.42.0, ':5.39' through ':5.42' and `use v5.39` and later import the same 13.
var builtinBundle = []string{"true", "false", "weaken", "unweaken", "is_weak",
	"blessed", "refaddr", "reftype", "ceil", "floor", "is_tainted", "trim", "indexed"}

// BuiltinBundle is a copy of the bundle's names, for the equality test against RD's.
func BuiltinBundle() []string { return append([]string(nil), builtinBundle...) }

func (s *session) builtinBundle(sc *fileScope, u use) {
	for _, name := range builtinBundle {
		s.builtin(sc, u, name)
	}
}

// builtin imports one builtin:: function lexically; a name builtin.c does not define imports nothing.
func (s *session) builtin(sc *fileScope, u use, name string) {
	proto, ok := builtins[name]
	if !ok {
		return
	}
	sc.decls = append(sc.decls, Decl{Name: name, Prototype: proto, PrototypeKnown: true, Lexical: true,
		Module: "builtin", Pos: u.end, Package: u.pkg})
}

// isBuiltinBundle is RD's: ':5.N' with N from 39, written without leading zeros.
func isBuiltinBundle(name string) bool {
	minor, ok := strings.CutPrefix(name, ":5.")
	n, err := strconv.Atoi(minor)
	return ok && err == nil && n >= 39 && strconv.Itoa(n) == minor
}

// perlVersion is RD's reading of a `use VERSION` argument: `v5.16`, `5.16.0` or the decimal `5.016`.
func perlVersion(text string) (major, minor int, ok bool) {
	text, dotted := strings.CutPrefix(text, "v")
	parts := strings.Split(text, ".")
	if len(parts) < 2 {
		return 0, 0, false
	}
	var err error
	if major, err = strconv.Atoi(parts[0]); err != nil {
		return 0, 0, false
	}
	frac := parts[1]
	if len(parts) == 2 && !dotted {
		for len(frac) < 3 {
			frac += "0"
		}
		frac = frac[:3]
	}
	if minor, err = strconv.Atoi(frac); err != nil {
		return 0, 0, false
	}
	return major, minor, true
}
