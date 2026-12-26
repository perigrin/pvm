// ABOUTME: Symbol table for the PSC type inference engine.
// ABOUTME: Defines Symbol, Scope and SymbolTable, which pass 1 fills and pass 2 narrows.

package infer

import (
	"cmp"
	"fmt"
	"maps"
	"strings"

	"tamarou.com/pvm/internal/types"
)

// SymbolKind distinguishes the syntactic role of a declared name.
type SymbolKind int

const (
	SymVariable   SymbolKind = iota // Lexical variable: $x, @arr, %hash
	SymSubroutine                   // Named subroutine: sub foo { ... }
	SymPackage                      // Package namespace: package Foo;
	SymMethod                       // Method: sub in an OO context (future)
)

// Symbol records a single declared name together with its inferred type,
// syntactic role, and source location.
type Symbol struct {
	Name       string
	Type       types.Type
	ReturnType types.Type   // Inferred return type (subroutines only, zero = unknown)
	ParamTypes []types.Type // Inferred parameter types (subroutines only, positional)
	ParamNames []string     // Parameter variable names (subroutines only, positional)
	ClassType  string       // Class name for object variables (e.g. "Foo" for Foo->new())

	// ElemType is the type of an ELEMENT of an aggregate — the join of the
	// values it was seen to hold. Reading `$n[0]` yields this rather than the
	// sigil default, which is Scalar and says almost nothing.
	//
	// It is the join because an index selects one of the elements and PSC
	// does not evaluate indices: `my @m = (1, "s")` holds an Int and a Str,
	// and a read is whichever the index picks. Zero means no element type is
	// known, and a read then falls back to Scalar rather than guessing.
	ElemType types.Type

	// KeyTypes is, for a hash filled from key/value literals, the type of
	// the value under each constant key: `{count => 1, values => [2]}`
	// holds an Int under count. A read under one of these keys yields its
	// type rather than ElemType, the join of every value. Nil when no
	// literal filled the hash.
	KeyTypes  map[string]types.Type
	Kind      SymbolKind
	StartByte uint32
	EndByte   uint32
	// decl is the id of the declaration StartByte and EndByte are the span
	// of, so a symbol Reanalyze replays takes its span from the edited tree
	// rather than computing one; nil when it has no span. It is the id of
	// whichever tree the walk read, so the table is bound to none.
	decl any
	// proto is a lexical sub's prototype, parens included, "" where it has none, parens whether it is written in
	// parentheses after the name, and body whether it has its body yet.
	proto  string
	parens bool
	body   bool
	// our is the qualified name of the package's sub an `our sub` names, "" for any other symbol.
	our string
	// written is a sub's name as its declaration writes it: `f` of `package P; sub f`, and of `my sub f`.
	written string
	// was is the declaration of the same lexical sub this one completes, which holds until its body ends.
	was *Symbol

	// PossibleUndef carries a declared call's own possible-undef mark
	// (markPossibleUndef, calls.go) onto the variable its result was
	// assigned to, so a later read of the variable -- not only the call
	// expression itself -- still answers WarnPossibleUndef's default
	// silence (perigrin, 2026-10-20): `my $class = blessed($self); ...
	// bless({...}, $class)` silences the same way `bless({...},
	// blessed($self))` does. Set or cleared on every assignment
	// (narrow, ops.go), so a variable reassigned from an ordinary value
	// loses a stale mark from an earlier one.
	PossibleUndef bool
	// undefAt is 1 + the byte where the variable, or the sub's return, was given the undef it may hold, 0 where that is
	// not known or the undef is only possible.
	undefAt int
	// earlierTurn marks an undef from before the loop being walked, which a turn before may have replaced, as enterLoop
	// says: it is one more than the place of the loop's body, as place says, 0 for no mark.
	earlierTurn int
	// number is whether the variable holds what perl made as a number, `5` and not "5": the bit operators read the two
	// apart, and Type does not, since a guard gives a string of digits an Int. UpdateType clears it.
	number bool
	// carried marks a variable of a loop that runs forever whose value a turn before may have left, as carry says.
	carried bool
	// opened is the type the variable was last given where code out of sight may have replaced its undef since: Type is then
	// Scalar for the rest of the walk, and settleOpened puts opened back for the outline. It is Unknown otherwise.
	opened types.Type

	// list is what a sub AnalyzeNode read gives in list context, where ReturnType is what it gives in scalar context.
	list listReturn
}

