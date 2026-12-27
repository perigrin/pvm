// ABOUTME: A module's XS source names its C-implemented subs and their prototypes, read by xsubpp's rules.
// ABOUTME: The sample's shapes are taken from perl's own ext/ and dist/ modules.

package load

import "testing"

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
