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
)

// gatedBy is the feature whose being off may have a word refused. any and all are left out: a module's subs of those
// names are far commoner than the features. So is a sub's signature: with the feature off it reads as a prototype.
var gatedBy = map[string]string{"say": "say", "state": "state", "try": "try", "catch": "try", "finally": "try", "defer": "defer",
	"given": "switch", "when": "switch", "default": "switch", "break": "switch", "class": "class", "field": "class",
	"method": "class", "ADJUST": "class", "__CLASS__": "class", "isa": "isa",
	"fc": "fc", "evalbytes": "evalbytes", "__SUB__": "current_sub"}

// supply parses src, which the chart refuses at ref, again with what an import not read may have brought (perigrin:
// "accepted with a note unless we know exactly why perl would reject something"): each word resolve wants that no
// feature gates is a sub of unknown prototype from the last such import before it, and again for what that second
// reading wants. A wanted word may be refused only for another inside it, so a feature is turned on once no such word is
// left. Where the file is accepted each is a gap at its first such word; else ref stands, and r is as it was.
// shortcut: only a refusal by scope names its words, so one that an undeclared word's lexing led to (`foo /a b/;`)
// stands; upgrade if such files turn up.
func (r *Result) supply(tab *grammar.Tables, src []byte, ref forest.Refusal) (*forest.Forest, forest.Refusal) {
	hints, words, unread, taken := r.Hints, r.words, slices.Clone(r.Unread), map[string]bool{}
	for next := ref; ; {
		n := len(taken)
		if w := wordAt(src, next.Byte); len(next.Wants) == 0 && gatedBy[w] != "" { // refused before resolve, as `$x isa Foo` is
			next.Wants = []forest.Want{{Byte: next.Byte, Name: w}}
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
				if gated {
					key = "feature " + feature
				}
				u, ok := r.unreadBefore(w, gated)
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
		if len(taken) == n {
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
// sub, and a name that spells its package may come from an import into any.
func (r *Result) unreadBefore(w forest.Want, feature bool) (Unread, bool) {
	var best Unread
	found := false
	for _, u := range r.Unread {
		if u.Name == "" && u.Pos <= w.Byte && (feature || !u.hints && (u.Package == w.Package || strings.Contains(w.Name, "::"))) && (!found || u.Pos >= best.Pos) {
			best, found = u, true
		}
	}
	return best, found
}

// wordAt is the word src holds at byte at, "" for none.
func wordAt(src []byte, at int) string {
	end := min(at, len(src))
	for end < len(src) && (src[end] == '_' || src[end] >= 'a' && src[end] <= 'z' || src[end] >= 'A' && src[end] <= 'Z') {
		end++
	}
	return string(src[min(at, len(src)):end])
}
