// ABOUTME: Installs small distributions with dependencies using a real perl
// ABOUTME: The archives come from a local server, so no network is needed

package modules

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/cpan"
)

// testCPAN serves a distribution for each module and gives its dependencies.
// One whose phase is "dynamic" is only in what the distribution's Makefile.PL says.
func testCPAN(t *testing.T, dependencies map[string][]*cpan.Dependency) *cpan.ProviderMock {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		release := strings.TrimSuffix(filepath.Base(r.URL.Path), ".tar.gz")
		dist, version := release[:strings.LastIndex(release, "-")], release[strings.LastIndex(release, "-")+1:]
		module := strings.ReplaceAll(dist, "-", "::")
		uses, prereqs := "", ""
		for _, dep := range dependencies[module] {
			if dep.Phase == "dynamic" {
				prereqs += "'" + dep.Name + "' => '" + dep.Version + "', "
				continue
			}
			if version == "1.0" && dep.Name != "perl" {
				uses += "use " + dep.Name + ";\n"
			}
		}
		gz := gzip.NewWriter(w)
		tw := tar.NewWriter(gz)
		for _, file := range [][2]string{
			// Needs its dependencies as it is built, so a wrong order fails.
			{"Makefile.PL", uses + "use ExtUtils::MakeMaker;\nWriteMakefile(NAME => '" + module + "', VERSION_FROM => 'lib/" + strings.ReplaceAll(dist, "-", "/") + ".pm', PREREQ_PM => {" + prereqs + "});\n"},
			{"lib/" + strings.ReplaceAll(dist, "-", "/") + ".pm", "package " + module + ";\n" + uses + "our $VERSION = '" + version + "';\n1;\n"},
		} {
			name, body := file[0], file[1]
			_ = tw.WriteHeader(&tar.Header{Name: release + "/" + name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
			_, _ = tw.Write([]byte(body))
		}
		_ = tw.Close()
		_ = gz.Close()
	}))
	t.Cleanup(server.Close)

	provider := createMockProvider()
	provider.GetModuleInfoFunc = func(_ context.Context, name string) (*cpan.ModuleInfo, error) {
		if _, ok := dependencies[name]; !ok {
			return nil, &cpan.ProviderError{Source: "mock", Code: "MODULE_NOT_FOUND", Message: "no module " + name}
		}
		dist := strings.ReplaceAll(name, "::", "-")
		return &cpan.ModuleInfo{Name: name, Version: "1.0", Distribution: dist, DistributionVersion: "1.0",
			DistributionFile: server.URL + "/authors/id/T/TE/TESTER/" + dist + "-1.0.tar.gz"}, nil
	}
	provider.GetDependenciesFunc = func(_ context.Context, name string) ([]*cpan.Dependency, error) {
		return slices.DeleteFunc(slices.Clone(dependencies[name]), func(d *cpan.Dependency) bool { return d.Phase == "dynamic" }), nil
	}
	return provider
}

func requires(name, version string) *cpan.Dependency {
	return &cpan.Dependency{Name: name, Version: version, Phase: "runtime", Type: "requires"}
}

func TestInstallModuleInstallsItsDependencies(t *testing.T) {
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

	provider := testCPAN(t, map[string][]*cpan.Dependency{
		"PvmT::App":  {requires("PvmT::Mid", "0.5"), requires("PvmT::Base", "0"), requires("strict", "0"), requires("File::Spec", "0.1"), requires("perl", "5.008001")},
		"PvmT::Mid":  {requires("PvmT::Base", "0")},
		"PvmT::Base": nil,
	})
	// A dependency that only the caller's PERL5LIB finds does not count, and
	// the directory may be relative and its name have a space.
	other := t.TempDir()
	if err := os.MkdirAll(filepath.Join(other, "PvmT"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "PvmT", "Base.pm"), []byte("package PvmT::Base; 1;"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PERL5LIB", other)
	dir := "my libs"
	install := func() *ModuleInstallResult {
		t.Helper()
		// No resolver given, as pvm module install did.
		result, err := InstallModule(&ModuleInstallOptions{
			ModuleName: "PvmT::App", PerlPath: perlPath, InstallDir: dir, Provider: provider, NoTest: true, Cleanup: true,
		})
		if err != nil {
			t.Fatalf("%v\n%v", err, result.Errors)
		}
		return result
	}

	got := []string{}
	for _, dep := range install().Dependencies {
		got = append(got, dep.ModuleName)
	}
	if want := "PvmT::Base PvmT::Mid"; strings.Join(got, " ") != want {
		t.Errorf("installed %v, want %s", got, want)
	}
	load := exec.Command(perlPath, "-I"+filepath.Join(dir, "lib", "perl5"), "-MPvmT::App", "-e", "print PvmT::App->VERSION")
	if out, err := load.CombinedOutput(); err != nil || string(out) != "1.0" {
		t.Errorf("loading it: %v\n%s", err, out)
	}

	// What is there already is not installed again.
	if again := install().Dependencies; len(again) != 0 {
		t.Errorf("the second install installed %d dependencies again", len(again))
	}
}

func TestInstallModuleNeedsNewerPerl(t *testing.T) {
	perlPath, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	for _, name := range []string{"XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, t.TempDir())
	}
	provider := testCPAN(t, map[string][]*cpan.Dependency{"PvmT::Future": {requires("perl", "5.998")}})
	_, err = InstallModule(&ModuleInstallOptions{
		ModuleName: "PvmT::Future", PerlPath: perlPath, InstallDir: t.TempDir(), Provider: provider, NoTest: true,
	})
	if err == nil || !strings.Contains(err.Error(), "5.998") {
		t.Errorf("got %v, want an error naming the perl it needs", err)
	}
}

func TestCoreSatisfies(t *testing.T) {
	perlPath, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	for _, tt := range []struct {
		perlVersion, name, constraint string
		want                          bool
	}{
		{"", "strict", "0", true},
		{"", "Moose", "0", false},
		{"", "perl", "5.006", true},
		{"5.36.0", "Test2::Suite", "0", false}, // core since 5.39
		{"v5.36.0", "Scalar::Util", "1.62", true},
		{"5.36.0", "Scalar::Util", "1.63", false},
		{"5.998.0", "strict", "0", true}, // newer than any Module::CoreList
		{"5.998.0", "perl", "5.997", true},
	} {
		got, err := CoreSatisfies(context.Background(), perlPath, tt.perlVersion, tt.name, tt.constraint)
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("perl %q has %s %s: %v, want %v", tt.perlVersion, tt.name, tt.constraint, got, tt.want)
		}
	}
}
