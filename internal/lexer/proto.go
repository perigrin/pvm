// ABOUTME: The prototype scan: a balanced (...) after `sub NAME` taken as an opaque string.
// ABOUTME: perl decides prototype-vs-signature on the feature flag, not the contents.

package lexer

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// scanPrototype takes a balanced `(...)` directly after `sub NAME` as one
// token, without lexing its contents.
//
// The contents are sigils that are not variables. Measured before this
// existed:
//
//	"sub f ($$) { 1 }"      Operator(()  Variable($$))
//	"sub f (\@\@) { 1 }"    Operator(\)  Variable(@\)  Variable(@))
//
// The first swallowed the closing paren into the variable, which takes the
// rest of the declaration with it.
//
// perl scans this with scan_str (toke.c:5923) -- the same routine that reads
// a quote-like body -- and spec §5.5.2 records it as "a balanced (...) as an
// opaque string".
func scanPrototype(l *lexer) bool {
	if !l.expectPrototype || l.pos >= len(l.src) || l.src[l.pos] != '(' {
		return false
	}
	// A signature, not a prototype. perl's own test is the feature and not
	// the contents (toke.c:5923, `if (*s == '(' && !is_sigsub)`), because
	// `($a, $b)` is a valid prototype spelling too -- it just means
	// something else. Measured:
	//
	//	perl -e 'sub f ($$) {1} print prototype(\&f)'              $$
	//	perl -e 'use v5.36; sub g ($a,$b) {1} print prototype(\&g)' (undef)
	//
	// `:prototype(...)`'s argument is a prototype either way: it is where
	// the prototype goes when the feature is on.
	if (l.signatures || l.methodHead) && !l.atPrototypeAttribute() {
		l.expectPrototype = false
		l.sigPending = true
		return false
	}

	start := l.pos
	depth := 0
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		l.pos++
		switch c {
		case '\\':
			// A backslash in a prototype quotes the next character, so it
			// cannot close the group. `(\@\@)` is two array references.
			if l.pos < len(l.src) {
				l.pos++
			}
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				l.expectPrototype = false
				l.emit(Prototype, start)
				return true
			}
		case '\n':
			// Unterminated. perl croaks "Prototype not terminated"; an LSP
			// cannot, so the cursor is put back and the parens lex as
			// ordinary tokens. Round-trip holds either way.
			// shortcut: perl's scan_str reads a prototype across lines, which
			// this does not, so `sub A(` newline `) {1}` is not read as empty.
			// Upgrade when an unterminated prototype can be told apart.
			l.peekEnd = max(l.peekEnd, l.pos)
			l.pos = start
			l.expectPrototype = false
			return false
		}
	}
	l.peekEnd = max(l.peekEnd, l.pos)
	l.pos = start
	l.expectPrototype = false
	return false
}

// scanAttrArg takes an attribute's argument, the balanced `(...)` touching its name, as one Prototype token: toke.c's
// yyl_colon reads it with scan_str, as it does a prototype, so its text is no Perl. It is for a caller with a hook,
// the chart; the parser reads the argument's tokens. A class's `:isa(Base 1.2)` keeps its tokens, since it loads Base.
func scanAttrArg(l *lexer) bool {
	n := len(l.toks)
	if l.hook == nil || l.src[l.pos] != '(' || n == 0 || !l.toks[n-1].AttrName || l.toks[n-1].End != l.pos ||
		l.decl == declClass && string(l.src[l.toks[n-1].Start:l.pos]) == "isa" {
		return false
	}
	start, depth := l.pos, 0
	for ; l.pos < len(l.src); l.pos++ {
		switch l.src[l.pos] {
		case '\\':
			l.pos++
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				l.pos++
				l.emit(Prototype, start)
				return true
			}
		}
	}
	l.peekEnd = len(l.src)
	l.pos = start
	return false
}

// declState is where a my, our, state, field or class declaration stands, for the attributes that may follow.
type declState uint8

const (
	declNone  declState = iota
	declWord            // after the word, or the class name after it
	declList            // in its (...)
	declVars            // after its variables, where a : begins attributes
	declAttrs           // in its attributes
	declClass           // in a class's head
)

// noteDecl moves decl past the token just emitted. toke.c takes any : that a name follows, where an operator may stand
// after `my $x`, for an attribute's (yyl_colon, under PL_in_my): `$c ? my $x : f(1)` is an error.
func (l *lexer) noteDecl(k Kind, start int) {
	was, text := l.decl, string(l.src[start:l.pos])
	l.decl = declNone
	switch {
	case was == declList:
		if l.decl = declList; k == CloseBracket && text == ")" {
			l.decl = declVars
		}
	case was == declClass && k != Semicolon && text != "{":
		l.decl = declClass
	case was == declVars && text == ":":
		l.decl = declAttrs
	case was == declAttrs && (k == Prototype || text == ":"):
		l.decl = declAttrs
		if k == Prototype {
			l.expect = XOperator
		}
	case was == declAttrs && k == Word && !endsAttributes(text):
		l.decl, l.expect = declAttrs, XOperator
		l.toks[len(l.toks)-1].AttrName = true
	case was == declWord && k == Variable:
		l.decl = declVars
	case was == declWord && k == Operator && text == "(":
		l.decl = declList
	case was == declWord && (k == Word && text != "sub" && text != "method" || text == "\\"):
		l.decl = declWord
	case k == Word && l.declares(text):
		if l.decl = declWord; text == "class" {
			l.decl = declClass
		}
	}
}

