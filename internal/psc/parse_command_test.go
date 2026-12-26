// ABOUTME: Tests for the psc parse command.
// ABOUTME: Covers file parsing, tree and sexpr output, and error cases.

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

func TestParseCommandExists(t *testing.T) {
	cmd := psc.NewCommand()
	require.NotNil(t, cmd)

	// Verify parse subcommand exists
	parseCmd, _, err := cmd.Find([]string{"parse"})
	require.NoError(t, err)
	require.NotNil(t, parseCmd)
	assert.Equal(t, "parse", parseCmd.Name())
}

func TestParseCommandTree(t *testing.T) {
	// Write a temp Perl file
	dir := t.TempDir()
	file := filepath.Join(dir, "test.pl")
	require.NoError(t, os.WriteFile(file, []byte("my $x = 42;\n"), 0644))

	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"parse", file})

	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)

	err := cmd.Execute()
	require.NoError(t, err)
	assert.NotEmpty(t, out.String(), "parse output should not be empty")
}

func TestParseCommandSExpr(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.pl")
	require.NoError(t, os.WriteFile(file, []byte("my $x = 42;\n"), 0644))

	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"parse", "--format", "sexpr", file})

	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)

	err := cmd.Execute()
	require.NoError(t, err)

	// the chart's symbols, which are perly.y's
	output := out.String()
	assert.True(t, strings.HasPrefix(output, "(grammar (remember) (stmtseq"), "sexpr output: %s", output)
	assert.Contains(t, output, `(KW_MY "my")`)
}

func TestParseCommandMissingFile(t *testing.T) {
	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"parse", "/nonexistent/path/missing.pl"})

	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)

	err := cmd.Execute()
	assert.Error(t, err, "parsing a missing file should return an error")
}

func TestParseCommandNoArgs(t *testing.T) {
	cmd := psc.NewCommand()
	cmd.SetArgs([]string{"parse"})

	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)

	err := cmd.Execute()
	assert.Error(t, err, "parse with no file argument should return an error")
}

// runParse runs `psc parse` with args over a file holding src.
func runParse(t *testing.T, src string, args ...string) (string, error) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "test.pl")
	require.NoError(t, os.WriteFile(file, []byte(src), 0644))

	cmd := psc.NewCommand()
	cmd.SetArgs(append(append([]string{"parse"}, args...), file))
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	err := cmd.Execute()
	return out.String(), err
}

// TestParseCommandLayers: --tree cst, the one there is, is the chart's tree in
// either format.
func TestParseCommandLayers(t *testing.T) {
	src := "my ($x) = f(); $h->{k}; print $fh \"x\";\n"
	for _, format := range []string{"tree", "sexpr"} {
		out, err := runParse(t, src, "--tree", "cst", "--format", format)
		require.NoError(t, err)
		for _, w := range []string{"KW_MY", "subscripted", "ASSIGNOP", "indirob"} {
			assert.Contains(t, out, w, "--format %s", format)
		}
	}
}

// TestParseCommandRejectsUnknownTree: a --tree other than cst is an error
// naming both, lowered among them.
func TestParseCommandRejectsUnknownTree(t *testing.T) {
	for _, tree := range []string{"hir", "lowered"} {
		_, err := runParse(t, "1;\n", "--tree", tree)
		require.Error(t, err)
		assert.Contains(t, err.Error(), tree)
		assert.Contains(t, err.Error(), "want cst")
	}
}

// TestParseCommandRejectsUnknownFormat: a --format outside the two is an
// error naming both, as --tree's is; each of the two is accepted, the
// control.
func TestParseCommandRejectsUnknownFormat(t *testing.T) {
	_, err := runParse(t, "1;\n", "--format", "json")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "json")
	assert.Contains(t, err.Error(), "tree")
	assert.Contains(t, err.Error(), "sexpr")

	for _, format := range []string{"tree", "sexpr"} {
		_, err := runParse(t, "1;\n", "--format", format)
		assert.NoError(t, err, format)
	}
}

// TestParseCommandOnBrokenFile: a file perl rejects has no tree. parse says
// what is refused, and fails.
func TestParseCommandOnBrokenFile(t *testing.T) {
	out, err := runParse(t, "my $x = );\n")
	require.Error(t, err)
	assert.Contains(t, out, "test.pl:1:9: error: syntax error: `)` closes nothing: no bracket is open here")
	assert.NotContains(t, out, "KW_MY")
}

// TestParseCommandResolvesImports: psc parse and psc analyze parse a file
// as psc check does, resolving its use statements, so they show the tree
// check analysed. My::Block, under -I, exports block with a ($&)
// prototype, so `block 'inner' => sub {...}` is a call perl compiles, and
// the `require` in its body is one t.pl loads. Where My::Block does not
// export it, perl refuses the call, and so do both, the control.
func TestParseCommandResolvesImports(t *testing.T) {
	isolatePerl(t)
	source := "use My::Block;\nblock 'inner' => sub { require Data::Dumper; };\n"
	for _, c := range []struct {
		module string
		fails  bool
	}{{exportingBlock, false}, {hiddenBlock, true}} {
		dir := t.TempDir()
		file := filepath.Join(dir, "t.pl")
		require.NoError(t, os.WriteFile(file, []byte(source), 0644))
		writeBlockModule(t, dir, c.module)

		for _, command := range []string{"parse", "analyze"} {
			out, err := runPSCErr(t, command, "-I", dir, file)
			assert.Equal(t, c.fails, err != nil, "%s, module %q:\n%s", command, c.module, out)
			assert.Equal(t, !c.fails, strings.Contains(out, "Data::Dumper"), "%s, module %q:\n%s", command, c.module, out)
		}
	}
}
