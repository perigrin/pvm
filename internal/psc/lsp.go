// ABOUTME: LSP server for psc: open Perl documents, each held by its owner goroutine.
// ABOUTME: Provides OpenDocument/CloseDocument/Shutdown and type inference query methods.

package psc

import (
	"cmp"
	"context"
	"net/url"
	"path/filepath"
	"sync"
	"time"
	"unicode"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/types"
)

// document is one parse of an open Perl source file and its analysis: the
// text and version it parsed, and what psc check reports of it, less a
// refusal. What a request is served (owner.view) is a copy whose text may be later
// than the parse, of a version that does not parse; edits then leads from
// one to the other, and a position in text goes through moved.go's methods.
type document struct {
	uri      string
	version  int
	text     *Document
	analysis *infer.NodeFileAnalysis // nil until a version has parsed
	diags    []infer.Diagnostic
	// of is the text analysis was made of, and edits each change since, in
	// order.
	of    []byte
	edits []textEdit
	// rec is how the text was read past a syntax error, nil where it has none. old is then the last version without one,
	// which answers for the blanked text, nil for none, and kept is what that declares there, placed in of.
	rec  *recovered
	old  *document
	kept []infer.Symbol

	// dir is the directory of a file: uri's path, and why is incRoots'
	// note on it: why a perl its project names was not resolved.
	dir, why string
}

// LSPServer maintains parsed state for open Perl documents, each held by
// an owner goroutine of its own (owner.go). It is safe for concurrent use.
type LSPServer struct {
	// Options is how each open is checked, as psc check's flags set it.
	// Set it before the first OpenDocument.
	Options infer.Options

	// Include is the invocation's -I, as psc lsp -I sets it, searched in
	// the order given ahead of PERL5LIB. Set it before the first
	// OpenDocument.
	Include []string

	// mu guards the map alone; no parse runs under it. A replaced owner is
	// stopped under it, which never waits on mu, so a reopen cannot race it.
	mu        sync.Mutex
	documents map[string]*owner

	// What each owner is made with; tests replace them before an open.
	parseDelay, diagDelay time.Duration
	recoverLimit          time.Duration // from the start of a parse to the end of its recovery
	waitLimit             time.Duration // see requestWait
	clock                 clock
	// compute parses and analyses one text; see analyze.
	compute func(ctx context.Context, uri string, text []byte) (*document, error)
	modules *load.ModuleCache // every document's: a module is read again once its text changes
	publish func(doc *document, err error)
}

// NewLSPServer creates a new LSPServer ready to manage Perl documents.
func NewLSPServer() *LSPServer {
	s := &LSPServer{
		documents:  make(map[string]*owner),
		parseDelay: parseDebounce,
		diagDelay:  diagnosticsDebounce,
		clock:      realClock{},
		modules:    load.NewModuleCache(),

		recoverLimit: editorLimit,
		waitLimit:    requestWait,
	}
	s.compute = s.analyze
	return s
}

// OpenDocument opens source under uri, replacing a document already open
// there, and returns once it is parsed and analysed.
func (s *LSPServer) OpenDocument(uri string, source []byte) error {
	s.open(uri, 0, source)
	s.snapshot(uri)
	return nil
}

// open gives uri a new owner holding text at version, which begins parsing
// it. The owner of a document already open there is stopped first, so it
// cannot publish after the new one.
func (s *LSPServer) open(uri string, version int, text []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old := s.documents[uri]; old != nil {
		old.stop()
	}
	s.documents[uri] = newOwner(s, uri, version, text)
}

// change hands text at version to uri's owner. A uri that is not open has
// no owner, and the change is dropped.
func (s *LSPServer) change(uri string, version int, text []byte) {
	if o := s.owner(uri); o != nil {
		o.edit(version, text)
	}
}

func (s *LSPServer) owner(uri string) *owner {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.documents[uri]
}

// snapshot is the document at uri as its owner serves it (owner.view), or
// nil if uri is not open.
func (s *LSPServer) snapshot(uri string) *document {
	if o := s.owner(uri); o != nil {
		return o.current()
	}
	return nil
}

// analyze is source, the editor's buffer and not the file on disk, analysed
// as the document at uri. A file: uri is analysed as psc check analyses
// the file at its path (chartChecker). Any other uri has no directory, and its
// `use` finds nothing. A text the chart refuses is a *refusedError. The
// parse asks ctx all through it and ends with its error, so an edit that
// supersedes it stops it; what is inferred from the parse does not ask.
func (s *LSPServer) analyze(ctx context.Context, uri string, source []byte) (*document, error) {
	doc := &document{}
	c, path, why := s.checker(ctx, uri)
	if path != "" {
		doc.dir, doc.why = filepath.Dir(path), why
	}
	began := c.time()
	res, refused, diags, err := c.open(path, source)
	if err != nil {
		return nil, err
	}
	if refused != nil {
		left := s.recoverLimit - c.time().Sub(began)
		alone := *c // part may run beside rest
		alone.indexes = map[string]*infer.NodeProjectIndex{}
		read := func(rec *recovered, err error) (*document, error) {
			if rec == nil {
				return nil, cmp.Or(err, error(&refusedError{diags: diags}))
			}
			return &document{analysis: rec.analysis, diags: rec.diags, rec: rec, dir: doc.dir, why: doc.why}, nil
		}
		return nil, &refusedError{diags,
			func(old *document) (*document, error) {
				got, err := read(c.rest(path, source, refused, diags, c.time().Add(left)))
				if got != nil {
					got.keep(old, source)
				}
				return got, err
			},
			sync.OnceValues(func() (*document, error) {
				rec, err := alone.part(path, source, refused)
				if rec != nil {
					rec.first = diags[len(diags)-1]
					rec.first.Message += uncheckedRest + ", and the outline and the types shown are those of the part before it"
					rec.diags = diags[:len(diags)-1]
				}
				return read(rec, err)
			})}
	}
	doc.analysis, doc.diags = res, diags
	return doc, nil
}

