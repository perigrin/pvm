// ABOUTME: Recovery from syntax errors: the broken statement is blanked in memory and the file is read again.
// ABOUTME: Every other byte keeps its place, and nothing is reported that rests on what the blanked text says.

package psc

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/lexer"
)

// The limits of one recovery: the repairs tried, and the time after which psc check and the editor end it, in a read too.
const (
	maxRepairs  = 12
	checkLimit  = 10 * time.Second
	editorLimit = 2 * time.Second
)

// errTooLong is what a recovery past its deadline ends with.
var errTooLong = errors.New("the recovery from a syntax error took too long")

// repairKind is what a repair does to the text.
type repairKind int

const (
	blankStatement repairKind = iota
	writeCloser               // a `}` is written where a block with none ends
	blankCloser               // a `}` that closes nothing is blanked
)

// repair is one change to a text the chart refuses.
type repair struct {
	kind repairKind
	// blanked is the text made spaces, the statement or `}` first and then the bodies of its here-documents; for
	// writeCloser it is the one byte the `}` is written over.
	blanked []byteSpan
	// open is how many more `{` than `}` the blanked text has.
	open int
	// doubted is the text beside blanked whose names may not be what the repaired text makes of them.
	doubted []byteSpan
	block   byteSpan // for the other two kinds, the block that `}` ends or seems to, up to the code after it
	line    int      // of writeCloser, the line the block is taken to end on
	from    int      // where what is code and what is text starts to be in doubt, math.MaxInt for nowhere
}

func (f repair) start() int { return f.blanked[0].start }
func (f repair) end() int   { return f.blanked[0].end }

// recovered is a file with a syntax error as it is read once repaired: its analysis and what check reports of that,
// less what rests on the blanked text, and a note for each later syntax error.
type recovered struct {
	analysis *infer.NodeFileAnalysis
	diags    []infer.Diagnostic
	all      []infer.Diagnostic // what was reported before any of it was withheld
	repairs  []repair
	out      *blanked
	first    infer.Diagnostic // the first syntax error, which says what was not read
	part     bool             // it is only what part reads
}

// in is whether byte at of the file was blanked.
func (rec *recovered) in(at int) bool {
	return slices.ContainsFunc(rec.repairs, func(f repair) bool {
		return slices.ContainsFunc(f.blanked, func(s byteSpan) bool { return s.start <= at && at < s.end })
	})
}

// only is whether all that e, which gave source, wrote lies in one text that was blanked, or at its edge where that is
// nothing but spaces.
func (rec *recovered) only(source []byte, e textEdit) bool {
	text, end := source[e.start:e.start+e.newLen], e.start+e.newLen
	start := end - len(bytes.TrimLeft(text, " \t\r\n"))
	end = e.start + len(bytes.TrimRight(text, " \t\r\n"))
	return slices.ContainsFunc(rec.repairs, func(f repair) bool {
		return slices.ContainsFunc(f.blanked, func(s byteSpan) bool { return s.start <= start && end <= s.end })
	})
}

// blockWords start a statement that a block ends. One that is false cannot be closed inside its block: a `try` needs a
// `catch` too.
var blockWords = map[string]bool{
	"if": true, "unless": true, "elsif": true, "else": true, "while": true, "until": true, "for": true, "foreach": true,
	"continue": true, "sub": true, "method": true, "package": true, "class": true, "given": true, "when": true,
	"default": true, "catch": true, "finally": true, "defer": true, "BEGIN": true, "UNITCHECK": true, "CHECK": true,
	"INIT": true, "END": true, "ADJUST": true, "try": false,
}

// recover repairs source, which the chart refuses as r says, until it can be read. It is nil where maxRepairs do not do
// it. The error is errTooLong once deadline has passed, and otherwise what c.stop ended a read with.
func (c *chartChecker) recover(path string, source []byte, r *infer.NodeRefusal, deadline time.Time) (*recovered, error) {
	was := c.stop
	defer func() { c.stop = was }()
	c.stop = func() error {
		if was != nil {
			if err := was(); err != nil {
				return err
			}
		}
		if c.time().After(deadline) {
			return errTooLong
		}
		return nil
	}
	rec := &recovered{}
	var later []infer.Diagnostic
	text, wide, tried, own := source, false, map[int]bool{}, codeTokens(r)
	var narrow []byte // the text the narrow repair of this refusal gave, and the refusal of that
	var after *infer.NodeRefusal
	note := func(b *blanked, fix repair) []infer.Diagnostic { // of r, where it is not the first refusal and no repair's doing
		if len(rec.repairs) == 0 || b.caused(source, text, r, rec.repairs, fix) {
			return nil
		}
		why, _ := refusedAt(r, text)
		return []infer.Diagnostic{{StartByte: uint32(r.Byte), EndByte: uint32(r.Byte + 1), Severity: infer.Info, Code: CodeSyntax,
			Message: "this may be another syntax error: " + why}}
	}
	for range maxRepairs {
		if err := c.stop(); err != nil {
			return nil, err
		}
		out, fix, ok := mend(text, r, own, wide, tried)
		if !ok || bytes.Equal(out, text) {
			return nil, nil
		}
		repairs := append(slices.Clip(rec.repairs), fix)
		b := blankedText(source, repairs)
		again := after
		if !wide || !bytes.Equal(out, narrow) {
			res, refused, diags, err := c.read(path, out, b)
			if err != nil {
				return nil, err
			}
			if refused == nil {
				return &recovered{analysis: res, diags: b.trusted(source, slices.Concat(diags, later, note(b, fix))), all: diags, repairs: repairs, out: b}, nil
			}
			again = refused
		}
		toks := codeTokens(again)
		at := tokenAt(toks, again.Byte)
		if fix.kind == blankStatement && !wide && !past(toks, at, innerBlock(openFrames(out, toks, at).frames).stmt, again, r, fix) {
			wide, narrow, after = true, out, again
			continue
		}
		later = append(later, note(b, fix)...)
		text, r, wide, rec.repairs = out, again, false, repairs
	}
	return nil, nil
}

