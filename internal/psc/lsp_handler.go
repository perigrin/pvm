// ABOUTME: LSP handler dispatch bridging JSON-RPC requests to the PSC LSPServer.
// ABOUTME: Routes lifecycle, document sync, and query methods to existing inference infrastructure.

package psc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"unicode"
	"unicode/utf8"

	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/types"
)

// handler dispatches incoming JSON-RPC messages to the appropriate LSP method
// implementation. It tracks initialization and shutdown state required by the
// LSP lifecycle.
type handler struct {
	server      *LSPServer
	transport   *transport
	initialized bool
	isShutdown  bool
	exitFn      func(int) // injectable for testing; defaults to os.Exit

	// noted holds each directory whose incRoots note has been logged.
	notedMu sync.Mutex
	noted   map[string]bool

	// formats holds each file being formatted, by the request's id.
	formatsMu sync.Mutex
	formats   map[string]formatting
}

// newHandler creates a handler wired to the given server and transport.
// exitFn defaults to a no-op; callers may replace it for testing.
func newHandler(server *LSPServer, tr *transport) *handler {
	h := &handler{
		server:    server,
		transport: tr,
		exitFn:    func(int) {}, // replaced by os.Exit in production
		noted:     map[string]bool{},
		formats:   map[string]formatting{},
	}
	server.publish = h.published
	return h
}

// handle dispatches a single JSON-RPC message to the correct handler method.
// "exit" and "initialize" are valid before the server is fully initialized.
// All other requests sent before "initialize" receive a ServerNotInitialized
// error. Notifications (no ID) before initialize are silently dropped.
func (h *handler) handle(msg *jsonRPCMessage) error {
	// "exit" is always handled — it is valid both before initialize and
	// after shutdown.
	if msg.Method == "exit" {
		if h.isShutdown {
			h.exitFn(0)
		} else {
			h.exitFn(1)
		}
		return nil
	}

	// "initialize" is the bootstrap handshake and must be handled even
	// before h.initialized is set.
	if msg.Method == "initialize" {
		return h.handleInitialize(msg)
	}

	// Reject any request (has an ID) sent after shutdown per LSP spec.
	// Notifications (no ID) are silently dropped.
	if h.isShutdown {
		if msg.ID != nil {
			h.transport.sendError(msg.ID, codeInvalidRequest, "server is shutting down")
		}
		return nil
	}

	// Reject any request (has an ID) that arrives before initialize completes.
	if !h.initialized {
		if msg.ID != nil {
			h.transport.sendError(msg.ID, codeServerNotInitialized, "server not yet initialized")
		}
		return nil
	}

	switch msg.Method {
	case "initialized":
		// Client confirmation notification — no action required.
		return nil
	case "shutdown":
		return h.handleShutdown(msg)

	case "textDocument/didOpen":
		return h.handleDidOpen(msg)
	case "textDocument/didChange":
		return h.handleDidChange(msg)
	case "textDocument/didClose":
		return h.handleDidClose(msg)

	// Query methods.
	case "textDocument/hover":
		return h.handleHover(msg)
	case "textDocument/definition":
		return h.handleDefinition(msg)
	case "textDocument/documentSymbol":
		return h.handleDocumentSymbol(msg)
	case "textDocument/formatting":
		return h.handleFormatting(msg)
	case "$/cancelRequest":
		return h.handleCancel(msg)

	default:
		if msg.ID != nil {
			h.transport.sendError(msg.ID, codeMethodNotFound, "method not found: "+msg.Method)
		}
		return nil
	}
}

// handleInitialize responds to the LSP initialize request by advertising
// server capabilities and marking the handler as ready.
func (h *handler) handleInitialize(msg *jsonRPCMessage) error {
	h.initialized = true
	result := lspInitializeResult{
		Capabilities: lspServerCapabilities{
			TextDocumentSync:           1, // the whole text
			HoverProvider:              true,
			DefinitionProvider:         true,
			DocumentSymbolProvider:     true,
			DocumentFormattingProvider: true,
			// Pinned whatever the client offers: Document counts UTF-16
			// alone, and an advertised encoding binds every provider (§6.6.3).
			PositionEncoding: "utf-16",
		},
	}
	h.transport.sendResponse(msg.ID, result)
	return nil
}

// handleShutdown responds to the LSP shutdown request, once every owner
// has stopped and nothing more will be published. The process remains
// until the subsequent "exit" notification is received.
func (h *handler) handleShutdown(msg *jsonRPCMessage) error {
	h.isShutdown = true
	h.stopFormats(errCancelled, func(string, formatting) bool { return true })
	h.server.Shutdown()
	h.transport.sendResponse(msg.ID, nil)
	return nil
}