// declares is whether word, just emitted, begins a declaration of variables or of a class.
func (l *lexer) declares(word string) bool {
	switch word {
	case "my", "our":
	case "state":
		if !l.told.State {
			return false
		}
	case "field", "class":
		if !l.told.Class {
			return false
		}
	default:
		return false
	}
	i := l.significantBefore(len(l.toks) - 1)
	return !l.afterArrow(l.toks[len(l.toks)-1].Start) && !l.toks[len(l.toks)-1].AttrName &&
		(i < 0 || l.toks[i].Kind != FuncSigil && string(l.src[l.toks[i].Start:l.toks[i].End]) != "sub")
}

// endsAttributes is whether word, where an attribute's name may stand, is an operator or a statement modifier that
// ends the list, as toke.c's yyl_colon has it: `my $x :Foo if 1`.
func endsAttributes(word string) bool {
	switch word {
	case "or", "and", "for", "foreach", "unless", "if", "while", "until":
		return true
	}
	return false
}

// atPrototypeAttribute reports whether the `(` at l.pos is the argument of
// a `:prototype` attribute: the word `prototype` touches it, after a `:`
// (`sub f : prototype($;$)` is the same attribute, measured on 5.42.0).
// In typed Perl `:context(...)` lexes as one too; see sigilAttribute.
func (l *lexer) atPrototypeAttribute() bool {
	n := len(l.toks)
	c := l.significantBefore(n - 1)
	if c < 0 {
		return false
	}
	word, colon := l.toks[n-1], l.toks[c]
	return word.Kind == Word && word.End == l.pos && l.sigilAttribute(string(l.src[word.Start:word.End])) &&
		colon.End-colon.Start == 1 && l.src[colon.Start] == ':'
}

// sigilAttribute reports whether an attribute named word takes prototype
// sigils as its argument: `:prototype(...)`, and in typed Perl
// `:context(...)`, whose `:context($)` would otherwise lex `$)` as a
// variable. A `.tpm`'s return type says which context selects a candidate
// (RFC 0001, "Context selects by return type"), so the declaration reader
// refuses `:context` by name, which it can once the attribute lexes whole.
// perl has no `:context`, so ordinary source scans it as any other
// attribute.
func (l *lexer) sigilAttribute(word string) bool {
	return word == "prototype" || l.typed && word == "context"
}

