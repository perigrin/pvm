// ABOUTME: Subs a BEGIN block or a module's top level assigns by path (if, unless, unless defined), and evals with a require.
// ABOUTME: Each prototype is the one perl 5.42.0 gives on every path; a path whose sub is not known leaves a gap instead.

package load

import (
	"slices"
	"strings"
	"testing"
)

// moduleWide is whether res has a gap that is not one name's.
func moduleWide(res *Result) bool {
	return slices.ContainsFunc(res.Unread, func(u Unread) bool { return u.Name == "" })
}

// TestLoaderAssignedByPath: t is declared where every path gives it one prototype, in a BEGIN block and at a module's
// top level alike, and is otherwise a gap alone: declared with no prototype it would refuse `t / 2`, which perl 5.42.0
// compiles where the path taken gives ().
func TestLoaderAssignedByPath(t *testing.T) {
	const block = "*t = sub (&) {1}"
	for src, held := range map[string]bool{
		"if ($x) { " + block + " } else { " + block + " }":                                     true,
		"unless ($x) { " + block + " } elsif ($y) { " + block + " } else { " + block + " }":    true,
		"if ($x) { use strict; my $y = 1; " + block + "; } else { " + block + " }":             true,
		"if ($x) { *b = sub (&) {1}; " + block + " } else { " + block + "; *b = sub (&) {2} }": true,
		"for (1) { last if $x } if ($x) { " + block + " } else { " + block + " }":              true,
		"unless (defined &t) { " + block + " }":                                                true,
		"unless ($main::{t} && *{$main::{t}}{CODE}) { *main::t = sub (&) {1} }":                true,
		"*main::t = sub (&) {1} unless defined &main::t":                                       true,
		"if (defined &t) {} else { " + block + " }":                                            true,
		"unless ($y > 1 && defined &t) { " + block + " }":                                      true,
		"if ($x) { *t = \\$y; " + block + " } else { " + block + " }":                          true,
		"eval { " + block + "; require Nope }":                                                 true,
		"if ($x) { " + block + " } else { *t = sub ($) {1} }":                                  false,
		"if ($x) { " + block + " } else { *t = \\&nosuch }":                                    false,
		"if ($x) { " + block + " } else { *t = $y }":                                           false,
		"if (defined &t) { " + block + " }":                                                    false,
		"if ($x) { my $y = $^H = 1; " + block + " } else { " + block + " }":                    false,
		"if ($x) { " + block + "; *t = \\$y } else { " + block + " }":                          false,
		"if ($x) { " + block + " }":                                                            false,
		"if ($x) { " + block + " } elsif ($y) { " + block + " }":                               false,
		"if ($x) { " + block + "; *u = sub {1} } else { " + block + " }":                       false,
		"if ($x) { die; " + block + " } else { " + block + " }":                                false,
		"if ($x) { " + block + " } else { if ($y) { " + block + " } }":                         false,
		"if ($x) { *t = \\&b; *b = sub (&) {1} } else { " + block + "; *b = sub (&) {1} }":     false,
		"unless (*{$main::{t}}{CODE}) { *u = sub (&) {1} }":                                    false,
		"unless (defined &t || $x) { " + block + " }":                                          false,
		"unless (defined &u) { " + block + " }":                                                false,
		block + " unless defined &u":                                                           false,
		block + " if $x":                                                                       false,
		"eval { require Nope; " + block + " }":                                                 false,
		"return if $x; if ($x) { " + block + " } else { " + block + " }":                       false,
		"{ last if $x; if ($x) { " + block + " } else { " + block + " } }":                     false,
		"{ local *t; if ($x) { " + block + " } else { " + block + " } }":                       false,
		"if ($x) { " + block + " } else { " + block + " } undef *t":                            false,
		"if ($x) { " + block + " } else { " + block + " } delete $main::{t}":                   false,
	} {
		dir := modules(t, map[string]string{"M.pm": "package main;\n" + src + ";\n1;\n"})
		inc := INC{Include: []string{dir}, Cwd: dir}
		begin, used := LoadINC([]byte("BEGIN { "+src+" }\n"), inc), LoadINC([]byte("use M;\n"), inc)
		for where, ds := range map[*Result][]Decl{begin: decls(begin, "t"), used: definedAs(used, "main::t")} {
			if where == begin && len(ds) == 0 {
				ds = slices.DeleteFunc(slices.Clone(begin.Decls), func(d Decl) bool { return d.Name != "main::t" })
			}
			got := len(ds) == 1 && ds[0].PrototypeKnown && ds[0].Prototype == "(&)"
			if got != held || !held && (len(ds) != 0 || !moduleWide(where)) {
				t.Errorf("%s: in the module %v: t %+v, unread %+v; want it declared (&) %v, or else a gap alone", src, where == used, ds, where.Unread, held)
			}
		}
	}
}

