// ABOUTME: Tests where pvm looks for the program of a system perl it registered.
// ABOUTME: Covers an install folder itself named perl, as Strawberry Perl's is.

package perl

import (
	"os"
	"path/filepath"
	"testing"

	"tamarou.com/pvm/internal/platform"
)

func writeProgram(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSystemPerlPath(t *testing.T) {
	name := platform.ExecutableName("perl")
	tmp := t.TempDir()
	strawberry := filepath.Join(tmp, "Strawberry", "perl")
	inBin := writeProgram(t, filepath.Join(strawberry, "bin", name))
	flat := filepath.Join(tmp, "flat")
	inFlat := writeProgram(t, filepath.Join(flat, name))
	gone := filepath.Join(tmp, "gone", "perl")

	for _, tc := range []struct{ what, installPath, want string }{
		{"a folder named perl", strawberry, inBin},
		{"the bin folder", filepath.Dir(inBin), inBin},
		{"the program itself", inBin, inBin},
		{"a folder holding the program", flat, inFlat},
		{"a program that is not there", gone, gone},
	} {
		if got := SystemPerlPath(tc.installPath); got != tc.want {
			t.Errorf("%s: SystemPerlPath(%q) = %q, want %q", tc.what, tc.installPath, got, tc.want)
		}
	}
}

// Every way of resolving a system perl finds the program in an install folder
// named perl.
func TestSystemPerlInFolderNamedPerl(t *testing.T) {
	tmp := isolateResolution(t)
	root := filepath.Join(tmp, "Strawberry", "perl")
	want := writeProgram(t, filepath.Join(root, "bin", platform.ExecutableName("perl")))
	if err := RegisterVersion(VersionInfo{Version: "5.99.0", InstallPath: root, Source: "system"}); err != nil {
		t.Fatal(err)
	}

	check := func(how, got string, err error) {
		t.Helper()
		if err != nil || got != want {
			t.Errorf("%s = %q, %v; want %q", how, got, err, want)
		}
	}
	resolved := func(r *ResolvedVersion, err error) (string, error) {
		if err != nil {
			return "", err
		}
		return r.Path, nil
	}
	got, err := resolved(resolveExplicitVersion("system", []string{"5.99.0"}, nil))
	check(`resolveExplicitVersion("system")`, got, err)
	got, err = resolved(resolveFromSystemPerl())
	check("resolveFromSystemPerl()", got, err)
	got, err = getPerlExecutablePath("5.99.0")
	check("getPerlExecutablePath", got, err)
	got, err = getPathForVersion("5.99.0")
	check("getPathForVersion", got, err)
}
