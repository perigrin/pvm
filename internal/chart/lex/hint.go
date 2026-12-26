// ABOUTME: A feature call a module's import or a BEGIN block makes, or packages it makes, as Map applies them.
// ABOUTME: It reads names as featuresAfter reads a use or no feature statement's, from the same tables.

package lex

import "strings"

// Hint is feature->import(Features...) (On) or feature->unimport(Features...) in force from byte Pos, or, with none of
// either (On), Stashes: the packages perl has from there on, which a typed my may name; or Replaced: the names in full
// of the subs perl has from there on in place of a builtin, in its package or, in CORE::GLOBAL, in all, or of one the
// file declares. A builtin's in its package gives way to one in CORE::GLOBAL where On is false.
type Hint struct {
	On       bool
	Features []string
	Pos      int
	Stashes  []string

	Replaced []string
}

// AnyStash among a Hint's Stashes says something not read may have made any package.
const AnyStash = "*"

// Call is f after feature->import(names...) (on) or feature->unimport(names...), as a use or no feature statement
// naming them sets them (featuresAfter): each named feature, or each of a bundle's (:all, :5.36), turned on or
// off, and an unimport naming none returning to the default bundle, utf8 untouched. A name feature.pm does not know
// changes nothing.
func (f Features) Call(on bool, names []string) Features {
	if !on && len(names) == 0 {
		return utf8Of(f, Features{On: defaultBundle})
	}
	for _, n := range names {
		f = f.named(on, n)
	}
	return f
}

// named is f with feature or bundle name n (:5.36, :all) turned on or off, as one name of a use or
// no feature statement (featuresAfter) or of a feature call (Call) sets it; a name feature.pm does not know changes
// nothing.
func (f Features) named(on bool, n string) Features {
	set := featureNames[n]
	if strings.HasPrefix(n, ":5.") {
		set = bundle(version("v" + n[1:]))
	}
	if on {
		f.On |= set
	} else {
		f.On &^= set
	}
	return f
}
