// ABOUTME: Lists that have another number of values than the place they stand in takes: a hash of an odd number, a value
// ABOUTME: of a key, or an argument, that is an empty list or more than one value, and all but the last of a list lost.

package flow

import (
	"fmt"
	"regexp"
	"strings"

	"tamarou.com/pvm/internal/source"
)

// counts reports them. It is certain where the number of values is known.
func (a *Analysis) counts() {
	r := a.run
	last, returns := a.parameters(), a.returns()
	a.agreed(source.CodeValueCount, func(id OpID, op *Op, say func(start, end int, how source.Severity, text string)) {
		switch {
		case op.Kind == opFill && r.fillsHash(op):
			a.pairs(id, op, op.Args[1], "hash assignment", say)
		case op.Kind == opNew && op.Name == "{" && len(op.Args) == 1:
			a.pairs(id, op, op.Args[0], "anonymous hash", say)
		case op.Kind == opCall:
			a.passes(id, op, last, say)
		}
	})
	a.agreed(source.CodeValueCount, func(id OpID, op *Op, say func(start, end int, how source.Severity, text string)) {
		if op.Kind != opCall {
			return
		}
		text := "" // where a caller may want them all, as of `return f()`, the call has more than one context
		if op.Context == ScalarContext {
			if b, _ := r.ownSub(id, op); b != none && returns[b] > 1 && !toScalar.Match(a.names.src[max(0, op.Start-40):op.Start]) {
				text = fmt.Sprintf(textLast, returns[b])
			}
		}
		say(op.Start, op.End, source.Warning, text)
	})
}

func (r *run) fillsHash(op *Op) bool {
	to := op.Args[0]
	if to.kind == variable {
		return r.vars[to.v].sigil == '%'
	}
	return to.kind == resultOf && r.ops[to.op].Kind == opPlace && r.ops[to.op].Name == "%"
}

// number is how many values o has: from least to most, or most is -1 where that is not known.
func (r *run) number(o Operand, at OpID) (least, most int) {
	if o.kind == resultOf && r.ops[o.op].Kind == opList { // a type follows only the first few of a long one
		for _, x := range r.ops[o.op].Args {
			n, m := r.number(x, o.op)
			if least += n; m < 0 || most < 0 {
				most = -1
			} else {
				most += m
			}
		}
		return least, most
	}
	t := r.typeOf(o, at)
	switch {
	case t.list == nil:
		return 1, 1
	case t.list.loose || !t.list.rest.none():
		return t.list.sure, -1
	}
	return t.list.sure, len(t.list.at)
}

// pairs is of the list from, which op makes a hash of.
func (a *Analysis) pairs(id OpID, op *Op, from Operand, what string, say func(start, end int, how source.Severity, text string)) {
	r := a.run
	least, most := r.number(from, id)
	odd := least == most && least%2 == 1
	told := false
	if from.kind == resultOf && r.ops[from.op].Kind == opList {
		args := r.ops[from.op].Args
		for i := 1; i < len(args); i++ {
			o := args[i]
			if key := args[i-1]; o.kind == literal || strings.TrimSpace(string(a.names.src[min(key.end, o.start):o.start])) != "=>" {
				continue
			}
			key := string(a.names.src[args[i-1].start:args[i-1].end])
			if args[i-1].kind == literal {
				key = args[i-1].fixed.text
			}
			text, how := "", source.Warning
			switch n, m := r.number(o, from.op); {
			case n == 0 && m == 0 && i+1 < len(args):
				text, how = fmt.Sprintf(textNoValue, key), source.Error
			case n == m && n > 1:
				if text = fmt.Sprintf(textValues, key, n); odd {
					how = source.Error
				}
			}
			told = told || text != ""
			say(o.start, o.end, how, text)
		}
	}
	text := ""
	if odd && !told && !a.names.quietAt(op.Start).misc {
		text = "Odd number of elements in " + what
		if t := r.typeOf(from, id); most == 1 && op.Kind == opFill && t.list != nil && t.list.at[0].Members&^(ArrayRef|HashRef|BlessedArray|BlessedHash) == 0 {
			text = "Reference found where even-sized list expected"
		}
	}
	say(from.start, from.end, source.Error, text)
}

// passes is of the arguments of op, a call to a sub of the file that takes them by place.
func (a *Analysis) passes(id OpID, op *Op, last map[bodyID]int, say func(start, end int, how source.Severity, text string)) {
	r := a.run
	b, args := r.ownSub(id, op)
	if b == none || !r.bodies[b].byPlace {
		return
	}
	for i, o := range args[:max(0, len(args)-1)] {
		if o.kind == literal || last[b] <= i+1 { // no parameter comes after it
			continue
		}
		text := ""
		switch n, m := r.number(o, id); {
		case n == 0 && m == 0:
			text = fmt.Sprintf(textNoArgument, r.numberOf(b, op, i), a.nameOf(b, op))
		case n == m && n > 1 && r.itemsOf(o) != n: // else they are written out here
			text = fmt.Sprintf(textArguments, r.numberOf(b, op, i), a.nameOf(b, op), n)
		}
		say(o.start, o.end, source.Warning, text)
	}
}

// toScalar is what stands before a call that is to keep only the last.
var toScalar = regexp.MustCompile(`\bscalar[\s(]*$`)

// parameters is the position of the last parameter of each sub, from 1.
func (a *Analysis) parameters() map[bodyID]int {
	r, last := a.run, map[bodyID]int{}
	for i := range r.ops {
		if x := &r.ops[i]; x.Kind == opWrite && x.Index < noPosition {
			b := r.blocks[x.block].body
			last[b] = max(last[b], x.Index)
		}
	}
	return last
}

// returns is how many values each sub writes in every `return` that it comes to where one is wanted: all but the last are
// lost. It is 0 where one of them writes no list, or they differ.
func (a *Analysis) returns() map[bodyID]int {
	r := a.run
	type place struct{ sub, start, end int }
	written := map[place]int{} // a `return` is lowered once for each context
	for i := range r.ops {
		if x := &r.ops[i]; x.Kind == opReturn && x.Context == ListContext {
			written[place{x.Index, x.Start, x.End}] = r.itemsOf(x.Args[0])
		}
	}
	n := map[bodyID]int{}
	for i := range r.ops {
		x := &r.ops[i]
		if x.Kind != opReturn || x.Context != ScalarContext || !r.reached(x.block) {
			continue
		}
		b, m := bodyID(x.Index), written[place{x.Index, x.Start, x.End}]
		if was, ok := n[b]; ok && was != m {
			m = 0
		}
		n[b] = m
	}
	return n
}

// itemsOf is how many the list has that is written as o.
func (r *run) itemsOf(o Operand) int {
	for o.kind == resultOf && r.ops[o.op].Kind == opList {
		args := r.ops[o.op].Args
		if len(args) != 1 {
			return len(args)
		}
		o = args[0]
	}
	return 0
}