// part is what can be read of source before the byte r refuses it at, for the editor where recover fails, nil for
// nothing. The text from an open block's current statement on is blanked, and the blocks open there are closed: the
// innermost one's, and where that cannot be read, as in a `try` without its `catch`, the next one's.
func (c *chartChecker) part(path string, source []byte, r *infer.NodeRefusal) (*recovered, error) {
	toks := codeTokens(r)
	frames := openFrames(source, toks, tokenAt(toks, r.Byte)).frames
	for i, f := range slices.Backward(frames) {
		cut := r.Byte
		if f.stmt >= 0 {
			cut = toks[f.stmt].Start
		}
		if !f.block || cut == 0 {
			continue
		}
		closers := ""
		for _, g := range frames[1 : i+1] {
			closers = map[byte]string{'(': ")", '[': "]", '{': "}"}[source[toks[g.open].Start]] + closers
		}
		fix := repair{blanked: []byteSpan{{cut, len(source)}}, from: cut}
		text := blank(source, fix)
		text = append(append(text[:cut:cut], closers+";"...), text[min(len(text), cut+len(closers)+1):]...)
		b := blankedText(source, []repair{fix})
		res, _, _, err := c.read(path, text, b)
		if err != nil {
			return nil, err
		}
		if res != nil {
			return &recovered{analysis: res, repairs: []repair{fix}, out: b, part: true}, nil
		}
	}
	return nil, nil
}

// past is whether fix got the text past r, the refusal it was made for. The text is refused again at toks[at], in the
// statement that starts at toks[from], and that is no longer what fix left of the broken one.
func past(toks []lexer.Token, at, from int, again, r *infer.NodeRefusal, fix repair) bool {
	if from < 0 {
		from = at
	}
	return again.Byte > max(r.Byte, fix.end()) || from > tokenAt(toks, fix.end())
}

// codeTokens are the tokens of the text r refuses that are code, nil where their bytes are not the file's.
func codeTokens(r *infer.NodeRefusal) []lexer.Token {
	f := r.Loaded.File
	if f == nil || f.Stream == nil || f.Pos != nil {
		return nil
	}
	var out []lexer.Token
	for _, t := range f.Stream.Tokens {
		if raw := f.Stream.Raw[t.Index]; raw.End > raw.Start {
			out = append(out, raw)
		}
	}
	return out
}

// tokenAt is the index of the first of toks that starts at byte at or later.
func tokenAt(toks []lexer.Token, at int) int {
	i, _ := slices.BinarySearchFunc(toks, at, func(t lexer.Token, at int) int { return cmp.Compare(t.Start, at) })
	return i
}

// openFrame is a bracket open where a text is refused, or, first, the file around them all.
type openFrame struct {
	open  int // its token, -1 for the file
	block bool
	stmt  int // the token its current statement starts with, -1 where that has none yet
	in    int // the token the statement around it starts with, -1 for the file
}

// innerBlock is the innermost of frames that holds statements.
func innerBlock(frames []openFrame) openFrame {
	for i := len(frames) - 1; ; i-- {
		if frames[i].block {
			return frames[i]
		}
	}
}

// opened is what openFrames finds before a token.
type opened struct {
	frames []openFrame // the brackets open there, outermost first, after the file
	blocks []openFrame // each block that opens before it
	starts []int       // the tokens that start a statement or end a block after one
	// lost is the statement whose `${`, `@{` or the like has no end, by its first token and the byte it ends at: the
	// bracket holds a `;` at the end of a line. It is 0 to 0 for none.
	lost [2]int
}

// openFrames is what is open, and what was, before toks[at].
func openFrames(src []byte, toks []lexer.Token, at int) opened {
	var out opened
	text := func(i int) string {
		if i >= len(toks) {
			return ""
		}
		return string(src[toks[i].Start:toks[i].End])
	}
	frames := []openFrame{{open: -1, block: true, stmt: -1, in: -1}}
	for i, t := range toks[:at] {
		top := &frames[len(frames)-1]
		if top.block && (top.stmt < 0 || t.Kind == lexer.CloseBracket) {
			out.starts = append(out.starts, i)
		}
		if t.Kind == lexer.CloseBracket {
			if len(frames) > 1 {
				was := *top
				frames = frames[:len(frames)-1]
				if top = &frames[len(frames)-1]; was.block && top.block && top.stmt >= 0 && endsStatement(src, toks, text, top.stmt, i) {
					top.stmt = -1
				}
			}
			continue
		}
		if top.block && top.stmt < 0 {
			top.stmt = i
		}
		switch s := text(i); {
		case top.block && (t.Kind == lexer.Semicolon || t.Kind == lexer.FormatBody):
			top.stmt = -1
		case t.Kind == lexer.Semicolon && out.lost[1] == 0 && (i+1 == len(toks) || bytes.IndexByte(src[t.End:toks[i+1].Start], '\n') >= 0):
			out.lost = [2]int{innerBlock(frames).stmt, t.End}
		case t.Kind == lexer.Operator && (s == "{" || s == "(" || s == "["):
			f := openFrame{open: i, block: s == "{" && t.OpensBlock, stmt: -1, in: innerBlock(frames).stmt}
			frames = append(frames, f)
			if f.block {
				out.blocks = append(out.blocks, f)
			}
		}
	}
	out.frames = frames
	return out
}

