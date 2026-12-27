// ABOUTME: Which modules not found are perl's Can't locate, and which a gap: after an import that may have changed @INC
// ABOUTME: or %INC or ended the program, and by a path of their own. Each case is perl 5.42.0's.

package load

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// perl5420 is perl 5.42.0's @INC of its own, and the perl where it is installed.
const perl5420 = "/opt/perl-5.42.0"

func perlOwn() []string {
	lib := perl5420 + "/lib/5.42.0"
	return []string{lib + "/x86_64-linux-thread-multi", lib}
}

// missModules are what TestMissAfterImport's programs use; DIR is the directory they are in.
var missModules = map[string]string{
	"lib/relative.pm":  "package lib::relative;\nsub import { shift; require lib; lib->import(map \"DIR/$_\", @_) }\n1;\n",
	"hid/Hid.pm":       "package Hid;\n1;\n",
	"Front.pm":         "package Front;\nsub import { unshift @INC, 'DIR/hid' }\n1;\n",
	"Local.pm":         "package Local;\nsub import { my $class = shift; $class->_add(@_) }\nsub _add { push @INC, 'DIR/hid' }\n1;\n",
	"Far.pm":           "package Far;\nuse Front ();\nsub import { Front->import }\n1;\n",
	"FarSub.pm":        "package FarSub;\nuse FarAdd;\nsub import { far_add() }\n1;\n",
	"FarAdd.pm":        "package FarAdd;\nuse Exporter 'import';\nour @EXPORT = 'far_add';\nsub far_add { push @INC, 'DIR/hid' }\n1;\n",
	"Kid.pm":           "package Kid;\nuse parent 'Front';\n1;\n",
	"Super.pm":         "package Super;\nour @ISA = ('Front');\nuse Front ();\nsub import { my $c = shift; $c->SUPER::import(@_) }\n1;\n",
	"Str.pm":           "package Str;\nsub import { eval \"unshift \\@INC, 'DIR/hid'\" }\n1;\n",
	"Ref.pm":           "package Ref;\nmy $f = sub { unshift @INC, 'DIR/hid' };\nsub import { $f->() }\n1;\n",
	"Un.pm":            "package Un;\nsub unimport { unshift @INC, 'DIR/hid' }\n1;\n",
	"My/B.pm":          "package My::B;\n$INC{'My/B/Inner.pm'} = __FILE__;\npackage My::B::Inner;\nsub import { no strict 'refs'; *{caller() . '::inn'} = sub { 1 } }\n1;\n",
	"My/C.pm":          "package My::C;\nmy $m = 'My/C/Inner.pm';\n$INC{$m} = __FILE__;\n1;\n",
	"Test/Requires.pm": "package Test::Requires;\nsub import { shift; for (@_) { eval \"require $_; 1\" or do { print \"1..0 # SKIP\\n\"; exit 0 } } }\n1;\n",
	"Quits.pm":         "package Quits;\nsub import { exit }\n1;\n",
	"Quiet.pm":         "package Quiet;\nuse Exporter 'import';\nour @EXPORT = 'q1';\nsub q1 { exit }\n1;\n",
	"Own.pm":           "package Own;\nuse Carp;\nsub import { my ($class, %o) = @_; croak 'no' if $o{no}; strict->import; my $n = caller; no strict 'refs'; *{\"${n}::own\"} = \\&own; $class->_note($n) }\nsub own { unshift @INC, 'x' }\nsub _note { my ($c, $n) = @_; return scalar @INC }\n1;\n",
	"Reads.pm":         "package Reads;\nsub import { for my $d (@INC) { return if -e \"$d/x\" } my $f = $INC{'Reads.pm'}; }\n1;\n",
	"Broken.pm":        "package Broken;\nsub f { 1 +* }\n1;\n",
	"QuietKid.pm":      "package QuietKid;\nuse parent 'Own';\n1;\n",
}

