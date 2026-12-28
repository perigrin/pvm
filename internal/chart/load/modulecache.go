// ABOUTME: A cache of what the loader reads of each module, by its source, which loads of many files share.
// ABOUTME: A load runs the module's statements again and takes the reading held only where each gives what it gave then.

package load

import (
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync"
	"unsafe"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/declarations"
)

// cacheLimit is the heap a ModuleCache holds at most, as sizeOf counts it.
const cacheLimit = 160 << 20

// ModuleCache holds what loads have read of modules, so that a load after them parses a module only where something it
// is read under differs. A load with it gives what one without it gives: a module's statements depend on the @INC, the
// perl version and every module they load, so they are run again in each load, and what is held is the parse of the
// path they decide. It is safe for loads at the same time.
type ModuleCache struct {
	mu       sync.Mutex
	readings map[readingKey]*cached
	// size is the size of all the readings, and limit the most it may be
	size, limit int
	clock       int // counts the uses of a reading, by which the least recently used is known
	reads       int // counts the paths parsed
	sourced     int // counts the sources read for their hints
}

// readingKey is a source, decoded, whether it was UTF-16, and whether it is read as a `.tpm`'s declarations; or, with
// hints, what a session asked of sources' hints (session.source).
type readingKey struct {
	src                    string
	utf16, declared, hints bool
}

// cached is a key's reading, or its facts where it is read as declarations, or a source's hints and the files they were
// read from.
type cached struct {
	reading    *reading
	facts      *Facts
	hints      sourceHints
	looks      map[string]string
	size, used int
}

// NewModuleCache is an empty cache.
func NewModuleCache() *ModuleCache {
	return &ModuleCache{readings: map[readingKey]*cached{}, limit: cacheLimit}
}

// LoadINC is the package's LoadINC with the modules' readings taken from c and kept in it.
func (c *ModuleCache) LoadINC(src []byte, inc INC) *Result {
	r, _ := c.LoadUntil(src, inc, nil)
	return r
}

// LoadUntil is LoadINC, ended with the error stop gives as soon as it gives one; a nil stop never does. What c then holds
// is whole: a module's reading is kept once it is made.
func (c *ModuleCache) LoadUntil(src []byte, inc INC, stop func() error) (r *Result, err error) {
	s := newSession(inc, declarations.DeclarationFile)
	s.cache, s.stop = c, lex.NewStop(stop)
	defer s.stop.Caught(&err)
	tab, err := s.tables()
	if err != nil {
		return s.loadFile(Build(src)), nil // which says so
	}
	return s.loadFile(buildFile(tab, src, s.stop)), nil
}

// ModuleFacts is the package's ModuleFacts with the modules' readings taken from c and kept in it; a nil c holds none.
func (c *ModuleCache) ModuleFacts(module string, inc INC) (f *Facts, reason string, ok bool) {
	f, reason, _ = c.FactsUntil(module, inc, nil)
	return f, reason, f != nil
}

// FactsUntil is ModuleFacts, ended with the error stop gives as LoadUntil is.
func (c *ModuleCache) FactsUntil(module string, inc INC, stop func() error) (f *Facts, reason string, err error) {
	s := newSession(inc, declarations.DeclarationFile)
	s.cache, s.stop = c, lex.NewStop(stop)
	defer s.stop.Caught(&err)
	e := s.module(module)
	return e.facts, e.reason, nil
}

func (c *ModuleCache) get(key readingKey) *cached {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.readings[key]
	if e != nil {
		c.clock++
		e.used = c.clock
	}
	return e
}

// put holds e under key in place of what it holds there, and drops the readings least recently used past the limit. One
// larger than a quarter of the limit is not held.
func (c *ModuleCache) put(key readingKey, e *cached) {
	e.size = sizeOf(e) + len(key.src)
	if e.size > c.limit/4 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if was := c.readings[key]; was != nil {
		c.size -= was.size
	}
	c.clock++
	e.used = c.clock
	c.readings[key], c.size = e, c.size+e.size
	for c.size > c.limit {
		var oldest readingKey
		used := math.MaxInt
		for k, e := range c.readings {
			if e.used < used {
				oldest, used = k, e.used
			}
		}
		c.size -= c.readings[oldest].size
		delete(c.readings, oldest)
	}
}

// asksSource counts a source read for its hints.
func (c *ModuleCache) asksSource() {
	if c != nil {
		c.mu.Lock()
		c.sourced++
		c.mu.Unlock()
	}
}

