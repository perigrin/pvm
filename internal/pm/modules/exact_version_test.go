// ABOUTME: Installs releases that are not the latest, using a real perl
// ABOUTME: The archives come from a local server, so no network is needed

package modules

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/cpan"
)

// releaseCPAN is testCPAN with older releases, as MetaCPAN has them.
type releaseCPAN struct {
	*cpan.ProviderMock
	older map[string]*cpan.ModuleInfo // "Module constraint" to a release
	asked []string
}

func (c *releaseCPAN) FindRelease(_ context.Context, name, constraint string) (*cpan.ModuleInfo, error) {
	c.asked = append(c.asked, name+" "+constraint)
	if info := c.older[name+" "+constraint]; info != nil {
		return info, nil
	}
	return nil, &cpan.ProviderError{Source: "mock", Code: "not_found", Message: "CPAN has no release for " + name + " " + constraint}
}

// older describes version of module, served by the same server as its latest.
func older(t *testing.T, provider cpan.Provider, module, version string, dependencies ...*cpan.Dependency) *cpan.ModuleInfo {
	t.Helper()
	latest, err := provider.GetModuleInfo(context.Background(), module)
	require.NoError(t, err)
	info := *latest
	info.Version, info.DistributionVersion = version, version
	info.DistributionFile = strings.Replace(latest.DistributionFile, "-1.0.tar.gz", "-"+version+".tar.gz", 1)
	info.Dependencies = dependencies
	return &info
}

// buildEnvironment gives a perl that can build a distribution, and directories of the test's own.
func buildEnvironment(t *testing.T) string {
	t.Helper()
	perlPath, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	makeCmd, _ := detectMakeCommand(perlPath)
	if _, err := exec.LookPath(makeCmd); err != nil {
		t.Skipf("no %s on PATH", makeCmd)
	}
	for _, name := range []string{"XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, t.TempDir())
	}
	t.Chdir(t.TempDir())
	return perlPath
}

func installedVersion(t *testing.T, perlPath, dir, module string) string {
	t.Helper()
	out, err := exec.Command(perlPath, "-I"+filepath.Join(dir, "lib", "perl5"), "-M"+module, "-e", "print "+module+"->VERSION").CombinedOutput()
	require.NoError(t, err, "%s", out)
	return string(out)
}

func TestInstallModuleInstallsTheVersionAskedFor(t *testing.T) {
	perlPath := buildEnvironment(t)
	mock := testCPAN(t, map[string][]*cpan.Dependency{
		"PvmT::App":  {requires("PvmT::New", "0")},
		"PvmT::New":  nil,
		"PvmT::Old":  nil,
		"PvmT::Deep": nil,
	})
	provider := &releaseCPAN{ProviderMock: mock}
	provider.older = map[string]*cpan.ModuleInfo{
		"PvmT::App == 0.5": older(t, mock, "PvmT::App", "0.5", requires("PvmT::Old", "== 0.3")),
		"PvmT::Old == 0.3": older(t, mock, "PvmT::Old", "0.3", requires("PvmT::Deep", "0")),
	}
	dir := t.TempDir()
	result, err := InstallModule(&ModuleInstallOptions{
		ModuleName: "PvmT::App", VersionConstraint: "== 0.5", PerlPath: perlPath, InstallDir: dir, Provider: provider, NoTest: true, Cleanup: true,
	})
	require.NoError(t, err)
	assert.Equal(t, "0.5", result.Version)
	assert.Equal(t, "0.5", installedVersion(t, perlPath, dir, "PvmT::App"))
	assert.Equal(t, "0.3", installedVersion(t, perlPath, dir, "PvmT::Old"), "what 0.5 needs, at the version it needs")
	assert.Equal(t, "1.0", installedVersion(t, perlPath, dir, "PvmT::Deep"), "which needs what its latest does not")
	require.Len(t, result.Dependencies, 1, "and nothing that only the latest needs")
}

func TestInstallModuleAsksOnlyWhenTheLatestWillNotDo(t *testing.T) {
	perlPath := buildEnvironment(t)
	provider := &releaseCPAN{ProviderMock: testCPAN(t, map[string][]*cpan.Dependency{"PvmT::App": nil})}
	dir := t.TempDir()
	// 0.09 is older than 1.0, and 0.9 is the same as 0.900: perl compares versions.
	for _, constraint := range []string{"", "0.09", ">= 0.900, < 1.1", "== 1.000"} {
		result, err := InstallModule(&ModuleInstallOptions{
			ModuleName: "PvmT::App", VersionConstraint: constraint, PerlPath: perlPath, InstallDir: dir, Provider: provider, NoTest: true, Cleanup: true,
		})
		require.NoError(t, err, constraint)
		assert.Equal(t, "1.0", result.Version, constraint)
	}
	assert.Empty(t, provider.asked)
}

