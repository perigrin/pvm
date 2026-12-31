// ABOUTME: A program written down for the loop: operations in blocks, their operands, and the variables they write.
// ABOUTME: Lowering makes it once from the tree; nothing changes it afterwards.

package flow

import (
	"math"
	"slices"
	"sort"

	"tamarou.com/pvm/internal/types"
)

type (
	// OpID is an operation's place in the program. Those of a block follow each other in the order they run.
	OpID    int32
	blockID int32
	varID   int32
	bodyID  int32
)

const none = -1 // no operation, block or variable

// Context is what an operation is asked for: one value, a list, or nothing.
type Context uint8

const (
	ScalarContext Context = iota
	ListContext
	VoidContext
)

// Kind is what an operation does. The rule of each is in rules.
type Kind uint8

const (
	opNotDone       Kind = iota // what is not lowered yet: any value, and it may write each variable it mentions
	opMade                      // a value of a type that the source alone gives, in Op.Type
	opOperator                  // Op.Name of its operands
	opBuiltin                   // the builtin Op.Name, as CORE.tpm says
	opCall                      // a call of a sub or a method
	opPlace                     // an element, `$$r`, a package variable: the place is picked here
	opList                      // its operands in a row
	opNew                       // a reference to what `[...]`, `{...}`, `sub {...}` or `\` makes, Op.site, of its operands
	opTake                      // the value at position Op.Index of the list that is its operand, or in a list all from there
	opTurn                      // what the loop variable Op.Index of Op.Step stands for in this turn
	opArm                       // what an arm of `?:`, `||` or the like gives, less what the test before it took away
	opChoice                    // the arms, joined where they meet
	opWrite                     // writes its second operand to its first, which is the target
	opFill                      // writes its second operand, a list, to the whole of the array or hash that is its first
	opMake                      // has the elements that its operand names there from now on, with an undef where none was
	opMove                      // the builtin Op.Name, which moves elements of the array or hash that is its first operand
	opDeclare                   // `my $x`, where nothing is assigned
	opMakeContainer             // an undef that is looked into becomes a reference of Op.Type
	opReturn                    // gives its operand back from the sub whose body is Op.Index, for one context or, where that is void, for each
	opFailed                    // where an eval stopped at any of the operations from Op.Index to before Op.Step
	opTest                      // ends a block: the truth of its operand, or what Op.Keep proves of it
	opTurns                     // ends a block: whether the list that is its operand has Op.Index values or more, or Op.in the key Op.key
	opTook                      // a match that succeeded: Op.Type is what each group has from now on
	opPutBack                   // the end of a block: each group has what it had in block Op.Index before operation Op.Step
	opAsk                       // the type of an expression at a point that somebody asked about
)

// Op is one operation.
type Op struct {
	Kind       Kind
	Context    Context
	Name       string
	Args       []Operand
	Start, End int  // its bytes in the source
	Type       Type // what the source alone says of its result
	Index      int
	Step       int
	// Of an operator, Step is 1 where it assigns to its first operand too, which may be undef then.
	//
	// Keep is, for a test, what is left of its operand's members where it holds and where it fails; an arm has the one, and so
	// has a grep that keeps no undef.
	Keep [2]Members

	block blockID
	names stands
	// writes are the variables it writes, and sure is whether it writes the first of them each time it runs.
	writes []varID
	sure   bool
	// part is whether it may write only a part of one, which makes that a string, and gives back a part of it.
	part bool
	// lends are the variables that code it runs may keep a name for, and write at any later time.
	lends []varID
	runs  runs

	// site is the place that it makes, and code the sub that it calls by name.
	site, code varID
	// shares is, for a call `&f;`, the @_ of the sub around it: the one that is called works on the same.
	shares varID
	// shaped is whether the operands of a call are what the prototype of the sub makes of them, and compares what a sort
	// calls: with its two values as arguments only one that has the prototype `$$`.
	shaped   bool
	asCode   bool // a call through its first operand, that takes no name under `strict refs`
	compares comparing
	// declares is what the module of the called sub says of it, and plain whether it has one argument, of one value.
	declares []types.Signature
	mayExit  bool // whether that is a call that may end the program
	fills    bool // or one that may give subs to a package that it is told
	// wants is, for a builtin, what CORE.tpm says that each of its operands is.
	wants []types.Type
	plain bool
	// copied stands in for Args, where the module says that the sub writes none of them.
	copied []Operand
	// Of an opPlace: elem is what it picks, '[' or '{' for an element, '$' for `$$x`, '@' or '%' for a whole array or hash,
	// and 0 for a place that is not known. It is in the array or hash in, where that has a name, and else in what the
	// first operand leads to. An opMade that says how many an array or a hash has names it in in, too. key is its key, and index the place in a list that says, or noIndex.
	elem  byte
	in    varID
	key   keyID
	index int
	// cell is the place whose versions say what it has, and list that of the array it is in, where they are followed.
	cell, list varID
	// onto is what the first operand of a write stands for, by any other name too, and direct is whether it is only that
	// place, which it writes each time. perhaps is whether it may leave the place as it is.
	onto            stands
	direct, perhaps bool
	// loses is whether outside code gets all that it lends.
	loses bool
	// Of a call, method is whether its name is that of a method, or its callee may be, and pkg and within the class and the
	// sub that it stands in. proves is what a test proves of a class.
	method bool
	pkg    varID
	within string
	proves proof
	looks  bool // whether it is of a question, and no part of the program
	// until is where the loop ends that op, the start of a turn, is in.
	until OpID
	// made is, for an opPlace, whether something is to be written there, so that perl makes it where there is none.
	made bool
}