// packageKey starts the name a scope holds AnalyzeNode's symbol of a package by: `package Foo::f` and `sub Foo::f`, which
// it holds by its qualified name, are two symbols.
const packageKey = "package "

// Scope is a single lexical scope that may refer back to its enclosing parent.
// children holds every scope created by EnterScope while this scope was current,
// enabling AllSymbols to traverse the full scope tree after analysis is complete.
type Scope struct {
	Name     string
	parent   *Scope
	children []*Scope
	symbols  map[string]Symbol
	// open is whether the scope is on the current chain: entered or
	// re-entered, and not yet exited; depth is its distance from the root
	// there.
	open  bool
	depth int
	// unreached is whether a statement in the scope always exits, so the
	// code past it never runs: Unreached opened a frame there, which
	// ExitScope undoes.
	unreached bool
}

// SymbolTable tracks the full lexical scope chain.  The current scope is the
// innermost active scope; its ancestors are reached through each scope's parent.
type SymbolTable struct {
	root    *Scope
	current *Scope
	// blockScopes is the scope pass 1 made for each block, keyed by the
	// block's id, which pass 2 re-enters as it walks the block.
	blockScopes map[any]*Scope
	// frames is a stack of open PushFrame spans. update, Delete and
	// ClearElementShadows each record, in the innermost open frame, the
	// first touch of each name -- so PopFrame can hand back exactly the
	// names a span mutated, without a Lookup sweep over every name it
	// merely might have touched (the root cause of I10's cubic nested
	// ternary). PopFrame passes what it held on to the frame around it,
	// so a touch costs the same however many frames are open (V5).
	frames []frame
	// holders is, for each name, the open scopes that hold it, outermost
	// first, so the innermost is found without walking the chain: a chain
	// of guards nests a scope at every level, and a walk per lookup per
	// level made a long one quadratic (V5).
	holders map[string][]*Scope
	// unreached counts the open scopes Unreached marked, and hoisted is
	// what a named sub's declaration in one of them left each name it
	// touched, as Hoist says.
	unreached int
	hoisted   map[scopedName]Symbol
	// logs is, innermost last, for each open StartLog span what each name written in it was before, declarations included,
	// which no frame records.
	logs []map[scopedName]entry
	// replaced is each declaration another of its name in its scope replaced, as `my $x; my $x` has one, for Outline.
	replaced []Symbol
}

// entry is what a scope holds for a name, and whether it holds one.
type entry struct {
	Symbol
	held bool
}

// entry is what the scope n names holds for it now.
func (st *SymbolTable) entry(n scopedName) entry {
	sym, held := n.scope.symbols[n.name]
	return entry{sym, held}
}

// log notes, in the innermost open log, what n is before its first write there.
func (st *SymbolTable) log(n scopedName) {
	if k := len(st.logs); k > 0 {
		if _, seen := st.logs[k-1][n]; !seen {
			st.logs[k-1][n] = st.entry(n)
		}
	}
}

// StartLog starts noting what each name written from here on was before, declarations included, until EndLog.
func (st *SymbolTable) StartLog() { st.logs = append(st.logs, map[scopedName]entry{}) }

// EndLog closes the innermost log and returns it. What it notes the log around it notes too.
func (st *SymbolTable) EndLog() map[scopedName]entry {
	k := len(st.logs) - 1
	l := st.logs[k]
	st.logs = st.logs[:k]
	if k > 0 {
		for n, was := range l {
			if _, seen := st.logs[k-1][n]; !seen {
				st.logs[k-1][n] = was
			}
		}
	}
	return l
}

// PutBack makes each name of log in an open scope what it was before, as if nothing had written it.
func (st *SymbolTable) PutBack(log map[scopedName]entry) {
	for n, was := range log {
		if !n.scope.open {
			continue
		}
		if was.held {
			st.put(n, was.Symbol)
		} else if _, held := n.scope.symbols[n.name]; held {
			st.drop(n)
		}
	}
}