// goesOn are the words that go on with a statement after its block.
var goesOn = []string{"else", "elsif", "continue", "catch", "finally"}

// endsStatement is whether the `}` toks[i] of a block ends the statement that starts at toks[stmt]. One that needs a `;`
// is taken to end too where the next line starts another: the `;` is then what is missing.
func endsStatement(src []byte, toks []lexer.Token, text func(int) string, stmt, i int) bool {
	if _, block := blockWords[text(stmt)]; block || text(stmt) == "{" {
		return true // what goes on with it, as an else does, is taken for a statement of its own
	}
	return i+1 < len(toks) && bytes.IndexByte(src[toks[i].End:toks[i+1].Start], '\n') >= 0 &&
		!slices.Contains([]string{"while", "until", "if", "unless", "for", "foreach", ")", ",", "=>", ";", "->", "}", "]", "(", "or", "and", "||", "&&", "//", ".", "?", ":"}, text(i+1))
}

// column is how deep the line of byte at is indented.
func column(src []byte, at int) int {
	n := 0
	for _, c := range src[lineStart(src, at):] {
		switch c {
		case ' ':
			n++
		case '\t':
			n += 8 - n%8
		default:
			return n
		}
	}
	return n
}

// lineStart is where the line of byte at starts, and nextLine where the one after it does.
func lineStart(src []byte, at int) int { return bytes.LastIndexByte(src[:at], '\n') + 1 }
func nextLine(src []byte, at int) int {
	if n := bytes.IndexByte(src[at:], '\n'); n >= 0 {
		return at + n + 1
	}
	return len(src)
}

// mend is src, which the chart refuses as r says, with one repair. A statement is blanked to the next line indented no
// deeper than it, or, with wide, to its `;` or the `}` around it. own are the tokens of the file
// before any repair, and tried the `{` a `}` was written for before.
func mend(src []byte, r *infer.NodeRefusal, own []lexer.Token, wide bool, tried map[int]bool) (text []byte, fix repair, ok bool) {
	toks := codeTokens(r)
	if len(toks) == 0 {
		return nil, fix, false
	}
	fix.from = unsure(src, toks, own, r.Byte)
	sure, refused := fix.from == math.MaxInt, r.Byte
	for _, h := range hereDocs(src, toks, 0, r.Byte) {
		i := tokenAt(toks, h.at+1) - 1
		if h.body.start <= refused && refused < h.body.end && !h.endless && i >= 0 && toks[i].End > h.at {
			refused = toks[i].Start // its text is read as code, so its opener is what is wrong
		}
	}
	at := tokenAt(toks, refused)
	open := openFrames(src, toks, at)
	frames := open.frames
	if at == len(toks) && open.lost[1] > 0 {
		from := toks[open.lost[0]].Start
		fix.blanked = []byteSpan{{from, open.lost[1]}}
		fix.doubted = around(src, toks, openFrames(src, toks, open.lost[0]).frames, from, exits.Match(src[from:open.lost[1]]))
		return blank(src, fix), fix, true
	}
	if at == len(toks) && len(frames) > 1 && frames[len(frames)-1].block {
		if text, closed, ok := closeBlock(src, r, toks, frames, tried); ok {
			closed.from = fix.from
			return text, closed, true
		}
	}
	if at < len(toks) && len(frames) == 1 && string(src[toks[at].Start:toks[at].End]) == "}" {
		fix = repair{kind: blankCloser, from: fix.from, blanked: []byteSpan{{toks[at].Start, toks[at].End}}, block: byteSpan{blockStart(src, toks[at].Start), toks[at].Start}}
		return blank(src, fix), fix, true
	}
	inner := innerBlock(frames)
	first := inner.stmt
	if first < 0 {
		first = at
	}
	if first == len(toks) { // a block with nothing in it is open, and no room for its `}`
		first = inner.in
	}
	if first < 0 {
		return nil, fix, false
	}
	from := toks[first].Start
	end := statementEnd(src, toks, first, refused)
	if !wide {
		end = min(end, shallower(src, toks, from, refused, sure))
	}
	if end <= from {
		return nil, fix, false
	}
	for _, t := range toks[first:tokenAt(toks, end)] {
		switch string(src[t.Start:t.End]) {
		case "{":
			fix.open++
		case "}":
			fix.open--
		}
	}
	fix.blanked = []byteSpan{{from, end}}
	for _, h := range hereDocs(src, toks, from, end) {
		if h.body.end > end {
			fix.blanked = append(fix.blanked, h.body)
		}
		if h.endless {
			fix.from = min(fix.from, h.body.start)
		}
	}
	// a quote with no end holds what follows, unless its line ends as a statement does: its other mark is then missing there
	if q := toks[len(toks)-1]; q.Kind == lexer.UnknownRest && q.Start < end && !bytes.HasSuffix(bytes.TrimSpace(src[q.Start:nextLine(src, q.Start)]), []byte(";")) {
		fix.from = min(fix.from, q.Start)
	}
	fix.doubted = around(src, toks, frames, from, exits.Match(src[from:end]))
	text = blank(src, fix)
	text[from] = ';' // so that what is before it still ends, and a `{` just before it is still a block's
	return text, fix, true
}