// TestLoaderAssignedAfterPackage: an assignment by path or in an eval goes to the package in force there, its BEGIN
// block's own. perl 5.42.0 defines Q::t in each and no main::t.
func TestLoaderAssignedAfterPackage(t *testing.T) {
	for _, src := range []string{"if ($x) { *t = sub (&) {1} } else { *t = sub (&) {1} }", "eval { *t = sub (&) {1}; require Nope }"} {
		res := Load([]byte("BEGIN { package Q; " + src + " }\n"))
		if ds := decls(res, "t"); len(ds) != 1 || ds[0].Package != "Q" || ds[0].Prototype != "(&)" {
			t.Errorf("%s: t %+v, unread %+v; want Q's (&) alone", src, ds, res.Unread)
		}
	}
}

// TestLoaderLoadedByUnusedRead: a module first loaded by one that is read, and whose own load may fail or never happens,
// is defined by a load of it that is certain.
func TestLoaderLoadedByUnusedRead(t *testing.T) {
	dir := modules(t, map[string]string{
		"C.pm": "package C;\nuse warnings;\nsub p ($) {1}\n1;\n", "D.pm": "package D;\nrequire C;\ndie if $x;\nsub d {1}\n1;\n",
		"F.pm": "package F;\nBEGIN { eval { require D } }\n1;\n", "X.pm": "package X;\neval 'use E';\n1;\n",
		"E.pm": "package E;\nuse C;\nsub f ($) {1}\n1;\n", "G.pm": "package G;\nuse C;\nuse E;\ndie if $x;\n1;\n",
		"B.pm": "package B;\nuse C;\nmy $x = 1 +;\n1;\n", "l.pl": "use C;\n1;\n",
	})
	for src, want := range map[string]bool{
		"BEGIN { eval { require D } }":                          false,
		"BEGIN { eval { require D } } use C;":                   true,
		"BEGIN { eval { require D } } BEGIN { require C }":      true,
		"BEGIN { eval { require D } } use D;":                   true,
		"BEGIN { eval { require D } } use D; use C;":            true,
		"use C; BEGIN { eval { require D } }":                   true,
		"use F; use C;":                                         true,
		"use F; use C; use D;":                                  true,
		"BEGIN { eval { require G } } use E;":                   true, // E was read where C had run
		"BEGIN { eval { require G } } BEGIN { require 'l.pl' }": true,
		"use X; use autouse E => 'f'; use C;":                   true,
		"use B; use C;":                                         true,
	} {
		res := Load([]byte(src+"\n"), dir)
		for _, name := range []string{"C::p", "warnings::enabled"} {
			if ds := definedAs(res, name); (len(ds) > 0) != want || slices.ContainsFunc(ds, func(d Decl) bool { return !d.PrototypeKnown }) {
				t.Errorf("%s: %s %+v, want it defined %v", src, name, ds, want)
			}
		}
	}
}

// TestLoaderMayDieNoMore: a module that may die only while another has not run does not once it has, and neither does a
// module that loads it in an eval, whether that one read it first or found it read.
func TestLoaderMayDieNoMore(t *testing.T) {
	dir := modules(t, map[string]string{
		"C.pm": "package C;\ndie if $x;\n1;\n", "D.pm": "package D;\nrequire C;\nsub d ($) {1}\n1;\n",
		"M.pm": "package M;\nBEGIN { eval { require D } }\n1;\n",
	})
	for _, src := range []string{"BEGIN { eval { require M } } use C; use M;", "BEGIN { eval { require D } } BEGIN { eval { require M } } use C; use M;"} {
		if res := Load([]byte(src+"\n"), dir); len(definedAs(res, "D::d")) == 0 {
			t.Errorf("%s: D::d is not defined, unread %+v", src, res.Unread)
		}
	}
}

// TestLoaderTopLevelHintsOnce: the feature a module's top level turns on reaches the file that first runs it, and a file
// that only read it has not. perl 5.42.0 compiles `say 1;` after the first and the third alone.
func TestLoaderTopLevelHintsOnce(t *testing.T) {
	dir := modules(t, map[string]string{
		"S.pm": "package S;\nrequire feature;\nfeature->import('say');\n1;\n", "N.pm": "package N;\nuse S;\nsub f {1}\n1;\n",
		"X.pm": "package X;\neval 'use E';\n1;\n",
	})
	for src, want := range map[string]bool{"use S;": true, "use N; use S;": false, "use X; use autouse N => 'f'; use S;": true, "use N;": false} {
		res := Load([]byte(src+"\n"), dir)
		if got := slices.ContainsFunc(res.Hints, func(h Hint) bool { return h.Pragma == "feature" }); got != want {
			t.Errorf("%s: hints %+v; want say turned on %v", src, res.Hints, want)
		}
	}
}

