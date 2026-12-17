// ABOUTME: A feature call a module's import makes, applied to the features in force: resolve's settling of a maybe.
// ABOUTME: It reads names as featuresAfter reads a use or no feature statement's, from the same tables.

package lex

// Call is f after feature->import(names...) (on) or feature->unimport(names...), as a use or no feature statement
// naming them sets them (featuresAfter): each named feature, or each of a bundle's (:all, :5.36), turned on or off and
// no longer maybe, and an unimport naming none returning to the default bundle, utf8 untouched. A name feature.pm does
// not know changes nothing.
func (f Features) Call(on bool, names []string) Features {
	if !on && len(names) == 0 {
		return utf8Of(f, Features{On: defaultBundle})
	}
	for _, n := range names {
		set := featureNames[n]
		if len(n) > 3 && n[:3] == ":5." {
			set = bundle(version("v" + n[1:]))
		}
		if on {
			f.On |= set
		} else {
			f.On &^= set
		}
		f.Maybe &^= set
	}
	return f
}