// noteSubName tracks whether a prototype may start at the next `(`, and
// reports whether the token just emitted was a declaration's NAME.
//
// The return value is what the expect transition needs: after `sub NAME` a
// BLOCK comes next, not a term, which is perl's PREBLOCK (toke.c:6636 for a
// sub, 8862 for a package).
//
// Only directly after the keyword -- otherwise `f ($x)` and `my ($a, $b)`
// would scan their parens as prototypes.
func (l *lexer) noteSubName(k Kind, start int) bool {
	// An attribute's argument touches its name; until its `)` the head
	// stays open.
	open := k == Operator && l.pos-start == 1 && l.src[start] == '('
	if k != Whitespace && k != Comment && (l.attrArgDepth > 0 || open && l.inSubAttrs && l.touchesAttributeName(start)) {
		switch {
		case open:
			l.attrArgDepth++
		case k == CloseBracket && l.src[start] == ')':
			l.attrArgDepth--
		}
		return true
	}
	switch k {
	case Whitespace, Comment:
		// Trivia between `sub`, the name and the `(` does not reset the
		// state: `sub  f  ($$)` is one declaration.
		return false
	case Operator:
		// An attribute's colon, which opens or continues a sub's attribute
		// list. The list sits between the name (or the `sub` itself, for an
		// anonymous one) and the body, and a BLOCK still follows it, so the
		// colon must not clear the block expectation. Measured before this,
		// `sub f :lvalue { 1 }` lexed its `{` as an anonymous hash's and the
		// whole body was lost.
		//
		// Exactly one byte, so `Foo::bar`'s `::` -- emitted as one token --
		// is a qualified name and not an attribute.
		if l.inSubAttrs && l.pos-start == 1 && l.src[start] == ':' {
			l.sawAttrColon = true
			return true
		}
		l.closeDeclHead()

	case Word:
		word := l.src[start:l.pos] // made a string only for a name
		// An attribute's name. `:prototype(...)`'s argument IS a prototype,
		// so it must be scanned as one opaque token: `$)` is a real perl
		// punctuation variable, and without this the closing paren is
		// swallowed into a Variable and the sub body goes with it. Measured
		// on `sub :prototype($) { 1 }`:
		//
		//	Operator(:) Word(prototype) Operator(() Variable($))
		//
		// Any other attribute's argument is not perl at all, and the parser
		// scans it by balancing brackets; only `prototype`'s contents can
		// break that, because only they can hide a `)`.
		if l.sawAttrColon {
			l.toks[len(l.toks)-1].AttrName = true
			l.expectPrototype = l.sigilAttribute(string(word))
			return true
		}
		// `sub:` at a statement's start is a label, as any word's is: perl
		// 5.44.0 deparses `sub: ();` as written, and FuzzParser's `sub:(` +
		// newline + `)`, canon'd `sub: ()`, re-read with a prototype. Blanks
		// may stand before the colon, as perl skips them: `sub :y` is a
		// label and a transliteration (FuzzParser's find).
		colon := skipSpaceFrom(l.src, l.pos)
		labelled := colon+1 < len(l.src) && l.src[colon] == ':' && l.src[colon+1] != ':' &&
			(l.expect == XState || l.expect == XBlock)
		switch {
		case string(word) == "sub" && labelled:
			l.closeDeclHead()
		case string(word) == "sub" || string(word) == "method" && l.classSyntax:
			l.sawSubWord = true
			l.anonHead = true
			l.sawPackageWord = false
			l.methodHead = string(word) == "method"
			// An ANONYMOUS sub's prototype or signature follows the keyword
			// directly: `sub (&) { ... }`, `sub ($x) { ... }`. A named one's
			// follows its name, and the name resets this below. After `->`
			// the word is a method name and its parens are arguments.
			//
			// `sub` only: `method` is a keyword under the class feature
			// alone, which the lexer does not track, and elsewhere it is an
			// ordinary name -- op/args.t calls `method('foo', 'bar')`.
			l.expectPrototype = string(word) == "sub" && !l.afterArrow(start)
			// An ANONYMOUS sub's attribute list starts right here, with no
			// name between: `my $f = sub :lvalue { 1 }`.
			l.inSubAttrs = true
		case string(word) == "package" || string(word) == "class":
			// A package or class name is also followed by a block or a
			// semicolon, but never by a prototype.
			l.sawPackageWord = true
			l.sawSubWord = false
			l.anonHead = false
			l.expectPrototype = false
			l.inSubAttrs = false
		case l.sawSubWord:
			// The name after `sub`. A prototype may follow it, and so may an
			// attribute list, and so may a block.
			l.sawSubWord = false
			l.anonHead = false
			l.noteLexSub(string(word))
			l.expectPrototype = true
			l.inSubAttrs = true
			return true
		case l.sawPackageWord:
			l.sawPackageWord = false
			l.sawPackageName = true
			// `class` is a package's keyword only under the class feature.
			if i := l.significantBefore(len(l.toks) - 1); i >= 0 &&
				string(l.src[l.toks[i].Start:l.toks[i].End]) == "class" {
				// shortcut: the class feature is read for the whole file, not
				// to the end of its block. Upgrade when the lexer scopes features.
				if l.classFeature {
					l.enterPackage(string(word))
				}
				l.classSyntax = true
			} else {
				l.enterPackage(string(word))
			}
			l.expectPrototype = false
			// `class Point :isa(Shape) { }`. A class's attributes take the
			// same shape, and the block after them is still a block.
			l.inSubAttrs = true
			return true
		default:
			l.closeDeclHead()
		}
	case Number, Quote:
		// `package Foo 1.0 { }`, `class Point v1.0.0 :isa(Shape) { }`: a
		// version after a package or class name is part of the head, and
		// the block after it is still the body.
		if l.sawPackageName {
			l.sawPackageName = false
			return true
		}
		l.closeDeclHead()
	case Prototype:
		// `sub f ($$) { ... }` -- the block still follows the prototype, and
		// so may an attribute list: `sub f () :lvalue { }`.
		l.expectPrototype = false
		l.inSubAttrs = true
		return true
	default:
		l.closeDeclHead()
	}
	return false
}

// closeDeclHead clears every declaration-shape carry at once.
//
// They are one state -- "a declaration's head is still open" -- spread over
// four booleans, and clearing three of four is the bug this exists to make
// impossible.
func (l *lexer) closeDeclHead() {
	l.sawSubWord = false
	l.anonHead = false
	l.methodHead = false
	l.sawPackageWord = false
	l.sawPackageName = false
	l.expectPrototype = false
	l.sawAttrColon = false
	l.inSubAttrs = false
	l.attrArgDepth = 0
}

// noteSignatureParens keeps sigDepth: the `(` a pending signature was waiting
// for opens it, parens inside a default expression nest, and the `)` that
// returns to depth 0 closes it. Any other significant token first means the
// parens never came.
func (l *lexer) noteSignatureParens(k Kind, start int) {
	if k == Whitespace || k == Comment {
		return
	}
	paren := byte(0)
	if l.pos-start == 1 && (l.src[start] == '(' || l.src[start] == ')') {
		paren = l.src[start]
	}
	if l.sigPending {
		l.sigPending = false
		if paren == '(' {
			l.sigDepth = 1
		}
		return
	}
	if l.sigDepth == 0 {
		// A signature after an attribute list: `sub f :lvalue ($x) {...}`.
		// An attribute's own argument touches its name (toke.c tests
		// `*d == '('` right after it), so a `(` inside the list that does
		// not is the signature.
		if paren == '(' && l.signatures && l.inSubAttrs && !l.touchesAttributeName(start) {
			l.sigDepth = 1
		}
		return
	}
	switch paren {
	case '(':
		l.sigDepth++
	case ')':
		l.sigDepth--
	}
}

