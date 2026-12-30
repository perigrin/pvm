// ABOUTME: Runs real commands through pvx inside a project
// ABOUTME: Covers whose flags are whose, which perl runs a tool and which modules it finds

package pvx

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/cli"
)

// inProject starts the test in a project with a module in lib and one in
// local. It returns the perl to pass to -p.
func inProject(t *testing.T) string {
	t.Helper()
	perlExe := isolatePvx(t)
	files := map[string]string{
		"cpanfile":                  "",
		"lib/My/App.pm":             "package My::App; use My::Dep; sub hi { 'hi ' . My::Dep::name() } 1;",
		"local/lib/perl5/My/Dep.pm": "package My::Dep; sub name { 'dep' } 1;",
		"bin/run.pl":                "use My::App; print My::App::hi(), qq( [@ARGV]\n);",
		"t/app.t":                   "use Test::More tests => 1; use My::App; is(My::App::hi(), 'hi dep');",
		// A #! line that names a perl that is not there, as a tool has when
		// its perl was built elsewhere.
		"local/bin/perltidy": "#!/no/such/perl\nuse My::Dep; print qq($^X @ARGV\n);",
	}
	for name, content := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(name), 0o755))
		require.NoError(t, os.WriteFile(name, []byte(content), 0o755))
	}
	return perlExe
}

// runPvx runs pvx with args and returns what it printed and its exit code.
func runPvx(t *testing.T, args ...string) (string, int) {
	t.Helper()
	cli.ResetGlobalState()
	t.Cleanup(cli.ResetGlobalState)
	exitCode := 0
	original := osExit
	osExit = func(code int) { exitCode = code }
	defer func() { osExit = original }()

	var out bytes.Buffer
	cmd := NewCommand()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	require.NoError(t, cmd.Execute(), "pvx %v", args)
	return out.String(), exitCode
}

func TestFlagsAfterTheCommandBelongToIt(t *testing.T) {
	perlExe := inProject(t)

	out, code := runPvx(t, "-p", perlExe, "bin/run.pl", "-v", "--perl", "x", "-Z")
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, "[-v --perl x -Z]")

	out, code = runPvx(t, "-p", perlExe, "perl", "-wc", "-Ilib", "bin/run.pl")
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, "syntax OK")

	// Quotes and backslashes reach the tool as they were typed.
	out, code = runPvx(t, "-p", perlExe, "perl", "-e", `print "<$_>" for @ARGV`, `it's`, `C:\\dir\`)
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, `<it's><C:\\dir\>`)
}

func TestProveRunsTheProjectsTests(t *testing.T) {
	perlExe := inProject(t)

	out, code := runPvx(t, "-p", perlExe, "prove", "-r", "t")
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, "Result: PASS")

	require.NoError(t, os.WriteFile("t/bad.t", []byte("use Test::More tests => 1; ok(0);"), 0o644))
	out, code = runPvx(t, "-p", perlExe, "prove", "-r", "t")
	assert.NotEqual(t, 0, code, out)
	assert.Contains(t, out, "Result: FAIL")
}

func TestToolRunsUnderTheSelectedPerl(t *testing.T) {
	perlExe := inProject(t)
	realPerl, code := runPvx(t, "-p", perlExe, "-e", "print $^X")
	require.Equal(t, 0, code)

	out, code := runPvx(t, "-p", perlExe, "perltidy", "-b")
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, realPerl+" -b\n")
}

func TestMissingToolIsAnError(t *testing.T) {
	perlExe := inProject(t)
	t.Setenv("PATH", filepath.Dir(perlExe))

	out, code := runPvx(t, "-p", perlExe, "minicpan")
	assert.NotEqual(t, 0, code)
	assert.Contains(t, out, "minicpan")
}

func TestProjectModulesAreFound(t *testing.T) {
	perlExe := inProject(t)

	for _, args := range [][]string{
		{"bin/run.pl"},
		{"-e", "use My::App; print My::App::hi()"},
	} {
		out, code := runPvx(t, append([]string{"-p", perlExe}, args...)...)
		assert.Equal(t, 0, code, out)
		assert.Contains(t, out, "hi dep", args)
	}

	t.Run("from a directory below the project", func(t *testing.T) {
		t.Chdir("bin")
		out, code := runPvx(t, "-p", perlExe, "run.pl")
		assert.Equal(t, 0, code, out)
		assert.Contains(t, out, "hi dep")
	})

	t.Run("with global isolation in the configuration", func(t *testing.T) {
		require.NoError(t, os.MkdirAll(".pvm", 0o755))
		require.NoError(t, os.WriteFile(".pvm/pvm.toml", []byte("[pvx]\nisolation_level = \"global\"\n"), 0o644))
		out, code := runPvx(t, "-p", perlExe, "-e", "print $ENV{PVM_ISOLATION_DIR} // 'none'")
		require.Equal(t, 0, code)
		require.Contains(t, out, "none", "the configuration is not in use")

		out, code = runPvx(t, "-p", perlExe, "bin/run.pl")
		assert.Equal(t, 0, code, out)
		assert.Contains(t, out, "hi dep")
	})
}

// Asking for isolation leaves the project's modules out.
func TestIsolationLeavesProjectModulesOut(t *testing.T) {
	perlExe := inProject(t)

	for _, flags := range [][]string{
		{"--isolation", "clean"}, {"--isolation", "local"}, {"--isolation", "global"},
		{"--isolated"}, {"--isolation-dir", filepath.Join(t.TempDir(), "iso")}, {"--name", "mine"},
	} {
		out, code := runPvx(t, append(append([]string{"-p", perlExe}, flags...), "bin/run.pl")...)
		assert.NotEqual(t, 0, code, "%v: %s", flags, out)
		assert.Contains(t, out, "Can't locate My/App.pm", flags)
	}
}

func TestOutsideAProjectNothingIsAdded(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the temporary directory can be below a project there")
	}
	perlExe := isolatePvx(t)
	require.NoError(t, os.MkdirAll("lib/My", 0o755))
	require.NoError(t, os.WriteFile("lib/My/Own.pm", []byte("package My::Own; 1;"), 0o644))

	out, code := runPvx(t, "-p", perlExe, "-e", "use My::Own")
	assert.NotEqual(t, 0, code)
	assert.Contains(t, out, "Can't locate My/Own.pm")
}