// put writes sym as n's value in the scope n names, adding the scope to
// the name's holders when it did not hold the name. It records no touch:
// with a frame's before value, it is how a caller (UndoFrame, and branch,
// flow.go) fully reverts a touch rather than joining the old and new
// values the way walkJoined and loop (flow.go) do.
func (st *SymbolTable) put(n scopedName, sym Symbol) {
	st.log(n)
	if _, held := n.scope.symbols[n.name]; !held && n.scope.open {
		h := st.holders[n.name]
		i := len(h)
		for i > 0 && h[i-1].depth > n.scope.depth {
			i--
		}
		st.holders[n.name] = append(h[:i], append([]*Scope{n.scope}, h[i:]...)...)
	}
	if was := n.scope.symbols[n.name]; was.EndByte > 0 && was.StartByte != sym.StartByte {
		st.replaced = append(st.replaced, was)
	}
	n.scope.symbols[n.name] = sym
}

// drop deletes n from the scope n names, and the scope from the name's
// holders.
func (st *SymbolTable) drop(n scopedName) {
	st.log(n)
	delete(n.scope.symbols, n.name)
	h := st.holders[n.name]
	for i := len(h) - 1; i >= 0; i-- {
		if h[i] == n.scope {
			st.holders[n.name] = append(h[:i], h[i+1:]...)
			return
		}
	}
}

// frame is one open PushFrame span's touches: each name's value from
// just before its first touch in the span, keyed by the scope that held
// it. Element guard shadows ("$a[0]", flow.go's guardVarName) are kept
// apart from every other name: callers drop them or put them back but
// never join them, and a write that clears an array's shadows touches
// one per guard around it, which a caller joining the rest should not
// have to step over at every level of a chain (V5).
type frame struct {
	vars, elems map[scopedName]Symbol
}

// PushFrame starts recording every name an update, Delete or
// ClearElementShadows call touches from here on, until the matching
// PopFrame.
func (st *SymbolTable) PushFrame() {
	st.frames = append(st.frames, frame{map[scopedName]Symbol{}, map[scopedName]Symbol{}})
}

// Touched is every name but an element guard shadow the innermost open
// span has touched so far, keyed by the scope that held it, each mapped
// to its value from just before that first touch. A caller reads it
// before PopFrame, which may hand the map on to the span around it.
func (st *SymbolTable) Touched() map[scopedName]Symbol {
	return st.frames[len(st.frames)-1].vars
}

// TouchedElems is every element guard shadow the innermost open span has
// touched so far, as Touched says.
func (st *SymbolTable) TouchedElems() map[scopedName]Symbol {
	return st.frames[len(st.frames)-1].elems
}

// PopFrame closes the span the matching PushFrame started. Each name it
// touched is also a touch of the span around it, as merged says.
func (st *SymbolTable) PopFrame() {
	f := st.frames[len(st.frames)-1]
	st.frames = st.frames[:len(st.frames)-1]
	if len(st.frames) == 0 {
		return
	}
	parent := &st.frames[len(st.frames)-1]
	parent.vars = merged(f.vars, parent.vars)
	parent.elems = merged(f.elems, parent.elems)
}

// merged is parent with child's touches added, keeping parent's own
// earlier first touch of a name where it has one: nothing ran in it while
// the child span was open. The smaller of the two maps is merged into the
// larger, so a touch deep in a long chain of nested spans is copied a
// logarithmic number of times on its way out, not once per span (V5).
func merged(child, parent map[scopedName]Symbol) map[scopedName]Symbol {
	if len(child) > len(parent) {
		maps.Copy(child, parent)
		return child
	}
	for n, before := range child {
		if _, seen := parent[n]; !seen {
			parent[n] = before
		}
	}
	return parent
}

// UndoFrame closes the span the matching PushFrame started and puts back
// every name touched during it. A span undone this way changed nothing,
// so the span around it is not told of its touches: passing them on
// would only grow every enclosing frame by touches that no longer matter
// (V5).
func (st *SymbolTable) UndoFrame() {
	f := st.frames[len(st.frames)-1]
	st.frames = st.frames[:len(st.frames)-1]
	for _, touched := range []map[scopedName]Symbol{f.vars, f.elems} {
		for n, before := range touched {
			st.put(n, before)
		}
	}
}

