// ABOUTME: Tests for the module manager
// ABOUTME: Tests the module management functionality

package modules

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompareVersions(t *testing.T) {
	testCases := []struct {
		v1       string
		v2       string
		expected int
	}{
		// Equal versions
		{"1.0.0", "1.0.0", 0},
		{"v1.0.0", "1.0.0", 0},
		{"1.0.0", "v1.0.0", 0},

		// Greater than
		{"1.0.1", "1.0.0", 1},
		{"1.1.0", "1.0.0", 1},
		{"2.0.0", "1.0.0", 1},
		{"1.0.0", "0.9.9", 1},
		{"1.0.0", "0.1.0", 1},

		// Less than
		{"1.0.0", "1.0.1", -1},
		{"1.0.0", "1.1.0", -1},
		{"1.0.0", "2.0.0", -1},
		{"0.9.9", "1.0.0", -1},
		{"0.1.0", "1.0.0", -1},

		// Different length versions
		{"1.0", "1.0.0", 0},
		{"1", "1.0.0", 0},
		{"1.0.0.0", "1.0.0", 0},
		{"1.0.1", "1.0", 1},
		{"1.0", "1.0.1", -1},

		// Dev versions (ignoring suffix for now)
		{"1.0.0_01", "1.0.0", 0},
		{"1.0.0_01", "1.0.0_02", 0},
	}

	for _, tc := range testCases {
		t.Run(tc.v1+"_vs_"+tc.v2, func(t *testing.T) {
			result := compareVersions(tc.v1, tc.v2)
			assert.Equal(t, tc.expected, result, "Expected compareVersions(%s, %s) to be %d, got %d",
				tc.v1, tc.v2, tc.expected, result)
		})
	}
}

func TestModuleBundleInfo(t *testing.T) {
	// Test serialization and deserialization of bundle info
	bundle := &ModuleBundleInfo{
		Name:        "Test Bundle",
		Description: "Test bundle for testing",
		PerlVersion: "5.36.0",
		Modules: []*ModuleBundleEntry{
			{
				Name:              "Test::Module1",
				VersionConstraint: ">=1.0.0",
			},
			{
				Name:              "Test::Module2",
				VersionConstraint: ">=2.0.0",
				IsDev:             true,
			},
			{
				Name:              "Test::Module3",
				VersionConstraint: ">=3.0.0",
				IsOptional:        true,
			},
		},
	}

	// Convert to JSON
	data, err := json.Marshal(bundle)
	assert.NoError(t, err, "Should marshal to JSON without error")
	assert.NotEmpty(t, data, "JSON data should not be empty")

	// Convert back from JSON
	var newBundle ModuleBundleInfo
	err = json.Unmarshal(data, &newBundle)
	assert.NoError(t, err, "Should unmarshal from JSON without error")

	// Check equal values
	assert.Equal(t, bundle.Name, newBundle.Name, "Bundle name should match")
	assert.Equal(t, bundle.Description, newBundle.Description, "Bundle description should match")
	assert.Equal(t, bundle.PerlVersion, newBundle.PerlVersion, "Perl version should match")
	assert.Equal(t, len(bundle.Modules), len(newBundle.Modules), "Number of modules should match")

	// Check modules
	for i, mod := range bundle.Modules {
		assert.Equal(t, mod.Name, newBundle.Modules[i].Name, "Module name should match")
		assert.Equal(t, mod.VersionConstraint, newBundle.Modules[i].VersionConstraint, "Version constraint should match")
		assert.Equal(t, mod.IsDev, newBundle.Modules[i].IsDev, "IsDev flag should match")
		assert.Equal(t, mod.IsOptional, newBundle.Modules[i].IsOptional, "IsOptional flag should match")
	}
}

// installFakeModule puts a module with a .packlist where the perl on PATH
// looks for installed modules, and returns that perl and the module's file.
func installFakeModule(t *testing.T, name string) (perlPath, pmFile string) {
	t.Helper()
	perlPath, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	arch, err := exec.Command(perlPath, "-MConfig", "-e", "print $Config{archname}").Output()
	require.NoError(t, err)

	lib := t.TempDir()
	rel := filepath.FromSlash(strings.ReplaceAll(name, "::", "/"))
	pmFile = filepath.Join(lib, rel+".pm")
	packlist := filepath.Join(lib, string(arch), "auto", rel, ".packlist")
	require.NoError(t, os.MkdirAll(filepath.Dir(pmFile), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Dir(packlist), 0o755))
	require.NoError(t, os.WriteFile(pmFile, []byte("package "+name+";\nour $VERSION = '1.23';\n1;\n"), 0o644))
	require.NoError(t, os.WriteFile(packlist, []byte(filepath.ToSlash(pmFile)+"\n"), 0o644))
	t.Setenv("PERL5LIB", lib)
	return perlPath, pmFile
}

func moduleNames(mods []*InstalledModule) []string {
	var names []string
	for _, m := range mods {
		names = append(names, m.Name)
	}
	return names
}

func TestListInstalledModules(t *testing.T) {
	perlPath, _ := installFakeModule(t, "Acme::PvmFake")

	mods, err := ListInstalledModules(&ModuleListOptions{PerlPath: perlPath, Pattern: "^Acme::PvmFake$"})
	require.NoError(t, err)
	require.Len(t, mods, 1)
	assert.Equal(t, "1.23", mods[0].Version)
	assert.False(t, mods[0].CoreModule)
}

func TestListInstalledModulesCoreOnlyWhenAsked(t *testing.T) {
	// Text::Wrap ships with every perl, so this copy counts as a core module.
	perlPath, _ := installFakeModule(t, "Text::Wrap")

	mods, err := ListInstalledModules(&ModuleListOptions{PerlPath: perlPath})
	require.NoError(t, err)
	assert.NotContains(t, moduleNames(mods), "Text::Wrap")

	mods, err = ListInstalledModules(&ModuleListOptions{PerlPath: perlPath, IncludeCore: true})
	require.NoError(t, err)
	assert.Contains(t, moduleNames(mods), "Text::Wrap")
}

func TestCheckOutdatedModules(t *testing.T) {
	perlPath, _ := installFakeModule(t, "Acme::PvmFake")

	outdated, err := CheckOutdatedModules(
		&CheckOutdatedOptions{PerlPath: perlPath, Pattern: "^Acme::PvmFake$"},
		func(string) (string, error) { return "1.24", nil })
	require.NoError(t, err)
	require.Len(t, outdated, 1)
	assert.Equal(t, "1.23", outdated[0].InstalledVersion)
}

func TestRemoveModule(t *testing.T) {
	perlPath, pmFile := installFakeModule(t, "Acme::PvmFake")

	_, err := RemoveModule(&RemoveModuleOptions{ModuleName: "Acme::PvmFake", PerlPath: perlPath})
	require.NoError(t, err)
	assert.NoFileExists(t, pmFile)

	mods, err := ListInstalledModules(&ModuleListOptions{PerlPath: perlPath, Pattern: "^Acme::PvmFake$"})
	require.NoError(t, err)
	assert.Empty(t, mods)
}

func TestRemoveModuleThatCannotBeRemoved(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a user who cannot delete from a read-only directory")
	}
	perlPath, pmFile := installFakeModule(t, "Acme::PvmFake")
	require.NoError(t, os.Chmod(filepath.Dir(pmFile), 0o555))
	t.Cleanup(func() { _ = os.Chmod(filepath.Dir(pmFile), 0o755) })

	_, err := RemoveModule(&RemoveModuleOptions{ModuleName: "Acme::PvmFake", PerlPath: perlPath})
	require.ErrorContains(t, err, "Cannot remove")
}
