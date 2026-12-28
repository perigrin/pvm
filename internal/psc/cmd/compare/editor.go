// ABOUTME: What an editor gets of a file from psc lsp: the hover and the definition at each place, the outline and the reports.
// ABOUTME: Of a long file the places are a choice by chance, always the same one.

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/url"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// mostPlaces is how many places of a file are asked of. psc walks the file for each, so all of a file of 500 KB take
// minutes.
// shortcut: of a longer file a difference at a few places can be missed; raise it once an answer costs no walk.
const mostPlaces = 10000

// shown is what an editor gets of a file.
type shown struct {
	// Hover is the type at each of placesOf, "" for none, and Definition the range of the declaration.
	Hover, Definition []string
	Outline           []string // each symbol, as sent
	Sent              []string // each report, as sent, and a line `published` before those of one message
}

// unsure is in place of an answer that a build does not give twice.
const unsure = "?"

// agree puts unsure where again, a second answer, is not s.
func (s *shown) agree(again shown) {
	for i := range s.Hover {
		if s.Hover[i] != again.Hover[i] {
			s.Hover[i] = unsure
		}
		if s.Definition[i] != again.Definition[i] {
			s.Definition[i] = unsure
		}
	}
	for _, l := range []struct {
		was *[]string
		now []string
	}{{&s.Outline, again.Outline}, {&s.Sent, again.Sent}} {
		if strings.Join(*l.was, "\n") != strings.Join(l.now, "\n") {
			*l.was = []string{unsure}
		}
	}
}

// plain is src as an editor can send it: a byte that is no UTF-8 is a `?`, so that every other keeps its place.
func plain(src []byte) string {
	var b strings.Builder
	for len(src) > 0 {
		r, n := utf8.DecodeRune(src)
		if r == utf8.RuneError && n == 1 {
			b.WriteByte('?')
		} else {
			b.Write(src[:n])
		}
		src = src[n:]
	}
	return b.String()
}

// place is a word of a text, a run of blanks, or one other character: its bytes, and the character of it that is asked
// of, line and column from 0, the column in UTF-16 units.
type place struct{ start, end, line, col int }

// placesOf is the places of text, or mostPlaces of them, and how many more it has. Which, and which character of each, is
// by chance, so that no pattern of the text can line up with it, but the same each time.
func placesOf(text string) (places []place, skipped int) {
	chance := rand.New(rand.NewPCG(1, 2))
	var all []place
	line, col, was, length := 0, 0, 0, 0
	for i, r := range text {
		n := utf8.RuneLen(r)
		is := 0
		switch {
		case r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			is = 1
		case unicode.IsSpace(r):
			is = 2
		}
		if is == 0 || is != was {
			all, length = append(all, place{start: i}), 0
		}
		p := &all[len(all)-1]
		p.end, was = i+n, is
		if length++; chance.IntN(length) == 0 {
			p.line, p.col = line, col
		}
		col++
		if r > 0xFFFF {
			col++
		}
		if r == '\n' {
			line, col = line+1, 0
		}
	}
	for i, p := range all {
		if chance.IntN(len(all)-i) < mostPlaces-len(places) {
			places = append(places, p)
		}
	}
	return places, len(all) - len(places)
}

// editor is a running psc lsp.
type editor struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
}

func startEditor(psc string, args []string) (*editor, error) {
	cmd := exec.Command(psc, append([]string{"lsp"}, args...)...)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	e := &editor{cmd, in, bufio.NewReader(out)}
	if err = writeMessage(in, map[string]any{"id": -1, "method": "initialize", "params": map[string]any{}}); err == nil {
		_, err = e.next()
	}
	return e, err
}

func (e *editor) close() {
	if e != nil {
		e.in.Close()
		_ = e.cmd.Process.Kill()
		_ = e.cmd.Wait()
	}
}

func writeMessage(w io.Writer, m map[string]any) error {
	m["jsonrpc"] = "2.0"
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}

// message is what a psc lsp sends: ID is nil on what it sends unasked.
type message struct {
	ID     *int
	Method string
	Params struct{ Diagnostics []json.RawMessage }
	Result json.RawMessage
	Error  *struct{ Message string }
}

// next is the next answer or publishDiagnostics.
func (e *editor) next() (message, error) {
	for {
		length := -1
		for {
			line, err := e.out.ReadString('\n')
			if err != nil {
				return message{}, fmt.Errorf("it ended: %w", err)
			}
			if line = strings.TrimSpace(line); line == "" {
				break
			}
			if v, ok := strings.CutPrefix(line, "Content-Length: "); ok {
				if length, err = strconv.Atoi(v); err != nil {
					return message{}, err
				}
			}
		}
		body := make([]byte, max(length, 0))
		if _, err := io.ReadFull(e.out, body); err != nil {
			return message{}, err
		}
		var m message
		if err := json.Unmarshal(body, &m); err != nil {
			return message{}, err
		}
		if m.Error != nil {
			return message{}, errors.New(m.Error.Message)
		}
		if m.ID != nil || m.Method == "textDocument/publishDiagnostics" {
			return m, nil
		}
	}
}

