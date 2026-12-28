// ABOUTME: Recovery from syntax errors: the broken statement is blanked in memory and the file is read again.
// ABOUTME: Every other byte keeps its place, and nothing is reported that rests on what the blanked text says.

package psc

import (
	"bytes"
	"cmp"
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

// The limits of one recovery: the repairs tried, and the time after which psc check begins no further one.
const (
	maxRepairs = 12
	checkLimit = 10 * time.Second
)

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
}

func (f repair) start() int { return f.blanked[0].start }
func (f repair) end() int   { return f.blanked[0].end }

// recovered is a file with a syntax error as it is read once repaired: its analysis and what check reports of that,
// less what rests on the blanked text, and a note for each later syntax error.
type recovered struct {
	analysis *infer.NodeFileAnalysis
	diags    []infer.Diagnostic
	repairs  []repair
}

// recover repairs source, which the chart refuses as r says, until it can be read. It is nil where maxRepairs do not do
// it or deadline has passed.
func (c *chartChecker) recover(path string, source []byte, r *infer.NodeRefusal, deadline time.Time) *recovered {
	rec := &recovered{}
	var later []infer.Diagnostic
	text, wide, tried := source, false, map[int]bool{}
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
		if c.time().After(deadline) {
			return nil
		}
		out, fix, ok := mend(text, r, wide, tried)
		if !ok || bytes.Equal(out, text) {
			return nil
		}
		repairs := append(slices.Clip(rec.repairs), fix)
		b := blankedText(source, repairs)
		again := after
		if !wide || !bytes.Equal(out, narrow) {
			res, refused, diags, err := c.read(path, out, b)
			if err != nil {
				return nil
			}
			if refused == nil {
				return &recovered{res, slices.Concat(b.trusted(source, diags), later, note(b, fix)), repairs}
			}
			again = refused
		}
		toks := codeTokens(again)
		at := tokenAt(toks, again.Byte)
		frames, _ := openFrames(out, toks, at)
		stray := at < len(toks) && string(out[toks[at].Start:toks[at].End]) == "}" && len(frames) == 1
		switch {
		case fix.kind == writeCloser && stray:
			continue // the block has a `}` of its own, and another one lacks it
		case fix.kind == blankStatement && !wide && !past(toks, at, innerBlock(frames).stmt, again, r, fix):
			wide, narrow, after = true, out, again
			continue
		}
		later = append(later, note(b, fix)...)
		text, r, wide, rec.repairs = out, again, false, repairs
		delete(tried, len(source)) // another block may lack its `}` at the end too
	}
	return nil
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

// openFrames are the brackets open before toks[at], outermost first, after the file, and each block that opens before it.
func openFrames(src []byte, toks []lexer.Token, at int) (frames, blocks []openFrame) {
	text := func(i int) string {
		if i >= len(toks) {
			return ""
		}
		return string(src[toks[i].Start:toks[i].End])
	}
	frames = []openFrame{{open: -1, block: true, stmt: -1, in: -1}}
	for i, t := range toks[:at] {
		top := &frames[len(frames)-1]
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
		case t.Kind == lexer.Operator && (s == "{" || s == "(" || s == "["):
			f := openFrame{open: i, block: s == "{" && t.OpensBlock, stmt: -1, in: innerBlock(frames).stmt}
			frames = append(frames, f)
			if f.block {
				blocks = append(blocks, f)
			}
		}
	}
	return frames, blocks
}

// goesOn is each word that goes on with a statement after its block, with the words that statement may start with.
var goesOn = map[string][]string{
	"else": {"if", "unless"}, "elsif": {"if", "unless"}, "continue": {"while", "until", "for", "foreach", "{"},
	"catch": {"try"}, "finally": {"try"},
}