// published is what an owner calls when diagnostics for doc are due:
// those it found, or, if analysing doc failed with err, what err says, on the
// whole document unless the chart refused it at a byte, and what the last
// version that did not fail still says of it. Owners call it concurrently.
func (h *handler) published(doc *document, err error) {
	var refused *refusedError
	switch {
	case errors.As(err, &refused):
		last := len(refused.diags) - 1
		first := refused.diags[last]
		switch {
		case doc.analysis != nil:
			first.Message += "; other results are from the last version psc could read"
		case refused.rest == nil: // otherwise what is read of the rest is published next
			first.Message += uncheckedRest
		}
		diags := byPlace(append([]infer.Diagnostic{first}, merged(refused.diags[:last], doc.diagnostics())...))
		h.publishDiagnostics(doc, lspDiagnostics(doc, diags))
		return
	case err != nil:
		h.publishDiagnostics(doc, append([]lspDiagnostic{{
			Range:    lspRange{Start: lspPosition{}, End: doc.text.ByteToPosition(uint32(len(doc.text.Text)))},
			Severity: lspSeverityError,
			Source:   "psc",
			Message:  err.Error(),
		}}, lspDiagnostics(doc, doc.diagnostics())...))
		return
	}
	h.logINCNote(doc)
	diags := doc.diagnostics()
	if doc.rec != nil {
		diags = byPlace(append([]infer.Diagnostic{doc.rec.first}, diags...))
	}
	h.publishDiagnostics(doc, lspDiagnostics(doc, diags))
}

// logINCNote sends incRoots' note on the directory of doc, the one psc
// check prints, as a window/logMessage, once per directory. It is about
// the directory's project, not the file, so it is no diagnostic.
func (h *handler) logINCNote(doc *document) {
	h.notedMu.Lock()
	defer h.notedMu.Unlock()
	if doc.why == "" || h.noted[doc.dir] {
		return
	}
	h.noted[doc.dir] = true
	h.transport.sendNotification("window/logMessage", lspLogMessageParams{
		Type:    lspSeverityInformation,
		Message: "psc: note: " + printable(doc.why) + "; @INC is PERL5LIB alone",
	})
}

// handleDidOpen handles textDocument/didOpen notifications. It gives the
// document an owner, which parses it and publishes its diagnostics.
func (h *handler) handleDidOpen(msg *jsonRPCMessage) error {
	var params lspDidOpenParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		return nil
	}

	td := params.TextDocument
	h.server.open(td.URI, td.Version, []byte(td.Text))
	return nil
}

// handleDidChange handles textDocument/didChange notifications. Under full
// sync it hands the full text from the first content change event to the
// document's owner, which debounces the parse and the diagnostics.
func (h *handler) handleDidChange(msg *jsonRPCMessage) error {
	var params lspDidChangeParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		return nil
	}

	if len(params.ContentChanges) == 0 {
		return nil
	}

	td := params.TextDocument
	h.stopFormats(errModified, func(_ string, f formatting) bool { return f.uri == td.URI })
	h.server.change(td.URI, td.Version, []byte(params.ContentChanges[0].Text))
	return nil
}

// handleDidClose handles textDocument/didClose notifications. It stops the
// document's owner and removes it from the LSP server, then clears its
// diagnostics: the owner may have published while the close was under way,
// so the clear is what leaves the client holding none.
func (h *handler) handleDidClose(msg *jsonRPCMessage) error {
	var params lspDidCloseParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		return nil
	}

	uri := params.TextDocument.URI
	h.stopFormats(errModified, func(_ string, f formatting) bool { return f.uri == uri })
	h.server.CloseDocument(uri)
	h.transport.sendNotification("textDocument/publishDiagnostics", lspPublishDiagnosticsParams{
		URI:         uri,
		Diagnostics: []lspDiagnostic{},
	})
	return nil
}

// publishDiagnostics sends diags, never null, as doc's to the client.
func (h *handler) publishDiagnostics(doc *document, diags []lspDiagnostic) {
	h.transport.sendNotification("textDocument/publishDiagnostics", lspPublishDiagnosticsParams{
		URI:         doc.uri,
		Diagnostics: diags,
	})
}

// lspDiagnostics is diags, placed in doc's text, as the client reads them.
func lspDiagnostics(doc *document, diags []infer.Diagnostic) []lspDiagnostic {
	text := doc.text
	lspDiags := make([]lspDiagnostic, 0, len(diags))
	for _, d := range diags {
		var severity int
		switch d.Severity {
		case infer.Error:
			severity = lspSeverityError
		case infer.Warning:
			severity = lspSeverityWarning
		case infer.Info:
			severity = lspSeverityInformation
		default:
			severity = lspSeverityError
		}

		message := d.Message
		if d.Suggestion != "" {
			message += "\nhint: " + d.Suggestion
		}

		lspDiags = append(lspDiags, lspDiagnostic{
			Range:    visibleRange(text, d.StartByte, d.EndByte),
			Severity: severity,
			Source:   "psc",
			Message:  message,
			Code:     d.Code,
		})
	}

	return lspDiags
}

