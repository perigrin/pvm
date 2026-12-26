// ABOUTME: AnalyzeNode's rules for what an aggregate holds: subscripts, slices, what fills an array or a hash, and foreach.
// ABOUTME: Also the last match's captures, $1 and on, and the value of a map block, each read from the parse tree.

package infer

import (
	"fmt"
	"maps"
	"regexp"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/types"
)

// aggregateBits is set in a type that may be more than one value.
const aggregateBits = types.Array | types.Hash

// subscript types an element: the type recorded for the elements of what holds it, `$h{k}` the type last given under k
// where k is constant. An index is a number, so a reference there is reported.
func (w *nodeWalk[N]) subscript(n N, r int) types.Type {
	list := listSlice(ruleText(n.Rule(r)))
	var idx N
	for i := range n.Children(r) {
		if c := n.Child(r, i); c.Symbol() == "expr" {
			idx = c
			w.ctx[c.ID()] = types.ScalarCtx
			if list {
				w.ctx[c.ID()] = types.ListCtx
			}
		}
	}
	w.children(n, r)
	if list {
		return types.Scalar
	}
	holder, sigil := w.elementOf(n, r)
	if sigil == "@" {
		w.checkIndex(idx)
	}
	if k, ok := w.constKey(idx); ok && sigil == "%" {
		if sym, ok := w.st.Lookup(holder); ok {
			if t, ok := sym.KeyTypes[k]; ok {
				return elementValue(t)
			}
		}
	}
	return w.element(holder)
}

// listSlice reports whether rule is a slice of a list, `(1, 2)[0, 1]` or `qw(a b)[0]`, which perly.y puts with the
// subscripts.
func listSlice(rule string) bool {
	return strings.HasPrefix(rule, "subscripted ::= PERLY_PAREN_OPEN") || strings.HasPrefix(rule, "subscripted ::= QWLIST")
}

// elementOf is what holds the element reading r of the subscript n reads, as holder names it, and the sigil of what it
// is an element of, `@` or `%`.
func (w *nodeWalk[N]) elementOf(n N, r int) (holder, sigil string) {
	sigil = "%"
	arrow := false
	for i := range n.Children(r) {
		switch n.Child(r, i).Symbol() {
		case "ARROW":
			arrow = true
		case "PERLY_BRACKET_OPEN":
			sigil = "@"
		}
	}
	return w.holder(n.Child(r, 0), arrow, sigil), sigil
}

// holder is the variable whose elements a subscript or a slice of base reads: @a for `$a[0]`, %h for `@h{a}`, and the
// scalar that holds the reference for `$r->[0]`, `$$r[0]` and `@{$r}[0, 1]`; "" where no variable is, as in `$h{a}[0]`.
func (w *nodeWalk[N]) holder(base N, arrow bool, sigil string) string {
	s, name, ok := w.variable(base)
	if ok && !arrow {
		return sigil + name
	}
	if !ok && !arrow {
		u, rule := w.unwrap(base)
		switch rule {
		case "sliceme ::= term ARROW PERLY_SNAIL", "kvslice ::= term ARROW PERLY_PERCENT_SIGN":
			s, name, ok = w.variable(u.Child(0, 0))
		case "scalar ::= CAST_DOLLAR indirob", "ary ::= CAST_SNAIL indirob", "hsh ::= CAST_PERCENT_SIGN indirob":
			ref := u.Child(0, 1)
			if e, isBlock := w.lastExpr(ref); isBlock {
				ref = e
			}
			s, name, ok = w.variable(ref)
		}
	}
	if ok && s == "$" {
		return "$" + name
	}
	return ""
}

// lastExpr is the expression a block's last statement is; false where n is no block, or its last statement is anything
// else.
func (w *nodeWalk[N]) lastExpr(n N) (N, bool) {
	n, rule := w.unwrap(n)
	if rule != "block ::= PERLY_BRACE_OPEN remember stmtseq PERLY_BRACE_CLOSE" {
		return n, false
	}
	n = n.Child(0, 2)
	for n.Readings() == 1 {
		switch ruleText(n.Rule(0)) {
		case "stmtseq ::= stmtseq fullstmt":
			n = n.Child(0, 1)
		case "fullstmt ::= barestmt", "barestmt ::= bare_statement_expression",
			"bare_statement_expression ::= sideff PERLY_SEMICOLON":
			n = n.Child(0, 0)
		case "sideff ::= expr":
			return n.Child(0, 0), true
		default:
			return n, false
		}
	}
	return n, false
}

