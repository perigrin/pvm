// ABOUTME: Values the source gives: how perl reads a number, what type a value has, and the operators that are worked out.
// ABOUTME: Only what perl folds as it compiles, and prints exactly as here, is worked out.

package flow

import (
	"bytes"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// constant is one value: a number, a string, or, where truthy is set, what `!` gives.
type constant struct {
	text   string
	number float64
	kind   constantKind
	class  places  // that it names
	is     Members // once it is asked, as it is again and again
}

type constantKind uint8

const (
	aString constantKind = iota
	aNumber
	aTruth
	anUndef
)

func number(n float64) *constant { return &constant{kind: aNumber, number: n, text: printed(n)} }

func text(s string) *constant { return &constant{kind: aString, text: s} }

func truthOf(b bool) *constant {
	if b {
		return &constant{kind: aTruth, number: 1, text: "1"}
	}
	return &constant{kind: aTruth}
}

// printed is n as perl prints it, with 15 digits.
func printed(n float64) string {
	switch {
	case math.IsNaN(n):
		return "NaN"
	case math.IsInf(n, 0):
		return strings.TrimPrefix(strconv.FormatFloat(n, 'f', -1, 64), "+")
	case n == math.Trunc(n) && math.Abs(n) < 1e15:
		return strconv.FormatFloat(n+0, 'f', 0, 64)
	}
	s := strconv.FormatFloat(n, 'e', 14, 64)
	mantissa, exp, _ := strings.Cut(s, "e")
	e, _ := strconv.Atoi(exp)
	if e < -4 || e >= 15 {
		if strings.Contains(mantissa, ".") {
			mantissa = strings.TrimRight(strings.TrimRight(mantissa, "0"), ".")
		}
		return mantissa + "e" + exp
	}
	s = strconv.FormatFloat(n, 'f', 14-e, 64)
	return strings.TrimRight(strings.TrimRight(s, "0"), ".")
}

func (c *constant) truth() bool {
	return c.text != "" && c.text != "0"
}

func (c *constant) members() Members {
	if c.is == 0 {
		c.is = c.findMembers()
	}
	return c.is
}

func (c *constant) findMembers() Members {
	n := c.number
	switch c.kind {
	case anUndef:
		return Undef
	case aTruth:
		if c.truth() {
			return True
		}
		return False
	case aString: // a number only where it is what perl prints for it, so that nothing of its text is lost
		switch t := strings.ToLower(c.text); {
		case t == "":
			return emptyLeaf
		case looksNumeric.MatchString(t):
		case strings.Contains(t, "nan") || strings.Contains(t, "inf"): // perl reads some more of those
			return strLeaf | numericLeaf
		default:
			return strLeaf
		}
		if strings.Trim(c.text, "-+.e0123456789") != "" {
			return numericLeaf
		}
		var err error
		if n, err = strconv.ParseFloat(c.text, 64); err != nil || printed(n) != c.text || strings.Contains(c.text, "e") && math.Abs(n) >= 1 && math.Abs(n) < 1<<64 {
			return numeric // "1e+16" is a whole number of 64 bits for perl, and is printed as one
		}
	}
	switch {
	case math.IsNaN(n):
		return NaN
	case math.IsInf(n, 0):
		return Inf
	case n == math.Trunc(n):
		return Int
	}
	return Num
}

// numeric is c's number, where it is one that perl has without a warning.
func (c *constant) numeric() (float64, bool) {
	if c.kind != aString {
		return c.number, true
	}
	if strings.EqualFold(c.text, "nan") {
		return math.NaN(), true
	}
	if c.members()&^Num != 0 {
		return 0, false
	}
	n, err := strconv.ParseFloat(c.text, 64)
	return n, err == nil
}

// literalNumber is the value of a number as it is written in Perl.
func literalNumber(s string) (*constant, bool) {
	s = strings.ReplaceAll(s, "_", "")
	if len(s) > 1 && s[0] == '0' && !strings.ContainsAny(s, ".pP") && strings.ContainsAny(s[1:2], "xXbBoO01234567") {
		if n, err := strconv.ParseUint(s, 0, 64); err == nil {
			return number(float64(n)), true
		}
		return nil, false
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil && !math.IsInf(n, 0) || len(s) > 1 && strings.ContainsAny(s[1:2], "xXbBoO") {
		return nil, false
	}
	return number(n), true
}

// known is whether c is a number that perl has as this one: from exact up it may have the integer that is written.
func (c *constant) known() bool {
	return c.kind != aNumber || !(math.Abs(c.number) >= exact) || math.IsInf(c.number, 0)
}

// prints is whether c's text is known: a whole number of 16 digits or more is printed with them all or as 1e+15, by
// how perl has it, up to what an integer has room for.
func (c *constant) prints() bool {
	return c.kind != aNumber || !(math.Abs(c.number) >= 1e15 && math.Abs(c.number) < 1<<65)
}

// exact is the largest whole number up to which this package counts as perl does, which has 64-bit integers too.
const exact = 1 << 53

// fold is the value of operator name with constant operands, where it is worked out here. shortcut: that of a
// builtin is not, and is any that CORE.tpm allows it; add those that a program needs.
func fold(name string, args []Operand) *constant {
	for _, a := range args {
		if a.kind != literal {
			return nil
		}
		known := a.fixed.known
		if name == "." || name == "eq" || name == "ne" {
			known = a.fixed.prints
		}
		if !known() {
			return nil
		}
	}
	a := args[0].fixed
	switch name {
	case "!":
		return truthOf(!a.truth())
	case "neg":
		if n, ok := a.numeric(); ok && a.kind == aNumber {
			return number(-n + 0)
		}
		return nil
	case ".":
		return text(a.text + args[1].fixed.text)
	case "eq":
		return truthOf(a.text == args[1].fixed.text)
	case "ne":
		return truthOf(a.text != args[1].fixed.text)
	}
	if len(args) != 2 {
		return nil
	}
	x, ok := a.numeric()
	y, ok2 := args[1].fixed.numeric()
	if !ok || !ok2 {
		return nil
	}
	var n float64
	bits := x == math.Trunc(x) && y == math.Trunc(y) && x >= 0 && y >= 0 && x < 1<<32 && y < 1<<32 // as any perl has them
	switch name {
	case "<=>":
		switch {
		case x < y:
			return number(-1)
		case x > y:
			return number(1)
		case x == y:
			return number(0)
		}
		return &constant{kind: anUndef}
	case "%", "&", "|", "^", "<<", ">>":
		if a.kind == aString || args[1].fixed.kind == aString || !bits || name == "%" && y == 0 || name == "<<" && y > 20 || name == ">>" && y > 31 {
			return nil
		}
		i, j := uint64(x), uint64(y)
		switch name {
		case "%":
			i %= j
		case "&":
			i &= j
		case "|":
			i |= j
		case "^":
			i ^= j
		case "<<":
			i <<= j
		case ">>":
			i >>= j
		}
		return number(float64(i))
	case "==":
		return truthOf(x == y)
	case "!=":
		return truthOf(x != y)
	case "<":
		return truthOf(x < y)
	case ">":
		return truthOf(x > y)
	case "<=":
		return truthOf(x <= y)
	case ">=":
		return truthOf(x >= y)
	case "+":
		n = x + y
	case "-":
		n = x - y
	case "*":
		n = x * y
	case "/":
		if y == 0 {
			return nil
		}
		n = x / y
	case "**":
		n = math.Pow(x, y)
	default:
		return nil
	}
	whole := x == math.Trunc(x) && y == math.Trunc(y)
	if whole && math.Abs(n) > exact && math.Abs(n) < 1<<65 { // perl may have it in an integer
		return nil
	}
	return number(n)
}

// --- subs that give a constant ---

// pragma notes what `use` or `no` of module, with list, does for the code after it: `integer`, and the subs of `constant`.
func (l *lowerer) pragma(how, module string, list node) {
	switch module {
	case "integer":
		l.bring(how+" integer", none) // it goes as far as a `my`
	case "mro":
		if words, _ := l.words(list); how == "use" && !l.quiet && slices.Contains(words, "c3") {
			l.class(l.pkg).c3 = true
		}
	case "constant":
		if how != "use" || l.quiet {
			return
		}
		parts := l.split(down(list, true))
		all := len(parts) == 1
		if all {
			hash := down(parts[0], true)
			if !is(hash, "anonymous ::= HASHBRACK optexpr PERLY_BRACE_CLOSE") {
				return
			}
			parts = l.split(hash.Child(0, 1))
		}
		for i := 0; i+1 < len(parts) && (all || len(parts) == 2); i += 2 {
			name := l.text(down(parts[i], true))
			if s, ok := constantString(name); ok {
				name = s
			}
			l.fix(name, l.lookAt(parts[i+1]), 0)
		}
	}
}

// constants makes the subs of the `use constant` n, which the body around it gives what each of them returns. ok is false,
// and nothing lowered, where the names are not known.
func (l *lowerer) constants(n node) (ok bool) {
	parts := l.split(down(n.Child(0, n.Children(0)-2), true))
	if len(parts) == 0 || strings.HasPrefix(l.text(n), "no") {
		return false
	}
	first := down(parts[0], true)
	all := is(first, "anonymous ::= HASHBRACK optexpr PERLY_BRACE_CLOSE")
	if all {
		if len(parts) > 1 {
			return false
		}
		parts = l.split(first.Child(0, 1))
	}
	if all {
		defer func() {
			if ok {
				l.note(first, valueAt{is: HashRef})
			}
		}()
	}
	of := map[string][]node{}
	var names []string
	for i := 0; i < len(parts); i += 2 {
		name, ok := constantString(l.text(down(parts[i], true)))
		if !ok {
			name = l.text(down(parts[i], true))
		}
		values := parts[i+1:]
		if all && (len(values) == 0 || l.plural(values[0])) || !followed.MatchString(name) || of[name] != nil {
			return false
		}
		if names = append(names, name); !all {
			of[name] = values
			break
		}
		of[name] = values[:1]
	}
	for _, name := range names {
		code := l.codeNamed(name)
		id := l.inBody(true, false, func() {})
		l.bodies[id].code, l.bodies[id].mine = code, l.newCell(cell{sigil: ':', body: id})
		x := &l.Program.vars[code]
		x.codes, x.written = append(x.codes, id), true
		gives := func(x Operand, ctx Context) {
			l.emit(n, Op{Kind: opReturn, Args: []Operand{x}, Context: ctx, Index: int(id)})
		}
		if values := of[name]; len(values) == 1 && l.single(values[0]) {
			gives(l.expr(values[0], ScalarContext), VoidContext)
		} else {
			list := l.listOf(n, l.each2(values), ListContext)
			gives(list, ListContext)
			gives(result(l.emit(n, Op{Kind: opTake, Args: []Operand{list}})), ScalarContext)                // one value is that one
			gives(result(l.emit(n, Op{Kind: opMade, Name: "some", Type: one(Undef | Int)})), ScalarContext) // and more are counted
		}
	}
	return true
}

// integers is whether `use integer` holds here.
func (l *lowerer) integers() bool {
	for x := l.scope; x != nil; x = x.next {
		if strings.HasSuffix(x.text, " integer") {
			return x.text == "use integer"
		}
	}
	return false
}

// noPrototype is a named sub that says it takes nothing.
var noPrototype = regexp.MustCompile(`^sub\s+([\w:]+)\s*(\(\s*\)|:\s*prototype\(\s*\))\s*\{`)

// fixedSub notes the sub n if it only gives a constant: perl puts that in the place of each call.
func (l *lowerer) fixedSub(n node) {
	m := noPrototype.FindStringSubmatch(l.text(n))
	b := bodyOf(n)
	if m != nil && b != (node{}) && !l.quiet && (b.Symbol() == "subbody" || strings.Contains(m[2], ":")) { // else `()` is a signature
		l.fix(m[1], l.lookAt(b), 1)
	}
}

// lookAt is the value of n where it is a constant and does nothing else: no write, no call, no way out. Else it is nil.
func (l *lowerer) lookAt(n node) *constant {
	scope, quiet, shows, loop, cur, ret := l.scope, l.quiet, l.shows, l.loop, l.cur, l.ret
	ops, blocks, loops := len(l.ops), len(l.blocks), len(l.loops)
	l.quiet, l.shows, l.loop, l.ret = true, false, nil, nil
	defer func() { // nothing of it runs here, a 'return' least of all
		l.scope, l.quiet, l.shows, l.loop, l.cur, l.ret = scope, quiet, shows, loop, cur, ret
		l.ops, l.blocks, l.loops = l.ops[:ops], l.blocks[:blocks], l.loops[:loops]
	}()
	var x Operand
	if strings.HasSuffix(n.Symbol(), "subbody") {
		x = l.statements(n, 0, 0, ScalarContext, true)
	} else {
		x = l.expr(n, ListContext)
	}
	does := func(op Op) bool { return op.Kind != opMade }
	if x.kind != literal || l.cur != cur && l.leftOut(l.cur, map[blockID]bool{}) || slices.ContainsFunc(l.ops[ops:], does) {
		return nil
	}
	return x.fixed
}

// gives is a place that gives a sub a body, at the start of a text.
var gives = regexp.MustCompile(`^(?:sub\s+(?:\w+::)*(\w+)|\*(?:\w+::)*(\w+)\s*=[^=~])`)

// bodiesIn is how many places in src give each name a body. It looks for `sub` and `*` itself, as the expression does at
// each byte, which took a third of the time that lowering a long file does.
func bodiesIn(src []byte) map[string]int {
	out := map[string]int{}
	for i := 0; i < len(src); i++ {
		if src[i] != '*' && (src[i] != 's' || !bytes.HasPrefix(src[i:], []byte("sub")) || i > 0 && (ascii(src[i-1]) || src[i-1] >= '0' && src[i-1] <= '9')) {
			continue
		}
		if m := gives.FindSubmatch(src[i:]); m != nil {
			out[string(m[1])+string(m[2])]++
			i += len(m[0]) - 1
		}
	}
	return out
}

// fix notes that sub name gives c. mine is how many of the places in gives are this one: a sub with another is not known.
func (l *lowerer) fix(name string, c *constant, mine int) {
	if l.bodied == nil {
		l.bodied = bodiesIn(l.file)
	}
	name = l.full(name)
	if _, ok := l.fixed[name]; ok || l.early.has(name) || l.bodied[name[strings.LastIndex(name, ":")+1:]] != mine {
		c = nil
	}
	l.fixed[name] = c
}

func (l *lowerer) full(name string) string {
	if !strings.Contains(name, "::") {
		return l.pkg + "::" + name
	}
	return name
}

// constantSub is the value that calling sub name gives, where it only gives a constant.
func (l *lowerer) constantSub(name string) (Operand, bool) {
	c := l.fixed[l.full(name)]
	return Operand{kind: literal, fixed: c}, c != nil
}