// UndoFrameButSubs is UndoFrame, but for the subs the span declared, which it keeps and tells the span around it of.
func (st *SymbolTable) UndoFrameButSubs() {
	subs := map[scopedName]Symbol{}
	for n := range st.Touched() {
		if sym := n.scope.symbols[n.name]; sym.Kind == SymSubroutine {
			subs[n] = sym
		}
	}
	st.UndoFrame()
	for n, sym := range subs {
		st.set(n, sym)
	}
}

// UndoFrameIn is UndoFrame for the touches outside inner: a name inner or a
// scope under it holds keeps what the span gave it. A sub's body is walked in
// a span of its own so that what it does to the variables around it is not
// kept where it is written, while its own variables keep their types.
func (st *SymbolTable) UndoFrameIn(inner *Scope) {
	f := st.frames[len(st.frames)-1]
	st.frames = st.frames[:len(st.frames)-1]
	for _, touched := range []map[scopedName]Symbol{f.vars, f.elems} {
		for n, before := range touched {
			if !n.scope.within(inner) {
				st.put(n, before)
			}
		}
	}
}

// within reports whether s is inner or a scope under it.
func (s *Scope) within(inner *Scope) bool {
	for ; s != nil; s = s.parent {
		if s == inner {
			return true
		}
	}
	return false
}

// recordFrame notes, in the innermost open frame, that name in scope is
// about to be changed from before -- unless some earlier touch in that
// frame already recorded it, since a frame's value is what name held when
// the frame started, not after whatever touched it most recently inside
// it.
func (st *SymbolTable) recordFrame(scope *Scope, name string, before Symbol) {
	if len(st.frames) == 0 {
		return
	}
	f := st.frames[len(st.frames)-1].vars
	if strings.Contains(name, "[") {
		f = st.frames[len(st.frames)-1].elems
	}
	n := scopedName{scope, name}
	if _, seen := f[n]; !seen {
		f[n] = before
	}
}

// NewSymbolTable creates a fresh symbol table rooted at the implicit "main"
// package scope.
func NewSymbolTable() *SymbolTable {
	root := &Scope{
		Name:    "main",
		parent:  nil,
		symbols: make(map[string]Symbol),
		open:    true,
	}
	return &SymbolTable{root: root, current: root, blockScopes: map[any]*Scope{}, holders: map[string][]*Scope{}}
}

// Define adds sym to the current (innermost) scope, overwriting any
// same-named symbol already in this scope.
func (st *SymbolTable) Define(sym Symbol) {
	st.put(scopedName{st.current, sym.Name}, sym)
}

// Shadow records what name holds now in a scope of its own under the current one, already left, so AllSymbols has it
// once the walk has put name back. No lookup made by the walk finds it. A name no scope holds, "" too, is a no-op.
func (st *SymbolTable) Shadow(name string) {
	if sym, ok := st.Lookup(name); ok {
		st.shadow(sym)
	}
}

// shadow records sym as Shadow does.
func (st *SymbolTable) shadow(sym Symbol) {
	st.current.children = append(st.current.children,
		&Scope{Name: "guard", parent: st.current, symbols: map[string]Symbol{sym.Name: sym}})
}

// Lookup searches the current scope and each ancestor for name, returning the
// first match found.  The inner-most definition wins (shadowing).
func (st *SymbolTable) Lookup(name string) (Symbol, bool) {
	if s := st.scopeOf(name); s != nil {
		return s.symbols[name], true
	}
	return Symbol{}, false
}

// EnterScope pushes a new child scope onto the scope stack and makes it
// current.  The child is appended to the parent's children slice so that
// AllSymbols can traverse the full scope tree later.
func (st *SymbolTable) EnterScope(name string) {
	child := &Scope{
		Name:    name,
		parent:  st.current,
		symbols: make(map[string]Symbol),
		open:    true,
		depth:   st.current.depth + 1,
	}
	st.current.children = append(st.current.children, child)
	st.current = child
}