const noIndex = math.MinInt32

// comparing is how a sub gets the two values that a sort has it compare.
type comparing uint8

const (
	byTopics comparing = iota + 1 // as $a and $b
	byArgs
)

// keyID is a key of a hash or an index of an array that the program has as a constant.
type keyID int32

const (
	allKeys keyID = -1 // that of any element
	anyKey  keyID = 0  // one that is not a constant
)

// runs is what code an operation may run besides its own work, and with it what variables it may write unnamed.
type runs uint8

const (
	runsNothing runs = iota
	runsPlace        // none, but it writes a place that is not known: it may be any variable that was lent
	runsObject       // that of an overload, where an operand may be an object
	runsAny          // any
)

// stands is what a value is another name for: variables, as `$c ? $x : $y` is, and places that an opPlace picked, where an
// array or a hash is there for any element of it. other is whether it may be anything that outside code can reach,
// glob whether a glob itself, as `*x` is, and part whether it is a part of a string, as `substr($x, 0, 1)` is.
type stands struct {
	vars              []varID
	refs              []OpID
	taken             []OpID // the arrays that it was taken out of: an argument that was shifted is still the caller's
	other, glob, part bool
}

func (s stands) some() bool { return s.other || len(s.vars)+len(s.refs)+len(s.taken) > 0 }

// Operand is what an operation works on. A `my` variable is read when the operation runs, so it is one of its own; a
// place was picked before, and is the result of an opPlace; so is a name for several variables, of an opChoice.
type Operand struct {
	kind  operandKind
	op    OpID
	v     varID
	fixed *constant
	// start and end are the bytes of the file that say it. One that the source does not write has those of its operation.
	start, end int
}

// valueAt is what the expression with those bytes gave, in block, where the next operation was at: of the operand what is
// of keep, or is, where a test took it apart. One that is lowered more than once is there as often.
type valueAt struct {
	Operand
	block    blockID
	at       OpID
	keep, is Members
}

type operandKind uint8

const (
	resultOf operandKind = iota
	variable
	literal
)

func result(op OpID) Operand { return Operand{op: op} }

// block is operations that run one after another. It is entered over one of its edges, or, where entry is set, from
// outside: the start of a body, or a label that a goto may reach.
type block struct {
	body       bodyID
	start, end OpID // its operations are start <= op < end
	preds      []edge
	entry      bool
}

// edge is a way into a block. test is the operation at the end of from that decides whether it is taken, or none, and
// arm is 0 for the way it takes where it holds, 1 where it fails.
type edge struct {
	from blockID
	test OpID
	arm  uint8
}

const (
	strays   = 2 // the arm by which a call leaves a loop around it
	survives = 3 // and by which a `die` comes back, where code that is not read may have put another sub in its place
)

