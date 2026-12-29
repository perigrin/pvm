// ABOUTME: Tests for the psc fmt command: files changed in place, --check, standard input and files left alone.
// ABOUTME: Covers permissions, symbolic links, unchanged files and what the command says and returns.

package psc_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/psc"
)

// runFmt is what psc fmt with args prints and returns, with in on its standard input.
func runFmt(in string, args ...string) (out, errs string, err error) {
	cmd := psc.NewCommand()
	var o, e strings.Builder
	cmd.SetArgs(append([]string{"fmt"}, args...))
	cmd.SetIn(strings.NewReader(in))
	cmd.SetOut(&o)
	cmd.SetErr(&e)
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	err = cmd.Execute()
	return o.String(), e.String(), err
}

func TestFmtCommand(t *testing.T) {
	const before, after = "if($x){\n  go( );\n}\n", "if ($x) {\n    go();\n}\n"
	long := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)

	// tree is a directory with a file to change, one that is right, one psc cannot read and one that is not Perl.
	tree := func(t *testing.T) string {
		dir := t.TempDir()
		for name, text := range map[string]string{"a.pl": before, "lib/Right.pm": after, "bad.t": "if ($x {\n", "notes.txt": before} {
			path := filepath.Join(dir, name)
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
			require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
			require.NoError(t, os.Chtimes(path, long, long))
		}
		return dir
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // not the settings of whoever runs this
	run := runFmt
	text := func(t *testing.T, path string) string {
		b, err := os.ReadFile(path)
		require.NoError(t, err)
		return string(b)
	}

	t.Run("in place", func(t *testing.T) {
		dir := tree(t)
		a, right := filepath.Join(dir, "a.pl"), filepath.Join(dir, "lib", "Right.pm")
		require.NoError(t, os.Chmod(a, 0o750))
		was, err := os.Stat(a) // Windows has no 0o750
		require.NoError(t, err)
		out, errs, err := run("", dir)
		assert.Error(t, err, "bad.t could not be formatted")
		assert.Equal(t, a+"\n", out)
		assert.Contains(t, errs, "bad.t:2:1: error: syntax error")
		assert.Equal(t, after, text(t, a))
		assert.Equal(t, "if ($x {\n", text(t, filepath.Join(dir, "bad.t")))
		assert.Equal(t, before, text(t, filepath.Join(dir, "notes.txt")))
		info, err := os.Stat(a)
		require.NoError(t, err)
		assert.Equal(t, was.Mode(), info.Mode())
		info, err = os.Stat(right)
		require.NoError(t, err)
		assert.True(t, info.ModTime().Equal(long), "a file that needs no change is not written")
		left, err := filepath.Glob(filepath.Join(dir, ".psc-fmt-*"))
		require.NoError(t, err)
		assert.Empty(t, left)

		out, errs, err = run("", a, right)
		assert.NoError(t, err)
		assert.Empty(t, out+errs)
	})

	t.Run("check", func(t *testing.T) {
		dir := tree(t)
		a := filepath.Join(dir, "a.pl")
		out, errs, err := run("", "--check", a, filepath.Join(dir, "lib"))
		assert.Error(t, err)
		assert.Empty(t, errs)
		assert.Contains(t, out, "-if($x){\n-  go( );\n+if ($x) {\n+    go();\n")
		assert.Equal(t, before, text(t, a))
		out, errs, err = run("", "--check", filepath.Join(dir, "lib"))
		assert.NoError(t, err)
		assert.Empty(t, out+errs)
	})

	t.Run("standard input", func(t *testing.T) {
		t.Chdir(t.TempDir()) // away from a .perl-version that names a perl that may not be here
		for _, in := range []string{before, after} {
			out, errs, err := run(in, "-")
			assert.NoError(t, err)
			assert.Empty(t, errs)
			assert.Equal(t, after, out)
		}
		out, errs, err := run("if ($x {\n", "-")
		assert.Error(t, err)
		assert.Contains(t, errs, "<stdin>:2:1")
		assert.Empty(t, out)
		out, _, err = run(before, "--check", "-")
		assert.Error(t, err)
		assert.Contains(t, out, "+if ($x) {\n")
	})

	t.Run("symbolic link", func(t *testing.T) {
		dir := tree(t)
		link := filepath.Join(dir, "link.pl")
		if err := os.Symlink("a.pl", link); err != nil {
			t.Skip(err)
		}
		_, _, err := run("", link)
		require.NoError(t, err)
		info, err := os.Lstat(link)
		require.NoError(t, err)
		assert.NotZero(t, info.Mode()&os.ModeSymlink, "the link is still one")
		assert.Equal(t, after, text(t, filepath.Join(dir, "a.pl")))
	})

	t.Run("a missing file does not stop the others", func(t *testing.T) {
		dir := tree(t)
		a := filepath.Join(dir, "a.pl")
		_, errs, err := run("", filepath.Join(dir, "none.pl"), a)
		assert.Error(t, err)
		assert.Contains(t, errs, "none.pl: left as it is")
		assert.Equal(t, after, text(t, a))
	})

	t.Run("a directory that cannot be read does not stop the others", func(t *testing.T) {
		dir := tree(t)
		shut := filepath.Join(dir, "a-shut")
		require.NoError(t, os.Mkdir(shut, 0o000))
		t.Cleanup(func() { _ = os.Chmod(shut, 0o755) })
		if _, err := os.ReadDir(shut); err == nil {
			t.Skip("this user reads any directory")
		}
		_, errs, err := run("", dir)
		assert.Error(t, err)
		assert.Contains(t, errs, "a-shut: left as it is")
		assert.Equal(t, after, text(t, filepath.Join(dir, "a.pl")))
	})

	t.Run("a last line without a line end", func(t *testing.T) {
		out, _, err := run("go( );", "--check", "-")
		assert.Error(t, err)
		assert.Contains(t, out, "-go( );\n\\ No newline at end of file\n+go();\n")
		assert.True(t, strings.HasSuffix(out, "+go();\n"), out)
	})

	t.Run("modules", func(t *testing.T) {
		const src, want = "use Show;\nshow <<A;\nif( $x )\nA\ngo( );\n", "use Show;\nshow <<A;\nif( $x )\nA\ngo();\n"
		lib := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(lib, "Show.pm"),
			[]byte("package Show; use Exporter 'import'; our @EXPORT = 'show'; sub show { 1 } 1;\n"), 0o644))
		out, errs, err := run(src, "-")
		assert.Error(t, err)
		assert.Empty(t, out)
		assert.Contains(t, errs, "Show")
		out, _, err = run(src, "-I", lib, "-")
		assert.NoError(t, err)
		assert.Equal(t, want, out)
		t.Setenv("PERL5LIB", lib)
		out, _, err = run(src, "-")
		assert.NoError(t, err)
		assert.Equal(t, want, out)

		// A module that turns out to filter the source is refused, not taken for one that brings nothing.
		require.NoError(t, os.WriteFile(filepath.Join(lib, "Turn.pm"),
			[]byte("package Turn; use Filter::Util::Call; sub import { filter_add(sub { 1 }) } 1;\n"), 0o644))
		out, errs, err = run("use Turn;\ngo( );\n", "-")
		assert.Error(t, err)
		assert.Empty(t, out)
		assert.Contains(t, errs, "Turn may rewrite the source")
	})

	t.Run("directories of tools and builds are passed over", func(t *testing.T) {
		dir := t.TempDir()
		at := func(name string) string { return filepath.Join(dir, name, "a.pl") }
		for _, name := range []string{"lib", ".git", "lib/.svn", "blib", "blib/.x"} {
			require.NoError(t, os.MkdirAll(filepath.Dir(at(name)), 0o755))
			require.NoError(t, os.WriteFile(at(name), []byte(before), 0o644))
		}
		_, _, err := run("", dir, filepath.Join(dir, "blib"))
		assert.NoError(t, err)
		for name, want := range map[string]string{"lib": after, ".git": before, "lib/.svn": before, "blib": after, "blib/.x": before} {
			assert.Equal(t, want, text(t, at(name)), name)
		}
		_, _, err = run("", filepath.Join(dir, ".git"))
		assert.NoError(t, err)
		assert.Equal(t, after, text(t, at(".git")))
	})
}

