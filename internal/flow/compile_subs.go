// ABOUTME: What sub a name is where perl compiles a call of it, and whether it takes the call's number of arguments.
// ABOUTME: It knows the file's declarations, those the loader read, and what was not read that may bring another.

package flow

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/source"
	"tamarou.com/pvm/internal/types"
)

// declaration is a declaration of a sub: its prototype with its parentheses, "" where it has none or it is not known; its
// name as perl's errors have it; and the byte it is in force from.
type declaration struct {
	proto, name string
	pos         int
	body        bool // it gives the sub its code, as an import does too
	lexical     bool
	parens      bool // the prototype stands after the name, where a signature may
	signature   bool // the loader says that it may be one
	rvalue      bool // the file declares it, and not `:lvalue`
	maybe       bool // perl may not have it
}

// head is what a declaration of a sub says before its body.
type head struct {
	name, proto                            string
	lexical, ours, method, hasBody, lvalue bool
	parens                                 bool // the prototype stands after the name
}

func (c *compiler) head(n node, r int) (h head) {
	attr, prefixed := "", false
	var look func(k node)
	look = func(k node) {
		switch k.Symbol() {
		case "KW_SUB_named", "KW_SUB_named_sig", "KW_METHOD_named":
			h.method = h.method || k.Symbol() == "KW_METHOD_named"
			prefixed = prefixed || c.loaded.Prefixed(k.Span().Start)
		case "KW_MY":
			h.lexical, h.ours = true, c.text(k) == "our"
		case "sigsub_or_method_named":
			for i := range k.Children(0) {
				look(k.Child(0, i))
			}
		case "subname":
			h.name = colons(c.text(k))
		case "proto":
			h.proto = c.text(k)
		case "subattrlist":
			attr, h.lvalue = c.attributes(k)
		case "optsubbody", "optsigsubbody":
			h.hasBody = k.Readings() != 1 || !strings.HasSuffix(rule(k, 0), "PERLY_SEMICOLON")
		}
	}
	for _, k := range kids(n, r) {
		look(k)
	}
	if prefixed {
		h.proto = "" // a signature, whatever the feature
	}
	if h.parens = attr == ""; !h.parens {
		h.proto = attr // perl takes it over one after the name
	}
	return h
}

// attributes is the prototype that an attribute list gives, and whether it has `lvalue`.
func (c *compiler) attributes(n node) (proto string, lvalue bool) {
	c.each(n, func(a node) {
		for r := range a.Readings() {
			if a.Symbol() == "attr" {
				switch c.text(a.Child(r, 0)) {
				case "prototype":
					if a.Children(r) == 2 {
						proto = c.text(a.Child(r, 1))
					}
				case "lvalue":
					lvalue = true
				}
			}
		}
	})
	return proto, lvalue
}

// sub walks a declaration of a sub. It is in force from the end of the body.
func (c *compiler) sub(n node, r int) {
	h, end := c.head(n, r), n.Span().End
	full, own := qualify(h.name, c.pkg), h.lexical && !h.ours
	known := false // it is another declaration of a lexical one
	if x := c.find("&" + h.name); !h.lexical && !h.method && x != nil {
		// `sub f` where `my sub f` or `our sub f` is in scope is that one.
		full, own, known = x.sub, !x.ours, true
	} else if own {
		full = fmt.Sprintf("&%s at %d", h.name, n.Span().Start)
	}
	c.within(n, func() {
		if h.method {
			c.bring(lexical{name: "$self"})
		}
		c.children(n, r)
	})
	if bareName(colons(h.name)) == "BEGIN" || c.text(n.Child(r, 0)) == "BEGIN" { // `BEGIN {}` has no name of its own
		c.begins(n)
	}
	if h.name == "" {
		return
	}
	if h.hasBody || h.lexical {
		s := symbol(h.name, SymSubroutine, n.Span())
		if !own {
			s.full = full
		}
		c.declares[n] = s
	}
	d := declaration{proto: h.proto, name: full, pos: end, body: h.hasBody, lexical: own, parens: h.parens}
	if own {
		d.name = h.name
		if was := c.subs[full]; known && !h.hasBody && len(was) > 0 && (was[len(was)-1].body || h.proto == "") {
			return // perl keeps the prototype it has
		}
	} else {
		// perl keeps the attribute of an earlier `sub f :lvalue;`.
		d.rvalue = !h.lvalue && !slices.ContainsFunc(c.subs[full], func(d declaration) bool { return !d.rvalue })
	}
	c.declare(full, d)
	if h.lexical {
		c.bring(lexical{name: "&" + h.name, sub: full, ours: h.ours, at: n.Span()})
	}
}

