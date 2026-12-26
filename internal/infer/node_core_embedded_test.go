// ABOUTME: Tests that the facts of the shipped .tpm files embedded for start-up are what reading those files gives.
// ABOUTME: The files are read from the tree by the reader itself, never through what is embedded.

package infer

import (
	"crypto/sha256"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/tpm"
)

// TestEmbeddedCoreMatchesTpm: what is embedded of CORE.tpm, and of every other shipped .tpm, is what the reader reads from
// its text, and nothing else is embedded.
func TestEmbeddedCoreMatchesTpm(t *testing.T) {
	const fix = "run make chart-tables and commit what it writes"
	shipped, err := tpm.ShippedFacts()
	if err != nil {
		t.Fatalf("%v: %s", err, fix)
	}
	embedded := map[string]tpm.Shipped{}
	for _, s := range shipped {
		embedded[s.Path] = s
	}
	files := os.DirFS("../parse/declarations")
	err = fs.WalkDir(files, ".", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".tpm") {
			return err
		}
		src, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		s, ok := embedded[path]
		delete(embedded, path)
		if !ok || s.Text != sha256.Sum256(src) {
			t.Errorf("the embedded facts have no %s as it is now: %s", path, fix)
			return nil
		}
		want, err := tpm.ReadFacts(src)
		if err != nil {
			return err
		}
		if got, err := s.Facts(); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("the embedded facts of %s are not what reading it gives (%v): %s", path, err, fix)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for path := range embedded {
		t.Errorf("the embedded facts have %s, which is not shipped: %s", path, fix)
	}
}
