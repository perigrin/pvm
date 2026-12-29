// ABOUTME: Lays the program out: which tokens start a line, how far each line is indented, and what stands between.
// ABOUTME: The author's line ends stay, but for those the style asks for around the braces of blocks.

package format

import (
	"bytes"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/lexer"
)

// indent is a level's columns.
const indent = 4

// lines is what plan decides of each gap, the stretch before a token or, last, after them all.
type lines struct {
	breaks []bool // whether a line ends in it
	fixed  []bool // whether it stays as it is
	loose  []bool // of a fixed one: whether a long line may be broken in it all the same
	body   []bool // whether a here-document is still to come: its body starts at the next line end, so none may be added
	in     []int  // the bracket each token stands in, -1 for none; a closing one stands in its own pair
	wide   []bool // of an opening bracket: whether the author ended a line before its mate
	table  []bool // of an opening bracket: whether it stands in a list over several lines, or is one
	rows   []int  // of each token of a choice laid out by hand as a table: the token that starts it, -1 for the others
	kept   []span // the stretches between #<<< and #>>>
}

type span struct{ start, end int }

func (s span) holds(at int) bool { return s.start <= at && at < s.end }

// marker is whether t is a comment on a line of its own that says mark.
func (p *program) marker(t lexer.Token, mark string) bool {
	text := p.textOf(t)
	return t.Kind == lexer.Comment && (strings.TrimRight(text, " \t\r") == mark || strings.HasPrefix(text, mark+" ")) &&
		len(bytes.TrimLeft(p.src[bytes.LastIndexByte(p.src[:t.Start], '\n')+1:t.Start], " \t")) == 0
}

// keep is the stretches between the marks #<<< and #>>>.
func (p *program) keep() (out []span) {
	if len(p.raw) > 1 {
		// Perl reads #! on the first line alone.
		if at := p.raw[0].End; p.raw[0].Kind == lexer.Whitespace && bytes.HasPrefix(p.src[at:], []byte("#!")) {
			out = append(out, span{p.raw[0].Start, at})
		}
	}
	open := -1
	for _, t := range p.raw {
		switch {
		case open < 0 && p.marker(t, "#<<<"):
			open = t.End
		case open >= 0 && p.marker(t, "#>>>"):
			out, open = append(out, span{open, t.Start}), -1
		}
	}
	if open >= 0 {
		out = append(out, span{open, len(p.src)})
	}
	return out
}

func (l *lines) keeps(at int) bool {
	return slices.ContainsFunc(l.kept, func(s span) bool { return s.holds(at) })
}

