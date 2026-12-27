// ABOUTME: Tests that an unpacked perl names its own directory, not the build's
// ABOUTME: Installs a small archive shaped like the published ones

package perl

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const testBuildPrefix = "/home/build/pvm/versions/5.99.0"

// writePerlArchive writes an archive whose bin/perl is realPerl and whose
// other files hold the build's prefix the way a published perl's do.
func writePerlArchive(t *testing.T, realPerl string) string {
	t.Helper()
	arch := "lib/perl5/5.99.0/x86_64-linux/"
	files := []struct{ name, body string }{
		{"bin/prove", "#!" + testBuildPrefix + "/bin/perl\n" +
			"    eval 'exec " + testBuildPrefix + "/bin/perl -S $0 ${1+\"$@\"}'\n\tif 0;\nprint \"prove ran\\n\";\n"},
		{arch + "Config_heavy.pl", "installprefix='" + testBuildPrefix + "'\n" +
			"libpth='" + testBuildPrefix + "/lib /usr/lib'\n" +
			"perlpath='" + testBuildPrefix + "/bin/perl'\n" +
			"startperl='#!" + testBuildPrefix + "/bin/perl'\n"},
		{arch + "CORE/config.h", "#define STARTPERL \"#!" + testBuildPrefix + "/bin/perl\"\n"},
		{arch + ".packlist", testBuildPrefix + "/lib/perl5/5.99.0/strict.pm type=file\n" +
			testBuildPrefix + "/bin/perlthanks from=" + testBuildPrefix + "/bin/perlbug type=link\n"},
	}
	path := filepath.Join(t.TempDir(), "perl.tar.gz")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for _, file := range files {
		// Read-only, as perl's own install leaves them.
		if err := tw.WriteHeader(&tar.Header{Name: file.name, Mode: 0o555, Size: int64(len(file.body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(file.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.WriteHeader(&tar.Header{Name: "bin/perl", Linkname: realPerl, Typeflag: tar.TypeSymlink}); err != nil {
		t.Fatal(err)
	}
	for _, closer := range []interface{ Close() error }{tw, gz, f} {
		if err := closer.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestInstallFromBinaryNamesItsOwnDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no #! lines on Windows")
	}
	realPerl, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	tmp := isolateResolution(t)
	archive := writePerlArchive(t, realPerl)
	orig := DownloadPerlBinaryFunc
	defer func() { DownloadPerlBinaryFunc = orig }()
	DownloadPerlBinaryFunc = func(*BinaryDownloadOptions) (*BinaryDownloadResult, error) {
		return &BinaryDownloadResult{Path: archive}, nil
	}
	dir := filepath.Join(tmp, "versions", "5.99.0")
	arch := filepath.Join(dir, "lib", "perl5", "5.99.0", "x86_64-linux")
	install := func() {
		t.Helper()
		if _, err := InstallFromBinary(&BinaryInstallOptions{Version: "5.99.0", InstallDir: dir}); err != nil {
			t.Fatal(err)
		}
	}
	check := func() {
		t.Helper()
		out, err := exec.Command(filepath.Join(dir, "bin", "prove")).CombinedOutput()
		if err != nil || string(out) != "prove ran\n" {
			t.Errorf("bin/prove by its #! line: %v, %q", err, out)
		}
		for _, name := range []string{filepath.Join(dir, "bin", "prove"), filepath.Join(arch, "CORE", "config.h"), filepath.Join(arch, ".packlist")} {
			body, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(body), testBuildPrefix) || !strings.Contains(string(body), dir) {
				t.Errorf("%s still names the build's directory:\n%s", name, body)
			}
		}
		heavy, err := os.ReadFile(filepath.Join(arch, "Config_heavy.pl"))
		if err != nil {
			t.Fatal(err)
		}
		// Library search paths stay: a perl built for /usr/local needs /usr/local/lib.
		want := "installprefix='" + dir + "'\nlibpth='" + testBuildPrefix + "/lib /usr/lib'\n" +
			"perlpath='" + dir + "/bin/perl'\nstartperl='#!" + dir + "/bin/perl'\n"
		if string(heavy) != want {
			t.Errorf("Config_heavy.pl:\n%s\nwant:\n%s", heavy, want)
		}
	}

	install()
	check()

	// Installing it again repairs one that an earlier pvm left as it was built.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := extractTarGzArchive(archive, dir); err != nil {
		t.Fatal(err)
	}
	install()
	check()
}