// blank is src with what fix blanks made spaces, its line ends kept.
func blank(src []byte, fix repair) []byte {
	out := bytes.Clone(src)
	for _, s := range fix.blanked {
		for i := s.start; i < s.end; i++ {
			if out[i] != '\n' && out[i] != '\r' {
				out[i] = ' '
			}
		}
	}
	return out
}

// statementEnd is where the statement that starts at toks[first] ends, past the byte at: after its `;`, before the `}`
// around it, or where the code ends.
func statementEnd(src []byte, toks []lexer.Token, first, at int) int {
	depth := 0
	for _, t := range toks[first:] {
		s := string(src[t.Start:t.End])
		switch {
		case t.Kind == lexer.CloseBracket && depth > 0:
			depth--
		case t.Kind == lexer.CloseBracket && s == "}" && t.Start > toks[first].Start:
			return t.Start
		case t.Kind == lexer.Operator && (s == "{" || s == "(" || s == "["):
			depth++
		case t.Kind == lexer.Semicolon && depth == 0 && t.End > at:
			return t.End
		}
	}
	return toks[len(toks)-1].End
}

// shallower is where the statement at byte from ends by its indentation: before the next line of code indented no
// deeper that does not go on with it, less the blank lines and the comments before that. at is
// where it is refused, and sure whether the quotes after that are read rightly.
func shallower(src []byte, toks []lexer.Token, from, at int, sure bool) int {
	depth, end := column(src, from), from
	for p := from; p < len(src); {
		next := nextLine(src, p)
		for _, h := range hereDocs(src, toks, p, next) {
			if h.endless {
				return p + len(bytes.TrimRight(src[p:next], " \t\r\n"))
			}
			next = max(next, h.body.end)
		}
		for i := tokenAt(toks, next) - 1; i >= 0 && toks[i].Kind == lexer.Quote && toks[i].End > next && (sure && toks[i].Start > at || bracketed.Match(src[toks[i].Start:toks[i].End])); i = tokenAt(toks, next) - 1 {
			next = nextLine(src, toks[i].End-1) // the quote is not what is refused, so its lines are its own
		}
		q := p + len(src[p:next]) - len(bytes.TrimLeft(src[p:next], " \t\r\n"))
		open := bytes.Count(src[from:q], []byte("{")) - bytes.Count(src[from:q], []byte("}"))
		closes := src[min(q, len(src)-1)] == '}' && column(src, q) == depth && (sure || at > q) && open > 0
		if p > from && q < next && src[q] != '#' && column(src, q) <= depth && src[q] != ')' && src[q] != ']' && src[q] != '{' && !closes {
			break
		}
		if q < next && src[q] != '#' {
			end = p + len(bytes.TrimRight(src[p:next], " \t\r\n"))
		}
		if closes && open == 1 && !bytes.Contains(src[q:next], []byte("{")) {
			break // its last block has ended
		}
		p = next
	}
	return end
}

// hereOpen is the start of a here-document, also one mistyped: with a character too many, or a quote with no end.
var hereOpen = regexp.MustCompile(`<[^\s"'$@%&<>=(\[{]?<~?[ \t]*[^\pL\pN_\s$@%&<>=(\[{]??[ \t]*(?:"([^"\n]*)"|'([^'\n]*)'|["']?([\pL_][\pL\pN_]*))`)

// terms are the tokens that end a term.
var terms = []lexer.Kind{lexer.Number, lexer.Variable, lexer.Quote, lexer.CloseBracket}

// hereDoc is a here-document: where it is opened, and its body with the line that ends it. An endless one has no such
// line, and its body is the rest of the file.
type hereDoc struct {
	at      int
	body    byteSpan
	endless bool
}

// hereDocs are the here-documents that start in src from from to end. They are found in the text, since the tokens after
// a syntax error may be read wrongly; one that is endless must be a token too, so that it is in no string or comment,
// and where the lexer does not take it for a here-document, none that follows a term: that is a shift.
func hereDocs(src []byte, toks []lexer.Token, from, end int) []hereDoc {
	var out []hereDoc
	line := 0 // where the next body starts
	for _, m := range hereOpen.FindAllSubmatchIndex(src[from:nextLine(src, max(from, end-1))], -1) {
		if from+m[0] >= end {
			break
		}
		h := hereDoc{at: from + m[0], endless: true}
		line = max(line, nextLine(src, h.at))
		var word []byte
		for g := 2; g < 8; g += 2 {
			if m[g] >= 0 {
				word = src[from+m[g] : from+m[g+1]]
			}
		}
		indented := bytes.IndexByte(src[h.at:from+m[1]], '~') >= 0
		p := line
		for p < len(src) && h.endless {
			next := nextLine(src, p)
			l := bytes.TrimRight(src[p:next], "\r\n")
			if indented {
				l = bytes.TrimLeft(l, " \t")
			}
			h.endless = !bytes.Equal(l, word)
			p = next
		}
		if i := tokenAt(toks, h.at); h.endless && (i == len(toks) || toks[i].Start != h.at ||
			toks[i].Kind != lexer.HeredocOpen && i > 0 && slices.Contains(terms, toks[i-1].Kind)) {
			continue
		}
		h.body = byteSpan{line, p}
		out, line = append(out, h), p
	}
	return out
}