// plan decides which gaps end a line.
func (p *program) plan() *lines {
	n := len(p.toks)
	l := &lines{breaks: make([]bool, n+1), fixed: make([]bool, n+1), loose: make([]bool, n+1), body: make([]bool, n+1), in: make([]int, n), wide: make([]bool, n), table: make([]bool, n), rows: p.tables(), kept: p.keep()}
	for i, last := 0, -1; i <= n; i++ {
		for _, t := range p.before(i) {
			if t.Kind == lexer.HeredocBody {
				if last < 0 { // its opener stands inside a token of the line, the replacement of an s///e
					for last = i - 1; last > 0 && !bytes.Contains(p.src[p.raw[p.toks[last-1].raw].End:p.raw[p.toks[last].raw].Start], []byte("\n")); {
						last--
					}
				}
				for j := last + 1; j < i; j++ {
					l.body[j] = true
				}
				last = -1
			}
		}
		if i < n && last < 0 && p.raw[p.toks[i].raw].Kind == lexer.HeredocOpen {
			last = i
		}
	}
	type pair struct {
		at     int
		broken bool
	}
	open := []pair{{at: -1}}
	for i := range n {
		t := &p.toks[i]
		blanks := true
		l.breaks[i] = i == 0 || strings.HasSuffix(p.toks[i-1].text, "\n") // a format's end is a line's
		for _, r := range p.before(i) {
			blanks = blanks && r.Kind == lexer.Whitespace
			l.breaks[i] = l.breaks[i] || r.Kind == lexer.Comment || strings.Contains(p.textOf(r), "\n")
			l.fixed[i] = l.fixed[i] || !lexer.IsTrivia(r.Kind) && r.Kind != lexer.HeredocBody
		}
		l.fixed[i] = l.fixed[i] || t.sym == "FORMRBRACK" || t.frozen > 0 ||
			i > 0 && l.keeps(p.raw[t.raw].Start) && l.keeps(p.raw[p.toks[i-1].raw].Start)
		if i > 0 && t.frozen > 0 && !l.breaks[i] && blanks && !l.keeps(p.raw[t.raw].Start) {
			// Where what has several readings has a comma, or a block and a blank, each of them goes on with another item.
			a := p.toks[i-1]
			l.loose[i] = a.text == "," || a.closes && p.toks[a.mate].kind == block && len(p.before(i)) > 0
		}
		if i > 0 && p.toks[i-1].kind == deref {
			// In @{foo}, @{ foo # why } and the like, the blanks say whether foo is a name or a call.
			end := p.toks[i-1].mate
			word := end == i+1 && isWord(t.text)
			l.fixed[i] = l.fixed[i] || word || len(p.before(i)) > 1
			l.fixed[end] = l.fixed[end] || word
		}
		if !l.fixed[i] && i > 0 {
			apart := t.kind == block && l.apart(p, i)
			switch {
			case t.kind == block && !t.bare && !apart, p.closesDo(i-1) && t.rule == "sideff":
				l.breaks[i] = l.breaks[i] && !blanks
			case apart, t.follows():
				l.breaks[i] = l.breaks[i] || !l.body[i]
			}
		}
		top := &open[len(open)-1]
		top.broken = top.broken || l.breaks[i]
		l.in[i] = top.at
		switch {
		case t.kind != noBracket:
			open = append(open, pair{at: i})
		case t.closes:
			open = open[:len(open)-1]
			o := p.toks[top.at]
			l.wide[top.at] = top.broken
			if top.broken && i > top.at+1 && o.kind == block {
				for _, j := range []int{top.at + 1, i} {
					l.breaks[j] = l.breaks[j] || !l.fixed[j] && !l.body[j]
				}
			}
			open[len(open)-1].broken = open[len(open)-1].broken || top.broken
		}
	}
	for i, t := range p.toks {
		if t.kind != noBracket && t.kind != block {
			l.table[i] = l.wide[i] || l.in[i] >= 0 && l.table[l.in[i]]
		}
	}
	return l
}

// apart is whether the { at i stands on a line of its own: where its condition takes several lines, and the last of them
// is not the closing brackets of what opened on the first.
func (l *lines) apart(p *program, i int) bool {
	head := p.toks[i].head
	if head < 0 {
		return false
	}
	to := i - 1
	for to > head && p.toks[to].closes && !l.breaks[to] {
		to--
	}
	if p.toks[to].closes && l.breaks[to] && !slices.Contains(l.breaks[head+1:p.toks[to].mate+1], true) {
		return false
	}
	for j := head; j < i; j++ {
		if j > head && l.breaks[j] || strings.Contains(p.toks[j].text, "\n") {
			return true
		}
	}
	return false
}

// join puts the closing bracket at i beside the one before it, where that starts a line and they open on one line.
func (w *printer) join(i int) {
	t, last := w.toks[i], w.toks[i-1]
	if t.closes && last.closes && !w.fixed[i] && w.rows[i] < 0 && w.toks[t.mate].kind != block && !w.commented(i) &&
		!slices.Contains(w.breaks[t.mate+1:last.mate+1], true) {
		w.breaks[i] = false
	}
}

// commented is whether more than blanks stands before token i.
func (w *printer) commented(i int) bool {
	return slices.ContainsFunc(w.before(i), func(r lexer.Token) bool { return r.Kind != lexer.Whitespace })
}

// brace puts the { at i where it stands now that lines before it are broken.
func (w *printer) brace(i int) {
	if t := w.toks[i]; t.kind != block || t.head < 0 || w.fixed[i] {
		return
	}
	apart := w.apart(w.program, i)
	w.breaks[i] = apart && !w.body[i] || w.commented(i) && w.breaks[i]
}

