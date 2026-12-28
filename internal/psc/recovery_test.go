// ABOUTME: Tests what psc check reports of a file past a syntax error
// ABOUTME: Holds the blanked text's names, the limits, odd inputs and files broken at random to what recovery promises
package psc

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// recoveryChecker is a checker with the modules in lib on an @INC that is not known in full.
func recoveryChecker(t *testing.T, lib map[string]string) *chartChecker {
	t.Helper()
	dir := t.TempDir()
	for name, src := range lib {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644))
	}
	return &chartChecker{inc: load.INC{Include: []string{dir}}, indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
}

// reported is what check reports of src, a line each.
func reported(t *testing.T, k *chartChecker, src string) []string {
	t.Helper()
	diags, err := k.check("main.pl", []byte(src))
	require.NoError(t, err, "%q", src)
	var out []string
	for _, d := range diags {
		out = append(out, strings.TrimSpace(strings.SplitN(infer.FormatDiagnostic("main.pl", []byte(src), d), "\n", 2)[0]))
	}
	return out
}

const undefSum = "my $u = undef;\nmy $y = $u + 1;\n"

// TestCheckPastSyntaxError: what is wrong elsewhere in a file is reported beside its first syntax error, which keeps
// its place, words and severity and says what was not checked.
func TestCheckPastSyntaxError(t *testing.T) {
	const wrong = `: error: left operand of "+": expected Num, got Undef [coercion-mismatch]`
	k := recoveryChecker(t, map[string]string{
		"Dyn.pm": "package Dyn;\nsub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\nsub names { 'a' }\n1;\n",
	})
	for _, c := range []struct {
		src  string
		want []string
	}{
		{undefSum + "my $x = ;\n", []string{"2:9" + wrong, "3:9: error: syntax error: `;` cannot follow `=` here; line 3 was not checked [syntax]"}},
		{"my $x = ;\n" + undefSum, []string{"1:9: error: syntax error: `;` cannot follow `=` here; line 1 was not checked [syntax]", "3:9" + wrong}},
		// the statement after it is read whole, though perl stops there
		{"foo(1,\n" + undefSum, []string{"2:14: error: syntax error: `;` cannot follow `undef` here, and the `(` opened on line 1 is still open; line 1 was not checked [syntax]", "3:9" + wrong}},
		{"sub f {\n    my $x = ;\n    my $u = undef;\n    return $u + 1;\n}\n", []string{"2:13: error: syntax error: `;` cannot follow `=` here; line 2 was not checked [syntax]", "4:12" + wrong}},
		{"sub f {\n    my ($n) = @_;\n    if ($n) {\n        print 1;\n}\n\n" + undefSum, []string{
			"9:1: error: syntax error: the code ends after `;`, and the `{` opened on line 1 is still open; the rest was checked as if a `}` stood at the end of line 4 [syntax]", "8:9" + wrong}},
		{"sub f {\n    1;\n}\n}\n" + undefSum, []string{"4:1: error: syntax error: `}` closes nothing: no bracket is open here; the rest was checked as if this `}` were not here [syntax]", "6:9" + wrong}},
		{"my $x = \"abc;\n" + undefSum + "print \"a b c\";\n", []string{"4:13: error: syntax error: what starts with `\";...` here has no end; line 1 was not checked, and nothing else after line 1 was [syntax]"}}, // the quote may end where it seems to
		// a note stays one
		{"use Dyn;\nmy $x = foo 1, 2;\n" + undefSum, []string{
			"2:9: info: psc cannot tell what `foo` is; it may come from Dyn, which psc cannot read in full [unread-import]", "4:9" + wrong}},
	} {
		got := reported(t, k, c.src)
		var want []string
		for _, w := range c.want {
			want = append(want, "main.pl:"+w)
		}
		assert.ElementsMatch(t, want, got, "%q", c.src)
	}
}