// bareSignatureSigil reports whether the sigil at start is a signature
// element on its own -- a placeholder, `($a, $)` -- rather than the start of
// a variable name. toke.c reads signature elements with yyl_sigvar for
// exactly this, and its comment names the trap: "the general yylex code
// would otherwise try to interpret whatever follows as a var; e.g. ($, ...)
// would be seen as the var '$,'".
//
// Only at depth 1, where elements are, and only at an element's start,
// after the `(` or a `,`: a default expression is ordinary code, and `$)`
// inside one is still the effective gid.
func (l *lexer) bareSignatureSigil(start int) bool {
	if l.sigDepth != 1 || start+1 >= len(l.src) {
		return false
	}
	i := l.significantBefore(len(l.toks))
	if i < 0 || l.toks[i].End-l.toks[i].Start != 1 || !byteIn(l.src[l.toks[i].Start], "(,") {
		return false
	}
	if l.nameAfterSpace(start+1) > start+1 {
		return false // `$\n a`: the name is past the space.
	}
	r, _ := utf8.DecodeRune(l.src[start+1:])
	return !identStart(r, l.utf8Pragma)
}

// containerTypeSigil reports whether a `%` in operator position is a hash
// parameter's sigil after a container type, `List[Str] %h` in a typed
// signature (RFC 0001, "A slurpy takes no bare element type"), or a typed
// `our`'s, `our Hash[Str|Undef] %Config` (RFC 0001, "Typed variables").
// The `]` before it closes a `[` that follows a type name, a Word; an
// element's `]` in a default, `$a[0] % 2`, closes one that follows a
// variable, and its `%` stays modulo. Typed Perl only: ordinary source
// never reads it.
func (l *lexer) containerTypeSigil() bool {
	if !l.typed || l.sigDepth > 1 {
		return false
	}
	i := l.significantBefore(len(l.toks))
	for depth := 0; i >= 0; i = l.significantBefore(i) {
		switch l.src[l.toks[i].Start] {
		case ']':
			depth++
		case '[':
			depth--
		}
		if depth == 0 {
			break
		}
	}
	if i < 0 || l.src[l.toks[i].Start] != '[' {
		return false
	}
	name := l.significantBefore(i)
	return name >= 0 && l.toks[name].Kind == Word
}

// touchesAttributeName reports whether the token just before start is an
// attribute's name -- a Word after a `:` -- ending exactly there. The `sub`
// of an anonymous sub is a Word too, and `sub($x)` is its signature.
func (l *lexer) touchesAttributeName(start int) bool {
	n := len(l.toks)
	if n < 3 {
		return false
	}
	prev, colon := l.toks[n-2], l.toks[n-3]
	return prev.Kind == Word && prev.End == start &&
		colon.End-colon.Start == 1 && l.src[colon.Start] == ':'
}

// afterArrow reports whether the significant token before start is `->`.
func (l *lexer) afterArrow(start int) bool {
	i := l.significantBefore(len(l.toks) - 1)
	return i >= 0 && l.toks[i].End-l.toks[i].Start == 2 &&
		string(l.src[l.toks[i].Start:l.toks[i].End]) == "->"
}

// lexSub is a lexical sub's name and the bracket depth of its scope.
type lexSub struct {
	name  string
	depth int
	open  bool // in lexSubBodies: its body's `{` has opened
	proto subProto
}

// subProto is what a sub's prototype has the lexer expect after its name.
type subProto byte

const (
	protoTerm  subProto = iota // a term: no prototype, or one of neither kind below
	protoEmpty                 // an operator: `()`
	protoBlock                 // a block where a `{` follows: it opens with `&`
)

// declaredAs is a sub's prototype and the byte its declaration gave it at.
type declaredAs struct {
	proto subProto
	at    int
}

// declaredAt is the entry of a sub declared at byte at. Without replaced nothing reads the byte, and it stays 0, so that a
// checkpoint after an edit still equals the one before it (TokenCache).
func (l *lexer) declaredAt(p subProto, at int) declaredAs {
	if l.replaced == nil {
		at = 0
	}
	return declaredAs{p, at}
}