// body is the program's file or one sub. named is whether it may be called before the code around it has run.
type body struct {
	parent bodyID
	named  bool
	early  bool    // perl runs it as it compiles the file, before a `my` that it writes to
	args   varID   // its @_, where it is a sub that has one
	code   varID   // the place of the sub itself, where it is one
	runs   []OpID  // the operations of it that may run code
	byName varID   // a hash of what its calls give by name, where it has parameters for that
	names  []keyID // of these parameters that have a default
	before int     // how many arguments stand before those
	// compares is how it gets the two values that a sort has it compare, or 0 where that is not known.
	compares comparing
	// takes is how many of its statements name a parameter, taken how many arguments these take, and signed whether they are
	// a signature.
	takes, taken int
	signed       bool
	// byPlace is whether each parameter has the argument at its position: nothing else names @_.
	byPlace bool
	// asks is what its signature asks of a call, or nil where it has none, or one that is not known.
	asks *signature
	// ofClass is whether it is a method of a `class`, which perl gives its $self before its arguments.
	ofClass bool
	// mine stands for the class of what it is called on, while a call of it runs.
	mine varID
}

// cell is a place: a variable, a loop's name for others, what an operation makes, or a path. A path is an element, `$$x`
// or `@$x` where the source has it, and has versions of its own.
type cell struct {
	name   string
	sigil  byte   // '$' for one value, '@', '%', or '&' for a sub
	body   bodyID // that declares it; none where no body does
	global bool   // a package variable
	state  bool   // its value outlives its sub
	rounds bool   // that is so only where code that is not in the file runs the sub again, so that it is undef the first time
	// any is whether code that is not followed may change what it reads as at any time, as a tie does.
	any bool
	// loosely is whether it is put back as it was at the end of a scope, so that any read may have what it ever has.
	loosely bool
	// field is whether it is one of a `class`, which `new` sets before anything reads it, and unset that a DESTROY may find it
	// as it was before that, where `new` dies.
	field, unset bool
	// tied is whether a tie of it is followed, so that a read of it after a test may give something else.
	tied bool
	// given is whether perl calls it, a sub, with objects that are not of the file.
	given bool
	group int   // which group of the last match it is, as $1 is, or 0
	left  varID // what the match leaves there, whatever tests prove of the group; or 0 where it says that itself
	// restored is whether an operation puts it back so. What other names it has stay with the value it had.
	restored bool
	input    bool // @ARGV or %ENV

	self places // it alone

	path
	deps []varID // the paths that start from it, or have it for a key

	codes   []bodyID // of a sub: what has its name
	unknown bool     // and whether something else may
	proto   bool     // whether a prototype changes what it is given
	calls   []string // of an overload: the methods that it stands for
	written bool     // and whether the source writes a sub of that name out,
	empty   bool     // or says it without a body
	imports bool     // or a module may put one there
	argsOf  bodyID   // whose @_ it is, or none
	above   bool     // whether it is the @ISA of a class
	class   *class   // the class that it stands for, as one of value.is
	part    bool     // whether what is written there is put in a part of a string

	// standsFor is what it may be another name for: a loop variable, or what a glob or a refalias gave another place.
	standsFor stands
	renamed   []OpID  // of an array or a hash, the picks of the places that a refalias made elements of it
	aliased   bool    // a package variable whose name may stand for another place, in a loop or by a glob
	topic     bool    // and whether its name is that of a package variable, which other code may use
	overInput bool    // and for an element of @ARGV
	absent    bool    // and for nothing, where the list ends in the middle of a turn: a list assignment passes it over
	namedBy   []varID // the loop variables that may be another name for it

	// What finish works out.
	reads   Members   // of a parameter: what it is only read as, or 0
	defs    []OpID    // the operations that write it by one of its names, in order
	lentBy  []OpID    // in order
	early   bool      // lent, or written, where it may be before any of its own body's operations
	before  bool      // lent, or written, by a named sub, which may be called before the `my`
	shared  bool      // other names or other code may write it
	foreign bool      // it is written in a body that is not its own
	anytime bool      // and such code may run between any two operations
	tracked bool      // it has versions; of a path or a list, else only all that its place has is known
	strikes *[]OpID   // the operations that may write it without its name
	proved  []blockID // the blocks that a test of it leads to
	meets   []blockID // where versions of it meet that its own operations make
	marks   *marks    // those, and where these operations are; worked out when it is first read
}

