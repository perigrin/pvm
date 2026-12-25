// ABOUTME: The loader against perl 5.42.0 where it once stated a fact perl contradicts: pragma location and version,
// ABOUTME: a loaded module's subs in another package and their prototypes, and a file the chart's own parse refuses.

package load

import "testing"

// pragmaFiles are modules each row may load: T3 and T4 put a sub in main by use subs and by a sub statement, T9 defines
// main::foo with an empty prototype, and T exports a sub named time. nd/M.pm uses strict and V.pm uses subs 99, each
// exporting one sub with a prototype.
var pragmaFiles = map[string]string{
	"Dies.pm": "package Dies;\nsub import { die \"no thanks\\n\" }\n1;\n",
	"T3.pm":   "package T3; package main; use subs qw(foo); 1;\n",
	"T4.pm":   "package T4; package main; sub foo {} 1;\n",
	"T9.pm":   "package T9; sub main::foo() {1} 1;\n",
	"T.pm":    "package T;\nuse Exporter \"import\";\nour @EXPORT = qw(time);\nsub time { 1 }\n1;\n",
	"nd/M.pm": "package M; use strict; use Exporter \"import\"; our @EXPORT = qw(mf); sub mf($) {1} 1;\n",
	"V.pm":    "package V; use subs 99 qw(vv); use Exporter \"import\"; our @EXPORT = qw(vf); sub vf($) {1} 1;\n",
}

