// ABOUTME: Lowering what perl calls by itself while the program runs: a DESTROY as an object goes, or the AUTOLOAD that stands
// ABOUTME: in for it, and the handlers in %SIG.

package flow

import (
	"regexp"
	"slices"
	"strings"
)

// These subs may run between any two operations (`Program.anytime`), so that what they write is seen everywhere
// (`between`). The calls here say what they are given; nothing takes what they give.

// destroyed notes that perl may call the DESTROY of the object x later.
func (l *lowerer) destroyed(n node, x Operand) {
	if !l.destroys || l.quiet {
		return
	}
	l.maybe(func() {
		l.emit(n, Op{Kind: opCall, Name: "->DESTROY", method: true, Args: []Operand{l.copy(n, x)}, Context: VoidContext, runs: runsAny,
			pkg: l.newClass(l.pkg), within: l.subIn, names: stands{other: true}})
	})
}

// othersObjects has the subs that perl calls as an object goes given anything, where the object may be made by code that is
// not here, or by perl itself.
func (l *lowerer) othersObjects() {
	all := l.strangers || l.unseen
	for name, c := range l.classes {
		all = all || !l.Program.vars[c].class.here && name[0] >= 'a' // perl has some of its own
	}
	for name, v := range l.globals {
		for _, sub := range []string{"DESTROY", "AUTOLOAD"} {
			if of, ok := strings.CutSuffix(name, "::"+sub); ok && name[0] == '&' && (all || of == "&UNIVERSAL" || slices.Contains(handles, of[1:])) {
				l.Program.vars[v].given = true
			}
		}
	}
}

// handled notes that perl may call a handler with x: the message, or the object, of a warning or a death.
func (l *lowerer) handled(n node, x Operand) {
	if l.handlers == 0 || l.quiet {
		return
	}
	l.maybe(func() {
		any := l.made(n, one(Str)) // whichever it is
		handler := l.pick(n, '{', l.handlers, Operand{}, &any, ScalarContext)
		l.emit(n, Op{Kind: opCall, Args: []Operand{l.copy(n, handler), l.copy(n, x)}, Index: 1, Context: VoidContext, runs: runsAny, names: stands{other: true}})
	})
}

// warned is handled for a `warn` or a `die` of all.
func (l *lowerer) warned(n node, all []Operand) {
	if l.handlers == 0 || l.quiet {
		return
	}
	x := l.made(n, one(Str))
	if len(all) == 0 { // what `$@` has
		x = l.made(n, one(Scalar))
	}
	for i, one := range all {
		if !slices.ContainsFunc(slices.Concat(all[:i], all[i+1:]), func(o Operand) bool { return o.kind != resultOf }) { // the others may be empty lists
			x = l.choice(n, []Operand{l.copy(n, one), x}, ScalarContext)
		}
	}
	l.handled(n, x)
}

// signals lowers the calls of handlers for a signal, which are given its name, and for the warnings and the deaths of perl's
// own operations.
func (l *lowerer) signals(root node) {
	l.inBody(true, true, func() {
		l.bring("$_", none)
		given := Str
		if l.strangers { // a module may die with an object
			given = Scalar
		}
		l.handled(root, l.made(root, one(given)))
	})
}

// tiesScalar is what stands after `tie` where a variable is tied by its own name.
var tiesScalar = regexp.MustCompile(`^\s*\(?\s*(?:(?:my|our)\s+)?\$[A-Za-z]\w*\s*,`)

// tie lowers a `tie` of the scalar v in a file that ties nothing else (`Program.followsTies`). From then on what
// FETCH gives may be written to it at any time, and STORE gets what it has.
func (l *lowerer) tie(n node, v Operand, args []Operand) Operand {
	object := Operand{kind: variable, v: l.site('$')}
	made := l.call(n, args, ScalarContext, "->TIESCALAR")
	l.write(n, object, l.copy(n, made))
	l.Program.vars[v.v].tied = true
	l.inBody(true, true, func() {
		l.maybe(func() {
			l.write(n, v, l.call(n, []Operand{l.copy(n, object)}, ScalarContext, "->FETCH"))
		})
		l.maybe(func() {
			l.call(n, []Operand{l.copy(n, object), v}, VoidContext, "->STORE") // it may write what the variable has once it is untied
		})
		l.maybe(func() {
			l.call(n, []Operand{l.copy(n, object), l.made(n, one(Int))}, VoidContext, "->UNTIE")
		})
	})
	return made
}

// tiedElsewhere takes the scalars that are tied for ones that may have anything, where they may be an element, have another
// name, or be of a class that is not here.
func (l *lowerer) tiedElsewhere() {
	var other []varID
	for v := range l.Program.vars {
		x := &l.Program.vars[v]
		if x.tied && (x.standsFor.some() || x.aliased || l.unseen) {
			other = append(other, varID(v))
		}
		for _, w := range x.standsFor.vars {
			if l.Program.vars[w].tied {
				other = append(other, w)
			}
		}
	}
	for _, v := range other {
		l.tied([]Operand{{kind: variable, v: v}})
	}
}