// element is the type of one element of what name, as holder gives it, holds.
func (w *nodeWalk[N]) element(name string) types.Type {
	return elementValue(w.elemOf(name))
}

// elemOf is the type recorded for the elements of name, Unknown where there is none.
func (w *nodeWalk[N]) elemOf(name string) types.Type {
	sym, _ := w.st.Lookup(name)
	return sym.ElemType
}

// elementValue is one element whose recorded type is t, without its Undef: which element holds the undef of
// `(undef, 1)` is not known, and what fills a slot written `name => undef` is mostly not in sight.
func elementValue(t types.Type) types.Type {
	if !types.IsSubtype(types.Scalar, t) {
		t &^= types.Undef
	}
	return oneElement(t)
}

// checkIndex reports an array index that is a reference: perl 5.42.0 -w warns "Use of reference ... as array index".
func (w *nodeWalk[N]) checkIndex(idx N) {
	actual := w.typeOf(idx)
	if actual == types.Unknown || !types.IsSubtype(actual, types.Ref) {
		return
	}
	sp := idx.Span()
	w.report(Diagnostic{
		StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: argumentSeverity(actual, types.Num),
		Code: CodeTypeMismatch, Message: fmt.Sprintf("array index expects Num, got %s", actual),
	})
}

// writeElement records t, the value an assignment gives the element target reads: what holds it holds that too, and a
// constant key that alone. An aggregate nothing is recorded for stays so.
func (w *nodeWalk[N]) writeElement(target N, t types.Type) {
	u, rule := w.unwrap(target)
	if nodeRules[rule] != rSubscript || listSlice(rule) {
		return
	}
	holder, sigil := w.elementOf(u, 0)
	w.addElements(holder, t)
	if k, ok := w.constKey(u.Child(0, u.Children(0)-2)); ok && sigil == "%" {
		w.st.update(holder, func(s *Symbol) {
			if s.ElemType == types.Unknown {
				return
			}
			keys := maps.Clone(s.KeyTypes)
			if keys == nil {
				keys = map[string]types.Type{}
			}
			keys[k] = t
			s.KeyTypes = keys
		})
	}
}

// joinKeys is the type under each key two arms both know, and nothing of any other: the elements' own type covers it.
func joinKeys(a, b map[string]types.Type) map[string]types.Type {
	out := map[string]types.Type{}
	for k, t := range a {
		if u, ok := b[k]; ok {
			out[k] = types.Join(t, u)
		}
	}
	return out
}

// addElements records that name also holds elements of type t, a Scalar where t is Unknown, if what it holds is known.
func (w *nodeWalk[N]) addElements(name string, t types.Type) {
	if t == types.Unknown {
		t = types.Scalar
	}
	if w.elemOf(name) != types.Unknown {
		w.st.UpdateElemType(name, t)
	}
}

// forgetElements drops what name was known to hold.
func (w *nodeWalk[N]) forgetElements(name string) {
	w.st.update(name, func(s *Symbol) { s.ElemType, s.KeyTypes = types.Unknown, nil })
}

// firstElement is the type of the first element of init, a list typed t, as a parenthesized declaration's first
// scalar takes it: an array's element, a hash's key, a ternary's first element of either arm, and the first a sub
// returns; an initialiser that is no aggregate is t as it is.
func (w *nodeWalk[N]) firstElement(init N, t types.Type) types.Type {
	u, rule := w.unwrap(init)
	if rule == "term ::= term PERLY_QUESTION_MARK term PERLY_COLON term" {
		then, els := u.Child(0, 2), u.Child(0, 4)
		a, b := w.firstElement(then, w.typeOf(then)), w.firstElement(els, w.typeOf(els))
		if a == types.Unknown || b == types.Unknown {
			return types.Unknown
		}
		return types.Join(a, b)
	}
	if l := w.lists[u.ID()]; l.first != types.Unknown {
		t = l.first // perl 5.42.0: `sub f { return ("a", []) } my ($x) = f()` makes $x "a", and `my $x = f()` the reference
	}
	if t != types.Array && t != types.Hash && t != types.List {
		if t&aggregateBits != 0 {
			return types.Scalar
		}
		return t
	}
	if sigil, name, ok := w.variable(init); ok {
		if sigil == "%" {
			return types.Str
		}
		return w.element(sigil + name)
	}
	return oneElement(w.elemType(init))
}