// exits are the words by which a statement leaves the code around it: once one is blanked, that code seems to go on.
var exits = regexp.MustCompile(`\b(?:return|die|croak|confess|exit|exec|last|next|redo|goto)\b`)

// around is what is around a statement blanked at byte from whose names it may bear on: of each statement with a block
// that is open there, what is before the `{`, where a loop has what its variable stands for, and all of it where it may
// go on after the block, as one with a sub or a map does. Where the blanked statement leaves the code around it, it is
// all that is before it from the outermost of these on.
func around(src []byte, toks []lexer.Token, frames []openFrame, from int, leaves bool) []byteSpan {
	var out []byteSpan
	for _, f := range frames[1:] {
		if !f.block || f.in < 0 {
			continue
		}
		start, end := toks[f.in].Start, toks[f.open].Start
		_, block := blockWords[string(src[start:toks[f.in].End])]
		if before := toks[max(f.open-1, 0)]; !block || slices.Contains([]string{"map", "grep", "sort"}, string(src[before.Start:before.End])) {
			end = statementEnd(src, toks, f.in, from)
		}
		out = append(out, byteSpan{start, end})
	}
	if leaves && len(out) > 0 {
		out = append(out, byteSpan{out[0].start, from})
	}
	return out
}

// codeLine is the end of a line of code, wordNext a word that goes on, and bracketed the start of a quote between brackets.
var (
	codeLine  = regexp.MustCompile(`[;{}][ \t]*(?:#.*)?\r?\n`)
	wordNext  = regexp.MustCompile(`^[\pL\pN_]`)
	bracketed = regexp.MustCompile(`^(?:q[qwrx]?|m|s|tr|y)?\s*[({\[<]`)
)

// unsure is where the text of src may be read as code, or code as text, given that it is refused at byte at: from the
// first suspect quote before that. It is math.MaxInt where there is none.
func unsure(src []byte, toks, own []lexer.Token, at int) int {
	for _, t := range toks {
		if t.Kind == lexer.Quote && t.Start <= at && suspect(src, own, t) {
			return t.Start
		}
	}
	return math.MaxInt
}

// suspect is whether the quote t may end at another place than was meant. One with the same mark at both ends may where
// it holds lines of code, since a quote with no end takes the start of the next one for its own, and where it spans
// lines and a word goes on after it, as after the apostrophe of a comment in it. One between brackets may where it spans
// lines and a bracket of its kind after it closes nothing in own, the tokens before any repair.
func suspect(src []byte, own []lexer.Token, t lexer.Token) bool {
	text := src[t.Start:t.End]
	lines := bytes.IndexByte(text, '\n') >= 0
	mark := bracketed.Find(text)
	if mark == nil {
		return codeLine.Match(text) || lines && wordNext.Match(src[t.End:])
	}
	if !lines {
		return false
	}
	open := mark[len(mark)-1]
	depth, closes := 0, map[byte]byte{'(': ')', '{': '}', '[': ']', '<': '>'}[open]
	for _, o := range own {
		switch c := src[o.Start]; {
		case o.End > o.Start+1:
		case c == open:
			depth++
		case c == closes && depth > 0:
			depth--
		case c == closes && o.Start >= t.End:
			return true
		}
	}
	return false
}

// blockStart is where the block that a `}` at byte at seems to close starts: the line above it indented no deeper, and
// where that is only a `{`, the one above that.
func blockStart(src []byte, at int) int {
	depth, p := column(src, at), lineStart(src, at)
	for p > 0 {
		p = lineStart(src, p-1)
		line := bytes.TrimSpace(src[p:nextLine(src, p)])
		if len(line) > 0 && line[0] != '#' && column(src, p) <= depth && !bytes.Equal(line, []byte("{")) {
			break
		}
	}
	return p
}

// closeBlock is src, whose code ends with the last of frames, a block, open, with a `}` written where the indentation
// says one is missing: before the first statement on a line indented no deeper than that of its `{` that does not close it. Where no
// line says so, it is where the code ends.
func closeBlock(src []byte, r *infer.NodeRefusal, toks []lexer.Token, frames []openFrame, tried map[int]bool) ([]byte, repair, bool) {
	var lines []int // the token each line of code starts with
	for i, t := range toks {
		if i == 0 || lineStart(src, t.Start) >= toks[i-1].End {
			lines = append(lines, i)
		}
	}
	all := openFrames(src, toks, len(toks))
	write := func(f openFrame, before int) ([]byte, repair, bool) {
		at, ok := room(src, r, toks[before-1])
		if !ok {
			return nil, repair{}, false
		}
		out := bytes.Clone(src)
		out[at] = '}'
		next := len(src)
		if before < len(toks) {
			next = toks[before].Start
		}
		return out, repair{kind: writeCloser, blanked: []byteSpan{{at, at + 1}}, line: 1 + bytes.Count(src[:toks[before-1].End-1], []byte("\n")),
			block: byteSpan{toks[f.open].Start, next}, doubted: around(src, toks, []openFrame{{}, f}, toks[f.open].Start, false)}, true
	}
	for _, f := range all.blocks {
		if f.open < frames[1].open || tried[toks[f.open].Start] || closedOnLine(src, toks, f.open) {
			continue
		}
		depth := column(src, toks[f.open].Start)
		stmt := min(depth, column(src, toks[max(f.in, 0)].Start))
		k, _ := slices.BinarySearch(lines, f.open+1)
		for ; k < len(lines); k++ {
			t := toks[lines[k]]
			d := column(src, t.Start)
			if closes := src[t.Start] == '}'; closes && stmt <= d && d <= depth {
				break
			} else if _, ok := slices.BinarySearch(all.starts, lines[k]); ok && d <= stmt {
				tried[toks[f.open].Start] = true
				if out, fix, ok := write(f, lines[k]); ok {
					return out, fix, true
				}
				break
			}
		}
	}
	return write(frames[len(frames)-1], len(toks))
}

