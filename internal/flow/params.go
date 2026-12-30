// ABOUTME: Which parameters a sub only reads as a number, or only as a string, by all that its text does with them.
// ABOUTME: Such a parameter has the type that it is read as, whatever the calls pass.

package flow

import (
	"regexp"
	"slices"
)

const (
	asNumbers = Num | Inf | NaN
	asStrings = Str
	asItIs    = everything // something takes the value itself
)

var (
	shiftsOne = regexp.MustCompile(`^shift\b\s*(?:@_|\(\s*(?:@_)?\s*\))?\s*(?:$|//|\|\|)`)
	oneMine   = regexp.MustCompile(`^my\s*\$\w+$`)
	someMine  = regexp.MustCompile(`^my\s*\(`)
)

// noPosition is that of a parameter that is not known by one.
const noPosition = 1 << 20

// gives notes that the last operation, where it writes a variable, gives a parameter the argument at position at, and
// whether a default looks at that argument itself.
func (l *lowerer) gives(at int, tested bool) {
	if op := &l.ops[len(l.ops)-1]; op.Kind == opWrite && op.Args[0].kind == variable {
		op.Index = at + 1
		if tested {
			op.Step = 1
		}
	}
}

// takes is the position of the first argument that `to = from` takes from @_, where it is one of the statements by which
// a sub names its parameters, and whether it takes all that follow.
func (l *lowerer) takes(to, from string) (at int, ok bool) {
	b := &l.bodies[l.body]
	all := from == "@_" && someMine.MatchString(to)
	if b.code == 0 || !all && !(oneMine.MatchString(to) && shiftsOne.MatchString(from)) {
		return 0, false
	}
	b.takes++
	if b.taken >= noPosition { // after a signature, or after `= @_`, it is an argument that another has too
		b.takes = -noPosition
	}
	at = b.taken
	b.taken++
	if all {
		b.taken = noPosition
	}
	return at, true
}