func TestInstallModuleWithoutTheVersionAskedFor(t *testing.T) {
	perlPath := buildEnvironment(t)
	mock := testCPAN(t, map[string][]*cpan.Dependency{"PvmT::App": nil})
	for name, provider := range map[string]cpan.Provider{
		"CPAN has none":                &releaseCPAN{ProviderMock: mock},
		"the source has only the last": mock,
	} {
		dir := t.TempDir()
		_, err := InstallModule(&ModuleInstallOptions{
			ModuleName: "PvmT::App", VersionConstraint: "== 9", PerlPath: perlPath, InstallDir: dir, Provider: provider, NoTest: true,
		})
		require.Error(t, err, name)
		assert.Contains(t, err.Error(), "PvmT::App == 9", name)
		assert.NoFileExists(t, filepath.Join(dir, "lib", "perl5", "PvmT", "App.pm"), name)
	}
}

func TestInstallModuleRefusesAChangedArchive(t *testing.T) {
	perlPath := buildEnvironment(t)
	mock := testCPAN(t, map[string][]*cpan.Dependency{"PvmT::App": nil})
	info := older(t, mock, "PvmT::App", "0.5")
	resp, err := http.Get(info.DistributionFile)
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	_ = resp.Body.Close()
	sum := sha256.Sum256(body)
	install := func(checksum string) error {
		info.SHA256 = checksum
		_, err := InstallModule(&ModuleInstallOptions{
			ModuleName: "PvmT::App", VersionConstraint: "== 0.5", PerlPath: perlPath, InstallDir: t.TempDir(), NoTest: true,
			Provider: &releaseCPAN{ProviderMock: mock, older: map[string]*cpan.ModuleInfo{"PvmT::App == 0.5": info}},
		})
		return err
	}
	wrong := strings.Repeat("0", 64)
	err = install(wrong)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "checksum")
	// The refused file must not be left where the next install finds it.
	require.NoError(t, install(hex.EncodeToString(sum[:])))
	// And one that was cached is checked again.
	require.Error(t, install(wrong))
}

func TestSelfContainedInstallCountsOnlyCoreAndItsOwnLibrary(t *testing.T) {
	perlPath := buildEnvironment(t)
	extra := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(extra, "PvmT"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(extra, "PvmT", "Base.pm"), []byte("package PvmT::Base; our $VERSION = '1.0'; 1;"), 0o644))
	// A perl that comes with more than perl does, as Apple's and Debian's do.
	t.Setenv("PERL5OPT", "-I"+extra)
	provider := testCPAN(t, map[string][]*cpan.Dependency{
		"PvmT::App":  {requires("PvmT::Base", "0"), requires("File::Spec", "0")},
		"PvmT::Base": nil,
	})
	for selfContained, want := range map[bool]int{false: 0, true: 1} {
		dir := t.TempDir()
		for range 2 { // the second time its own library has it
			result, err := InstallModule(&ModuleInstallOptions{
				ModuleName: "PvmT::App", PerlPath: perlPath, InstallDir: dir, Provider: provider, NoTest: true, Cleanup: true, SelfContained: selfContained,
			})
			require.NoError(t, err)
			assert.Len(t, result.Dependencies, want, "self-contained: %t", selfContained)
			want = 0
		}
	}
}

func TestInstallModuleInstallsWhatConfiguringItAdds(t *testing.T) {
	perlPath := buildEnvironment(t)
	added := func(name string) *cpan.Dependency {
		return &cpan.Dependency{Name: name, Version: "0.5", Phase: "dynamic"}
	}
	provider := testCPAN(t, map[string][]*cpan.Dependency{
		"PvmT::App":  {requires("PvmT::Mid", "0")},
		"PvmT::Mid":  {added("PvmT::Fast"), added("File::Spec")},
		"PvmT::Fast": {requires("PvmT::Base", "0"), added("PvmT::Mid")}, // and back again
		"PvmT::Base": nil,
	})
	install := func(skip bool) string {
		dir := t.TempDir()
		_, err := InstallModule(&ModuleInstallOptions{
			ModuleName: "PvmT::Mid", PerlPath: perlPath, InstallDir: dir, Provider: provider, NoTest: true, Cleanup: true, SkipDependencies: skip,
		})
		require.NoError(t, err)
		return dir
	}
	dir := t.TempDir()
	_, err := InstallModule(&ModuleInstallOptions{ModuleName: "PvmT::App", PerlPath: perlPath, InstallDir: dir, Provider: provider, NoTest: true, Cleanup: true})
	require.NoError(t, err)
	for _, module := range []string{"PvmT::App", "PvmT::Mid", "PvmT::Fast", "PvmT::Base"} {
		assert.Equal(t, "1.0", installedVersion(t, perlPath, dir, module))
	}
	assert.FileExists(t, filepath.Join(install(false), "lib", "perl5", "PvmT", "Fast.pm"))
	assert.NoFileExists(t, filepath.Join(install(true), "lib", "perl5", "PvmT", "Fast.pm"), "with --skip-deps")
}

func TestParseNeeded(t *testing.T) {
	want := []cpan.Dependency{{Name: "PvmT::Fast", Version: "0.5"}, {Name: "PvmT::Range", Version: ">= 1, < 2"}}
	assert.Equal(t, want, parseNeeded("PvmT::Fast\t0.5\nPvmT::Range\t>= 1, < 2\n"))
	assert.Equal(t, want, parseNeeded("PvmT::Fast\t0.5\r\nPvmT::Range\t>= 1, < 2\r\n"), "as perl writes lines on Windows")
	assert.Empty(t, parseNeeded(""))
}
