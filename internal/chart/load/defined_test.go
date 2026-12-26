// ABOUTME: The loader's record of every sub a module defines, in any package, and of each export's prototype.
// ABOUTME: Each case is perl 5.42.0's, quoted from B::Deparse where a qualified name reads as a call or a class.

package load

import "testing"

// definedAs is res's definitions of a qualified name.
func definedAs(res *Result, name string) []Decl {
	var out []Decl
	for _, d := range res.Defined {
		if d.Name == name {
			out = append(out, d)
		}
	}
	return out
}

// wantDefined checks res defines each name once, with the prototype given ("?" for unknown), from byte pos.
func wantDefined(t *testing.T, res *Result, pos int, protos map[string]string) {
	t.Helper()
	for name, proto := range protos {
		ds := definedAs(res, name)
		if len(ds) != 1 {
			t.Errorf("%s: defined %d times %+v, want once; all: %+v", name, len(ds), ds, res.Defined)
			continue
		}
		d := ds[0]
		known := proto != "?"
		if d.PrototypeKnown != known || known && d.Prototype != proto {
			t.Errorf("%s: prototype %q known %v, want %q", name, d.Prototype, d.PrototypeKnown, proto)
		}
		if d.Pos != pos {
			t.Errorf("%s: from byte %d, want the use's end %d", name, d.Pos, pos)
		}
	}
}

// TestLoaderRecordsEverySubAnyPackage: a module defining `sub Foo::Bar` and `package Baz; sub qux` records both by
// qualified name, beside its own package's, from the end of the use. perl 5.42.0 reads a qualified name as a call once
// such a sub exists: `perl -I. -MO=Deparse -e 'Foo::Bar->new; Baz::qux->new; use M; Foo::Bar->new; Baz::qux->new;'`
// prints `'Foo::Bar'->new; 'Baz::qux'->new;` before the use and `Foo::Bar()->new; Baz::qux()->new;` after it.
func TestLoaderRecordsEverySubAnyPackage(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": "package M;\nsub own { 1 }\nsub Foo::Bar { 1 }\npackage Baz;\nsub qux ($) { 1 }\n1;\n"})
	src := "Foo::Bar->new;\nuse M;\nFoo::Bar->new;\n"
	res := Load([]byte(src), dir)
	wantDefined(t, res, endOf(t, src, "use M;"), map[string]string{"M::own": "", "Foo::Bar": "", "Baz::qux": "($)"})
	if len(res.Defined) != 3 || len(res.Decls) != 0 || len(res.Unread) != 0 {
		t.Errorf("defined %+v, declared %+v, unread %+v; want the three definitions alone", res.Defined, res.Decls, res.Unread)
	}
	if d := definedAs(res, "Baz::qux"); len(d) == 1 && d[0].Package != "main" {
		t.Errorf("Baz::qux in package %q, want the package in force at the use, main", d[0].Package)
	}
}