// elemType is the join of the types of the elements n gives in list context, Unknown where they are not known: what an
// array filled from n holds, and what a foreach over n takes.
func (w *nodeWalk[N]) elemType(n N) types.Type {
	if items, ok := w.parenthesized(n); ok {
		return w.join(items)
	}
	if sigil, name, ok := w.variable(n); ok && sigil != "$" {
		t := w.elemOf(sigil + name)
		if sigil == "%" && t != types.Unknown {
			t = types.Join(t, types.Str) // its keys
		}
		return t
	}
	u, rule := w.unwrap(n)
	switch nodeRules[rule] {
	case rWord:
		if rule == "term ::= QWLIST" {
			return types.Str
		}
	case rSlice:
		return w.sliceElems(u, rule)
	case rSubscript:
		if strings.HasPrefix(rule, "subscripted ::= QWLIST") {
			return types.Str
		}
		if listSlice(rule) {
			return w.join(w.items(u.Child(0, 1)))
		}
	case rBinop:
		l, r := u.Child(0, 0), u.Child(0, 2)
		switch w.text(u.Child(0, 1)) {
		case "..", "...":
			// perl counts between two numbers in integers, `0..2.7` is (0, 1, 2), and steps from a string.
			if types.IsSubtype(w.typeOf(l), types.Num) && types.IsSubtype(w.typeOf(r), types.Num) {
				return types.Int
			}
			return types.Str
		case "x":
			if _, left := w.unwrap(l); w.isParens(l) || left == "term ::= QWLIST" {
				return w.elemType(l)
			}
		}
	case rBuiltin:
		if t, ok := w.builtinElems(u); ok {
			return t
		}
	}
	return oneValue(w.inList(n).t)
}

// oneValue is t, or Unknown where t may be more than one value: an aggregate's own type says nothing of its elements.
func oneValue(t types.Type) types.Type {
	if t != types.Any && t&aggregateBits != 0 {
		return types.Unknown
	}
	return t
}

// sliceElems is elemType for the slice u, read by rule: `@a[0, 1]` gives elements of @a, and `%h{a}` each key before
// its value.
func (w *nodeWalk[N]) sliceElems(u N, rule string) types.Type {
	sigil, key := "@", types.Int
	if u.Child(0, 1).Symbol() == "PERLY_BRACE_OPEN" {
		sigil, key = "%", types.Str
	}
	elem := w.elemOf(w.holder(u.Child(0, 0), false, sigil))
	if elem != types.Unknown && strings.HasPrefix(rule, "term ::= kvslice") {
		return types.Join(key, elem)
	}
	return elem
}

// builtinElems is elemType for a call n of a builtin CORE.tpm says, `:elements(...)`, the elements of; false for any
// other.
func (w *nodeWalk[N]) builtinElems(n N) (types.Type, bool) {
	name, args, _ := w.builtinCall(n)
	block, hasBlock := w.blockArg(n)
	switch w.core.elements[name] {
	case "keys":
		return types.Str, true
	case "container":
		if len(args) > 0 {
			if sigil, v, ok := w.variable(args[0]); ok {
				return w.elemOf(sigil + v), true
			}
		}
		return types.Unknown, true
	case "list":
		if _, orExpr := w.core.blockFirst(name); orExpr && !hasBlock && len(args) > 0 {
			args = args[1:]
		}
		return w.join(args), true
	case "result":
		// `map EXPR, LIST` is not typed, and neither is a block that may give other than one value.
		if hasBlock {
			if e, ok := w.lastExpr(block); ok {
				return oneValue(w.typeOf(e)), true
			}
		}
		return types.Unknown, true
	}
	return types.Unknown, false
}