// tables is lines.rows. A choice over several lines is a table where several blanks stand before a ?, or after a ? or :.
func (p *program) tables() []int {
	rows := make([]int, len(p.toks))
	for i := range rows {
		rows[i] = -1
	}
	for _, c := range p.choices {
		table, mate := false, -1
		for i := c.start; i < c.end-1; i++ {
			if t := p.toks[i]; mate < i && t.kind != noBracket {
				mate = t.mate
			} else if mate < i && t.choice {
				table = table || p.was(i+1) > 1 || t.sym == "PERLY_QUESTION_MARK" && p.was(i) > 1
			}
		}
		mate = -1
		for i := c.start; i < c.end && table; i++ {
			if i <= mate {
				continue
			}
			if rows[i] = c.start; p.toks[i].kind != noBracket {
				mate = p.toks[i].mate
			}
		}
	}
	return rows
}

// closesDo is whether token i is the } of a do's block.
func (p *program) closesDo(i int) bool { return p.toks[i].closes && p.toks[p.toks[i].mate].do }

// follows is whether t goes on with a statement after a block of it, on a line of its own.
func (t token) follows() bool {
	return t.at == 0 && (t.rule == "else" || t.rule == "cont" || t.rule == "finally") || t.sym == "KW_CATCH"
}

// level is an open bracket's indentation, or the file's.
type level struct {
	open  int // the bracket, -1 for the file
	outer int // of the line it opens on, and so of one that starts with its mate
	inner int // of what starts inside it: a statement, or an item of a list
	item  int // of the line the statement or item around the next token starts on
	first int // the token that statement or item starts with
}

// printer writes a program out.
type printer struct {
	*program
	*lines
	out    bytes.Buffer
	bom    int // the bytes of a byte order mark
	eol    string
	levels []level
	line   int         // the indentation of the line being written
	col    int         // the column the output has come to
	begun  int         // where its line starts
	at     int         // the number of that line, where a comment that goes on with the one above has none of its own
	op     int         // the line's operator that lines up with those around it, -1 for none
	moved  map[int]int // how far the line that each table of choices starts on has gone to the right
	notes  []row
	open   bool // whether the last of notes is the line being written
	// pads is the blanks before what lines up, by its token or, for a comment, by the gap it stands in, as ^gap; nil
	// for as long as lines are still being broken
	pads map[int]int
	// side is where the comment at the end of the line above stood and stands, for one below it that goes on with it
	side struct{ was, is int }
}

// render is p laid out: once to break its lines and measure them, and again with what lines up.
func (p *program) render() []byte {
	w := p.write(p.plan(), nil)
	return p.write(w.lines, w.lineUp()).out.Bytes()
}

// write writes p out with the line ends l and the blanks pads. Without pads it breaks long lines, which it adds to l.
func (p *program) write(l *lines, pads map[int]int) *printer {
	w := &printer{program: p, lines: l, pads: pads, op: -1, moved: map[int]int{}, eol: "\n", levels: []level{{open: -1}}}
	if i := bytes.IndexByte(p.src, '\n'); i > 0 && p.src[i-1] == '\r' {
		w.eol = "\r\n"
	}
	if len(p.raw) > 0 {
		w.bom, _ = w.out.Write(p.src[:p.raw[0].Start])
	}
	shifts := make(map[int]int) // how far each piece with several readings moves
	for i, t := range p.toks {
		if pads == nil {
			end := i
			for w.breaks[i] && end+1 < len(p.toks) && p.toks[end].closes {
				end++ // the line's length depends on what follows the brackets it starts with
				w.join(end)
			}
			w.brace(end)
		}
		if w.fixed[i] && !(w.loose[i] && w.breaks[i]) {
			w.verbatim(i, shifts[t.frozen])
		} else {
			w.gap(i)
		}
		if t.starts || w.startsItem(i) {
			w.top().item, w.top().first = w.line, i
		}
		if w.breaks[i] && t.rule == "sideff" && t.hold > 0 {
			w.top().item = w.line // what goes on with a closing if stands further in than it
		}
		if w.breaks[i] {
			w.begin(i)
		} else if w.lined(i - 1) {
			w.top().inner, w.top().item = w.col, w.col
			w.begin(i)
		}
		if n := len(w.notes) - 1; i == w.op {
			w.notes[n].col = w.col
		}
		if w.rows[i] == i {
			w.moved[i] = start(w.out.Bytes()[w.begun:]) - w.start(w.raw[t.raw].Start)
		}
		if i+1 < len(p.toks) {
			if next := p.toks[i+1].frozen; next > 0 {
				if _, ok := shifts[next]; !ok {
					shifts[next] = start(w.out.Bytes()[w.begun:]) - w.start(p.raw[t.raw].Start)
				}
			}
		}
		w.put(t.text)
		switch {
		case t.kind != noBracket:
			w.levels = append(w.levels, level{open: i, outer: w.line, inner: w.line + indent, item: w.line + indent})
		case t.closes:
			w.levels = w.levels[:len(w.levels)-1]
		}
	}
	w.gap(len(p.toks))
	return w
}

