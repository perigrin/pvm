// ABOUTME: The text and the weight of every report on a type, all in one place.
// ABOUTME: What is reported is found in reports.go.

package flow

import (
	"fmt"
	"strings"

	"tamarou.com/pvm/internal/source"
	"tamarou.com/pvm/internal/types"
)

// wording is how a report says what is wrong.
type wording struct {
	code string
	// head is what it starts with; ", got TYPE" follows, or where perl's own words are taken, what the value is.
	head  string
	call  bool // it is of an argument
	dies  bool // perl ends the program there, and else it only warns
	perls bool // the head is what perl says, of a value of kind
	kind  Members
	undef bool // and only of an undef
	// number is whether numbers are compared: an undef there is a warning.
	number bool
	own    bool   // it is of a call to a sub of the file
	tail   string // what follows
	method string // that is called on it
}

// calledOn is of what the method name is called on.
func calledOn(name string) wording {
	return wording{code: source.CodeTypeMismatch, dies: true, perls: true, method: name}
}

func sideOf(side, op string) wording {
	return wording{code: source.CodeCoercionMismatch, head: fmt.Sprintf("%s operand of %q", side, op)}
}

// operandText is that of operand i of an operator.
func (op *Op) operandText(i int) wording {
	name, fixity := op.spelled()
	switch {
	case op.Name == "text" || op.Name == "." && op.Args[0].start == op.Start && op.Args[0].end == op.End: // the parts of a string in quotes
		return partOfString
	case fixity == "prefix":
		return wording{code: source.CodeCoercionMismatch, head: fmt.Sprintf("operand of %q", name)}
	}
	t := sideOf([]string{"left", "right"}[i], name)
	switch name {
	case "==", "!=", "<", ">", "<=", ">=", "<=>":
		t.number = true
	}
	return t
}

func argumentOf(name string, i int, code string) wording {
	return wording{code: code, call: true, head: fmt.Sprintf("call to %s: argument %d", name, i+1)}
}

// readText is how the text of a report at a call names the operation that reads the argument: source is what the program
// has there, without the argument.
func readText(says wording, source string) string {
	switch {
	case says == partOfString:
		return "reads it in a string"
	case says == keyText:
		return "reads it as a hash key"
	case says == indexText:
		return "reads it as an array index"
	case says == startOfRange, says == endOfRange:
		return `reads it with ".."`
	}
	return fmt.Sprintf("reads it with %q", source)
}

// ownArgument is of argument n of a call to a sub of the file, which read says something of.
func ownArgument(name string, n int, read demand) wording {
	w := wording{code: source.CodeCoercionMismatch, own: true, dies: read.says.dies, number: read.says.number, undef: read.says.undef,
		head: fmt.Sprintf("call to %s: argument %d", name, n)}
	w.tail = fmt.Sprintf("; line %d %s", read.line, read.how)
	return w
}

var (
	partOfString = wording{code: source.CodeCoercionMismatch, head: "part of a string"}
	indexText    = wording{code: source.CodeTypeMismatch, head: "array index"}
	keyText      = wording{code: source.CodeTypeMismatch, head: "hash key"}
	askedOfCode  = wording{code: source.CodeCoercionMismatch, head: `operand of "&"`}
	startOfRange = wording{code: source.CodeCoercionMismatch, head: "start of the range"}
	endOfRange   = wording{code: source.CodeCoercionMismatch, head: "end of the range"}
)

const guarded = "Add guard: if (%s(%s)) { ... }"

const unlessGiven = ", unless other code gives %s a value"

// what an overload gives: its name, the class and the type
const (
	textGivesReference = "the overload of `%s` in %s gives %s, of which the address is taken"
	textGivesNoNumber  = "the overload of `%s` in %s gives %s, and no number"
)

const testItsUndef = "test the value with `defined`, or give it a default with `//`"