// checker is what psc check and psc fmt read the document at uri with, its path, "" where it has none, and incRoots'
// note. It ends with ctx.
func (s *LSPServer) checker(ctx context.Context, uri string) (c *chartChecker, path, why string) {
	c = &chartChecker{opts: s.Options, indexes: map[string]*infer.NodeProjectIndex{}}
	path, ok := uriPath(uri)
	if ok {
		// ponytail: @INC is resolved on every parse; cache it per directory
		// if resolution shows up in a profile.
		c, why = newChartChecker(path, s.Include, s.Options)
	}
	c.cache, c.stop = s.modules, ctx.Err
	return c, path, why
}

// refusedError is that the chart refuses a text, and the diagnostics that say so. rest, nil once it has failed, reads
// the text past the refusal; old is the last version read without one, with the text as it is now, nil for none. part
// reads only what stands before the refusal, once however often it is asked, and beside rest.
type refusedError struct {
	diags []infer.Diagnostic
	rest  func(old *document) (*document, error)
	part  func() (*document, error)
}

func (e *refusedError) Error() string { return e.diags[len(e.diags)-1].Message }

// uriPath is the path a file: uri names, and false for a uri of any other
// scheme or with no path. A Windows uri spells its drive after the root
// slash, file:///C:/x.pl, and names C:\x.pl.
func uriPath(uri string) (string, bool) {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" || u.Path == "" {
		return "", false
	}
	p := u.Path
	// ponytail: read as a drive on every OS, so a Unix directory named
	// like one, /C:/x.pl, is misread; check runtime.GOOS if one appears.
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' && unicode.IsLetter(rune(p[1])) {
		p = p[1:]
	}
	return filepath.FromSlash(p), true
}

// CloseDocument stops the owner of the document at uri and removes it,
// releasing its inference annotations, diagnostics, and
// symbols. Closing a document that is not open is a no-op.
func (s *LSPServer) CloseDocument(uri string) {
	s.mu.Lock()
	o := s.documents[uri]
	delete(s.documents, uri)
	s.mu.Unlock()
	if o != nil {
		o.stop()
	}
}

// Shutdown stops every owner and cancels every parse in flight. Nothing is
// published once it returns.
func (s *LSPServer) Shutdown() {
	s.mu.Lock()
	owners := s.documents
	s.documents = make(map[string]*owner)
	s.mu.Unlock()
	for _, o := range owners {
		o.stop()
	}
}

// Source returns the raw source bytes for the document at uri, or nil
// if the uri is not currently open. They have no spare capacity, so an
// append to them copies rather than writing into bytes the document shares.
func (s *LSPServer) Source(uri string) []byte {
	if d := s.Text(uri); d != nil {
		return d.Text[:len(d.Text):len(d.Text)]
	}
	return nil
}

// Text returns a snapshot of the text and line table of the document at
// uri, one later edits leave unchanged, or nil if the uri is not open. The
// owner takes it between edits (owner.view).
func (s *LSPServer) Text(uri string) *Document {
	if doc := s.snapshot(uri); doc != nil {
		return doc.text
	}
	return nil
}

// Diagnostics returns the slice of inference diagnostics for the document at
// uri, or nil if the uri is not currently open.
func (s *LSPServer) Diagnostics(uri string) []infer.Diagnostic {
	if doc := s.snapshot(uri); doc != nil {
		return doc.diagnostics()
	}
	return nil
}

// Outline is each symbol the document at uri declares, or nil if uri is not open.
func (s *LSPServer) Outline(uri string) []infer.Symbol {
	if doc := s.snapshot(uri); doc != nil {
		return doc.symbols()
	}
	return nil
}

// TypeAtByte is the type of what is written over byte offset of the document
// at uri, false if uri is not open or none is known there.
func (s *LSPServer) TypeAtByte(uri string, offset uint32) (types.Type, bool) {
	if doc := s.snapshot(uri); doc != nil {
		return doc.typeAt(offset)
	}
	return types.Unknown, false
}

// DefinitionAtByte is the declaration of the variable or sub named over byte
// offset of the document at uri, false if uri is not open or it declares none.
func (s *LSPServer) DefinitionAtByte(uri string, offset uint32) (*infer.Symbol, bool) {
	if doc := s.snapshot(uri); doc != nil {
		return doc.definitionAt(offset)
	}
	return nil, false
}
