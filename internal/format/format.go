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
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/lexer"
)

// Source is src, the file at path, formatted. The modules it uses are found on inc and kept in cache. A file psc cannot
// read is an *infer.NodeRefusal, and any other error says why the file stays as it is.
func Source(path string, src []byte, inc load.INC, cache *load.ModuleCache) ([]byte, error) {
	before, err := read(path, src, inc, cache)
	if err != nil {
		return nil, err
	}
	out := before.render()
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
	// whole is whether a choice between readings stands in no statement, so that nothing may move
	whole bool
}

// read is src as psc reads it, or why it cannot be formatted.
func read(path string, src []byte, inc load.INC, cache *load.ModuleCache) (*program, error) {
	loaded := cache.LoadINC(src, inc)
	tree, ref, err := cst.ParseFrom(loaded.Resolved(src), src, loaded.Scope())
	if err != nil {
		return nil, err
	}
	if tree == nil {
		f, err := loaded.Retry(src, ref)
		if err != nil {
			return nil, err
		}
		if f == nil {
			return nil, &infer.NodeRefusal{Path: path, Byte: ref.Byte, Reason: ref.Reason, Loaded: loaded}
		}
		if tree, _, err = cst.ParseFrom(f, src, loaded.Scope()); err != nil {
			return nil, err
		}
	}
	if loaded.File.Pos != nil {
		return nil, errors.New("it is written in UTF-16")
	}
	for _, u := range loaded.Unread {
		if u.Filter() {
			return nil, fmt.Errorf("%s may rewrite the source before perl reads it", u.Module)
		}
	}
	p := &program{src: src, raw: loaded.File.Stream.Raw, tree: tree}
	return p, p.findTokens()
}