// TestSyntaxErrorBeforeOthersOfItsPlace: of two errors at one byte, the syntax error comes first, in the editor too.
func TestSyntaxErrorBeforeOthersOfItsPlace(t *testing.T) {
	const src = "my $u = undef;\nopen(my $\nprint $u + 1;\n"
	got := reported(t, recoveryChecker(t, nil), src)
	require.Len(t, got, 2)
	assert.Contains(t, got[0], "[syntax]")
	at := func(s string) string { return strings.SplitN(s, ": ", 2)[0] }
	assert.Equal(t, at(got[0]), at(got[1]), "control: one place")
	_, diags := openBroken(t, src)
	require.Len(t, diags, 2)
	assert.Equal(t, CodeSyntax, diags[0].Code)
}

// TestLaterSyntaxErrorIsNote: a second syntax error is a note, and what a repair causes is none.
func TestLaterSyntaxErrorIsNote(t *testing.T) {
	k := recoveryChecker(t, nil)
	got := reported(t, k, "my $x = ;\nmy $u = undef;\nprint 1;\nmy $z = 1 1;\nmy $y = $u + 1;\n")
	assert.Equal(t, []string{
		"main.pl:1:9: error: syntax error: `;` cannot follow `=` here; lines 1 and 4 were not checked [syntax]",
		"main.pl:4:11: info: this may be another syntax error: `1` cannot follow `1` here [syntax]",
		`main.pl:5:9: error: left operand of "+": expected Num, got Undef [coercion-mismatch]`,
	}, got)
	for _, src := range []string{
		"if ($x {\n    print 1;\n}\nelse {\n    print 2;\n}\nprint 3;\n",
		"sub f {\n    if (1 {\n        print 1;\n    }\n    return 1;\n}\nprint 3;\n",
		"sub f {\n    print {\n    return 1;\n}\n\nsub g {\n    return 2;\n}\n",
	} {
		got := reported(t, k, src)
		if assert.Len(t, got, 1, "%q", src) {
			assert.NotContains(t, got[0], "another")
			assert.NotContains(t, got[0], uncheckedRest)
		}
	}
}

// TestBlankedNamesAreNotTrusted: nothing is reported of a name the blanked text holds, nor for want of what it brings.
// Each source has an error the file would have without the broken line, and its control has the line whole.
func TestBlankedNamesAreNotTrusted(t *testing.T) {
	lib := map[string]string{
		"Two.pm": "package Two;\nuse Exporter 'import';\nour @EXPORT = ('two');\nsub two { 2 }\n1;\n",
		"Dyn.pm": "package Dyn;\nsub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\nsub names { 'a' }\n1;\n",
	}
	const other = "my $v = 1;"
	for _, c := range []struct{ src, broken string }{
		{"my $u = undef;\nLINE\nmy $y = $u + 1;\n", "$u = ;"},                             // assigned
		{"my $u = undef;\nLINE\nmy $y = $u + 1;\n", "foo(\\$u, ;"},                        // passed on
		{"sub f :prototype($) { 1 }\nLINE\nf(1, 2);\n", "sub f { 1 1 }"},                  // a sub defined
		{"use strict;\nuse Dyn;\nLINE\nprint $gone;\n", "our $gone = ;"},                  // declared
		{"use strict;\nuse Dyn;\nLINE\nprint $gone;\n", "use vars ('$gone' 1);"},          // declared by an import
		{"use strict;\nuse Dyn;\nLINE\nmy $w = two 1;\n", "use Two (;"},                   // a sub the import may bring
		{"sub f {\n    my $u = undef;\n    LINE\n    return $u + 1;\n}\n", "return 1 1;"}, // a way out
	} {
		k := recoveryChecker(t, lib)
		whole := reported(t, k, strings.Replace(c.src, "LINE", other, 1))
		assert.NotEmpty(t, whole, "the control %q", c.src)
		got := reported(t, k, strings.Replace(c.src, "LINE", c.broken, 1))
		if assert.Len(t, got, 1, "%q, broken with %q", c.src, c.broken) {
			assert.Contains(t, got[0], "[syntax]")
			assert.NotContains(t, got[0], uncheckedRest, "%q", c.src)
		}
	}
	// what else a blanked statement may have changed: @INC, a feature, the package, the warnings in force
	k := recoveryChecker(t, lib)
	k.inc.Known = true
	for _, src := range []string{
		"use lib 'x' 1;\nuse Nope;\n",
		"use feature 'say' 1;\nsay 'a';\n",
		"use strict 'refs' 1;\nmy $x = nosuch;\n",
		"use ;\nlength(1, 2);\n",
		"BEGIN 1 {\n    unshift @INC, 'x';\n}\nuse Nope;\nlength(1, 2);\n",
		"package Foo 1 1;\nsub new { bless {}, shift }\nmy $x = Foo->new(1);\n",
		"BEGIN { unshift @INC, 'x' 1 }\nuse Nope;\n",
		"BEGIN {\n    @INC = 'x';\n    if ($x) {\n        exit(0;\n    }\n}\nuse Nope;\n",
	} {
		got := reported(t, k, src)
		if assert.NotEmpty(t, got, "%q", src) {
			assert.NotContains(t, strings.Join(got[1:], "\n"), "error:", "%q", src)
		}
	}
}