// blockArg is the block a call n of a builtin starts with, `{ ... }` of `map { ... } @a`; false where it has none.
func (w *nodeWalk[N]) blockArg(n N) (N, bool) {
	for i := range n.Children(0) {
		if c := n.Child(0, i); c.Symbol() == "block" || c.Symbol() == "indirob" {
			b, rule := w.unwrap(c)
			return b, nodeRules[rule] == rBlock
		}
	}
	return n, false
}

// join is the type of an element of the list ns makes: each item's own type, or its elements' where it is an aggregate.
// An item of no known type may be anything, a Scalar beside one that is known.
func (w *nodeWalk[N]) join(ns []N) types.Type {
	t, unread := types.Unknown, false
	for _, n := range ns {
		elem := w.elemType(n)
		if w.emptyList(n) {
			continue
		}
		unread = unread || elem == types.Unknown
		t = types.Join(t, elem)
	}
	if unread && t != types.Unknown {
		return types.Join(t, types.Scalar)
	}
	return t
}

// pairs reads the key and value list items: the join of its values, and the type of the value under each constant key,
// the last given winning. Where an item may be other than one value, as `%a` in `(%a, b => 1)`, which is a key is not
// known, and nothing is.
func (w *nodeWalk[N]) pairs(items []N) (types.Type, map[string]types.Type) {
	var values []N
	keys := map[string]types.Type{}
	for i, item := range items {
		if u, _ := w.unwrap(item); !w.quoted[u.ID()] && w.flattens(item) {
			return types.Unknown, nil
		}
		if i%2 == 0 {
			continue
		}
		values = append(values, item)
		if k, ok := w.constKey(items[i-1]); ok {
			keys[k] = w.typeOf(item)
		}
	}
	return w.join(values), keys
}

// recordElemType records what sigil+name holds once init fills it: an array the elements init gives, a hash its values
// and each constant key's, and a scalar given an anonymous array or hash what that holds.
func (w *nodeWalk[N]) recordElemType(sigil, name string, init N) {
	u, rule := w.unwrap(init)
	elem, keys := types.Unknown, map[string]types.Type(nil)
	items, list := w.parenthesized(init)
	from, src, _ := w.variable(init)
	switch kind := nodeRules[rule]; {
	case sigil == "$" && kind == rAnonArray:
		elem = w.join(w.items(u.Child(0, 1)))
	case sigil == "$" && kind == rAnonHash:
		elem, keys = w.pairs(w.items(u.Child(0, 1)))
	case sigil == "$":
		return
	case sigil == "%" && list:
		elem, keys = w.pairs(items)
	case sigil == "%" && from == "%":
		elem = w.elemOf("%" + src)
	default:
		elem = w.elemType(init)
	}
	if elem != types.Unknown {
		w.st.UpdateElemType(sigil+name, elem)
		w.st.UpdateKeyTypes(sigil+name, keys)
	}
}

// aliasWritten records what a foreach's body left its variable, of type t, in the list it aliases: the scalar, or the
// elements of the array or hash, list names.
func (w *nodeWalk[N]) aliasWritten(list N, t types.Type) {
	sigil, name, ok := w.variable(list)
	switch {
	case !ok:
	case sigil != "$":
		w.addElements(sigil+name, t)
	case t != types.Scalar && t != types.Unknown:
		sym, _ := w.st.Lookup("$" + name)
		w.st.UpdateType("$"+name, types.Join(sym.Type, t))
	}
}

// quoteOp is the operator of a pattern token: qr, tr, y, s, or m, which `/x/` is too.
func quoteOp(text string) string {
	for _, op := range []string{"qr", "tr", "y", "s"} {
		if strings.HasPrefix(text, op) {
			return op
		}
	}
	return "m"
}

// pattern types a pattern token, and notes the groups a match or a substitution sets. qr// alone sets none.
func (w *nodeWalk[N]) pattern(n N) types.Type {
	switch text := w.text(n); quoteOp(text) {
	case "qr":
		return types.Regex
	case "m", "s":
		w.match = text
	}
	return types.Unknown
}

