// ABOUTME: owner, the one goroutine that holds an open LSP document (spec §6.7.1).
// ABOUTME: Debounces parses and diagnostics, cancels superseded parses, and bounds them through parseSlots.

package psc

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// The debounce intervals of §6.7.2: a parse waits out a burst of typing,
// and diagnostics wait for a pause, since an error mid-word is noise.
const (
	parseDebounce       = 15 * time.Millisecond
	diagnosticsDebounce = 300 * time.Millisecond
)

// parseSlots bounds the parses running at once across every document
// (§6.7.4): half the CPUs, at least two, so the editor keeps the rest.
var parseSlots = make(chan struct{}, max(2, runtime.NumCPU()/2))

// recoverySlot lets one document at a time be read past a syntax error,
// outside parseSlots, so that no parse waits for one.
var recoverySlot = make(chan struct{}, 1)

// requestWait is how long a request waits, once the text is parsed, for it to
// be read past its syntax error, before it is answered from what there is.
const requestWait = 500 * time.Millisecond

// clock makes the owner's timers, so a test can drive them by hand.
type clock interface {
	NewTimer(d time.Duration) timer
}

// timer is the part of time.Timer an owner uses.
type timer interface {
	C() <-chan time.Time
	Stop() bool
	Reset(d time.Duration) bool
}

type realClock struct{}

func (realClock) NewTimer(d time.Duration) timer { return realTimer{time.NewTimer(d)} }

type realTimer struct{ *time.Timer }

func (t realTimer) C() <-chan time.Time { return t.Timer.C }

// stopTimer stops t and drains a fire already sitting in its channel, so
// a Reset after it cannot be followed by that stale fire (§6.7.2).
func stopTimer(t timer) {
	if !t.Stop() {
		select {
		case <-t.C():
		default:
		}
	}
}

// parseResult is what one parse of generation gen produced: doc carries
// the text it parsed and, when err is nil, its analysis. With more, the
// text is still being read past a syntax error: err is that error, or doc
// the part before it.
type parseResult struct {
	gen  uint64
	doc  *document
	err  error
	more bool
}

// owner holds one open document. Every field below ops is confined to its
// goroutine, run; other goroutines reach them only through call.
type owner struct {
	uri                   string
	parseDelay, diagDelay time.Duration
	waitLimit             time.Duration
	compute               func(ctx context.Context, uri string, text []byte) (*document, error)
	publish               func(doc *document, err error) // may be nil

	ops     chan func()
	results chan parseResult
	quit    chan struct{}
	done    chan struct{}
	stopped sync.Once

	text    *Document
	version int
	// gen counts the texts the owner has held; started and finished are
	// the generations of the last parse begun and the last one landed.
	gen, started, finished uint64
	cancel                 context.CancelFunc
	diagDue                bool        // publish when the current generation lands
	last                   parseResult // the last result of the current parse or one before
	snap                   *document   // the last tree that landed; nil before one does
	waiters                []chan *document
	waiting                bool // requestWait has begun for the waiters
	waited                 bool // it was over, or an edit came, before the last recovery ended: none is waited for until one does
	parseT, diagT, waitT   timer
}

// newOwner starts the owner of uri holding text at version, and begins
// parsing it at once: an open has no burst to coalesce, so its
// diagnostics are published as soon as the parse lands.
func newOwner(s *LSPServer, uri string, version int, text []byte) *owner {
	o := &owner{
		uri:        uri,
		parseDelay: s.parseDelay,
		diagDelay:  s.diagDelay,
		waitLimit:  s.waitLimit,
		compute:    s.compute,
		publish:    s.publish,
		ops:        make(chan func()),
		results:    make(chan parseResult),
		quit:       make(chan struct{}),
		done:       make(chan struct{}),
		text:       NewDocument(text),
		version:    version,
		gen:        1,
		diagDue:    true,
		parseT:     s.clock.NewTimer(time.Hour),
		diagT:      s.clock.NewTimer(time.Hour),
		waitT:      s.clock.NewTimer(time.Hour),
	}
	stopTimer(o.parseT)
	stopTimer(o.diagT)
	stopTimer(o.waitT)
	o.startParse()
	go o.run()
	return o
}

