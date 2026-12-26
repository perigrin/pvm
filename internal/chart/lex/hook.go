// ABOUTME: What the chart tells internal/lexer of signatures, class and state, the features the lexer reads a file by.
// ABOUTME: The answer at a byte is the file's own use or no as Map reads it, then the loader's hints for that byte.

package lex

import (
	"bytes"
	"slices"
	"strings"
	"sync"
	"unsafe"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/lexer"
)

// lexed are the features the lexer reads by, which change a file's tokens and not only their classes.
const lexed = FeatureSignatures | FeatureClass | FeatureState

// hook is the lexer.FeatureHook of a lex of src under hints, whose byte 0 is the file's byte bom.
type hook struct {
	src   []byte
	bom   int
	hints []Hint
	tt    *grammar.TokenTable // nil where no hint's Replaced is read
}

// from is s asking h.
func (h *hook) from(s lexer.State) lexer.State {
	s = s.WithFeatures(h)
	if h.tt != nil && slices.ContainsFunc(h.hints, func(x Hint) bool { return len(x.Replaced) > 0 }) {
		s = s.WithReplaced(h.replaced)
	}
	return s
}

// replaced is State.WithReplaced's answer: the last hint's at or before the byte that names the sub in pkg, but the byte
// itself where one names CORE::GLOBAL's and none in pkg that does not give way to it, since no later sub of pkg's own takes
// its place, and none for a word that parses as itself whatever sub there is (TokenTable.Strong).
func (h *hook) replaced(word, pkg string, at int) int {
	from, own, global := -1, false, false
	if h.tt.Strong(word) {
		return from
	}
	for _, x := range h.hints {
		if x.Pos > at+h.bom {
			break
		}
		for _, name := range x.Replaced {
			switch i := strings.LastIndex(name, "::"); {
			case name[i+2:] != word:
			case name[:i] == pkg:
				from, own = x.Pos-h.bom, own || x.On
			case name[:i] == "CORE::GLOBAL":
				global = global || lexer.IsKeyword(word)
			}
		}
	}
	if global && !own {
		return at
	}
	return from
}

// After is lexer.FeatureHook's answer: featuresAfter's at the use or no the byte ends, then each hint's that applies
// from the byte, which is where a use, a no or a BEGIN block ends.
func (h *hook) After(toks []lexer.Token, use, end int, on lexer.Features) lexer.Features {
	if use < 0 && len(h.hints) == 0 {
		return on
	}
	var f Features
	if on.Signatures {
		f.On |= FeatureSignatures
	}
	if on.Class {
		f.On |= FeatureClass
	}
	if on.State {
		f.On |= FeatureState
	}
	if use >= 0 {
		// a view of src, which featuresAfter does not keep, as mapTokens takes one
		f = featuresAfter(toks, use, unsafe.String(unsafe.SliceData(h.src), len(h.src)), f)
	}
	at := end + h.bom
	i, _ := slices.BinarySearchFunc(h.hints, at, func(x Hint, at int) int { return x.Pos - at })
	for ; i < len(h.hints) && h.hints[i].Pos == at; i++ {
		f = f.Call(h.hints[i].On, h.hints[i].Features)
	}
	return lexer.Features{Signatures: f.On&FeatureSignatures != 0, Class: f.On&FeatureClass != 0, State: f.On&FeatureState != 0}
}

var hooks = sync.Pool{New: func() any { return new(hook) }}

// tokenize is src's tokens lexed from start under hints, after the byte order mark's bom bytes.
func tokenize(src []byte, bom int, start lexer.State, hints []Hint, tt *grammar.TokenTable) []lexer.Token {
	h := hooks.Get().(*hook)
	*h = hook{src[bom:], bom, hints, tt}
	raw := lexer.Resume(h.src, lexer.Checkpoint{State: h.from(start)})
	*h = hook{}
	hooks.Put(h)
	if bom > 0 { // no pass over the tokens of a file without a mark, so it is timed as the lexer is
		for i := range raw {
			raw[i].Start, raw[i].End = raw[i].Start+bom, raw[i].End+bom
		}
	}
	return raw
}

// spells is whether text has word, not as a part of a longer one.
func spells(text []byte, word string) bool {
	part := func(c byte) bool {
		return c == '_' || c >= 0x80 || '0' <= c && c <= '9' || 'a' <= c|0x20 && c|0x20 <= 'z'
	}
	for i := 0; ; {
		k := bytes.Index(text[i:], []byte(word))
		if k < 0 {
			return false
		}
		from, to := i+k, i+k+len(word)
		if (from == 0 || !part(text[from-1])) && (to == len(text) || !part(text[to])) {
			return true
		}
		i = from + 1
	}
}

// Retold is the byte the first of hints that turns a feature of lexed on or off, or has a sub take the place of a word
// src spells after it, applies from, given that s was mapped from src by tt under the hints before them; -1 where none
// does. From there on s's tokens are not the file's.
func (s *Stream) Retold(src []byte, tt *grammar.TokenTable, hints []Hint) int {
	for _, h := range hints {
		for _, name := range h.Replaced {
			// in the text, not the tokens, among which an undecided word before it may hide it in a pattern
			w := name[strings.LastIndex(name, ":")+1:]
			if !tt.Strong(w) && spells(src[min(h.Pos, len(src)):], w) {
				return h.Pos
			}
		}
		k, _ := slices.BinarySearchFunc(s.Tokens, h.Pos, func(t Token, at int) int { return s.Raw[t.Index].Start - at })
		if k == len(s.Tokens) {
			continue // nothing stands after it
		}
		if on := s.FeaturesAt(k); on.Call(h.On, h.Features).On&lexed != on.On&lexed {
			return h.Pos
		}
	}
	return -1
}
