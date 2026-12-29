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
}

func sideOf(side, op string) wording {
	return wording{code: source.CodeCoercionMismatch, head: fmt.Sprintf("%s operand of %q", side, op)}
}

// operandText is that of operand i of an operator.
func (op *Op) operandText(i int) wording {
	name, fixity := op.spelled()
	switch {
	case op.Name == "text" || op.Name == "." && op.Args[0].start == op.Start && op.Args[0].end == op.End: // the parts of a string in quotes
		return wording{code: source.CodeCoercionMismatch, head: "part of a string"}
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

var (
	indexText    = wording{code: source.CodeTypeMismatch, head: "array index"}
	keyText      = wording{code: source.CodeTypeMismatch, head: "hash key"}
	startOfRange = wording{code: source.CodeCoercionMismatch, head: "start of the range"}
	endOfRange   = wording{code: source.CodeCoercionMismatch, head: "end of the range"}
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
		if t.code == source.CodeCoercionMismatch && !t.call {
			verb = ": expected "
		}
		return t.head + verb + f.of.String() + ", got " + typeName(f.got)
	}
	name := perlsNames[t.kind]
	switch {
	case bad&Undef != 0:
		return "Can't use an undefined value as " + name + " reference"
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

func lossyText(f finding) string {
	return "lossy coercion of " + typeName(f.got&f.lost) + " to " + f.of.String()
}