// perlsNames is what perl calls each kind of reference.
var perlsNames = map[Members]string{ScalarRef: "a SCALAR", ArrayRef: "an ARRAY", HashRef: "a HASH", CodeRef: "a CODE", GlobRef: "a GLOB"}

func notA(kind Members) wording {
	return wording{code: source.CodeTypeMismatch, dies: true, perls: true, kind: kind}
}

func undefinedAs(kind Members) wording {
	w := notA(kind)
	w.undef = true
	return w
}

// message is what is said of f, where bad does not fit.
func (t wording) message(f finding, bad Members) string {
	if !t.perls {
		verb := " expects "
		if t.code == source.CodeCoercionMismatch && !t.call && !t.own {
			verb = ": expected "
		}
		if f.missing {
			return t.head + " is missing" + t.tail
		}
		return t.head + verb + f.of.String() + ", got " + typeName(f.got) + t.tail
	}
	if t.method != "" {
		on := "unblessed reference: this is " + aType(f.got)
		switch {
		case bad == Undef:
			on = "an undefined value"
		case bad&Undef != 0:
			on = "an undefined value or " + on
		}
		return fmt.Sprintf("Can't call method %q on %s", t.method, on)
	}
	name := perlsNames[t.kind]
	if t.kind == CodeRef && bad&(Undef|Str|Boolean|DualVar) != 0 {
		name = "a subroutine"
	}
	switch {
	case bad == Undef:
		return "Can't use an undefined value as " + name + " reference"
	case bad&Undef != 0: // it is not known which of the two perl says
		other := "another reference"
		if bad&(Str|Boolean|DualVar) != 0 {
			other = "a string"
		}
		return "Can't use an undefined value or " + other + " as " + name + " reference: this is " + aType(f.got)
	case bad&(Str|Boolean|DualVar) != 0 && bad&Ref != 0:
		return "Can't use a string or another reference as " + name + " reference: this is " + aType(f.got)
	case bad&(Str|Boolean|DualVar) != 0:
		return "Can't use a string as " + name + " ref while \"strict refs\" in use: this is " + aType(f.got)
	}
	return "Not " + name + " reference: this is " + aType(f.got)
}

// weight is how much it weighs where bad does not fit.
func (t wording) weight(f finding, bad Members) source.Severity {
	switch {
	case t.dies:
		return source.Error
	case t.number, f.of&types.Num != 0 && bad&^(Str|Boolean|DualVar) == 0: // perl converts it, and warns
		return source.Warning
	}
	return source.Error
}

// onOnePath ends the note on what line gives on one path of several.
func onOnePath(line int, bad Members) string {
	what := "undef"
	if bad != Undef {
		what = typeName(bad)
	}
	return fmt.Sprintf("; line %d gives the %s, on one path of several", line, what)
}

// aType is the name of m with its article.
func aType(m Members) string {
	name := typeName(m)
	if strings.ContainsRune("AEIOU", rune(name[0])) {
		return "an " + name
	}
	return "a " + name
}

// onlySome ends the note on a sub that reads its argument on some of its ways.
const onlySome = ", on one path of several"

func lossyText(f finding) string {
	return "lossy coercion of " + typeName(f.got&f.lost) + " to " + f.of.String() + f.says.tail
}

// What is said of a list that has another number of values than its place takes. What is not here is in perl's words.
const (
	textValues     = "the value of %q is %d values here: the others become keys and values of their own"
	textNoValue    = "the value of %q is an empty list here: the next key becomes its value"
	textArguments  = "argument %d of %s is %d values here: the arguments after it move"
	textNoArgument = "argument %d of %s is an empty list here: the arguments after it move"
	textNoMethod   = "Can't locate object method %q via package %q"
	textForbidden  = "Experimental %s on scalar is now forbidden"
	textSlot       = "Type of arg %d to %s must be %s (not %s)"
	textDefined    = "Can't use 'defined(%s)' (Maybe you should just omit the defined()?)"
	textLength     = "length() used on %s (did you mean \"scalar(%s)\"?)"
	textLast       = "this keeps the last of %d values"
)
