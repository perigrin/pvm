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
	body   []bool // whether a here-document is still to come: its body starts at the next line end, so none may be added
	wide   []bool // of an opening bracket: whether a line ends before its mate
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
	l := &lines{breaks: make([]bool, n+1), fixed: make([]bool, n+1), body: make([]bool, n+1), wide: make([]bool, n), kept: p.keep()}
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
	ends, upTo := 0, make([]int, n+1) // the line ends so far, and those before each token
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
		if i > 0 && p.toks[i-1].kind == deref {
			// In @{foo}, @{ foo # why } and the like, the blanks say whether foo is a name or a call.
			end := p.toks[i-1].mate
			word := end == i+1 && isWord(t.text)
			l.fixed[i] = l.fixed[i] || word || len(p.before(i)) > 1
			l.fixed[end] = l.fixed[end] || word
		}
		if !l.fixed[i] && i > 0 {
			long := t.head >= 0 && ends > upTo[t.head]
			switch {
			case t.kind == block && !t.bare && !long, p.closesDo(i-1) && t.rule == "sideff":
				l.breaks[i] = l.breaks[i] && !blanks
			case t.kind == block && long, t.follows():
				l.breaks[i] = l.breaks[i] || !l.body[i]
			}
		}
		top := &open[len(open)-1]
		top.broken = top.broken || l.breaks[i]
		if l.breaks[i] {
			ends++
		}
		upTo[i] = ends
		ends += strings.Count(t.text, "\n")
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
	return l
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
}

// printer writes a program out.
type printer struct {
	*program
	*lines
	out    bytes.Buffer
	bom    int // the bytes of a byte order mark
	eol    string
	levels []level
	line   int // the indentation of the line being written
	// side is where the comment at the end of the line above stood and stands, for one below it that goes on with it
	side struct{ was, is int }
}

// render is p laid out.
func (p *program) render() []byte {
	w := &printer{program: p, lines: p.plan(), eol: "\n", levels: []level{{open: -1}}}
	if i := bytes.IndexByte(p.src, '\n'); i > 0 && p.src[i-1] == '\r' {
		w.eol = "\r\n"
	}
	if len(p.raw) > 0 {
		w.bom, _ = w.out.Write(p.src[:p.raw[0].Start])
	}
	shifts := make(map[int]int) // how far each piece with several readings moves
	for i, t := range p.toks {
		if w.fixed[i] {
			w.verbatim(i, shifts[t.frozen])
		} else {
			w.gap(i)
		}
		if t.starts || w.startsItem(i) {
			w.top().item = w.line
		}
		if i > 0 && !w.breaks[i] && w.lined(i-1) {
			w.top().inner, w.top().item = w.column(), w.column()
		}
		if i+1 < len(p.toks) {
			if next := p.toks[i+1].frozen; next > 0 {
				if _, ok := shifts[next]; !ok {
					shifts[next] = start(w.out.Bytes(), w.out.Len()) - start(p.src, p.raw[t.raw].Start)
				}
			}
		}
		w.out.WriteString(t.text)
		switch {
		case t.kind != noBracket:
			w.levels = append(w.levels, level{open: i, outer: w.line, inner: w.line + indent, item: w.line + indent})
		case t.closes:
			w.levels = w.levels[:len(w.levels)-1]
		}
	}
	w.gap(len(p.toks))
	return w.out.Bytes()
}

func (w *printer) top() *level { return &w.levels[len(w.levels)-1] }

// startsItem is whether token i is the first of an item in brackets.
func (w *printer) startsItem(i int) bool {
	if o := w.top().open; o < 0 || w.toks[o].kind == block {
		return false
	}
	a := w.toks[i-1]
	return a.kind != noBracket || a.text == "," || a.text == ";"
}