// closedOnLine is whether the block toks[open] opens is closed on the line it is opened on.
func closedOnLine(src []byte, toks []lexer.Token, open int) bool {
	depth, end := 0, nextLine(src, toks[open].Start)
	for _, t := range toks[open:] {
		if t.Start >= end {
			return false
		}
		switch src[t.Start] {
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				return true
			}
		}
	}
	return false
}

// room is the byte after the token prev, and before the next, that a `}` may be written over: a space or a line end, but
// not one that a comment, a here-document or a pod needs, or else prev itself where that is a `;`, which a `}` makes
// needless. ok is false where there is none.
func room(src []byte, r *infer.NodeRefusal, prev lexer.Token) (at int, ok bool) {
	raw := r.Loaded.File.Stream.Raw
	i, _ := slices.BinarySearchFunc(raw, prev.End, func(t lexer.Token, at int) int { return cmp.Compare(t.Start, at) })
	for ; i < len(raw); i++ {
		t := raw[i]
		switch t.Kind {
		case lexer.Comment, lexer.HeredocBody, lexer.Pod:
			continue
		case lexer.Whitespace:
			start, end := t.Start, t.End
			if i > 0 && raw[i-1].Kind == lexer.Comment {
				start++
			}
			if i+1 < len(raw) && slices.Contains([]lexer.Kind{lexer.HeredocBody, lexer.Pod, lexer.DataSection}, raw[i+1].Kind) {
				end--
			}
			if start < end {
				return start, true
			}
			continue
		}
		break
	}
	return prev.Start, prev.Kind == lexer.Semicolon && prev.End <= len(src)
}

// blanked is what the text that repairs took out of a file says, for want of which nothing is to be reported. The text of
// a block whose `}` was a guess counts as taken out too.
type blanked struct {
	names   map[string]bool // each variable, sub and package it names, without sigil or package
	made    map[string]bool // those of them it may declare
	unread  []load.Unread   // each import it makes, whose Reason is reasonBlanked
	imports int             // where the first import or BEGIN block it holds starts, math.MaxInt for none
	from    int             // where nothing is reported any more, likewise
}

// reasonBlanked is the Reason of an import in the blanked text.
const reasonBlanked = "it stands in a statement with a syntax error"

var (
	// wordIn is a name with what stands before it, by which one spelled like a keyword is told from the keyword.
	wordIn = regexp.MustCompile(`([$@%&*]\{?|\b(?:sub|method)\s+)?([\pL\pN\pM_]+)`)
	// quoteIn is a string on one line, and spells what makes a string's text name a sub or a package.
	quoteIn = regexp.MustCompile(`"(?:[^"\\\n]|\\.)*"|'(?:[^'\\\n]|\\.)*'`)
	notCode = regexp.MustCompile(`(?m)` + quoteIn.String() + `|(?:^|\s)#.*`)
	spells  = regexp.MustCompile(`\bcan\b|\bISA\b|\b(?:use|no|require|goto|bless)\b|[*&]\{|["']\s*->`)
	// useIn is a use or no statement, beginIn what else may import or change @INC, packageIn a package statement.
	useIn     = regexp.MustCompile(`(?m)(?:^|[;{}])[ \t]*(?:use|no)\b\s*(v?[0-9][0-9._]*|[A-Za-z_][\w:]*)?`)
	beginIn   = regexp.MustCompile(`\b(?:BEGIN|require)\b|@INC\b`)
	packageIn = regexp.MustCompile(`(?m)(?:^|[;{}])[ \t]*(?:package|class)\s+[A-Za-z_]`)
	quietIn   = regexp.MustCompile(`\bno\s+warnings\b`)
	// evalIn is an eval of a string, refIn a reference taken, signedIn a sub with a signature, or what is one with the feature.
	evalIn   = regexp.MustCompile(`(?:^|[^$@%&*>:\w])eval\b\s*(?:[^\s{]|$)`)
	refIn    = regexp.MustCompile(`\\\s*(?:(?:my|our|local|state)\s*)?(?:\([^()]*\)|[$@%&]\{?\s*[\pL_][\pL\pN\pM_:]*)`)
	signedIn = regexp.MustCompile(`\bsub\s+[\pL_][\pL\pN_:]*\s*\([^()]*[\pL_]`)
	// madeIn is what declares a variable or a sub, or assigns to a glob.
	madeIn = regexp.MustCompile(`(?:\b(?:my|our|state|field|sub|method)\b|\*[\pL_{])[^;={]*`)
	// hintsOnly are the modules whose import only changes how the file is read.
	hintsOnly = regexp.MustCompile(`^(?:v?[0-9].*|strict|warnings|feature|experimental|utf8|integer|bytes|locale|re)$`)
)