// reading is what one load read of a module's source. Nothing in it changes once a cache holds it.
type reading struct {
	module string
	pos    []int32 // the map from a UTF-16 source's decoded bytes
	// asked are the fix-up's questions in turn, and last what is asked at the end (endOfPath)
	asked []asked
	last  build // the path decided, its forest as built
	// settled is what last's forest gives resolved, nil where the chart refuses the path
	settled *settled
}

// endOfPath is the byte of a reading's last question, after the fix-up's: the statements it left to resolve.
const endOfPath = -1

// asked is a question of the fix-up's at a byte, the statements resolved for it, the byte they are resolved to, the
// answer, and the subs of the path it is given on, by which an import is what a word means (fileScope.replaces).
type asked struct {
	at    int
	steps []step
	done  int
	scope forest.Scope
	subs  []fileSub
}

// step is a statement resolved, a use or a BEGIN block, and what it and what follows it read of the path it is on.
type step struct {
	use       *use
	begin     *beginBlock
	subs      []fileSub
	compiling *running
	version   string
	typed     bool
	whole     *file         // the path, where the statement reads more of it than subs (readsPath), nil elsewhere
	hints     []forest.Hint // the hints it added
}

// settled is a path's forest resolved under scope, or the byte it is refused at, -1 for none; and the facts read from it
// under tag, nil for none.
type settled struct {
	scope  forest.Scope
	forest *forest.Forest
	at     int
	facts  *Facts
	tag    tag
}

// tag is what a module's facts are read under beside its forest: its name, the perl version, and what its own statements
// bring in or leave unread, which the tagger reads by name, module, package and position.
type tag struct {
	module, version string
	decls, defined  []Decl
	unread          []Unread
}

// replay is one load's reading of a module: the one held, nil for none, and the one it makes. A nil replay, of a load
// with no cache, does nothing.
type replay struct {
	cache *ModuleCache
	key   readingKey
	held  *reading
	made  reading
	// at and steps are the question being answered and the statements resolved for it
	at    int
	steps []step
	// same is whether the load has asked and answered all that held has
	same bool
}

// replaying is the replay of the module c compiles.
func (s *session) replaying(c *compiler) *replay {
	if s.cache == nil || c.module == "" {
		return nil
	}
	r := &replay{cache: s.cache, key: readingKey{src: string(c.src), utf16: c.pos != nil}}
	if e := s.cache.get(r.key); e != nil && slices.Equal(e.reading.pos, c.pos) {
		r.held = e.reading
	}
	r.made = reading{module: c.module, pos: c.pos}
	return r
}

func (r *replay) asking(at int) {
	if r != nil {
		r.at, r.steps = at, nil
	}
}

func (r *replay) answered(c *compiler, scope forest.Scope) {
	if r != nil {
		r.made.asked = append(r.made.asked, asked{r.at, r.steps, c.done, scope, r.shared(c.st.subs)})
	}
}

// resolving notes that c is to resolve u or blk.
func (r *replay) resolving(c *compiler, u *use, blk *beginBlock) {
	if r == nil {
		return
	}
	e := c.s.read[c.module]
	x := step{use: u, begin: blk, subs: r.shared(c.st.subs), compiling: e.compiling, version: e.version, typed: c.sc.typed}
	if blk != nil && c.st.readsPath(blk.effects, blk.end) {
		x.whole = c.f
	}
	r.steps = append(r.steps, x)
}

// shared is subs, as the last statement resolved holds them where they are the same: one list for the paths that have it.
func (r *replay) shared(subs []fileSub) []fileSub {
	if was := r.lastStep(); was != nil && sameSubs(was.subs, subs) {
		return was.subs
	}
	return subs
}

// lastStep is the last statement resolved so far, nil for none.
func (r *replay) lastStep() *step {
	if n := len(r.steps); n > 0 {
		return &r.steps[n-1]
	}
	for i := len(r.made.asked) - 1; i >= 0; i-- {
		if n := len(r.made.asked[i].steps); n > 0 {
			return &r.made.asked[i].steps[n-1]
		}
	}
	return nil
}

// sameSubs is whether a and b are the same subs, though of two paths, whose nodes differ.
func sameSubs(a, b []fileSub) bool {
	return slices.EqualFunc(a, b, func(a, b fileSub) bool { b.node = a.node; return a == b })
}