// TestRecoveryStopsAtLimit: recovery ends when its time is over or its repairs are, and the first error alone is then
// reported.
func TestRecoveryStopsAtLimit(t *testing.T) {
	const alone = "main.pl:1:9: error: syntax error: `;` cannot follow `=` here; nothing else in the file was checked [syntax]"
	k := recoveryChecker(t, nil)
	src := "my $x = ;\nmy $z = 1 1;\n" + undefSum
	reads := 0
	k.now = func() time.Time { reads++; return time.Unix(int64(reads)*int64(checkLimit/time.Second)*3/5, 0) }
	assert.Equal(t, []string{alone}, reported(t, k, src), "the time is over as the first repair is read")
	assert.Equal(t, 3, reads, "the clock is read at the start, before each repair and in its read")
	k.now = func() time.Time { return time.Unix(0, 0) }
	assert.Len(t, reported(t, k, src), 3, "the time stands still")
	assert.Equal(t, []string{alone}, reported(t, k, strings.Repeat("my $x = ;\nprint 1;\n", maxRepairs+1)+undefSum))
	assert.NotContains(t, reported(t, k, strings.Repeat("my $x = ;\nprint 1;\n", maxRepairs)+undefSum)[0], uncheckedRest)
	reads = 0
	k.now = func() time.Time { reads++; return time.Unix(0, 0) }
	reported(t, k, undefSum)
	assert.Equal(t, 1, reads, "a file perl reads costs nothing more")
}

// TestRecoveryStopsInARead: a deadline that falls anywhere in the read of a repaired text ends that read, the first
// error alone is then reported, and the next file, read through the same index, is checked in full.
func TestRecoveryStopsInARead(t *testing.T) {
	const alone = "main.pl:1:9: error: syntax error: `;` cannot follow `=` here; nothing else in the file was checked [syntax]"
	k := recoveryChecker(t, nil)
	src := "my $x = ;\n" + strings.Repeat("$x = $x + 1;\n", 200) + undefSum
	reads, at := 0, 0
	k.now = func() time.Time {
		if reads++; reads >= at && at > 0 {
			return time.Unix(0, 0).Add(checkLimit + time.Second)
		}
		return time.Unix(0, 0)
	}
	want := reported(t, k, src)
	require.Len(t, want, 2)
	all := reads
	require.Greater(t, all, 20)
	for _, n := range []int{3, all / 3, all * 2 / 3, all} {
		reads, at = 0, n
		assert.Equal(t, []string{alone}, reported(t, k, src), "over at %d of %d", n, all)
		assert.Equal(t, n, reads, "of %d", all)
		at = 0
		assert.Equal(t, want, reported(t, k, src), "after one over at %d of %d", n, all)
	}
}

// TestRecoveryCancelled: what stops the checker ends a recovery as itself, not as a recovery out of time.
func TestRecoveryCancelled(t *testing.T) {
	k := recoveryChecker(t, nil)
	src := []byte("my $x = ;\n" + undefSum)
	_, refused, _, err := k.open("main.pl", src)
	require.NoError(t, err)
	require.NotNil(t, refused)
	for _, n := range []int{1, 2, 3} { // before the repair, and in its read
		asked := 0
		k.stop = func() error {
			if asked++; asked >= n {
				return context.Canceled
			}
			return nil
		}
		rec, err := k.recover("main.pl", src, refused, time.Now().Add(time.Hour))
		assert.Nil(t, rec)
		assert.ErrorIs(t, err, context.Canceled)
		assert.NotErrorIs(t, err, errTooLong)
		assert.ErrorIs(t, k.stop(), context.Canceled, "the checker's own stop is back")
		_, err = k.recover("main.pl", src, refused, time.Unix(0, 0))
		assert.ErrorIs(t, err, context.Canceled, "a cancel is asked for before the time")
	}
}

