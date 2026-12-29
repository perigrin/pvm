// ABOUTME: Which perl is picked when a configuration file names none.
// ABOUTME: Such a file has no say: the next place that names one decides, and the system perl if none does.
package perl

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"tamarou.com/pvm/internal/xdg"
)

func TestConfigWithoutPerlHasNoSay(t *testing.T) {
	const names, silent = "[pvm]\ndefault_perl = \"5.42.0\"\n", "[pm]\ndefault_library = \"x\"\n"
	for _, test := range []struct{ name, user, project, want string }{
		{"the project names none", names, silent, "5.42.0"},
		{"the project's file is empty", names, "\n", "5.42.0"},
		{"the project names one", "[pvm]\ndefault_perl = \"5.40.2\"\n", names, "5.42.0"},
		{"only the project names one", silent, names, "5.42.0"},
		{"nobody names one", silent, silent, ""},
		{"only a file of the person, which names none", silent, "", ""},
	} {
		for _, installed := range [][]string{{"5.40.2", "5.42.0"}, {"5.42.0"}} {
			t.Run(test.name+", installed "+installed[0], func(t *testing.T) {
				home, project := t.TempDir(), t.TempDir()
				t.Setenv("HOME", home)
				t.Setenv("USERPROFILE", home)
				t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
				t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
				for _, name := range []string{"PVM_PERL_VERSION", "PLENV_VERSION", "PERLBREW_PERL"} {
					t.Setenv(name, "")
				}
				inner := filepath.Join(project, "inner") // a project in the project, whose file never names one
				dirs, err := xdg.GetDirs()
				if err != nil {
					t.Fatal(err)
				}
				write := func(path, text string) {
					if text == "" {
						return
					}
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				write(dirs.GetConfigFilePath(), test.user)
				write(xdg.GetProjectConfigPath(project), test.project)
				write(xdg.GetProjectConfigPath(inner), silent)
				t.Chdir(inner)
				program := "perl"
				if runtime.GOOS == "windows" {
					program = "perl.exe"
				}
				for _, version := range installed {
					write(filepath.Join(home, version, "bin", program), "#!")
					if err := RegisterVersion(VersionInfo{Version: version, InstallPath: filepath.Join(home, version), InstallTime: time.Now(), Source: "pvm"}); err != nil {
						t.Fatal(err)
					}
				}
				got := ""
				resolved, err := ResolveVersion(&ResolutionOptions{ProjectDir: inner, AvailableVersions: installed, SkipSystemPerl: true})
				if err == nil {
					got = resolved.Version
				}
				if got != test.want {
					t.Errorf("picked %q, want %q (%v)", got, test.want, err)
				}
			})
		}
	}
}
