// ABOUTME: Tests that every .tpm file here ships in the binary, and how an overlay sits on the shipped files.
// ABOUTME: A file the embed patterns miss would silently leave its module undeclared.

package declarations

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// TestEveryDeclarationIsEmbedded: each .tpm on disk is read back by its module's name.
func TestEveryDeclarationIsEmbedded(t *testing.T) {
	n := 0
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".tpm" {
			return err
		}
		n++
		want, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		module := strings.ReplaceAll(strings.TrimSuffix(filepath.ToSlash(p), ".tpm"), "/", "::")
		if got, ok := DeclarationFile(module); !ok || !bytes.Equal(got, want) {
			t.Errorf("%s: DeclarationFile found %v, or not its bytes", module, ok)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Error("no .tpm file found")
	}
	// perl opens List//Util.pm for this spelling, which is the same file.
	if _, ok := DeclarationFile("List::::Util"); !ok {
		t.Error("List::::Util does not find List/Util.tpm")
	}
	if _, ok := DeclarationFile("No::Such::Module"); ok {
		t.Error("No::Such::Module has a declaration")
	}
}

// TestOverlayDeclarations: an overlay's file is read before the shipped one, the rest stay, and restore ends it.
func TestOverlayDeclarations(t *testing.T) {
	shipped, _ := DeclarationFile("Carp")
	restore := OverlayDeclarations(fstest.MapFS{"declarations/Carp.tpm": {Data: []byte("package Carp;\n")}})
	if got, _ := DeclarationFile("Carp"); string(got) != "package Carp;\n" {
		t.Errorf("overlaid Carp is %q", got)
	}
	if _, ok := DeclarationFile("CORE"); !ok {
		t.Error("CORE is gone under an overlay without it")
	}
	restore()
	if got, _ := DeclarationFile("Carp"); !bytes.Equal(got, shipped) {
		t.Error("restore did not bring the shipped Carp back")
	}
}