// lined is whether the bracket at open is followed by several blanks on its line, to stand its first item above others.
// shortcut: they keep that column, until 7bef930c settles what is lined up by hand.
func (w *printer) lined(open int) bool {
	o := w.toks[open]
	if o.kind != list && o.kind != hash || !w.wide[open] || o.mate == open+1 {
		return false
	}
	col := func(i int) int { return column(w.src, w.raw[w.toks[i].raw].Start) }
	first := col(open + 1)
	if w.breaks[open+1] || first-column(w.src, w.raw[o.raw].End) < 2 {
		return false
	}
	for i := open + 1; i < o.mate; i++ {
		if w.toks[i].kind != noBracket {
			i = w.toks[i].mate
		} else if w.toks[i].text == "," && w.breaks[i+1] && i+1 < o.mate && col(i+1) == first {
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
	case t.closes:
		return top.outer
	case t.starts, w.startsItem(i), t.text == "," && top.open >= 0 && w.toks[top.open].kind != block:
		return top.inner
	case t.kind == block, t.follows():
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
			w.out.WriteString(strings.Repeat(" ", blanks))
		default:
			if !w.atStart() {
				w.out.WriteString(w.eol)
			}
			if ends > 1 && w.out.Len() > w.bom {
				w.out.WriteString(w.eol)
			}
			w.out.WriteString(strings.Repeat(" ", at))
		}
		ends, as = 0, false
	}
	for _, r := range w.before(i) {
		text := w.textOf(r)
		switch {
		case w.keeps(r.Start):
			w.out.WriteString(text)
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
		w.out.WriteString(text)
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
			w.out.WriteString(w.eol)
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
		w.line = w.column()
	}
}

// column is the column the output has come to.
func (w *printer) column() int { return column(w.out.Bytes(), w.out.Len()) }

// start is the column of the first text on the line of src that the byte at stands on.
func start(src []byte, at int) int {
	line := string(src[bytes.LastIndexByte(src[:at], '\n')+1 : at])
	return width(line[:len(line)-len(strings.TrimLeft(line, " \t"))], 0)
}

// comment writes the comment r in the gap before token i, whose line is indented by col. own is whether it stands on a
// line of its own.
func (w *printer) comment(i int, r lexer.Token, col int, own bool, next func(at, blanks int)) {
	text, was := trimmed(w.textOf(r)), column(w.src, r.Start)
	if w.keeps(r.End) {
		text = w.textOf(r) // a #<<<, whose line end is kept, and before that a carriage return
	}
	switch {
	case i > 0 && r.Start == w.raw[w.toks[i-1].raw].End && (w.scalar(i-1) || w.scalar(i-2)):
		next(0, 0) // with a blank, what follows would make another thing of print's scalar: see peeked
		w.side.is = 0
	case !own:
		// shortcut: what an author lined up stays, until 7bef930c lines these up itself. It keeps its column on the
		// line, since what stands before it may have become longer or shorter.
		blanks := was
		if i > 0 {
			blanks -= column(w.src, w.raw[w.toks[i-1].raw].End)
		}
		if blanks > 1 {
			blanks = was + start(w.out.Bytes(), w.out.Len()) - start(w.src, r.Start) - w.column()
		}
		next(0, max(1, blanks))
		w.side.was, w.side.is = was, w.column()
	case directive.MatchString(text):
		next(was, 0) // in another column it would set the line number, or no longer do so
		w.side.is = 0
	case w.side.is > 0 && was == w.side.was:
		next(w.side.is, 0) // it goes on with the comment above
	default:
		if i < len(w.toks) && w.toks[i].closes {
			col = w.top().inner
		}
		next(col, 0)
		w.side.is = 0
	}
	w.out.WriteString(text)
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
		w.out.WriteString(text)
	}
	if w.breaks[i] {
		w.line = w.column()
	}
}

// stays is whether the first of rest must stand in the column it does.
func (w *printer) stays(rest []lexer.Token) bool {
	return len(rest) > 0 && (rest[0].Kind != lexer.Comment || directive.MatchString(w.textOf(rest[0])))
}
