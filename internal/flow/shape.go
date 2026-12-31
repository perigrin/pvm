// ABOUTME: What a node of the tree is by its rule, for the walk of compile.go: its kind, its items, the variable it names.
// ABOUTME: Each looks at the tree alone, and at nothing that is declared.

package flow

import (
	"regexp"
	"strconv"
	"strings"
)

// kind is what a grammar rule makes of its node.
type kind int

const (
	other kind = iota
	aPass      // it has what the one node in it has
	aBlock
	aScope // a statement whose variables end with it
	aFor
	aCatch
	aSub
	anAnonSub
	aSigVar
	aPackage
	aUse
	aField
	aMy
	aLocal
	aDo
	aBuiltin
	aCall
	aMethod
	aList
	aParens
	aThing
	aBareWord
	aVariable
	aGlob
	aLastIndex
	aCast
	aSubscript
	aSlice
	anAssign
	anInfix
	aPrefix
	anIncDec
	aTernary
	aRefgen
	anAnonRef
	aPattern
)

// kindOf is the kind of the rule text.
func kindOf(text string) kind {
	symbol, right, _ := strings.Cut(text, " ::= ")
	one := !strings.Contains(right, " ")
	first, _, _ := strings.Cut(right, " ")
	switch symbol {
	case "term":
		switch first {
		case "THING":
			return aThing
		case "QWLIST", "BAREWORD":
			return aBareWord
		case "PERLY_PAREN_OPEN":
			return aParens
		case "REFGEN":
			return aRefgen
		case "KW_LOCAL":
			return aLocal
		case "sliceme", "kvslice":
			return aSlice
		case "NOTOP":
			return aPrefix
		case "UNIOP", "PLUGEXPR", "KW_REQUIRE", "FUNC0", "FUNC0OP", "FUNC1":
			return aBuiltin
		case "PMFUNC":
			return aPattern
		case "amper", "NOAMP", "UNIOPSUB", "FUNC0SUB":
			return aCall
		case "LOOPEX":
			return other
		case "term":
			if strings.HasPrefix(right, "term ARROW") {
				return aCast
			}
			return aTernary
		}
		return aPass
	case "listop":
		switch {
		case first == "LSTOPSUB":
			return aCall
		case first == "term", strings.HasPrefix(first, "METHCALL"):
			return aMethod
		}
		return aBuiltin
	case "subscripted":
		if strings.HasSuffix(right, "PERLY_PAREN_CLOSE") {
			return aCall
		}
		return aSubscript
	case "termbinop", "termrelop", "termeqop", "relopchain", "eqopchain", "expr":
		switch {
		case one:
			return aPass
		case strings.Contains(right, " ASSIGNOP "):
			return anAssign
		}
		return anInfix
	case "termunop":
		switch {
		case first == "PERLY_PLUS":
			return aPass
		case first == "term", first == "PREINC", first == "PREDEC":
			return anIncDec
		}
		return aPrefix
	case "listexpr":
		if !one {
			return aList
		}
	case "myterm":
		if first == "PERLY_PAREN_OPEN" {
			return aParens
		}
	case "scalar", "ary", "hsh":
		return aVariable
	case "arylen":
		return aLastIndex
	case "star":
		return aGlob
	case "sliceme", "kvslice", "gelem":
		if !one {
			return aCast
		}
	case "anonymous":
		if first == "PERLY_BRACKET_OPEN" || first == "HASHBRACK" {
			return anAnonRef
		}
		return anAnonSub
	case "barestmt":
		if first == "PLUGSTMT" {
			return anAnonSub
		}
	case "termdo":
		return aDo
	case "myattrterm":
		return aMy
	case "fielddecl":
		return aField
	case "block", "mblock":
		return aBlock
	case "sigslurpelem", "sigscalarelem":
		return aSigVar
	case "catch_paren":
		return aCatch
	case "amper", "subname", "methodname":
		return aBareWord
	case "indirob":
		if first == "BAREWORD" || first == "PRIVATEREF" {
			return aBareWord
		}
	case "bare_statement_for":
		return aFor
	case "bare_statement_if", "bare_statement_unless", "bare_statement_while", "bare_statement_until", "bare_statement_given",
		"bare_statement_when", "bare_statement_try_catch":
		return aScope
	case "bare_statement_phaser", "bare_statement_sub_signature", "bare_statement_sub_traditional":
		return aSub
	case "bare_statement_class_declaration", "bare_statement_class_definition", "bare_statement_package_declaration",
		"bare_statement_package_definition":
		return aPackage
	case "bare_statement_utilize":
		return aUse
	case "optexpr", "optlistexpr", "nexpr", "texpr", "iexpr", "mexpr", "mnexpr", "condition", "sideff":
	default:
		return other
	}
	if one {
		return aPass
	}
	return other
}

// core is what gives n its value: n, or the node below it that a pass leads to, its kind, and its rule. A node of
// several readings has neither.
func core(n node) (node, kind, string) {
	for n.Readings() == 1 {
		text := rule(n, 0)
		k := kindOf(text)
		at := n.Children(0) - 1
		if k != aPass || at < 0 || n.Child(0, at).Readings() == 0 {
			return n, k, text
		}
		n = n.Child(0, at)
	}
	return n, other, ""
}

