// ABOUTME: A module's XS source names its C-implemented subs and their prototypes, read by xsubpp's rules.
// ABOUTME: The sample's shapes are taken from perl's own ext/ and dist/ modules.

package load

import (
	"slices"
	"testing"
)

// sampleXS covers what xsubpp reads: the C preamble before the first MODULE
// line, PREFIX stripping, PROTOTYPES toggling, a PROTOTYPE line that
// overrides, defaults after a `;`, and `...` as `;@`. Shapes taken from
// ext/mro/mro.xs, ext/Devel-Peek/Peek.xs and dist/Time-HiRes/HiRes.xs.
const sampleXS = `#include "EXTERN.h"
static int helper(int x) { return x; }

MODULE = Foo::Bar		PACKAGE = Foo::Bar

void
quiet(sv)
    SV * sv

PROTOTYPES: ENABLE

NV
nap(useconds)
    NV useconds
    CODE:
        RETVAL = 0;
    OUTPUT:
        RETVAL

void
dump_it(sv,lim=4)
SV *	sv
I32	lim
PPCODE:
{
    helper(1);
}

void
many(a, ...)
    SV * a

void
fixed(a, b)
    PROTOTYPE: \%;$

MODULE = Foo::Bar		PACKAGE = Foo::Other		PREFIX = fo_

void
fo_isarev(...)
  PROTOTYPE: $

void
fo_gen()
  PROTOTYPE:
`

// TestXSSubs: measured against xsubpp (ExtUtils::ParseXS, Node.pm's
// proto_string): prototypes are off unless PROTOTYPES: ENABLE, each argument
// is `$`, a `;` goes before the first defaulted one and `...` adds `;@`, and
// a PROTOTYPE line wins. A sub with prototypes off has none -- a list
// operator, as `quiet` is here.
func TestXSSubs(t *testing.T) {
	want := map[string]string{
		"Foo::Bar::quiet":    "",
		"Foo::Bar::nap":      "($)",
		"Foo::Bar::dump_it":  "($;$)",
		"Foo::Bar::many":     "($;@)",
		"Foo::Bar::fixed":    `(\%;$)`,
		"Foo::Other::isarev": "($)",
		"Foo::Other::gen":    "()",
	}
	got := xsSubs([]byte(sampleXS))
	for name, proto := range want {
		if p, ok := got[name]; !ok || p != proto {
			t.Errorf("%s: got %q (found %v), want %q", name, p, ok, proto)
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d subs %v, want %d", len(got), got, len(want))
	}
}

// TestUnreadXSExportHasNoKnownPrototype: a module that loads C whose .xs is not found gives its exports by name, with no
// known prototype: List::Util's first is &@, and read as a list operator `first { ... } @a` would be a syntax error.
func TestUnreadXSExportHasNoKnownPrototype(t *testing.T) {
	dir := modules(t, map[string]string{
		"Fast/Util.pm": "package Fast::Util;\nrequire XSLoader;\nXSLoader::load('Fast::Util');\nour @EXPORT_OK = qw(quick slow);\n1;\n",
		"Foo/C.pm":     "package Foo::C;\nuse Exporter 'import';\nour @EXPORT = qw(first);\nrequire XSLoader;\nXSLoader::load();\n1;\n",
	})
	for src, name := range map[string]string{"use Fast::Util qw(quick);\n": "quick", "use Foo::C;": "first"} {
		if d := only(t, Load([]byte(src), dir), name); d.PrototypeKnown {
			t.Errorf("%q: %s's prototype %q is known", src, name, d.Prototype)
		}
	}
}

// TestDeclaredXSModuleKnowsUndeclaredSub: a sub of a declared module's .xs that its declaration file leaves out is
// known, with the prototype the .xs gives it and no signature. perl 5.42.0 has no prototype for g, built from this .xs.
func TestDeclaredXSModuleKnowsUndeclaredSub(t *testing.T) {
	declareModule(t, "My::Xs", "package My::Xs;\nsub f :export_ok (Any $x) Str;\n")
	dir := modules(t, map[string]string{"My/Xs.xs": "MODULE = My::Xs\t\tPACKAGE = My::Xs\n\nint\ng(a)\n\tint a\n"})
	res := Load([]byte("use My::Xs (); My::Xs::g(1);\n"), dir)
	i := slices.IndexFunc(res.Defined, func(d Decl) bool { return d.Name == "My::Xs::g" })
	if i < 0 || !res.Defined[i].PrototypeKnown || res.Defined[i].Prototype != "" {
		t.Errorf("defined %+v, want My::Xs::g with no prototype", res.Defined)
	}
	facts, reason, ok := ModuleFacts("My::Xs", inDir(dir))
	if !ok || len(facts.Signatures["f"]) == 0 || len(facts.Signatures["g"]) > 0 {
		t.Errorf("read %v (%s), %+v; want f's signature alone", ok, reason, facts)
	}
}