// missCases are programs that use a module the loader does not find, and whether perl 5.42.0 misses it.
var missCases = []struct {
	src    string
	misses bool
}{
	{"use lib::relative 'hid'; use Hid;", false},
	{"use Front; use Hid;", false},
	{"BEGIN { require Front; Front->import } use Hid;", false},
	{"use Local; use Hid;", false},
	{"use Far; use Hid;", false},
	{"use FarSub; use Hid;", false},
	{"use Kid; use Hid;", false},
	{"use Super; use Hid;", false},
	{"use Str; use Hid;", false},
	{"use Ref; use Hid;", false},
	{"no Un; use Hid;", false},
	{"use if $^O ne 'none', 'Front'; use Hid;", false},
	{"use My::B; use My::B::Inner; inn(1);", false},
	{"use My::C; use My::C::Inner;", false},
	{"use Test::Requires 'Gone'; use Gone;", false},
	{"use Quits; use Gone;", false},
	{"use Broken; use Gone;", false}, // a syntax error of its own
	{"use Test::More skip_all => 'x'; use Gone;", false},
	{"use Test::More ($^O ? (skip_all => 'x') : ()); use Gone;", false},
	{"my @p; BEGIN { @p = (skip_all => 'x') } use Test::More @p; use Gone;", false},
	{"my $x; use if $x, 'Nowhere'; use Gone;", true},
	// an import that does none of it, or is not called, leaves the miss an error
	{"use Front (); use Hid;", true},
	{"use Un; use Hid;", true},
	{"use My::B; use Gone;", true},
	{"use Quiet; use Gone;", true},
	{"use Own; use Gone;", true},
	{"use QuietKid; use Gone;", true},
	{"use Reads; use Gone;", true},
	{"use overloading; no overloading '<=>'; use Gone;", true},
	{"use Test::More; use Gone;", true},
	{"use Test::More tests => 1; use Gone;", true},
	{"my $n; BEGIN { $n = 3 } use Test::More tests => $n; use Gone;", true},
	{"use strict; use warnings; use Carp; use List::Util 'sum'; use Gone;", true},
}