// endsStatement is whether the `}` toks[i] of a block ends the statement that starts at toks[stmt]. One that needs a `;`
// is taken to end too where the next line starts another: the `;` is then what is missing.
func endsStatement(src []byte, toks []lexer.Token, text func(int) string, stmt, i int) bool {
	if text(stmt+1) == ":" { // a label
		stmt += 2
	}
	next := text(i + 1)
	if _, block := blockWords[text(stmt)]; block || text(stmt) == "{" {
		return !slices.Contains(goesOn[next], text(stmt))
	}
	return i+1 < len(toks) && bytes.IndexByte(src[toks[i].End:toks[i+1].Start], '\n') >= 0 &&
		!slices.Contains([]string{"while", "until", "if", "unless", "for", "foreach", ")", ",", "=>", ";", "->", "}", "]", "(", "or", "and", "||", "&&", "//", ".", "?", ":"}, next)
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
// deeper than it, or, with wide, to its `;` or the `}` around it. tried are the `{` a `}` was written for
// before, and the end of the text where one was written there.
func mend(src []byte, r *infer.NodeRefusal, wide bool, tried map[int]bool) (text []byte, fix repair, ok bool) {
	toks := codeTokens(r)
	if len(toks) == 0 {
		return nil, fix, false
	}
	at := tokenAt(toks, r.Byte)
	frames, _ := openFrames(src, toks, at)
	if at == len(toks) && len(frames) > 1 && frames[len(frames)-1].block {
		if text, fix, ok = closeBlock(src, r, toks, frames, tried); ok {
			return text, fix, true
		}
	}
	if at < len(toks) && len(frames) == 1 && string(src[toks[at].Start:toks[at].End]) == "}" {
		fix = repair{kind: blankCloser, blanked: []byteSpan{{toks[at].Start, toks[at].End}}, block: byteSpan{blockStart(src, toks[at].Start), toks[at].Start}}
		fix.doubted = []byteSpan{fix.block}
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
	end := statementEnd(src, toks, first, r.Byte)
	if !wide {
		end = min(end, shallower(src, toks, from, r.Byte))
	}
	if end <= from {
		return nil, fix, false
	}
	for i := first; i < len(toks); i++ {
		s := string(src[toks[i].Start:toks[i].End])
		if toks[i].Start >= end {
			if toks[i].Kind == lexer.FormatBody && toks[i-1].Start < end {
				end = toks[i].End
				continue
			}
			// the `}` of a block whose `{` is blanked
			if s == "}" && fix.open > 0 && column(src, toks[i].Start) == column(src, from) && lineStart(src, toks[i].Start) >= lineStart(src, end) {
				end = toks[i].End
				fix.open--
				continue
			}
			break
		}
		switch s {
		case "{":
			fix.open++
		case "}":
			fix.open--
		}
	}
	fix.blanked = append([]byteSpan{{from, end}}, hereBodies(src, from, end)...)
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
// deeper that does not go on with it, less the blank lines and the comments before that. at is where it is refused.
func shallower(src []byte, toks []lexer.Token, from, at int) int {
	depth, end := column(src, from), from
	for p := from; p < len(src); {
		next := nextLine(src, p)
		if bodies := hereBodies(src, p, next); len(bodies) > 0 {
			next = bodies[len(bodies)-1].end
		}
		q := p + len(src[p:next]) - len(bytes.TrimLeft(src[p:next], " \t\r\n"))
		if p > from && q < next && src[q] != '#' && column(src, q) <= depth &&
			!(src[q] == ')' || src[q] == ']' || src[q] == '{' || src[q] == '}' && column(src, q) == depth && at > q && bytes.Count(src[from:q], []byte("{")) > bytes.Count(src[from:q], []byte("}"))) {
			break
		}
		if q < next && src[q] != '#' {
			end = p + len(bytes.TrimRight(src[p:nextLine(src, p)], " \t\r\n"))
		}
		p = next
	}
	return end
}

// hereDoc is the start of a here-document.
var hereDoc = regexp.MustCompile(`<<(~?)(?:\s*"([^"\n]*)"|\s*'([^'\n]*)'|\\?([\pL_][\pL\pN_]*))`)

// hereBodies are the bodies, terminators included, of the here-documents that start in src from from to end, less what
// of them is in there. They are found in the text, since the tokens after a syntax error may be read wrongly.
func hereBodies(src []byte, from, end int) []byteSpan {
	var out []byteSpan
	line := 0 // where the next body starts
	for _, m := range hereDoc.FindAllSubmatchIndex(src[from:end], -1) {
		line = max(line, nextLine(src, from+m[0]))
		var word []byte
		for g := 4; g < 10; g += 2 {
			if m[g] >= 0 {
				word = src[from+m[g] : from+m[g+1]]
			}
		}
		for p := line; p < len(src); {
			next := nextLine(src, p)
			l := bytes.TrimRight(src[p:next], "\r\n")
			if m[3] > m[2] {
				l = bytes.TrimLeft(l, " \t")
			}
			if bytes.Equal(l, word) {
				if next > end {
					out = append(out, byteSpan{max(line, end), next})
				}
				line = next
				break
			}
			p = next
		}
	}
	return out
}

// exits are the words by which a statement leaves the code around it: once one is blanked, that code seems to go on.
var exits = regexp.MustCompile(`\b(?:return|die|croak|confess|exit|exec|last|next|redo|goto)\b`)

// around is what is around a statement blanked at byte from whose names it may bear on: what is written before each `{`
// that is open there, unless that starts a condition or a loop, and where the statement leaves the code around it, all of
// the sub, or else of the outermost block, before it.
func around(src []byte, toks []lexer.Token, frames []openFrame, from int, leaves bool) []byteSpan {
	var out []byteSpan
	outer := from
	for _, f := range frames[1:] {
		if !f.block || f.in < 0 {
			continue
		}
		start, open := toks[f.in].Start, toks[f.open].Start
		word := string(src[start:toks[f.in].End])
		if _, block := blockWords[word]; !block || word == "sub" || word == "method" {
			out = append(out, byteSpan{start, open})
			outer = start
		}
		outer = min(outer, start)
	}
	if leaves {
		out = append(out, byteSpan{outer, from})
	}
	return out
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
// says one is missing: before the first line indented no deeper than the line of its `{` that does not close it. Where no
// line says so, it is where the code ends.
func closeBlock(src []byte, r *infer.NodeRefusal, toks []lexer.Token, frames []openFrame, tried map[int]bool) ([]byte, repair, bool) {
	var lines []int // the token each line of code starts with
	for i, t := range toks {
		if i == 0 || lineStart(src, t.Start) >= toks[i-1].End {
			lines = append(lines, i)
		}
	}
	_, blocks := openFrames(src, toks, len(toks))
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
	for _, f := range blocks {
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
			} else if d <= stmt {
				tried[toks[f.open].Start] = true
				if out, fix, ok := write(f, lines[k]); ok {
					return out, fix, true
				}
				break
			}
		}
	}
	if tried[len(src)] {
		return nil, repair{}, false
	}
	tried[len(src)] = true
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

// blanked is what the text that repairs took out of a file says, for want of which nothing is to be reported.
type blanked struct {
	names   map[string]bool // each variable, sub and package it names, without sigil or package
	inner   map[string]bool // each variable declared in a block whose `}` was written
	unread  []load.Unread   // each import it makes, whose Reason is reasonBlanked
	imports int             // where the first import or BEGIN block it holds starts, math.MaxInt for none
	pkg     int             // where the first package it declares starts, likewise
	quiet   int             // where the first `no warnings` it holds starts, likewise
}

// reasonBlanked is the Reason of an import in the blanked text.
const reasonBlanked = "it stands in a statement with a syntax error"

var (
	// wordIn is a name with what stands before it, by which one spelled like a keyword is told from the keyword.
	wordIn = regexp.MustCompile(`([$@%&*]\{?|\b(?:sub|method)\s+)?([\pL\pN\pM_]+)`)
	// useIn is a use or no statement, beginIn what else may import or change @INC, packageIn a package statement.
	useIn     = regexp.MustCompile(`(?m)(?:^|[;{}])[ \t]*(?:use|no)\s+(v?[0-9][0-9._]*|[A-Za-z_][\w:]*)`)
	beginIn   = regexp.MustCompile(`\b(?:BEGIN|require)\b|@INC\b`)
	packageIn = regexp.MustCompile(`(?m)(?:^|[;{}])[ \t]*(?:package|class)\s+[A-Za-z_]`)
	quietIn   = regexp.MustCompile(`\bno\s+warnings\b`)
	shiftIn   = regexp.MustCompile(`\b(?:shift|pop)\b`)
	declareIn = regexp.MustCompile(`\b(?:(?:sub|method)\s+|our\s*\(?\s*[$@%])([\pL\pN\pM_:]+)`)
	myIn      = regexp.MustCompile(`\b(?:my|our|state)\s*(?:\([^)]*\)|[$@%][\pL\pN\pM_]+)`)
	// hintsOnly are the modules whose import only changes how the file is read.
	hintsOnly = regexp.MustCompile(`^(?:v?[0-9].*|strict|warnings|feature|experimental|utf8|integer|bytes|locale|re)$`)
)

// blankedText is what repairs took out of source.
func blankedText(source []byte, repairs []repair) *blanked {
	b := &blanked{names: map[string]bool{}, inner: map[string]bool{}, imports: math.MaxInt, pkg: math.MaxInt, quiet: math.MaxInt}
	for i, f := range repairs {
		if f.kind == blankCloser { // what a `{` blanked before it opened ran on to here
			for _, g := range repairs[:i] {
				if g.open > 0 && g.end() < f.start() {
					b.add(source[g.start():f.start()], false)
				}
			}
		}
		for _, s := range f.doubted {
			b.add(source[s.start:s.end], false)
		}
		if f.kind == writeCloser {
			for _, m := range myIn.FindAll(source[f.block.start:f.block.end], -1) {
				for _, name := range wordIn.FindAllSubmatch(m, -1) {
					b.inner[string(name[2])] = true
				}
			}
		}
		if f.kind != blankStatement {
			continue
		}
		for _, s := range f.blanked {
			text := source[s.start:s.end]
			uses := useIn.FindAllSubmatch(text, -1)
			b.add(text, len(uses) > 0)
			for _, u := range uses {
				b.unread = append(b.unread, load.Unread{Module: string(u[1]), Pos: s.end, Package: "main", Anywhere: true,
					Hints: hintsOnly.Match(u[1]), Reason: reasonBlanked})
			}
			begins := beginIn.Match(text)
			if begins {
				b.unread = append(b.unread, load.Unread{Module: "BEGIN", Pos: s.end, Package: "main", Anywhere: true, Reason: reasonBlanked})
			}
			if begins || len(uses) > 0 {
				b.imports = min(b.imports, s.start)
			}
			if quietIn.Match(text) {
				b.quiet = min(b.quiet, s.start)
			}
			if shiftIn.Match(text) {
				b.names["_"] = true
			}
			if packageIn.Match(text) { // what is after it is read as another package's
				b.pkg = min(b.pkg, s.start)
				for _, m := range declareIn.FindAllSubmatch(source, -1) {
					b.names[bare(string(m[1]))] = true
				}
			}
		}
	}
	return b
}

// bare is a name without its sigil and package.
func bare(name string) string { return name[strings.LastIndexAny(name, sigils+":'")+1:] }

// add adds the names in text, a keyword only where it is written as a name, or with keywords.
func (b *blanked) add(text []byte, keywords bool) {
	for _, m := range wordIn.FindAllSubmatch(text, -1) {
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
	for word := range goesOn {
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
	return slices.ContainsFunc(wordIn.FindAllStringSubmatch(text, -1), func(m []string) bool { return b.names[m[2]] })
}

// without is res less what it says of names that b holds or an import in b may bring.
func (b *blanked) without(res *infer.NodeFileAnalysis) *infer.NodeFileAnalysis {
	out, nodes, loaded := *res, *res.NodeAnalysis, *res.Loaded
	nodes.Undeclared = slices.DeleteFunc(slices.Clone(nodes.Undeclared), func(u infer.Undeclared) bool {
		return b.holds(u.Name) || b.inner[bare(u.Name)] || u.Byte > b.pkg || slices.ContainsFunc(u.From, func(g load.Unread) bool { return g.Reason == reasonBlanked })
	})
	loaded.Unread = slices.DeleteFunc(slices.Clone(loaded.Unread), func(u load.Unread) bool {
		return u.Reason == reasonBlanked || u.Supplied && (u.Pos > b.pkg || b.holds(u.Name) ||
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
		switch d.Code {
		case CodeMissingModule:
			if at > b.imports {
				continue // it may have changed @INC
			}
		case CodeUnreadImport:
		default:
			if b.holds(string(source[at:min(int(d.EndByte), len(source))])) || at > b.quiet {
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
	var lines [][2]int
	part := false
	for _, f := range rec.repairs {
		if f.kind != blankStatement {
			continue
		}
		for _, s := range f.blanked {
			end := s.start + len(bytes.TrimRight(source[s.start:s.end], " \t\r\n"))
			lines = append(lines, [2]int{1 + bytes.Count(source[:s.start], []byte("\n")), 1 + bytes.Count(source[:end], []byte("\n"))})
			part = part || len(bytes.TrimSpace(source[lineStart(source, s.start):s.start])) > 0 || len(bytes.TrimSpace(source[end:nextLine(source, end)])) > 0
		}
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
	return "; " + text + said[0] + verb
}
