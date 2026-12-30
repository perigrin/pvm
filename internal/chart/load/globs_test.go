// ABOUTME: The globs that a load says its modules assign to, by whichever statement and module.
// ABOUTME: A load with a cache, and one after it, say the same.

package load

import (
	"slices"
	"testing"
)

func TestLoadedGlobs(t *testing.T) {
	dir := t.TempDir()
	inc := applyStep(t, dir, map[string]string{
		"Top.pm":    "package Top;\n*CORE::GLOBAL::exit = sub { 1 };\n1;\n",
		"Within.pm": "package Within;\nuse Top;\nsub import { over() }\nsub over { *CORE::GLOBAL::hex = \\&_hex; *Within::x = sub { 1 } }\n1;\n",
		"Not.pm":    "package Not;\nsub f { *{\"CORE::GLOBAL::$_[0]\"} = sub { 1 } }\n1;\n",
	}, known(dir, perlLib))
	cache := NewModuleCache()
	for src, want := range map[string][]string{
		"use Top;":            {"CORE::GLOBAL::exit"},
		"use Within;":         {"CORE::GLOBAL::exit", "CORE::GLOBAL::hex", "Within::x"},
		"use Within; no Top;": {"CORE::GLOBAL::exit", "CORE::GLOBAL::hex", "Within::x"},
		"use Not;":            nil,
		"use Carp;":           nil,
		"*x = sub { 1 };":     nil,
	} {
		for what, r := range map[string]*Result{"uncached": LoadINC([]byte(src), inc), "cached": cache.LoadINC([]byte(src), inc), "held": cache.LoadINC([]byte(src), inc)} {
			got := slices.Clone(r.Globs)
			if slices.Sort(got); !slices.Equal(got, want) {
				t.Errorf("%s, %s: %q, want %q", src, what, got, want)
			}
		}
	}
}
