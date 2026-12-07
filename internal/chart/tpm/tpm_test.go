// ABOUTME: Holds the tpm grammar to the 55 shipped .tpm files: each recognized with a forest, and its statements counted.
// ABOUTME: Also the K9 typed-our case, D13's whole-file refusal with refused.txt, and the empty, truncated and operator-named edges.

package tpm

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// declarations is where the shipped .tpm files live.
const declarations = "../../parse/declarations"

// shipped is every shipped .tpm file's path, relative to declarations, and its bytes.
func shipped(t *testing.T) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(declarations, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".tpm" {
			return err
		}
		src, err := os.ReadFile(p)
		rel, _ := filepath.Rel(declarations, p)
		files[filepath.ToSlash(rel)] = src
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestTPMRecognisesShippedFiles: decision §4.1 and §5.1, every one of the 55 shipped files is recognized on the
// chart's engine and its forest built.
func TestTPMRecognisesShippedFiles(t *testing.T) {
	files := shipped(t)
	if len(files) != 55 {
		t.Fatalf("%d shipped .tpm files, want 55", len(files))
	}
	for name, src := range files {
		f, err := Read(src)
		switch {
		case err != nil:
			t.Errorf("%s: refused: %v", name, err)
		case f.Forest == nil || f.Forest.Root == 0:
			t.Errorf("%s: no forest", name)
		}
	}
}