// readOnly finds the parameters that are only read as a number, or only as a string. All start as such, and are taken
// out until nothing changes.
func (p *Program) readOnly() {
	type place struct {
		body bodyID
		at   int
	}
	names := map[place]varID{} // the parameter that has the argument at a position, or none
	tested := map[place]bool{}
	reads := map[varID]Members{} // of each parameter: how it is read
	starts, ends := map[bodyID][]span{}, map[bodyID]OpID{}
	for i := range p.ops {
		op := &p.ops[i]
		if op.Kind != opWrite || op.Index == 0 {
			continue
		}
		v, b := op.Args[0].v, p.blocks[op.block].body
		reads[v] = 0
		starts[b] = append(starts[b], span{OpID(op.Start), OpID(op.End)})
		ends[b] = OpID(i)
		at := place{b, op.Index - 1}
		if was, ok := names[at]; ok && was != v || op.Index > noPosition {
			v = none
		}
		names[at] = v
		tested[at] = tested[at] || op.Step > 0
	}
	if len(reads) == 0 {
		return
	}
	wanted := make([]bool, len(p.ops)) // whether another takes the result
	for i := range p.ops {
		for _, a := range p.ops[i].Args {
			if a.kind == resultOf {
				wanted[a.op] = true
			}
		}
	}
	used := make([]int, len(p.bodies)) // how often each sub names its @_
	argsOf := func(v varID) bodyID { return p.vars[v].argsOf }
	passes := map[varID][]varID{} // to which parameters each is passed on
	for i := range p.ops {
		op := &p.ops[i]
		b := p.blocks[op.block].body
		if last, ok := ends[b]; ok && OpID(i) < last && !p.bodies[b].signed && !slices.ContainsFunc(starts[b], func(s span) bool { return int(s.start) <= op.Start && op.End <= int(s.end) }) {
			used[b] = noPosition // something else comes first, and may decide what is taken
		}
		if op.Kind == opPlace && op.in != 0 && argsOf(op.in) != none {
			used[argsOf(op.in)]++
			if op.elem != '@' {
				used[argsOf(op.in)] = noPosition
			}
		}
		if op.shares != 0 && argsOf(op.shares) != none {
			used[argsOf(op.shares)] = noPosition
		}
		if op.Kind == opNotDone {
			for _, v := range op.lends {
				if argsOf(v) != none {
					used[argsOf(v)] = noPosition
				}
			}
		}
	}
	for b := range starts {
		p.bodies[b].byPlace = used[b] == p.bodies[b].takes
	}
	takenOut := func(v varID, how Members) {
		if was, ok := reads[v]; ok && was != how {
			if reads[v] = how; was != 0 {
				reads[v] = asItIs
			}
		}
	}
	pass := func(v varID, op *Op, i int) { // v is argument i of op, a call
		c := &p.vars[op.code]
		if op.code == 0 || op.shaped || op.compares != 0 || c.unknown || c.proto || len(c.codes) == 0 ||
			slices.ContainsFunc(op.Args[:i], func(a Operand) bool { return a.kind == resultOf && p.ops[a.op].Context != ScalarContext }) {
			takenOut(v, asItIs)
			return
		}
		for _, b := range c.codes {
			to, ok := names[place{b, i}]
			if !ok || to == none || tested[place{b, i}] || used[b] != p.bodies[b].takes {
				takenOut(v, asItIs)
				return
			}
			passes[v] = append(passes[v], to)
		}
	}
	for i := range p.ops {
		op := &p.ops[i]
		if op.Kind == opList && !wanted[i] { // the `my (...)` itself
			continue
		}
		for k, a := range op.Args {
			if _, ok := reads[a.v]; a.kind != variable || !ok || op.Kind == opWrite && k == 0 && op.Index > 0 {
				continue
			}
			if op.Kind == opCall {
				pass(a.v, op, k)
			} else {
				takenOut(a.v, p.readsAs(op, k))
			}
		}
		for _, v := range op.names.vars {
			takenOut(v, asItIs)
		}
		if op.Kind != opCall {
			for _, v := range op.lends {
				takenOut(v, asItIs)
			}
		}
		if op.Kind != opWrite || op.Index == 0 {
			for _, v := range op.writes {
				takenOut(v, asItIs)
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for v, all := range passes {
			for _, to := range all {
				if was := reads[v]; reads[to] != 0 && reads[to] != was {
					takenOut(v, reads[to])
					changed = changed || reads[v] != was
				}
			}
		}
	}
	for v, how := range reads {
		if x := &p.vars[v]; how != asItIs && !x.any && !x.state {
			x.reads = how
		}
	}
}

// readsAs is as what op reads operand i.
func (p *Program) readsAs(op *Op, i int) Members {
	switch {
	case p.overloads && op.runs == runsObject: // the sub of an overload is given the value itself
		return asItIs
	case op.Kind == opPlace && op.in != 0 && op.elem == '[':
		return asNumbers
	case op.Kind == opPlace && op.in != 0 && op.elem == '{' && !p.keyed:
		return asStrings
	case op.Kind == opBuiltin && slices.Contains([]string{"abs", "int", "sqrt"}, op.Name):
		return asNumbers
	case op.Kind == opBuiltin && op.Name == "=~" && i == 0 && !p.coded:
		return asStrings
	case op.Kind != opOperator:
		return asItIs
	}
	other := Operand{}
	if len(op.Args) == 2 {
		other = op.Args[1-i]
	}
	is := func(n float64) bool { // the operator then only converts, and takes whatever it is given
		if other.kind != literal {
			return false
		}
		f, _ := other.fixed.numeric()
		return f == n
	}
	switch op.Name {
	case "text", "eq", "ne", "lt", "gt", "le", "ge", "cmp":
		return asStrings
	case ".":
		if other.kind != literal || other.fixed.text != "" {
			return asStrings
		}
	case "==", "!=", "<", ">", "<=", ">=", "<=>", "%", "**", "integer %", "integer <=>":
		return asNumbers
	case "+", "integer +":
		if !is(0) {
			return asNumbers
		}
	case "*", "integer *":
		if !is(1) {
			return asNumbers
		}
	case "-", "integer -":
		if i == 1 || !is(0) {
			return asNumbers
		}
	case "/", "integer /":
		if i == 1 || !is(1) {
			return asNumbers
		}
	}
	return asItIs
}

// readAs is x as the parameter v has it.
func (r *run) readAs(v varID, x value) value {
	how := r.vars[v].reads
	if how == 0 || x.none() {
		return x
	}
	if x.Members&Blessed == 0 {
		return value{Members: how}
	}
	x.Members = x.Members&Blessed | how // its overload does the reading
	return x
}