// noteLexSub records a sub NAME just emitted if a `my`, `state` or `our`
// stands before its `sub`: a lexical sub, in scope until its block closes.
// perl lets one shadow a quote operator -- measured on 5.42.0,
// `{ my sub s { 42 } print s(1) }` prints 42 and `s/a/b/` after the block
// substitutes again.
func (l *lexer) noteLexSub(word string) {
	sub := l.significantBefore(len(l.toks) - 1)
	if sub < 0 {
		return
	}
	decl := l.significantBefore(sub)
	if decl < 0 {
		return
	}
	switch string(l.src[l.toks[decl].Start:l.toks[decl].End]) {
	case "my", "state", "our":
		l.lexSubBodies = append(l.lexSubBodies, lexSub{name: word, depth: len(l.brackets)})
	}
}

// settleLexSub brings the innermost of lexSubBodies into scope at the token
// just emitted, if that is the `;` of a forward declaration or the `}`
// closing its body: measured on 94e50866, `sub foo {"P"} my sub foo { "L" .
// (@_ ? "" : foo(1)) } print foo` prints LP, and after `my sub foo; sub foo
// { ... }` the body's foo is the lexical sub.
func (l *lexer) settleLexSub(start int) {
	n := len(l.lexSubBodies)
	if n == 0 || l.pos-start != 1 {
		return
	}
	b := &l.lexSubBodies[n-1]
	switch c := l.src[start]; {
	case c == '{' && !b.open && len(l.brackets) == b.depth+1:
		b.open = true
	case c == ';' && !b.open && len(l.brackets) == b.depth,
		c == '}' && b.open && len(l.brackets) == b.depth:
		l.lexSubs = append(l.lexSubs, lexSub{name: b.name, depth: b.depth, proto: b.proto})
		l.lexSubBodies = l.lexSubBodies[:n-1]
	}
}

// lexSubCall is whether the Word just emitted at start is where toke.c looks
// a lexical sub in scope up in the pad (yyl_keylookup): no operator is
// expected, and it is not a string or a label, which toke.c settles first --
// a word before `=>`, a lone word in a subscript (autoquoted), a label
// (`foo: {`) or the label after last, next, redo, goto or dump.
func (l *lexer) lexSubCall(start int) bool {
	if l.expect == XOperator || l.expect == XPostDeref ||
		!l.lexSubInScope(string(l.src[start:l.pos])) && !l.overridden(start) {
		return false
	}
	rest := l.src[skipSpaceFrom(l.src, l.pos):]
	if bytes.HasPrefix(rest, []byte("=>")) {
		return false
	}
	label := len(rest) > 0 && rest[0] == ':' && !bytes.HasPrefix(rest, []byte("::"))
	if label && (l.expect == XState || l.expect == XBlock) {
		return false
	}
	if l.inSubscript() && autoquoted(l.src, start, l.pos) {
		return false
	}
	if p := l.significantBefore(len(l.toks) - 1); p >= 0 {
		switch string(l.src[l.toks[p].Start:l.toks[p].End]) {
		case "last", "next", "redo", "goto", "dump", "CORE::dump":
			return false
		}
	}
	return true
}

// overridden is whether the word just emitted at start is a builtin a sub
// takes the place of (toke.c's yyl_secondclass_keyword), as replaced tells.
// For lock that is any sub of the name, so one the file declares counts.
func (l *lexer) overridden(start int) bool {
	w := l.src[start:l.pos]
	if l.hook != nil && string(w) == "lock" {
		if _, ok := l.declaredSub("lock"); ok {
			return true
		}
	}
	if l.expect == XState && (isPhaser(string(w)) || string(w) == "AUTOLOAD" || string(w) == "DESTROY") {
		return false // toke.c declares it there without a look at any sub, and has a plain word elsewhere
	}
	return l.replaced != nil && perlKeywords[string(w)] && l.replaced(string(w), l.pkg(), start) >= 0
}

// autoquoted is whether the word at src[start:end] is a subscript's lone
// word, which toke.c reads as a string (yyl_leftcurly): only spaces and tabs
// and an optional `-` between the `{` and it, and only spaces and tabs
// between it and the `}`. `$h{-foo}` is a string, `$h{\nfoo}` a call.
func autoquoted(src []byte, start, end int) bool {
	blank := func(c byte) bool { return c == ' ' || c == '\t' }
	i := start - 1
	for i >= 0 && blank(src[i]) {
		i--
	}
	if i >= 0 && src[i] == '-' {
		for i--; i >= 0 && blank(src[i]); i-- {
		}
	}
	for end < len(src) && blank(src[end]) {
		end++
	}
	return i >= 0 && src[i] == '{' && end < len(src) && src[end] == '}'
}

// closeLexSubScope drops the lexical subs declared inside a block that has
// just closed.
func (l *lexer) closeLexSubScope() {
	l.closePragmaScope()
	for len(l.lexSubs) > 0 && l.lexSubs[len(l.lexSubs)-1].depth > len(l.brackets) {
		l.lexSubs = l.lexSubs[:len(l.lexSubs)-1]
	}
	for len(l.packages) > 0 && l.packages[len(l.packages)-1].depth > len(l.brackets) {
		l.packages = l.packages[:len(l.packages)-1]
	}
}

