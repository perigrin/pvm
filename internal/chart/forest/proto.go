// ABOUTME: SCRATCH PROTOTYPE, never merged: the multi-reading site census A's start measurements read.
// ABOUTME: A site is a node reachable from the root through live alternatives that keeps two or more live ones.

package forest

import (
	"fmt"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/recognize"
)

// ProtoSite is one multi-reading site: its span in tokens and the rules of its live alternatives, as a key.
type ProtoSite struct {
	From, To int32
	Key      string
}

// ProtoSites are f's multi-reading sites, as evidence-multi-reading-sites.md defines them.
func (f *Forest) ProtoSites(tab *grammar.Tables) []ProtoSite {
	count := f.counter()
	var out []ProtoSite
	seen := make([]bool, len(f.Nodes))
	seen[f.Root] = true
	for work := []int32{f.Root}; len(work) > 0; {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		nd := f.Nodes[n]
		var rules []string
		for x := nd.Alt; x != 0; x = f.Alts[x].Next {
			a, c := f.Alts[x], uint64(1)
			if a.Left != 0 {
				c = count(a.Left)
			}
			if a.Right != 0 && c != 0 {
				c = mulSat(c, count(a.Right))
			}
			if c == 0 {
				continue
			}
			rules = append(rules, fmt.Sprint(a.Rule, ":", f.Nodes[a.Left].To))
			for _, k := range [2]int32{a.Left, a.Right} {
				if k != 0 && !seen[k] {
					seen[k] = true
					work = append(work, k)
				}
			}
		}
		if len(rules) >= 2 {
			slices.Sort(rules)
			sym := "pos"
			if nd.Sym >= 0 {
				sym = tab.Symbols[nd.Sym].Name
			}
			out = append(out, ProtoSite{nd.From, nd.To, sym + " " + strings.Join(rules, ",")})
		}
	}
	return out
}

// ProtoParse is Parse, with the byte where each site's first token starts.
func ProtoParse(tab *grammar.Tables, src []byte, scope Scope) (*Forest, func(node int32) int, Refusal) {
	f, s, ref := parseStream(tab, recognize.New(tab, recognize.Options{}), src, scope)
	at := func(node int32) int {
		if s == nil || len(s.Tokens) == 0 {
			return 0
		}
		k := min(int(node), len(s.Tokens)-1)
		return s.Raw[s.Tokens[k].Index].Start
	}
	return f, at, ref
}