// put writes text.
func (w *printer) put(text string) {
	if text == "" {
		return
	}
	at := strings.LastIndexByte(text, '\n') + 1
	if at > 0 {
		w.at += strings.Count(text, "\n")
		w.begun, w.col, w.open = w.out.Len()+at, 0, false
	}
	w.out.WriteString(text)
	w.col = width(text[at:], w.col)
	if w.open {
		w.notes[len(w.notes)-1].end = w.col
	}
}

func (w *printer) top() *level { return &w.levels[len(w.levels)-1] }

// startsItem is whether token i is the first of an item in brackets.
func (w *printer) startsItem(i int) bool {
	if o := w.in[i]; o < 0 || w.toks[o].kind == block {
		return false
	}
	a := w.toks[i-1]
	return a.kind != noBracket || a.text == "," || a.text == ";"
}

// led is whether token i led a line of the source.
func (p *program) led(i int) bool {
	return p.lineAt(p.raw[p.toks[i-1].raw].End) < p.lineAt(p.raw[p.toks[i].raw].Start)
}

// lined is whether the bracket at open is followed by several blanks on its line, to stand its first item above others,
// which then keep that column.
func (w *printer) lined(open int) bool {
	o := w.toks[open]
	if o.kind != list && o.kind != hash || !w.wide[open] || o.mate == open+1 || w.breaks[open+1] || w.was(open+1) < 2 {
		return false
	}
	col := func(i int) int { return w.column(w.raw[w.toks[i].raw].Start) }
	first := col(open + 1)
	for i := open + 1; i < o.mate; i++ {
		if w.toks[i].kind != noBracket {
			i = w.toks[i].mate
		} else if w.toks[i].text == "," && i+1 < o.mate && col(i+1) == first && w.led(i+1) {
			return true
		}
	}
	return false
}

// indentation is that of token i where it starts a line.
func (w *printer) indentation(i int) int {
	top := w.top()
	if i == len(w.toks) {
		return top.inner
	}
	switch t := w.toks[i]; {
	case w.rows[i] >= 0 && w.rows[i] < i && w.led(i):
		return max(0, w.column(w.raw[t.raw].Start)+w.moved[w.rows[i]]) // as the author laid it out
	case t.closes:
		return top.outer
	case t.starts, w.startsItem(i), t.text == "," && top.open >= 0 && w.toks[top.open].kind != block:
		return top.inner
	case t.kind == block, t.follows():
		return top.item
	case w.beside(i):
		return top.item
	}
	return top.item + indent
}

// atStart is whether nothing stands on the line being written.
func (w *printer) atStart() bool {
	b := w.out.Bytes()
	return len(b) == w.bom || b[len(b)-1] == '\n'
}

