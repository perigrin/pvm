// ABOUTME: Tests of a .tpm's `:hint(none)`: its module's source is not read for hints, a project's own module's is.
// ABOUTME: Holds each shipped statement to the module's source and to perl 5.42.0.

package load

import (
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/declarations"
	"tamarou.com/pvm/internal/perltest"
)

// TestTpmStatesNoHints: where a .tpm marks its import `:hint(none)`, perl's own module is not read for its hints, at a
// use, a use of no list, a no, or another module's import that calls it. One without the mark is read, and so is a
// project's own module of the name, and any where perl's library directories are not known.
func TestTpmStatesNoHints(t *testing.T) {
	says := modules(t, map[string]string{"Lite.pm": "package Lite;\nrequire feature;\nfeature->import('fc');\nsub import { feature->import('say') }\nsub unimport { feature->unimport('say') }\n1;\n",
		"Out.pm": "package Out;\nuse Lite ();\nsub import { Lite->import }\n1;\n"})
	load := func(mark, src string, inc INC) (*Result, int) {
		decl := func(name string) ([]byte, bool) {
			return []byte("package " + name + ";\nsub import" + mark + " (Str $class: List @args) Void;\nsub get :export;\n"), name == "Lite" || name == "Other"
		}
		s := newSession(inc, decl)
		s.cache = NewModuleCache()
		return s.load([]byte(src)), s.cache.sourced
	}
	perls := INC{Default: []string{says}, Known: true, Version: "5.042000"}
	for _, src := range []string{"use Lite;\n", "use Lite ();\n", "no Lite;\n", "use Out;\n"} {
		res, sourced := load(" :hint(none)", src, perls)
		if sourced != 0 || len(res.Hints) != 0 || len(hintGaps(res)) != 0 || res.Error != nil {
			t.Errorf("%q: %d sources read, hints %+v, unread %+v, error %v; want none", src, sourced, res.Hints, hintGaps(res), res.Error)
		}
		if res, sourced := load("", src, perls); sourced == 0 || len(res.Hints) == 0 {
			t.Errorf("%q with no :hint: %d sources read, hints %+v; want the source's", src, sourced, res.Hints)
		}
	}
	for name, inc := range map[string]INC{
		"a project's own":     {Include: []string{says}, Default: []string{t.TempDir()}, Known: true, Version: "5.042000"},
		"no perl to speak of": {PERL5LIB: []string{says}, Version: "5.042000"},
	} {
		if res, sourced := load(" :hint(none)", "use Lite;\n", inc); sourced == 0 || len(res.Hints) == 0 {
			t.Errorf("%s: %d sources read, hints %+v; want the source's", name, sourced, res.Hints)
		}
	}
	perls.Default = []string{modules(t, map[string]string{"lib.pm": "package lib;\n1;\n"})}
	if res, _ := load(" :hint(none)", "use lib '"+says+"';\nuse Lite;\n", perls); len(res.Hints) == 0 {
		t.Error("a project's own under use lib: no hints; want the source's")
	}
	// perl may find another where not all of @INC is known, so the source is read; where all is, it is not
	perls = INC{Include: []string{t.TempDir()}, Default: []string{says, perlLib}, Known: true, Version: "5.042000"}
	for edit, reads := range map[string]bool{
		"use lib $ENV{A} || 'own';":                   true,
		"use lib own() . '/lib';":                     true,
		"BEGIN { unshift @INC, $ENV{A} || 'own' }":    true,
		"BEGIN { @INC = grep { !/zz/ } 'own', @INC }": true,
		"BEGIN { unshift @INC, sub { return unless $_[1] eq 'Lite.pm'; open my $h, '<', 'own/Lite.pm'; $h } }": true,
		"":                                false,
		"use lib '" + t.TempDir() + "';":  false,
		"use lib 'lib', 't/lib';":         false,
		"BEGIN { unshift @INC, 't/lib' }": false,
	} {
		if res, sourced := load(" :hint(none)", edit+"\nuse Lite;\n", perls); (sourced > 0) != reads || (len(res.Hints)+len(hintGaps(res)) > 0) != reads {
			t.Errorf("%s: %d sources read, hints %+v, gaps %q; want the source read: %v", edit, sourced, res.Hints, hintGaps(res), reads)
		}
	}
	// autouse in a module names it before the project's directory is on @INC, and loads nothing
	names := modules(t, map[string]string{"autouse.pm": "package autouse;\n1;\n", "Names.pm": "package Names;\nuse Other ();\nuse autouse 'Lite' => qw(get($));\n1;\n"})
	perls = INC{Include: []string{names}, Default: []string{perlLib}, Known: true, Version: "5.042000"}
	if res, _ := load(" :hint(none)", "use Names ();\nuse lib '"+says+"';\nuse Lite;\n", perls); len(res.Hints) == 0 {
		t.Error("a project's own, named before it is on @INC: no hints; want the source's")
	}
}

