// ABOUTME: Tests which names a use constant declares, and that one it computes is a gap at the use.
// ABOUTME: Each literal row's names are those perl 5.42.0's constant.pm defines.

package load

import (
	"slices"
	"testing"
)

// TestComputedConstantNameIsAGap: a use constant declares each name that is a literal, and where one is computed it
// leaves one gap at the use that says a name may be missing. On perl 5.42.0, `my $n; BEGIN { $n = "FOO" } use constant
// $n => 1; print FOO (undef);` is "Too many arguments for main::FOO".
func TestComputedConstantNameIsAGap(t *testing.T) {
	for src, want := range map[string]struct {
		names []string
		gap   bool
	}{
		"use constant;":             {nil, false},
		"use constant ();":          {nil, false},
		"use constant 1.03;":        {nil, false},
		"use constant {};":          {nil, false},
		"use constant A => 1;":      {[]string{"A"}, false},
		"use constant 'A', $x;":     {[]string{"A"}, false},
		"use constant +A => f();":   {[]string{"A"}, false},
		"use constant ('A', 1, 2);": {[]string{"A"}, false},
		"use constant qw(A 1 2);":   {[]string{"A"}, false},
		"use constant { A => 1, 'B' => $x, \"C\" => [1, 2] };": {[]string{"A", "B", "C"}, false},
		"use constant { qw(A 1 B 2) };":                        {[]string{"A", "B"}, false},
		"no constant $n => 1;":                                 {nil, false},
		"no constant A => 1;":                                  {nil, false},
		"use constant $n => 1;":                                {nil, true},
		"use constant \"A$n\" => 1;":                           {nil, true},
		"use constant 'A' . $n => 1;":                          {nil, true},
		"use constant f() => 1;":                               {nil, true},
		"use constant \"\\x46OO\" => 1;":                       {nil, true}, // FOO
		"sub ff {'A'} use constant ff, 1;":                     {nil, true}, // A
		"sub ff {'A'} use constant (ff) => 1;":                 {nil, true}, // A
		"sub ff {'A'} use constant ff => 1;":                   {[]string{"ff"}, false},
		"use constant \"A@l\" => 1;":                           {nil, true}, // A
		"sub gg {(B => 2)} use constant { gg, B => 'C' };":     {nil, true}, // B
		"use constant { \"\\x46\" => 1, B => 'C' };":           {[]string{"B"}, true},
		"use constant @l;":                                     {nil, true},
		"use constant (@l, 1);":                                {nil, true},
		"use constant $h;":                                     {nil, true},
		"use constant { %h };":                                 {nil, true},
		"use constant { A => 1, $n => 2, B => 3 };":            {[]string{"A", "B"}, true},
		"use constant { \"A$n\" => 1, B => 'C' };":             {[]string{"B"}, true},
		// on perl 5.42.0, $f->() giving (A => 1), these define A, B and D
		"our $f; BEGIN { $f = sub { (A => 1) } } use constant { $f->(), B => 'C', D => 'E' };": {nil, true},
		"use constant { $x ? (A => 1) : (), B => 'C' };":                                       {nil, true},
		"use constant { $o->all, B => 'C' };":                                                  {nil, true},
		"use constant { $h->%*, B => 'C' };":                                                   {nil, true},
		"use constant { $n => 1, B => 'C' };":                                                  {[]string{"B"}, true},
		"use constant { $h->{q}[0] => 1, B => 'C' };":                                          {[]string{"B"}, true},
		"use constant { $a[0] => 1, B => 'C' };":                                               {[]string{"B"}, true},
		"our %h; use constant { %h ? 'A' : 'Q', 'V', B => 'C' };":                              {nil, true}, // Q and B
		"use constant { %h{'A'}, B => 'C' };":                                                  {nil, true},
		"use constant { %$h, A => 'B' };":                                                      {[]string{"A"}, true},
		"use constant { %h, A => 'B' };":                                                       {[]string{"A"}, true},
		"sub gg {(B => 2)} use constant { A => 1, gg };":                                       {[]string{"A"}, true}, // A and B
		"sub gg {(B => 2)} use constant { gg, C => 1 };":                                       {nil, true},           // B and C
		"use constant { A => 1, map { $_ => 1 } 'B', 'C' };":                                   {[]string{"A"}, true},
		"use constant A => 1; BEGIN { constant->import($n, 1) }":                               {[]string{"A"}, true},
	} {
		res := Load([]byte(src))
		var names []string
		for _, d := range res.Decls {
			if d.Module == "constant" {
				names = append(names, d.Name)
			}
		}
		gaps := 0
		for _, u := range res.Unread {
			if u.Module == "constant" && u.Name == "" {
				gaps++
			}
		}
		if !slices.Equal(names, want.names) || gaps != map[bool]int{true: 1}[want.gap] {
			t.Errorf("%s: declares %q with %d gaps (%+v), want %q and gap %v", src, names, gaps, res.Unread, want.names, want.gap)
		}
	}

	// a qualified name is defined in its own package, as `defined &Z::A` shows on perl 5.42.0
	for src, want := range map[string]string{
		"use constant 'Z::A' => 1;":              "Z::A",
		"use constant { Z::A => 1 };":            "Z::A",
		"use constant \"Z'A\" => 1;":             "Z::A",
		"package Z; use constant '::A' => 1;":    "main::A",
		"package Z; use constant 'Y::A' => 1;":   "Y::A",
		"package Z; use constant { 'Z::A', 1 };": "Z::A",
	} {
		res := Load([]byte(src))
		if !slices.ContainsFunc(res.Defined, func(d Decl) bool { return d.Name == want && d.PrototypeKnown && d.Prototype == "()" }) {
			t.Errorf("%s: defines %+v, want %s with the empty prototype", src, res.Defined, want)
		}
	}

	// a loaded module's reaches the use that loads it, as the other gaps in what it defines do
	const export = "use Exporter 'import';\n"
	dir := modules(t, map[string]string{
		"C.pm": "package C;\n" + export + "our @EXPORT = qw(FOO);\nmy $n; BEGIN { $n = 'FOO' }\nuse constant $n => 1;\n1;\n",
		"E.pm": "package E;\n" + export + "our @EXPORT = qw(f);\nsub f ($) {1}\n1;\n",
		"K.pm": "package K;\n" + export + "our @EXPORT = qw(f);\nuse constant;\nBEGIN { require E; E->import; constant->import('K::f', 1) }\n1;\n",
	})
	res := LoadINC([]byte("use C;"), INC{Include: []string{dir}})
	if !slices.ContainsFunc(res.Unread, func(u Unread) bool { return u.Module == "C" && u.Name == "" }) {
		t.Errorf("use C, C.pm computing a constant's name: unread %+v, want a gap at C", res.Unread)
	}
	// and the name it exports, which that constant may define, has an unknown prototype
	if !slices.ContainsFunc(res.Unread, func(u Unread) bool {
		return u.Name == "FOO" && u.Reason == "C exports FOO, which nothing read of it defines"
	}) || slices.ContainsFunc(decls(res, "FOO"), func(d Decl) bool { return d.PrototypeKnown }) {
		t.Errorf("use C, C.pm exporting FOO: FOO %+v, unread %+v; want its prototype not known", decls(res, "FOO"), res.Unread)
	}

	// a qualified constant replaces the sub of its name an import before it gave the package, as on perl 5.42.0
	wantProto(t, LoadINC([]byte("use K;"), INC{Include: []string{dir}}), "f", "()")
}
