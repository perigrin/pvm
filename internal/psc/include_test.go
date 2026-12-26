// ABOUTME: Tests for psc's -I: repeatable, in perl's order, on check, analyze, parse and the LSP.
// ABOUTME: Also a -I on a file's #! line, which perl 5.42.0 adds to @INC as well.

package psc_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/psc"
)

// runPSCErr runs psc with args and returns what it prints and the error it
// ended with.
func runPSCErr(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := psc.NewCommand()
	cmd.SetArgs(args)
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	err := cmd.Execute()
	return out.String(), err
}

// blockLibs is two library directories each holding a My::Block, the first
// exporting block and the second not, and a file using it in a directory
// of its own. A check of the file reports the mismatch in block's body,
// t.pl:4, when the exporting one is found first; with the other, perl and
// psc check refuse the call.
func blockLibs(t *testing.T) (exporting, hidden, file string) {
	t.Helper()
	exporting, hidden = t.TempDir(), t.TempDir()
	writeBlockModule(t, exporting, exportingBlock)
	writeBlockModule(t, hidden, hiddenBlock)
	file = filepath.Join(t.TempDir(), "t.pl")
	require.NoError(t, os.WriteFile(file, []byte(importSource), 0o644))
	return exporting, hidden, file
}

// TestCheckTakesRepeatableInclude: psc check -I a -I b searches a, then b,
// as perl 5.42.0 does, so the first My::Block found is the one used.
func TestCheckTakesRepeatableInclude(t *testing.T) {
	isolatePerl(t)
	exporting, hidden, file := blockLibs(t)

	out, _ := runPSCErr(t, "check", "-I", exporting, "-I", hidden, file)
	assert.Contains(t, out, "t.pl:4:", "the exporting My::Block, named first, is used:\n%s", out)
	out, _ = runPSCErr(t, "check", "-I", hidden, "-I", exporting, file)
	assert.Contains(t, out, "t.pl:4:1: error: syntax error: nothing declares `block`", "the hidden My::Block, named first, is used:\n%s", out)
	assert.NotContains(t, out, "t.pl:3:", "the file is refused, as perl refuses it")
	out, _ = runPSCErr(t, "check", "-I"+exporting, file)
	assert.Contains(t, out, "t.pl:4:", "-IDIR, as perl spells it")
}

// TestCheckIncludeMissingArgument: -I with no directory is a usage error,
// and no file is checked.
func TestCheckIncludeMissingArgument(t *testing.T) {
	isolatePerl(t)
	_, _, file := blockLibs(t)
	out, err := runPSCErr(t, "check", file, "-I")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "flag needs an argument")
	assert.NotContains(t, out, "t.pl:3:", "no file is checked")

	// The control: the same file, checked, reports its mismatch.
	out, _ = runPSCErr(t, "check", file)
	assert.Contains(t, out, "t.pl:3:")
}

// TestCheckIncludeNonexistentDirectory: perl 5.42.0 takes a -I naming no
// directory without complaint (perl -I/nonexistent -e1 exits 0), and finds
// nothing there; so does psc check.
func TestCheckIncludeNonexistentDirectory(t *testing.T) {
	isolatePerl(t)
	exporting, _, file := blockLibs(t)
	missing := filepath.Join(t.TempDir(), "nonexistent")

	out, _ := runPSCErr(t, "check", "-I", missing, file)
	assert.Contains(t, out, "t.pl:3:", "the file is checked:\n%s", out)
	assert.Contains(t, out, "it may come from My::Block, not read in full: not found", "nothing is found there")
	assert.NotContains(t, out, "nonexistent", "and nothing is said about it")

	// The control: a -I after it that holds the module still finds it.
	out, _ = runPSCErr(t, "check", "-I", missing, "-I", exporting, file)
	assert.Contains(t, out, "t.pl:4:")
	assert.NotContains(t, out, "My::Block", "and it is read")
}

// TestCheckDoesNotSearchFileDirectory: perl 5.42.0 does not look for a module
// beside the file, and nor does psc check; a -I naming the directory finds it.
func TestCheckDoesNotSearchFileDirectory(t *testing.T) {
	isolatePerl(t)
	dir := t.TempDir()
	writeBlockModule(t, dir, exportingBlock)
	file := filepath.Join(dir, "t.pl")
	require.NoError(t, os.WriteFile(file, []byte(importSource), 0o644))
	const notFound = "it may come from My::Block, not read in full: not found"

	out, _ := runPSCErr(t, "check", file)
	assert.Contains(t, out, notFound)
	out, _ = runPSCErr(t, "check", "-I", dir, file)
	assert.NotContains(t, out, notFound, "the control")
	assert.Contains(t, out, "t.pl:4:")
}