// path is the way from base, which contains a place or leads to it, to that place. The key is a constant or what the
// variable by has, and kind is as Op.elem.
type path struct {
	base, by varID
	key      keyID
	kind     byte
}

// span is a run of operations: those of a loop, or of a statement that changes a variable twice.
type span struct{ start, end OpID }

// Program is a program as the loop runs it.
type Program struct {
	ops []Op
	// values is what the expressions of the file give, for who asks by position. No rule reads it.
	values []valueAt
	forks  map[node][]Operand // what each reading of a node of several gives
	copies [][2]copied        // each statement that was lowered for each context: for a list, and for one value
	blocks []block
	bodies []body
	vars   []cell // the first two stand for what is not known
	paths  map[path]varID
	keys   map[string]keyID

	loops []span // the outermost loops, in order
	twice map[varID][]span
	// strikes are the operations that may write a place without naming it: one value, an element of an array, one of a
	// hash, or any of them.
	strikes [4][]OpID
	// struckAt is where versions meet that the operations of each make, and struckBy those blocks and where they are, or nil
	// until that is worked out.
	struckAt [4][]blockID
	struckBy [4]*marks
	halt     *halt // stops the work on it
	// work is how much lowering and finish did, in the steps that maxSteps limits.
	work int
	*graph

	// What the file's text says of the whole of it.
	overloads bool // it has an overload
	overlooks bool // and one of a dereference
	fallback  map[string]fallback
	anytime   bool          // it has code that perl may run between any two operations: a handler, a DESTROY, a tie
	ties      bool          // it may tie the array or hash that a reference leads to
	tiesOne   bool          // or a scalar by another name than its own
	tied      bool          // it ties something
	rematches map[OpID]bool // the operations that may run a match, and whether it may be one of their own sub
	strangers bool          // it runs code that is not in the file, and that may bless what it gets
	keyed     bool          // it may tie a hash, which is given a key as it is
	coded     bool          // it has a pattern with code in it, where $_ is what is matched
	required  bool          // it is a module, which other code loads
	repeats   bool          // an empty pattern may match with the one before it, and set its groups
	strays    bool          // it may leave a loop from a sub that is called in it
	gotos     bool          // it has a goto, which may reach any label
	input     bool          // it may write @ARGV or %ENV, which else hold strings
	strict    bool          // a string is no reference
	reblesses bool          // it may bless a pattern that it has a copy of
	open      bool          // outside code may call its subs and write its package variables
	topics    bool          // code uses `$_` where the loop that gives it a value is not known
	handedOn  bool          // something may have a reference to an array or hash whose elements are other places too
	renames   bool          // a refalias made some so
	weakens   bool          // a reference may go where others to the same place do
	unseen    bool          // code that is not read may have methods for any object
	classes   map[string]varID
	methods   map[string]places // the subs of any class by their names there
	most      int               // maxPlaces, but where a test has no limit
	stubs     map[string]bool   // the names that some class has a sub of without a body
	allSubs   places
	anyName   places // the subs that a glob gives a name that is worked out
	anyClass  bool   // what a glob is given is not known: every class may have methods that are not read
	wide      bool   // some class may
	loosened  bool   // an element is put back at the end of a scope, and nobody knows of what
}

func (p *Program) operand(o Operand) stands {
	switch o.kind {
	case variable:
		return stands{vars: []varID{o.v}}
	case resultOf:
		return p.ops[o.op].names
	}
	return stands{}
}

// cellOf is the place whose version o has, or 0.
func (p *Program) cellOf(o Operand) varID {
	switch o.kind {
	case variable:
		return o.v
	case resultOf:
		if op := &p.ops[o.op]; op.Kind == opPlace && op.elem != '@' && op.elem != '%' {
			return op.cell
		}
	}
	return 0
}

// tested are the places that the test op says something of: an element is a position of its array too.
func (p *Program) tested(op *Op, id OpID) []varID {
	if op.Kind != opTest {
		return nil
	}
	v := p.cellOf(op.Args[0])
	if v == 0 || p.vars[v].group > 0 && p.anytime && p.blocks[op.block].body != 0 { // the match may have run again by now
		return nil
	}
	o := op.Args[0]
	if o.kind == variable {
		return []varID{v}
	}
	t := &p.ops[o.op]
	d := lastIn(p.vars[v].defs, o.op, id)
	if d != none && p.ops[d].Kind == opMake && p.ops[d].Args[0].op == o.op { // it is there now, and the same
		d = lastIn(p.vars[v].defs, o.op, d)
	}
	if t.block != op.block || d != none { // the path may lead elsewhere by now
		return nil
	}
	if t.list != 0 && t.index >= 0 {
		return []varID{v, t.list}
	}
	return []varID{v}
}

