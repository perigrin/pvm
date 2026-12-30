// ABOUTME: Tests for textDocument/formatting: the edits, the files left alone, and what stops a request.
// ABOUTME: They read the server's messages from a pipe, since a file is formatted beside the other requests.

package psc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// formatClient is an editor: it sends h requests, and reads what the server writes.
type formatClient struct {
	t      *testing.T
	h      *handler
	out    chan *jsonRPCMessage
	in     *transport
	logged []string // the window/logMessage read so far
}

func newFormatClient(t *testing.T) *formatClient {
	r, w := io.Pipe()
	server := NewLSPServer()
	server.parseDelay, server.diagDelay = 0, 0
	h := newHandler(server, newTransport(nil, w))
	c := &formatClient{t: t, h: h, out: make(chan *jsonRPCMessage, 8), in: newTransport(r, nil)}
	go func() {
		for msg := range c.out {
			_ = h.handle(msg)
		}
	}()
	t.Cleanup(func() {
		close(c.out)
		_ = r.Close() // so that no owner waits to write
		server.Shutdown()
	})
	c.send(1, "initialize", struct{}{})
	var result lspInitializeResult
	require.NoError(t, json.Unmarshal(c.answer(1).Result, &result))
	assert.True(t, result.Capabilities.DocumentFormattingProvider)
	return c
}

// send hands the server a request, or a notification where id is 0. It does not wait for it.
func (c *formatClient) send(id int, method string, params any) {
	msg := &jsonRPCMessage{JSONRPC: "2.0", Method: method, Params: mustMarshal(params)}
	if id != 0 {
		raw := mustMarshal(id)
		msg.ID = &raw
	}
	c.out <- msg
}

// answer reads up to the response to request id.
func (c *formatClient) answer(id int) *jsonRPCMessage {
	for {
		msg, err := c.in.readMessage()
		require.NoError(c.t, err)
		if msg.Method == "window/logMessage" {
			var p lspLogMessageParams
			require.NoError(c.t, json.Unmarshal(msg.Params, &p))
			c.logged = append(c.logged, p.Message)
		}
		if msg.ID != nil && string(*msg.ID) == string(mustMarshal(id)) {
			return msg
		}
	}
}

// until reads up to the next notification of method.
func (c *formatClient) until(method string) {
	for {
		msg, err := c.in.readMessage()
		require.NoError(c.t, err)
		if msg.Method == method {
			return
		}
	}
}

func (c *formatClient) open(uri, text string) {
	c.send(0, "textDocument/didOpen", lspDidOpenParams{lspTextDocumentItem{URI: uri, Version: 1, Text: text}})
	c.until("textDocument/publishDiagnostics")
}

// format asks for uri to be formatted as an editor that indents by 8 does.
func (c *formatClient) format(id int, uri string) {
	c.send(id, "textDocument/formatting", json.RawMessage(`{"textDocument":{"uri":"`+uri+`"},"options":{"tabSize":8,"insertSpaces":false}}`))
}

// edits is the answer to request id, in which no edit may be.
func (c *formatClient) edits(id int) []lspTextEdit {
	msg := c.answer(id)
	require.Nil(c.t, msg.Error)
	var edits []lspTextEdit
	require.NoError(c.t, json.Unmarshal(msg.Result, &edits))
	return edits
}

// applied is text with edits made in it, as an editor makes them: each at its place in text as it was.
func applied(text string, edits []lspTextEdit) string {
	d, out, at := NewDocument([]byte(text)), "", uint32(0)
	for _, e := range edits {
		out += text[at:d.PositionToByte(e.Range.Start)] + e.NewText
		at = d.PositionToByte(e.Range.End)
	}
	return out + text[at:]
}

func at(line, from, to int, text string) lspTextEdit {
	return lspTextEdit{Range: lspRange{Start: lspPosition{line, from}, End: lspPosition{line, to}}, NewText: text}
}