// TestLoaderRecordsGlobAssignedSubs: a literal glob assignment of a sub at the module's top level runs when it loads,
// so it defines the sub, with the prototype of the sub assigned: `sub {...}` none, `\&g` and `*g` g's. On perl
// 5.42.0, `Glob::one->new` deparses to `Glob::one()->new` after `use M`. A `sub ($) {...}` assigned carries its
// prototype, as perl 5.42.0's `use G; $y = Glob::pr 1, 2;` reads `(($y = &Glob::pr(1)), '???')`, and `*v = \$x`
// defines no sub.
func TestLoaderRecordsGlobAssignedSubs(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": `package M;
sub g ($) { 1 }
*Glob::one = sub { 1 };
*Glob::two = \&g;
*alias = *g;
*Glob::pr = sub ($) { 1 };
*v = \$x;
1;
`})
	src := "use M;\n"
	res := Load([]byte(src), dir)
	wantDefined(t, res, endOf(t, src, ";"), map[string]string{"Glob::one": "", "Glob::two": "($)", "M::alias": "($)", "Glob::pr": "($)"})
	if len(definedAs(res, "M::v")) != 0 {
		t.Errorf("M::v: %+v, want nothing for a variable's reference", definedAs(res, "M::v"))
	}
	if u := unread(res, "M"); len(u) != 0 {
		t.Errorf("unread %+v, want none", u)
	}
}

// TestLoaderTransitiveDefinitions: what a module the module loads defines is defined too, by a use, a BEGIN block's or
// a top-level require, and so is what that module imports into the module's package. perl 5.42.0, M using N (which
// exports nf and defines Deep::x) and requiring P at its top level: `perl -I. -MO=Deparse -e 'use M; Deep::x->new;
// M::nf->new; N::nf->new; P::p->new'` prints `Deep::x()->new; M::nf()->new; N::nf()->new; P::p()->new;`.
func TestLoaderTransitiveDefinitions(t *testing.T) {
	dir := modules(t, map[string]string{
		"M.pm": "package M;\nuse N;\nrequire P;\n1;\n",
		"N.pm": "package N;\nuse Exporter 'import';\nour @EXPORT = qw(nf);\nsub nf ($) { 1 }\nsub Deep::x { 1 }\n1;\n",
		"P.pm": "package P;\nsub p { 1 }\n1;\n",
	})
	src := "use M;\n"
	res := Load([]byte(src), dir)
	wantDefined(t, res, endOf(t, src, ";"), map[string]string{"N::nf": "($)", "Deep::x": "", "M::nf": "($)", "P::p": ""})
}

// TestLoaderEmptyImportListStillDefines: `use M ()` calls no import but still runs M's body, so it records M's
// definitions and no export. perl 5.42.0: `perl -I. -MO=Deparse -e 'use M (); Foo::Bar->new;'` prints
// `Foo::Bar()->new;`, and `frob "bad", 2` after it is "String found where operator expected".
func TestLoaderEmptyImportListStillDefines(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": "package M;\nuse Exporter 'import';\nour @EXPORT = qw(frob);\nsub frob { 1 }\nsub Foo::Bar { 1 }\n1;\n"})
	src := "use M ();\n"
	res := Load([]byte(src), dir)
	wantDefined(t, res, endOf(t, src, ";"), map[string]string{"M::frob": "", "Foo::Bar": ""})
	if len(res.Decls) != 0 {
		t.Errorf("use M () declares %+v, want no export", res.Decls)
	}
}

// TestLoaderModuleBodyFirstLoadOnly: perl runs a module's body on its first load only, so a second `use M` adds no
// definition the first did not, and a module first loaded by another gives none at its own later use.
func TestLoaderModuleBodyFirstLoadOnly(t *testing.T) {
	dir := modules(t, map[string]string{
		"M.pm": "package M;\nuse N;\nsub Foo::Bar { 1 }\n1;\n",
		"N.pm": "package N;\nsub Deep::x { 1 }\n1;\n",
	})
	src := "use M;\nuse M;\nuse N;\n"
	res := Load([]byte(src), dir)
	wantDefined(t, res, endOf(t, src, "use M;"), map[string]string{"Foo::Bar": "", "Deep::x": ""})
	if len(res.Defined) != 2 {
		t.Errorf("defined %+v, want Foo::Bar and Deep::x once each", res.Defined)
	}
}

// TestLoaderSecondUseAddsExports: import runs on every use, so a second `use M qw(b)` adds export b at its end, though
// the body's definitions are not added again. perl 5.42.0: `perl -I. -MO=Deparse -e 'use M (); use M qw(b); b "x",
// 1;'` prints `b('x', 1);`.
func TestLoaderSecondUseAddsExports(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": "package M;\nuse Exporter 'import';\nour @EXPORT_OK = qw(b);\nsub b { 1 }\n1;\n"})
	src := "use M ();\nuse M qw(b);\n"
	res := Load([]byte(src), dir)
	if d, end := only(t, res, "b"), endOf(t, src, "qw(b);"); d.Pos != end {
		t.Errorf("b from byte %d, want the second use's end %d", d.Pos, end)
	}
	wantDefined(t, res, endOf(t, src, "use M ();"), map[string]string{"M::b": ""})
}

// TestLoaderForwardDeclarationAsPerl: a forward declaration defines the name as perl 5.42.0 reads it, with its
// prototype: M declaring `sub Fwd::Decl;` and `sub Fwd::Proto($);`, `perl -I. -MO=Deparse -e 'use M; Fwd::Decl->new;'`
// prints `Fwd::Decl()->new;`, and `perl -I. -MO=Deparse,-p -e 'use M; my @x = (Fwd::Proto 1, 2);'` prints `(my(@x) =
// (&Fwd::Proto(1), 2));`.
func TestLoaderForwardDeclarationAsPerl(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": "package M;\nsub Fwd::Decl;\nsub Fwd::Proto($);\n1;\n"})
	src := "use M;\n"
	wantDefined(t, Load([]byte(src), dir), endOf(t, src, ";"), map[string]string{"Fwd::Decl": "", "Fwd::Proto": "($)"})
}

// TestLoaderUncalledGlobAssignmentNotDefined: a glob assignment inside a sub the module never calls while loading
// has not run, so it defines nothing. perl 5.42.0, M's `sub never { *Glob::three = sub { 7 } }`: `perl -I. -MO=Deparse
// -e 'use M; Glob::three->new;'` prints `'Glob::three'->new;`.
func TestLoaderUncalledGlobAssignmentNotDefined(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": "package M;\nsub never { *Glob::three = sub { 7 } }\n1;\n"})
	res := Load([]byte("use M;\n"), dir)
	if len(definedAs(res, "Glob::three")) != 0 {
		t.Errorf("Glob::three: %+v, want nothing: the sub assigning it never runs", definedAs(res, "Glob::three"))
	}
	wantDefined(t, res, len("use M;"), map[string]string{"M::never": ""})
}

// TestLoaderComputedGlobNameIsGap: a glob assignment to a computed name, `*{"..."}` or `*$name` in any statement form,
// at the top level or in a BEGIN block, or one under a condition, may define a sub the loader cannot name, so it is a
// loader gap at the use and never a recorded sub. perl 5.42.0: with M's `my $n = "M::f1"; *$n = sub {1};`, `perl -I.
// -MO=Deparse -e 'use M; M::f1->new;'` prints `M::f1()->new;`; with G assigning `*G::cond` under `if ($c)` and $c
// false, `use G; G::cond->new;` prints `'G::cond'->new;`.
func TestLoaderComputedGlobNameIsGap(t *testing.T) {
	bodies := map[string]string{
		"Braced":   "my $n = 'x';\n*{\"Braced::$n\"} = sub { 1 };\n",
		"Scalar":   "my $n = 'Scalar::f1';\n*$n = sub { 1 };\n",
		"Core":     "my $n = 'Core::f1';\n*$n = \\&CORE::time;\n",
		"Modifier": "*$_ = sub { 1 } for qw(f1);\n",
		"InBegin":  "BEGIN { my $n = 'InBegin::f1'; *$n = sub { 1 } }\n",
		"Cond":     "our $c;\nif ($c) { *Cond::cond = sub { 1 } }\n",
	}
	files := map[string]string{}
	for module, body := range bodies {
		files[module+".pm"] = "package " + module + ";\n" + body + "1;\n"
	}
	dir := modules(t, files)
	for module := range bodies {
		src := "use " + module + ";\n"
		res := Load([]byte(src), dir)
		if len(res.Defined) != 0 {
			t.Errorf("%s: defined %+v, want no glob's sub recorded", module, res.Defined)
		}
		if u, end := unread(res, module), endOf(t, src, ";"); len(u) == 0 || u[0].Pos != end {
			t.Errorf("%s: unread %+v, want a gap at the use's end %d", module, u, end)
		}
	}
}

// TestLoaderTransitiveDefinitionGap: a gap in what a module loaded on the way defines reaches the use that loaded it,
// whether the module is loaded by a use, a top-level require or a BEGIN block's: perl 5.42.0, N assigning `*{"N::f2"}`,
// M using N, `perl -I. -MO=Deparse -e 'use M; N::f2->new;'` prints `N::f2()->new;`. So does a BEGIN block's glob
// assignment under a modifier, and a module on the way that is not read at all.
func TestLoaderTransitiveDefinitionGap(t *testing.T) {
	dir := modules(t, map[string]string{
		"N.pm":  "package N;\n*{\"N::f2\"} = sub { 1 };\n1;\n",
		"B.pm":  "package B;\nBEGIN { *b = sub { 1 } if 1 }\n1;\n",
		"MU.pm": "package MU;\nuse N;\n1;\n",
		"MR.pm": "package MR;\nrequire N;\n1;\n",
		"MB.pm": "package MB;\nBEGIN { require N }\n1;\n",
		"MM.pm": "package MM;\nuse B;\n1;\n",
		"MX.pm": "package MX;\nuse Nowhere;\n1;\n",
	})
	for _, module := range []string{"MU", "MR", "MB", "MM", "MX"} {
		src := "use " + module + ";\n"
		res := Load([]byte(src), dir)
		if u, end := unread(res, module), endOf(t, src, ";"); len(u) == 0 || u[0].Pos != end {
			t.Errorf("%s: unread %+v, want the gap of the module it loads at the use's end %d", module, u, end)
		}
	}
}

// TestLoaderBeginBlockGlobIsGap: a glob assigned inside a block in a module's BEGIN block may define a sub, so it is a
// gap at the use. perl 5.42.0, M's `BEGIN { if (1) { *b3 = sub {1} } }` and `BEGIN { for (1) { *b7 = sub {1} } }`:
// `perl -I. -MO=Deparse -e 'use M; M::b3->new; M::b7->new;'` prints `M::b3()->new; M::b7()->new;`.
func TestLoaderBeginBlockGlobIsGap(t *testing.T) {
	dir := modules(t, map[string]string{
		"I.pm": "package I;\nBEGIN { if (1) { *b3 = sub { 1 } } }\n1;\n",
		"F.pm": "package F;\nBEGIN { for (1) { *b7 = sub { 1 } } }\n1;\n",
	})
	for _, module := range []string{"I", "F"} {
		src := "use " + module + ";\n"
		res := Load([]byte(src), dir)
		if u := unread(res, module); len(u) == 0 {
			t.Errorf("%s: no gap, want one: its BEGIN block assigns a glob under a block", module)
		}
	}
}

// TestLoaderPhaserNotDefined: a phaser block is no sub of its name, written `sub END {...}` or `END {...}`. perl 5.42.0,
// M's `sub END { 1 }`: `perl -I. -MO=Deparse -e 'use M; M::END->new;'` prints `'M::END'->new;`.
func TestLoaderPhaserNotDefined(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": "package M;\nsub END { 1 }\nsub INIT { 1 }\nsub CHECK { 1 }\nsub UNITCHECK { 1 }\nEND { 1 }\nsub f { 1 }\n1;\n"})
	src := "use M;\n"
	res := Load([]byte(src), dir)
	wantDefined(t, res, endOf(t, src, ";"), map[string]string{"M::f": ""})
	if len(res.Defined) != 1 {
		t.Errorf("defined %+v, want M::f alone", res.Defined)
	}
}

// TestLoaderGlobAssignmentForms: a glob aliased to a glob with no sub defines nothing; two glob assignments in one
// statement, or a list of globs assigned, are a gap rather than one read and one missed. perl 5.42.0, M's `*a1 =
// *nosuch; *k1 = sub{1}, *k2 = sub{1}; (*l1,*l2) = (sub{1},sub{1});`: `perl -I. -MO=Deparse -e 'use M; M::a1->new;
// M::k2->new; M::l1->new;'` prints `'M::a1'->new; M::k2()->new; M::l1()->new;`.
func TestLoaderGlobAssignmentForms(t *testing.T) {
	dir := modules(t, map[string]string{
		"A.pm": "package A;\n*a1 = *nosuch;\n1;\n",
		"K.pm": "package K;\n*k1 = sub { 1 }, *k2 = sub { 1 };\n1;\n",
		"L.pm": "package L;\n(*l1, *l2) = (sub { 1 }, sub { 1 });\n1;\n",
	})
	if res := Load([]byte("use A;\n"), dir); len(res.Defined) != 0 || len(unread(res, "A")) != 0 {
		t.Errorf("A: defined %+v, unread %+v; want nothing: *nosuch holds no sub", res.Defined, unread(res, "A"))
	}
	for _, module := range []string{"K", "L"} {
		res := Load([]byte("use "+module+";\n"), dir)
		for _, d := range res.Defined {
			if !d.PrototypeKnown || d.Prototype != "" {
				t.Errorf("%s: defined %+v, want a sub with no prototype or nothing", module, d)
			}
		}
		if len(res.Defined) < 2 && len(unread(res, module)) == 0 {
			t.Errorf("%s: defined %+v and no gap, want both subs or a gap", module, res.Defined)
		}
	}
}

// TestLoaderExportDefaultPrototype: an export with no prototype is a list operator, and one with a prototype keeps
// the one the module gives it, a glob assignment's or what the module itself imports included. perl 5.42.0: an imported
// `frob` with no prototype makes `perl -I. -MO=Deparse -e 'use M; frob "bad", 2;'` print `frob('bad', 2);`; with
// `*alias = \&fp` and fp's ($), `perl -I. -MO=Deparse,-p -e 'use M; my @x = (alias 1, 2);'` prints `(my(@x) =
// (&alias(1), 2));`, and np re-exported from N with ($$) makes `np 1, 2, 3` "Too many arguments for N::np".
func TestLoaderExportDefaultPrototype(t *testing.T) {
	dir := modules(t, map[string]string{
		"M.pm": `package M;
use Exporter 'import';
use N qw(np);
our @EXPORT = qw(frob fp alias np);
sub frob { 1 }
sub fp ($) { 1 }
*alias = \&fp;
1;
`,
		"N.pm": "package N;\nuse Exporter 'import';\nour @EXPORT_OK = qw(np);\nsub np ($$) { 1 }\n1;\n",
	})
	res := Load([]byte("use M;\n"), dir)
	wantProto(t, res, "frob", "")
	wantProto(t, res, "fp", "($)")
	wantProto(t, res, "alias", "($)")
	wantProto(t, res, "np", "($$)")
	if u := otherUnread(res.Unread); len(u) != 0 {
		t.Errorf("unread %+v, want nothing", u)
	}
}

// TestLoaderEmptyPrototypeExportIsTerm: an export with the empty prototype reads as a term, so `FOO + 1` is `FOO() +
// 1`: perl 5.42.0, `perl -I. -MO=Deparse -e 'use M; my $y = FOO + 1;'` prints `my $y = 3;`, FOO's 2 folded in.
func TestLoaderEmptyPrototypeExportIsTerm(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": "package M;\nuse Exporter 'import';\nour @EXPORT = qw(FOO);\nsub FOO() { 2 }\n1;\n"})
	res := Load([]byte("use M;\n"), dir)
	wantProto(t, res, "FOO", "()")
	wantDefined(t, res, len("use M;"), map[string]string{"M::FOO": "()"})
}

// TestLoaderRequiredUnreadModuleIsGap: a module the chart refuses, or reads more than one way, defines what the loader
// does not read, so where a module requires it, by a top-level require or a BEGIN block's, the gap reaches the use
// that loads that module, as it does through a use. perl 5.42.0 accepts N (`use constant lock => 5; sub lock ($); my
// $s = lock / 3;`), which the chart refuses, and with M requiring N, `perl -I. -MO=Deparse -e 'use M; N::h->new;'` prints `N::h()->new;`.
func TestLoaderRequiredUnreadModuleIsGap(t *testing.T) {
	dir := modules(t, map[string]string{
		"N.pm":      "package N; use constant lock => 5; sub lock ($); my $s = lock / 3; sub N::h { 1 } 1;\n",
		"Helper.pm": "package Helper;\nsub install { }\n1;\n",
		"Amb.pm":    "package Amb;\nuse Helper;\nsub a { 1 }\nHelper::install *alias = sub { 1 };\n1;\n",
		"MR.pm":     "package MR;\nrequire N;\n1;\n",
		"MB.pm":     "package MB;\nBEGIN { require N }\n1;\n",
		"AU.pm":     "package AU;\nuse Amb;\n1;\n",
		"AR.pm":     "package AR;\nrequire Amb;\n1;\n",
		"AB.pm":     "package AB;\nBEGIN { require Amb }\n1;\n",
	})
	if res := Load([]byte("use N;\n"), dir); len(res.Refused) == 0 {
		t.Fatalf("N: refused %+v, want the chart to refuse it, which this test rests on", res.Refused)
	}
	for _, module := range []string{"MR", "MB", "AU", "AR", "AB"} {
		src := "use " + module + ";\n"
		res := Load([]byte(src), dir)
		if u, end := unread(res, module), endOf(t, src, ";"); len(u) == 0 || u[0].Pos != end {
			t.Errorf("%s: unread %+v, want the gap of the module it loads at the use's end %d", module, u, end)
		}
	}
	// In the file itself, a BEGIN block's require of it is a gap from the block's end, as `use N ();` is from its own;
	// a run-time require defines nothing at compile time, so it is none.
	src := "BEGIN { require N }\nN::h->new;\n"
	if u, end := unread(Load([]byte(src), dir), "N"), endOf(t, src, "}"); len(u) != 1 || u[0].Pos != end {
		t.Errorf("BEGIN { require N }: unread %+v, want one gap at the block's end %d", u, end)
	}
	if res := Load([]byte("require N;\nN::h->new;\n"), dir); len(unread(res, "N")) != 0 || len(res.Defined) != 0 {
		t.Errorf("require N: unread %+v, defined %+v, want nothing from a run-time require", unread(res, "N"), res.Defined)
	}
}
