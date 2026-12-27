// ABOUTME: Runs real scripts through pvx to check which perl they get
// ABOUTME: Covers -p, the PATH scripts inherit and scripts whose #! line names pvx

package pvx

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/perl"
)

// isolatePvx keeps the user's pvm out of the test and returns the perl on PATH.
func isolatePvx(t *testing.T) string {
	t.Helper()
	perlExe, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	t.Setenv("PVM_PERL_REGISTRY", filepath.Join(tmp, "registry.json"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "config"))
	t.Setenv("PVM_SKIP_NETWORK_CALLS", "1")
	t.Setenv("PVM_PERL_VERSION", "")
	t.Setenv("PLENV_VERSION", "")
	t.Setenv("PERLBREW_PERL", "")
	t.Chdir(tmp)
	return perlExe
}

func TestPerlFlagNamesAPerlOrFails(t *testing.T) {
	perlExe := isolatePvx(t)
	run := func(perlVersion string) (string, error) {
		return ExecuteInlineCode(&ExecutionOptions{
			PerlVersion: perlVersion, InlineCode: "print 'ran'", IsolationLevel: IsolationGlobal,
		})
	}

	out, err := run(perlExe)
	require.NoError(t, err)
	assert.Equal(t, "ran", out)

	for _, missing := range []string{"5.99.0", filepath.Join(t.TempDir(), "no-such-perl")} {
		out, err := run(missing)
		require.Error(t, err)
		assert.Empty(t, out)
		assert.Contains(t, err.Error(), missing)
	}
}

// Strawberry Perl's install folder is itself named perl.
func TestRunsSystemPerlInFolderNamedPerl(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a symlink to a perl that finds its own library")
	}
	perlExe := isolatePvx(t)
	root := filepath.Join(t.TempDir(), "Strawberry", "perl")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "bin"), 0o755))
	require.NoError(t, os.Symlink(perlExe, filepath.Join(root, "bin", "perl")))
	require.NoError(t, perl.RegisterVersion(perl.VersionInfo{Version: "5.99.0", InstallPath: root, Source: "system"}))

	for _, version := range []string{"system", "5.99.0"} {
		out, err := ExecuteInlineCode(&ExecutionOptions{
			PerlVersion: version, InlineCode: "print 'ran'", IsolationLevel: IsolationGlobal,
		})
		require.NoError(t, err, version)
		assert.Equal(t, "ran", out, version)
	}
}

// perl hands a script to the program its #! line names when that name has no
// "perl" in it, so a script that names pvx would start pvx again without end.
func TestScriptWhoseShebangNamesPvxRunsOnce(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no #! lines on Windows")
	}
	perlExe := isolatePvx(t)
	dir := t.TempDir()
	// Stands in for pvx, so that a regression fails instead of looping.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "pvx"), []byte("#!/bin/sh\necho started pvx again\n"), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	for _, shebang := range []string{"#!/usr/bin/env pvx", "#!/usr/bin/env -S pvm run", "#!" + filepath.Join(dir, "pvx")} {
		script := filepath.Join(dir, "s.pl")
		require.NoError(t, os.WriteFile(script, []byte(shebang+"\nprint __LINE__, ' ', $^X, ' ', <DATA>;\n__DATA__\ndata\n"), 0o644))
		out, err := ExecuteScript(&ExecutionOptions{
			PerlVersion: perlExe, ScriptPath: script, IsolationLevel: IsolationGlobal,
		})
		require.NoError(t, err, shebang)
		realPerl, err := exec.Command(perlExe, "-e", "print $^X").Output()
		require.NoError(t, err)
		assert.Equal(t, "2 "+string(realPerl)+" data\n", out, shebang)
	}
}

// What a script starts by name comes from the perl that runs the script.
func TestSelectedPerlIsFirstOnPath(t *testing.T) {
	realPerl := isolatePvx(t)
	bin := filepath.Join(t.TempDir(), "bin")
	require.NoError(t, os.MkdirAll(bin, 0o755))
	perlExe := filepath.Join(bin, filepath.Base(realPerl))
	if err := os.Symlink(realPerl, perlExe); err != nil {
		t.Skip("no symlinks here")
	}
	printPath := "print $ENV{PATH}"

	for _, level := range []IsolationLevel{IsolationGlobal, IsolationLocal, IsolationClean} {
		out, err := ExecuteInlineCode(&ExecutionOptions{PerlVersion: perlExe, InlineCode: printPath, IsolationLevel: level})
		require.NoError(t, err)
		dirs := filepath.SplitList(out)
		if level == IsolationGlobal {
			assert.Equal(t, bin, dirs[0])
		} else {
			// What is installed in the isolated environment comes first
			assert.Equal(t, bin, dirs[1], level)
		}
	}

	script := filepath.Join(t.TempDir(), "s.pl")
	require.NoError(t, os.WriteFile(script, []byte(printPath), 0o644))
	out, err := ExecuteScript(&ExecutionOptions{PerlVersion: perlExe, ScriptPath: script, IsolationLevel: IsolationGlobal})
	require.NoError(t, err)
	assert.Equal(t, bin, filepath.SplitList(out)[0])

	// A perl that PATH already finds moves nothing ahead of the user's own order.
	mine := t.TempDir()
	path := strings.Join([]string{mine, bin, os.Getenv("PATH")}, string(os.PathListSeparator))
	t.Setenv("PATH", path)
	out, err = ExecuteInlineCode(&ExecutionOptions{PerlVersion: perlExe, InlineCode: printPath, IsolationLevel: IsolationGlobal})
	require.NoError(t, err)
	assert.Equal(t, path, out)
}
