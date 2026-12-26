// ABOUTME: Tests for the psc check command.
// ABOUTME: Covers clean files, files with diagnostics, directory walking, and argument validation.

package psc_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/infer/knownmiss"
	"tamarou.com/pvm/internal/psc"
)

func TestCheckCommandExists(t *testing.T) {
	cmd := psc.NewCommand()
	require.NotNil(t, cmd)

	checkCmd, _, err := cmd.Find([]string{"check"})
	require.NoError(t, err)
	require.NotNil(t, checkCmd)
	assert.Equal(t, "check", checkCmd.Name())
}

func TestCheckCommandCleanFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "clean.pl")
	content := "my @arr;\npush(@arr, 1);\n"
	require.NoError(t, os.WriteFile(file, []byte(content), 0644))

	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"check", file})

	var stdout strings.Builder
	var stderr strings.Builder
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)

	err := cmd.Execute()
	assert.NoError(t, err, "check of clean file should return no error")
	assert.Empty(t, stderr.String(), "no diagnostics should be printed for a clean file")
}

func TestCheckCommandWithDiagnostics(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "bad.pl")
	// An undef operand of + triggers a coercion-mismatch diagnostic; perl -w
	// warns "Use of uninitialized value". push() with no arguments is not
	// used: perl refuses it, so the parser leaves a Hole there and inference
	// says nothing about it.
	content := "my $u = undef;\nmy $x = $u + 1;\n"
	require.NoError(t, os.WriteFile(file, []byte(content), 0644))

	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"check", file})

	var stdout strings.Builder
	var stderr strings.Builder
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)

	err := cmd.Execute()
	assert.Error(t, err, "check of file with diagnostics should return an error")
	assert.Contains(t, stderr.String(), "coercion-mismatch", "stderr should name the undef operand's mismatch")
}

func TestCheckCommandDirectory(t *testing.T) {
	dir := t.TempDir()

	// Write a clean Perl file.
	require.NoError(t, os.WriteFile(
		filepath.Join(dir, "clean.pl"),
		[]byte("my @arr;\npush(@arr, 1);\n"),
		0644,
	))
	// Write a non-Perl file that should be ignored.
	require.NoError(t, os.WriteFile(
		filepath.Join(dir, "README.txt"),
		[]byte("This is a readme.\n"),
		0644,
	))

	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"check", dir})

	var stdout strings.Builder
	var stderr strings.Builder
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)

	err := cmd.Execute()
	assert.NoError(t, err, "check of clean directory should return no error")
}

func TestCheckCommandMissingPath(t *testing.T) {
	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"check", "/nonexistent/path/to/file.pl"})

	var stdout strings.Builder
	var stderr strings.Builder
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)

	err := cmd.Execute()
	assert.Error(t, err, "check of nonexistent path should return an error")
}

func TestCheckCommandNoArgs(t *testing.T) {
	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"check"})

	var stdout strings.Builder
	var stderr strings.Builder
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)

	err := cmd.Execute()
	assert.Error(t, err, "check with no arguments should return an error")
}

func TestCheckCommandWithTypeMismatchNoHint(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "mismatch.pl")
	// push($x, 1) where $x is a scalar — triggers type-mismatch.
	// No guard can narrow Scalar to Array, so no hint line appears.
	content := "my $x;\npush($x, 1);\n"
	require.NoError(t, os.WriteFile(file, []byte(content), 0644))

	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"check", file})

	var stdout strings.Builder
	var stderr strings.Builder
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)

	err := cmd.Execute()
	assert.Error(t, err, "check should report diagnostics")
	assert.Contains(t, stderr.String(), "type-mismatch", "should contain type-mismatch diagnostic")
	assert.NotContains(t, stderr.String(), "hint:", "no hint when no guard helps")
}

