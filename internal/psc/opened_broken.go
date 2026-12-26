// ABOUTME: The part before the syntax error of a file no version of which can be read, for the editor.
// ABOUTME: It is cut after a whole statement and its open blocks are closed, so that every position before the cut stays.

package psc

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/types"
)

// blockWords start a statement that a block ends. One that is false cannot be closed inside its block: a `try` needs a
// `catch` too.
var blockWords = map[string]bool{
	"if": true, "unless": true, "elsif": true, "else": true, "while": true, "until": true, "for": true, "foreach": true,
	"continue": true, "sub": true, "method": true, "package": true, "class": true, "given": true, "when": true,
	"default": true, "catch": true, "finally": true, "defer": true, "BEGIN": true, "UNITCHECK": true, "CHECK": true,
	"INIT": true, "END": true, "ADJUST": true, "try": false,
}

var loopWords = []string{"while", "until", "for", "foreach", "continue"}

// bracket is an open bracket, or the file around them all.
type bracket struct {
	closer string
	body   bool // it holds statements, and closing it after any of them can be read
	whole  bool // its end is a statement's
	stuck  bool // nothing in it can be cut at
	try    bool
	loop   bool // it may run again
	// last is where the statement before the current one starts, if a block ended that.
	last int
	// first is the word its current statement starts with, at byte at, and sub whether that has a `sub` whose block is
	// not open yet.
	first string
	at    int
	sub   bool
}

// partBefore is the text to read of src, which r refuses: src to the byte cut, and what closes the blocks open there.
// loop is where the outermost loop open there starts, cut where none is. ok is false where there is none.
func partBefore(r *infer.NodeRefusal, src []byte) (text []byte, cut, loop int, ok bool) {
	if r.Loaded.File == nil || r.Loaded.File.Stream == nil || r.Loaded.File.Pos != nil {
		return nil, 0, 0, false
	}
	open := []bracket{{body: true}}
	closers := ""
	mark := func(end int) {
		if open[len(open)-1].stuck {
			return
		}
		cut, loop, closers = end, end, ""
		for i, b := range open {
			closers = b.closer + closers
			if b.loop {
				loop = min(loop, open[i-1].at)
			}
		}
	}
	prev := ""
	for _, tok := range r.Loaded.File.Stream.Tokens {
		t := r.Loaded.File.Stream.Raw[tok.Index]
		if t.Start >= r.Byte {
			break
		}
		in, word := &open[len(open)-1], string(src[t.Start:t.End])
		starts := in.first == ""
		if starts {
			in.first, in.at = word, t.Start
			if word == "continue" { // a turn goes from the loop's own block to this one, and back
				in.at = in.last
			}
		}
		closable, block := blockWords[in.first]
		switch {
		case t.Kind == lexer.CloseBracket:
			if len(open) == 1 {
				return nil, 0, 0, false
			}
			was := *in
			open = open[:len(open)-1]
			if was.whole {
				in = &open[len(open)-1]
				in.first, in.sub, in.last = "", false, in.at
				if !was.try {
					mark(t.End)
				}
			}
		case word == ";" && in.body:
			in.first, in.sub = "", false
			mark(t.End)
		case t.Kind == lexer.Operator && word == "{" && t.OpensBlock:
			b := bracket{closer: "}", whole: in.body && (starts || block && (in.first != "sub" || prev != "sub"))}
			b.body = b.whole && (starts || closable) || in.sub || prev == "do" || prev == "eval"
			b.loop = b.whole && slices.Contains(loopWords, in.first) || prev == "do" // a `while` may follow the `do`
			b.try, b.stuck = b.whole && in.first == "try", in.stuck || !b.body
			in.sub = false
			open = append(open, b)
			if b.body {
				mark(t.End)
			}
		case t.Kind == lexer.Operator && len(word) == 1 && strings.Contains("([{", word):
			open = append(open, bracket{closer: map[string]string{"(": ")", "[": "]", "{": "}"}[word], stuck: in.stuck || in.body && block})
		case strings.HasSuffix(word, ":") && (starts || prev == in.first && word == ":"): // a label
			in.first = ""
		case word == "sub" || word == "method":
			in.sub = true
			if prev == in.first && (prev == "my" || prev == "our" || prev == "state") {
				in.first = word
			}
		}
		prev = word
	}
	if cut == 0 {
		return nil, 0, 0, false
	}
	return slices.Concat(src[:cut], []byte(closers), []byte(";")), cut, loop, true
}

// part is the document of the part of source before the byte r refuses it at, nil where that cannot be read either.
func (c *chartChecker) part(path string, source []byte, r *infer.NodeRefusal) *document {
	text, cut, loop, ok := partBefore(r, source)
	if !ok {
		return nil
	}
	res, err := c.analyze(path, text)
	if err != nil {
		return nil
	}
	return &document{analysis: res, cut: cut, loop: loop, rest: source[cut:]}
}

// letters are what a name is of: \w and \b know those of ASCII only.
const letters = `\pL\pM\pN_`

// names is whether what d's analysis did not read has the bare name of w, a word of d.of, after what before matches.
func (d *document) names(before string, w byteSpan) bool {
	name := strings.TrimRight(string(d.of[w.start:w.end]), ":'") // wordAt takes the colon of `? $x: $y`
	name = name[strings.LastIndexAny(name, sigils+":'")+1:]
	return name != "" && regexp.MustCompile(before+regexp.QuoteMeta(name)+`(?:[^`+letters+`]|$)`).Match(d.rest)
}

// isSub is whether the word w of d.of names a sub: it has no sigil, or `&`.
func (d *document) isSub(w byteSpan) bool {
	at := w.end - len(bytes.TrimLeft(d.of[w.start:w.end], sigils))
	return at == w.start || d.of[at-1] == '&'
}

// unsure is whether what d's analysis did not read may give the word w, of type t, another type: the turn before of a
// loop still open, a sub that sets what is undef here, or another sub of that name.
func (d *document) unsure(w byteSpan, t types.Type) bool {
	switch {
	case d.rest == nil:
		return false
	case w.start == w.end:
		return w.start >= d.loop
	case d.isSub(w):
		return d.names(`(?:\b(?:sub|method)\s+|\*)(?:[`+letters+`:']*[:'])?`, w)
	}
	// any scalar at all stays that
	return t&types.Scalar != types.Scalar && (w.start >= d.loop || t&types.Undef != 0) && d.names(`(?:^|[^`+letters+`])`, w)
}