// Reenter makes s, a scope pass 1 made, current again, as a child of the
// scope current now: a lookup in s then reaches what pass 2 defined
// around it, a guard's shadows or a loop variable, before the scopes that
// enclose it. ExitScope leaves it.
func (st *SymbolTable) Reenter(s *Scope) {
	s.parent = st.current
	s.open = true
	s.depth = st.current.depth + 1
	st.current = s
	for name := range s.symbols {
		st.holders[name] = append(st.holders[name], s)
	}
}

// scopeOf is the innermost scope on the current chain that holds name,
// or nil.
//
// An element guard shadow, `$r[0]` (flow.go's guardVarName), speaks for
// the @r its scope sees: a `my @r` in a scope nested inside it declares
// another array, whose elements the shadow says nothing of, so there it
// is hidden. perl 5.42 dies "Can't bless non-reference value" on `my @r
// = ({}); if (ref $r[0]) { my @r = (undef); bless $r[0], "Foo" }`.
func (st *SymbolTable) scopeOf(name string) *Scope {
	h := st.holders[name]
	if len(h) == 0 {
		return nil
	}
	s := h[len(h)-1]
	if array, _, ok := strings.Cut(name, "["); ok && strings.HasPrefix(array, "$") {
		if a := st.holders["@"+array[1:]]; len(a) > 0 && a[len(a)-1].depth > s.depth {
			return nil
		}
	}
	return s
}

// inScope reports whether s is on the current chain: the current scope or
// one that encloses it.
func (st *SymbolTable) inScope(s *Scope) bool {
	return s.open
}

// Unreached marks the rest of the current scope as code that never runs,
// past a statement that always exits: what it changes is put back when
// the scope is exited, for it never happens on a path that leaves the
// scope. perl 5.42 dies "Can't bless non-reference value" on `my $y =
// undef; eval { die 'x'; my $q = $y->{k} }; bless $y, 'Foo'`. Nothing
// leaves the root scope, which is never exited, so it is not marked.
func (st *SymbolTable) Unreached() {
	if st.current.parent != nil && !st.current.unreached {
		st.current.unreached = true
		st.unreached++
		st.PushFrame()
	}
}

// Hoist starts a named sub's declaration and returns the func that ends
// it. perl defines a named sub at compile time, wherever it is written,
// so what its declaration does to a name around it -- the write-widening
// and return type decl (infer.go) records -- survives an unreached
// scope's undo: ExitScope puts it back. perl 5.42 prints ok for `my $p =
// undef; eval { die "x"; sub w { $p = {} } }; w(); bless $p, "Foo";
// print "ok\n"`.
func (st *SymbolTable) Hoist() func() {
	if st.unreached == 0 {
		return func() {}
	}
	st.PushFrame()
	return func() {
		if st.hoisted == nil {
			st.hoisted = map[scopedName]Symbol{}
		}
		for n := range st.Touched() {
			if sym, ok := n.scope.symbols[n.name]; ok && n.scope.open {
				st.hoisted[n] = sym
			}
		}
		st.PopFrame()
	}
}

// ExitScope pops the current scope back to its parent, undoing what the
// scope changed past a statement that always exits, as Unreached says,
// all but what a named sub's declaration did, as Hoist says. Calling
// ExitScope on the root scope is a no-op to avoid panics from unbalanced
// enter/exit pairs.
func (st *SymbolTable) ExitScope() {
	if st.current.parent != nil {
		undone := st.current.unreached
		if undone {
			st.current.unreached = false
			st.unreached--
			st.UndoFrame()
		}
		for name := range st.current.symbols {
			h := st.holders[name]
			if len(h) == 0 || h[len(h)-1] != st.current {
				panic(fmt.Sprintf("symbol table: the scope being exited holds %s, but is not the innermost scope its holders list", name))
			}
			st.holders[name] = h[:len(h)-1]
		}
		st.current.open = false
		st.current = st.current.parent
		if undone {
			st.rehoist()
		}
	}
}

// rehoist puts back, past an unreached scope's undo, what each named
// sub's declaration in one left a name still in scope, as Hoist says,
// and forgets it all once no unreached scope is open.
func (st *SymbolTable) rehoist() {
	for n, sym := range st.hoisted {
		if n.scope.open {
			st.set(n, sym)
		}
	}
	if st.unreached == 0 {
		st.hoisted = nil
	}
}

