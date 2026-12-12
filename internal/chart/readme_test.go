// ABOUTME: Checks internal/chart/README.md names every package directory under internal/chart, so none goes undescribed.
// ABOUTME: A package directory is one holding a .go file, outside testdata; the README writes each as `dir/`.

package chart

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestREADMENamesEachPackage(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	dirs := packageDirs(t)
	if len(dirs) < 10 {
		t.Fatalf("found %d package directories, want the chart's dozen or more: %v", len(dirs), dirs)
	}
	for _, d := range unnamedDirs(string(readme), dirs) {
		t.Errorf("README.md does not name the package directory `%s/`", d)
	}
	if got := unnamedDirs("`forest/`", []string{"forest", "lex"}); len(got) != 1 || got[0] != "lex" {
		t.Errorf("a README naming only forest/ reports %v unnamed, want [lex]", got)
	}
}

// packageDirs lists the directories under internal/chart, the root excepted, that hold a .go file, outside testdata.
func packageDirs(t *testing.T) []string {
	t.Helper()
	seen := map[string]bool{}
	var dirs []string
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if dir := filepath.Dir(path); !d.IsDir() && strings.HasSuffix(path, ".go") && dir != "." && !seen[dir] {
			seen[dir] = true
			dirs = append(dirs, filepath.ToSlash(dir))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return dirs
}

// unnamedDirs returns the dirs readme never writes as `dir/`.
func unnamedDirs(readme string, dirs []string) []string {
	var out []string
	for _, d := range dirs {
		if !strings.Contains(readme, "`"+d+"/`") {
			out = append(out, d)
		}
	}
	return out
}