func (o *owner) run() {
	defer close(o.done)
	for {
		select {
		case f := <-o.ops:
			f()
		case <-o.parseT.C():
			if o.started != o.gen {
				o.startParse()
			}
		case <-o.diagT.C():
			o.diagDue = true
			switch {
			case o.finished == o.gen:
				o.land()
			case o.last.gen == o.gen:
				o.show()
			case o.started != o.gen:
				o.startParse()
			}
		case <-o.waitT.C():
			if o.waited = true; o.recovering() {
				o.answerEarly()
			}
		case r := <-o.results:
			// The generation check: a parse that finished just before an
			// edit cancelled it still never lands (§6.7.3).
			if r.gen != o.gen || r.more && o.finished == o.gen {
				break
			}
			if r.more && (r.err == nil || o.recovering()) { // the part
				if o.snap = nil; r.err == nil {
					o.snap = r.doc
				}
				o.serve()
				break
			}
			o.last = r
			if r.more {
				if o.diagDue {
					o.show()
				}
				if len(o.waiters) > 0 {
					o.awaitRecovery()
				}
				break
			}
			o.finished = r.gen
			if r.err == nil {
				o.snap = r.doc
			} else if o.nothingRead() { // what that part did not read is no longer the text's
				o.snap = nil
			}
			o.land()
		case <-o.quit:
			if o.cancel != nil {
				o.cancel()
			}
			return
		}
	}
}

// show publishes the last result. One that failed, or that is only a
// syntax error so far, is published with what the last tree still says, so
// that no error goes away while the rest is read, to come back after it.
func (o *owner) show() {
	if o.publish == nil {
		return
	}
	doc := o.last.doc
	if o.last.err != nil && !o.nothingRead() {
		doc = o.view()
		doc.version = o.last.doc.version
	}
	o.publish(doc, o.last.err)
}

// land publishes the last parse if diagnostics are due, then serves every
// request waiting on the current generation the last tree that landed.
func (o *owner) land() {
	if o.diagDue {
		o.show()
	}
	o.diagDue, o.waited = false, false
	o.serve()
}

// serve answers every request that waits.
func (o *owner) serve() {
	for _, w := range o.waiters {
		w <- o.view()
	}
	o.waiters, o.waiting = nil, false
	stopTimer(o.waitT)
}

// awaitRecovery begins requestWait for the waiters, unless it has begun, or
// answers them where it is not to be waited for.
func (o *owner) awaitRecovery() {
	if o.waited {
		o.answerEarly()
	} else if !o.waiting {
		o.waiting = true
		o.waitT.Reset(o.waitLimit)
	}
}

// recovering is whether the text is being read past its syntax error.
func (o *owner) recovering() bool { return o.last.gen == o.gen && o.finished != o.gen }

// answerEarly answers the requests before the recovery ends: from the last
// version read further than its syntax error, or else, once that is read,
// from the part of this one before it.
func (o *owner) answerEarly() {
	if !o.nothingRead() {
		o.serve()
		return
	}
	var refused *refusedError
	errors.As(o.last.err, &refused)
	r := parseResult{gen: o.gen, more: true}
	doc := o.last.doc
	go func() {
		parseSlots <- struct{}{}
		defer func() { <-parseSlots }()
		r.doc, r.err = o.guard(doc, refused.part)
		o.send(r)
	}()
}

// view is the last tree that landed, with the text as it is now and the
// edits between the two, so a request that reads one view reads one
// version. The edits are only ever appended to. Before a tree lands it is
// the text alone, with no analysis.
func (o *owner) view() *document {
	if o.snap == nil {
		return &document{uri: o.uri, version: o.version, text: o.text}
	}
	v := *o.snap
	v.text = o.text
	if v.old != nil {
		old := *v.old
		old.text, v.old = o.text, &old
	}
	return &v
}

// nothingRead is whether no version has been read further than its first
// syntax error.
func (o *owner) nothingRead() bool {
	return o.snap == nil || o.snap.rec != nil && o.snap.rec.part
}

