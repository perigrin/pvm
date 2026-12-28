// ABOUTME: Values the source gives: how perl reads a number, what type a value has, and the operators that are worked out.
// ABOUTME: Only what perl would work out itself before the program runs, and prints exactly as here, is worked out.

package flow

import (
	"math"
	"strconv"
	"strings"
)

// constant is one value: a number, a string, or, where truthy is set, what `!` gives.
type constant struct {
	text   string
	number float64
	kind   constantKind
}

type constantKind uint8

const (
	aString constantKind = iota
	aNumber
	aTruth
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
	n := c.number
	switch c.kind {
	case aTruth:
		if c.truth() {
			return True
		}
		return False
	case aString: // a number only where it is what perl prints for it, so that nothing of its text is lost
		if c.text == "" || strings.Trim(c.text, "-+.e0123456789") != "" {
			return Str
		}
		var err error
		if n, err = strconv.ParseFloat(c.text, 64); err != nil || printed(n) != c.text || strings.Contains(c.text, "e") && math.Abs(n) >= 1 && math.Abs(n) < 1<<64 {
			return Str // "1e+16" is a whole number of 64 bits for perl, and is printed as one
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

// exact is the largest whole number up to which this package counts as perl does, which has 64-bit integers too.
const exact = 1 << 53

// fold is the value of operator name with constant operands, where it is worked out here. shortcut: `<=>`, `cmp`, `x`, %,
// the bit operators and the builtins are not, and have their declared result, which is wider; stage 2 adds them.
func fold(name string, args []Operand) *constant {
	for _, a := range args {
		if a.kind != literal {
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
	switch name {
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
