// ABOUTME: Tests of which package a sub is in that a loaded file's own statements bring in, by require or import.
// ABOUTME: The package is the one in force at the statement, or the loading one's where the file names none.
package load

import (
	"testing"

	"tamarou.com/pvm/internal/chart/recognize"
)

// broughtIn are files whose top level or BEGIN blocks require or import a sub f.
var broughtIn = map[string]string{
	"h.pl":   `sub f ($$) { 1 } 1;`,
	"Ex.pm":  `package Ex; use Exporter 'import'; our @EXPORT = 'f'; sub f ($$) { 1 } 1;`,
	"Pr.pm":  `package Pr; package P; require './h.pl'; 1;`,
	"Pb.pm":  `package Pb; { package P; require './h.pl'; } 1;`,
	"Pi.pm":  `package Pi; { package P; require Ex; Ex->import; } 1;`,
	"Pe.pm":  `package Pe; package P; eval { require Ex; Ex->import; 1 }; 1;`,
	"Zr.pm":  `package Zr; require './h.pl'; 1;`,
	"Zi.pm":  `package Zi; require Ex; Ex->import; 1;`,
	"r.pl":   `require './h.pl'; 1;`,
	"i.pl":   `require Ex; Ex->import; 1;`,
	"u.pl":   `use Ex; 1;`,
	"b.pl":   `BEGIN { require './h.pl' } 1;`,
	"bi.pl":  `BEGIN { require Ex; Ex->import } 1;`,
	"m.pl":   `package main; use Ex; 1;`,
	"mr.pl":  `package main; require './h.pl'; 1;`,
	"p.pl":   `package P; use Ex; 1;`,
	"np.pm":  `use Ex; 1;`,
	"dyn.pl": `no strict 'refs'; *{"P::$_"} = sub ($$) { 1 } for 'f'; 1;`,
	"Dyn.pm": `package Dyn; sub import { no strict 'refs'; *{"P::$_"} = sub ($$) { 1 } for 'f' } 1;`,
	"Ud.pm":  `package Ud; package P; require './dyn.pl'; 1;`,
	"Ui.pm":  `package Ui; package P; require Dyn; Dyn->import; 1;`,
	"Uc.pm":  `package Uc; package P; my $f = './h.pl'; require $f; 1;`,
}