func TestLSPFormatting(t *testing.T) {
	person := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", person)
	dir := t.TempDir()
	path := filepath.Join(dir, "lib", "a.pl")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	// The file is not what the editor holds.
	require.NoError(t, os.WriteFile(path, []byte("if ("), 0o644))
	uri := FileURI(path)

	t.Run("the least edits", func(t *testing.T) {
		for name, c := range map[string]struct {
			text string
			want []lspTextEdit
		}{
			"nothing to do":       {"go(1);\n", []lspTextEdit{}},
			"blanks":              {"go( 1 );\nmy $x=1;\n", []lspTextEdit{at(0, 3, 4, ""), at(0, 5, 6, ""), at(1, 5, 5, " "), at(1, 6, 6, " ")}},
			"UTF-16":              {"my $x = '\U0001F600ü'  . 1;\n", []lspTextEdit{at(0, 14, 15, "")}},
			"indentation":         {"{\n  go();\n}\n", []lspTextEdit{at(1, 2, 2, "  ")}},
			"\\r\\n":              {"{\r\n  go();  \r\n}\r\n", []lspTextEdit{at(1, 2, 2, "  "), at(1, 7, 9, "")}},
			"no last line end":    {"go( );", nil},
			"blank lines, \\r\\n": {"go();\r\n\r\n\r\n\r\ngo();\r\n", nil},
			"a line end added":    {"if ($x) { go();\r\ngo() }\r\n", nil},
		} {
			c0 := newFormatClient(t)
			c0.open(uri, c.text)
			c0.format(2, uri)
			got := c0.edits(2)
			if c.want != nil {
				assert.Equal(t, c.want, got, name)
			}
			checker, _ := newChartChecker(path, nil, c0.h.server.Options)
			want, err := checker.format(path, []byte(c.text), 0)
			require.NoError(t, err)
			assert.Equal(t, string(want), applied(c.text, got), name)
			assert.Empty(t, c0.logged)
		}
	})

	t.Run("line_length of the file's project, then of the person", func(t *testing.T) {
		const long = "open($handle) or die 'aaaaaaaaaa';\n"
		set := func(path, value string) {
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
			require.NoError(t, os.WriteFile(path, []byte("[psc.fmt]\nline_length = "+value+"\n"), 0o644))
		}
		mine, project := filepath.Join(person, "pvm", "pvm.toml"), filepath.Join(dir, ".pvm", "pvm.toml")
		defer func() { _, _ = os.Remove(mine), os.Remove(project) }()
		c := newFormatClient(t)
		c.open(uri, long)
		broken := []lspTextEdit{at(0, 13, 13, "\n   ")}
		set(mine, "20")
		c.format(2, uri)
		assert.Equal(t, broken, c.edits(2))
		set(project, "100")
		c.format(3, uri)
		assert.Empty(t, c.edits(3))
		set(project, "20")
		set(mine, "100")
		c.format(4, uri)
		assert.Equal(t, broken, c.edits(4))
		set(project, "0")
		c.format(5, uri)
		assert.Equal(t, "null", string(c.answer(5).Result))
		require.Len(t, c.logged, 1)
		assert.Contains(t, c.logged[0], "line_length")
	})

	t.Run("left alone, and only the log says so", func(t *testing.T) {
		for text, why := range map[string]string{
			"go( );\nif (\n":                   "syntax error",
			"use Unk; $y = unk / 2; $x / 3;\n": "a pattern",
			// The editor counts a line there, and Document none.
			"# a\rb\ngo( 3 );\n": `a \r that no \n follows`,
			"go( 3 );\r\r\n":     `a \r that no \n follows`,
		} {
			c := newFormatClient(t)
			c.open(uri, text)
			c.format(2, uri)
			msg := c.answer(2)
			assert.Nil(t, msg.Error, text)
			assert.Equal(t, "null", string(msg.Result), text)
			require.Len(t, c.logged, 1, text)
			assert.Contains(t, c.logged[0], why)
		}
		c := newFormatClient(t)
		c.format(2, uri)
		assert.Equal(t, "null", string(c.answer(2).Result), "it is not open")
	})

	t.Run("a text that is no file's", func(t *testing.T) {
		c := newFormatClient(t)
		c.open("untitled:Untitled-1", "go( );\n")
		c.format(2, "untitled:Untitled-1")
		assert.Equal(t, []lspTextEdit{at(0, 3, 4, "")}, c.edits(2))
	})

	t.Run("while it is read", func(t *testing.T) {
		c, _ := newChartChecker(path, nil, NewLSPServer().Options)
		stopped := errors.New("stopped")
		for asked := range 40 {
			n := 0
			c.stop = func() error {
				if n++; n > asked {
					return stopped
				}
				return nil
			}
			out, err := c.format(path, bytes.Repeat([]byte("go( );\n"), 2000), 0)
			require.Nil(t, out)
			assert.Equal(t, stopped, err)
		}
	})
}