// readsPath is whether effects, a block's that ends at byte end, read more of their file than the subs it declares: one
// writes a %INC entry, whose module's facts are then this file's, and one imports from a package of the file.
func (st *statements) readsPath(effects []effect, end int) bool {
	return slices.ContainsFunc(effects, func(e effect) bool {
		return e.kind == incEffect && e.why == "" && strings.HasSuffix(e.path, ".pm") ||
			e.kind == importEffect && st.hasPackage(e.class, end) || st.readsPath(e.inner, end)
	})
}

// added notes the hints the statement being resolved has added.
func (r *replay) added(hs []forest.Hint) {
	if r != nil && len(r.steps) > 0 {
		r.steps[len(r.steps)-1].hints = slices.Clone(hs)
	}
}

func (r *replay) parsed() {
	if r != nil {
		r.cache.mu.Lock()
		r.cache.reads++
		r.cache.mu.Unlock()
	}
}

// find is the build held of the path s, ok false where the path held is another.
func (r *replay) find(s *lex.Stream) (b build, ok bool) {
	if r == nil || r.held == nil || !samePath(r.held.last.b.Stream, s) {
		return b, false
	}
	return r.held.last, true
}

func samePath(a, b *lex.Stream) bool {
	return slices.Equal(a.Raw, b.Raw) && slices.Equal(a.Tokens, b.Tokens) && slices.Equal(a.Features, b.Features) && maps.Equal(a.Stashes, b.Stashes) &&
		maps.Equal(a.Declared, b.Declared)
}

// keep notes that the load reads p.
func (r *replay) keep(p build) {
	if r != nil {
		r.made.last = p
	}
}

// decide decides c's path and resolves its statements. Those of a reading held are run again, question by question,
// and where each adds the hints and gives the answers it did, the path is the one held. From the first that does not,
// the fix-up is asked again, given the answers before it, and goes on from there.
func (c *compiler) decide() []forest.Decision {
	r := c.replay
	if r != nil && r.held != nil && r.held.module == c.module {
		for i, q := range r.held.asked {
			if c.rerun(q) {
				continue
			}
			r.made.asked = slices.Clone(r.held.asked[:i])
			return c.goOn(i, q.at)
		}
		if c.b == nil {
			c.took(r.held.last)
		}
		r.same = true
		return nil
	}
	p, ds := forest.Decide(c.tab, c.src, c.pos != nil, c.at, c.s.stop)
	c.finish(p)
	return ds
}

// finish resolves the statements the fix-up, which decided p, has left.
func (c *compiler) finish(p lex.Path) {
	if c.b == nil {
		c.replay = nil
		c.read(p) // nothing asked: the tables have no recognizer, which read reports
	}
	c.replay.asking(endOfPath)
	c.resolve(math.MaxInt)
}

// goOn is decide from question i of the reading held, at byte at, some of whose statements have been run again.
func (c *compiler) goOn(i, at int) []forest.Decision {
	k := 0
	p, ds := forest.Decide(c.tab, c.src, c.pos != nil, func(at int, p lex.Path, f func() *forest.Forest) forest.Scope {
		k++
		switch {
		case k <= i:
			return c.replay.held.asked[k-1].scope
		case k == i+1:
			c.read(p)
			c.resume(at)
			return c.answer(at)
		}
		return c.at(at, p, f)
	}, c.s.stop)
	if at == endOfPath {
		c.read(p)
		c.resume(math.MaxInt)
		return ds
	}
	c.finish(p)
	return ds
}

// resume is resolve to limit, some of the statements for it having been run already: the path is mapped again after each
// that added hints, as resolve maps it.
func (c *compiler) resume(limit int) {
	c.later()
	hs := c.sc.lexHints()
	was := len(hs)
	for _, x := range c.replay.steps {
		was -= len(x.hints)
	}
	for _, x := range c.replay.steps {
		if n := was + len(x.hints); n > was {
			if c.remap(hs[:n], was) {
				return
			}
			was = n
		}
	}
	c.resolve(limit)
}

// rerun runs again the statements of q, and is whether each added the hints it did and the answer is q's.
func (c *compiler) rerun(q asked) bool {
	r := c.replay
	r.asking(q.at)
	for _, x := range q.steps {
		n := c.rerunStep(&x)
		hs := c.sc.lexHints()[n:]
		same := len(hs) == len(x.hints) && (len(hs) == 0 || reflect.DeepEqual(hs, x.hints))
		x.hints = hs
		r.steps = append(r.steps, x)
		if !same {
			return false
		}
	}
	c.done = q.done
	if c.st == nil || !oneList(c.st.subs, q.subs) {
		c.under(q.subs)
	}
	return q.at == endOfPath || reflect.DeepEqual(c.scopeAt(q.at), q.scope)
}