// TestCheckStrictReportsUnknown verifies that --strict reports values whose
// type could not be inferred, and that the default does not.
//
// The default is permissive because an un-inferred value is not evidence of a
// bug — PSC simply has nothing to say about it. That silence is also the
// failure mode strictness exists to break: without it the checker is quietest
// exactly where it knows least.
func TestCheckStrictReportsUnknown(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "strict.pl")
	// frobnicate is declared nowhere, neither in CORE.tpm nor in the file,
	// so its result is Unknown. Passing it straight into print's Str
	// argument keeps it un-inferred at the point of the check — assigning it
	// to a declared variable first would give that variable a type from
	// context.
	content := "print frobnicate();\n"
	require.NoError(t, os.WriteFile(file, []byte(content), 0644))

	runCheck := func(args ...string) string {
		cmd := psc.NewCommand()
		cmd.SetArgs(append([]string{"check", file}, args...))
		var stdout strings.Builder
		var stderr strings.Builder
		cmd.SetOut(&stdout)
		cmd.SetErr(&stderr)
		// Diagnostics make Execute return an error; the output is the subject.
		_ = cmd.Execute()
		return stderr.String()
	}

	assert.NotContains(t, runCheck(), "Unknown",
		"default mode should not report un-inferred values")
	assert.Contains(t, runCheck("--strict"), "Unknown",
		"--strict should report the un-inferred operand")
}

// TestCheckWarnLossyCoercionFlag verifies that psc check takes
// --warn-lossy-coercion, which sets infer.Options.WarnLossyCoercion: the
// opt-in for a coercion perl makes silently but that loses the value, such
// as `print $hashref`. A clean file stays clean under it.
func TestCheckWarnLossyCoercionFlag(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "clean.pl")
	require.NoError(t, os.WriteFile(file, []byte("my $x = 1;\nprint $x;\n"), 0644))

	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"check", file, "--warn-lossy-coercion"})
	var stderr strings.Builder
	cmd.SetOut(&strings.Builder{})
	cmd.SetErr(&stderr)
	require.NoError(t, cmd.Execute(), "stderr: %s", stderr.String())
}

// TestCheckWarnPossibleUndefFlag verifies that psc check takes
// --warn-possible-undef, which sets infer.Options.WarnPossibleUndef: the
// opt-in for an undef that reaches a value only through a multi call's own
// Undecided join of candidate returns. A clean file stays clean under it.
func TestCheckWarnPossibleUndefFlag(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "clean.pl")
	require.NoError(t, os.WriteFile(file, []byte("my $x = 1;\nprint $x;\n"), 0644))

	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"check", file, "--warn-possible-undef"})
	var stderr strings.Builder
	cmd.SetOut(&strings.Builder{})
	cmd.SetErr(&stderr)
	require.NoError(t, cmd.Execute(), "stderr: %s", stderr.String())
}

// TestCheckWarnPossibleMismatchFlag verifies that psc check takes
// --warn-possible-mismatch, which sets infer.Options.WarnPossibleMismatch:
// the opt-in for a union argument with a member that fits the parameter
// beside one that does not. A clean file stays clean under it.
func TestCheckWarnPossibleMismatchFlag(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "clean.pl")
	require.NoError(t, os.WriteFile(file, []byte("my $x = 1;\nprint $x;\n"), 0644))

	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"check", file, "--warn-possible-mismatch"})
	var stderr strings.Builder
	cmd.SetOut(&strings.Builder{})
	cmd.SetErr(&stderr)
	require.NoError(t, cmd.Execute(), "stderr: %s", stderr.String())
}

// TestCheckCommandOnLoweredTree runs psc check over every golden fixture
// internal/infer holds and asserts it prints exactly the fixture's golden
// diagnostics, each formatted by infer.FormatDiagnostic. A golden line is
// "diag <start> <end> <code> <message>" and records no severity, so a
// printed line matches a golden diagnostic at either severity;
// TestCheckGoldensUseResolvedParse holds check's severities to the LSP's.
// It runs isolated from the host's perl, as the goldens are made.
func TestCheckCommandOnLoweredTree(t *testing.T) {
	isolatePerl(t)
	assert.Empty(t, goldenProblems(t, loweredDir, knownMisses(t), checkDiffers(t)))
}