// TestLSPFormattingStops: once the server has handled a message that ends a request to format, the request is answered,
// once, wherever it was. Else what follows on the wire could be edits of a text that is gone, or nothing.
func TestLSPFormattingStops(t *testing.T) {
	const uri = "file:///t.pl"
	doc := lspTextDocumentIdentifier{uri}
	for name, c := range map[string]struct {
		method string
		params any
		code   int
	}{
		"cancelled": {"$/cancelRequest", json.RawMessage(`{"id":2}`), codeRequestCancelled},
		"changed": {"textDocument/didChange", lspDidChangeParams{lspVersionedTextDocumentIdentifier{uri, 2},
			[]lspTextDocumentContentChangeEvent{{Text: "go(  );\n"}}}, codeContentModified},
		"closed":   {"textDocument/didClose", lspDidCloseParams{doc}, codeContentModified},
		"reopened": {"textDocument/didOpen", lspDidOpenParams{lspTextDocumentItem{URI: uri, Version: 1, Text: "go(  );\n"}}, codeContentModified},
		"shut":     {"shutdown", nil, codeRequestCancelled},
	} {
		for _, waits := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, waiting %v", name, waits), func(t *testing.T) {
				h, out := newTestHandler(t)
				defer h.server.Shutdown()
				h.initialized = true
				handle := func(id, method string, params any) string {
					msg := &jsonRPCMessage{JSONRPC: "2.0", Method: method, Params: mustMarshal(params)}
					if id != "" {
						raw := json.RawMessage(id)
						msg.ID = &raw
					}
					require.NoError(t, h.handle(msg))
					h.transport.mu.Lock()
					defer h.transport.mu.Unlock()
					return out.String()
				}
				openDoc(t, h, out, uri, strings.Repeat("go( 1 );\n", 2000))
				formatSlot <- struct{}{} // another file is being formatted
				handle("2", "textDocument/formatting", lspFormattingParams{doc})
				handle("3", "textDocument/formatting", lspFormattingParams{doc})
				if waits {
					defer func() { <-formatSlot }()
					assert.Contains(t, handle("4", "textDocument/documentSymbol", lspDocumentSymbolParams{doc}), `"id":4,`, "others are answered meanwhile")
				} else {
					<-formatSlot
					formatSlot <- struct{}{} // perhaps one is formatted, and its edits are being made
					<-formatSlot
				}
				id := ""
				if name == "shut" {
					id = "5"
				}
				wrote := handle(id, c.method, c.params)
				assert.Equal(t, 1, strings.Count(wrote, `"id":2,`))
				if name != "cancelled" {
					assert.Equal(t, 1, strings.Count(wrote, `"id":3,`))
				}
				if waits {
					assert.Contains(t, wrote, fmt.Sprintf(`"id":2,"error":{"code":%d,`, c.code))
				}
			})
		}
	}
}

// slowWriter takes a message's body only once exited is closed, or a while has gone by.
type slowWriter struct {
	began, exited chan struct{}
	whole         atomic.Bool
}

func (w *slowWriter) Write(p []byte) (int, error) {
	if bytes.HasPrefix(p, []byte("{")) {
		close(w.began)
		select {
		case <-w.exited:
		case <-time.After(50 * time.Millisecond):
		}
		w.whole.Store(true)
	}
	return len(p), nil
}

func TestLSPExitLeavesNoHalfMessage(t *testing.T) {
	w := &slowWriter{began: make(chan struct{}), exited: make(chan struct{})}
	h := newHandler(NewLSPServer(), newTransport(nil, w))
	h.exitFn = func(int) {
		assert.True(t, w.whole.Load())
		close(w.exited)
	}
	go h.transport.sendNotification("window/logMessage", nil)
	<-w.began
	require.NoError(t, h.handle(&jsonRPCMessage{Method: "exit"}))
	h.transport.sendNotification("window/logMessage", nil) // begins no other: it would close began again
}

// TestLSPEndsWhereNobodyReads: an editor that lives on and reads no more does not keep the server. The end of the input
// closes the output as exit does.
func TestLSPEndsWhereNobodyReads(t *testing.T) {
	r, w := io.Pipe()
	defer func() { _ = r.Close() }()
	h := newHandler(NewLSPServer(), newTransport(nil, w))
	go h.transport.sendNotification("window/logMessage", nil)
	_, err := r.Read(make([]byte, 1)) // the message is begun, and the rest of it stays
	require.NoError(t, err)
	exited := make(chan struct{})
	h.exitFn = func(int) { close(exited) }
	go func() { _ = h.handle(&jsonRPCMessage{Method: "exit"}) }()
	select {
	case <-exited:
	case <-time.After(20 * time.Second):
		t.Fatal("exit waits for the message to be read")
	}
}

func TestTextEditsOnOneLine(t *testing.T) {
	const n = 16000
	began := time.Now()
	edits := textEdits(NewDocument([]byte(strings.Repeat("f( 1 );", n))), []byte(strings.Repeat("f(1);", n)))
	assert.Less(t, time.Since(began), 2*time.Second, "it takes some milliseconds, unless each edit counts from the line's start")
	require.Len(t, edits, 2*n)
	assert.Equal(t, at(0, 7*(n-1)+4, 7*(n-1)+5, ""), edits[2*n-1])
}

func TestTextEdits(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	blanks := func() (s string) {
		for range r.Intn(6) {
			s += []string{" ", "\t", "\n", "\r\n", "\r", "\f"}[r.Intn(6)]
		}
		return s
	}
	for range 20000 {
		var a, b string
		for range r.Intn(4) {
			c := []string{"x", "\u00fc", "\U0001F600"}[r.Intn(3)]
			a, b = a+blanks()+c, b+blanks()+c
		}
		if r.Intn(2) == 0 {
			a, b = a+blanks(), b+blanks()
		}
		edits := textEdits(NewDocument([]byte(a)), []byte(b))
		require.Equal(t, b, applied(a, edits), "%q", a)
		for _, e := range edits {
			require.Empty(t, strings.Trim(e.NewText, " \t\r\n\f"), "%q to %q", a, b)
		}
	}
	// Other than in the blanks, which psc fmt never does.
	for _, c := range [][2]string{{"a \u00fc", "a  \u00f6;"}, {"a", "a b"}, {"a b", "a"}, {"", "a"}} {
		assert.Equal(t, c[1], applied(c[0], textEdits(NewDocument([]byte(c[0])), []byte(c[1]))))
	}
}