// rerunStep resolves x's statement in this load. One that reads its path has it, the path held; any other has the subs
// the path declares alone. n is how many hints there are before it.
func (c *compiler) rerunStep(x *step) (n int) {
	e := c.s.read[c.module]
	if c.b == nil && x.whole != nil {
		c.took(c.replay.held.last)
	}
	if c.b == nil {
		c.under(x.subs)
		c.sc.typed = x.typed
	}
	n = len(c.sc.lexHints())
	e.compiling, e.version = x.compiling, x.version
	if x.use != nil {
		c.run(pending{x.use.end, func() { c.use(*x.use) }})
	} else {
		c.run(pending{x.begin.end, func() { c.begin(*x.begin) }})
	}
	return n
}

// under gives c the statements of a path that declares subs, where it has none of its own.
func (c *compiler) under(subs []fileSub) {
	if c.b == nil {
		st := &statements{subs: subs, sc: c.sc, version: c.s.inc.Version}
		if was := c.st; was != nil && oneList(was.subs, subs) {
			st.names = was.names
		}
		c.st = st
		c.sc.st = c.st
	}
}

// decided ends the questions of the reading made.
func (r *replay) decided(c *compiler) {
	if r == nil || r.same {
		return
	}
	r.made.asked = append(r.made.asked, asked{at: endOfPath, steps: r.steps, done: c.done})
	r.made.last.b = c.b // its features may be a later mapping's
	if fo := c.b.Forest; fo != nil && (r.held == nil || c.f != r.held.last.f) {
		fo.Nodes, fo.Alts = slices.Clone(fo.Nodes), slices.Clone(fo.Alts) // they were doubled as they filled
	}
}

// settle resolves the module's forest under its scope and reads its facts, which the load may change; at is the byte the
// scope refuses it at, -1 for none.
func (c *compiler) settle() (facts *Facts, at int) {
	scope, r := c.sc.scope(), c.replay
	if r == nil {
		if at = forest.Resolve(c.tab, c.b.Forest, c.b.Stream, c.f.src, scope, c.s.stop); at >= 0 {
			return nil, at
		}
		return c.facts(), -1
	}
	var h *settled
	if r.held != nil && c.f == r.held.last.f && samePath(c.b.Stream, r.held.last.b.Stream) {
		h = r.held.settled
	}
	if h == nil || !reflect.DeepEqual(h.scope, scope) {
		// a copy is resolved: the forest as built is held, to be resolved under another scope
		fo := *c.b.Forest
		fo.Nodes, fo.Alts, fo.Gaps = slices.Clone(fo.Nodes), slices.Clone(fo.Alts), slices.Clone(fo.Gaps)
		h = &settled{scope: scope, forest: &fo}
		h.at = forest.Resolve(c.tab, h.forest, c.b.Stream, c.f.src, scope, c.s.stop)
	}
	c.over(h.forest)
	r.made.settled = h
	if h.at >= 0 {
		return nil, h.at
	}
	if c.st.hinting != nil {
		return c.facts(), -1 // read before the forest was resolved, which another load may not do
	}
	now := tag{c.module, c.st.version, slices.Clone(c.sc.decls), slices.Clone(c.sc.defined), slices.Clone(c.sc.unread)}
	if h.facts == nil || !reflect.DeepEqual(h.tag, now) {
		h = &settled{scope: h.scope, forest: h.forest, at: -1, facts: c.facts(), tag: now}
		r.made.settled = h
	}
	return h.facts.copied(), -1
}

// over puts fo, c's forest resolved, in the place of the one built, in c and in the statements of the path a %INC entry
// holds.
func (c *compiler) over(fo *forest.Forest) {
	was := c.b.Forest
	move := func(st *statements) {
		if st.b == nil || st.b.Forest != was {
			return
		}
		b, sr, r := *st.b, *st.sr, *st.sr.r
		b.Forest, r.f, sr.r = fo, fo, &r
		st.b, st.sr = &b, &sr
	}
	move(c.st)
	for _, st := range c.s.written {
		move(st)
	}
	b := *c.b
	b.Forest, c.b = fo, &b
}

