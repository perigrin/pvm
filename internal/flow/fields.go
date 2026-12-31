// ABOUTME: Lowering what the keyword `class` declares: the fields of a class, its ADJUST blocks, the accessors that a field
// ABOUTME: asks for, and the `new` that perl makes for it.

package flow

import (
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/load"
)

// keyword is a class that the keyword `class` declares.
type keyword struct {
	above   *keyword // the class that `:isa` names, where the file has it
	unread  bool     // whether that is a class that the file does not have
	fields  []field
	adjusts []varID // the subs of its ADJUST blocks
}

// field is a variable that each object of a class has one of. All of them are one place here, as the variables of all calls
// of a sub are: a method finds in it what any object has.
type field struct {
	name, value node // the variable, and its initialiser or none
	how         string
	param       string // the name that `new` takes it by, or ""
	pkg         string
	scope       *name // what the initialiser sees
	v           varID
}

var (
	isAdjust  = regexp.MustCompile(`^ADJUST\b`)
	isaOf     = regexp.MustCompile(`\bisa\(\s*([\w:\p{L}\p{N}]+)`)
	asksField = regexp.MustCompile(`\b(param|reader|writer)\b(?:\(\s*([\w\p{L}\p{N}]*)\s*\))?`)
	useClass  = regexp.MustCompile(`^\s+(?:feature|experimental)\b[^;]*\bclass\b`)
)

// byKeyword has the class that n declares, if it does by `class`: what is over it, and its `new`.
func (l *lowerer) byKeyword(n node) {
	if !strings.HasPrefix(n.Symbol(), "bare_statement_class") || l.quiet {
		return
	}
	l.class(l.pkg).here = true
	if !l.perlsOwn(n) {
		l.unseen = true
		l.inBody(true, true, func() { l.over(n, []Operand{l.unknown(n, ScalarContext)}) })
		return
	}
	k := &keyword{}
	l.keywords[l.pkg] = k
	for i := range n.Children(0) {
		c := n.Child(0, i)
		if c.Symbol() != "optattrlist" {
			continue
		}
		if m := isaOf.FindStringSubmatch(l.text(c)); m != nil {
			k.above = l.keywords[m[1]]
			k.unread = k.above == nil
			l.unseen = l.unseen || k.unread
			l.class(m[1])
			l.inBody(true, true, func() { l.over(n, []Operand{{kind: literal, fixed: text(m[1])}}) })
		}
	}
	l.unwritten(l.codeIn(l.pkg+"::new"), func() { l.creates(n, k) })
}

// perlsOwn is whether the `class` of n is that of perl, and not one that a module may have brought which is not read, as the
// loader had to take it to read the file. Object::Pad has one with another `new`, objects of another kind and other attributes: of
// such a class nothing is known but the subs that stand in it.
func (l *lowerer) perlsOwn(n node) bool {
	at := l.at + n.Span().Start
	return !slices.ContainsFunc(l.loaded.Unread, func(u load.Unread) bool {
		return u.Supplied && u.Hints && u.Module != "experimental" && slices.ContainsFunc(l.loaded.Hints, func(h load.Hint) bool {
			return h.Pos <= at && h.Module == u.Module && h.Pragma == "feature" && slices.Contains(h.Args, "class")
		})
	})
}

// unwritten lowers inside as the body of the sub code, which perl makes.
func (l *lowerer) unwritten(code varID, inside func()) {
	id := l.inBody(true, false, func() {
		l.bring("$_", none)
		inside()
	})
	x := &l.Program.vars[code]
	x.written = true
	x.codes = append(x.codes, id)
	l.met = append(l.met, x.name[strings.LastIndex(x.name, ":")+1:])
	l.bodies[id].code = code
	l.bodies[id].mine = l.newCell(cell{sigil: ':', body: id})
}

// creates lowers the `new` of class k, which n declares: it makes the object, sets the fields of the classes over it and then
// its own, runs their ADJUST blocks in the same order, and gives the object.
func (l *lowerer) creates(n node, k *keyword) {
	pkg := l.pkg
	l.moved(n, "shift", nil, ScalarContext)
	self := Operand{kind: variable, v: l.declare("$self", -1-l.at-n.Span().Start)}
	l.write(n, self, result(l.emit(n, Op{Kind: opNew, Name: "object", Type: one(Object), site: l.site('$'), pkg: l.newClass(pkg)})))
	l.destroyed(n, self)
	args := l.allOf(n, "@_", ListContext)
	b := &l.bodies[l.body]
	b.byName, b.before = l.site('%'), 1
	var all []*keyword
	for c := k; c != nil; c = c.above {
		all = append(all, c)
	}
	slices.Reverse(all)
	if all[0].unread {
		l.call(n, []Operand{self, args}, VoidContext, "")
	} else {
		asks := &signature{least: 1, most: 1, class: pkg}
		for _, c := range all {
			for _, f := range c.fields {
				if f.param != "" {
					asks.named = append(asks.named, named{f.param, f.how == "", f.pkg})
				}
			}
		}
		b.asks = asks
	}
	scope := l.scope
	for _, c := range all {
		for _, f := range c.fields {
			l.scope, l.pkg = f.scope, f.pkg
			l.bring("__CLASS__", self.v) // `$self` is not there yet
			l.fills(f, args)
		}
	}
	l.scope, l.pkg = scope, pkg
	for _, c := range all {
		for _, code := range c.adjusts {
			l.run(n, code, Operand{}, []Operand{self}, VoidContext)
		}
	}
	l.giveBack(n, true, func(Context) Operand { return self })
}