// The lists in Program.strikes.
const (
	atOne = iota
	atArray
	atHash
	atAny
)

// writesTo is whether op writes to its first operand.
func (op *Op) writesTo() bool {
	return op.Kind == opWrite || op.Kind == opFill || op.Kind == opMove || op.Kind == opMake || op.Kind == opMakeContainer
}

// follow has v tracked, and with it what it starts from: where that is another, v leads elsewhere.
func (p *Program) follow(v varID) {
	for ; v != 0 && !p.vars[v].tracked; v = p.vars[v].base {
		p.vars[v].tracked = true
	}
}

// finish works out, once all is lowered, which operations write each place.
func (p *Program) finish() {
	for v := range p.vars {
		p.vars[v].self = placeOf(varID(v))
		p.vars[0].part = p.vars[0].part || p.vars[v].part // what may lead anywhere may lead there
		for _, w := range p.vars[v].standsFor.vars {
			p.vars[w].namedBy = append(p.vars[w].namedBy, varID(v))
		}
	}
	for more := true; more; { // a loop variable has what its places have, by a tie or a glob that may come later
		more = false
		for v := range p.vars {
			if x := &p.vars[v]; !x.any && p.mayBeAny(x.standsFor) {
				x.any, more = true, true
			}
		}
	}
	p.classify()
	calledEarly := false
	p.handedOn = p.handsOn()
	for i := range p.ops {
		op := &p.ops[i]
		calledEarly = calledEarly || op.Kind == opCall && p.bodies[p.blocks[op.block].body].early
		if op.Kind != opTurn { // a turn gives its variable another place, and writes nothing to that
			op.writes, _ = p.aliases(op.writes)
		}
		if op.writesTo() {
			for _, ref := range p.operand(op.Args[0]).refs {
				p.ops[ref].made = true
			}
			op.onto = p.allNames(p.operand(op.Args[0]))
			if p.aliased(op.onto) { // it may be any place that a reference was taken to
				op.onto.other = true
				op.runs = max(op.runs, runsPlace)
			}
			op.part = op.part || op.onto.part
			o := op.Args[0]
			op.direct = !op.perhaps && o.kind == resultOf && p.ops[o.op].Kind == opPlace && p.ops[o.op].elem != 0
			for _, ref := range op.onto.refs {
				if t := &p.ops[ref]; op.Kind != opFill && op.Kind != opMove || t.elem == '[' || t.elem == '{' {
					p.follow(t.cell)
				} else if op.Kind == opFill && t.elem == '@' {
					p.follow(t.cell)
				}
			}
		}
		if op.Kind == opTest {
			p.follow(p.cellOf(op.Args[0]))
		}
		if op.Kind == opWrite && op.Args[1].kind == resultOf && p.ops[op.Args[1].op].Kind == opNew && p.ops[op.Args[1].op].Name == "[" {
			if v := p.cellOf(op.Args[0]); v != 0 {
				p.follow(p.paths[path{base: v, kind: '@', key: allKeys}])
			}
		}
	}
	p.followCopies()
	for v := range p.vars {
		x := &p.vars[v]
		x.tracked = x.tracked || x.base == 0
		if x.base != 0 && x.tracked {
			if p.loosened || p.weakens || p.anytime || p.ties || p.vars[x.base].argsOf != none ||
				p.overloads && x.by != 0 || p.overlooks && p.vars[x.base].sigil == '$' { // it may be another string, or place, each time
				x.tracked = false
				continue
			}
			p.vars[x.base].deps = append(p.vars[x.base].deps, varID(v))
			if x.by != 0 && x.by != x.base {
				p.vars[x.by].deps = append(p.vars[x.by].deps, varID(v))
			}
		}
	}
	p.readOnly()
	groups := p.matchesRun()
	for i := range p.ops {
		id, op := OpID(i), &p.ops[i]
		b := p.blocks[op.block].body
		if _, ok := p.rematches[id]; ok {
			for _, v := range groups {
				p.defines(id, v)
			}
		}
		def := func(v varID) {
			p.defines(id, v)
			x := &p.vars[v]
			if b != x.body {
				x.shared, x.foreign = true, true
				x.anytime = x.anytime || p.bodies[b].early || calledEarly && p.bodies[b].named
				x.before = x.before || x.body != none && p.namedIn(b, x.body)
				x.early = x.early || x.before
			}
		}
		for _, v := range op.writes {
			def(v)
		}
		for _, ref := range op.onto.refs {
			t := &p.ops[ref]
			if t.in != 0 {
				def(t.in)
			}
			if t.cell != 0 && t.cell != t.in {
				p.defines(id, t.cell)
			}
			if t.list != 0 && t.list != t.in {
				p.defines(id, t.list)
			}
		}
		lent := p.allNames(stands{vars: op.lends})
		for _, ref := range lent.refs { // a loop variable may be an element
			if in := p.ops[ref].in; in != 0 && !slices.Contains(lent.vars, in) {
				lent.vars = append(slices.Clip(lent.vars), in)
			}
		}
		for _, v := range lent.vars {
			x := &p.vars[v]
			x.lentBy = append(x.lentBy, id)
			x.shared = true
			x.early = x.early || b != x.body
			x.before = x.before || b != x.body && x.body != none && p.namedIn(b, x.body)
		}
		p.strike(id, op)
		if op.Kind == opFailed {
			for d := op.Index; d < op.Step; d++ {
				p.again(id, OpID(d))
			}
		}
	}
	for v := range p.vars { // what a path starts from comes before it
		x := &p.vars[v]
		if x.base != 0 {
			x.shared = x.shared || p.vars[x.base].sigil == '$' || p.vars[x.base].shared || p.vars[x.by].shared
		}
		x.loosely = x.loosely || x.restored && (len(x.lentBy)+len(x.namedBy) > 0 || x.aliased || x.standsFor.some() || p.strangers || p.anytime || p.strays)
		x.shared = x.shared || x.global || len(x.standsFor.refs) > 0 || len(x.standsFor.taken) > 0 || x.standsFor.other || x.borrows()
		x.anytime = x.anytime || x.shared && p.anytime
		if x.group > 0 { // it is written by matches alone, and those of other code are its own
			x.shared, x.foreign, x.anytime = false, false, false
		}
		switch {
		case x.kind == '$' || x.base != 0 && (p.renames || p.handedOn && p.vars[x.base].sigil == '$') || len(x.standsFor.refs) > 0 || len(x.standsFor.taken) > 0 || x.standsFor.other || x.borrows():
			x.strikes = &p.strikes[atAny]
		case x.sigil == '@' || x.kind == '[':
			x.strikes = &p.strikes[atArray]
		case x.sigil == '%' || x.kind == '{':
			x.strikes = &p.strikes[atHash]
		default:
			x.strikes = &p.strikes[atOne]
		}
		if y := &p.vars[x.base]; y.base != 0 && y.strikes != x.strikes { // what writes an element of a hash may put another array there
			x.strikes = &p.strikes[atAny]
		}
	}
	p.graph = graphOf(p.blocks)
	for b := range p.blocks {
		for _, e := range p.blocks[b].preds {
			if e.test == none {
				continue
			}
			for _, v := range p.tested(&p.ops[e.test], e.test) {
				p.vars[v].proved = append(p.vars[v].proved, blockID(b))
			}
		}
	}
}

