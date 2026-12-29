// ABOUTME: Breaks the lines that are longer than the setting, at brackets and operators, from the outside in.
// ABOUTME: It only ever adds line ends, and only where there was a blank or none is needed.

package format

import (
	"maps"
	"slices"
	"strings"
)

// stretch is the line being broken: the tokens from first up to end, with the column each starts at.
type stretch struct {
	*printer
	first, end int
	cols       []int  // of each token, on one line
	over       int    // the first token that ends too far right, -1 for none
	inside     []bool // of each token, whether it stands in brackets that open on the line
}

// free is whether a line may be ended before token i. A block's { stays on the line of its keyword, and a table
// of choices as it was laid out.
func (w *printer) free(i int) bool {
	return w.rows[i] < 0 && (!w.fixed[i] || w.loose[i]) && !w.body[i] && !w.breaks[i] && (w.toks[i].kind != block || w.toks[i].bare)
}

// fit breaks the line that starts with token i, where the output now stands, until it is short enough or nothing is left
// to break. What goes to other lines is broken when they are written.
func (w *printer) fit(i int) {
	for w.long > 0 && w.split(i) {
	}
}

// split breaks the line that starts with token i once, at the first thing there is, and is whether it did.
func (w *printer) split(i int) bool {
	s := w.measure(i)
	return s.over >= 0 && (s.statements() || s.items() || s.blocks() || s.part(s.first, s.end) || s.around(s.first, true) || s.before())
}

// part breaks the tokens from from up to end, which start in the same brackets: at those that are the main part, then at
// the operator that holds weakest, then at other brackets.
func (s *stretch) part(from, end int) bool {
	c := s.chain(from, end)
	if c == nil && s.main(from, end) {
		return true
	}
	at := s.operators(from, end)
	for _, hold := range slices.Sorted(maps.Keys(at)) {
		at := at[hold]
		if c != nil && hold > c.deep && at[0] > c.first { // it stands in the chain
			break
		}
		if at[0] > s.over && s.main(from, at[0]) { // what stands before the operator is too long by itself
			return true
		}
		if sym := s.toks[at[0]].sym; sym == "PERLY_QUESTION_MARK" || sym == "PERLY_COLON" {
			for _, i := range at {
				s.endBefore(i)
			}
			return true
		}
		if s.fill(at, end) {
			return true
		}
	}
	return c != nil && s.links(c, end) || s.around(from, false)
}

// main breaks the brackets that the tokens from from up to end end with, where they are the main part of these: no
// operator stands outside them but an assignment, => or ->, and after an assignment they hold more than one token.
func (s *stretch) main(from, end int) bool {
	for end > from && (s.toks[end-1].text == ";" || s.toks[end-1].text == "," || s.toks[end-1].hold > 0) {
		end--
	}
	open, comma, assigned := -1, false, false
	for i := from; i < end; i++ {
		switch t := s.toks[i]; {
		case t.kind != noBracket:
			open, i = i, t.mate
		case t.text == ",":
			comma = true
		case t.sym == "ASSIGNOP":
			assigned = true
		case t.hold > 0 && t.text != "=>":
			return false
		}
	}
	if open < 0 || open >= s.over || s.toks[open].mate < end-1 || assigned && s.toks[open].mate-open <= 2 {
		return false
	}
	t := s.toks[open]
	return (t.kind == hash || t.kind == list && (!comma || t.text == "[")) && s.open(open, false)
}

// measure is the line that starts with token first.
func (w *printer) measure(first int) *stretch {
	op, _, end := w.item(first)
	s := &stretch{printer: w, first: first, end: end, over: -1}
	w.op = op
	col, mate := w.col, -1
	for i := first; i < end; i++ {
		t := w.toks[i]
		if i > first {
			if t.kind == block && t.head < first && !w.fixed[i] && !w.body[i] && w.apart(w.program, i) {
				s.end = i // its condition takes several lines
				break
			}
			if w.fixed[i] {
				col = width(string(w.src[w.raw[w.toks[i-1].raw].End:w.raw[t.raw].Start]), col)
			} else {
				col += w.blank(i)
			}
		}
		s.cols, s.inside = append(s.cols, col), append(s.inside, i <= mate)
		if mate < i && t.kind != noBracket {
			mate = t.mate
		}
		for k, part := range strings.Split(t.text, "\n") {
			if k > 0 {
				col = 0
			}
			if col = width(part, col); k == 0 && col > w.long && s.over < 0 {
				s.over = i // a text's other lines stay as they are
			}
		}
	}
	return s
}

// endBefore ends a line before token i, where one may end, and is whether it did.
func (w *printer) endBefore(i int) bool {
	free := w.free(i)
	w.breaks[i] = w.breaks[i] || free
	return free
}