// ownImports are the modules whose subs are made in the package that uses them. Another exports its own.
var ownImports = map[string]bool{"constant": true, "subs": true, "BEGIN": true}

// declaredSub is the declaration of the sub name that is in force at byte pos: a lexical one; else one in CORE::GLOBAL that
// takes a builtin's place, where no import of the package's does; else the latest of an import, one of the file, one of
// a module by its full name and a function of builtin::. One without a body changes nothing where there is one with it.
func (c *compiler) declaredSub(name string, pos int) (d declaration, ok bool) {
	if name == "" {
		return d, false
	}
	name = colons(name)
	full := qualify(name, c.pkg)
	if x := c.find("&" + name); x != nil {
		if !x.ours {
			all := c.subs[x.sub]
			return all[len(all)-1], true
		}
		name, full = x.sub, x.sub
	}
	var all []declaration
	i, found := c.imported(name, pos)
	if g, global := c.override(name, pos); global && !(found && i.Overrides()) {
		return declaration{proto: g.Prototype, name: "CORE::GLOBAL::" + name, pos: g.Pos, body: true, signature: g.MaybeSignature}, true
	}
	if found {
		d := declaration{proto: i.Prototype, name: full, pos: i.Pos, body: i.Module != "subs", signature: i.MaybeSignature}
		if !ownImports[i.Module] && !strings.HasSuffix(i.Module, ".pl") { // a file is no package
			d.name = qualify(bareName(full), i.Module)
		}
		all = append(all, d)
	}
	all = append(all, c.subs[full]...)
	if proto, ok := load.Builtins()[full]; ok {
		all = append(all, declaration{proto: proto, name: full, body: true})
	}
	for _, s := range c.defined[full] {
		all = append(all, declaration{proto: s.Prototype, name: full, pos: s.Pos, body: true, signature: s.MaybeSignature})
	}
	slices.SortStableFunc(all, func(a, b declaration) int { return cmp.Compare(a.pos, b.pos) })
	for _, a := range all {
		if a.pos <= pos && (a.body || !d.body) {
			d, ok = a, true
		}
	}
	return d, ok
}

// imported is the latest import of the sub or variable name that is in force at byte pos.
func (c *compiler) imported(name string, pos int) (found load.Decl, ok bool) {
	take := func(ds []load.Decl) {
		for _, d := range ds {
			if d.Pos <= pos && d.Pos >= found.Pos && !(d.Lexical && c.ended(d.Pos, pos)) {
				found, ok = d, true
			}
		}
	}
	take(c.decls[qualify(name, c.pkg)])
	take(c.decls["&"+name])
	return found, ok
}

// ended is whether a block around byte from ended before byte pos.
func (c *compiler) ended(from, pos int) bool {
	for start, end := range c.blocks {
		if start < from && from < end && end <= pos {
			return true
		}
	}
	return false
}

// override is the latest sub in CORE::GLOBAL that perl calls for the builtin name.
func (c *compiler) override(name string, pos int) (found load.Decl, ok bool) {
	for _, d := range c.decls["CORE::GLOBAL::"+name] {
		if d.Replaces && d.Pos <= pos {
			found, ok = d, true
		}
	}
	return found, ok
}

// overriding is the sub that perl may call for the builtin name.
func (c *compiler) overriding(name string, pos int) (load.Decl, bool) {
	if d, ok := c.imported(name, pos); ok && d.Overrides() {
		return d, true
	}
	return c.override(name, pos)
}

// gap is whether something between bytes from and pos that was not read may have declared the sub name, or changed it.
// The loader says of no module what it could not read of the subs in it.
func (c *compiler) gap(name string, from, pos int) bool {
	if d, _ := c.declaredSub(name, pos); d.maybe {
		return true
	}
	return from < 0 && strings.Contains(strings.TrimSuffix(name, "::"), "::") && len(c.loaded.Loaded) > 0 ||
		slices.ContainsFunc(c.loaded.Errors, func(e *load.CompileError) bool { return from < e.Pos && e.Pos <= pos }) ||
		len(c.unread(name, from, pos)) > 0
}

// unread is the imports between bytes from and pos that were not read and may bring the sub name.
func (c *compiler) unread(name string, from, pos int) (out []load.Unread) {
	for _, u := range c.loaded.Unread {
		if !u.Hints && from < u.Pos && u.Pos <= pos && (u.Name == "" || bareName(u.Name) == bareName(name)) {
			out = append(out, u)
		}
	}
	return out
}