// checkDiffers is how psc check's lines for a fixture differ from its golden,
// "" where they do not.
func checkDiffers(t *testing.T) func(fx string, source []byte, golden string) string {
	return func(fx string, source []byte, golden string) string {
		cmd := psc.NewCommand()
		cmd.SetArgs([]string{"check", "-I", loweredInc, fx})
		var stdout, stderr strings.Builder
		cmd.SetOut(&stdout)
		cmd.SetErr(&stderr)
		// Diagnostics make Execute return an error, which cobra prints
		// after them; the diagnostics are the subject.
		_ = cmd.Execute()
		printed := withoutNote(strings.TrimSuffix(stderr.String(), "Error: diagnostics found\n"))

		var got []string
		if printed != "" {
			got = strings.Split(strings.TrimSuffix(printed, "\n"), "\n")
		}
		var missing []string
		for _, line := range strings.Split(golden, "\n") {
			fields := strings.SplitN(line, " ", 5)
			if fields[0] != "diag" {
				continue
			}
			require.Len(t, fields, 5, "%s: golden line %q", fx, line)
			start, err := strconv.ParseUint(fields[1], 10, 32)
			require.NoError(t, err)
			end, err := strconv.ParseUint(fields[2], 10, 32)
			require.NoError(t, err)
			d := infer.Diagnostic{StartByte: uint32(start), EndByte: uint32(end), Code: fields[3], Message: fields[4]}
			found := false
			for _, sev := range []infer.Severity{infer.Error, infer.Warning} {
				d.Severity = sev
				if i := indexOf(got, infer.FormatDiagnostic(fx, source, d)); i >= 0 {
					got = append(got[:i], got[i+1:]...)
					found = true
					break
				}
			}
			if !found {
				missing = append(missing, line)
			}
		}
		if len(missing)+len(got) == 0 {
			return ""
		}
		return fmt.Sprintf("psc check did not print %q, and printed besides %q", missing, got)
	}
}

// loweredDir holds internal/infer's perl-recorded goldens.
var loweredDir = filepath.Join("..", "infer", "testdata", "lowered")

// knownMisses is internal/infer's list of the goldens infer is known to miss.
func knownMisses(t *testing.T) knownmiss.List {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(loweredDir, "known-miss.txt"))
	require.NoError(t, err)
	misses, err := knownmiss.Parse(string(data))
	require.NoError(t, err)
	return misses
}

// goldenProblems holds every fixture under dir to its golden through misses:
// one that differs and is not listed is a problem, and so is a listed one
// that does not differ. differs says how a fixture's reports differ from its
// golden, "" where they do not.
func goldenProblems(t *testing.T, dir string, misses knownmiss.List, differs func(fx string, source []byte, golden string) string) []string {
	t.Helper()
	fixtures, err := filepath.Glob(filepath.Join(dir, "*", "*.pl"))
	require.NoError(t, err)
	require.NotEmpty(t, fixtures)
	matches := map[string]bool{}
	var details []string
	for _, fx := range fixtures {
		source, err := os.ReadFile(fx)
		require.NoError(t, err)
		golden, err := os.ReadFile(strings.TrimSuffix(fx, ".pl") + ".golden")
		require.NoError(t, err)
		name := fixtureName(fx)
		diff := differs(fx, source, string(golden))
		matches[name] = diff == ""
		if _, listed := misses[name]; diff != "" && !listed {
			details = append(details, name+": "+diff)
		}
	}
	return append(misses.Check(matches), details...)
}

// fixtureName is the fixture at path as the lists spell it, "calls/a.pl".
func fixtureName(path string) string {
	return filepath.Base(filepath.Dir(path)) + "/" + filepath.Base(path)
}

// importedBlock is the fixture only a parse that resolves its use reads.
const importedBlock = "calls/imported_block.pl"

// importedBlockProblems holds the pin on importedBlock through misses, ok
// being whether the pin holds.
func importedBlockProblems(misses knownmiss.List, ok bool) []string {
	one := knownmiss.List{}
	if m, listed := misses[importedBlock]; listed {
		one[importedBlock] = m
	}
	return one.Check(map[string]bool{importedBlock: ok})
}

