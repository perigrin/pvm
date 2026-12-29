// ABOUTME: Lines up the => and =, and the { of one-line subs, of lines that follow each other, and the comments at their ends.
// ABOUTME: It reads the rows a printer noted while it broke the lines, and gives the blanks that stand them level.

package format

import "strings"

// row is a line of the output: what may line up on it, and which lines may line up with it.
type row struct {
	at   int    // its number
	in   int    // the bracket it stands in
	item int    // -1 where it is a whole item, or several; otherwise the item it is a part of, ^i for a line like no other
	op   int    // the operator that may line up, or the { of a one-line sub, -1 for none
	col  int    // the operator's column
	end  int    // the column the line ends at
	note int    // the gap its comment stands in, 0 for none
	code int    // the column that what stands before the comment ends at
	long int    // the length of the comment
	kind string // what the operator lines up with: another with the same
}

// kind is that of the line that starts with token s, whose operator is op: => and { have one each, and = one for each
// word the line starts with, and for an element.
func (w *printer) kind(s, op int) string {
	if op < 0 || w.toks[op].sym != "ASSIGNOP" {
		return ""
	}
	kind := w.toks[op].text
	if isWord(w.toks[s].text) {
		kind += w.toks[s].text
	}
	if w.toks[op-1].closes {
		kind += "[]"
	}
	return kind
}

// next is whether r follows on a and stands in the same list of items.
func (r row) next(a row) bool { return r.at == a.at+1 && r.in == a.in && r.item == a.item }

// begin starts the line that token i stands first on, or first in a list whose items stand below it.
func (w *printer) begin(i int) {
	if w.pads != nil {
		return
	}
	if w.breaks[i] {
		w.fit(i)
	}
	op, whole, _ := w.item(i)
	w.op = op
	r := row{at: w.at, in: w.in[i], item: -1, op: op, end: w.col, kind: w.kind(i, op)}
	switch {
	case whole:
	case w.toks[i].closes:
		r.item = ^i
	default:
		r.item = w.top().first
	}
	w.notes, w.open = append(w.notes, r), true
}

// note notes the comment text that stands in the gap before token i.
func (w *printer) note(i int, text string) {
	if !w.open {
		w.notes = append(w.notes, row{at: w.at, item: ^i, op: -1, end: w.col}) // it stands after a text of several lines
	}
	r := &w.notes[len(w.notes)-1]
	r.note, r.code, r.long = i, w.col, width(text, 0)
}

// item is what the line that starts with token s holds: whether it is whole items or statements, the operator to line up
// where it is just one, -1 for none, and the token the next line starts with.
func (w *printer) item(s int) (op int, whole bool, end int) {
	starts := func(i int) bool { return w.toks[i].starts || w.startsItem(i) }
	op, whole, end = -1, starts(s) && !w.toks[s].closes, len(w.toks)
	parted := false              // whether the line ends in the value of a pair, outside the value's brackets
	inside, several := -1, false // the end of the brackets that are open, and whether the line starts another item
	for i := s; i < end; i++ {
		t := w.toks[i]
		if i > s && w.breaks[i] {
			parted = whole && op >= 0 && w.toks[op].text == "=>" && i > inside && !t.closes && !starts(i) && t.text != ","
			whole = whole && i > inside && (t.closes || starts(i)) && w.in[i] == w.in[s]
			end = i
			break
		}
		whole = whole && !strings.Contains(t.text, "\n")
		switch {
		case i <= inside:
		case t.closes:
			// What follows the end of the list is no part of the item.
			for end = i + 1; end < len(w.toks) && !w.breaks[end]; end++ {
			}
			i = end
		case i > s && starts(i) && t.text != ";":
			several = true
			if t.kind != noBracket {
				inside = t.mate
			}
		case op < 0 && t.kind == block && w.toks[s].sym == "KW_SUB_named":
			op, inside = i, t.mate
		case t.kind != noBracket:
			inside = t.mate
		case op < 0 && (t.text == "=>" || t.sym == "ASSIGNOP"):
			op = i
		}
	}
	if !whole && !parted || several || op <= s || w.toks[op].sym == "ASSIGNOP" && w.toks[op-1].text == ")" || w.fixed[op] || combine(w.toks[op-1].text, w.toks[op].text) {
		op = -1
	}
	return op, whole, end
}