// TestLoaderPragmaFollowsPerl: each row is perl 5.42.0's answer, measured with the files of pragmaFiles, and the loader
// gives that fact or a loader gap.
func TestLoaderPragmaFollowsPerl(t *testing.T) {
	dir := modules(t, pragmaFiles)
	modulesOnly := INC{Include: []string{dir}}
	pragmasKnown := known(dir, perlLib)
	rows := []struct {
		name, src string
		inc       INC
		// err is perl's compile error, "" for none; gap a module with an unread record at the use, "" for none
		err, gap string
		// decl is a name the module mod declares in main with proto, "" for none
		decl, mod, proto string
	}{
		// 1. a pragma the loader reads natively is still searched for where the whole @INC is known
		{name: "subs not on a known @INC", src: "BEGIN{@INC=()} use subs qw(foo);", inc: modulesOnly,
			err: "Can't locate subs.pm in @INC (you may need to install the subs module) (@INC entries checked:)"},
		{name: "strict not on a known @INC", src: "BEGIN{@INC=()} use strict;", inc: modulesOnly,
			err: "Can't locate strict.pm in @INC (you may need to install the strict module) (@INC entries checked:)"},
		{name: "warnings not on a known @INC", src: "BEGIN{@INC=()} use warnings;", inc: modulesOnly,
			err: "Can't locate warnings.pm in @INC (you may need to install the warnings module) (@INC entries checked:)"},
		{name: "feature not on a known @INC", src: "BEGIN{@INC=()} use feature 'say';", inc: modulesOnly,
			err: "Can't locate feature.pm in @INC (you may need to install the feature module) (@INC entries checked:)"},
		{name: "subs on a known @INC", src: "use subs qw(foo);", inc: pragmasKnown, decl: "foo", mod: "subs"},
		// perl dies loading M: "Can't locate strict.pm ... at nd/M.pm line 1 ... Compilation failed in require"; the
		// loader keeps M's export and makes its use a gap, as it does for any module M cannot locate
		{name: "strict not on a known @INC in a loaded module", src: "BEGIN { @INC = (\"" + dir + "/nd\") } use M; mf 1, 2;",
			inc: modulesOnly, gap: "M", decl: "mf", mod: "M", proto: "($)"},
		// 2. a pragma's version is checked against its $VERSION
		{name: "subs version too high", src: "use subs 99 qw(foo);", inc: pragmasKnown,
			err: "subs version 99 required--this is only version 1.04"},
		{name: "strict version too high", src: "use strict 99;", inc: pragmasKnown,
			err: "strict version 99 required--this is only version 1.14"},
		{name: "strict decimal version too high", src: "use strict 1.14_01;", inc: pragmasKnown,
			err: "strict version 1.1401 required--this is only version 1.14"},
		{name: "strict version held", src: "use strict 1.0;", inc: pragmasKnown},
		{name: "subs version held", src: "use subs 1.04 qw(foo);", inc: pragmasKnown, decl: "foo", mod: "subs"},
		{name: "subs version not compared", src: "use subs 99 qw(foo);", inc: modulesOnly, gap: "subs"},
		// perl dies loading V: "subs version 99 required--this is only version 1.04 at V.pm line 1 ... Compilation
		// failed in require"
		{name: "subs version too high in a loaded module", src: "use V;", inc: pragmasKnown, gap: "V", decl: "vf", mod: "V", proto: "($)"},
		{name: "strict v-string not compared", src: "use strict v99;", inc: pragmasKnown, gap: "strict"},
		// 3. a sub a loaded module defines in the caller's package is declared there
		{name: "use subs in main in a module", src: "use T3; foo 1, 2;", inc: modulesOnly, decl: "foo", mod: "T3"},
		{name: "sub in main in a module", src: "use T4; foo 1, 2;", inc: modulesOnly, decl: "foo", mod: "T4"},
		// 4. use subs keeps the prototype a loaded module gave the sub
		{name: "use subs after a module's main::foo()", src: "use T9; use subs qw(foo); foo 1;", inc: modulesOnly,
			decl: "foo", mod: "subs", proto: "()"},
		// 5. a file the chart refuses has its uses before the refused byte read, and perl's error at one of them, and
		// each later use as a gap; perl compiles the first two, and reports the last one's syntax error
		{name: "use subs time", src: "use subs qw(time); time(1, 2);", inc: modulesOnly, decl: "time", mod: "subs"},
		{name: "exported time", src: "use T; time(1,2);", inc: modulesOnly, decl: "time", mod: "T"},
		{name: "missing before a syntax error", src: "use Missing; my $x = 1 +;", inc: known(perlLib),
			err: "Can't locate Missing.pm in @INC (you may need to install the Missing module) (@INC entries checked: " + perlLib + ")"},
		{name: "missing in a sub open at a syntax error", src: "sub f { use Missing; my $x = 1 +; }", inc: known(perlLib),
			err: "Can't locate Missing.pm in @INC (you may need to install the Missing module) (@INC entries checked: " + perlLib + ")"},
		{name: "missing in a BEGIN block before a syntax error", src: "BEGIN { require Missing; } my $x = 1 +;", inc: known(perlLib),
			err: "Can't locate Missing.pm in @INC (you may need to install the Missing module) (@INC entries checked: " + perlLib + ")"},
		{name: "strict version too high before a syntax error", src: "use strict 99; my $x = 1 +;", inc: pragmasKnown,
			err: "strict version 99 required--this is only version 1.14"},
		{name: "a missing base class before a syntax error", src: "use feature \"class\"; no warnings; class Foo :isa(Missing) { } my $x = 1 +;", inc: known(perlLib),
			err: "Can't locate Missing.pm in @INC (you may need to install the Missing module) (@INC entries checked: " + perlLib + ")"},
		{name: "a missing base class of a class open at a syntax error", src: "use feature \"class\"; no warnings; class Foo :isa(Missing) { my $x = 1 +; }", inc: known(perlLib),
			err: "Can't locate Missing.pm in @INC (you may need to install the Missing module) (@INC entries checked: " + perlLib + ")"},
		{name: "a missing base class in a file read twice", src: "use feature \"class\"; no warnings; use feature \"isa\"; class Foo :isa(Missing) { } BEGIN { require feature; feature->unimport(\"isa\") } isa(1);", inc: known(perlLib),
			err: "Can't locate Missing.pm in @INC (you may need to install the Missing module) (@INC entries checked: " + perlLib + ")"},
		{name: "missing before a for my the file dies in", src: "use Missing; for my $x 1 { }", inc: known(perlLib),
			err: "Can't locate Missing.pm in @INC (you may need to install the Missing module) (@INC entries checked: " + perlLib + ")"},
		{name: "missing before a foreach my the file dies in", src: "use Missing; foreach my $x foo { }", inc: known(perlLib),
			err: "Can't locate Missing.pm in @INC (you may need to install the Missing module) (@INC entries checked: " + perlLib + ")"},
		{name: "missing before a for my in a sub", src: "sub f { use Missing; for my ($x, $y) 1 { } }", inc: known(perlLib),
			err: "Can't locate Missing.pm in @INC (you may need to install the Missing module) (@INC entries checked: " + perlLib + ")"},
		{name: "missing before a format the file dies in", src: "use Missing; format STDOUT 1;", inc: known(perlLib),
			err: "Can't locate Missing.pm in @INC (you may need to install the Missing module) (@INC entries checked: " + perlLib + ")"},
		// perl reads what follows the attribute before it looks for the class
		{name: "a base class at the syntax error", src: "use feature \"class\"; no warnings; class Foo :isa(Missing) +;", inc: known(perlLib), gap: "class"},
		{name: "a base class after a syntax error", src: "use feature \"class\"; no warnings; my $x = 1 +; class Foo :isa(Missing) { }", inc: known(perlLib), gap: "class"},
		{name: "missing after a syntax error", src: "my $x = 1 +; use Missing;", inc: known(perlLib), gap: "Missing"},
		// perl dies in the import, which the loader does not run
		{name: "an import that dies before a syntax error", src: "use Dies; my $x = 1 +;", inc: modulesOnly, gap: "Dies"},
	}
	for _, row := range rows {
		res := LoadINC([]byte(row.src), row.inc)
		switch {
		case row.err != "":
			if res.Error == nil || res.Error.Message != row.err {
				t.Errorf("%s: %q: error %+v, want %q", row.name, row.src, res.Error, row.err)
			}
			continue
		case res.Error != nil:
			t.Errorf("%s: %q: error %+v, want none", row.name, row.src, res.Error)
			continue
		}
		us := unread(res, row.gap)
		if row.gap == "" && len(res.Unread) != 0 || row.gap != "" && len(us) != 1 {
			t.Errorf("%s: %q: unread %+v, want a gap for %q alone", row.name, row.src, res.Unread, row.gap)
		}
		if row.gap != "" && row.decl == "" && len(res.Decls) != 0 {
			t.Errorf("%s: %q: declarations %+v, want none beside a gap", row.name, row.src, res.Decls)
		}
		if row.decl == "" {
			continue
		}
		var got []Decl
		for _, d := range decls(res, row.decl) {
			if d.Module == row.mod {
				got = append(got, d)
			}
		}
		if len(got) != 1 || got[0].Package != "main" || !got[0].PrototypeKnown || got[0].Prototype != row.proto {
			t.Errorf("%s: %q: %s from %s %+v, want one in main with prototype %q; all %+v", row.name, row.src, row.decl, row.mod, got, row.proto, res.Decls)
		}
	}
}