// writeMiss writes missModules and gives their directory.
func writeMiss(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range missModules {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(strings.ReplaceAll(src, "DIR", dir)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestMissAfterImport: a module not found is perl's Can't locate only where no import before it may have changed @INC or
// %INC or ended the program, and a gap after one that may; cached and uncached alike.
func TestMissAfterImport(t *testing.T) {
	if _, err := os.Stat(perlOwn()[1]); err != nil {
		t.Skip("perl 5.42.0's library is not there: ", err)
	}
	inc := INC{Include: []string{writeMiss(t)}, Default: perlOwn(), Known: true, Version: "5.042000"}
	cache := NewModuleCache()
	for _, c := range missCases {
		for _, l := range []struct {
			name string
			load func([]byte, INC) *Result
		}{{"uncached", LoadINC}, {"cached", cache.LoadINC}, {"cached again", cache.LoadINC}} {
			if r := l.load([]byte(c.src), inc); (r.Error != nil) != c.misses {
				t.Errorf("%s, %s: error %+v, unread %+v; perl misses it: %v", c.src, l.name, r.Error, r.Unread, c.misses)
			}
		}
	}
}

// TestAbsolutePathWithNoINC: an absolute path is read, and is perl's Can't locate where it is not there, with no perl
// resolved and @INC empty.
func TestAbsolutePathWithNoINC(t *testing.T) {
	p := filepath.Join(modules(t, map[string]string{"test.pl": "sub tst ($$) { 1 }\n1;\n"}), "test.pl")
	if r := LoadINC([]byte("BEGIN { require '"+p+"' }"), INC{}); r.Error != nil || len(decls(r, "tst")) != 1 {
		t.Errorf("error %+v, unread %+v, decls %+v; want tst", r.Error, r.Unread, r.Decls)
	}
	if r := LoadINC([]byte("BEGIN { require '"+p+".pl' }"), INC{}); r.Error == nil || r.Error.Message != "Can't locate "+p+".pl" {
		t.Errorf("error %+v; want Can't locate %s.pl", r.Error, p)
	}
}

// TestIncEntryOfAModule: a module that writes $INC{'My/B/Inner.pm'} at its top level puts My::B::Inner there, whose
// import, compiled below the write, is the one a later use runs.
func TestIncEntryOfAModule(t *testing.T) {
	r := LoadINC([]byte("use My::B; use My::B::Inner; inn(1);"), INC{Include: []string{writeMiss(t)}, Known: true, Version: "5.042000"})
	if i := slices.IndexFunc(r.Unread, func(u Unread) bool { return u.Module == "My::B::Inner" }); r.Error != nil || i < 0 ||
		strings.Contains(r.Unread[i].Reason, notFound) {
		t.Errorf("error %+v, unread %+v; want My::B::Inner's own import, not read", r.Error, r.Unread)
	}
}

// TestMissPerl: missCases hold what perl 5.42.0 -c says.
func TestMissPerl(t *testing.T) {
	perl := perl5420 + "/bin/perl"
	if _, err := os.Stat(perl); err != nil {
		t.Skip("perl 5.42.0 is not there: ", err)
	}
	dir := writeMiss(t)
	for _, c := range missCases {
		cmd := exec.Command(perl, "-I"+dir, "-c", "-e", c.src)
		cmd.Env = []string{"PATH=/usr/bin:/bin"}
		out, err := cmd.CombinedOutput()
		if missed := err != nil && strings.Contains(string(out), "Can't locate"); missed != c.misses || !missed && err != nil && !strings.Contains(string(out), "syntax error") {
			t.Errorf("%s: perl says %v, %s; want a miss: %v", c.src, err, out, c.misses)
		}
	}
}

// TestLoaderRequiresByPath: a file named by ./, ../ or an absolute path is read as it stands, a `..` inside another name
// from each @INC entry; one not there is perl's Can't locate where the working directory is perl's, and a gap where the
// caller does not know it. perl 5.42.0's messages, from w.
func TestLoaderRequiresByPath(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"t/test.pl": "sub tst ($$) { 1 }\n1;\n", "x/setup.pl": "unshift @INC, '" + dir + "/hid';\n1;\n", "hid/Hid.pm": "package Hid;\n1;\n", "w/in/a.pl": "1;\n",
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w := filepath.Join(dir, "w")
	const gap = "gap"
	noDir := "Can't locate nodir/../../t/test.pl in @INC"
	if runtime.GOOS == "windows" {
		noDir = "" // Windows takes nodir/.. out of the path before it opens the file, so it finds the file without a nodir
	}
	for _, c := range []struct{ src, known, unknown string }{ // the error from w known as perl's directory, and not
		{`BEGIN { require "../t/test.pl" } tst 1, 2;`, "", ""},
		{`BEGIN { require "DIR/t/test.pl" } tst 1, 2;`, "", ""},
		{`BEGIN { require "in/../../t/test.pl" } tst 1, 2;`, "", ""},
		{`BEGIN { do "../x/setup.pl" } use Hid;`, "", ""},
		{`BEGIN { require "../t/nope.pl" }`, "Can't locate ../t/nope.pl", gap},
		{`BEGIN { require "./a.pl" }`, "Can't locate ./a.pl", gap}, // in/a.pl is there, and @INC is not searched for it
		{`BEGIN { require "/nope/x.pl" }`, "Can't locate /nope/x.pl", "Can't locate /nope/x.pl"},
		{`BEGIN { require "nodir/../../t/test.pl" }`, noDir, noDir},
		{`BEGIN { do "../x/nope.pl" } use Hid;`, "Can't locate Hid.pm in @INC", gap},
	} {
		for _, k := range []struct{ cwd, want string }{{w, c.known}, {"", c.unknown}} {
			if k.cwd == "" {
				t.Chdir(w)
			}
			src := strings.ReplaceAll(c.src, "DIR", dir)
			r := LoadINC([]byte(src), INC{Include: []string{w, filepath.Join(w, "in")}, Known: true, Version: "5.042000", Cwd: k.cwd})
			got := ""
			if r.Error != nil {
				got = r.Error.Message
			} else if len(r.Unread) > 0 {
				got = gap
			}
			if k.want == "" && got != "" || !strings.HasPrefix(got, k.want) {
				t.Errorf("%s, from %q: %q, unread %+v; want %q", src, k.cwd, got, r.Unread, k.want)
			}
		}
	}
}