// blankedText is what repairs took out of source.
func blankedText(source []byte, repairs []repair) *blanked {
	b := &blanked{names: map[string]bool{}, made: map[string]bool{}, imports: math.MaxInt, from: math.MaxInt}
	for _, f := range repairs {
		b.from = min(b.from, f.from)
		for _, s := range f.doubted {
			b.add(source[s.start:s.end], false)
			if beginIn.Match(source[s.start:s.end]) { // what a BEGIN block around it makes of @INC
				b.imports = min(b.imports, s.start)
			}
		}
		if f.kind == blankStatement {
			b.take(source, f.blanked[0])
			for _, s := range f.blanked[1:] { // text, but for what it interpolates
				b.add(source[s.start:s.end], false)
			}
			if packageIn.Match(source[f.start():f.end()]) { // what is after it is read as another package's, and what is before it may call that
				b.from = 0
			}
			for _, m := range refIn.FindAll(code(source), -1) { // it may write through a reference
				b.add(m, false)
			}
		} else {
			b.take(source, f.block)
			if m := packageIn.FindIndex(source[f.block.start:f.block.end]); m != nil {
				b.from = min(b.from, f.block.start+m[0])
			}
		}
	}
	return b
}

// take adds what the text of source in s names, imports and switches.
func (b *blanked) take(source []byte, s byteSpan) {
	text := source[s.start:s.end]
	uses := useIn.FindAllSubmatch(text, -1)
	b.add(text, len(uses) > 0)
	for _, m := range madeIn.FindAll(text, -1) {
		for _, n := range namesIn(m) {
			b.made[string(n[2])] = true
		}
	}
	for _, u := range uses {
		if len(u[1]) > 0 {
			b.unread = append(b.unread, load.Unread{Module: string(u[1]), Pos: s.end, Package: "main", Anywhere: true,
				Hints: hintsOnly.Match(u[1]), Reason: reasonBlanked})
		}
	}
	if beginIn.Match(text) || slices.ContainsFunc(uses, func(u [][]byte) bool { return len(u[1]) == 0 }) {
		b.unread = append(b.unread, load.Unread{Module: "BEGIN", Pos: s.end, Package: "main", Anywhere: true, Reason: reasonBlanked})
		b.imports = min(b.imports, s.start)
	}
	if len(uses) > 0 {
		b.imports = min(b.imports, s.start)
		for _, m := range signedIn.FindAll(source, -1) { // it may turn signatures on
			b.add(m, false)
		}
	}
	if quietIn.Match(text) {
		b.from = min(b.from, s.start)
	}
	if evalIn.Match(code(text)) {
		b.add(source, false)
	}
}

// code is text without its comments and its strings on one line.
func code(text []byte) []byte { return notCode.ReplaceAll(text, []byte(" ")) }

// bare is a name without its sigil and package.
func bare(name string) string { return name[strings.LastIndexAny(name, sigils+":'")+1:] }

// namesIn are the names in text, each with what stands before it: in a string only the variables, unless it may spell the
// name of a sub or a package. shortcut: a string that does not interpolate counts too, as a broken text may have lost the
// quote that says which it is.
func namesIn(text []byte) [][][]byte {
	if !spells.Match(text) {
		text = quoteIn.ReplaceAllFunc(text, func(q []byte) []byte {
			var out []byte
			for _, m := range wordIn.FindAllSubmatch(q, -1) {
				if len(m[1]) > 0 {
					out = append(append(out, m[0]...), ' ')
				}
			}
			return out
		})
	}
	return slices.DeleteFunc(wordIn.FindAllSubmatch(text, -1), func(m [][]byte) bool { // a number is none, but $1 is
		return len(m[1]) == 0 && m[2][0] >= '0' && m[2][0] <= '9'
	})
}

// add adds the names in text, a keyword only where it is written as a name, or with keywords.
func (b *blanked) add(text []byte, keywords bool) {
	for _, m := range namesIn(text) {
		if name := string(m[2]); keywords || len(m[1]) > 0 || !lexer.IsKeyword(name) {
			b.names[name] = true
		}
	}
}

// caused is whether a repair made before fix, which mends r's refusal of text, may be why text is refused: a bracket or a
// statement had its other part blanked, or what is refused is what that repair left. A bracket without its other part
// always counts as caused, since any repair before it may have taken that.
func (b *blanked) caused(source, text []byte, r *infer.NodeRefusal, before []repair, fix repair) bool {
	at := r.Byte
	if slices.ContainsFunc(r.Undeclared, func(name string) bool { return b.imports < at || b.holds(name) }) {
		return true
	}
	for _, word := range goesOn {
		if bytes.HasPrefix(text[at:], []byte(word)) {
			return true
		}
	}
	return fix.kind != blankStatement || slices.ContainsFunc(before, func(g repair) bool {
		if g.open != 0 || g.start() >= fix.start() && g.start() <= fix.end() {
			return true
		}
		if g.kind != blankStatement || g.start() > at {
			return false
		}
		if g.end() >= lineStart(text, at) {
			return true
		}
		if g.start() > fix.start() {
			return false
		}
		left := bytes.TrimSpace(source[g.start():g.end()])
		return len(bytes.Trim(text[g.start():fix.start()], "; }\t\r\n")) == 0 &&
			(at == fix.start() || !bytes.HasSuffix(left, []byte(";")) && !bytes.HasSuffix(left, []byte("}")))
	})
}

