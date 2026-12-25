// ABOUTME: A second attempt at a file the chart refuses: a word, or a feature, that an import not read may have brought is taken as brought.
// ABOUTME: Each one taken is a gap at the word, naming the import; a file the chart accepts never comes here.

package load

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/lexer"
)

// gatedBy is the feature whose being off may have a word refused. any and all are left out: a module's subs of those
// names are far commoner than the features. So is a sub's signature: with the feature off it reads as a prototype.
var gatedBy = map[string]string{"say": "say", "state": "state", "try": "try", "catch": "try", "finally": "try", "defer": "defer",
	"given": "switch", "when": "switch", "default": "switch", "break": "switch", "class": "class", "field": "class",
	"method": "class", "ADJUST": "class", "__CLASS__": "class", "isa": "isa",
	"fc": "fc", "evalbytes": "evalbytes", "__SUB__": "current_sub"}

// maxParses is how many more parses a refused file gets at most, so that an editor can ask at every change. One parse
// gives all the words it is refused for, so a file needs few whatever it holds (TestSupplyTakesWordsTogether).
const maxParses = 10

// supply parses src, which the chart refuses at ref, again with what an import not read may have brought (perigrin:
// "accepted with a note unless we know exactly why perl would reject something"): each word resolve wants that no
// feature gates is a sub of unknown prototype from the last such import before it, and again for what that second
// reading wants. A wanted word may be refused only for another inside it, so a feature is turned on once no such word is
// left, from the last such import whose block is still open at the word. Where the file is accepted each is a gap at its first such word; else ref stands, and r is as it was.
// shortcut: only a refusal by scope names its words, so one that an undeclared word's lexing led to (`foo /a b/;`)
// stands; upgrade if such files turn up.
func (r *Result) supply(tab *grammar.Tables, src []byte, ref forest.Refusal) (*forest.Forest, forest.Refusal) {
	hints, words, unread, taken := r.Hints, r.words, slices.Clone(r.Unread), map[string]bool{}
	pos := make([]int, len(r.Unread))
	for i, u := range r.Unread {
		pos[i] = u.Pos
	}
	ends := forest.ScopeEnds(src, pos)
	for next, parses := ref, 0; ; parses++ {
		n := len(taken)
		if len(next.Wants) == 0 {
			next.Wants = gatedAt(src, next.Byte)
		}
		for _, gated := range []bool{false, true} {
			if len(taken) > n {
				break
			}
			for _, w := range next.Wants {
				feature, key := gatedBy[w.Name], w.Package+"::"+w.Name
				if gated != (feature != "") {
					continue
				}
				u, ok := r.unreadBefore(w, gated, ends)
				if gated {
					key = fmt.Sprintf("feature %s %d", feature, u.Pos)
				}
				if !ok || taken[key] {
					continue
				}
				taken[key] = true
				gap := Unread{Module: u.Module, Pos: w.Byte, Package: w.Package}
				if gated {
					h := Hint{Module: u.Module, Pos: u.Pos, Package: u.Package}
					h.Pragma, h.On, h.Args = "feature", true, []string{feature}
					i, _ := slices.BinarySearchFunc(r.Hints, u.Pos+1, func(h Hint, pos int) int { return cmp.Compare(h.Pos, pos) })
					r.Hints = slices.Insert(slices.Clone(r.Hints), i, h)
					gap.hints, gap.Reason = true, fmt.Sprintf("%s is read with the %s feature on, which %s, not read, may have turned on", w.Name, feature, u.Module)
				} else {
					pkg, name := w.Package, w.Name
					if i := strings.LastIndex(name, "::"); i >= 0 { // `::is` is main's
						pkg, name = cmp.Or(strings.TrimPrefix(name[:i], "::"), "main"), name[i+2:]
					}
					r.words = append(slices.Clip(r.words), forest.Import{Name: name, Pos: u.Pos, Package: pkg})
					gap.Name, gap.Reason = w.Name, fmt.Sprintf("%s is read as a sub that %s, not read, may have declared", w.Name, u.Module)
				}
				unread = append(unread, gap)
			}
		}
		if len(taken) == n || parses == maxParses {
			r.Hints, r.words = hints, words
			return nil, ref
		}
		var f *forest.Forest
		if f, next = forest.Parse(tab, src, r.Scope()); f != nil {
			r.Unread = unread
			return f, next
		}
	}
}

// unreadBefore is the last import not read as a whole before w that may bring it: one that may only set hints brings no
// sub, and a name that spells its package may come from an import into any. A sub stays once its import's block ends; a
// feature does not, and ends is where each of r.Unread's does.
func (r *Result) unreadBefore(w forest.Want, feature bool, ends []int) (Unread, bool) {
	var best Unread
	found := false
	for i, u := range r.Unread {
		if u.Name == "" && u.Pos <= w.Byte && (feature && w.Byte < ends[i] || !feature && !u.hints && (u.Package == w.Package || strings.Contains(w.Name, "::"))) && (!found || u.Pos >= best.Pos) {
			best, found = u, true
		}
	}
	return best, found
}

// gatedAt are the words of src that may want their feature where the grammar refuses it at byte at, before resolve names
// any: the word there, as in `$x isa Foo`, and `class NAME` where such a statement is there or before. Each is taken at
// every place it is written so, since the grammar gives only the first.
func gatedAt(src []byte, at int) (wants []forest.Want) {
	f, here, class := scan(src), wordAt(src, at), false
	for k, t := range f.toks {
		if t.kind != lexer.Word || k+1 == len(f.toks) {
			continue
		}
		switch next := f.toks[k+1]; {
		case t.text == "class" && f.statementStart(k) && next.kind == lexer.Word:
			class = class || t.start <= at
			if class {
				wants = append(wants, forest.Want{Byte: t.start, Name: t.text})
			}
		case t.start == at || k > 0 && t.start > at && t.text == here && f.toks[k-1].text != "->" && next.text != "(" && next.text != "=>":
			if gatedBy[t.text] != "" {
				wants = append(wants, forest.Want{Byte: t.start, Name: t.text})
			}
		}
	}
	return wants
}

// wordAt is the word src holds at byte at, "" for none.
func wordAt(src []byte, at int) string {
	end := min(at, len(src))
	for end < len(src) && (src[end] == '_' || src[end] >= 'a' && src[end] <= 'z' || src[end] >= 'A' && src[end] <= 'Z') {
		end++
	}
	return string(src[min(at, len(src)):end])
}
