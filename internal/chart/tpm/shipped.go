// ABOUTME: The shipped .tpm files' facts as make chart-tables embeds them, so start-up reads no .tpm and loads no .tpm grammar.
// ABOUTME: Each is keyed by the SHA-256 of its text: another text, a project's own .tpm or an edited one, is read as written.

package tpm

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"tamarou.com/pvm/internal/chart/grammar"
)

// Shipped is one shipped .tpm's facts as embedded: Text is the SHA-256 of its text, and Data its packages as JSON, whose
// keys are sorted, so the file is written the same every time.
type Shipped struct {
	Path string
	Text [sha256.Size]byte
	Data []byte
}

// ShippedFacts is every shipped .tpm's facts, unsealed once per process; Facts decodes one.
var ShippedFacts = sync.OnceValues(func() ([]Shipped, error) {
	data, err := grammar.Embedded(grammar.EmbeddedTPMFactsFile)
	if err != nil {
		return nil, err
	}
	var all []Shipped
	err = grammar.Unseal(grammar.EmbeddedTPMFactsFile, data, &all)
	return all, err
})

// Facts is s's facts, decoded for this call: the caller's own to change.
func (s Shipped) Facts() (*Facts, error) {
	var data []byte
	if err := grammar.Unseal(grammar.EmbeddedTPMFactsFile, s.Data, &data); err != nil {
		return nil, err
	}
	f := &Facts{}
	if err := json.Unmarshal(data, &f.Packages); err != nil {
		return nil, fmt.Errorf("the embedded facts of %s (run make chart-tables): %w", s.Path, err)
	}
	return f, nil
}

// DeclaredFacts is ReadFacts(src), from the embedded facts where src is a shipped .tpm's text. The facts are the caller's
// own to change.
func DeclaredFacts(src []byte) (*Facts, error) {
	all, err := ShippedFacts()
	if err != nil {
		return nil, err
	}
	text := sha256.Sum256(src)
	for _, s := range all {
		if s.Text == text {
			return s.Facts()
		}
	}
	return ReadFacts(src)
}

// shippedFile is the embedded file of the facts of every .tpm in declarations, read with g. One with an error or a
// warning is refused, since neither is embedded.
func shippedFile(g *tpmGrammar, declarations fs.FS) (grammar.TableFile, error) {
	file := grammar.TableFile{Name: grammar.EmbeddedTPMFactsFile}
	var all []Shipped
	err := fs.WalkDir(declarations, ".", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".tpm") {
			return err
		}
		src, err := fs.ReadFile(declarations, path)
		if err != nil {
			return err
		}
		f, err := g.readFacts(src)
		if err == nil {
			err = errors.Join(append(f.Errors, f.Warnings...)...)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		data, err := json.Marshal(f.Packages)
		if err == nil {
			data, err = grammar.Seal(data)
		}
		all = append(all, Shipped{Path: path, Text: sha256.Sum256(src), Data: data})
		return err
	})
	if err == nil {
		file.Data, err = grammar.Seal(all)
	}
	return file, err
}