// holds is whether text has one of b's names.
func (b *blanked) holds(text string) bool {
	return slices.ContainsFunc(namesIn([]byte(text)), func(m [][]byte) bool { return b.names[string(m[2])] })
}

// without is res less what it says of names that b holds or an import in b may bring.
func (b *blanked) without(res *infer.NodeFileAnalysis) *infer.NodeFileAnalysis {
	out, nodes, loaded := *res, *res.NodeAnalysis, *res.Loaded
	nodes.Undeclared = slices.DeleteFunc(slices.Clone(nodes.Undeclared), func(u infer.Undeclared) bool {
		return b.holds(u.Name) || slices.ContainsFunc(u.From, func(g load.Unread) bool { return g.Reason == reasonBlanked })
	})
	loaded.Unread = slices.DeleteFunc(slices.Clone(loaded.Unread), func(u load.Unread) bool {
		return u.Reason == reasonBlanked || u.Supplied && (b.holds(u.Name) ||
			slices.ContainsFunc(b.unread, func(g load.Unread) bool { return g.Module == u.Module && g.Pos <= u.Pos }))
	})
	out.NodeAnalysis, out.Loaded = &nodes, &loaded
	return &out
}

// trusted is diags, of source repaired, less those that involve a name b holds or something else the blanked text may
// have changed.
func (b *blanked) trusted(source []byte, diags []infer.Diagnostic) []infer.Diagnostic {
	var out []infer.Diagnostic
	for _, d := range diags {
		at := int(d.StartByte)
		if at >= b.from {
			continue
		}
		switch d.Code {
		case CodeMissingModule:
			if at > b.imports {
				continue // it may have changed @INC
			}
		case CodeUnreadImport, CodeSyntax:
		default:
			if b.holds(string(source[at:min(int(d.EndByte), len(source))])) {
				continue
			}
		}
		if d.Unread.Reason == reasonBlanked {
			why := d.Unread.Module + ", whose `use` has a syntax error"
			if d.Unread.Module == "BEGIN" {
				why = "what is imported in the lines that were not checked"
			}
			d.Message, d.Kept = strings.Replace(d.Message, d.Unread.Cause(), why, 1), ""
			d.Unread = load.Unread{}
		}
		out = append(out, d)
	}
	return out
}

// unchecked ends the message of the first syntax error: which lines of source were not read, or how a bracket was.
func (rec *recovered) unchecked(source []byte) string {
	from := rec.out.from
	if from == 0 {
		return uncheckedRest
	}
	last, after := math.MaxInt, "" // the last line of which anything is reported
	if from < len(source) && len(bytes.TrimSpace(source[nextLine(source, from-1):])) > 0 {
		last = 1 + bytes.Count(source[:from-1], []byte("\n"))
		after = fmt.Sprintf("nothing else after line %d was", last)
	}
	var lines [][2]int
	part := false
	for _, f := range rec.repairs {
		if f.kind != blankStatement {
			continue
		}
		for _, s := range f.blanked {
			end := s.start + len(bytes.TrimRight(source[s.start:s.end], " \t\r\n"))
			first := 1 + bytes.Count(source[:s.start], []byte("\n"))
			if first > last {
				continue
			}
			lines = append(lines, [2]int{first, min(last, 1+bytes.Count(source[:end], []byte("\n")))})
			part = part || len(bytes.TrimSpace(source[lineStart(source, s.start):s.start])) > 0 || len(bytes.TrimSpace(source[end:nextLine(source, end)])) > 0
		}
	}
	if len(lines) == 0 && after != "" {
		return "; " + after + " checked"
	}
	if len(lines) == 0 {
		if f := rec.repairs[0]; f.kind == writeCloser {
			return fmt.Sprintf("; the rest was checked as if a `}` stood at the end of line %d", f.line)
		}
		return "; the rest was checked as if this `}` were not here"
	}
	slices.SortFunc(lines, func(a, b [2]int) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) })
	joined := lines[:1]
	for _, l := range lines[1:] {
		if last := &joined[len(joined)-1]; l[0] <= last[1]+1 {
			last[1] = max(last[1], l[1])
		} else {
			joined = append(joined, l)
		}
	}
	var said []string
	for _, l := range joined {
		if l[0] == l[1] {
			said = append(said, fmt.Sprint(l[0]))
		} else {
			said = append(said, fmt.Sprintf("%d to %d", l[0], l[1]))
		}
	}
	text, verb := "line ", " was not checked"
	if len(said) > 1 || joined[0][0] != joined[0][1] {
		text, verb = "lines ", " were not checked"
	}
	if part {
		text = "part of " + text
		verb = " was not checked"
	}
	if n := len(said); n > 1 {
		said = []string{strings.Join(said[:n-1], ", ") + " and " + said[n-1]}
	}
	if after != "" {
		after = ", and " + after
	}
	return "; " + text + said[0] + verb + after
}