// items is the terms of a list.
func items(n node) []node {
	if empty(n) {
		return nil
	}
	switch u, _, text := core(n); text {
	case "listexpr ::= listexpr PERLY_COMMA term":
		return append(items(u.Child(0, 0)), u.Child(0, 2))
	case "listexpr ::= listexpr PERLY_COMMA":
		return items(u.Child(0, 0))
	}
	return []node{n}
}

// lastItem is the last of items(n), found without the ones before it.
func lastItem(n node) (node, bool) {
	for !empty(n) {
		switch u, _, text := core(n); text {
		case "listexpr ::= listexpr PERLY_COMMA term":
			return u.Child(0, 2), true
		case "listexpr ::= listexpr PERLY_COMMA":
			n = u.Child(0, 0)
		default:
			return n, true
		}
	}
	return n, false
}

// parenthesized is the items in n where it is written in parentheses.
func parenthesized(n node) ([]node, bool) {
	u, k, _ := core(n)
	switch {
	case k != aParens:
		return nil, false
	case u.Children(0) == 3:
		return items(u.Child(0, 1)), true
	}
	return nil, true
}

// leavesUnder is the tokens below n, through its first reading.
func leavesUnder(n node) []node {
	if n.Readings() == 0 {
		return []node{n}
	}
	var out []node
	for _, k := range kids(n, 0) {
		out = append(out, leavesUnder(k)...)
	}
	return out
}

func squeezed(s string) string { return strings.Join(strings.Fields(s), "") }

// variable is the variable that n is, as `$x`: `${x}` is one too. It is "" for any other.
func (c *compiler) variable(n node) string {
	for {
		u, k, text := core(n)
		if k == aVariable && u.Children(0) == 1 {
			s := squeezed(c.text(u))
			if len(s) < 2 {
				return ""
			}
			if s[1] == '{' && strings.HasSuffix(s, "}") {
				s = s[:1] + s[2:len(s)-1]
			}
			return s
		}
		switch text {
		case "my_var ::= scalar", "my_var ::= ary", "my_var ::= hsh", "my_scalar ::= scalar",
			"fieldvar ::= scalar", "fieldvar ::= ary", "fieldvar ::= hsh":
			n = u.Child(0, 0)
		default:
			return ""
		}
	}
}

// words is the words of a list, and whether each is there to read: strings, bare words and `qw`.
func (c *compiler) words(list node) (out []string, ok bool) {
	for _, it := range items(list) {
		if in, ok := parenthesized(it); ok {
			for _, x := range in {
				more, ok := c.words(x)
				if !ok {
					return nil, false
				}
				out = append(out, more...)
			}
			continue
		}
		u, _, text := core(it)
		minus := ""
		if text == "termunop ::= PERLY_MINUS term" { // `-uninitialized`
			minus = "-"
			it = u.Child(0, 1)
			u, _, text = core(it)
		}
		s := c.text(u)
		switch fixed, constant := constantString(s); {
		case text == "term ::= QWLIST" && minus == "":
			out = append(out, strings.Fields(quoted(s).body)...)
		case text == "term ::= BAREWORD" && u.Span() == it.Span(), text == "term ::= THING" && versionWord.MatchString(s):
			out = append(out, minus+s)
		case text == "term ::= THING" && constant:
			out = append(out, minus+fixed)
		default:
			return nil, false
		}
	}
	return out, true
}

// versionWord is a version, as `use Module VERSION` has one.
var versionWord = regexp.MustCompile(`^v?[0-9][0-9._]*$`)

// versionAtLeast is whether word, which follows a `use`, is perl 5.minor or later.
func versionAtLeast(word string, minor int) bool {
	if !versionWord.MatchString(word) {
		return false
	}
	dotted := word[0] == 'v' || strings.Count(word, ".") > 1
	parts := strings.Split(strings.TrimPrefix(strings.ReplaceAll(word, "_", ""), "v"), ".")
	major, _ := strconv.Atoi(parts[0])
	have := 0
	if len(parts) > 1 {
		if !dotted {
			parts[1] = (parts[1] + "000")[:3]
		}
		have, _ = strconv.Atoi(parts[1])
	}
	return major > 5 || major == 5 && have >= minor
}

// colons is name with perl's old separator written as the other.
func colons(name string) string { return strings.ReplaceAll(name, "'", "::") }

// plainPackage is package name spelled one way: `::Foo` and `main::Foo` are `Foo`.
func plainPackage(name string) string {
	name = strings.TrimPrefix(colons(name), "::")
	for strings.HasPrefix(name, "main::") {
		name = strings.TrimPrefix(name, "main::")
	}
	return name
}

// qualify is the full name of name in package pkg, spelled one way: main's is `main::f`, and `main::A::f` is `A::f`.
func qualify(name, pkg string) string {
	if !strings.Contains(name, "::") {
		name = pkg + "::" + name
	}
	name = strings.TrimPrefix(name, "::")
	for strings.HasPrefix(name, "main::") {
		name = name[len("main::"):]
	}
	if !strings.Contains(name, "::") {
		name = "main::" + name
	}
	return name
}

// bareName is name without its package.
func bareName(name string) string { return name[strings.LastIndex(name, ":")+1:] }