// TestKnownMissGovernsPSCReaders: psc's three readers of the goldens,
// TestCheckCommandOnLoweredTree, TestLSPDiagnosticsMatchGolden and the pin on
// importedBlock, skip a listed miss, and fail on one that matches and on a
// mismatch that is not listed.
func TestKnownMissGovernsPSCReaders(t *testing.T) {
	isolatePerl(t)
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "flow"), 0o755))
	for name, golden := range map[string]string{"fits": "", "misses": "diag 0 2 type-mismatch perl's report\n"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "flow", name+".pl"), []byte("my $x = 1;\n"), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "flow", name+".golden"), []byte(golden), 0o644))
	}
	listed := func(names ...string) knownmiss.List {
		l := knownmiss.List{}
		for _, n := range names {
			l[n] = knownmiss.Miss{Fixture: n}
		}
		return l
	}
	for reader, differs := range map[string]func(string, []byte, string) string{"check": checkDiffers(t), "LSP": lspDiffers(t)} {
		assert.Empty(t, goldenProblems(t, dir, listed("flow/misses.pl"), differs), "%s: a listed miss is skipped", reader)
		assert.Contains(t, strings.Join(goldenProblems(t, dir, listed(), differs), "\n"),
			"flow/misses.pl: does not match its golden and is no known miss", "%s", reader)
		assert.Contains(t, strings.Join(goldenProblems(t, dir, listed("flow/misses.pl", "flow/fits.pl"), differs), "\n"),
			"flow/fits.pl: listed as a known miss but matches its golden", "%s", reader)
	}
	assert.Empty(t, importedBlockProblems(listed(importedBlock), false))
	assert.NotEmpty(t, importedBlockProblems(listed(), false))
	assert.NotEmpty(t, importedBlockProblems(listed(importedBlock), true))
	assert.Empty(t, importedBlockProblems(listed("flow/gone.pl"), true), "another entry is not the pin's")
}

// indexOf is the index of the first element of lines equal to s, or -1.
func indexOf(lines []string, s string) int {
	for i, l := range lines {
		if l == s {
			return i
		}
	}
	return -1
}

// importSource holds one mismatch at file level and one inside a parenless
// call to My::Block's block, which parses only when My::Block is found. Both
// are ones perl -w warns about: an undef operand and length(@ARGV).
const importSource = "use My::Block;\nmy $u = undef;\nmy $x = $u + 1;\nblock 'inner' => sub { my $y = length(@ARGV); };\n"

// blockModule exports block, whose prototype lets a call to it go without
// parentheses.
const blockModule = "package My::Block;\nour @EXPORT = qw(block);\nsub block($&) { 1 }\n1;\n"

// loweredInc is the -I psc is given for internal/infer's lowered fixtures,
// as internal/infer's golden ratchet gives it: calls/imported_block.pl uses
// My::Block from calls/My/Block.pm, which perl 5.42.0 finds only when a -I
// names calls.
var loweredInc = filepath.Join("..", "infer", "testdata", "lowered", "calls")

// isolatePerl leaves psc check no perl to resolve and no PERL5LIB, unless
// the test sets one: its HOME and XDG directories are empty, and pvm's
// version variables are unset.
func isolatePerl(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	for _, v := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(v, home)
	}
	for _, v := range []string{"PERL5LIB", "PVM_PERL_VERSION", "PLENV_VERSION", "PERLBREW_PERL"} {
		t.Setenv(v, "")
	}
}

// runCheckOn writes source to a file in its own directory and returns what
// psc check with args prints.
func runCheckOn(t *testing.T, source string, args ...string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "t.pl")
	require.NoError(t, os.WriteFile(file, []byte(source), 0644))
	cmd := psc.NewCommand()
	cmd.SetArgs(append(append([]string{"check"}, args...), file))
	var stdout, stderr strings.Builder
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	// Diagnostics make Execute return an error; the output is the subject.
	_ = cmd.Execute()
	return stderr.String()
}

