// ABOUTME: Compile-time code as the core library writes it, read by the loader and parsed: names assigned by path, requires in
// ABOUTME: an eval, autouse, and a typed my after a load. Each program's verdict is perl 5.42.0's, recorded with perl -c.

package forest_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
)

// coreLibraryModules are the modules TestCoreLibraryPrograms' programs load.
var coreLibraryModules = map[string]string{
	"Ck.pm":     "package Ck;\nour $x; if ($x) { *t = sub (&) {1} } else { *t = sub (&) {2} }\n1;\n",
	"Cn.pm":     "package Cn;\nour $x; for (1) { next if $x } if ($x) { *t = sub (&) {1} } else { *t = sub (&) {2} }\n1;\n",
	"Cr.pm":     "package Cr;\nour $x; return 1 if !$x; if ($x) { *t = sub (&) {1} } else { *t = sub (&) {2} }\n1;\n",
	"Cu.pm":     "package Cu;\nour $x; if ($x) { *t = sub (&) {1} } else { *t = sub (&) {2} } undef *t;\n1;\n",
	"Di.pm":     "package Di;\nsub z (&) {1}\ndie if $ENV{NOPE};\n1;\n",
	"Dn.pm":     "package Dn;\nuse Di;\nsub z (&) {1}\n1;\n",
	"Ev.pm":     "package Ev;\neval 'sub t () {1}'; *t = sub ($) {1} unless defined &t;\n1;\n",
	"Foo/Au.pm": "package Foo::Au; sub f ($) {1} 1;\n",
	"Ie.pm":     "package Ie; use Exporter \"import\"; our @EXPORT = qw(A); our $x; if ($x) { *A = sub ($) {1} } else { *A = sub () {2} } 1;\n",
	"Ih.pm":     "package Ih; use Exporter \"import\"; our @EXPORT = qw(A); our $x; BEGIN { if ($x) { *A = sub ($) {1} } else { *A = sub () {2} } } 1;\n",
	"N.pm":      "package N;\npackage N::Sig;\n1;\n",
	"Ng.pm":     "package Ng;\n*Ng::Sig::x = sub {1};\n1;\n",
	"Nn.pm":     "package Nn;\nuse N;\n1;\n",
	"Ns.pm":     "package Ns;\nsub Ns::Sig::x {1}\n1;\n",
	"Nv.pm":     "package Nv;\n$Nv::Sig::VERSION = 1;\n1;\n",
	"Q.pm":      "package Q;\nsub z (&) {1}\n1;\n",
	"Sc.pm":     "package Sc;\nsub ld { require N } ld();\n1;\n",
	"Se.pm":     "package Se;\neval 'require N';\n1;\n",
	"Sg.pm":     "package Sg;\nmy $n = \"N::Sig::x\"; *{$n} = sub {1};\n1;\n",
	"Si.pm":     "package Si;\nsub import { require N }\n1;\n",
	"So.pm":     "package So;\nsub import {}\n*import = sub { require N };\n1;\n",
	"Sv.pm":     "package Sv;\nsub import { eval 'require N' }\n1;\n",
	"Vx.pm":     "package Vx;\nuse 7;\nsub z (&) {1}\n1;\n",
	"Zb.pm":     "package Zb; sub z ($) {1} sub chk { die 'x' } BEGIN { chk() } sub y ($) {1} 1;\n",
	"Zb2.pm":    "package Zb2; sub z ($) {1} BEGIN { require Nowhere } sub y ($) {1} 1;\n",
}

// perlOnly matches a program that loads a module of perl's own library, which dir lacks.
var perlOnly = regexp.MustCompile(`(use|require) (autouse|overload|strict|warnings|feature|Carp|utf8|builtin|bytes)\b`)