// visibleRange is the range of the bytes from start to end. Where it has no
// width, which an editor may not draw, it covers the character at start if
// the bytes are part of one, else the last one before it that is not blank,
// else the file's first.
func visibleRange(text *Document, start, end uint32) lspRange {
	r := lspRange{Start: text.ByteToPosition(start), End: text.ByteToPosition(end)}
	if r.Start != r.End {
		return r
	}
	at := min(int(start), len(text.Text))
	for at > 0 && at < len(text.Text) && !utf8.RuneStart(text.Text[at]) {
		at--
	}
	c, size := utf8.DecodeRune(text.Text[at:])
	if end <= start || size == 0 || unicode.IsSpace(c) {
		before := bytes.TrimRightFunc(text.Text[:at], unicode.IsSpace)
		_, size = utf8.DecodeLastRune(before)
		at = len(before) - size
		if size == 0 {
			_, size = utf8.DecodeRune(text.Text)
		}
	}
	return lspRange{Start: text.ByteToPosition(uint32(at)), End: text.ByteToPosition(uint32(at + size))}
}

// handleHover handles textDocument/hover requests. It resolves the inferred
// type at the cursor position and returns it as a markdown hover card. If no
// type annotation is found, it returns a null result per the LSP specification.
func (h *handler) handleHover(msg *jsonRPCMessage) error {
	var params lspTextDocumentPositionParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		h.transport.sendError(msg.ID, codeInvalidParams, "invalid params: "+err.Error())
		return nil
	}
	uri := params.TextDocument.URI
	doc := h.server.snapshot(uri)
	if doc == nil {
		h.transport.sendResponse(msg.ID, nil)
		return nil
	}

	typ, ok := doc.typeAt(doc.text.PositionToByte(params.Position))
	if !ok || typ == types.Unknown {
		h.transport.sendResponse(msg.ID, nil)
		return nil
	}

	h.transport.sendResponse(msg.ID, lspHover{
		Contents: lspMarkupContent{
			Kind:  "markdown",
			Value: fmt.Sprintf("**Type:** `%s`", typ.String()),
		},
	})
	return nil
}

// handleDefinition handles textDocument/definition requests. It resolves the
// symbol at the cursor position and returns the declaration location. If no
// symbol is found, it returns a null result per the LSP specification.
func (h *handler) handleDefinition(msg *jsonRPCMessage) error {
	var params lspTextDocumentPositionParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		h.transport.sendError(msg.ID, codeInvalidParams, "invalid params: "+err.Error())
		return nil
	}
	uri := params.TextDocument.URI
	doc := h.server.snapshot(uri)
	if doc == nil {
		h.transport.sendResponse(msg.ID, nil)
		return nil
	}

	text := doc.text
	sym, ok := doc.definitionAt(text.PositionToByte(params.Position))
	if !ok {
		h.transport.sendResponse(msg.ID, nil)
		return nil
	}

	h.transport.sendResponse(msg.ID, lspLocation{
		URI: uri, // same document — single-file only
		Range: lspRange{
			Start: text.ByteToPosition(sym.StartByte),
			End:   text.ByteToPosition(sym.EndByte),
		},
	})
	return nil
}

// handleDocumentSymbol handles textDocument/documentSymbol requests. It
// returns all symbols from the document's symbol table converted to LSP
// DocumentSymbol format. An empty array is returned if the document has no
// symbol table or is not open.
func (h *handler) handleDocumentSymbol(msg *jsonRPCMessage) error {
	var params lspDocumentSymbolParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		h.transport.sendError(msg.ID, codeInvalidParams, "invalid params: "+err.Error())
		return nil
	}
	uri := params.TextDocument.URI
	doc := h.server.snapshot(uri)
	if doc == nil {
		h.transport.sendResponse(msg.ID, []lspDocumentSymbol{})
		return nil
	}

	text, allSyms := doc.text, doc.symbols()
	result := make([]lspDocumentSymbol, 0, len(allSyms))
	for _, sym := range allSyms {
		r := lspRange{
			Start: text.ByteToPosition(sym.StartByte),
			End:   text.ByteToPosition(sym.EndByte),
		}
		result = append(result, lspDocumentSymbol{
			Name:           sym.Name,
			Kind:           symbolKindForInfer(sym.Kind),
			Range:          r,
			SelectionRange: r, // Phase 1: selectionRange == range
		})
	}
	h.transport.sendResponse(msg.ID, result)
	return nil
}

// symbolKindForInfer maps an infer.SymbolKind to the corresponding LSP symbol
// kind constant. Unknown kinds fall back to symbolKindVariable.
func symbolKindForInfer(kind infer.SymbolKind) int {
	switch kind {
	case infer.SymVariable:
		return symbolKindVariable
	case infer.SymSubroutine:
		return symbolKindFunction
	case infer.SymPackage:
		return symbolKindModule
	case infer.SymMethod:
		return symbolKindMethod
	default:
		return symbolKindVariable
	}
}