// TestCheckCommandResolvesImportsThroughINC verifies psc check parses a file
// as perl compiles it, resolving its use statements through @INC, here a
// PERL5LIB entry: the parenless block call parses, and the mismatch in its
// body is reported.
func TestCheckCommandResolvesImportsThroughINC(t *testing.T) {
	isolatePerl(t)
	lib := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(lib, "My"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(lib, "My", "Block.pm"), []byte(blockModule), 0644))
	t.Setenv("PERL5LIB", lib)

	out := runCheckOn(t, importSource)
	assert.Contains(t, out, "t.pl:3:", "the file-level mismatch is reported")
	assert.Contains(t, out, "t.pl:4:", "the mismatch inside block's body is reported")
}

// TestCheckNoPerlMissIsGapNotRefusal: with no resolved perl and no PERL5LIB,
// @INC is not known in full, so a module not found is a note and not perl's
// "Can't locate", and the file is still checked, block's body included.
func TestCheckNoPerlMissIsGapNotRefusal(t *testing.T) {
	isolatePerl(t)
	out := runCheckOn(t, importSource)
	assert.Contains(t, out, "t.pl:3:", "the file-level mismatch is reported")
	assert.Contains(t, out, "t.pl:4:1: info: nothing psc read declares `block`; it may come from My::Block", "the module is not found")
	assert.Contains(t, out, "t.pl:4:39: info: call to length", "block's body is checked without it, and My::Block may bring a length")
	assert.NotContains(t, out, "Can't locate")
}

// TestCheckOnBrokenFileReportsRefusalOnly verifies psc check on a file perl rejects
// (`my $x = ;` is a syntax error) neither panics nor reports anything but
// that error: what the chart refuses is not analysed.
func TestCheckOnBrokenFileReportsRefusalOnly(t *testing.T) {
	isolatePerl(t)
	var out string
	require.NotPanics(t, func() { out = runCheckOn(t, "my $x = ;\nmy $u = undef;\nmy $y = $u + 1;\n") })
	assert.Equal(t, 1, strings.Count(out, "t.pl:"), "one diagnostic for the file:\n%s", out)
	assert.Contains(t, out, "t.pl:1:9: error: syntax error: `;` cannot follow `=` here; nothing else in the file was checked [syntax]")
}

// TestSyntaxErrorNamesTheToken: a syntax error names the token perl stops at and what stands before it, and an open
// bracket where the code ends or the bracket holds no statements. perl 5.42.0 refuses each source at the same token.
func TestSyntaxErrorNamesTheToken(t *testing.T) {
	isolatePerl(t)
	for src, want := range map[string]string{
		"my $x = ;\n":                 "1:9: error: syntax error: `;` cannot follow `=` here;",
		"my $x = 1\nmy $y = 2;\n":     "2:1: error: syntax error: `my` cannot follow `1` here;",
		"sub f {\n  my $x = ;\n}\n":   "2:11: error: syntax error: `;` cannot follow `=` here;",
		"my $x = (1 +);\n":            "1:13: error: syntax error: `)` cannot follow `+` here;",
		"my $x = f(1, 2;\nprint 1;\n": "1:15: error: syntax error: `;` cannot follow `2` here, and the `(` opened on line 1 is still open;",
		"my $x = 1 +":                 "1:12: error: syntax error: the code ends after `+`;",
		"my $y;\nif ($y) {\n  1;\n":   "4:1: error: syntax error: the code ends after `;`, and the `{` opened on line 2 is still open;",
		"my $x = 1;\n}\n":             "2:1: error: syntax error: `}` closes nothing: no bracket is open here;",
		"my @a = (1, 2];\n":           "1:14: error: syntax error: `]` cannot close the `(` opened on line 1;",
		"my $x = \"abc;\nprint 1;\n":  "1:9: error: syntax error: what starts with `\"abc;...` here has no end;",
		"print <<E;\nabc\n":           "1:7: error: syntax error: the here-document `<<E` has no end;",
		"print <<E;":                  "1:7: error: syntax error: the here-document `<<E` has no end;",
		"my <<E;\nabc\nE\n":           "1:4: error: syntax error: `<<E` cannot follow `my` here;",
		"sub f {\n  my $x = 1;\n  block 'a' => sub { };\n}\n":                     "3:3: error: syntax error: nothing declares `block` before it is used here;",
		"my %h = (a => sub {\n  my $x = 1;\n  block \"a\";\n});\n":                "3:3: error: syntax error: nothing declares `block` before it is used here;",
		"sub f {\n  my $x = 1;\n  my Nope $y;\n}\n":                               "3:6: error: syntax error: `Nope` cannot follow `my` here;",
		"package P {\n  sub f {\n    my $x = 1;\n    return $x plus 2;\n  }\n}\n": "4:15: error: syntax error: nothing declares `plus` before it is used here;",
		"my \xc3\xa9 = 1;\n":                       "1:4: error: syntax error: perl knows no character \\xC3 here;",
		"\xff\xfe1\x00;\x00\n\x00;\x00)\x00":       "2:4: error: syntax error: perl's grammar does not allow what is here;", // UTF-16
		"foo \"a\", 1;\n":                          "1:1: error: syntax error: nothing declares `foo` before it is used here;",
		"5 \"" + strings.Repeat("x", 40) + "\";\n": "1:3: error: syntax error: `\"" + strings.Repeat("x", 29) + "...` cannot follow `5` here;",
	} {
		assert.Contains(t, runCheckOn(t, src), "t.pl:"+want, "%q", src)
	}
}