func firstUnread(unread []load.Unread, may func(load.Unread) bool) *load.Unread {
	if i := slices.IndexFunc(unread, may); i >= 0 {
		return &unread[i]
	}
	return nil
}

// --- the number of arguments ---

// builtin checks a call of a builtin.
func (c *compiler) builtin(n node, r int) {
	word := n.Child(r, 0)
	if word.Symbol() == "FUNC" && n.Children(r) == 1 && (quoteLike(c.text(word)) || strings.IndexByte("\"`<", c.text(word)[0]) >= 0) {
		return // a string that interpolates, or a command
	}
	name := c.text(word)
	if c.loaded.TermKeyword(word.Span().Start) {
		return // a module's word, which wins over any sub
	}
	args := c.arguments(n, r)
	if d, ok := c.overriding(name, n.Span().Start); ok {
		if !d.PrototypeKnown && c.fitsPrototype(name, n, args) {
			c.fitsDeclared(name, n, args, false, false)
		}
		return
	}
	if _, word, _, ok := c.slot(n, r); ok && n.Readings() == 1 && !startsWith[c.text(word)] && c.gap(c.text(word), -1, word.Span().Start) {
		return // what is taken for a handle may be a sub's call
	}
	c.builtinArity(name, n, args)
	c.containers(name, n, args)
}

// containers reports an argument of the builtin written that is no array or hash where its prototype wants one, and an
// array or a hash that `length` or `defined` is given.
func (c *compiler) containers(written string, n node, args []node) {
	name := strings.TrimPrefix(written, "CORE::")
	rests := c.mayOverride(written, n.Span().Start)
	for i, slot := range protoSlots(c.core.Protos[name]) {
		want := map[string]string{`\@`: "array", `\[%@]`: "hash or array"}[slot]
		if want == "" || i >= len(args) {
			continue
		}
		switch is, what := c.shape(args[i]); {
		case is == '$':
			c.refuse(args[i], source.CodeTypeMismatch, fmt.Sprintf(textForbidden, name), rests)
		case what != "" && (is != '%' || want == "array") && is != '@':
			c.refuse(args[i], source.CodeTypeMismatch, fmt.Sprintf(textSlot, i+1, name, want, what), rests)
		}
	}
	if len(args) != 1 || name != "length" && name != "defined" {
		return
	}
	arg := c.chosen(args[0])
	is, _ := c.shape(arg)
	if is != '@' && is != '%' {
		return
	}
	of := map[byte]string{'@': "@array", '%': "%hash"}[is]
	if name == "defined" {
		c.refuse(args[0], source.CodeTypeMismatch, fmt.Sprintf(textDefined, of), rests)
		return
	}
	if c.quiet.syntax || rests != nil && rests.Module == "" {
		return
	}
	of = cmp.Or(c.variable(inner(arg)), of)
	d := source.Diagnostic{StartByte: uint32(args[0].Span().Start), EndByte: uint32(args[0].Span().End), Severity: source.Warning,
		Code: source.CodeTypeMismatch, Message: fmt.Sprintf(textLength, of, map[byte]string{'@': "", '%': "keys "}[is]+of)}
	if rests != nil {
		d.Unread = *rests
	}
	c.report(d)
}

// shape is whether arg is an array, a hash or one value, by its sigil, or '1' for a constant, and what perl calls it in an
// error where it is a hash or a constant. It is 0 where that is not certain: a sub may be a constant that is a list.
func (c *compiler) shape(arg node) (is byte, what string) {
	u, k, text := core(inner(arg))
	switch k {
	case aVariable, aCast:
		switch {
		case strings.HasPrefix(text, "ary ::="), text == "term ::= term ARROW CAST_SNAIL":
			return '@', ""
		case strings.HasPrefix(text, "hsh ::="), text == "term ::= term ARROW CAST_PERCENT_SIGN":
			if x := c.find(c.variable(u)); x != nil && !x.ours || strings.HasPrefix(c.text(arg), "my") {
				return '%', "private hash"
			}
			return '%', "hash dereference"
		case strings.HasPrefix(text, "scalar ::="):
			return '$', ""
		}
	case aSubscript, aSlice, aMethod, anAnonRef, aRefgen:
		return '$', ""
	case aThing:
		if what, _ := c.noScalar(u); what != "" {
			return '1', what
		}
	}
	return 0, ""
}