// prevWordIs reports whether the significant token before the one just
// emitted is the word w.
func (l *lexer) prevWordIs(w string) bool {
	i := l.significantBefore(len(l.toks) - 1)
	return i >= 0 && l.toks[i].Kind == Word && string(l.src[l.toks[i].Start:l.toks[i].End]) == w
}

// enterPackage puts name in force from `package NAME`: to the end of the
// enclosing block, or through its own block in `package NAME VERSION {}`.
func (l *lexer) enterPackage(name string) {
	depth := len(l.brackets)
	i := skipSpaceAndPodFrom(l.src, l.pos)
	if i < len(l.src) && (isDigit(l.src[i]) || l.src[i] == 'v') {
		for i < len(l.src) && (isWordByte(l.src[i]) || l.src[i] == '.') {
			i++
		}
		i = skipSpaceAndPodFrom(l.src, i)
	}
	if i < len(l.src) && l.src[i] == '{' {
		depth++
	}
	if n := len(l.packages); n > 0 && l.packages[n-1].depth == depth {
		l.packages = l.packages[:n-1]
	}
	l.packages = append(l.packages, lexSub{name: absPackage(name), depth: depth})
}

// skipSpaceAndPodFrom is skipSpaceAndCommentsFrom that also skips a POD
// block, from a line opening with `=` and a letter through its `=cut` line.
func skipSpaceAndPodFrom(src []byte, i int) int {
	for i = skipSpaceAndCommentsFrom(src, i); i+1 < len(src) && src[i] == '=' && isAsciiLetter(src[i+1]) && (i == 0 || src[i-1] == '\n'); i = skipSpaceAndCommentsFrom(src, i) {
		for i < len(src) && !isPodCut(src[i:i+lineLen(src[i:])]) {
			i += lineLen(src[i:])
			if i < len(src) {
				i++
			}
		}
		i += lineLen(src[i:])
	}
	return i
}

// absPackage is a package's name in full: package names are absolute, `'`
// is `::`, and a leading `::` or `main::` names the same package without it.
func absPackage(name string) string {
	name = strings.TrimPrefix(strings.ReplaceAll(name, "'", "::"), "::")
	for strings.HasPrefix(name, "main::") {
		name = name[len("main::"):]
	}
	if name == "" {
		return "main"
	}
	return name
}

// qualify is a sub's name in full, as gv_fetchpvn reads it: a qualified
// name's package is absolute, and a bare name is in the package in force
// unless gv_is_in_main puts it in main.
func (l *lexer) qualify(name string) string {
	name = strings.ReplaceAll(name, "'", "::")
	if i := strings.LastIndex(name, "::"); i >= 0 {
		return absPackage(name[:i]) + "::" + name[i+2:]
	}
	if inMain(name) {
		return "main::" + name
	}
	return l.pkg() + "::" + name
}

// pkg is the package in force.
func (l *lexer) pkg() string {
	if n := len(l.packages); n > 0 {
		return l.packages[n-1].name
	}
	return "main"
}

// inMain is gv.c's S_gv_is_in_main: the names that are main's in every
// package, and every name that does not open as an identifier.
func inMain(name string) bool {
	switch name {
	case "_", "INC", "ENV", "SIG", "ARGV", "STDIN", "STDOUT", "STDERR", "ARGVOUT":
		return true
	}
	return name == "" || name[0] < utf8.RuneSelf && !isAsciiLetter(name[0]) && name[0] != '_'
}

// lexSubInScope reports whether a lexical sub of this name is in scope.
func (l *lexer) lexSubInScope(name string) bool {
	_, ok := l.lexSubNamed(name)
	return ok
}

// lexSubNamed is the lexical sub in scope that name is: the last declared.
func (l *lexer) lexSubNamed(name string) (lexSub, bool) {
	for i := len(l.lexSubs) - 1; i >= 0; i-- {
		if l.lexSubs[i].name == name {
			return l.lexSubs[i], true
		}
	}
	return lexSub{}, false
}

// declaredSub is the prototype of the sub the word w names, and whether the
// file declares it before here: a lexical sub in scope, else the sub of its
// name in full (qualify). One that another sub replaced since counts as
// declared nowhere.
func (l *lexer) declaredSub(w string) (p subProto, declared bool) {
	if s, ok := l.lexSubNamed(w); ok {
		return s.proto, true
	}
	q := l.qualify(w)
	d, declared := l.subs[q]
	if declared && l.replaced != nil {
		if i := strings.LastIndex(q, "::"); l.replaced(q[i+2:], q[:i], l.pos) > d.at {
			return protoTerm, false
		}
	}
	return d.proto, declared
}

// declaredBrace is how the word at start, the last lexed, has
// the `{` after it read where it calls a sub the file declares: a block after
// a prototype that opens with `&`, an anonymous hash after any other that
// takes an argument. ReadDefault for any other word.
func (l *lexer) declaredBrace(start int) Reading {
	if len(l.subs) == 0 && len(l.lexSubs) == 0 || l.expect == XOperator || l.expect == XPostDeref || l.globStar ||
		!l.peekIsOpenBrace() {
		return ReadDefault
	}
	w := string(l.src[start:l.pos])
	if perlKeywords[w] && !l.lexSubCall(start) || !l.mayCall(len(l.toks)-1) {
		return ReadDefault
	}
	switch p, declared := l.declaredSub(w); {
	case !declared || p == protoEmpty:
		return ReadDefault
	case p == protoBlock:
		return ReadBlock
	}
	return ReadList
}