// fills lowers what `new`, which has args, puts in field f.
func (l *lowerer) fills(f field, args Operand) {
	target := func() Operand { return l.variable(f) }
	if f.param == "" {
		switch {
		case f.value == (node{}) && l.text(f.name)[0] == '$':
			l.write(f.name, target(), l.made(f.name, one(Undef)))
		case f.value == (node{}):
			l.write(f.name, target(), l.made(f.name, list{}.typ()))
		default:
			x := l.expr(f.value, listIf(l.text(f.name)[0] != '$'))
			l.write(f.name, target(), x)
		}
		return
	}
	take := Op{Kind: opTake, Args: []Operand{args}, Step: 2, in: l.bodies[l.body].byName, key: l.keyOf(f.param)}
	l.byDefault(f.name, take, f.how, f.value, func(x Operand) { l.write(f.name, target(), x) })
}

// variable is field f, as it is written to or read.
func (l *lowerer) variable(f field) Operand {
	if l.text(f.name)[0] == '$' {
		return Operand{kind: variable, v: f.v}
	}
	return l.pick(f.name, l.text(f.name)[0], f.v, Operand{}, nil, ListContext)
}

// field declares the variable that n does, and the subs that it asks for.
func (l *lowerer) field(n node) {
	k := kids(n, 0)
	c := l.keywords[l.pkg]
	if c == nil {
		l.notDoneNode(n, false, VoidContext)
		return
	}
	f := field{name: k[1], pkg: l.pkg, scope: l.scope}
	name := l.text(f.name)
	if len(k) == 5 {
		f.how, f.value = l.text(k[3]), k[4]
	}
	if f.v = l.declare(name, l.at+f.name.Span().Start); f.v == none {
		return
	}
	l.Program.vars[f.v].field = true
	for _, m := range asksField.FindAllStringSubmatch(l.text(k[2]), -1) {
		called := m[2]
		if called == "" {
			called = name[1:]
			if m[1] == "writer" {
				called = "set_" + called
			}
		}
		switch m[1] {
		case "param":
			f.param = called
		case "reader":
			l.unwritten(l.codeIn(l.pkg+"::"+called), func() {
				l.self(n)
				l.giveBack(n, name[0] == '$', func(ctx Context) Operand {
					if name[0] != '$' && ctx == ScalarContext {
						return l.made(n, one(Int))
					}
					return l.variable(f)
				})
			})
		case "writer":
			l.unwritten(l.codeIn(l.pkg+"::"+called), func() {
				self := l.self(n)
				x, _ := l.moved(n, "shift", nil, ScalarContext)
				l.write(n, l.variable(f), x)
				l.giveBack(n, true, func(Context) Operand { return self })
			})
		}
	}
	c.fields = append(c.fields, f)
}

// isMethod is whether the sub n is a method of a `class`, as its ADJUST blocks are too.
func (l *lowerer) isMethod(n node) bool {
	if isAdjust.MatchString(l.text(n)) && n.Symbol() == "bare_statement_phaser" {
		return true
	}
	first := n.Child(0, 0)
	return strings.Contains(first.Symbol()+rule(n, 0), "METHOD") || first.Readings() == 1 && strings.Contains(rule(first, 0), "METHOD")
}

// self lowers how a method starts, which n declares: it takes its object from @_, and dies where that is none of its class.
func (l *lowerer) self(n node) Operand {
	x, _ := l.moved(n, "shift", nil, ScalarContext)
	self := Operand{kind: variable, v: l.declare("$self", -1-l.at-n.Span().Start)}
	l.write(n, self, x)
	if l.keywords[l.pkg] == nil {
		return self
	}
	on := l.newBlock()
	l.edge(on, l.emit(n, Op{Kind: opTest, Args: []Operand{self}, Keep: [2]Members{Object}, proves: proof{isOf, l.pkg}}), 0)
	l.stop()
	l.start(on)
	return self
}
