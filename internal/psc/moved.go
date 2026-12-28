// ABOUTME: Moves the analysis of an earlier text along with the edits made since, both ways.
// ABOUTME: What an edit touched has no position: no answer beats a wrong one.

package psc

import (
	"bytes"
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/types"
)

// textEdit is one change of a text: its bytes [start, oldEnd) became newLen others.
type textEdit struct {
	start, oldEnd, newLen int
	// near is [start, oldEnd) with the space around it, across which perl reads on: `$x [0]` is an element of @x, and
	// `${x} [0]` too.
	near byteSpan
	// lines is the lines the edit changed, empty where it put whole lines between two others.
	lines byteSpan
}

type byteSpan struct{ start, end int }

// newTextEdit is the edit turning old into text, false if they are the same: the bytes between their common prefix and,
// of what is left, their common suffix. The suffix stops where the prefix ends, so "aa" to "a" removes one byte, not two.
// Where the edit is between identical words, it may name the other one.
func newTextEdit(old, text []byte) (textEdit, bool) {
	if bytes.Equal(old, text) {
		return textEdit{}, false
	}
	p, s := 0, 0
	for p < len(old) && p < len(text) && old[p] == text[p] {
		p++
	}
	for s < len(old)-p && s < len(text)-p && old[len(old)-1-s] == text[len(text)-1-s] {
		s++
	}
	put := text[p : len(text)-s]
	e := textEdit{start: p, oldEnd: len(old) - s, newLen: len(put)}
	// Whole lines put in or taken out above one that begins as they do: `my $y;` above `my $x;` differs from the y on.
	// The same edit from the start of that line leaves its names alone.
	lines := put
	if len(put) == 0 {
		lines = old[e.start:e.oldEnd]
	}
	head := old[bytes.LastIndexByte(old[:e.start], '\n')+1 : e.start]
	if (e.start == e.oldEnd || len(put) == 0) && len(head) > 0 && bytes.HasSuffix(lines, slices.Concat([]byte("\n"), head)) {
		e.start, e.oldEnd = e.start-len(head), e.oldEnd-len(head)
		put = slices.Concat(head, put)[:len(put)]
	}
	e.near = byteSpan{e.start, e.oldEnd}
	for e.near.start > 0 && strings.IndexByte(" \t\r\n}", old[e.near.start-1]) >= 0 {
		e.near.start--
	}
	for e.near.end < len(old) && strings.IndexByte(" \t\r\n{", old[e.near.end]) >= 0 {
		e.near.end++
	}
	atLine := func(p int) bool { return p == 0 || old[p-1] == '\n' }
	e.lines = byteSpan{e.start, e.oldEnd}
	if !atLine(e.start) || !atLine(e.oldEnd) || len(put) > 0 && put[len(put)-1] != '\n' {
		e.lines.start = bytes.LastIndexByte(old[:e.start], '\n') + 1
		if nl := bytes.IndexByte(old[e.oldEnd:], '\n'); nl >= 0 {
			e.lines.end += nl + 1
		} else {
			e.lines.end = len(old)
		}
	}
	return e, true
}

// shift is where what e left of sp is after it, false if e replaced where sp starts.
func (e textEdit) shift(sp byteSpan) (byteSpan, bool) {
	by := e.newLen - (e.oldEnd - e.start)
	to := sp
	switch {
	case sp.start >= e.oldEnd:
		to.start += by
	case sp.start >= e.start:
		return sp, false
	}
	switch {
	case sp.end <= e.start:
	case sp.end >= e.oldEnd:
		to.end += by
	default:
		to.end = e.start
	}
	to.end = max(to.end, to.start)
	return to, true
}

// touches reports whether e changed sp or anything next to it that perl may read with it.
func (e textEdit) touches(sp byteSpan) bool { return e.near.start <= sp.end && e.near.end >= sp.start }

// onLineOf reports whether e changed a line sp is on.
func (e textEdit) onLineOf(sp byteSpan) bool {
	return e.lines.start < max(sp.end, sp.start+1) && e.lines.end > sp.start
}

// moved is where sp of the text d's analysis is of is in d.text, false if untouched does not hold of it at every edit.
func (d *document) moved(sp byteSpan, untouched func(textEdit, byteSpan) bool) (byteSpan, bool) {
	for _, e := range d.edits {
		if !untouched(e, sp) {
			return sp, false
		}
		var ok bool
		if sp, ok = e.shift(sp); !ok {
			return sp, false
		}
	}
	return sp, true
}

func untouchedWord(e textEdit, sp byteSpan) bool { return !e.touches(sp) }

func untouchedLines(e textEdit, sp byteSpan) bool { return !e.onLineOf(sp) }