// declaredNiladic is whether the word at start is a sub's with the empty
// prototype. One the file declares nowhere under its name in full reads as a
// constant of another package's does, for a module may export it here: the
// chart decides such a word by its scope (Cursor.Candidate).
func (l *lexer) declaredNiladic(start int) bool {
	w := l.src[start:l.pos]
	if len(l.lexSubs) == 0 && !l.constSubs[string(w[bytes.LastIndexAny(w, ":'")+1:])] {
		return false // no name is made in full for a word no constant has
	}
	p, declared := l.declaredSub(string(w))
	return p == protoEmpty || !declared && l.constSubs[string(w)]
}

// The states of noteConstSub.
const (
	constNone      = iota
	constSawUse    // `use`
	constSawPragma // `use constant`
	constInHash    // `use constant {`
	constSawSub    // `sub`
	constSawName   // `sub NAME`, its name in constKey
)

// noteConstSub records a name declared with the empty prototype, which
// perl's lexer sees in its symbol table: `use constant NAME`, each key of
// `use constant { K => ... }`, and `sub NAME ()`. Measured on 5.42.0,
// `prototype "main::X"` is "" for all three.
func (l *lexer) noteConstSub(k Kind, start int) {
	if k == Whitespace || k == Comment {
		return
	}
	text := l.src[start:l.pos] // made a string only for a name
	if l.subs == nil {
		l.subs = map[string]declaredAs{}
	}
	proto := func(name string, p subProto) {
		if n := len(l.lexSubBodies); n > 0 && l.lexSubBodies[n-1].name == name && !l.lexSubBodies[n-1].open {
			l.lexSubBodies[n-1].proto = p
		}
		if !l.constLexical {
			l.ownDecls()
			l.subs[l.qualify(name)] = l.declaredAt(p, start)
		}
	}
	declare := func(name string) {
		proto(name, protoEmpty)
		if l.constLexical {
			return
		}
		if l.constSubs == nil {
			l.constSubs = map[string]bool{}
		}
		l.constSubs[name[strings.LastIndexAny(name, ":'")+1:]] = true
	}
	switch l.constState {
	case constSawUse:
		if k == Word && string(text) == "constant" {
			l.constState = constSawPragma
			return
		}
	case constSawPragma:
		switch {
		case k == Word:
			declare(string(text))
		case k == Quote && len(text) >= 2 && (text[0] == '\'' || text[0] == '"'):
			declare(string(text[1 : len(text)-1]))
		case string(text) == "{":
			l.constState, l.constDepth, l.constKey = constInHash, 1, ""
			return
		}
	case constInHash:
		switch {
		case string(text) == "{" || string(text) == "[" || string(text) == "(":
			l.constDepth++
		case k == CloseBracket:
			if l.constDepth--; l.constDepth == 0 {
				l.constState = constNone
			}
		case l.constDepth == 1 && string(text) == "=>" && l.constKey != "":
			declare(l.constKey)
		case l.constDepth == 1 && k == Word:
			l.constKey = string(text)
			return
		case l.constDepth == 1 && k == Quote && len(text) >= 2 && (text[0] == '\'' || text[0] == '"'):
			l.constKey = string(text[1 : len(text)-1])
			return
		}
		l.constKey = ""
		return
	case constSawSub:
		if k == Word {
			// A `my` or `state` sub is lexSubs', in scope only in its block.
			decl := ""
			if d := l.significantBefore(l.significantBefore(len(l.toks) - 1)); d >= 0 {
				decl = string(l.src[l.toks[d].Start:l.toks[d].End])
			}
			l.constLexical = decl == "my" || decl == "state"
			if !l.constLexical {
				l.ownDecls()
				l.subs[l.qualify(string(text))] = l.declaredAt(protoTerm, start)
			}
			l.constState, l.constKey = constSawName, string(text)
			return
		}
	case constSawName:
		// The prototype, perl stripping its spaces (S_strip_spaces), is
		// after the name or in the attribute list: `sub A :lvalue
		// :prototype() {1}`.
		// shortcut: the first prototype is read, where perl takes a later
		// `:prototype(...)` over the parens (`sub A($) :prototype() {1}`),
		// and no other attribute is read, `:const` among them (`sub A :const
		// {1} A *^R`, which perl refuses). Upgrade when a declaration's
		// prototype and attributes are read whole.
		switch {
		case k == Prototype && len(l.toks) > 1 && l.toks[len(l.toks)-2].AttrName && !l.prevWordIs("prototype"):
			return // another attribute's argument, `:Foo()`
		case k == Prototype && len(bytes.TrimSpace(text[1:len(text)-1])) == 0:
			declare(l.constKey)
		case k == Prototype && bytes.HasPrefix(bytes.TrimLeft(text[1:], "; "), []byte("&")):
			proto(l.constKey, protoBlock)
		// `:prototype(` across lines is no Prototype token but its parens.
		case string(text) == "(" && l.prevWordIs("prototype"):
			if i := skipSpaceFrom(l.src, l.pos); i < len(l.src) && l.src[i] == ')' {
				declare(l.constKey)
			}
			return
		case string(text) == ":" || string(text) == ")" || k == Word:
			return
		}
	}
	switch {
	case k == Word && string(text) == "use":
		l.constState, l.constLexical = constSawUse, false
	case k == Word && string(text) == "sub":
		l.constState = constSawSub
	default:
		l.constState = constNone
	}
}

