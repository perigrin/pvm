// ABOUTME: Chains of map, grep and sort: finds them among a program's tokens, and gives each of them a line.
// ABOUTME: What becomes of each form is in the design, under long lines.

package format

import "strings"

// chained are the words the style gives a line each.
var chained = map[string]bool{"map": true, "grep": true, "sort": true}

// chain is a map, grep or sort without brackets, with those that are the list of another.
type chain struct {
	first int   // the token it starts with: the first of them, or a word before it, as in `reverse sort`
	deep  int   // the first one's
	links int   // how many there are
	lists []int // the tokens that their lists start with, after a block, a name or a comma
}

// findChains sets p.chains.
func (p *program) findChains() {
	p.chains = make([]*chain, len(p.toks))
	seen := make([]bool, len(p.toks))
	for i, t := range p.toks {
		if t.deep == 0 || seen[i] {
			continue
		}
		c := &chain{first: i, deep: t.deep}
		for c.first > 0 && p.leading(c.first-1) {
			c.first--
		}
		for at := i; at < len(p.toks) && p.toks[at].deep > 0; {
			seen[at] = true
			c.links++
			list := p.list(at)
			if list < 0 {
				break
			}
			if list > at+1 {
				c.lists, p.chains[list] = append(c.lists, list), c
			}
			for at = list; at < len(p.toks) && p.leading(at); at++ {
			}
		}
	}
}

// leading is whether token i may be a word whose argument is what follows it. A return stays on its line.
func (p *program) leading(i int) bool {
	t := p.toks[i]
	return isWord(t.text) && t.deep == 0 && t.hold == 0 && t.text != "return" && !strings.HasPrefix(t.sym, "KW_")
}

// list is the token that the list of the map, grep or sort at i starts with, -1 for none.
func (p *program) list(i int) int {
	at := i + 1
	switch {
	case at+1 >= len(p.toks):
		return -1
	case p.toks[at].kind == block:
		at = p.toks[at].mate + 1
	case p.toks[i].handle: // sort
		if next := p.toks[at+1]; p.toks[at].rule == "indirob" || p.toks[at].text[0] == '$' && next.hold == 0 && next.kind != subscript && next.sym != "ARROW" && next.text != "," {
			if !next.closes && next.text != ";" {
				at++
			}
		}
	default:
		comma, hold := -1, 0
		for ; at < len(p.toks) && !p.toks[at].closes && !p.toks[at].starts && p.toks[at].text != ";"; at++ {
			t := p.toks[at]
			if t.kind != noBracket {
				at = t.mate
				continue
			}
			if t.hold > 0 && t.hold < p.toks[i].deep {
				break
			}
			if t.sym == "PERLY_COMMA" && t.hold > 0 && (comma < 0 || t.hold < hold) {
				comma, hold = at, t.hold // that of the outermost list, and not of a call in the expression
			}
		}
		if comma < 0 {
			return -1
		}
		at = comma + 1
	}
	if at >= len(p.toks) || p.toks[at].closes || p.toks[at].text == ";" {
		return -1
	}
	return at
}

// beside is whether token i stands as deep as the first of its chain: where that starts a line and an item in brackets.
func (w *printer) beside(i int) bool {
	c := w.chains[i]
	return c != nil && w.breaks[c.first] && w.startsItem(c.first)
}

// chain is the first chain among the tokens from from up to end, outside their brackets, that links would break, nil for none.
func (s *stretch) chain(from, end int) *chain {
	for i := from; i < end; i++ {
		if c := s.chains[i]; c != nil && i > s.first && s.free(i) && s.blank(i) > 0 && (c.links > 1 || s.halves(i, end)) {
			return c
		}
		if s.toks[i].kind != noBracket {
			i = s.toks[i].mate
		}
	}
	return nil
}

// halves is whether the line fits if it is broken before token i alone. What stands from end on must go with it.
func (s *stretch) halves(i, end int) bool {
	at := func(i int) int { return s.cols[i-s.first] + width(s.toks[i].text, 0) }
	for j := s.first; j < s.end; j++ {
		if strings.Contains(s.toks[j].text, "\n") {
			return false
		}
	}
	return at(i-1) <= s.long && s.margin(i)+at(s.end-1)-s.cols[i-s.first] <= s.long
}

// links ends the line before each list of c up to end, or first after the return before a chain of several, and is
// whether it ended any.
func (s *stretch) links(c *chain, end int) (done bool) {
	if c.links > 1 && c.first > s.first && s.toks[c.first-1].text == "return" && s.endBefore(c.first) {
		return true
	}
	for _, i := range c.lists {
		if i > s.first && i < end && s.blank(i) > 0 {
			done = s.endBefore(i) || done
		}
	}
	return done
}