// TestOperatorAtEOFInsideBracketReportedOnce: a bracket still open at end
// of file after an operator with no operand is one fault, `syntax error at
// EOF` to perl 5.44.0, and psc check reports it once: the operand's Missing
// node sits inside the unclosed_opener refusal, which is not reported twice.
func TestOperatorAtEOFInsideBracketReportedOnce(t *testing.T) {
	isolatePerl(t)
	for _, source := range []string{"f(1 +", "my $r = [1, 2 *", "sub f { 2 *"} {
		out := runCheckOn(t, source)
		if n := strings.Count(out, "t.pl:"); n != 1 {
			t.Errorf("%q: %d diagnostics, want 1:\n%s", source, n, out)
		}
	}
}

// TestRefusalIsReported: code perl refuses to compile, with a refusal code
// perl always shares (perlRefuses), is reported by psc check and the LSP,
// each refusal as its code over its span, and psc check exits non-zero. perl 5.42 says "Not enough arguments for push" for the
// first source and "Missing right curly or square bracket" for the second.
// The control compiles, and nothing is reported for it.
func TestRefusalIsReported(t *testing.T) {
	isolatePerl(t)
	for _, c := range []struct{ source, code, lsp, at string }{ // lsp is the code the old parser gives the LSP
		{"push(); my $x = length();\n", "call_arity", "call_arity", "push()"},
		{"my $x;\nif ($x) { print \"a\";\n", "syntax", "unclosed_opener", ";"},
	} {
		file := filepath.Join(t.TempDir(), "t.pl")
		require.NoError(t, os.WriteFile(file, []byte(c.source), 0644))
		cmd := psc.NewCommand()
		cmd.SetArgs([]string{"check", file})
		var stderr strings.Builder
		cmd.SetOut(&strings.Builder{})
		cmd.SetErr(&stderr)
		assert.Error(t, cmd.Execute(), "%q: psc check exits non-zero", c.source)
		assert.Contains(t, stderr.String(), "["+c.code+"]", c.source)

		s := psc.NewLSPServer()
		uri := psc.FileURI(file)
		require.NoError(t, s.OpenDocument(uri, []byte(c.source)))
		var refusals []infer.Diagnostic
		for _, d := range s.Diagnostics(uri) {
			if d.Code == c.lsp {
				refusals = append(refusals, d)
			}
		}
		if assert.Len(t, refusals, 1, "%q: the LSP reports the refusal once", c.source) {
			at := uint32(strings.LastIndex(c.source, c.at))
			assert.LessOrEqual(t, refusals[0].StartByte, at, c.source)
			assert.Greater(t, refusals[0].EndByte, at, "%q: the refusal spans %q", c.source, c.at)
		}
	}

	out := runCheckOn(t, "my @a;\npush(@a, 1);\n")
	assert.Empty(t, out, "control: perl compiles push(@a, 1), and nothing is reported")
}