// was is the offset in the text d's analysis is of of the byte at off in d.text, and the word there, sigil and all. It
// is false where the byte is an edit's, or an edit touched the word, or there is none.
func (d *document) was(off int) (int, byteSpan, bool) {
	if d.analysis == nil {
		return 0, byteSpan{}, false
	}
	if len(d.edits) == 0 && d.rec == nil {
		return off, byteSpan{}, true
	}
	for i := len(d.edits) - 1; i >= 0; i-- {
		switch e := d.edits[i]; {
		case off < e.start:
		case off >= e.start+e.newLen:
			off += e.oldEnd - e.start - e.newLen
		default:
			return 0, byteSpan{}, false
		}
	}
	w := wordAt(d.of, off)
	if w.start == w.end {
		return off, byteSpan{off, off}, len(d.edits) == 0
	}
	_, ok := d.moved(w, untouchedWord)
	return off, w, ok
}

const sigils = "$@%&*#"

func isWord(c byte) bool {
	return c == '_' || c == ':' || c == '\'' || c >= utf8.RuneSelf || // a character may be a word's, and an edit may start inside it
		'0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func isSigil(c byte) bool { return strings.IndexByte(sigils, c) >= 0 }

// wordAt is the name or number over byte off of text with the sigils ahead of it, empty if there is none.
func wordAt(text []byte, off int) byteSpan {
	at := off
	for at < len(text) && isSigil(text[at]) {
		at++
	}
	w := byteSpan{at, at}
	for w.end < len(text) && isWord(text[w.end]) {
		w.end++
	}
	if w.start == w.end {
		return w
	}
	for w.start > 0 && isWord(text[w.start-1]) {
		w.start--
	}
	for w.start > 0 && isSigil(text[w.start-1]) {
		w.start--
	}
	return w
}

// typeAt is the type of what is written over byte off of d.text, false where none is known.
func (d *document) typeAt(off uint32) (types.Type, bool) {
	at, w, ok := d.was(int(off))
	switch {
	case !ok:
		return types.Unknown, false
	case d.rec == nil:
	case d.rec.in(at):
		if d.old == nil {
			return types.Unknown, false
		}
		return d.old.typeAt(off)
	case d.rec.out.holds(string(d.of[w.start:w.end])):
		return types.Unknown, false
	}
	// A variable keeps its type while the line changes around it; the value of any other word is the line's to say.
	if len(d.edits) > 0 && !isSigil(d.of[w.start]) {
		if _, ok := d.moved(w, untouchedLines); !ok {
			return types.Unknown, false
		}
	}
	return d.analysis.TypeAt(at)
}

// definitionAt is the declaration of the variable or sub named over byte off of d.text, placed in d.text.
func (d *document) definitionAt(off uint32) (*infer.Symbol, bool) {
	at, w, ok := d.was(int(off))
	switch {
	case !ok:
		return nil, false
	case d.rec == nil:
	case d.rec.in(at):
		if d.old == nil {
			return nil, false
		}
		return d.old.definitionAt(off)
	case d.rec.out.made[bare(string(d.of[w.start:w.end]))]:
		return nil, false
	}
	sym, ok := d.analysis.DefinitionAt(at)
	if !ok {
		return nil, false
	}
	return d.place(sym)
}

// symbols is each symbol of d's analysis that d.text still declares, placed there.
func (d *document) symbols() []infer.Symbol {
	syms := []infer.Symbol{}
	if d.analysis == nil {
		return syms
	}
	for _, s := range append(d.analysis.Outline(), d.kept...) {
		if s, ok := d.place(s); ok {
			syms = append(syms, *s)
		}
	}
	slices.SortStableFunc(syms, func(a, b infer.Symbol) int { return cmp.Compare(a.StartByte, b.StartByte) })
	return syms
}

// keep adds to d, source read past a syntax error, what old says of it that this leaves out, and has the message say so.
// What old declares in the blanked text stays. Of the errors old reports there and of what is not to be trusted now, all
// stay while nothing but the blanked text has changed since, so that they do not come and go with each statement that is
// typed. After a change elsewhere, which may have settled any of them, only one that was found again, before it was
// withheld, does. A note on an import, whose list of names would change with
// each one typed, keeps old's words while that import is not read, and no other note names what it does.
func (d *document) keep(old *document, source []byte) {
	if d.old = old; old == nil {
		return
	}
	d.rec.first.Message += ", and some results are from the last version psc could read"
	for _, s := range old.symbols() {
		if d.rec.in(int(s.StartByte)) {
			d.kept = append(d.kept, s)
		}
	}
	e, _ := newTextEdit(old.of, source)
	same := d.rec.only(source, e)
	var notes, still []infer.Diagnostic
	for _, g := range old.diagnostics() {
		if at := g.Unread; g.Code == CodeUnreadImport {
			if d.rec.in(at.Pos-1) || slices.ContainsFunc(d.analysis.Loaded.Unread, func(u load.Unread) bool {
				return u.Pos == at.Pos && u.Module == at.Module
			}) {
				notes = append(notes, g)
			}
			continue
		}
		withheld := d.rec.in(int(g.StartByte)) || len(d.rec.out.trusted(source, []infer.Diagnostic{g})) == 0
		if same && withheld || slices.ContainsFunc(d.rec.all, func(a infer.Diagnostic) bool {
			return a.StartByte == g.StartByte && a.Code == g.Code && cmp.Or(a.Kept, a.Message) == cmp.Or(g.Kept, g.Message)
		}) {
			still = append(still, g)
		}
	}
	now := slices.DeleteFunc(slices.Clone(d.diags), func(g infer.Diagnostic) bool {
		return g.Code == CodeUnreadImport && slices.ContainsFunc(notes, func(n infer.Diagnostic) bool {
			return n.Unread.Pos == g.Unread.Pos || slices.ContainsFunc(namesOf(g), func(name string) bool { return slices.Contains(namesOf(n), name) })
		})
	})
	d.diags = byPlace(append(merged(still, now), notes...))
}

// namesOf are the names g, the note on an import, is about.
func namesOf(g infer.Diagnostic) []string {
	return strings.FieldsFunc(g.Names, func(c rune) bool { return c == '`' })
}

// place is sym where its declaration is in d.text, false if an edit deleted the declaration or touched its name.
func (d *document) place(sym infer.Symbol) (*infer.Symbol, bool) {
	if len(d.edits) == 0 {
		return &sym, true
	}
	whole := byteSpan{int(sym.StartByte), int(sym.EndByte)}
	name := nameIn(d.of, whole, sym)
	head := d.of[whole.start:name.start]
	name, ok := d.moved(name, untouchedWord)
	if !ok {
		return nil, false
	}
	whole, ok = d.moved(whole, func(textEdit, byteSpan) bool { return true })
	// A `my` typed above this one is the same word, so whole may start there. What stands before the name is its own;
	// where that has changed, the name is the declaration's start.
	whole.start = name.start
	if bytes.HasSuffix(d.text.Text[:name.start], head) {
		whole.start -= len(head)
	}
	sym.StartByte, sym.EndByte = uint32(whole.start), uint32(max(whole.end, name.end))
	return &sym, ok
}

// nameIn is where the declaration at sp of text writes sym's name, or sp if it writes it another way.
func nameIn(text []byte, sp byteSpan, sym infer.Symbol) byteSpan {
	bare := strings.TrimLeft(sym.Name, sigils)
	for at := sp.start; bare != "" && at < sp.end; {
		i := bytes.Index(text[at:sp.end], []byte(bare))
		if i < 0 {
			break
		}
		w := wordAt(text, at+i)
		word := string(text[w.start:w.end])
		// `my $my` writes the name second, and so does `my ($x, @x)` that of @x.
		if word == sym.Name || sym.Kind != infer.SymVariable && strings.TrimLeft(word, sigils) == bare {
			return w
		}
		at += i + len(bare)
	}
	return sp
}

// diagnostics is what d's analysis reported, placed in d.text, less what is on a line changed since. A message that names
// a line says so only while that is its number. The note on an import goes with the line of the import alone: it stands
// at the first name it lists, or, once that is gone, at the import.
func (d *document) diagnostics() []infer.Diagnostic {
	if len(d.edits) == 0 {
		return slices.Clone(d.diags)
	}
	anywhere := func(textEdit, byteSpan) bool { return true }
	var diags []infer.Diagnostic
	for _, g := range d.diags {
		at := byteSpan{int(g.StartByte), int(g.EndByte)}
		sp, ok := d.moved(at, untouchedLines)
		if g.Code == CodeUnreadImport && g.Unread.Pos > 0 {
			var use byteSpan
			use, ok = d.moved(byteSpan{g.Unread.Pos - 1, g.Unread.Pos}, untouchedLines)
			var there bool
			if sp, there = d.moved(at, anywhere); !there {
				sp = use
			}
		}
		if !ok {
			continue
		}
		g.StartByte, g.EndByte = uint32(sp.start), uint32(sp.end)
		for _, pos := range []*int{&g.Unread.Pos, &g.UndefAt} { // what a message names the line of
			if *pos == 0 {
				continue
			}
			to, ok := d.moved(byteSpan{*pos - 1, *pos}, anywhere)
			if !ok || bytes.Count(d.of[:*pos-1], []byte("\n")) != bytes.Count(d.text.Text[:to.start], []byte("\n")) {
				g.Message = cmp.Or(g.Kept, g.Message)
			}
			*pos = to.start + 1
		}
		diags = append(diags, g)
	}
	return diags
}