// statements gives each of several statements its line.
func (s *stretch) statements() (done bool) {
	for i := s.first + 1; i < s.end; i++ {
		if t := s.toks[i]; !s.inside[i-s.first] && t.starts && t.text != ";" && s.toks[i-1].rule != "labfullstmt" {
			done = s.endBefore(i) || done
		}
	}
	return done
}

// items gives each pair of a list its line, and fills lines with the other items.
func (s *stretch) items() bool {
	var starts []int
	c, linked := s.chain(s.first, s.end), false
	for i := s.first + 1; i < s.end; i++ {
		linked = linked || c != nil && s.chains[i] == c // what a chain holds stays together until it is broken
		if !linked && !s.inside[i-s.first] && !s.toks[i].closes && s.startsItem(i) {
			starts = append(starts, i)
		}
	}
	if len(starts) == 0 {
		return false
	}
	done := s.pairs(append([]int{s.first}, starts...), s.end)
	return s.fill(starts, s.end) || done
}

// pairs gives each pair among the items that start at starts, and end at end, its line.
func (w *printer) pairs(starts []int, end int) (done bool) {
	was := false
	for k, i := range starts {
		to, pair := end, false
		if k+1 < len(starts) {
			to = starts[k+1]
		}
		for j := i; j < to && !pair; j++ {
			if t := w.toks[j]; t.kind != noBracket {
				j = t.mate
			} else {
				pair = t.text == "=>"
			}
		}
		if k > 0 && (pair || was) {
			done = w.endBefore(i) || done
		}
		was = pair
	}
	return done
}

// blocks gives the blocks of statements that open and close on the line lines of their own.
func (s *stretch) blocks() (done bool) {
	for i := s.first; i < s.end; i++ {
		t := s.toks[i]
		if t.kind == block && !s.inside[i-s.first] && t.mate < s.end && (t.bare || t.head >= 0 || t.do && t.mate+1 < s.end && s.toks[t.mate+1].rule == "sideff" || t.rule != "block" && t.rule != "mblock") {
			done = s.spread(i, false) || done
		}
	}
	return done
}

// around breaks the outermost brackets from token from on that reach past the line's end. all is whether those of a
// subscript and of @{ ... } may be.
func (s *stretch) around(from int, all bool) bool {
	for i := from; i < s.over; i++ {
		if s.toks[i].kind == noBracket {
			continue
		}
		to := s.toks[i].mate
		if to+1 < s.end && (s.toks[to+1].text == ";" || s.toks[to+1].text == ",") {
			to++
		}
		if s.over <= to && s.open(i, all) {
			return true
		}
	}
	return false
}

// before breaks the last brackets before the line's end, where nothing else is left: those of an if ( ... ) {.
func (s *stretch) before() bool {
	for i := s.over - 1; i >= s.first; i-- {
		if t := s.toks[i]; t.kind != noBracket && !s.inside[i-s.first] && t.mate < s.over && s.open(i, true) {
			return true
		}
	}
	return false
}

// conditions are the words whose condition stays closed.
var conditions = map[string]bool{"KW_IF": true, "KW_UNLESS": true, "KW_ELSIF": true, "KW_WHILE": true, "KW_UNTIL": true}

// closed is whether the brackets at i are a condition's, or in one and around an operator.
func (w *printer) closed(i int) bool {
	condition := func(i int) bool { return i > 0 && conditions[w.toks[i-1].sym] }
	t := w.toks[i]
	if condition(i) || t.sym != "PERLY_PAREN_OPEN" || t.rule != "term" || t.at > 0 {
		return condition(i)
	}
	o := w.in[i]
	for o >= 0 && w.toks[o].kind != block && !condition(o) {
		o = w.in[o]
	}
	if o < 0 || w.toks[o].kind == block {
		return false
	}
	operator := false
	for j := i + 1; j < t.mate; j++ {
		switch t := w.toks[j]; {
		case t.kind != noBracket:
			j = t.mate
		case t.sym == "PERLY_COMMA":
			return false
		default:
			operator = operator || t.hold > 0
		}
	}
	return operator
}

// open breaks the brackets at i, and is whether it did: closed ones inside, and others as spread does.
func (s *stretch) open(i int, all bool) bool {
	if s.closed(i) {
		mate := s.toks[i].mate
		return mate < s.end && s.toks[mate+1].sym != "MATCHOP" && s.part(i+1, mate)
	}
	return !s.hopeless(i) && s.spread(i, all)
}

// hopeless is whether all that the brackets at i hold is one token, or one and a "\n", that is too long for a line of its
// own, or a call that holds just that.
func (s *stretch) hopeless(i int) bool {
	in, out := i+1, s.toks[i].mate
	if in == out {
		return false
	}
	if out == in+1 || out == in+3 && s.toks[in+1].text == "." && s.toks[in+2].text == `"\n"` {
		text, _, several := strings.Cut(s.toks[in].text, "\n")
		return several && s.over != in || s.line+indent+width(text, 0) > s.long
	}
	for in < out && s.toks[in].kind == noBracket && s.toks[in].hold == 0 && s.toks[in].text != "," {
		in++
	}
	return in < out && s.toks[in].kind == list && s.toks[in].mate == out-1 && s.hopeless(in)
}