// borrows is whether elements of x may be places that have another name.
func (x *cell) borrows() bool { return x.argsOf != none || len(x.renamed) > 0 }

// handsOn is whether a reference may lead to an array or a hash whose elements are other places.
func (p *Program) handsOn() bool {
	seen := map[varID]bool{}
	var lent stands
	for i := range p.ops {
		for _, v := range p.ops[i].lends {
			if !seen[v] {
				seen[v] = true
				lent.vars = append(lent.vars, v)
			}
		}
	}
	lent = p.allNames(lent)
	return p.renames || slices.ContainsFunc(lent.vars, func(v varID) bool { return p.vars[v].borrows() }) ||
		slices.ContainsFunc(lent.refs, func(ref OpID) bool { return p.vars[p.ops[ref].in].borrows() })
}

// followCopies has a path followed where the same one of a copy of what it starts from is.
func (p *Program) followCopies() {
	of := map[varID]varID{} // one of those that are copies of each other
	first := func(v varID) varID {
		for of[v] != 0 {
			v = of[v]
		}
		return v
	}
	for i := range p.ops {
		if v := p.ops[i].copies(); v != 0 {
			if v, w := first(v), first(p.ops[i].Args[1].v); v != w {
				of[max(v, w)] = min(v, w)
			}
		}
	}
	if len(of) == 0 {
		return
	}
	followed := map[path]bool{}
	for _, does := range []func(varID, path){
		func(v varID, q path) { followed[q] = followed[q] || p.vars[v].tracked },
		func(v varID, q path) {
			if followed[q] {
				p.follow(v)
			}
		},
	} {
		for v := range p.vars {
			if q := p.vars[v].path; q.base != 0 && p.vars[q.base].base == 0 {
				q.base = first(q.base)
				does(varID(v), q)
			}
		}
	}
}