// gap writes what stands before token i, or after them all, and the blanks and line ends the style gives it.
func (w *printer) gap(i int) {
	last := i == len(w.toks)
	if last && w.fixed[i] {
		w.verbatim(i, 0)
		return
	}
	col := w.indentation(i)
	ends := 0 // the line ends since the last text
	if w.atStart() {
		ends = 1
	}
	as := false // whether the last text written stands as it was, blanks and all
	// next goes to where the next text stands: at column at of a line of its own, or after blanks on this one.
	next := func(at, blanks int) {
		switch {
		case as:
		case ends == 0:
			w.put(strings.Repeat(" ", blanks))
		default:
			if !w.atStart() {
				w.put(w.eol)
			}
			if ends > 1 && w.out.Len() > w.bom {
				w.put(w.eol)
			}
			w.put(strings.Repeat(" ", at))
		}
		ends, as = 0, false
	}
	for _, r := range w.before(i) {
		text := w.textOf(r)
		switch {
		case w.keeps(r.Start):
			w.put(text)
			as = true
			continue
		case r.Kind == lexer.Whitespace:
			ends += strings.Count(text, "\n")
			continue
		case r.Kind == lexer.Comment:
			w.comment(i, r, col, ends > 0, next)
			continue
		case r.Kind == lexer.DataSection:
			next(0, 1)
		case r.Kind == lexer.HeredocBody || r.Kind == lexer.Pod:
			next(0, 0)
		}
		w.put(text)
		if strings.HasSuffix(text, "\n") {
			ends = 1
		}
		w.side.is = 0
		if last && r.End == len(w.src) {
			return // its line end is its own
		}
	}
	switch {
	case last:
		if !w.atStart() && !as && w.raw[len(w.raw)-1].Kind != lexer.FormatBody { // a format may end in a dot
			w.put(w.eol)
		}
		return
	case !w.breaks[i]:
		ends = 0
	case ends == 0:
		ends = 1
	}
	blanks := 0
	if ends == 0 && !as && i > 0 {
		blanks = w.blank(i)
	}
	fresh := ends > 0
	next(col, blanks)
	if fresh {
		w.side.is = 0
		w.line = col
	}
	if as := w.breaks[i] && !fresh; as {
		w.line = w.col
	}
}

// start is the column of the first text of line.
func start(line []byte) int {
	return width(string(line[:len(line)-len(bytes.TrimLeft(line, " \t"))]), 0)
}

// start is that of the line of the source that the byte at stands on.
func (p *program) start(at int) int { return start(p.src[p.lineStart(at):at]) }

// comment writes the comment r in the gap before token i, whose line is indented by col. own is whether it stands on a
// line of its own.
func (w *printer) comment(i int, r lexer.Token, col int, own bool, next func(at, blanks int)) {
	text, was := trimmed(w.textOf(r)), w.column(r.Start)
	if w.keeps(r.End) {
		text = w.textOf(r) // a #<<<, whose line end is kept, and before that a carriage return
	}
	switch {
	case i > 0 && r.Start == w.raw[w.toks[i-1].raw].End && (w.scalar(i-1) || w.scalar(i-2)):
		next(0, 0) // with a blank, what follows would make another thing of print's scalar: see peeked
		w.side.is = 0
	case !own:
		if w.pads == nil {
			w.note(i, text)
		}
		next(0, max(1, w.pads[^i]))
		w.side.was, w.side.is = was, w.col
	case directive.MatchString(text):
		next(was, 0) // in another column it would set the line number, or no longer do so
		w.side.is = 0
	case w.side.is > 0 && was == w.side.was:
		next(w.side.is, 0) // it goes on with the comment above
		w.at--
	default:
		if i < len(w.toks) && w.toks[i].closes {
			col = w.top().inner
		}
		next(col, 0)
		w.side.is = 0
	}
	w.put(text)
}

// verbatim writes what stands before token i as it is, with each line of a piece with several readings indented by shift
// more columns than it was, in spaces.
func (w *printer) verbatim(i, shift int) {
	gap := w.before(i)
	piece := i < len(w.toks) && w.toks[i].frozen > 0
	for k, r := range gap {
		text := w.textOf(r)
		at := strings.LastIndexByte(text, '\n') + 1
		if piece && r.Kind == lexer.Whitespace && (at > 0 || w.atStart()) && !w.keeps(r.Start) && !w.stays(gap[k+1:]) {
			text = text[:at] + strings.Repeat(" ", max(0, width(text[at:], 0)+shift))
		}
		w.put(text)
	}
	if w.breaks[i] {
		w.line = w.col
	}
}

// stays is whether the first of rest must stand in the column it does.
func (w *printer) stays(rest []lexer.Token) bool {
	return len(rest) > 0 && (rest[0].Kind != lexer.Comment || directive.MatchString(w.textOf(rest[0])))
}
