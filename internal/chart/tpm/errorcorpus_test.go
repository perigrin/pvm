// ABOUTME: Holds the reader's errors, warnings and facts over testdata/tpm-errors, .tpm files that are wrong on purpose.
// ABOUTME: testdata/tpm-errors.txt lists them by file; a file the grammar refuses is refused whole and has no fact.

package tpm

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestErrorCorpus: each file of the corpus reads as testdata/tpm-errors.txt lists it, a line for the refusal of the whole
// file, for each error and warning, and for each kind of fact a package holds. Where a file's comment gives perl 5.42.0's
// answer, the listing agrees with it.
func TestErrorCorpus(t *testing.T) {
	files, err := filepath.Glob("testdata/tpm-errors/*.tpm")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		line := func(kind string, value any) {
			got = append(got, fmt.Sprintf("%s\t%s\t%+v", filepath.Base(file), kind, value))
		}
		facts, err := ReadFacts(src)
		if err != nil {
			line("refused", err)
			continue
		}
		for _, err := range facts.Errors {
			line("error", err)
		}
		for _, err := range facts.Warnings {
			line("warning", err)
		}
		for name, p := range facts.Packages {
			for kind, value := range map[string]any{
				"signatures": p.Signatures, "protos": p.Protos, "variables": p.Variables, "exports": p.Exports, "defaults": p.Defaults,
				"tags": p.Tags, "operators": p.Operators, "relations": p.Relations, "syntax": p.Syntax,
			} {
				if text := fmt.Sprintf("%+v", value); text != "map[]" && text != "[]" {
					line(name+" "+kind, text)
				}
			}
		}
	}
	text, err := os.ReadFile("testdata/tpm-errors.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := slices.DeleteFunc(strings.Split(strings.TrimSpace(string(text)), "\n"), func(l string) bool { return strings.HasPrefix(l, "#") })
	for _, line := range got {
		if !slices.Contains(want, line) {
			t.Errorf("not listed: %s", line)
		}
	}
	for _, line := range want {
		if !slices.Contains(got, line) {
			t.Errorf("listed, and not read: %s", line)
		}
	}
}
