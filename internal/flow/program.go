// ABOUTME: A program written down for the loop: operations in blocks, their operands, and the variables they write.
// ABOUTME: Lowering makes it once from the tree; nothing changes it afterwards.

package flow

import (
	"slices"
	"sort"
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
	opTake                      // the value at position Op.Index of the list that is its operand
	opTurn                      // what the loop variable Op.Index of Op.Step stands for in this turn
	opArm                       // what an arm of `?:`, `||` or the like gives, less what the test before it took away
	opChoice                    // the arms, joined where they meet
	opNow                       // each value of its first operand, or what one of the variables after it has now
	opWrite                     // writes its second operand to its first, which is the target
	opDeclare                   // `my $x`, where nothing is assigned
	opMakeContainer             // an undef that is looked into becomes a reference of Op.Type
	opTest                      // ends a block: the truth of its operand, or what Op.Keep proves of it
	opTurns                     // ends a block: whether the list that is its operand has Op.Index values or more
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
	// Keep is, for a test, what is left of its operand's members where it holds and where it fails; an arm has the one.
	Keep [2]Members

	block blockID
	names stands
	// writes are the variables it writes, and sure is whether it writes the first of them each time it runs.
	writes []varID
	sure   bool
	// hands is whether those are only its operands, which it writes where one is an object with an overload that does.
	hands bool
	// part is whether it may write only a part of one, which makes that a string, and gives back a part of it.
	part bool
	// lends are the variables that code it runs may keep a name for, and write at any later time.
	lends []varID
	runs  runs
}

// runs is what code an operation may run besides its own work, and with it what variables it may write unnamed.
type runs uint8

const (
	runsNothing runs = iota
	runsPlace        // none, but it writes a place that is not known: it may be any variable that was lent
	runsObject       // that of an overload, where an operand may be an object
	runsAny          // any
)

// stands is the variables that a value is another name for, as that of `$c ? $x : $y` is; other is whether it may also
// be one for a variable that was lent, as `$$r` is, glob whether for a glob itself, as `*x` is, part whether for a
// part of a string, as `substr($x, 0, 1)` is, and place whether for an element or a package variable.
type stands struct {
	vars                     []varID
	other, glob, part, place bool
}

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

// body is the program's file or one sub. named is whether it may be called before the code around it has run.
type body struct {
	parent bodyID
	named  bool
	early  bool // perl runs it as it compiles the file, before a `my` that it writes to
}

// scalar is a `my` variable of one value, or a loop's name for others.
type scalar struct {
	name  string
	body  bodyID
	state bool // its value outlives its sub
	// any is whether code that is not followed may change what it reads as at any time, as a tie does.
	any bool

	standsFor []varID // a loop variable: the variables it may be another name for
	elsewhere bool    // and that it may be one for a variable that was lent, by a reference to it
	overInput bool    // and for an element of @ARGV
	part      bool    // and for a part of a string
	absent    bool    // and for nothing, where the list ends in the middle of a turn: a list assignment passes it over
	namedBy   []varID // the loop variables that may be another name for it

	// What finish works out.
	defs    []OpID // the operations that may write it by one of its names, in order
	lentBy  []OpID // in order
	early   bool   // lent, or written, where it may be before any of its own body's operations
	shared  bool   // another body writes it, or it is lent: code that is run may write it
	anytime bool   // and such code may run between any two operations
}

// span is a run of operations: those of a loop, or of a statement that changes a variable twice.
type span struct{ start, end OpID }

// Program is a program as the loop runs it.
type Program struct {
	ops    []Op
	blocks []block
	bodies []body
	vars   []scalar

	loops []span // the outermost loops, in order
	twice map[varID][]span
	runs  []OpID // the operations that may run code or write a place that is not known

	// What the file's text says of the whole of it.
	overloads bool // it has an overload
	anytime   bool // it has code that perl may run between any two operations: a handler, a DESTROY, a tie
	ties      bool // it may tie the array or hash that a reference leads to
	reblesses bool // it may bless what it already has a reference to
	gotos     bool // it has a goto, which may reach any label
	input     bool // it may write @ARGV or %ENV, which else hold strings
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

// finish works out, once all is lowered, which operations write each variable.
func (p *Program) finish() {
	for v := range p.vars {
		for _, w := range p.vars[v].standsFor {
			p.vars[w].namedBy = append(p.vars[w].namedBy, varID(v))
		}
	}
	calledEarly := slices.ContainsFunc(p.ops, func(op Op) bool { return op.Kind == opCall && p.bodies[p.blocks[op.block].body].early })
	for id := range p.ops {
		op := &p.ops[id]
		if op.runs != runsNothing {
			p.runs = append(p.runs, OpID(id))
		}
		b := p.blocks[op.block].body
		writes := op.writes
		if op.Kind != opTurn { // a turn gives its variable another place, and writes nothing to that
			writes = p.aliases(writes)
			op.part = op.part || slices.ContainsFunc(writes, func(v varID) bool { return p.vars[v].part })
		}
		for _, v := range writes {
			x := &p.vars[v]
			x.defs = append(x.defs, OpID(id))
			if b != x.body {
				x.shared = true
				x.anytime = x.anytime || p.bodies[b].early || calledEarly && p.bodies[b].named
			}
		}
		for _, v := range p.aliases(op.lends) {
			x := &p.vars[v]
			x.lentBy = append(x.lentBy, OpID(id))
			x.shared = true
			x.early = x.early || b != x.body
		}
	}
	for v := range p.vars {
		x := &p.vars[v]
		x.anytime = x.anytime || x.shared && p.anytime
		x.any = x.any || p.anytime && len(x.lentBy) > 0
	}
}

// aliases is vs and every variable that shares a place with one of them, vs first.
func (p *Program) aliases(vs []varID) []varID {
	plain := true
	for _, v := range vs {
		plain = plain && len(p.vars[v].standsFor) == 0 && len(p.vars[v].namedBy) == 0
	}
	if plain {
		return vs
	}
	out := slices.Clone(vs)
	add := func(more []varID) {
		for _, v := range more {
			if !slices.Contains(out, v) {
				out = append(out, v)
			}
		}
	}
	for i := 0; i < len(out); i++ {
		add(p.vars[out[i]].standsFor)
	}
	for i := 0; i < len(out); i++ {
		add(p.vars[out[i]].namedBy)
	}
	return out
}

// lent is whether v may have been lent to other code when at runs, an operation of v's own body or of another.
func (p *Program) lent(v varID, at OpID) bool {
	x := &p.vars[v]
	if len(x.lentBy) == 0 {
		return false
	}
	first := x.lentBy[0]
	if p.gotos || x.early || first <= at || p.blocks[p.ops[at].block].body != x.body {
		return true
	}
	i := sort.Search(len(p.loops), func(i int) bool { return p.loops[i].end > at })
	return i < len(p.loops) && p.loops[i].start <= at && first < p.loops[i].end
}

// lastIn is the last of ids that is at least from and before at, or none.
func lastIn(ids []OpID, from, at OpID) OpID {
	i := sort.Search(len(ids), func(i int) bool { return ids[i] >= at })
	if i == 0 || ids[i-1] < from {
		return none
	}
	return ids[i-1]
}
