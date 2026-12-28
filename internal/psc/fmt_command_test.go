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
	run := func(in string, args ...string) (out, errs string, err error) {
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
	text := func(t *testing.T, path string) string {
		b, err := os.ReadFile(path)
		require.NoError(t, err)
		return string(b)
	}

	t.Run("in place", func(t *testing.T) {
		dir := tree(t)
		a, right := filepath.Join(dir, "a.pl"), filepath.Join(dir, "lib", "Right.pm")
		require.NoError(t, os.Chmod(a, 0o750))
		out, errs, err := run("", dir)
		assert.Error(t, err, "bad.t could not be formatted")
		assert.Equal(t, a+"\n", out)
		assert.Contains(t, errs, "bad.t:2:1: error: syntax error")
		assert.Equal(t, after, text(t, a))
		assert.Equal(t, "if ($x {\n", text(t, filepath.Join(dir, "bad.t")))
		assert.Equal(t, before, text(t, filepath.Join(dir, "notes.txt")))
		info, err := os.Stat(a)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o750), info.Mode())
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
}