// again has id write what operation d does, by its names and without.
func (p *Program) again(id, d OpID) {
	op := &p.ops[d]
	for _, v := range op.writes {
		p.defines(id, v)
	}
	for _, ref := range op.onto.refs {
		for _, v := range []varID{p.ops[ref].in, p.ops[ref].cell, p.ops[ref].list} {
			if v != 0 {
				p.defines(id, v)
			}
		}
	}
	for k := range p.strikes {
		if ids := p.strikes[k]; lastIn(ids, d, d+1) == d && ids[len(ids)-1] != id {
			p.strikes[k] = append(ids, id)
		}
	}
}

// strike notes which kinds of place op may write without their names.
func (p *Program) strike(id OpID, op *Op) {
	if op.runs >= runsObject {
		b := &p.bodies[p.blocks[op.block].body]
		b.runs = append(b.runs, id)
	}
	var kinds [4]bool
	if op.runs != runsNothing || op.onto.other || len(op.onto.taken) > 0 {
		kinds = [4]bool{true, true, true, true}
	}
	for _, ref := range op.onto.refs {
		if in := p.ops[ref].in; in == 0 && p.handedOn || p.vars[in].borrows() || len(p.vars[in].standsFor.refs) > 0 {
			kinds = [4]bool{true, true, true, true} // it may be a place of any kind
			break
		}
		switch p.ops[ref].elem {
		case '[', '@':
			kinds[atArray], kinds[atAny] = true, true
		case '{', '%':
			kinds[atHash], kinds[atAny] = true, true
		default:
			kinds = [4]bool{true, true, true, true}
		}
	}
	for _, v := range op.writes {
		kinds[atAny] = kinds[atAny] || op.Kind != opTurn && op.Kind != opDeclare && len(p.vars[v].lentBy) > 0 || p.vars[v].global
	}
	for k, does := range kinds {
		if does {
			p.strikes[k] = append(p.strikes[k], id)
		}
	}
}

// defines notes that operation id writes v, and with it what every path from v leads to.
func (p *Program) defines(id OpID, v varID) {
	x := &p.vars[v]
	p.halt.step()
	if p.work++; p.work > maxSteps || len(x.defs) > 0 && x.defs[len(x.defs)-1] == id {
		return
	}
	x.defs = append(x.defs, id)
	if t := &p.ops[id]; t.Kind != opFailed && x.sigil != '$' && x.base == 0 && (t.Kind == opWrite || t.Kind == opMakeContainer || t.Kind == opMake || t.Kind == opMove && t.Name != "$#" && x.sigil == '%') {
		return // an element of it is another
	}
	for _, d := range x.deps {
		p.defines(id, d)
	}
}

// namedIn is whether b is, or is in, a named sub inside of.
func (p *Program) namedIn(b, of bodyID) bool {
	for ; b != of && b != none; b = p.bodies[b].parent {
		if p.bodies[b].named {
			return true
		}
	}
	return false
}

// mayBeAny is whether one of the places s may have any value whatever is written to it.
func (p *Program) mayBeAny(s stands) bool {
	return s.glob || (p.ties || p.tiesOne) && s.some() || p.tied && (s.other || len(s.taken) > 0) ||
		slices.ContainsFunc(s.vars, func(v varID) bool { return p.vars[v].any }) ||
		slices.ContainsFunc(s.refs, func(ref OpID) bool {
			in := p.ops[ref].in
			return p.vars[in].any && in != 0 || p.tied && (in == 0 || p.vars[in].borrows())
		})
}