// TestLoaderRequireCompiling: a require of a module still compiling does nothing, as perl's %INC holds it already, and
// leaves no gap.
func TestLoaderRequireCompiling(t *testing.T) {
	dir := modules(t, map[string]string{"C1.pm": "package C1;\nBEGIN { require C2 }\nsub f ($) {1}\n1;\n",
		"C2.pm": "package C2;\nBEGIN { require C1 }\nsub f ($) {1}\n1;\n"})
	if res := Load([]byte("use C1;\n"), dir); len(res.Unread) != 0 || len(definedAs(res, "C1::f")) != 1 || len(definedAs(res, "C2::f")) != 1 {
		t.Errorf("defined %+v, unread %+v; want C1::f and C2::f, no gap", res.Defined, res.Unread)
	}
}

// TestLoaderHeldSubAfterGap: `*t = sub ($) {1} unless defined &t` keeps the sub already there, so it is declared only
// where that one's prototype is the same, and not after a gap, since something not read may have defined it.
func TestLoaderHeldSubAfterGap(t *testing.T) {
	const assign = "BEGIN { *t = sub ($) {1} unless defined &t }"
	dir := modules(t, map[string]string{"E.pm": "package E;\nsub main::t ($) {1}\n1;\n", "F.pm": "package F;\nsub main::t () {1}\n1;\n"})
	for before, held := range map[string]bool{
		"": true, "sub t ($) {1} ": true, "use E; ": true, "sub t () {1} ": false, "use F; ": false,
		"BEGIN { eval 'sub t () {1}' } ": false, "use Missing; ": false,
	} {
		res := Load([]byte(before+assign+"\n"), dir)
		ds := decls(res, "t")
		if got := slices.ContainsFunc(ds, func(d Decl) bool { return d.Module == "BEGIN" && d.Prototype == "($)" }); got != held || moduleWide(res) == held {
			t.Errorf("%s: t %+v, unread %+v; want it declared %v", before+assign, ds, res.Unread, held)
		}
	}
}

// TestLoaderTriedRequire: a require in an eval applies as any other's where the module loads, does nothing where the
// whole @INC lacks it, and is a gap where the module may die, which on perl 5.42.0 leaves undefined what it had not
// compiled yet.
func TestLoaderTriedRequire(t *testing.T) {
	const tail = "sub z (&) {1}\n1;\n"
	dir := modules(t, map[string]string{
		"Q.pm": "package Q;\n" + tail, "D.pm": "package D;\ndie if $x;\n" + tail, "U.pm": "package U;\nuse D;\n" + tail,
		"V.pm": "package V;\nuse 7;\n" + tail, "B.pm": "package B;\nBEGIN { chk() }\n" + tail,
		"N.pm": "package N;\nBEGIN { require Nope }\n" + tail, "E.pm": "package E;\nBEGIN { eval { require D } }\n" + tail,
	})
	for src, want := range map[string]struct{ defined, gap bool }{
		"eval { require Q }":                       {true, false},
		"eval { require Q; 1 }":                    {true, false},
		"eval { require 'Q.pm' };":                 {true, false},
		"eval { require Nope }":                    {false, false},
		"eval { require Nope } or 1":               {false, true},
		"eval { my $y = 1; require Q }":            {false, true},
		"my $ok = eval { require Q }":              {false, true},
		"eval { require D }":                       {false, true},
		"eval { require U }":                       {false, true},
		"eval { require V }":                       {false, true},
		"eval { require B }":                       {false, true},
		"eval { require N }":                       {false, true},
		"require D; eval { require D }":            {true, false},
		"if (eval { require Nope; 1 }) { frob() }": {false, false},
		"if (eval { local @INC = @INC; pop @INC; require Nope }) { frob() }": {false, false},
		"if (eval { require Q; 1 }) { frob() }":                              {false, true},
		"if (eval { require Nope; 1 }) { } else { frob() }":                  {false, true},
	} {
		res := LoadINC([]byte("BEGIN { "+src+" }\n"), INC{Include: []string{dir}, Known: true})
		defined := slices.ContainsFunc(res.Defined, func(d Decl) bool { return strings.HasSuffix(d.Name, "::z") })
		if defined != want.defined || moduleWide(res) != want.gap || res.Error != nil {
			t.Errorf("%s: defined %+v, unread %+v, error %+v; want z defined %v, a gap %v", src, res.Defined, res.Unread, res.Error, want.defined, want.gap)
		}
	}
}

// TestSubDefAnd: two prototypes that differ give none known, and the mark of a possible signature is kept from either and
// makes no difference between them.
func TestSubDefAnd(t *testing.T) {
	plain, marked, other := subDef{"()", true, false}, subDef{"()", true, true}, subDef{"($)", true, false}
	for _, c := range []struct{ a, b, want subDef }{
		{plain, plain, plain}, {plain, marked, marked}, {marked, plain, marked}, {plain, other, subDef{}}, {marked, subDef{}, subDef{}},
	} {
		if got := c.a.and(c.b); got != c.want {
			t.Errorf("%+v and %+v is %+v, want %+v", c.a, c.b, got, c.want)
		}
	}
}