// TestRecoveryOnOddInput: no input makes check panic, whatever breaks it and wherever, and the text of a
// here-document whose start is blanked is not read as code.
func TestRecoveryOnOddInput(t *testing.T) {
	k := recoveryChecker(t, nil)
	pieces := []string{"", "\n", "}", "{", "sub f {", "my $x = ;", "my $s = \"abc;", "foo(1,", "print <<E 1;\nmy $n = undef + 1;\nE\n", "print <<~'E' 1;\n\tx y z\n\tE\n",
		"__END__\n}\n", "=pod\n\n}\n\n=cut\n", "format STDOUT =\n@<< @>>\n$x, 1 1\n.\n", "\tif (1) {\r\n\t\tprint 1 1;\r\n\t}\r\n", "# c }", "package P {", "s{a}{", "qw(a", "\xe9 = 1;", "BEGIN {"}
	for _, a := range pieces {
		for _, b := range pieces {
			for _, sep := range []string{"", "\n", "\n1;\n"} {
				reported(t, k, a+sep+b)
			}
		}
	}
	var utf16 strings.Builder
	utf16.WriteString("\xff\xfe")
	for _, c := range "my $x = ;\nprint 1;\n" {
		utf16.WriteString(string([]byte{byte(c), 0}))
	}
	assert.Len(t, reported(t, k, utf16.String()), 1)
	got := reported(t, k, "foo(<<E, 1 1);\nmy $n = undef;\n$n + 1;\n}\nE\nmy $y = 1;\n")
	assert.Equal(t, []string{"main.pl:1:12: error: syntax error: `1` cannot follow `1` here, and the `(` opened on line 1 is still open; lines 1 to 5 were not checked [syntax]"}, got)
}

// TestRecoveryOnBrokenFiles breaks unit tests this repository holds as an edit in progress does, at random places that
// are the same in each run: at least 97 of 100 broken files can be read, and at least 97 of 100 of the subs and variables
// declared after a break are still found there.
func TestRecoveryOnBrokenFiles(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "perlonjava", "unit", "*.t"))
	require.NoError(t, err)
	k := recoveryChecker(t, nil)
	k.now = func() time.Time { return time.Unix(0, 0) } // a slow machine changes nothing
	rng := rand.New(rand.NewSource(1))
	rng.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
	inserted := []string{"my $n = ;\n", "my $\n", "if ($x\n", "foo(1,\n", "my $s = \"abc;\n", "$h->\n", "sub zz_open {\n"}
	var broken, readable, declared, found int
	for _, path := range files {
		if broken == 300 {
			break
		}
		src, err := os.ReadFile(path)
		require.NoError(t, err)
		whole, refused, _, err := k.open(path, src)
		if err != nil || refused != nil || whole.Loaded.File.Pos != nil {
			continue
		}
		toks := whole.Loaded.File.Stream.Tokens
		if len(toks) == 0 {
			continue
		}
		tok := whole.Loaded.File.Stream.Raw[toks[rng.Intn(len(toks))].Index]
		at, end, text := tok.Start, tok.End, "" // a token dropped
		switch form := rng.Intn(len(inserted) + 2); {
		case form < len(inserted): // a line put in
			at = lineStart(src, at)
			end, text = at, strings.Repeat(" ", column(src, at))+inserted[form]
		case form == len(inserted): // a line cut short
			end = nextLine(src, at) - 1
		}
		bad := []byte(string(src[:at]) + text + string(src[end:]))
		_, refused, _, err = k.open(path, bad)
		require.NoError(t, err)
		if refused == nil {
			continue
		}
		broken++
		rec, err := k.recover(path, bad, refused, time.Unix(1, 0))
		require.NoError(t, err)
		if rec == nil {
			t.Logf("%s cannot be read past byte %d, broken by %q", path, at, text)
			continue
		}
		readable++
		got := map[string]bool{}
		for _, s := range (&document{analysis: rec.analysis, of: bad}).symbols() {
			got[fmt.Sprint(s.Name, " ", s.StartByte)] = true
		}
		for _, s := range (&document{analysis: whole, of: src}).symbols() {
			if int(s.StartByte) >= end {
				declared++
				if got[fmt.Sprint(s.Name, " ", int(s.StartByte)+len(text)-(end-at))] {
					found++
				}
			}
		}
	}
	t.Logf("%d of %d broken files can be read; %d of %d names declared after the break are found", readable, broken, found, declared)
	assert.Equal(t, 300, broken)
	assert.GreaterOrEqual(t, readable*100, broken*97)
	assert.GreaterOrEqual(t, found*100, declared*97)
}