// facts are the module's, read from its resolved forest.
func (c *compiler) facts() *Facts {
	facts := readForest(c.tab, c.b.Forest, c.b.Stream, c.f, c.s.stop)
	if facts.uncertain != "" {
		facts.Opaque = true
	}
	sure := c.st.sure()
	tagImport(c.st, c.module, sure, facts)
	tagTop(c.st, c.module, sure, facts)
	facts.hintSubs, _ = c.st.hintSubs()
	tagReach(c.st, c.module, facts)
	return facts
}

// copied is f with its own of what a load adds to a module's facts.
func (f *Facts) copied() *Facts {
	g := *f
	g.Protos, g.Subs, g.Packages = maps.Clone(f.Protos), maps.Clone(f.Subs), slices.Clip(f.Packages)
	return &g
}

// store holds the reading c's load made, where it is not the one held. One with a statement that read a path
// left behind cannot be run again, since only the last path is held.
func (r *replay) store(c *compiler) {
	if r == nil || r.same && r.made.settled == r.held.settled {
		return
	}
	if r.same {
		r.made.asked, r.made.last = r.held.asked, r.held.last
	}
	for _, q := range r.made.asked {
		if slices.ContainsFunc(q.steps, func(x step) bool { return x.whole != nil && x.whole != r.made.last.f }) {
			return
		}
	}
	made := r.made // a pointer to r.made would keep all of r, with the reading this one replaces
	r.cache.put(r.key, &cached{reading: &made})
}

// declared are the facts of src, a `.tpm`'s source.
func (s *session) declared(src []byte) (*Facts, error) {
	var key readingKey
	if s.cache != nil {
		key = readingKey{src: string(src), declared: true}
		if e := s.cache.get(key); e != nil {
			return e.facts.copied(), nil
		}
	}
	f, err := tpm.DeclaredFacts(src)
	if err != nil {
		return nil, err
	}
	facts := declarationFacts(f)
	if s.cache != nil {
		s.cache.put(key, &cached{facts: facts})
		return facts.copied(), nil
	}
	return facts, nil
}

// sizeOf is about the heap v holds, the grammar's tables aside, which every load shares.
// shortcut: a map's buckets are counted by their entries alone, and what an allocation is rounded up by or a slice may
// still grow into is not counted, which came to 8% to 22% under over the largest readings of seven modules; count them
// if a cache is found to hold much more than its limit. A slice's capacity is no measure: a part of a token array has
// the rest of the array for its own.
func sizeOf(v any) int {
	z := sizer{seen: map[heapRef]bool{}}
	z.add(reflect.ValueOf(v))
	return z.size
}

// heapRef is an allocation a sizer has counted: where it is, and its type, since a struct and its first field share an
// address.
type heapRef struct {
	at unsafe.Pointer
	of reflect.Type
}

type sizer struct {
	size int
	seen map[heapRef]bool
}

// first is whether v's allocation, of n bytes, is not counted yet, and counts it.
func (z *sizer) first(at unsafe.Pointer, of reflect.Type, n int) bool {
	ref := heapRef{at, of}
	if at == nil || z.seen[ref] {
		return false
	}
	z.seen[ref] = true
	z.size += n
	return true
}

// add counts what v refers to; v itself is in what refers to it.
func (z *sizer) add(v reflect.Value) {
	if !refers(v.Type()) {
		return
	}
	switch t := v.Type(); v.Kind() {
	case reflect.String:
		s := v.String()
		z.first(unsafe.Pointer(unsafe.StringData(s)), t, len(s))
	case reflect.Pointer:
		if t != reflect.TypeFor[*grammar.Tables]() && z.first(v.UnsafePointer(), t, int(t.Elem().Size())) {
			z.add(v.Elem())
		}
	case reflect.Slice:
		if z.first(v.UnsafePointer(), t, v.Len()*int(t.Elem().Size())) && refers(t.Elem()) {
			for i := range v.Len() {
				z.add(v.Index(i))
			}
		}
	case reflect.Array:
		for i := range v.Len() {
			z.add(v.Index(i))
		}
	case reflect.Map:
		if z.first(v.UnsafePointer(), t, v.Len()*int(t.Key().Size()+t.Elem().Size())) {
			for i := v.MapRange(); i.Next(); {
				z.add(i.Key())
				z.add(i.Value())
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			z.add(v.Field(i))
		}
	case reflect.Interface:
		if !v.IsNil() {
			z.add(v.Elem())
		}
	}
}

// refers is whether a value of t may refer to the heap.
func refers(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.String, reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface:
		return true
	case reflect.Array:
		return refers(t.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			if refers(t.Field(i).Type) {
				return true
			}
		}
	}
	return false
}