// TestAnalyzeAndParseTakeInclude: psc analyze and psc parse search -I as
// psc check does. With My::Block found, the call to block parses, and the
// require inside its body is a dependency analyze lists and a node parse
// prints. With it hidden, perl 5.42.0 refuses the file, and so do both.
func TestAnalyzeAndParseTakeInclude(t *testing.T) {
	isolatePerl(t)
	exporting, hidden := t.TempDir(), t.TempDir()
	writeBlockModule(t, exporting, exportingBlock)
	writeBlockModule(t, hidden, hiddenBlock)
	file := filepath.Join(t.TempDir(), "t.pl")
	require.NoError(t, os.WriteFile(file, []byte("use My::Block;\nblock 'inner' => sub { require Inner; };\n"), 0o644))

	out, err := runPSCErr(t, "analyze", "-I", exporting, "-I", hidden, file)
	require.NoError(t, err)
	assert.Contains(t, out, "  Inner\n", "analyze: the exporting My::Block, named first, is used:\n%s", out)
	const refused = "t.pl:2:1: error: syntax error: nothing declares `block`"
	out, err = runPSCErr(t, "analyze", "-I", hidden, "-I", exporting, file)
	require.Error(t, err)
	assert.Contains(t, out, "  My::Block\n", "analyze: the use before the refusal is listed")
	assert.Contains(t, out, refused, "analyze: the hidden My::Block, named first, is used:\n%s", out)
	assert.NotContains(t, out, "Inner")

	found, err := runPSCErr(t, "parse", "--format", "sexpr", "-I", exporting, "-I", hidden, file)
	require.NoError(t, err)
	assert.Contains(t, found, `"Inner"`)
	out, err = runPSCErr(t, "parse", "--format", "sexpr", "-I", hidden, "-I", exporting, file)
	require.Error(t, err)
	assert.Contains(t, out, refused, "parse: the order of -I decides")
	assert.NotContains(t, out, "(grammar", "parse: a refused file has no tree")
	t.Setenv("PERL5LIB", exporting)
	viaPERL5LIB, err := runPSCErr(t, "parse", "--format", "sexpr", file)
	require.NoError(t, err)
	assert.Equal(t, viaPERL5LIB, found, "parse: -I finds what PERL5LIB finds")
}

// TestLSPIncludeConfiguration: the LSP's include, as psc lsp -I sets it, is
// searched in the order given, as psc check's -I is.
func TestLSPIncludeConfiguration(t *testing.T) {
	isolatePerl(t)
	exporting, hidden := t.TempDir(), t.TempDir()
	writeBlockModule(t, exporting, exportingBlock)
	writeBlockModule(t, hidden, hiddenBlock)

	s := psc.NewLSPServer()
	s.Include = []string{exporting, hidden}
	assert.True(t, blockDiagnosed(t, s, t.TempDir()), "the exporting My::Block, named first, is used")
	s = psc.NewLSPServer()
	s.Include = []string{hidden, exporting}
	assert.False(t, blockDiagnosed(t, s, t.TempDir()), "the hidden My::Block, named first, is used")

	lsp, _, err := psc.NewCommand().Find([]string{"lsp"})
	require.NoError(t, err)
	if flag := lsp.Flags().Lookup("include"); assert.NotNil(t, flag, "psc lsp takes -I") {
		assert.Equal(t, "I", flag.Shorthand)
	}
}

// TestShebangInclude: perl 5.42.0 adds each -I on a file's #! line to the
// front of @INC, the last one first and all of them ahead of the command
// line's -I, and resolves a relative one against the invocation's working
// directory, not the file's. psc does the same.
func TestShebangInclude(t *testing.T) {
	isolatePerl(t)
	cwd := t.TempDir()
	writeBlockModule(t, filepath.Join(cwd, "x", "lib"), exportingBlock)
	writeBlockModule(t, filepath.Join(cwd, "hid"), hiddenBlock)
	writeBlockModule(t, filepath.Join(cwd, "x lib"), exportingBlock)
	t.Chdir(cwd)
	// located is whether the module exporting block is read: with none found, a note says so, and the hidden one refuses.
	located := func(shebang string, args ...string) bool {
		t.Helper()
		file := filepath.Join(t.TempDir(), "t.pl")
		require.NoError(t, os.WriteFile(file, []byte(shebang+"\n"+importSource), 0o644))
		out, _ := runPSCErr(t, append(append([]string{"check"}, args...), file)...)
		return strings.Contains(out, "error: call to length") && !strings.Contains(out, "nothing psc read declares")
	}

	assert.True(t, located("#!/usr/bin/perl -Ix/lib"), "Q in x/lib is located")
	assert.True(t, located("#!/usr/bin/env perl -w -I x/lib"), "after env, another switch, and a space")
	assert.True(t, located("#!/usr/bin/perl -Ihid -Ix/lib"), "the last #! -I comes first")
	assert.True(t, located("#!/usr/bin/perl -lIx/lib"), "bundled after -l")
	assert.True(t, located("#!/usr/bin/perl -0Ix/lib"), "bundled after -0")
	assert.True(t, located("#!/usr/bin/perl -Ihid -Ix lib"), "-I runs over spaces to the next -: \"x lib\"")
	assert.True(t, located("#!/usr/bin/perl -Ix/lib", "-I", "hid"), "#! -I comes ahead of the command line's")

	// The controls.
	assert.False(t, located("#!/usr/bin/perl"), "no -I, nothing located")
	assert.False(t, located("#!/usr/bin/perl -Ix/lib -Ihid"), "the hidden one, last, comes first")
	assert.False(t, located("#!/bin/sh -Ix/lib"), "a #! line not naming perl is not perl's")
	assert.False(t, located("#!/bin/sh -- # -*- perl -*- -Ix/lib"), "-*- ends perl's switches")
	assert.False(t, located("#!/usr/bin/perl -Ix lib -Ihid"), "the hidden one, last, comes first")
	assert.False(t, located("# -Ix/lib\n#!/usr/bin/perl -Ix/lib"), "only the first line is a #! line")
}