// rewrites reports whether n is a pattern that may change what it is bound to: an s, a tr or a y without /r, but for a tr
// that only counts, with an empty replacement and neither /d nor /s.
func (w *nodeWalk[N]) rewrites(n N) bool {
	u, rule := w.unwrap(n)
	if nodeRules[rule] != rPattern {
		return false
	}
	text := w.text(u)
	body := strings.TrimRight(text, "abcdefghijklmnopqrstuvwxyz")
	flags := text[len(body):]
	switch op := quoteOp(text); {
	case op == "m" || op == "qr" || strings.Contains(flags, "r"):
		return false
	case op == "s" || strings.ContainsAny(flags, "ds") || len(body) < 3 || body[len(body)-3] == '\\':
		return true
	}
	switch last := body[len(body)-2:]; last {
	case "()", "{}", "[]", "<>":
		return false
	case "))", "}}", "]]", ">>": // a bracket in the replacement
		return true
	default:
		return last[0] != last[1]
	}
}

// changed records what `++` or `--`, or with text a substitution or a transliteration, may leave target, a scalar or an
// element: a number, or a string. It may also stay what it was: an object may overload the operator, and a pattern may
// find nothing, which alone leaves an undef.
func (w *nodeWalk[N]) changed(target N, text bool) {
	target = w.assignedVar(target)
	w.dropFacts(target)
	sigil, name, scalar := w.variable(target)
	was := w.typeOf(target)
	if scalar {
		was = w.lookupVar(sigil, name) // the walk typed the $y of `(my $y = $x) =~ s/a//` before the assignment
	}
	if types.IsSubtype(was, types.Str) || types.IsSubtype(types.Scalar, was) { // Unknown is a subtype of any
		return
	}
	t := was&^types.Undef | types.Int
	if text {
		t = was | types.Str
	}
	if !scalar {
		w.writeElement(target, t)
	} else if sigil == "$" {
		w.st.UpdateType("$"+name, t)
		w.st.UpdatePossibleUndef("$"+name, t&types.Undef != 0)
	}
}

// matchResult is what `=~` gives over the pattern r in context ctx, where result is what CORE.tpm says: a match in
// scalar context is a Boolean, and a substitution a Str, `"aaa" =~ s/a/b/g` 3 and `"xxx" =~ s/a/b/g` "".
func (w *nodeWalk[N]) matchResult(r N, ctx types.Context, result types.Type) types.Type {
	u, rule := w.unwrap(r)
	if nodeRules[rule] != rPattern {
		return result
	}
	switch quoteOp(w.text(u)) {
	case "s":
		return types.Str
	case "m":
		if ctx == types.ScalarCtx {
			return types.Boolean
		}
	}
	return result
}

// bindsCaptures narrows the scalars and arrays items declares from init where that is a match: each is given a group,
// and a group is a Str. False where it is not, or there is one item.
func (w *nodeWalk[N]) bindsCaptures(items []N, init N) bool {
	if group, ok := w.parenthesized(init); ok && len(group) == 1 {
		init = group[0]
	}
	u, rule := w.unwrap(init)
	if len(items) < 2 || rule != "termbinop ::= term MATCHOP term" || w.text(u.Child(0, 1)) != "=~" {
		return false
	}
	if p, rule := w.unwrap(u.Child(0, 2)); nodeRules[rule] != rPattern || quoteOp(w.text(p)) != "m" {
		return false
	}
	for _, item := range items {
		switch sigil, name, _ := w.variable(item); sigil {
		case "$":
			w.st.UpdateType("$"+name, types.Str)
		case "@":
			w.st.UpdateElemType("@"+name, types.Str)
		}
	}
	return true
}

// uncountedGroups matches a pattern whose groups captureGroups cannot number: a name in it, a branch reset, a class with
// a parenthesis, a comment, or a variable, which may bring groups of its own.
var uncountedGroups = regexp.MustCompile(`\(\?[<'P|]|\[[^\]]*[()]|#|[$@][\w{:]`)

// capture is the type of the variable name where it is a group of the last match, `$1`: a Str, and an Int where the
// group matches digits alone. A block's matches are not in force after it, as perl 5.42.0 restores the groups.
func (w *nodeWalk[N]) capture(name string) (types.Type, bool) {
	k, err := strconv.Atoi(name)
	if err != nil || k < 1 {
		return types.Unknown, false
	}
	p := quotePattern(w.match)
	if groups := captureGroups(p); k <= len(groups) && isNumericOnlyGroup(groups[k-1]) && !uncountedGroups.MatchString(p) {
		return types.Int, true
	}
	return types.Str, true
}