// TestRepairsAreNotTrusted: where a repair had to guess, what depends on the guess is not reported. perl may accept each
// source, or refuse it for the first error alone.
func TestRepairsAreNotTrusted(t *testing.T) {
	const sum = "print $x + 1;\n"
	for _, src := range []string{
		// the text of a quote or a here-document is not code
		"my $c = foo(1 1, 'x\nlength(1,2);\nundef() + 1;\nz');\n",
		"is(f(1, qq{\nlength(1,2);\n}, \"x\");\nprint 1;\n",
		"print <<EOX;\nlength(\"a\", 1);\nEOT\nprint 1;\n",
		"print <<EOX;\nlength(\"a\", 1);\n    EOX\nprint 1;\n",
		"foo(1 1, <<EOX);\nlength(\"a\", 1);\nEOT\nprint 1;\n",
		"require './test.pl;\nprint 'a';\n# it's length(1,2);\nprint 'b';\nlength(1,2); # don't\n",
		"is(run(1 1), q{\nlength(1,2);\n}, q{\nlength(1,2);\nundef() + 1;\n});\n",
		"is(run(1 1), q{\n1;\n}, q{\n2;\n}, q{\nlength(1,2);\nundef() + 1;\n});\n",
		"eval q{\nsub f {\n  return 1 }\n}\nprint length(1,2);\n};\n",
		"sub t {\n    eval q{\n# up to the }\nprint length(1,2);\n};\n}\n",
		"eval '\n# don't do it\nprint length(1,2);\n';\nis($@, '', 'x');\n",
		"my $c = foo(1, q{\nlength(1,2);\nundef() + 1;\n);\n",
		"my $c = \"\nlength(1,2);\n",
		"foo(1 1, <<~ EOT);\nlength(1,2);\n  EOT\nprint 1;\n",
		"print <<~ EOT 1;\nlength(1,2);\nEOT\nprint 1;\n",
		"print << EOT;\nlength(1,2);\nEOT\nprint 1;\n",
		"print << EOT;\nas you can see\nlength(1,2);\nEOT\nprint 1;\n",
		"print << EOT 1;\nlength(1,2);\nprint 1;\n",
		"print $fh <<EOT;\nlength(1,2);\nprint 1;\n",
		"print {$fh} <<EOT;\nlength(1,2);\nprint 1;\n",
		"print $fh << EOT;\nlength(1,2);\nEOT\nprint 1;\n",
		"print <<\"END;\nlength(1,2);\nEND\nprint 1;\n",
		"print <,<END;\nlength(1,2);\nEND\nprint 1;\n",
		"print <,<END;\nlength(1,2);\nprint 1;\n",
		"print <;<END;\nlength(1,2);\nEND\nprint 1;\n",
		"print <x<'END';\nlength(1,2);\nEND\nprint 1;\n",
		"print <<\"'END';\nlength(1,2);\nEND\nprint 1;\n",
		"print <<EOT;\n" + strings.Repeat("some words in a text\n", 40) + "EOTT\nlength(1,2);\n", // read as code, it takes minutes
		"my $x = undef;\nprint <<EOT 1;\n@{[ $x = 1 ]}\nEOT\n" + sum,
		"use subs 'length' 1;\nlength(1,2);\n",
		// a block whose `}` is written
		"my $x = undef;\nif (1) {\n    my $x = 1;\n" + sum,
		"my $x = undef;\nfor my $x (1) {\n    1;\n" + sum,
		"my $x = undef;\nif (1) {\n    $x = 1;\n" + sum,
		"sub foo($) { 1 }\nif (1) {\n    my sub foo { 1 }\nfoo(1,2);\n",
		"sub foo($) { 1 }\nif (1) {\n    package B; sub foo { 1 }\nfoo(1,2);\n",
		"if (1) {\n    use feature 'signatures';\nsub f($x) { 1 }\nf(1);\n",
		"if (1) {\n    no warnings;\nmy $s = 'a' + 1;\n",
		"sub g($$) { 1 }\nif (1) {\n    g 1,\n2;\n",
		"sub f {\n    my $x = 'abc';\n    return substr $x,\n0, 1;\n",
		"my $r = \\'abc';\nsub f {\nreturn substr ${$r, 0, 1;\n}\nprint 1;\n",
		// aliases
		"my ($x, $y) = (undef, undef);\nfor my $v ($x, $y) {\n    $v = 1 1;\n}\n" + sum,
		"my $x = undef;\nmy @y = map {\n    $_ = 1 1;\n} ($x);\n" + sum,
		"my $x = undef;\nfor my $v (map {\n    $_ = 1 1;\n} ($x)) { 1 }\n" + sum,
		"my $x = undef;\nmy $r = \\$x;\n$$r = 1 1;\n" + sum,
		"my $x = undef;\nmy $r = \\($x);\nfoo($r 1);\n" + sum,
		"my $x = undef;\neval $code 1;\n" + sum,
		// a use half typed
		"use 'v5.36;\nsay 'a';\nsub f($x) { 1 }\nf(1);\n",
		"use ;\nsay 'a';\nsub f($x) { 1 }\nf(1);\n",
		"use v5.36 1 1;\nsay 'a';\nsub f($x) { 1 }\nf(1);\n",
		// a sub defined through its name in a string
		"sub foo($) { 1 }\n*{\"foo\"} = sub 1 1;\nfoo(1, 2);\n",
	} {
		got := reported(t, recoveryChecker(t, nil), src)
		if assert.Len(t, got, 1, "%q", src) {
			assert.Contains(t, got[0], "[syntax]", "%q", src)
			assert.NotContains(t, got[0], uncheckedRest, "%q", src)
		}
	}
	// and what does not depend on one is
	for _, src := range []string{
		"my $s = \"abc;\nmy $u = undef;\nprint $u + 1;\n",
		"sub f {\n    if (1) { 1 }\n    if (1) {\n        print 1;\n}\n\nmy $u = undef;\nprint $u + 1;\n",
		"my $a = 1;\nsub a1 { my $q = \"abc\" + []; }\nmy $c = third(\"abc\" ;\n",
		"my $a = 1;\nsub a1 { my $q = \"abc\" + []; }\nmy $c = third($abc 1);\n",
		"my $x = undef;\nprint q{\n1;\n};\nfoo(1 1);\n" + sum, // a quote between brackets is what it seems
		"my $x = undef;\nsub f {\n    print q{\n1;\n};\n}\nfoo(1 1);\n" + sum,
		"my $x = undef;\nsub f {\n    print q{\n1;\n};\n    if (1) {\n}\nfoo(1 1);\n" + sum,
		"print undef() + 1;\nif (1) {\n    package B;\n    sub foo { 1 }\nlength(1,2);\n",
		"my $x = undef;\nfoo($eval 1);\n" + sum,
		"my $x = undef;\nfoo(1 1, # eval $y\n    2);\n" + sum,
		"my $x = undef;\nfoo('eval $y' 1);\n" + sum,
		"my $x = undef;\nmy $r = \"cost \\$x\";\nfoo(1 1);\n" + sum,
		"my $x = undef;\nfoo(1 1, 'a <<b c'); # <<d\n" + sum,
		// a shift is no here-document
		"my $x = undef;\nfoo(1 << WIDTH 1);\n" + sum,
		"my $x = undef;\nfoo((2) << WIDTH 1);\n" + sum,
		"my $x = undef;\nfoo($n[0] << WIDTH 1);\n" + sum,
		"my $x = undef;\nfoo($h{n} << WIDTH 1);\n" + sum,
		"my $x = undef;\nfoo($n << WIDTH 1);\n" + sum,
		"my $x = undef;\nfoo('2' << WIDTH 1);\n" + sum,
		"print undef() + 1;\nfoo(<<EOT,\npackage B;\nlength(1,2);\n",
	} {
		assert.Len(t, reported(t, recoveryChecker(t, nil), src), 2, "%q", src)
	}
}

