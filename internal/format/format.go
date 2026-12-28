// ABOUTME: Source gives a Perl program in psc's one style, or an error that says why its text stays as it is.
// ABOUTME: It reads the program, decides the blanks and line ends between its tokens, and checks the result.

// Package format sets the blanks and line ends between the tokens of a Perl program, as psc fmt does. The style, and
// what is never touched, is docs/plans/2026-12-28-psc-fmt-design.md; testdata/style.md shows each rule.
package format

import (
	"errors"
	"fmt"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/source"
)

// layout gives a program's formatted text. A test puts another in its place, to see that Source checks what it gives.
var layout = (*program).render

// Source is src, the file at path, formatted. The modules it uses are found on inc and kept in cache. A file psc cannot
// read is an *source.Refusal, and any other error says why the file stays as it is.
func Source(path string, src []byte, inc load.INC, cache *load.ModuleCache) ([]byte, error) {
	before, err := read(path, src, inc, cache)
	if err != nil {
		return nil, err
	}
	out := layout(before)
	if string(out) == string(src) {
		return src, nil
	}
	after, err := read(path, out, inc, cache)
	if err == nil {
		err = same(before, after)
	}
	if err != nil {
		return nil, fmt.Errorf("a fault of psc's, not of the file's: formatted, it would not be the same program (%w)", err)
	}
	return out, nil
}

// program is a source as psc reads it: every lexeme, blanks and comments included, the tree, and the tree's tokens.
type program struct {
	src  []byte
	raw  []lexer.Token
	tree *cst.SPPF
	toks []token
}

// read is src as psc reads it, or why it cannot be formatted.
func read(path string, src []byte, inc load.INC, cache *load.ModuleCache) (*program, error) {
	loaded := cache.LoadINC(src, inc)
	tree, err := source.Parse(path, src, loaded, nil)
	if err != nil {
		return nil, err
	}
	if loaded.File.Pos != nil {
		return nil, errors.New("it is written in UTF-16")
	}
	p := &program{src: src, raw: loaded.File.Stream.Raw, tree: tree}
	if err := p.findTokens(); err != nil {
		return nil, err
	}
	return p, p.findUnsure(loaded)
}