// Features are the features the lexer reads by: whether `sub f (...)` holds a signature, whether `class NAME` opens a
// package and `method` declares, and whether `state` declares.
type Features struct{ Signatures, Class, State bool }

// FeatureHook answers a lex that opts in (State.WithFeatures) which of Features are on from byte end, just past the `;`
// or `}` ending toks, given those on before it. use is the index in toks of the use or no whose statement the `;` ends,
// -1 where it ends none. The answer holds to the end of the enclosing block. It must depend on nothing else: a lattice
// asks it once for each state it reaches a byte in.
type FeatureHook interface {
	After(toks []Token, use, end int, on Features) Features
}

// featureScope is the features in force before the first change made at bracket depth depth.
type featureScope struct {
	depth int
	on    Features
}

// openUse is a use or no at byte start whose statement, at bracket depth depth, has not ended.
type openUse struct{ depth, start int }

// WithFeatures is s for a lex that asks h which of Features are on, in place of reading them from the file's own words
// for the whole file as Tokenize does. Neither is on at byte 0.
func (s State) WithFeatures(h FeatureHook) State {
	s.l.hook = h
	return s
}

// WithReplaced is s for a lex that asks f from which byte the sub that word names, at byte at and in package pkg, is one
// the file's own words do not show: imported or assigned over the file's, or standing in a builtin's place. It is the
// last such byte, at itself for one that no sub of the file's own takes the place of, -1 for none. f must depend on
// nothing else, as FeatureHook.
func (s State) WithReplaced(f func(word, pkg string, at int) int) State {
	s.l.replaced = f
	return s
}

// opensUse is whether the word just emitted, a use or no, is the keyword: not a hash key, a method's or a sub's name.
func (l *lexer) opensUse() bool {
	if next := l.src[skipSpaceFrom(l.src, l.pos):]; bytes.HasPrefix(next, []byte("=>")) || bytes.HasPrefix(next, []byte("}")) {
		return false
	}
	if i := l.significantBefore(len(l.toks) - 1); i >= 0 {
		switch string(l.src[l.toks[i].Start:l.toks[i].End]) {
		case "->", "&", "sub", "method":
			return false
		}
	}
	return true
}

// noteFeatures asks the hook, where one is set, at each `;` that ends a use or no and at each `}`, a block's changes
// undone first, and sets what the token just emitted leaves in force. A use ends at the `;` of the bracket depth it
// began at, whatever its arguments hold, or with the block it stands in.
// shortcut: in a fork of the lattice a use more than historyTail behind its `;` is not found, so its names are not
// read, though the hook's answer for the byte is; upgrade if a use lists a user word among so many names.
func (l *lexer) noteFeatures(k Kind, start int) {
	for n := len(l.toldScopes); n > 0 && l.toldScopes[n-1].depth > len(l.brackets); n-- {
		l.told, l.toldScopes = l.toldScopes[n-1].on, l.toldScopes[:n-1]
	}
	open := len(l.openUses)
	for open > 0 && l.openUses[open-1].depth > len(l.brackets) {
		open--
	}
	l.openUses = l.openUses[:open]
	atDepth := open > 0 && l.openUses[open-1].depth == len(l.brackets)
	use, text := -1, l.src[start:l.pos]
	switch {
	case k == Word && (string(text) == "use" || string(text) == "no") && l.opensUse():
		if atDepth { // a statement no `;` ended, which perl refuses
			l.openUses = l.openUses[:open-1]
		}
		l.openUses = append(l.openUses, openUse{len(l.brackets), start})
	case k == Semicolon && atDepth:
		began := l.openUses[open-1].start
		l.openUses = l.openUses[:open-1]
		for i := len(l.toks) - 1; i >= 0 && l.toks[i].Start >= began; i-- {
			if l.toks[i].Start == began {
				use = i
			}
		}
		fallthrough
	case k == CloseBracket && text[0] == '}':
		if on := l.hook.After(l.toks, use, l.pos, l.told); on != l.told {
			if n := len(l.toldScopes); n == 0 || l.toldScopes[n-1].depth != len(l.brackets) {
				l.toldScopes = append(l.toldScopes, featureScope{len(l.brackets), l.told})
			}
			l.told = on
		}
	}
	l.signatures, l.classFeature, l.classSyntax = l.told.Signatures, l.told.Class, l.told.Class
}