// flat is whether the item that starts with token s is a pair over several lines, with none of the line ends in brackets: its
// value starts on a line of its own, or is broken at operators.
func (w *printer) flat(s int) bool {
	if !w.startsItem(s) {
		return false
	}
	pair, several := false, false
	for i := s; ; i++ {
		t, out := w.toks[i], w.in[i] == w.in[s]
		if i > s && out && (t.closes || w.startsItem(i)) {
			return pair && several
		}
		if strings.Contains(t.text, "\n") || i > s && w.breaks[i] && (!out || t.text == ",") {
			return false
		}
		pair, several = pair || out && t.text == "=>", several || i > s && w.breaks[i]
	}
}

// stop is a thing to line up: the blanks before key take it from col on, and its line then ends at end.
type stop struct{ key, col, end int }

// lineUp is the blanks before each operator and comment that lines up.
func (w *printer) lineUp() map[int]int {
	pads := map[int]int{}
	var ops, comments []stop
	w.op = -1
	flat := map[int]bool{} // by the token a pair over several lines starts with
	above := row{at: -1}
	for _, r := range w.notes {
		if r.item >= 0 {
			if _, ok := flat[r.item]; !ok {
				flat[r.item] = w.flat(r.item)
			}
		}
		if r.item >= 0 && flat[r.item] {
			r.item = -1
			if r.op < 0 && r.next(above) { // the value goes on, and does not end the group
				above.at = r.at
				continue
			}
		} else if r.item >= 0 && r.op >= 0 {
			pads[r.op] = w.blank(r.op)
			r.op = -1
		}
		follows := r.next(above)
		if !follows || r.op < 0 || len(ops) > 0 && (w.toks[ops[0].key].text != w.toks[r.op].text || above.kind != r.kind) {
			w.level(ops, pads, 1)
			ops = ops[:0]
		}
		if r.op >= 0 {
			ops = append(ops, stop{r.op, r.col, r.end})
		}
		above = r
	}
	w.level(ops, pads, 1)
	for i, r := range w.notes {
		if i == 0 || !r.next(w.notes[i-1]) {
			w.level(comments, pads, 4, 1)
			comments = comments[:0]
		}
		if r.note > 0 {
			col := r.code + 1
			if r.op >= 0 {
				col += pads[r.op] - 1
			}
			comments = append(comments, stop{^r.note, col, col + r.long})
		}
	}
	w.level(comments, pads, 4, 1)
	return pads
}

// level puts into pads what stands each of group in the column of the furthest, with the first of gaps before that one
// which makes no line too long. One that is too long with each of them does not take part, and parts the others.
func (w *printer) level(group []stop, pads map[int]int, gaps ...int) {
	if len(group) == 0 {
		return
	}
	far := 0
	for _, s := range group {
		far = max(far, s.col)
	}
	from := 0
	for k, gap := range gaps {
		for i, s := range group {
			if more := far - s.col + gap - 1; w.long > 0 && s.end <= w.long && s.end+more > w.long {
				if k == len(gaps)-1 {
					w.level(group[from:i], pads, gaps...)
					w.level(group[i:i+1], pads, gaps...)
					from = i + 1
					continue
				}
				from = -1
				break
			}
		}
		if from == 0 {
			for _, s := range group {
				pads[s.key] = far - s.col + gap
			}
			return
		}
		if from > 0 {
			w.level(group[from:], pads, gaps...)
			return
		}
		from = 0
	}
}