// noHints are the shipped modules marked `:hint(none)`: the module whose sub import theirs is, and a use list that
// import does something with.
var noHints = map[string]struct{ from, list string }{
	"Getopt::Long":             {"Getopt::Long", "qw(:config bundling)"},
	"IO::Socket::IP":           {"IO::Socket::IP", "-register"},
	"Locale::Maketext::Simple": {"Locale::Maketext::Simple", "Style => 'gettext', Export => 'l'"},
	"Test::More":               {"Test::Builder::Module", "tests => 1, import => ['ok']"},
}

// hintState prints the hints a file compiles under, less HINT_BLOCK_SCOPE, which any block sets.
const hintState = `BEGIN { print join("|", "hints", $^H & ~0x100, (map "$_=$^H{$_}", sort keys %^H), defined ${^WARNING_BITS} ? unpack("H*", ${^WARNING_BITS}) : ""), "\n" } `

// TestTpmHintsMatchSource: no shipped `:hint(none)` is contradicted by its module on perl 5.42.0: the source makes no
// hint call the loader reads, and perl has the same hints before and after a use, a use of no list, a no and a use with
// a list.
func TestTpmHintsMatchSource(t *testing.T) {
	shipped, err := tpm.ShippedFacts()
	if err != nil {
		t.Fatal(err)
	}
	var marked []string
	for _, s := range shipped {
		f, err := s.Facts()
		if err != nil {
			t.Fatal(err)
		}
		for name, p := range f.Packages {
			if p.SetsNoHint {
				marked = append(marked, name)
			}
		}
	}
	for name := range noHints {
		if !slices.Contains(marked, name) {
			t.Errorf("%s is held here and its .tpm has no :hint(none)", name)
		}
	}
	p := perltest.Perl542(t)
	inc := INC{Default: []string{p.Archlib, p.Privlib}, Known: true, Version: "5.042000"}
	same := func(use string) bool {
		out, err := p.Command("-c", "-e", hintState+use+"; "+hintState).Output()
		if err != nil {
			t.Fatalf("%s: %v: %s", use, err, out)
		}
		var states []string
		for line := range strings.Lines(string(out)) {
			if strings.HasPrefix(line, "hints|") {
				states = append(states, line)
			}
		}
		if len(states) != 2 {
			t.Fatalf("%s: perl prints %q, want the hints twice", use, out)
		}
		return states[0] == states[1]
	}
	for _, use := range []string{"use strict", "use warnings", "use feature 'say'", "use utf8"} {
		if same(use) {
			t.Errorf("%s leaves the hints alone, so the comparison sees nothing", use)
		}
	}
	for _, name := range marked {
		held, ok := noHints[name]
		if !ok {
			t.Errorf("%s has :hint(none), and noHints says nothing of its import", name)
			continue
		}
		for _, use := range []string{"use " + name, "use " + name + " ()", "no " + name, "use " + name + " " + held.list} {
			if !same(use) {
				t.Errorf("%s changes the hints on perl 5.42.0", use)
			}
		}
		cache := NewModuleCache()
		if cache.LoadINC([]byte("use "+name+";\n"), inc); cache.sourced != 0 {
			t.Errorf("use %s reads %d sources for hints; want none", name, cache.sourced)
		}
		for _, module := range slices.Compact([]string{name, held.from}) {
			s := newSession(inc, declarations.DeclarationFile)
			got := s.sourceHints(module)
			if module == held.from && got.why != "" {
				t.Errorf("%s: its import is not read: %s", module, got.why)
			}
			for _, tg := range []tags{got.tags, got.untags, got.loadTags} {
				if hs, _ := s.hintsOf(module, tg, nil, true, nil); len(hs) > 0 {
					t.Errorf("%s's source sets %+v, and %s.tpm says :hint(none)", module, hs, name)
				}
			}
		}
	}
}