// AllSymbols returns every symbol defined across all scopes in the symbol
// table by recursively walking the scope tree from the root.  The order of
// symbols within a scope is not guaranteed (map iteration), and scopes are
// visited depth-first (parent before children).
func (st *SymbolTable) AllSymbols() []Symbol {
	var result []Symbol
	var walk func(s *Scope)
	walk = func(s *Scope) {
		for _, sym := range s.symbols {
			result = append(result, sym)
		}
		for _, child := range s.children {
			walk(child)
		}
	}
	walk(st.root)
	return result
}

// LookupAll searches every scope in the symbol table tree for name, returning
// the first match found via a depth-first walk from the root. Unlike Lookup,
// which only searches the current scope chain upward, LookupAll also finds
// symbols defined in child scopes that are no longer current — for example,
// symbols inside subroutine bodies after analysis has completed and current
// has returned to root. AnalyzeNode's symbols of a sub of main and of a package
// are found by the name they show, `foo` and `Foo`.
func (st *SymbolTable) LookupAll(name string) (Symbol, bool) {
	var found Symbol
	var ok bool
	var walk func(s *Scope)
	walk = func(s *Scope) {
		if ok {
			return
		}
		if sym, exists := s.symbols[name]; exists {
			found = sym
			ok = true
			return
		}
		for _, child := range s.children {
			walk(child)
		}
	}
	walk(st.root)
	for _, key := range []string{"main::" + name, packageKey + name} {
		if !ok {
			name = key
			walk(st.root)
		}
	}
	return found, ok
}

// update walks the scope chain from the current scope to root, looking for
// the first scope that contains name. If found, it runs f on the symbol,
// writes it back, and returns true; every Update* method below is this walk
// with f setting the one field it owns. If no scope contains name, it
// returns false and f never runs.
func (st *SymbolTable) update(name string, f func(*Symbol)) bool {
	s := st.scopeOf(name)
	if s == nil {
		return false
	}
	sym := s.symbols[name]
	f(&sym)
	st.set(scopedName{s, name}, sym)
	return true
}

// set writes sym as n's value in the scope n names, recording the touch
// as update does: for a caller that already holds the scope, and so need
// not walk the chain to find it again.
func (st *SymbolTable) set(n scopedName, sym Symbol) {
	st.recordFrame(n.scope, n.name, n.scope.symbols[n.name])
	st.put(n, sym)
}

// remove deletes n from the scope n names, recording the touch as Delete
// does, for a caller that already holds the scope.
func (st *SymbolTable) remove(n scopedName) {
	if sym, ok := n.scope.symbols[n.name]; ok {
		st.recordFrame(n.scope, n.name, sym)
		st.drop(n)
	}
}

// UpdateType walks the scope chain from the current scope to root, looking
// for the first scope that contains name.  If found, it updates the symbol's
// Type to typ and returns true.  If no scope contains name, it returns false.
func (st *SymbolTable) UpdateType(name string, typ types.Type) bool {
	return st.update(name, func(sym *Symbol) { sym.Type, sym.opened, sym.number = typ, types.Unknown, false })
}

// UpdateElemType records the element type of an aggregate, joining it with
// whatever was already known.
//
// Joining rather than replacing is what makes a container filled from several
// places come out right: each assignment contributes an arm, and the element
// type is the merge of all of them.
func (st *SymbolTable) UpdateElemType(name string, typ types.Type) bool {
	return st.update(name, func(sym *Symbol) { sym.ElemType = types.Join(sym.ElemType, typ) })
}

// UpdateKeyTypes joins keys, a key/value literal's value type under each
// constant key, into the KeyTypes of the first scope's name, as
// UpdateElemType joins an element type. A key only one literal gave keeps
// that literal's type.
func (st *SymbolTable) UpdateKeyTypes(name string, keys map[string]types.Type) bool {
	return st.update(name, func(sym *Symbol) {
		joined := make(map[string]types.Type, len(sym.KeyTypes)+len(keys))
		for k, t := range sym.KeyTypes {
			joined[k] = t
		}
		for k, t := range keys {
			joined[k] = types.Join(joined[k], t)
		}
		sym.KeyTypes = joined
	})
}