// TestCheckGoldensUseResolvedParse holds the goldens psc check and the LSP
// are compared with to the parse they run, isolated from the host's perl.
// calls/imported_block.pl calls block, exported by My::Block under -I calls, so
// only a parse that resolves its use reaches the length(@ARGV) in block's
// body, which perl 5.42 -w warns about: internal/infer's golden ratchet
// matches it, check prints it, and for every fixture check prints exactly
// what the LSP reports, severity and all, which a golden does not record.
func TestCheckGoldensUseResolvedParse(t *testing.T) {
	isolatePerl(t)
	misses := knownMisses(t)
	matching, err := os.ReadFile(filepath.Join(loweredDir, "matching.txt"))
	require.NoError(t, err)

	fixtures, err := filepath.Glob(filepath.Join(loweredDir, "*", "*.pl"))
	require.NoError(t, err)
	s := psc.NewLSPServer()
	s.Include = []string{loweredInc}
	for _, fx := range fixtures {
		source, err := os.ReadFile(fx)
		require.NoError(t, err)
		cmd := psc.NewCommand()
		cmd.SetArgs([]string{"check", "-I", loweredInc, fx})
		var stderr strings.Builder
		cmd.SetOut(&strings.Builder{})
		cmd.SetErr(&stderr)
		// Diagnostics make Execute return an error; the output is the subject.
		_ = cmd.Execute()
		printed := withoutNote(strings.TrimSuffix(stderr.String(), "Error: diagnostics found\n"))

		abs, err := filepath.Abs(fx)
		require.NoError(t, err)
		uri := psc.FileURI(abs)
		require.NoError(t, s.OpenDocument(uri, source))
		var reported strings.Builder
		for _, d := range s.Diagnostics(uri) {
			reported.WriteString(infer.FormatDiagnostic(fx, source, d) + "\n")
		}
		if _, listed := misses[fixtureName(fx)]; !listed {
			assert.Equal(t, reported.String(), printed, "%s: psc check and the LSP report alike", fx)
		}
		if fixtureName(fx) == importedBlock {
			assert.Empty(t, importedBlockProblems(misses, strings.Contains(printed, "imported_block.pl:2:") &&
				slices.Contains(strings.Split(string(matching), "\n"), importedBlock)),
				"the mismatch in block's body is printed, and the golden ratchet matches the fixture")
		}
	}
}

// withoutNote is what psc check printed less its note on @INC: isolated,
// it finds the repository's .perl-version, naming a perl the empty HOME
// does not have, and says so before any diagnostic.
func withoutNote(printed string) string {
	var kept strings.Builder
	for _, line := range strings.SplitAfter(printed, "\n") {
		if !strings.HasPrefix(line, "psc: note: ") {
			kept.WriteString(line)
		}
	}
	return kept.String()
}

// TestParserGapRefusalIsSilent: a refusal perl does not share is a gap in
// the parser, not an error in the code, and is reported by neither psc
// check nor the LSP; check exits 0. perl 5.42 -c compiles both sources
// ("syntax OK"): `while ()` loops forever, and `A &q(x)` is a bareword
// and-ed with a string. The parser refuses them as not_a_term and
// ambiguous_sigil, which TestRefusalIsReported's codes are not.
func TestParserGapRefusalIsSilent(t *testing.T) {
	isolatePerl(t)
	for _, source := range []string{
		"my $n = 0;\nwhile () { last if ++$n > 2 }\n",
		"A &q(x);\n",
	} {
		file := filepath.Join(t.TempDir(), "t.pl")
		require.NoError(t, os.WriteFile(file, []byte(source), 0644))
		cmd := psc.NewCommand()
		cmd.SetArgs([]string{"check", file})
		var stderr strings.Builder
		cmd.SetOut(&strings.Builder{})
		cmd.SetErr(&stderr)
		assert.NoError(t, cmd.Execute(), "%q: psc check exits 0", source)
		assert.Empty(t, withoutNote(stderr.String()), source)

		s := psc.NewLSPServer()
		uri := psc.FileURI(file)
		require.NoError(t, s.OpenDocument(uri, []byte(source)))
		assert.Empty(t, s.Diagnostics(uri), "%q: the LSP reports nothing", source)
	}
}
