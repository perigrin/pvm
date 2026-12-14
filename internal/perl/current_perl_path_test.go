// ABOUTME: Tests that GetCurrentPerlPath returns the Perl the resolver selects.
// ABOUTME: Uses a real registry, a real .perl-version file and a real perl binary.

package perl

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// isolateResolution points the registry, home and XDG directories at a temp
// dir and clears every environment variable that selects a Perl. Home matters
// because the resolver also reads ~/.config/pvm/pvm.toml and ~/.pvm/pvm.toml.
func isolateResolution(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	t.Setenv("PVM_PERL_REGISTRY", filepath.Join(tmp, "registry.json"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "config"))
	t.Setenv("PVM_SKIP_NETWORK_CALLS", "1")
	for _, name := range []string{"PVM_PERL_VERSION", "PLENV_VERSION", "PERLBREW_PERL"} {
		t.Setenv(name, "")
		_ = os.Unsetenv(name)
	}
	return tmp
}

// installFakeVersion registers version as installed from source, with its
// install root holding bin/perl (bin/perl.exe on Windows, as pvm names it
// there) as a link to a real perl.
func installFakeVersion(t *testing.T, tmp, version, source string) string {
	t.Helper()
	realPerl, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	installDir := filepath.Join(tmp, "versions", version)
	if err := os.MkdirAll(filepath.Join(installDir, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	perlName := "perl"
	if runtime.GOOS == "windows" {
		perlName = "perl.exe"
	}
	perlPath := filepath.Join(installDir, "bin", perlName)
	if err := os.Symlink(realPerl, perlPath); err != nil {
		t.Fatal(err)
	}
	if err := RegisterVersion(VersionInfo{Version: version, InstallPath: installDir, Source: source}); err != nil {
		t.Fatal(err)
	}
	return perlPath
}

func TestGetCurrentPerlPathFollowsPerlVersionFile(t *testing.T) {
	tmp := isolateResolution(t)
	want := installFakeVersion(t, tmp, "5.99.0", "binary")

	project := filepath.Join(tmp, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".perl-version"), []byte("5.99.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(project)

	got, err := GetCurrentPerlPath()
	if err != nil {
		t.Fatalf("GetCurrentPerlPath: %v", err)
	}
	if got != want {
		t.Errorf("GetCurrentPerlPath() = %q, want %q (the perl .perl-version selects)", got, want)
	}
}

func TestGetCurrentPerlPathFollowsPvmPerlVersion(t *testing.T) {
	tmp := isolateResolution(t)
	want := installFakeVersion(t, tmp, "5.99.0", "binary")
	t.Chdir(tmp)
	t.Setenv("PVM_PERL_VERSION", "5.99.0")

	got, err := GetCurrentPerlPath()
	if err != nil {
		t.Fatalf("GetCurrentPerlPath: %v", err)
	}
	if got != want {
		t.Errorf("GetCurrentPerlPath() = %q, want %q (the perl PVM_PERL_VERSION selects)", got, want)
	}
}

func TestGetCurrentPerlPathFallsBackToSystemPerl(t *testing.T) {
	tmp := isolateResolution(t)
	t.Chdir(tmp)

	system, err := DetectSystemPerl()
	if err != nil {
		t.Skipf("no system perl: %v", err)
	}
	got, err := GetCurrentPerlPath()
	if err != nil {
		t.Fatalf("GetCurrentPerlPath: %v", err)
	}
	if got != system.Path {
		t.Errorf("GetCurrentPerlPath() = %q, want system perl %q when nothing is selected", got, system.Path)
	}
}

// AutoImportSystemPerl registers a system Perl at /usr/bin/perl with the
// install root /usr, so the resolver must look under bin/ for it.
func TestGetCurrentPerlPathFindsSystemPerlUnderInstallRoot(t *testing.T) {
	tmp := isolateResolution(t)
	want := installFakeVersion(t, tmp, "5.99.0", "system")
	t.Chdir(tmp)
	t.Setenv("PVM_PERL_VERSION", "5.99.0")

	got, err := GetCurrentPerlPath()
	if err != nil {
		t.Fatalf("GetCurrentPerlPath: %v", err)
	}
	if got != want {
		t.Errorf("GetCurrentPerlPath() = %q, want %q (bin/perl under the system install root)", got, want)
	}
}
