// ABOUTME: A feature call a module's import or a BEGIN block makes, or packages it makes, as Map applies them.
// ABOUTME: It reads names as featuresAfter reads a use or no feature statement's, from the same tables.

package lex

import (
	"maps"
	"strings"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/lexer"
)

// Hint is feature->import(Features...) (On) or feature->unimport(Features...) in force from byte Pos, or, with none of
// either (On), Stashes: the packages perl has from there on, which a typed my may name; or Replaced: the names in full
// of the subs perl has from there on in place of a builtin, in its package or, in CORE::GLOBAL, in all, or of one the
// file declares. A builtin's in its package gives way to one in CORE::GLOBAL where On is false.
type Hint struct {
	On       bool
	Features []string
	Pos      int
	Stashes  []string

	Replaced []string

	// Keywords, with none of the others either, are the words a module's declaration makes keywords from there on, for the
	// rest of the block, each by its kind, or NoKeyword for one it stops being.
	Keywords map[string]Keyword
}

// Keyword is the kind of keyword a module's declaration makes a word, by what perl has the module's plugin parse after it.
type Keyword byte

// The kinds of keyword Map reads.
const (
	NoKeyword        Keyword = iota // a plain word
	TermKeyword                     // `:keyword(TERMEXPR)`: a term, an operand of everything that binds tighter than a comma after it
	StatementKeyword                // `:statement(ANONSUB)`: a statement, a block after it
	PrefixKeyword                   // `:sublike(PREFIX)`: nothing by itself, a sub after it
)

// declaredWords is the words in force as keywords where Map is, and those in force where each block around it opens, which
// has no entry where no word was from there in.
type declaredWords struct {
	on     map[string]Keyword
	blocks []map[string]Keyword
	read   map[int]Keyword // the Stream's Declared
}

// keep records that the keyword of kind k is read at byte at.
func (kw *declaredWords) keep(at int, k Keyword) {
	if kw.read == nil {
		kw.read = map[int]Keyword{}
	}
	kw.read[at] = k
}

// set puts words in force over those that are.
func (kw *declaredWords) set(words map[string]Keyword) {
	on := maps.Clone(kw.on) // a block around it keeps its own
	if on == nil {
		on = map[string]Keyword{}
	}
	maps.Copy(on, words)
	kw.on = on
}

// open is the { of a block with depth around it, and close its }.
func (kw *declaredWords) open(depth int) {
	if len(kw.on) > 0 {
		kw.blocks = append(append(kw.blocks, make([]map[string]Keyword, depth-len(kw.blocks))...), kw.on)
	}
}

func (kw *declaredWords) close(depth int) {
	if kw.on = nil; len(kw.blocks) > depth {
		kw.on, kw.blocks = kw.blocks[depth], kw.blocks[:depth]
	}
}

// at is the kind of keyword raw[i] is, a word after pred; braced is whether the { before it, or before a minus before
// it, is a subscript's or a sigil's. toke.c asks a plugin about a word (yyl_keylookup) that is neither before a => on
// its line nor alone in such braces, nor forced to a name by what is before it.
func (kw *declaredWords) at(raw []lexer.Token, i int, text string, pred *grammar.Neighbour, braced bool) Keyword {
	t := raw[i]
	k := kw.on[text[t.Start:t.End]]
	if k == NoKeyword || t.AttrName || grammar.NameForced(*pred) || strings.HasPrefix(strings.TrimLeft(text[t.End:], " \t"), "=>") ||
		braced && is(raw, significant(raw, i), text, lexer.CloseBracket, "}") {
		return NoKeyword
	}
	return k
}

// prefixes is whether raw[i], a prefix keyword after the word prev ("" for none), stands before a sub that perl takes
// it with: a sub, a method where method is on, or another prefix that does, and no our or state sub.
func (kw *declaredWords) prefixes(raw []lexer.Token, i int, text, prev string, method bool) bool {
	n := significant(raw, i)
	if prev == "our" || prev == "state" || n == len(raw) || raw[n].Kind != lexer.Word {
		return false
	}
	w := text[raw[n].Start:raw[n].End]
	return w == "sub" || w == "method" && method || kw.on[w] == PrefixKeyword && kw.prefixes(raw, n, text, "", method)
}

// AnyStash among a Hint's Stashes says something not read may have made any package.
const AnyStash = "*"

// Call is f after feature->import(names...) (on) or feature->unimport(names...), as a use or no feature statement
// naming them sets them (featuresAfter): each named feature, or each of a bundle's (:all, :5.36), turned on or
// off, and an unimport naming none returning to the default bundle, utf8 untouched. A name feature.pm does not know
// changes nothing.
func (f Features) Call(on bool, names []string) Features {
	if !on && len(names) == 0 {
		return utf8Of(f, Features{On: defaultBundle})
	}
	for _, n := range names {
		f = f.named(on, n)
	}
	return f
}

// named is f with feature or bundle name n (:5.36, :all) turned on or off, as one name of a use or
// no feature statement (featuresAfter) or of a feature call (Call) sets it; a name feature.pm does not know changes
// nothing.
func (f Features) named(on bool, n string) Features {
	set := featureNames[n]
	if strings.HasPrefix(n, ":5.") {
		set = bundle(version("v" + n[1:]))
	}
	if on {
		f.On |= set
	} else {
		f.On &^= set
	}
	return f
}