// allNames is s with what the loop variables in it stand for.
func (p *Program) allNames(s stands) stands {
	vars, through := p.aliases(s.vars)
	s.vars, s.taken, s.refs = vars, slices.Clip(s.taken), slices.Clip(s.refs)
	own := len(s.refs)
	for i, v := range s.vars {
		f := p.vars[v].standsFor
		s.taken = append(s.taken, f.taken...)
		s.refs = append(s.refs, f.refs...)
		s.other, s.part = s.other || f.other, s.part || f.part && i < through // a write of the whole is none of a part
		p.halt.step()
		if p.work += len(f.refs) + len(f.taken); p.work > maxSteps {
			break
		}
	}
	if len(s.refs) > own { // then it is a copy
		slices.Sort(s.refs)
		s.refs = slices.Compact(s.refs)
	}
	return s
}

// aliased is whether s has a package variable whose name may be that of another place, or is in one.
func (p *Program) aliased(s stands) bool {
	return slices.ContainsFunc(s.vars, func(v varID) bool { return p.vars[v].aliased }) ||
		slices.ContainsFunc(s.refs, func(ref OpID) bool { return p.vars[p.ops[ref].in].aliased })
}

// aliases is vs and every variable that shares a place with one of them: vs first, then what those stand for, which
// ends at the number given.
func (p *Program) aliases(vs []varID) ([]varID, int) {
	plain := true
	for _, v := range vs {
		plain = plain && len(p.vars[v].standsFor.vars) == 0 && len(p.vars[v].namedBy) == 0
	}
	if plain {
		return vs, len(vs)
	}
	out, seen := []varID(nil), map[varID]bool{}
	add := func(more []varID) {
		for _, v := range more {
			p.halt.step()
			if p.work++; p.work <= maxSteps && !seen[v] { // past that nobody reads the types
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	add(vs)
	for i := 0; i < len(out); i++ {
		add(p.vars[out[i]].standsFor.vars)
	}
	through := len(out)
	for i := 0; i < len(out); i++ {
		add(p.vars[out[i]].namedBy)
	}
	return out, through
}

// lent is whether v may have been lent to other code when at runs, an operation of v's own body or of another.
func (p *Program) lent(v varID, at OpID) bool {
	x := &p.vars[v]
	if x.global || x.body == none || x.topic {
		return true
	}
	if len(x.lentBy) == 0 {
		return false
	}
	first := x.lentBy[0]
	if p.gotos || x.early || x.state || first <= at || p.blocks[p.ops[at].block].body != x.body {
		return true
	}
	end, ok := p.loopOf(at)
	return ok && first < end
}

// loopOf is where the outermost loop with operation at in it ends.
func (p *Program) loopOf(at OpID) (end OpID, ok bool) {
	i := sort.Search(len(p.loops), func(i int) bool { return p.loops[i].end > at })
	if i < len(p.loops) && p.loops[i].start <= at {
		return p.loops[i].end, true
	}
	return 0, false
}

// mayRepeat is whether operation at, of v's own body, may run a second time with the same v.
func (p *Program) mayRepeat(v varID, at OpID) bool {
	x := &p.vars[v]
	_, ok := p.loopOf(at)
	return ok || p.gotos || x.early || x.state || p.blocks[p.ops[at].block].body != x.body
}

// reaches is whether operation id, or any before it in its block, may write v without naming it. It costs less than to ask
// what they write there, and no fact.
func (p *Program) reaches(id OpID, v varID) bool {
	x := &p.vars[v]
	id = min(id, OpID(len(p.ops)-1))
	return x.foreign || x.state || x.base != 0 || x.body == none || x.argsOf != none || x.strikes == &p.strikes[atAny] || p.lent(v, id)
}

// lastIn is the last of ids that is at least from and before at, or none.
func lastIn(ids []OpID, from, at OpID) OpID {
	i := sort.Search(len(ids), func(i int) bool { return ids[i] >= at })
	if i == 0 || ids[i-1] < from {
		return none
	}
	return ids[i-1]
}