// spread puts what the brackets at i hold on lines of its own, and is whether it did. all is as for around.
func (w *printer) spread(i int, all bool) bool {
	t := w.toks[i]
	for o := i; o >= 0 && w.toks[o].kind != block; o = w.in[o] {
		if w.rows[o] >= 0 {
			return false // a table of choices stays as it was laid out
		}
	}
	in, out := i+1, t.mate
	switch {
	case in == out || w.breaks[in] || t.handle || t.rule == "attr":
		return false
	case t.kind == block:
		// Where only one of the two can be broken, the layout breaks that one.
		if !w.free(in) && !w.free(out) {
			return false
		}
	case i > 0 && w.toks[i-1].handle && w.blank(i) > 0: // perl -w warns of a print ( that its line does not close
		return false
	case !w.free(in) || !w.free(out) && !w.breaks[out], (t.kind == subscript || t.kind == deref) && (!all || w.simple(i)):
		return false
	}
	w.endBefore(in)
	w.endBefore(out)
	var starts []int
	for j := in; j < out; j++ {
		t := w.toks[j]
		switch {
		case w.toks[i].kind != block && w.startsItem(j):
			starts = append(starts, j)
		case w.toks[i].kind == block && t.starts && t.text != ";" && w.toks[j-1].rule != "labfullstmt":
			w.endBefore(j)
		}
		if t.kind != noBracket {
			j = t.mate
		}
	}
	w.pairs(starts, out)
	return true
}

// operators is where the tokens from from up to end may be broken outside their brackets, by operator, by
// their hold: before and, or, a closing if and the like, ?, : and ->, and after any other.
func (s *stretch) operators(from, end int) map[int][]int {
	at := map[int][]int{} // by the operators' hold
	last := from          // the last operator but ->
	for i := from; i+1 < end; i++ {
		t, to := s.toks[i], i
		if t.kind != noBracket {
			i = t.mate
			continue
		}
		if t.hold == 0 && t.sym != "ARROW" {
			continue
		}
		if t.sym == "MATCHOP" { // a match stays with its pattern, and in one piece before it
			at[len(s.src)] = slices.DeleteFunc(at[len(s.src)], func(j int) bool { return j > last })
			continue
		}
		hold := t.hold
		switch {
		case t.sym == "ARROW": // which holds strongest
			if hold = len(s.src); i > 0 && !s.toks[i-1].closes && (i < 2 || s.toks[i-2].sym != "ARROW") { // the first after a variable or a class
				continue
			}
		case t.rule == "sideff", t.rule == "expr", t.sym == "PERLY_QUESTION_MARK", t.sym == "PERLY_COLON":
			if s.closesDo(i - 1) { // a do { ... } while
				continue
			}
		case i == s.first: // it would stand alone on its line
			continue
		default:
			to++
		}
		if t.sym != "ARROW" {
			last = i
		}
		if to > s.first && s.free(to) && (to == i && t.sym == "ARROW" || s.blank(to) > 0) {
			at[hold] = append(at[hold], to)
		}
	}
	maps.DeleteFunc(at, func(_ int, at []int) bool { return len(at) == 0 })
	return at
}

// fill ends lines before those of the tokens at that would go past the line's end, where that takes them to the left,
// and is whether it ended any. The last of them reaches up to end, and to what must stand on its line.
func (s *stretch) fill(at []int, end int) (done bool) {
	shift := 0 // how far left the line has gone
	for k, i := range at {
		to := s.end
		if done && end < s.end && s.toks[s.end-1].kind == block {
			to-- // the { after a condition that takes several lines
		}
		if k+1 < len(at) {
			to = at[k+1]
		}
		over, several := false, false
		for j := i; j < to; j++ {
			first, _, more := strings.Cut(s.toks[j].text, "\n")
			over = over || !several && width(first, s.cols[j-s.first]-shift) > s.long
			several = several || more
		}
		if col := s.margin(i); over && col < s.cols[i-s.first]-shift && s.endBefore(i) {
			shift, done = s.cols[i-s.first]-col, true
		}
		if several {
			shift = 0
		}
	}
	return done
}

// margin is the indentation of token i where the line is broken before it.
func (s *stretch) margin(i int) int {
	for _, l := range slices.Backward(s.levels) {
		if l.open != s.in[i] {
			continue
		}
		if s.startsItem(i) {
			return l.inner
		}
		if s.beside(i) {
			return l.item
		}
		return l.item + indent
	}
	return s.line + indent
}