// TestCoreLibraryPrograms: the chart accepts each program perl accepts, but where refused says why it does not, and
// refuses each perl refuses, or accepts it with a gap: what is not read is never the reason for a refusal of its own.
func TestCoreLibraryPrograms(t *testing.T) {
	dir := t.TempDir()
	for name, src := range coreLibraryModules {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	why := map[string]string{
		"export": "an export whose prototype is not known is read as having none",
		"hash":   "a block after a sub's name is not read as an anonymous hash (TestResolveKnownLimits)",
		"gap":    "a sub of a module that may have died is a gap at the module, not declared",
	}
	for _, c := range []struct {
		src     string
		perl    bool
		refused string // a key of why
	}{
		{`our $x; BEGIN { if ($x) { *A = sub ($) {1} } else { *A = sub () {2} } } my $z = A / 2;`, true, ""},
		{`our $x; BEGIN { if ($x) { *A = sub ($) {1} } else { *A = sub () {2} } } my $z = A % 3;`, true, ""},
		{`our $x; BEGIN { if ($x) { *A = sub ($) {1} } else { *A = sub ($) {2} } } my $z = A 3;`, true, ""},
		{`our $x; BEGIN { if ($x) { *t = sub (&) {1} } else { *t = sub (&) {2} } } t {3};`, true, ""},
		{`our $x; BEGIN { if ($x) { *t = sub (&) {1} } } t {3};`, true, ""},
		{`BEGIN { eval 'sub A () {1}'; *A = sub ($) {1} unless defined &A; } my $z = A / 2;`, true, ""},
		{`BEGIN { eval 'sub A () {1}'; unless (defined &A) { *A = sub ($) {1} } } my $z = A / 2;`, true, ""},
		{`BEGIN { *A = sub (&) {1} unless defined &A; } my $z = A {2};`, true, ""},
		{`BEGIN { unless (defined &A) { *A = sub (&) {1} } } my $z = A {2};`, true, ""},
		{`sub ld { eval 'sub A () {1}' } BEGIN { ld(); *A = sub ($) {1} unless defined &A; } my $z = A / 2;`, true, ""},
		{`use Ie; my $z = A / 2;`, true, "export"},
		{`use Ih; my $z = A / 2;`, true, "export"},
		{`use N; my N::Sig $s;`, true, ""},
		{`use N; my N::Sig %$s;`, false, ""},
		{`use N; my N::Sig @$s;`, false, ""},
		{`use N; my N::Sig $$s;`, false, ""},
		{`use N; my N::Sig ($s, @t, undef);`, true, ""},
		{`use N; my N::Sig Dog $s;`, false, ""},
		{`use N; my N::Nope $s;`, false, ""},
		{`use Ns; my Ns::Sig $s;`, true, ""},
		{`use Ng; my Ng::Sig $s;`, true, ""},
		{`use Nv; my Nv::Sig $s;`, true, ""},
		{`use Nn; my N::Sig $s;`, true, ""},
		{`use Se; my N::Sig $s;`, true, ""},
		{`use Sg; my N::Sig $s;`, true, ""},
		{`use Sc; my N::Sig $s;`, true, ""},
		{`use Si; my N::Sig $s;`, true, ""},
		{`use Sv; my N::Sig $s;`, true, ""},
		{`use So; my N::Sig $s;`, true, ""},
		{`use overload; my overload::numbers $s;`, true, ""},
		{`BEGIN { eval 'require N' } my N::Sig $s;`, true, ""},
		{`our $x; BEGIN { if ($x) { *A = sub ($) {1} } else { *A = sub () {2} } } my N::Sig $s;`, false, ""},
		{`sub A (&) {1} BEGIN { *A = sub () {1} unless defined &A; } my N::Sig $s;`, false, ""},
		{`our $x; BEGIN { if ($x) { *A = sub ($) {1} } else { *A = sub () {2} } require N } my N::Sig $s;`, true, ""},
		{`our $x; BEGIN { if ($x) { *A = sub ($) {1} } else { *A = sub () {2} } require N } my N::Nope $s;`, false, ""},
		{`our $x; BEGIN { if ($x) { *A = sub ($) {1} } else { *A = sub () {2} } eval 'require N' } my N::Sig $s;`, true, ""},
		{`sub ld { require N } BEGIN { ld() } my N::Sig $s;`, true, ""},
		{`BEGIN { require N } my N::Sig $s;`, true, ""},
		{`BEGIN { eval { require N } } my N::Sig $s;`, true, ""},
		{`my Nope $s;`, false, ""},
		{`use autouse 'Foo::Au' => "Foo'Au'f"; Foo::Au::f 1;`, true, ""},
		{`use autouse 'Foo::Au' => "Foo'Au'f"; my $z = Foo::Au::f / 2;`, false, ""},
		{`use autouse 'Foo::Au' => 'f($)'; f 1;`, true, ""},
		{`use autouse 'Foo::Au' => 'f($)($)'; f 1;`, false, ""},
		{`use autouse 'Foo::Au' => ''; f 1;`, false, ""},
		{`use autouse 'Foo::Au' => '($)'; 1;`, false, ""},
		{`use autouse 'Foo::Au' => 'Bar::f'; 1;`, false, ""},
		{`use autouse 'Foo::Au' => 'Foo::Au::f($)'; Foo::Au::f 1;`, true, ""},
		{`use autouse; 1;`, false, ""},
		{`use autouse 'Foo::Au'; 1;`, true, ""},
		{`use Foo::Au (); use autouse 'Foo::Au' => 'f'; f 1;`, false, ""},
		{`BEGIN { eval { require sort } } 1;`, false, ""},
		{`BEGIN { require sort } 1;`, false, ""},
		{`BEGIN { eval { require utf8 } } utf8::encode $x;`, true, ""},
		{`BEGIN { eval { require builtin } } my $x = builtin::true;`, true, ""},
		{`BEGIN { require warnings } warnings::warnif "a", "b";`, true, ""},
		{`our $x; BEGIN { if ($x) { *f = sub (&) {1} } else { *f = sub (&) {2} } undef *f; } f {3};`, true, ""},
		{`our $x; BEGIN { if ($x) { *f = sub (&) {1} } else { *f = sub (&) {2} } delete $main::{f}; } f {3};`, true, ""},
		{`our $x; BEGIN { { local *f; if ($x) { *f = sub (&) {1} } else { *f = sub (&) {2} } } } f {3};`, true, ""},
		{`our $x; BEGIN { CORE::return(); if ($x) { *f = sub (&) {1} } else { *f = sub (&) {2} } } f {3};`, true, ""},
		{`BEGIN { eval { require Zb } } Zb::y 1;`, false, ""},
		{`BEGIN { eval { require Zb } } Zb::z 1;`, true, "gap"},
		{`BEGIN { eval { require Zb2 } } Zb2::y 1;`, false, ""},
		{`BEGIN { *::f = sub (&) {1} } f {3};`, true, ""},
		{`our $x; BEGIN { if ($x) { *::f = sub (&) {1} } else { *::f = sub (&) {2} } } f {3};`, true, ""},
		{`BEGIN { *::f = sub (&) {1} unless defined &f } f {3};`, true, ""},
		{`BEGIN { eval { *f = sub (&) {1}; require Nope } } f {3};`, true, ""},
		{`BEGIN { eval { require Nope; *f = sub (&) {1} } } f {3};`, true, ""},
		{`BEGIN { if (eval { require Nope; 1 }) { *f = sub {1} } else { } } 1;`, true, ""},
		{`BEGIN { if (eval { require Nope; 1 }) { *f = sub () {1} } } my $z = f / 2; my $w = 1 / 3;`, true, ""},
		{`our $x; BEGIN { if ($x) { *t = sub (&) {1} } elsif ($x > 1) { *t = sub (&) {2} } else { *t = sub (&) {3} } } t {3};`, true, ""},
		{`our $x; BEGIN { if ($x) { *t = sub (&) {1} } elsif ($x > 1) { *t = sub (&) {2} } } t {3};`, true, ""},
		{`our $x; BEGIN { if ($x) { use N; my $y = 1; *t = sub (&) {1} } else { *t = sub (&) {3} } } t {3};`, true, ""},
		{`our $x; BEGIN { if ($x) { die; *t = sub (&) {1} } else { *t = sub (&) {3} } } t {3};`, true, ""},
		{`our $x; BEGIN { if (!$x) { return; } else { *t = sub (&) {3} } } t {3};`, true, ""},
		{`our $x; BEGIN { if ($x) { if ($x) { *t = sub (&) {1} } } else { *t = sub (&) {3} } } t {3};`, true, ""},
		{`our $x; BEGIN { package Foo; if ($x) { *t = sub (&) {1} } else { *t = sub (&) {3} } } Foo::t {3};`, true, ""},
		{`sub b (&) {1} our $x; BEGIN { if ($x) { *t = sub (&) {1} } else { *t = \&b } } t {3};`, true, ""},
		{`sub b ($) {1} our $x; BEGIN { if ($x) { *t = sub (&) {1} } else { *t = \&b } } t {3};`, true, ""},
		{`our $x; BEGIN { if ($x) { *t = \&b; *b = sub (&) {1} } else { *t = sub (&) {1}; *b = sub (&) {2} } } t {3};`, true, ""},
		{`our $x; BEGIN { if ($x) { *t = sub (&) {1}; *u = sub (&) {1} } else { *t = sub (&) {2}; *u = sub (&) {2} } } t {3}; u {4};`, true, ""},
		{`our $x; BEGIN { if ($x) { *t = sub (&) {1}; *u = sub (&) {1} } else { *t = sub (&) {2} } } t {3};`, true, ""},
		{`our $x; BEGIN { if ($x) { *t = $x } else { *t = sub (&) {2} } } t {3};`, true, ""},
		{`sub t (&) {1} BEGIN { if (defined &t) { } else { *t = sub (&) {1} } } t {3};`, true, ""},
		{`BEGIN { if (defined &t) { 1 } else { *t = sub (&) {1} } } t {3};`, true, ""},
		{`BEGIN { if (!defined &t) { *t = sub (&) {1} } } t {3};`, true, ""},
		{`BEGIN { unless (defined(&main::t) && 1) { *t = sub (&) {1} } } t {3};`, true, ""},
		{`BEGIN { unless (defined &t || $^W) { *t = sub (&) {1} } } t {3};`, true, ""},
		{`BEGIN { unless ($main::{t} && *{$main::{t}}{CODE}) { *t = sub (&) {1} } } t {3};`, true, ""},
		{`BEGIN { unless (defined &u) { *t = sub (&) {1} } } t {3};`, true, ""},
		{`sub t ($) {1} BEGIN { *t = sub (&) {1} unless defined &t } t 3;`, true, ""},
		{`sub t ($) {1} BEGIN { *t = sub (&) {1} unless defined &t } t {3};`, true, "hash"},
		{`BEGIN { *t = sub (&) {1} unless defined &u } t {3};`, true, ""},
		{`BEGIN { *t = sub (&) {1} if !defined &t } t {3};`, true, ""},
		{`use Ck; Ck::t {3};`, true, ""},
		{`use Cn; Cn::t {3};`, true, ""},
		{`use Cr; Cr::t {3};`, true, ""},
		{`use Cu; Cu::t {3};`, true, ""},
		{`use Ev; my $z = Ev::t / 2;`, true, ""},
		{`BEGIN { eval { require Q } } Q::z {3};`, true, ""},
		{`BEGIN { eval { require Q; 1 } } Q::z {3};`, true, ""},
		{`BEGIN { eval { *t = sub (&) {1}; require Q } } Q::z {3}; t {4};`, true, ""},
		{`BEGIN { eval { my $y = 1; require Q } } Q::z {3};`, true, ""},
		{`BEGIN { eval { require './Q.pm' } } 1;`, true, ""},
		{`BEGIN { eval { require Q; Q->import } } Q::z {3};`, true, ""},
		{`BEGIN { my $ok = eval { require Q }; } Q::z {3};`, true, ""},
		{`BEGIN { eval { require Di } } Di::z {3};`, true, ""},
		{`BEGIN { eval { require Dn } } Dn::z {3};`, true, ""},
		{`BEGIN { eval { require Vx } } my $z = Vx::z / 2;`, true, ""},
		{`BEGIN { eval { require Nope } } 1;`, true, ""},
		{`BEGIN { eval { require Nope } } my Nope $s;`, true, ""},
		{`BEGIN { require Nope } 1;`, false, ""},
		{`BEGIN { if (eval { local $@; local @INC = @INC; pop @INC if $x; require Nope; 1 }) { frob(1) } } 1;`, true, ""},
		{`BEGIN { if (eval { require Q; 1 }) { frob(1) } } 1;`, false, ""},
		{`package Foo; my Foo %s;`, true, ""},
		{`package Foo; my Foo @s;`, true, ""},
		{`package Foo; my Foo (%s, $t);`, true, ""},
		{`use N; my N %s;`, true, ""},
		{`use N; my N %$s;`, false, ""},
		{`use N; our N::Sig ($y, %{$x});`, false, ""},
		{`use N; state N::Sig $y;`, true, ""},
		{`use feature 'state'; use N; state N::Sig %y;`, true, ""},
		{`use Carp; my Nope $s;`, false, ""},
		{`use strict; my Carp $s;`, true, ""},
		{`my Carp $s; use strict;`, false, ""},
		{`use bytes; my Carp $s;`, false, ""},
		{`sub foo {} foo % 2;`, true, ""},
		{`sub foo {} foo * 2;`, true, ""},
		{`sub foo () {1} my $x = foo * 2 % 3;`, true, ""},
		{`sub foo {} foo %2;`, true, ""},
	} {
		inc := load.INC{Include: []string{dir}}
		if perlOnly.FindString(c.src) == "" {
			inc.Known = true // dir is the whole @INC, so perl's Can't locate is the chart's
		}
		res := load.LoadINC([]byte(c.src+"\n"), inc)
		f, ref := forest.Parse(tab, []byte(c.src+"\n"), res.Scope())
		accepts := f != nil && res.Error == nil
		switch {
		case accepts == c.perl:
			if c.refused != "" {
				t.Errorf("%s: read as perl does, though listed as refused: %s", c.src, why[c.refused])
			}
		case accepts && len(res.Unread) == 0:
			t.Errorf("%s: accepted with no gap, which perl refuses", c.src)
		case !accepts && (why[c.refused] == "" || len(res.Unread) == 0 && c.refused != "hash"):
			t.Errorf("%s: refused, which perl accepts: %+v %+v", c.src, ref, res.Error)
		}
	}
}