// chosen is what arg is where a number or a string that is written chooses it: perl drops the test as it compiles.
func (c *compiler) chosen(arg node) node {
	for {
		u := inner(arg)
		if u.Readings() != 1 || rule(u, 0) != aChoice {
			return arg
		}
		test := c.text(inner(u.Child(0, 0)))
		is, ok := literalNumber(test)
		if s, quoted := constantString(test); quoted {
			is, ok = text(s), true
		}
		if !ok {
			return arg
		}
		arg = u.Child(0, 4-2*btoi(is.truth()))
	}
}

// inner is arg without what stands around it and leaves it what it is: parentheses, `my` and `local`.
func inner(arg node) node {
	for {
		u, k, _ := core(arg)
		in, ok := parenthesized(u)
		switch {
		case ok && len(in) == 1:
			arg = in[0]
		case (k == aMy || k == aLocal) && u.Children(0) == 2:
			arg = u.Child(0, 1)
		default:
			return u
		}
	}
}

// arguments is what the builtin call n is given.
func (c *compiler) arguments(n node, r int) (args []node) {
	for _, k := range kids(n, r)[1:] {
		switch k.Symbol() {
		case "expr", "optexpr", "listexpr", "optlistexpr", "term":
			args = append(args, items(k)...)
		}
	}
	return args
}

// builtinArity reports the call n of the builtin written, as `CORE::name` too, where perl does not compile it with the
// number of its arguments.
func (c *compiler) builtinArity(written string, n node, args []node) {
	name, k := strings.TrimPrefix(written, "CORE::"), len(args)
	if rests := c.mayOverride(written, n.Span().Start); rests != nil && !c.core.Strong[name] {
		c.other[n.Span().Start] = rests
	}
	fits, most := c.takes(name)
	if fits == nil || fits(k) || slices.ContainsFunc(args, func(a node) bool { return !c.counted(a) }) {
		return
	}
	if k == 0 && slices.ContainsFunc(c.core.Operators, func(op tpm.Operator) bool { return op.Name == name && op.Fixity == "prefix" }) {
		return // `not()`: an empty list is its operand
	}
	few := false
	for more := k + 1; more <= most; more++ {
		few = few || fits(more)
	}
	switch {
	case few:
		c.refuse(n, source.CodeCallArity, "Not enough arguments for "+name, c.mayOverride(written, n.Span().Start))
	case !c.takesMore(name):
		c.refuse(n, source.CodeCallArity, "Too many arguments for "+name, c.mayOverride(written, n.Span().Start))
	}
}

// takes is what CORE.tpm says of how many arguments the builtin name takes, nil where it says nothing, and the most that
// one of its candidates names: one that takes none up to that takes none beyond.
func (c *compiler) takes(name string) (fits func(int) bool, most int) {
	least, most := protoArity(c.core.Protos[name])
	if sigs := c.core.Signatures[name]; len(sigs) > 0 {
		for _, s := range sigs {
			most = max(most, len(s.Params))
		}
		return func(k int) bool { return types.Accepts(sigs, k) }, most
	}
	if c.core.Protos[name] == "" {
		return nil, 0
	}
	upTo := most
	return func(k int) bool { return k >= least && (upTo < 0 || k <= upTo) }, max(least, most)
}

// takesMore is whether perl compiles a call of the builtin name with more arguments than it takes: `:extra_args`, or a
// prototype that is one handle or one reference.
func (c *compiler) takesMore(name string) bool {
	proto := strings.Trim(c.core.Protos[name], "()")
	return c.core.ExtraArgs[name] || proto == "*" || proto == ";*" || strings.HasPrefix(proto, `\[`) && strings.IndexByte(proto, ']') == len(proto)-1
}

// counted is whether arg is certainly one argument of a builtin: a variable, an array too, or what is one value. perl
// takes others as the items they hold or as one, by the builtin and by the form.
func (c *compiler) counted(arg node) bool {
	_, k, _ := core(arg)
	return k == aVariable || !c.flattens(arg)
}

// mayOverride is what was not read that may make the word name at byte pos another sub's than the builtin's, as refuse
// takes it. A sub of the file by the name may take the place of a weak keyword, which CORE.tpm does not mark.
func (c *compiler) mayOverride(name string, pos int) *load.Unread {
	if strings.HasPrefix(name, "CORE::") {
		return nil
	}
	gated := load.FeatureGated(name) // its feature is the scope's, whatever the package
	if u := firstUnread(c.loaded.Unread, func(u load.Unread) bool {
		return u.Pos <= pos && (u.Name == "" || bareName(u.Name) == name) && (!u.Hints || gated) && (u.Module == "" || u.In(c.pkg) || gated)
	}); u != nil {
		return u
	}
	if _, ok := c.declaredSub(name, pos); ok || slices.ContainsFunc(c.loaded.Decls, func(d load.Decl) bool {
		return d.Pos <= pos && strings.HasPrefix(qualify(colons(d.Name), d.Package), "CORE::GLOBAL::")
	}) {
		return &load.Unread{}
	}
	return nil
}