// ask is what e shows of text, the file at path, once it has read all it will: it publishes the reports of a file with
// a syntax error twice, of any other once.
func (e *editor) ask(path, text string, refused bool) (s shown, err error) {
	timer := time.AfterFunc(limit, func() { _ = e.cmd.Process.Kill() })
	defer timer.Stop()
	abs, err := filepath.Abs(path)
	if err != nil {
		return s, err
	}
	uri := (&url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}).String()
	doc := map[string]any{"uri": uri}
	published := func(m message) error {
		s.Sent = append(s.Sent, "published")
		for _, d := range m.Params.Diagnostics {
			var of struct{ Code, Message string }
			if err := json.Unmarshal(d, &of); err != nil {
				return err
			}
			if of.Code == "" { // it says so where psc check fails
				return fmt.Errorf("a report without a code: %s", of.Message)
			}
			s.Sent = append(s.Sent, string(d))
		}
		return nil
	}
	err = writeMessage(e.in, map[string]any{"method": "textDocument/didOpen", "params": map[string]any{
		"textDocument": map[string]any{"uri": uri, "languageId": "perl", "version": 1, "text": text}}})
	times := 1
	if refused {
		times = 2
	}
	for ; err == nil && times > 0; times-- {
		var m message
		if m, err = e.next(); err == nil {
			err = published(m)
		}
	}
	if err != nil {
		return s, err
	}

	places, _ := placesOf(text)
	sent := make(chan error, 1)
	go func() {
		w := bufio.NewWriter(e.in)
		err := writeMessage(w, map[string]any{"id": 2 * len(places), "method": "textDocument/documentSymbol", "params": map[string]any{"textDocument": doc}})
		for i, p := range places {
			at := map[string]any{"textDocument": doc, "position": map[string]int{"line": p.line, "character": p.col}}
			err = errors.Join(err, writeMessage(w, map[string]any{"id": 2 * i, "method": "textDocument/hover", "params": at}),
				writeMessage(w, map[string]any{"id": 2*i + 1, "method": "textDocument/definition", "params": at}))
			if err != nil {
				break
			}
		}
		sent <- errors.Join(err, writeMessage(w, map[string]any{"method": "textDocument/didClose", "params": map[string]any{"textDocument": doc}}), w.Flush())
	}()
	s.Hover, s.Definition = make([]string, len(places)), make([]string, len(places))
	for left := 2*len(places) + 1; ; {
		m, err := e.next()
		if err != nil {
			return s, err
		}
		if m.ID == nil {
			if left == 0 && len(m.Params.Diagnostics) == 0 { // of the didClose
				return s, <-sent
			}
			if err := published(m); err != nil {
				return s, err
			}
			continue
		}
		left--
		if err := s.answer(*m.ID, m.Result, uri); err != nil {
			return s, err
		}
	}
}

// answer takes in the answer to request id about the document at uri.
func (s *shown) answer(id int, result json.RawMessage, uri string) error {
	if string(result) == "null" || len(result) == 0 {
		return nil
	}
	switch i := id / 2; {
	case i == len(s.Hover):
		var symbols []json.RawMessage
		if err := json.Unmarshal(result, &symbols); err != nil {
			return err
		}
		for _, symbol := range symbols {
			s.Outline = append(s.Outline, string(symbol))
		}
	case id%2 == 0:
		var h struct{ Contents struct{ Value string } }
		if err := json.Unmarshal(result, &h); err != nil {
			return err
		}
		s.Hover[i] = strings.TrimSuffix(strings.TrimPrefix(h.Contents.Value, "**Type:** `"), "`")
	default:
		var l struct {
			URI   string
			Range struct{ Start, End struct{ Line, Character int } }
		}
		if err := json.Unmarshal(result, &l); err != nil {
			return err
		}
		r := l.Range
		s.Definition[i] = fmt.Sprintf("%d:%d-%d:%d", r.Start.Line+1, r.Start.Character+1, r.End.Line+1, r.End.Character+1)
		if l.URI != uri {
			s.Definition[i] += " of " + l.URI
		}
	}
	return nil
}

var column = regexp.MustCompile(`^(?:.*?:)?(\d+):\d+: `)

// inEditor is a report of psc check in the form editorsOwn gives one: without its column, which an editor counts otherwise.
func inEditor(report string) string { return column.ReplaceAllString(report, "$1: ") }

// editorsOwn is sent, what an editor was sent, less the reports in apart.
func editorsOwn(sent []string, apart map[string]bool) []string {
	var out []string
	for _, raw := range sent {
		var d struct {
			Range         struct{ Start struct{ Line int } }
			Severity      int
			Message, Code string
		}
		if json.Unmarshal([]byte(raw), &d) == nil {
			head, hint, _ := strings.Cut(d.Message, "\nhint: ")
			r := fmt.Sprintf("%d: %s: %s [%s]", d.Range.Start.Line+1, []string{"", "error", "warning", "info", ""}[min(max(d.Severity, 0), 4)], head, d.Code)
			if hint != "" {
				r += "\n  hint: " + hint
			}
			if apart[r] {
				continue
			}
		}
		out = append(out, raw)
	}
	return out
}