// startParse cancels any parse in flight and parses the current text on a
// goroutine of its own, so the owner keeps taking edits while it runs.
func (o *owner) startParse() {
	stopTimer(o.parseT)
	if o.cancel != nil {
		o.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	o.cancel = cancel
	o.started = o.gen
	gen, version, text := o.gen, o.version, o.text
	var old *document // the last version read without a syntax error
	if o.snap != nil {
		if old = o.view(); old.rec != nil {
			old = old.old
		}
	}
	part := o.nothingRead()
	go func() {
		doc := &document{uri: o.uri, version: version, text: text}
		src := text.Text[:len(text.Text):len(text.Text)] // an append copies, never writing the text
		got, err := o.inSlot(ctx, parseSlots, doc, func() (*document, error) { return o.compute(ctx, o.uri, src) })
		var refused *refusedError
		if errors.As(err, &refused) && refused.rest != nil {
			o.send(parseResult{gen, doc, err, true})
			got, err = o.inSlot(ctx, recoverySlot, doc, func() (*document, error) {
				got, err := refused.rest(old)
				if part && errors.As(err, new(*refusedError)) {
					return refused.part()
				}
				return got, err
			})
		}
		o.send(parseResult{gen, got, err, false})
	}()
}

// send hands r to the owner's goroutine, unless that has stopped.
func (o *owner) send(r parseResult) {
	select {
	case o.results <- r:
	case <-o.done:
	}
}

// inSlot is guard of f in one of slots, or ctx's error if that ends first.
func (o *owner) inSlot(ctx context.Context, slots chan struct{}, doc *document, f func() (*document, error)) (*document, error) {
	select {
	case slots <- struct{}{}:
	case <-ctx.Done():
		return doc, ctx.Err()
	}
	defer func() { <-slots }()
	if err := ctx.Err(); err != nil { // a slot may free as an edit comes
		return doc, err
	}
	return o.guard(doc, f)
}

// guard is the document f gives, as one of doc's text, or doc with f's
// error. A panic in f is this version's error, so the owner keeps serving
// and the next edit parses afresh.
func (o *owner) guard(doc *document, f func() (*document, error)) (got *document, err error) {
	defer func() {
		if p := recover(); p != nil {
			got, err = doc, fmt.Errorf("psc: internal error analysing version %d: %v", doc.version, p)
		}
	}()
	if got, err = f(); got == nil {
		return doc, err
	}
	d := *got // f may give the same one twice
	d.uri, d.version, d.text, d.of = doc.uri, doc.version, doc.text, doc.text.Text
	return &d, err
}

// call runs f on the owner's goroutine and returns once it has, or
// returns false if the owner has stopped.
func (o *owner) call(f func()) bool {
	ran := make(chan struct{})
	select {
	case o.ops <- func() { f(); close(ran) }:
		<-ran
		return true
	case <-o.done:
		return false
	}
}

// edit replaces the text with text at version, unless version is not newer
// than the owner's, and debounces the parse and the diagnostics.
func (o *owner) edit(version int, text []byte) {
	o.call(func() { o.applyEdit(version, text) })
}

func (o *owner) applyEdit(version int, text []byte) {
	if version <= o.version {
		return
	}
	if o.recovering() {
		o.waited = true
	}
	if o.last.err != nil || o.last.doc != nil && o.last.doc.rec != nil {
		// In a file with a syntax error, keys may cancel parse after parse.
		// What was asked before this one is answered, and asked again after.
		if !o.nothingRead() {
			o.serve()
		}
	}
	if e, ok := newTextEdit(o.text.Text, text); ok {
		for d := o.snap; d != nil; d = d.old {
			d.edits = append(d.edits, e)
		}
	}
	o.text = NewDocument(text)
	o.version = version
	o.gen++
	if o.cancel != nil {
		o.cancel() // supersede the parse in flight
		o.cancel = nil
	}
	o.diagDue = o.diagDelay == 0
	if o.diagDelay > 0 {
		stopTimer(o.diagT)
		o.diagT.Reset(o.diagDelay)
	}
	if o.parseDelay == 0 {
		o.startParse()
		return
	}
	stopTimer(o.parseT)
	o.parseT.Reset(o.parseDelay)
}

// current is the tree of the owner's latest text. A request jumps the
// parse debounce (§6.7.1): it forces the parse and waits for it to land.
// It returns the last tree that landed if that parse failed (view), and nil
// if the owner has stopped.
func (o *owner) current() *document {
	reply := make(chan *document, 1)
	ok := o.call(func() {
		if o.started != o.gen {
			o.startParse()
		}
		if o.finished == o.gen {
			reply <- o.view()
			return
		}
		if o.waiters = append(o.waiters, reply); o.recovering() {
			o.awaitRecovery()
		}
	})
	if !ok {
		return nil
	}
	select {
	case d := <-reply:
		return d
	case <-o.done:
		return nil
	}
}

// stop ends the owner and cancels its parse in flight. It returns once
// the owner's goroutine has, so nothing is published after it.
func (o *owner) stop() {
	o.stopped.Do(func() { close(o.quit) })
	<-o.done
}