// protoArity is the least and the most arguments that a prototype takes, -1 for any number.
func protoArity(proto string) (least, most int) {
	p := strings.Trim(strings.Join(strings.Fields(proto), ""), "()")
	optional := false
	for i := 0; i < len(p); i++ {
		switch p[i] {
		case ';':
			optional = true
			continue
		case '@', '%':
			return least, -1
		case '\\':
			i++
			if j := strings.IndexByte(p[i:], ']'); i < len(p) && p[i] == '[' && j > 0 {
				i += j
			}
		case '_': // perl lets it out too
			optional = true
		}
		most++
		if !optional {
			least++
		}
	}
	return least, most
}

// flattens is whether arg may give a call another number of values than one. The form says it, and no type.
func (c *compiler) flattens(arg node) bool {
	if in, ok := parenthesized(arg); ok {
		return len(in) != 1 || c.flattens(in[0])
	}
	u, k, text := core(arg)
	s := c.text(u)
	switch k {
	case aSubscript:
		return strings.HasPrefix(text, "subscripted ::= PERLY_PAREN_OPEN") || strings.HasPrefix(text, "subscripted ::= QWLIST")
	case aPrefix, aLastIndex, aGlob, anIncDec, anAnonRef, anAnonSub:
		return false
	case aVariable:
		return !strings.HasPrefix(text, "scalar ::=")
	case aThing:
		return strings.HasPrefix(s, "<") && (!strings.HasPrefix(s, "<<") || s == "<<>>")
	case aCast:
		return !strings.HasPrefix(text, "gelem ::=") && !strings.HasSuffix(text, "CAST_STAR")
	case aBareWord:
		if text != "term ::= QWLIST" {
			return c.gap(s, -1, u.Span().Start) // it may be a sub
		}
		return len(strings.Fields(quoted(s).body)) != 1
	case aMy, aLocal:
		return u.Children(0) != 2 || c.flattens(u.Child(0, 1))
	case anAssign:
		return c.flattens(u.Child(0, 0))
	case aRefgen:
		of, k, text := core(u.Child(0, 1))
		if k == aMy && of.Children(0) == 2 {
			_, list := parenthesized(of.Child(0, 1))
			return list
		}
		return k != aVariable && (text != "term ::= amper" || !ampersand(of.Child(0, 0))) && c.flattens(u.Child(0, 1))
	case aPattern:
		how := quoted(s).how
		return how != "s" && how != "y" && how != "tr" && how != "qr"
	case aTernary:
		return c.flattens(u.Child(0, 2)) || c.flattens(u.Child(0, 4))
	case anInfix:
		left, right := u.Child(0, 0), u.Child(0, 2)
		switch c.text(u.Child(0, 1)) {
		case "..", "...":
			return true
		case "||", "//", "&&", "or", "and":
			return c.flattens(right)
		case "=~": // a match gives its groups, by a string or qr// too
			of, k, _ := core(right)
			return k != aPattern || quoted(c.text(of)).how == "qr" || c.flattens(right)
		case "x":
			_, list := parenthesized(left)
			_, _, text := core(left)
			return list || text == "term ::= QWLIST"
		}
		return false
	case aBuiltin:
		if u.Children(0) == 1 && u.Child(0, 0).Symbol() == "FUNC" {
			return command(s) || !strings.HasPrefix(s, "<<") && s[0] != '"' && quoted(s).how != "qq"
		}
		name := strings.TrimPrefix(c.text(u.Child(0, 0)), "CORE::")
		sigs := c.core.Signatures[name]
		return name != "undef" && (len(sigs) == 0 || slices.ContainsFunc(sigs, func(s types.Signature) bool {
			return s.Returns == types.Any || s.Returns&(types.Array|types.Hash) != 0 && types.IsSubtype(s.Returns, types.List)
		}))
	}
	return true
}

// ampersand is whether the call n is written with `&`.
func ampersand(n node) bool { return is(n, "amper ::= PERLY_AMPERSAND indirob") }