// TestLoaderAutouseSubs: loading autouse defines its own subs and those of the warnings it loads.
func TestLoaderAutouseSubs(t *testing.T) {
	res := Load([]byte("use autouse Nope => 'f';\n"))
	for name, proto := range map[string]string{"autouse::croak": "", "autouse::vet_import": "($)", "warnings::enabled": "",
		"warnings::fatal_enabled": "", "warnings::fatal_enabled_at_level": ""} {
		if ds := definedAs(res, name); len(ds) != 1 || !ds[0].PrototypeKnown || ds[0].Prototype != proto {
			t.Errorf("%s: %+v, want it defined with prototype %q", name, ds, proto)
		}
	}
}

// TestLoaderPragmaLocatedWhenINCUnknown: where the whole @INC is not known, strict is located with no strict.pm found,
// as before: no perl resolved, or a perl resolved and an @INC entry computed.
func TestLoaderPragmaLocatedWhenINCUnknown(t *testing.T) {
	for _, row := range []struct {
		src string
		inc INC
	}{
		{"use strict;\n", INC{}},
		{"use strict;\n", INC{Include: []string{t.TempDir()}}},
		{"my $d;\nBEGIN { unshift @INC, $d }\nuse strict;\n", known(t.TempDir())},
	} {
		res := LoadINC([]byte(row.src), row.inc)
		if res.Error != nil || len(res.Unread) != 0 || len(res.Refused) != 0 {
			t.Errorf("%q under %+v: error %+v, unread %+v, refused %+v, want none", row.src, row.inc, res.Error, res.Unread, res.Refused)
		}
	}
}

// TestLoaderVersionNumberAsPerl: a number after the module is its version only where perl 5.42.0 reads one: a leading
// digit, no exponent or radix. `use strict .5;`, `1e3` and `0x10` are each "Unknown 'strict' tag(s)", an import list,
// where `use strict 0.5;`, `01`, `00`, `0_1` and `1.14_01` are versions (`use strict 007;` is "strict version 7
// required"). An octal version ends at a dot: `use Foo 01.14;` calls Foo->VERSION(1) and Foo->import(0.14).
func TestLoaderVersionNumberAsPerl(t *testing.T) {
	for src, want := range map[string]string{
		"use strict .5;": "", "use strict 01.14;": "01", "use strict 1e3;": "", "use strict 0x10;": "",
		"use strict 00.5;": "00",
		"use strict 0.5;":  "0.5", "use strict 1.14_01;": "1.14_01", "use strict 99;": "99",
		"use strict 01;": "01", "use strict 00;": "00", "use strict 0_1;": "0_1", "use strict 007;": "007",
		"use strict v0;": "v0", "use strict v1x;": "",
	} {
		if u := scan([]byte(src)).uses; len(u) != 1 || u[0].version != want {
			t.Errorf("%q: uses %+v, want version %q", src, u, want)
		}
	}
}