// UpdateReturnType walks the scope chain from the current scope to root,
// looking for the first scope that contains name. If found, it updates the
// symbol's ReturnType to typ and returns true. Used to store inferred
// subroutine return types after analyzing the sub body.
func (st *SymbolTable) UpdateReturnType(name string, typ types.Type) bool {
	return st.update(name, func(sym *Symbol) { sym.ReturnType = typ })
}

// UpdateParamTypes walks the scope chain from the current scope to root,
// looking for the first scope that contains name. If found, it updates the
// symbol's ParamTypes and ParamNames and returns true. Used to store inferred
// subroutine parameter types after analyzing the sub body.
func (st *SymbolTable) UpdateParamTypes(name string, paramNames []string, paramTypes []types.Type) bool {
	return st.update(name, func(sym *Symbol) {
		sym.ParamNames = paramNames
		sym.ParamTypes = paramTypes
	})
}

// UpdateClassType walks the scope chain from the current scope to root,
// looking for the first scope that contains name. If found, it updates the
// symbol's ClassType to className and returns true. Used to store the class
// name inferred from constructor calls like Foo->new().
func (st *SymbolTable) UpdateClassType(name string, className string) bool {
	return st.update(name, func(sym *Symbol) { sym.ClassType = className })
}

// updateNumber sets the number mark of the symbol name.
func (st *SymbolTable) updateNumber(name string, v bool) {
	st.update(name, func(sym *Symbol) { sym.number = v })
}

// settleOpened gives each variable of s and the scopes in it that is still open the type it was last given.
func (s *Scope) settleOpened() {
	for name, sym := range s.symbols {
		if sym.opened != types.Unknown {
			sym.Type, sym.opened = sym.opened, types.Unknown
			s.symbols[name] = sym
		}
	}
	for _, c := range s.children {
		c.settleOpened()
	}
}

// joinUndef joins what s says of its undef into what sym says: one that a path certainly gives is no less so where another
// path gives a possible one.
func (sym *Symbol) joinUndef(s Symbol) {
	if sym.opened != s.opened {
		sym.opened = types.Unknown
	}
	sym.undefAt = cmp.Or(sym.undefAt, s.undefAt)
	sym.PossibleUndef = (sym.PossibleUndef || s.PossibleUndef) && sym.undefAt == 0
}

// UpdatePossibleUndef walks the scope chain from the current scope to root,
// looking for the first scope that contains name. If found, it updates the
// symbol's PossibleUndef to v and returns true.
func (st *SymbolTable) UpdatePossibleUndef(name string, v bool) bool {
	return st.update(name, func(sym *Symbol) { sym.PossibleUndef, sym.earlierTurn, sym.carried = v, 0, false })
}

// endTurn takes the mark of an earlier turn off name, whose undef is certain from here on.
func (st *SymbolTable) endTurn(name string) {
	st.update(name, func(sym *Symbol) { sym.earlierTurn = 0 })
}

// Delete removes name from the first scope on the current chain that holds
// it. A name no scope on the chain holds is a no-op.
func (st *SymbolTable) Delete(name string) {
	if s := st.scopeOf(name); s != nil {
		st.remove(scopedName{s, name})
	}
}

// ClearElementShadows drops every $name[N] shadow guardShadows defined for
// the array named name (flow.go's guardVarName), from every scope on the
// current chain: a shift, a splice, an element write or a whole-array
// write moves or replaces what sits at each index, so a guard's shadow
// from before it no longer answers for what a read finds there after it.
func (st *SymbolTable) ClearElementShadows(name string) {
	prefix := "$" + name + "["
	for s := st.current; s != nil; s = s.parent {
		for k, sym := range s.symbols {
			if strings.HasPrefix(k, prefix) {
				st.recordFrame(s, k, sym)
				st.drop(scopedName{s, k})
			}
		}
	}
}

// CurrentPackage returns the name of the nearest ancestor scope (inclusive)
// that was created by a package declaration, or "main" if none is found.
func (st *SymbolTable) CurrentPackage() string {
	for s := st.current; s != nil; s = s.parent {
		if s.parent == nil {
			// The root is always the implicit package scope
			return s.Name
		}
	}
	return "main"
}

// scopedName is a variable as the scope that declares it holds it.
type scopedName struct {
	scope *Scope
	name  string
}