// TestWhatWasNotChecked: which lines a repair takes out, as the first error says it.
func TestWhatWasNotChecked(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"print 1; my $x = ;\nprint 2;\n", "; part of line 1 was not checked"},
		{"if (1 1) {\n    print 1;\n}\nprint 2;\n", "; lines 1 to 3 were not checked"},
		{"if (1 1) {\n    print 1;\n}\n{\n    print 2;\n}\n", "; lines 1 to 3 were not checked"},
		{"my $f = sub {\n    1;\n}\nmy $y = 2;\nprint 3;\n", "; line 4 was not checked"},         // the `;` before it is missing
		{"\tfoo(1,\n        print 1;\n\tprint 2;\n", "; line 1 was not checked"},                 // a tab is eight wide
		{"is(f(1, qq{\nlength(1,2);\n}, \"x\");\nprint 1;\n", "; lines 1 to 3 were not checked"}, // a quote is taken whole
		{"sub f {\n" + strings.Repeat("    if (1) { 1 }\n", maxRepairs) + "    if (1) {\n        1;\n}\n", "; the rest was checked as if a `}` stood at the end of line 15"},
		{"if (1) {\n    print 1,\n2;\nprint 3;\n", "; the rest was checked as if a `}` stood at the end of line 3"},                              // between statements
		{"sub f {\n    if (1) {\nprint 1;\n    }\n}\nif (1) {\n    print 2;\n", "; the rest was checked as if a `}` stood at the end of line 7"}, // the first try is undone
		{"print <<EOT;\na b c\nEOTT\nprint 1;\n", "; line 1 was not checked, and nothing else after line 1 was"},
		{"print 1;\nmy $x = ;\nprint 1;\nfoo('a',\n    'b', q{\n1;\n);\n", "; lines 2 and 4 to 5 were not checked, and nothing else after line 5 was"},
		{"print <<~ EOT 1;\nlength(1,2);\n  EOT\nprint 1;\n", "; lines 1 to 3 were not checked"},
		{"if (1) {\n    no warnings;\nmy $s = 'a' + 1;\n", "; nothing else after line 1 was checked"},
		// a blanked package statement, or one that turns warnings off
		{"sub foo($) { 1 }\npackage B 1 1;\nfoo(1, 2);\n", uncheckedRest},
		{"no warnings 'x' 1;\nmy $s = 'a' + 1;\n", uncheckedRest},
		{"my $r = \\'abc';\nsub f {\nreturn substr ${$r, 0, 1;\n}\nprint 1;\n", "; line 3 was not checked"},
	} {
		got := reported(t, recoveryChecker(t, nil), c.src)
		if assert.Len(t, got, 1, "%q", c.src) {
			assert.Contains(t, got[0], c.want+" [syntax]", "%q", c.src)
		}
	}
	// the `}` is not written into a comment, nor over the line end that ends one
	got := reported(t, recoveryChecker(t, nil), "sub f {\n    1;# c\nprint undef() + 1;\n")
	if assert.Len(t, got, 2, "%v", got) {
		assert.Contains(t, got[1], "stood at the end of line 2 [syntax]")
	}
	// what an import in a blanked line may bring is said to be so
	got = reported(t, recoveryChecker(t, nil), "use Foo (1 1);\nmy $n = 1;\nlength(1, 2);\n")
	assert.Equal(t, "main.pl:3:1: info: Too many arguments for length, unless Foo, whose `use` has a syntax error, changes that [call_arity]", got[len(got)-1])
}
