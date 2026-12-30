// ABOUTME: Runs tools that "pvm tool add" installed through pvx
// ABOUTME: Covers which perl and modules they get, and what comes before them

package pvx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/tool/install"
)

// installTool installs a tool called name that uses a module of its own and
// says so. It records perlVersion as the perl it was installed for.
func installTool(t *testing.T, name, perlVersion string) {
	t.Helper()
	storage, err := install.NewToolStorage()
	require.NoError(t, err)
	path := storage.GetToolPath(name)
	require.NoError(t, storage.SaveMetadata(&install.ToolMetadata{
		ToolName: name, InstallPath: path, PerlVersion: perlVersion,
		BinPath: filepath.Join(path, "bin"), LocalLibPath: filepath.Join(path, "lib", "perl5"),
	}))
	require.NoError(t, os.WriteFile(filepath.Join(path, "lib", "perl5", "ToolDep.pm"),
		[]byte("package ToolDep; sub name { 'installed' } 1;"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(path, "bin", name), []byte(
		"#!/no/such/perl\nuse ToolDep; print ToolDep::name(), qq( [@ARGV] ), eval { require My::Dep } ? 'project' : 'alone';"), 0o755))
}

func TestInstalledToolIsFound(t *testing.T) {
	perlExe := inProject(t)
	// Not a name that pvx knows
	installTool(t, "mytool", perlExe)

	out, code := runPvx(t, "mytool", "-x", "y")
	assert.Equal(t, 0, code, out)
	assert.Equal(t, "installed [-x y] alone", out, "with its own modules, not the project's")

	out, code = runPvx(t, "--isolation", "local", "mytool")
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, "installed")
}

// A tool's compiled modules work only with the perl it was installed for.
func TestInstalledToolRunsOnItsOwnPerl(t *testing.T) {
	perlExe := inProject(t)
	installTool(t, "mytool", filepath.Join(t.TempDir(), "its-own-perl"))

	out, code := runPvx(t, "mytool")
	assert.NotEqual(t, 0, code, out)

	out, code = runPvx(t, "-p", perlExe, "mytool")
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, "installed")
}

func TestProjectsToolComesFirst(t *testing.T) {
	perlExe := inProject(t)
	installTool(t, "perltidy", perlExe)

	out, code := runPvx(t, "-p", perlExe, "perltidy", "-b")
	assert.Equal(t, 0, code, out)
	assert.NotContains(t, out, "installed")

	// With isolation there is no project
	out, code = runPvx(t, "-p", perlExe, "--isolation", "clean", "perltidy", "-b")
	assert.Equal(t, 0, code, out)
	assert.Contains(t, out, "installed")
}

// A program of the project runs by name, also when pvx does not know the name.
func TestProjectsProgramRunsByName(t *testing.T) {
	perlExe := inProject(t)
	require.NoError(t, os.WriteFile("local/bin/myapp", []byte("print 'my app'"), 0o755))

	out, code := runPvx(t, "-p", perlExe, "myapp")
	assert.Equal(t, 0, code, out)
	assert.Equal(t, "my app", out)
}