// TestFmtLineLength has where line_length is read from, and what is no length.
func TestFmtLineLength(t *testing.T) {
	const long = "open($handle) or die \"\u00fc\u00fc\u00fc\u00fc\";\n" // 28 characters, 32 bytes
	const broken = "open($handle)\n    or die \"\u00fc\u00fc\u00fc\u00fc\";\n"
	person, project := t.TempDir(), t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", person)
	below := filepath.Join(project, "lib")
	require.NoError(t, os.MkdirAll(below, 0o755))
	t.Chdir(below)
	set := func(t *testing.T, path, value string) {
		text := "[pvm]\ndefault_perl = \"system\"\n"
		if value != "" {
			text += "[psc.fmt]\nline_length = " + value + "\n"
		}
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}
	for _, c := range []struct{ person, project, want string }{
		{"", "", long},
		{"27", "", broken},
		{"28", "", long},
		{"", "27", broken},
		{"27", "100", long},
		{"100", "27", broken},
	} {
		set(t, filepath.Join(person, "pvm", "pvm.toml"), c.person)
		set(t, filepath.Join(project, ".pvm", "pvm.toml"), c.project)
		out, _, err := runFmt(long, "-")
		require.NoError(t, err)
		assert.Equal(t, c.want, out, "%q for the person and %q for the project", c.person, c.project)
	}
	// psc fmt never joins lines.
	out, _, err := runFmt(broken, "-")
	require.NoError(t, err)
	assert.Equal(t, broken, out)

	path := filepath.Join(below, "a.pl")
	require.NoError(t, os.WriteFile(path, []byte("go( );\n"), 0o644))
	for _, value := range []string{"0", "-78", "7.5", `"78"`} {
		for _, file := range []string{filepath.Join(person, "pvm", "pvm.toml"), filepath.Join(project, ".pvm", "pvm.toml")} {
			set(t, filepath.Join(person, "pvm", "pvm.toml"), "")
			set(t, filepath.Join(project, ".pvm", "pvm.toml"), "")
			set(t, file, value)
			out, _, err := runFmt("", path)
			assert.ErrorContains(t, err, "line_length", value)
			assert.ErrorContains(t, err, file)
			assert.Empty(t, out)
			text, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, "go( );\n", string(text), "a file is not formatted in another way than was asked for")
		}
	}
}