// TestLoaderBroughtInPackages: a sub that a loaded file's own statement requires or imports is in the package in force
// there, whatever the file is called, and under no package statement in the one that loads the file; a call before it,
// or one in the file that requires it as it runs, is refused. perl 5.42.0 -c accepts and refuses the same. Where a
// file or an import on the way is not read the word is taken as its sub, with a gap, or the
// program is refused with one, which its caller reports in place of an error. Each is loaded with one cache
// through them all, which gives what a load without it does.
func TestLoaderBroughtInPackages(t *testing.T) {
	inc := inDir(modules(t, broughtIn))
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	cache := NewModuleCache()
	for want, srcs := range map[string][]string{
		"accepted": {
			`use Pr; P::f 1, 2;`,
			`use Pr; package P; f 1, 2;`,
			`use Pr; package P; f(1, 2);`,
			`use Pb; P::f 1, 2;`,
			`use Pb; package P; f 1, 2;`,
			`use Pb; package P; f(1, 2);`,
			`use Pi; P::f 1, 2;`,
			`use Pi; package P; f 1, 2;`,
			`use Pi; package P; f(1, 2);`,
			`use Pe; package P; f(1, 2);`,
			`use Zr; Zr::f 1, 2;`,
			`use Zr; package Zr; f 1, 2;`,
			`use Zr; package Zr; f(1, 2);`,
			`use Zi; Zi::f 1, 2;`,
			`use Zi; package Zi; f 1, 2;`,
			`use Zi; package Zi; f(1, 2);`,
			`use Ud; package P; f(1, 2);`,
			`use Ui; package P; f(1, 2);`,
			`use Uc; package P; f(1, 2);`,
			`package R; BEGIN { require './r.pl' } package R; f 1, 2;`,
			`BEGIN { require './r.pl' } f 1, 2;`,
			`package R; BEGIN { require './i.pl' } package R; f 1, 2;`,
			`BEGIN { require './i.pl' } f 1, 2;`,
			`package R; BEGIN { require './u.pl' } package R; f 1, 2;`,
			`BEGIN { require './u.pl' } f 1, 2;`,
			`package R; BEGIN { require './b.pl' } package R; f 1, 2;`,
			`BEGIN { require './b.pl' } f 1, 2;`,
			`package R; BEGIN { require './bi.pl' } package R; f 1, 2;`,
			`BEGIN { require './bi.pl' } f 1, 2;`,
			`package R; BEGIN { require './m.pl' } package main; f 1, 2;`,
			`BEGIN { require './m.pl' } f 1, 2;`,
			`package R; BEGIN { require './mr.pl' } package main; f 1, 2;`,
			`BEGIN { require './mr.pl' } f 1, 2;`,
			`package R; BEGIN { require './p.pl' } package P; f 1, 2;`,
			`package R; use np; f 1, 2;`,
		},
		"accepted with a gap": {
			`use Pe; P::f 1, 2;`,
			`use Pe; package P; f 1, 2;`,
			`use Ud; P::f 1, 2;`,
			`use Ui; P::f 1, 2;`,
			`use Uc; P::f 1, 2;`,
			`use Uc; package P; f 1, 2;`,
		},
		"refused with a gap": {
			`use Ud; package P; f 1, 2;`,
			`use Ui; package P; f 1, 2;`,
		},
		"refused": {
			`use Pr; Pr::f 1, 2;`,
			`use Pb; Pb::f 1, 2;`,
			`use Pi; Pi::f 1, 2;`,
			`P::f 1, 2; use Pr;`,
			`package R; BEGIN { require './r.pl' } package main; f 1, 2;`,
			`package R; BEGIN { require './r.pl' } package P; f 1, 2;`,
			`package R; BEGIN { require './i.pl' } package main; f 1, 2;`,
			`package R; BEGIN { require './i.pl' } package P; f 1, 2;`,
			`package R; BEGIN { require './u.pl' } package main; f 1, 2;`,
			`package R; BEGIN { require './u.pl' } package P; f 1, 2;`,
			`package R; BEGIN { require './b.pl' } package main; f 1, 2;`,
			`package R; BEGIN { require './b.pl' } package P; f 1, 2;`,
			`package R; BEGIN { require './bi.pl' } package main; f 1, 2;`,
			`package R; BEGIN { require './bi.pl' } package P; f 1, 2;`,
			`package R; BEGIN { require './m.pl' } package R; f 1, 2;`,
			`package R; BEGIN { require './m.pl' } package P; f 1, 2;`,
			`package R; BEGIN { require './mr.pl' } package R; f 1, 2;`,
			`package R; BEGIN { require './mr.pl' } package P; f 1, 2;`,
			`package R; BEGIN { require './p.pl' } package R; f 1, 2;`,
			`package R; BEGIN { require './p.pl' } package main; f 1, 2;`,
			`BEGIN { require './p.pl' } f 1, 2;`,
			`package R; use np; package main; f 1, 2;`,
			`package R; f 1, 2; BEGIN { require './u.pl' }`,
			`package P; require './h.pl'; f 1, 2;`,
			`package P; f 1, 2; require './h.pl';`,
			`package P; require Ex; Ex->import; f 1, 2;`,
		},
	} {
		for _, src := range srcs {
			res := cache.LoadINC([]byte(src+"\n"), inc)
			sameResult(t, src, res, LoadINC([]byte(src+"\n"), inc))
			gaps := len(res.Unread)
			f, _ := res.Parse(tab, []byte(src+"\n"))
			verdict := "accepted"
			switch {
			case f == nil && gaps > 0:
				verdict = "refused with a gap"
			case f == nil:
				verdict = "refused"
			case len(res.Unread) > gaps:
				verdict = "accepted with a gap"
			}
			if verdict != want {
				t.Errorf("%s: %s, want it %s; unread %+v", src, verdict, want, res.Unread)
			}
		}
	}
}
