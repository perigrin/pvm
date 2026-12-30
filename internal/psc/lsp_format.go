// ABOUTME: Formatting an open document for the editor, as psc fmt formats the file.
// ABOUTME: It runs beside the other requests, stops when it is no longer wanted, and answers with the least edits.

package psc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"unicode/utf8"

	"tamarou.com/pvm/internal/config"
)

// formatSlot lets one document at a time be formatted, outside parseSlots, so that no parse waits for one.
var formatSlot = make(chan struct{}, 1)

// formatting is a request to format the document at uri that is not answered yet. Whoever takes it out of the handler's
// formats answers it, holding formatsMu, so that it is answered once, and never after a message that ends it is handled.
type formatting struct {
	id   *json.RawMessage
	uri  string
	stop context.CancelFunc
}

// stopFormats stops the requests that which picks, and answers them with the error code and why.
func (h *handler) stopFormats(code int, why string, which func(f *formatting) bool) {
	h.formatsMu.Lock()
	defer h.formatsMu.Unlock()
	for id, f := range h.formats {
		if which(f) {
			delete(h.formats, id)
			f.stop()
			h.transport.sendError(f.id, code, why)
		}
	}
}

// textGone stops the requests to format the text the editor held at uri until now.
func (h *handler) textGone(uri string) {
	h.stopFormats(codeContentModified, "the text was changed while psc was formatting it", func(f *formatting) bool { return f.uri == uri })
}

// handleCancel handles $/cancelRequest. Only a request to format is ever answered later than the next message is read.
func (h *handler) handleCancel(msg *jsonRPCMessage) error {
	var params lspCancelParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		return nil
	}
	h.stopFormats(codeRequestCancelled, "cancelled", func(f *formatting) bool { return string(*f.id) == string(params.ID) })
	return nil
}

// handleFormatting handles textDocument/formatting requests. The answer is the edits that make the text the editor holds
// what psc fmt would make of it. Where psc leaves it alone the answer is null, and the log says why: an error would be
// shown at each save.
func (h *handler) handleFormatting(msg *jsonRPCMessage) error {
	if msg.ID == nil {
		return nil
	}
	var params lspFormattingParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		h.transport.sendError(msg.ID, codeInvalidParams, "invalid params: "+err.Error())
		return nil
	}
	uri := params.TextDocument.URI
	text := h.server.buffer(uri)
	if text == nil {
		h.transport.sendResponse(msg.ID, nil)
		return nil
	}
	ctx, stop := context.WithCancel(context.Background())
	f := &formatting{msg.ID, uri, stop}
	h.formatsMu.Lock()
	h.formats[string(*f.id)] = f
	h.formatsMu.Unlock()
	go func() {
		defer stop()
		var result any
		var note string
		if out, err := h.server.format(ctx, uri, text.Text); err == nil {
			result = textEdits(text, out)
		} else if ctx.Err() == nil {
			path, ok := uriPath(uri)
			if !ok {
				path = uri
			}
			note = "psc fmt: " + leftAlone(path, text.Text, err)
		}
		h.formatsMu.Lock()
		defer h.formatsMu.Unlock()
		if h.formats[string(*f.id)] != f {
			return // it is answered
		}
		delete(h.formats, string(*f.id))
		if note != "" {
			h.transport.sendNotification("window/logMessage", lspLogMessageParams{Type: lspSeverityInformation, Message: note})
		}
		h.transport.sendResponse(f.id, result)
	}()
	return nil
}

// buffer is the text of the document at uri as the editor holds it, or nil if uri is not open. It waits for no parse.
func (s *LSPServer) buffer(uri string) (text *Document) {
	if o := s.owner(uri); o != nil {
		o.call(func() { text = o.text })
	}
	return text
}

// format is text, that of the document at uri, as psc fmt formats it with the settings of the file's directory, or, for
// one that is no file's, of the directory psc runs in. It ends with ctx.
func (s *LSPServer) format(ctx context.Context, uri string, text []byte) (out []byte, err error) {
	if bytes.Count(text, []byte("\r")) != bytes.Count(text, []byte("\r\n")) {
		// shortcut: Document counts no line there, so edits would be misplaced; format it once Document does.
		return nil, errors.New(`it has a \r that no \n follows, a line end to the editor and none to psc`)
	}
	select {
	case formatSlot <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-formatSlot }()
	defer func() {
		if p := recover(); p != nil { // the server goes on
			out, err = nil, fmt.Errorf("psc: internal error: %v", p)
		}
	}()
	c, path, _ := s.checker(ctx, uri)
	long, err := config.FmtLineLength(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	return c.format(path, text[:len(text):len(text)], long)
}

// textEdits is the least edits that make from the text to. The two differ only in their blanks, so an edit is a run of
// those, less what it starts and ends with in both. If they did differ in more, one edit would put to in from's place.
func textEdits(from *Document, to []byte) []lspTextEdit {
	edits := []lspTextEdit{}
	a, b := from.Text, to
	var at int
	var p lspPosition
	// position is ByteToPosition(off) for an off no less than the last, and counts on from that one.
	position := func(off int) lspPosition {
		for at < off {
			r, size := utf8.DecodeRune(a[at:])
			at += size
			if p.Character += utf16Width(r); r == '\n' {
				p = lspPosition{Line: p.Line + 1}
			}
		}
		return p
	}
	for i, j := 0, 0; i < len(a) || j < len(b); i, j = i+1, j+1 {
		m, n := blankEnd(a, i), blankEnd(b, j)
		if (m < len(a)) != (n < len(b)) || m < len(a) && a[m] != b[n] {
			return []lspTextEdit{{Range: lspRange{End: from.ByteToPosition(uint32(len(a)))}, NewText: string(b)}}
		}
		start, end, last := i, m, n
		for start < m && j < n && a[start] == b[j] {
			start, j = start+1, j+1
		}
		for end > start && last > j && a[end-1] == b[last-1] {
			end, last = end-1, last-1
		}
		// No position lies between \r and \n.
		if start > i && start < len(a) && a[start-1] == '\r' && a[start] == '\n' {
			start, j = start-1, j-1
		}
		if end < m && end > start && a[end-1] == '\r' && a[end] == '\n' {
			end, last = end+1, last+1
		}
		if start < end || j < last {
			edits = append(edits, lspTextEdit{
				Range:   lspRange{Start: position(start), End: position(end)},
				NewText: string(b[j:last]),
			})
		}
		i, j = m, n
	}
	return edits
}

// blankEnd is where the blanks at i in text end.
func blankEnd(text []byte, i int) int {
	for i < len(text) && (text[i] == ' ' || text[i] == '\t' || text[i] == '\n' || text[i] == '\r' || text[i] == '\f') {
		i++
	}
	return i
}
