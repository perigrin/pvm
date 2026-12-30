// ABOUTME: Source gives a Perl program in psc's one style, or an error that says why its text stays as it is.
// ABOUTME: It reads the program, decides the blanks and line ends between its tokens, and checks the result.

// Package format sets the blanks and line ends between the tokens of a Perl program, as psc fmt does. The style, and
// what is never touched, is docs/plans/2026-12-28-psc-fmt-design.md; testdata/style.md shows each rule.
package format

import (
	"errors"
	"fmt"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/source"
)

// layout gives a program's formatted text. A test puts another in its place, to see that Source checks what it gives.
var layout = (*program).render

// Source is src, the file at path, formatted. A line of more than long characters is broken where that can be, unless
// long is 0. The modules it uses are found on inc and kept in cache. A file psc cannot
// read is an *source.Refusal, and any other error says why the file stays as it is. stop, unless nil, is asked as the
// file is read, and an error it gives ends Source with it.
func Source(path string, src []byte, long int, inc load.INC, cache *load.ModuleCache, stop func() error) ([]byte, error) {
	before, err := read(path, src, inc, cache, stop)
	if err != nil {
		return nil, err
	}
	before.long = long
	out := layout(before)
	if string(out) == string(src) {
		return src, nil
	}
	after, err := read(path, out, inc, cache, stop)
	if err == nil {
		err = same(before, after)
	} else if stop != nil && stop() != nil {
		return nil, stop()
	}
	if err != nil {
		return nil, fmt.Errorf("a fault of psc's, not of the file's: formatted, it would not be the same program (%w)", err)
	}
	return out, nil
}

// program is a source as psc reads it: every lexeme, blanks and comments included, the tree, and the tree's tokens.
type program struct {
	src     []byte
	raw     []lexer.Token
	tree    *cst.SPPF
	toks    []token
	chains  []*chain // the chain whose list starts with each token, nil for none
	choices []span   // the choices over several lines, each with those that are a side of it, by their tokens
	cols    []int    // the column each of raw starts at
	ends    []int    // where src has its line ends
	long    int      // the most characters a line may have, 0 for any number
}

// read is src as psc reads it, or why it cannot be formatted.
func read(path string, src []byte, inc load.INC, cache *load.ModuleCache, stop func() error) (*program, error) {
	loaded, err := cache.LoadUntil(src, inc, stop)
	if err != nil {
		return nil, err
	}
	tree, err := source.Parse(path, src, loaded, stop)
	if err != nil {
		return nil, err
	}
	if loaded.File.Pos != nil {
		return nil, errors.New("it is written in UTF-16")
	}
	p := &program{src: src, raw: loaded.File.Stream.Raw, tree: tree}
	for i, c := range src {
		if c == '\n' {
			p.ends = append(p.ends, i)
		}
	}
	if err := p.findTokens(); err != nil {
		return nil, err
	}
	col := 0
	for _, t := range p.raw {
		p.cols = append(p.cols, col)
		text := p.textOf(t)
		at := strings.LastIndexByte(text, '\n') + 1
		if at > 0 {
			col = 0
		}
		col = width(text[at:], col)
	}
	return p, p.findUnsure(loaded)
}
