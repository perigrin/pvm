// ABOUTME: What perl refuses of names as it compiles: a call its prototype does not fit, what strict does not allow.
// ABOUTME: And which words perl takes for strings, handles or subs, by which it reads one form or another.

package flow

import (
	"bytes"
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
	"tamarou.com/pvm/internal/types"
)

// --- calls ---

// callParts is the sub that the call n names, "" for one through a reference, and its arguments. amper is whether it is
// written with `&`, past any prototype.
func (c *compiler) callParts(n node, r int, text string) (name string, args []node, amper bool) {
	switch {
	case strings.HasPrefix(text, "subscripted ::="):
	case strings.HasPrefix(text, "term ::= amper"):
		word := n.Child(r, 0)
		amper = ampersand(word)
		name = strings.TrimSpace(strings.TrimPrefix(c.text(word), "&"))
		if name == "" || name[0] == '$' || name[0] == '{' {
			name = ""
		}
		if n.Children(r) == 4 {
			args = items(n.Child(r, 2))
		}
	case text == "listop ::= LSTOPSUB startanonsub block optlistexpr":
		name = c.text(n.Child(r, 0))
		args = append([]node{n.Child(r, 2)}, items(n.Child(r, 3))...)
	default:
		name = c.text(n.Child(r, 0))
		if n.Children(r) == 2 {
			args = items(n.Child(r, 1))
		}
	}
	return name, args, amper
}

// call checks a call of a sub by name.
func (c *compiler) call(n node, r int, text string) {
	name, args, amper := c.callParts(n, r, text)
	if name == "" || name == "CORE" && c.classCORE(n) {
		return
	}
	c.nameSub(n.Child(r, 0), name)
	sigs, _, _ := c.signatures(name, n.Span().Start)
	c.leaves(n, name, sigs)
	if xsLoaders[name] {
		c.xs[c.pkg] = true
	}
	at := n.Span().Start
	handle := name == "STDIN" || name == "STDOUT" || name == "STDERR" // `print STDERR (1)`
	d, ok := c.declaredSub(name, at)
	if !handle && !c.quoted[n] && (!ok || !amper && d.proto == "" && slices.ContainsFunc(c.unread(name, -1, at), func(u load.Unread) bool { return u.Name != "" && !u.Supplied })) {
		c.undeclared(n, name)
	}
	if n.Children(r) == 2 && c.class[n.Child(r, 1).Span().Start] {
		c.open[n.Span().Start] = true // the tree has no reading of the method's call
		return
	}
	if amper || c.fitsPrototype(name, n, args) {
		c.fitsDeclared(name, n, args, amper, amper && n.Children(r) == 1)
	}
}

// xsLoaders load the C code of the package they are called in, which may define any sub of it.
var xsLoaders = map[string]bool{"XSLoader::load": true, "DynaLoader::bootstrap": true, "bootstrap": true, "bootstrap_inherit": true}

// rests is what gap says of the sub name, as refuse takes it.
func (c *compiler) rests(name string, from, pos int) *load.Unread {
	if !c.gap(name, from, pos) {
		return nil
	}
	if d, _ := c.declaredSub(name, pos); !d.maybe {
		full := qualify(colons(name), c.pkg)
		pkg := full[:strings.LastIndex(full, "::")]
		if u := firstUnread(c.unread(name, from, pos), func(u load.Unread) bool { return u.In(pkg) }); u != nil {
			return u
		}
	}
	return &load.Unread{}
}

// fitsPrototype is whether perl compiles the call n of name with args under the prototype in force.
func (c *compiler) fitsPrototype(name string, n node, args []node) bool {
	d, _ := c.declaredSub(name, n.Span().Start)
	if d.proto == "" {
		return true
	}
	var rests *load.Unread
	if !d.lexical { // `BEGIN { undef *f }`
		rests = c.rests(name, d.pos, n.Span().Start)
	}
	if rests == nil && d.signature { // what stands in the parentheses may be no prototype
		rests = &load.Unread{}
	} else if rests == nil && d.parens {
		rests = firstUnread(c.loaded.Unread, func(u load.Unread) bool { return load.MayBeSignature([]load.Unread{u}, d.pos) })
	}
	least, most := protoArity(d.proto)
	low, high := 0, 0
	for _, a := range args {
		l, h := c.count(a)
		low, high = low+l, high+h
	}
	switch {
	case high < least:
		return !c.refuse(n, source.CodeCallArity, "Not enough arguments for "+d.name, rests)
	case most >= 0 && low > most:
		return !c.refuse(n, source.CodeCallArity, "Too many arguments for "+d.name, rests)
	case low != len(args) || high != low:
		return true
	}
	for i, slot := range protoSlots(d.proto) {
		if slot != `\$` || i >= len(args) {
			continue
		}
		if what, unread := c.noScalar(args[i]); what != "" && c.refuse(n, source.CodeRefScalarSlot,
			fmt.Sprintf("Type of arg %d to %s must be scalar (not %s)", i+1, d.name, what), cmp.Or(rests, unread)) {
			return false
		}
	}
	return true
}

// count is the least and the most arguments that arg, one item of a list, is: a comma list of several readings,
// `new Foo (1), 2`, may be split in one.
func (c *compiler) count(arg node) (least, most int) {
	kept := c.kept[arg]
	if len(kept) == 0 {
		for r := range arg.Readings() {
			kept = append(kept, r)
		}
	}
	least = -1
	for _, r := range kept {
		low, high := 1, 1
		switch text := rule(arg, r); text {
		case "listexpr ::= listexpr PERLY_COMMA term":
			low, high = c.count(arg.Child(r, 0))
			low, high = low+1, high+1
		case "listexpr ::= listexpr PERLY_COMMA":
			low, high = c.count(arg.Child(r, 0))
		default:
			if last := arg.Children(r) - 1; last >= 0 && kindOf(text) == aPass {
				if of := arg.Child(r, last); of.Symbol() == "listexpr" || of.Symbol() == "expr" {
					low, high = c.count(of)
				}
			}
		}
		if least < 0 || low < least {
			least = low
		}
		most = max(most, high)
	}
	return least, most
}

// protoSlots is the slots of a prototype that take one argument each, as it writes them.
func protoSlots(proto string) (slots []string) {
	p := strings.Trim(proto, "()")
	for i := 0; i < len(p); i++ {
		start := i
		switch p[i] {
		case '\\':
			if i++; i < len(p) && p[i] == '[' {
				for i < len(p) && p[i] != ']' {
					i++
				}
			}
		case '@', '%':
			return slots
		case '$', '&', '*', '+', '_':
		default:
			continue
		}
		slots = append(slots, p[start:min(i+1, len(p))])
	}
	return slots
}

// fitsDeclared checks the number of args against what a declaration of name says it takes. An argument that flattens is
// any number unless it has a slot of its own; `&f` passes on the caller's.
func (c *compiler) fitsDeclared(name string, n node, args []node, amper, bare bool) {
	sigs, proto, from := c.signatures(name, n.Span().Start)
	if len(sigs) == 0 {
		return
	}
	if rests := c.rests(name, from, n.Span().Start); rests != nil {
		c.other[n.Span().Start] = rests
	}
	sigs = slices.Clone(sigs)
	most := 0
	for i, s := range sigs {
		if s.Invocant != nil { // a method called as a sub is given it first
			sigs[i].Params, sigs[i].Invocant = append([]types.Param{*s.Invocant}, s.Params...), nil
		}
		most = max(most, len(sigs[i].Params))
	}
	if amper {
		proto = ""
	}
	own, fixed := len(protoSlots(proto)), 0
	for i, a := range args {
		if i < own || !c.flattens(a) {
			fixed++
		}
	}
	count := fmt.Sprint(len(args))
	if fixed < len(args) || bare {
		for k := fixed; k <= max(fixed, most+1); k++ { // one past the longest stands for all that a slurpy takes
			if types.Accepts(sigs, k) {
				return
			}
		}
		count = fmt.Sprint("at least ", fixed)
	} else if types.Accepts(sigs, len(args)) {
		return
	}
	d := source.Diagnostic{StartByte: uint32(n.Span().Start), EndByte: uint32(n.Span().End), Severity: source.Error,
		Code: source.CodeArityMismatch, Message: "call to " + name + ": no declared candidate takes " + count + " argument(s)"}
	if rests := c.rests(name, from, n.Span().Start); rests != nil {
		if rests.Module == "" {
			return
		}
		d.Severity, d.Unread = source.Info, *rests
	}
	c.report(d)
}

// signatures is what a declaration outside the file says that the sub name takes, its prototype, and the byte that the
// declaration is in force from.
func (c *compiler) signatures(name string, pos int) (sigs []types.Signature, proto string, from int) {
	name = colons(name)
	full := qualify(name, c.pkg)
	if x := c.find("&" + name); x != nil {
		if !x.ours {
			return nil, "", 0
		}
		name, full = x.sub, x.sub
	}
	own := c.subs[full]
	d, ok := c.imported(name, pos)
	if ok && (len(own) == 0 || own[len(own)-1].pos < d.Pos) {
		if len(d.Signatures) == 0 {
			d.Signatures = c.declaredBy(d.Module, full)
		}
		return d.Signatures, d.Prototype, d.Pos
	}
	if len(own) > 0 {
		return nil, "", 0
	}
	module := ""
	for _, d := range c.defined[full] {
		if d.Pos <= pos {
			if len(d.Signatures) > 0 {
				return d.Signatures, d.Prototype, d.Pos
			}
			module, from = d.Module, d.Pos
		}
	}
	if module == "" && strings.Contains(name, "::") {
		module = full[:strings.LastIndex(full, "::")]
	}
	return c.declaredBy(module, full), "", from
}

// declaredBy is the signatures that the declarations of module have for the sub name.
func (c *compiler) declaredBy(module, name string) []types.Signature {
	if module == "" || c.facts == nil {
		return nil
	}
	if f := c.facts(module); f.Declared {
		return f.Signatures[bareName(name)]
	}
	return nil
}

// aliased checks operand, the left one of n's operator, where CORE.tpm says that the operator writes it: perl refuses
// what it refuses in a `\$` slot.
func (c *compiler) aliased(n, operand node, op, fixity string) {
	for _, o := range c.core.Operators {
		if o.Name == op && o.Fixity == fixity && len(o.Sig.Params) > 0 && o.Sig.Params[0].Alias && o.Sig.Params[0].Sigil == '$' {
			if what, unread := c.noScalar(operand); what != "" {
				c.refuse(n, source.CodeRefScalarSlot, "Can't modify "+what+" in "+op, unread)
			}
			return
		}
	}
}

// noScalar is what arg is, as perl's errors name it, where it is certainly no scalar that can be written, and else "".
// unread is what that rests on. The call of a lexical sub, or of one that comes later, perl does not refuse, and of an
// imported one it is not known whether it is `:lvalue`.
func (c *compiler) noScalar(arg node) (what string, unread *load.Unread) {
	u, k, text := core(arg)
	s := c.text(u)
	switch k {
	case aThing:
		if s != "" && (s[0] != '<' || strings.HasPrefix(s, "<<") && s != "<<>>" && !command(s)) {
			return "constant item", nil
		}
	case aBuiltin:
		if u.Children(0) == 1 && u.Child(0, 0).Symbol() == "FUNC" && !command(s) && (s[0] == '"' || strings.HasPrefix(s, "<<") || quoted(s).how == "qq") {
			return "string", nil
		}
	case aBareWord:
		if text == "term ::= QWLIST" {
			return "constant item", nil
		}
	case aVariable, aCast:
		switch {
		case strings.HasPrefix(text, "ary ::="), text == "term ::= term ARROW CAST_SNAIL":
			return "array", nil
		case strings.HasPrefix(text, "hsh ::="), text == "term ::= term ARROW CAST_PERCENT_SIGN":
			return "hash", nil
		}
	case aMy:
		if u.Children(0) == 2 {
			return c.noScalar(u.Child(0, 1))
		}
	case aPrefix:
		if c.text(u.Child(0, 0)) == "!" {
			return "not", nil
		}
	case aCall:
		name, _, _ := c.callParts(u, 0, text)
		if d, _ := c.declaredSub(name, u.Span().Start); d.rvalue {
			return "subroutine entry", c.rests(name, d.pos, u.Span().Start)
		}
	}
	return "", nil
}

// command is whether the literal s runs a command.
func command(s string) bool {
	return s[0] == '`' || quoteLike(s) && quoted(s).how == "qx" || strings.HasPrefix(strings.TrimLeft(strings.TrimPrefix(s, "<<"), "~ "), "`")
}

// --- names that nothing declares ---

// codeUndeclared marks a use of a name that nothing declares, until the readings around it are weighed: its message is
// the package and the name.
const codeUndeclared = "undeclared"

func (c *compiler) undeclared(n node, name string) {
	c.report(source.Diagnostic{StartByte: uint32(n.Span().Start), EndByte: uint32(n.Span().End), Severity: source.Info,
		Code: codeUndeclared, Message: c.pkg + " " + name})
}

// unknownNames is the uses of names that nothing declares, up to the end of the file, each with what may bring it.
func (c *compiler) unknownNames() (out []source.Undeclared) {
	for _, d := range c.names {
		pkg, name, _ := strings.Cut(d.Message, " ")
		if sub := strings.IndexByte("$@%", name[0]) < 0; sub && (len(c.subs[qualify(colons(name), pkg)]) > 0 || c.xs[pkg] && !strings.Contains(name, ":")) {
			continue
		}
		if colons(name) == "UNIVERSAL" { // a package that perl always has, as in `new UNIVERSAL`
			continue
		}
		u := source.Undeclared{Name: name, Package: pkg, Byte: int(d.StartByte)}
		u.From = c.mayBring(u)
		out = append(out, u)
	}
	return out
}

// mayBring is what was not read that may bring u: what imports into its package, and its module. One that may define
// subs in any package counts for a sub's name without a package alone.
func (c *compiler) mayBring(u source.Undeclared) []load.Unread {
	name := strings.TrimLeft(u.Name, "$@%")
	sigil := u.Name[:len(u.Name)-len(name)]
	full := qualify(colons(name), u.Package)
	pkg, bare := full[:strings.LastIndex(full, "::")], bareName(full)
	alone := sigil == "" && !strings.Contains(colons(u.Name), "::")
	var all, named []load.Unread
	for _, g := range c.loaded.Unread {
		if g.Pos > u.Byte || g.Hints || g.Supplied || g.Packages || g.Package != pkg && g.Module != pkg && !(alone && g.In(pkg)) ||
			g.Name != "" && bareName(g.Name) != bare {
			continue
		}
		all = append(all, g)
		if g.Name != "" || slices.Contains(c.brings[g.Pos], sigil+bare) {
			named = append(named, g)
		}
	}
	if len(named) > 0 {
		return named
	}
	return all
}

// lists notes what the import list items name, for the statement that ends at byte end: `!f` takes f back.
func (c *compiler) lists(end int, items []node) {
	var out []string
	for _, item := range items {
		words, ok := c.words(item)
		c.partly[end] = c.partly[end] || !ok
		for _, word := range words {
			not, negated := strings.CutPrefix(word, "!")
			switch name := strings.TrimPrefix(word, "&"); {
			case negated && not != "" && wordStart(not[0]):
				out = slices.DeleteFunc(out, func(s string) bool { return s == not })
			case negated:
				out = nil
			case name != "" && (wordStart(name[0]) || strings.IndexByte("$@%", name[0]) >= 0):
				out = append(out, name)
			}
		}
	}
	c.brings[end] = append(c.brings[end], out...)
}

// setsHints is what may turn strict off in a BEGIN block and is not read: a write to `$^H`, and strict in a string.
// loadsStrict is what loads it.
var (
	setsHints   = regexp.MustCompile(`\$(?:\^H|\{\^H\})\s*[^{|\w\s]|["']strict\b`)
	loadsStrict = regexp.MustCompile(`\b(?:use|no|require)\s+strict\b`)
)

// begins notes what the calls of import in n, a BEGIN block, name.
func (c *compiler) begins(n node) {
	was := c.strict
	c.hints(n)
	if setsHints.MatchString(c.text(n)) {
		c.strict = strictness{} // what is on then is not known
	} else if !loadsStrict.Match(c.src[:n.Span().End]) {
		c.strict = was // perl calls no import of a package that nothing loaded
	}
	c.each(n, func(k node) {
		for r := range k.Readings() {
			if kindOf(rule(k, r)) != aMethod || !slices.ContainsFunc(kids(k, r), func(m node) bool { return c.text(m) == "import" }) {
				continue
			}
			for _, a := range kids(k, r)[1:] {
				if strings.HasSuffix(a.Symbol(), "expr") {
					c.lists(n.Span().End, items(a))
				}
			}
		}
	})
}

// --- strict ---

// strictness is `strict subs` and `strict vars`: whether each is on, and whether something named it, which a `use
// VERSION` then leaves alone.
type strictness struct{ subs, vars, subsNamed, varsNamed bool }

// set turns the categories words on or off, or all where there are none.
func (s *strictness) set(on bool, words []string) {
	if len(words) == 0 || slices.Contains(words, "subs") {
		s.subs, s.subsNamed = on, true
	}
	if len(words) == 0 || slices.Contains(words, "vars") {
		s.vars, s.varsNamed = on, true
	}
}

// bareWord checks the word n, a term.
func (c *compiler) bareWord(n node) {
	word, at := c.text(n), n.Span().Start
	if c.quoted[n] || word == "" || strings.HasSuffix(word, "::") || !ascii(word[0]) {
		return
	}
	if _, ok := c.declaredSub(word, at); ok {
		return
	}
	if c.classCORE(n) {
		return
	}
	c.undeclared(n, word)
	if c.strict.subs && !c.globs[n] {
		c.report(source.Diagnostic{StartByte: uint32(at), EndByte: uint32(n.Span().End), Severity: source.Error, Code: source.CodeStrictSubs,
			Message: "Bareword \"" + word + "\" not allowed while \"strict subs\" in use"})
	}
}

// inMain are the names that perl has in main alone, whatever the package, and that need no declaration.
var inMain = map[string]bool{"ENV": true, "INC": true, "ARGV": true, "ARGVOUT": true, "SIG": true,
	"STDIN": true, "STDOUT": true, "STDERR": true, "_": true}

// global checks the use n of the variable v, `$x`.
func (c *compiler) global(n node, v string) {
	name, at := v[1:], n.Span().Start
	if !c.strict.vars || name == "" || !ascii(name[0]) || strings.ContainsAny(name, ":'") || inMain[name] || v == "$a" || v == "$b" {
		return
	}
	if c.find(v) != nil || len(c.subs[v[:1]+qualify(name, c.pkg)]) > 0 {
		return
	}
	for x := c.pending; x != nil; x = x.next { // `our $x = 1 unless defined $x`
		if x.ours && x.name == v {
			return
		}
	}
	if _, ok := c.imported(v, at); ok {
		return
	}
	c.undeclared(n, v)
	c.report(source.Diagnostic{StartByte: uint32(at), EndByte: uint32(n.Span().End), Severity: source.Error, Code: source.CodeStrictVars,
		Message: "Global symbol \"" + v + "\" requires explicit package name (did you forget to declare \"my " + v + "\"?)"})
}

func ascii(b byte) bool { return b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

func wordStart(b byte) bool { return ascii(b) || b >= 0x80 }

// --- what perl takes a word for ---

// marks notes, before what is in reading r of n is walked, the words in it that perl takes for strings or names, and the
// arrays and hashes that `$x[0]` and `@x{a}` are of.
func (c *compiler) marks(n node, r int, text string, k kind) {
	quote := func(x node) {
		if u, _, text := core(x); text == "term ::= BAREWORD" {
			c.quoted[u] = true
		}
	}
	switch {
	case k == aMethod:
		if n.Child(r, 0).Symbol() == "term" {
			quote(n.Child(r, 0))
		}
	case k == aSubscript, k == aSlice:
		brace := strings.Contains(text, "PERLY_BRACE_OPEN expr")
		for _, x := range kids(n, r) {
			if of := items(x); brace && x.Symbol() == "expr" && len(of) == 1 {
				if u, _, _ := core(of[0]); u.Span() == of[0].Span() { // `{+foo}` is no string
					quote(of[0])
				}
			}
		}
		if base := n.Child(r, 0); base.Symbol() == "scalar" || base.Symbol() == "sliceme" || base.Symbol() == "kvslice" {
			u, _, _ := core(base)
			if c.whole[u] = "@"; brace {
				c.whole[u] = "%"
			}
		}
	case strings.HasPrefix(text, "listexpr ::= listexpr PERLY_COMMA") && c.text(n.Child(r, 1)) == "=>":
		if keys := items(n.Child(r, 0)); len(keys) > 0 {
			quote(keys[len(keys)-1])
		}
	case text == "termunop ::= PERLY_MINUS term", text == "term ::= LOOPEX term", text == "term ::= KW_REQUIRE term":
		quote(n.Child(r, 1))
	case text == "termrelop ::= term NCRELOP term" && c.text(n.Child(r, 1)) == "isa":
		quote(n.Child(r, 2))
	case text == "termbinop ::= term MULOP term" && c.text(n.Child(r, 1)) == "*" && is(n.Child(r, 0), "term ::= UNIOP", "term ::= UNIOPSUB"):
		quote(n.Child(r, 2)) // `untie *STDIN`
	case text == "star ::= PERLY_STAR indirob", text == "amper ::= PERLY_AMPERSAND indirob":
		c.nameAlone(n.Child(r, 1))
	case k == aBuiltin:
		op := strings.TrimPrefix(c.text(n.Child(r, 0)), "CORE::")
		args := c.arguments(n, r)
		c.handles(op, args, slices.ContainsFunc(kids(n, r), func(k node) bool { return k.Symbol() == "indirob" }), quote)
		if op == "defined" || op == "exists" || op == "undef" { // `defined &f` calls none
			for _, a := range args {
				if u, _, text := core(a); text == "term ::= amper" {
					c.quoted[u] = true
				}
			}
		}
		if len(op) == 2 && op[0] == '-' && len(args) == 1 {
			quote(args[0])
		}
	}
}

// nameAlone notes the word that is all that the braces of indirob n hold: `*{X}` and `&{X}` name X, whatever sub there is.
func (c *compiler) nameAlone(n node) {
	var word node
	found := false
	tokens := map[int]bool{}
	c.each(n, func(k node) {
		if k.Readings() == 0 && !empty(k) {
			tokens[k.Span().Start] = true
		}
		if k.Symbol() == "term" && k.Readings() > 0 {
			word, found = k, true
		}
	})
	if found && len(tokens) == 3 {
		c.alone[word], c.globs[word] = word.Readings() > 1, true
	}
}

// dupMode is a mode of open with which perl takes the word after it for a handle.
var dupMode = regexp.MustCompile(`^\s*(\+?[<>]|>>)&=?`)

// handles quotes each argument of the builtin name that CORE.tpm gives a slot for a handle. given is whether one is
// written before them, as in `print STDERR foo`.
func (c *compiler) handles(name string, args []node, given bool, quote func(node)) {
	if len(args) == 3 && name == "open" {
		u, _, _ := core(args[1])
		if mode, ok := constantString(c.text(u)); ok && dupMode.MatchString(mode) {
			quote(args[2])
		}
	}
	if len(args) == 1 && !given && (name == "sort" || slices.ContainsFunc(c.core.Signatures[name], func(s types.Signature) bool {
		return s.Invocant != nil && s.Invocant.Type&types.FileHandle == types.FileHandle
	})) { // `print STDERR;`
		arg := args[0]
		for in, ok := parenthesized(arg); ok && len(in) == 1; in, ok = parenthesized(arg) { // `print((foo))`
			arg = in[0]
		}
		if u, _, text := core(arg); text == "term ::= BAREWORD" && (name != "sort" || u.Span() == arg.Span()) { // not `sort +foo`
			c.globs[u] = true
		}
	}
	for i, a := range args {
		if slices.ContainsFunc(c.core.Signatures[name], func(s types.Signature) bool {
			return i < len(s.Params) && (s.Params[i].Sigil == '*' || s.Params[i].Type&types.FileHandle == types.FileHandle)
		}) {
			quote(a)
		}
	}
}

// slot is the word that reading r of n takes for a handle, as STDERR in `print STDERR 1`, with the operator before it and
// what follows it.
func (c *compiler) slot(n node, r int) (op, word, next node, ok bool) {
	if n.Symbol() != "listop" { // `new Foo (1)` meets the call one node up
		if n.Readings() < 2 || n.Children(r) != 1 || n.Child(r, 0).Symbol() != "listop" {
			return op, word, next, false
		}
		in := n.Child(r, 0)
		for s := range in.Readings() {
			if op, word, next, ok = c.slot(in, s); !ok {
				break
			}
		}
		return op, word, next, ok
	}
	for i := 1; i+1 < n.Children(r); i++ {
		if word = n.Child(r, i); word.Symbol() == "indirob" {
			s := c.text(word)
			return n.Child(r, 0), word, n.Child(r, i+1), s != "" && (s[0] == ':' || wordStart(s[0]))
		}
	}
	return op, word, next, false
}

// weigh rules out reading r of n where perl reads a word in it otherwise: one that a reading of n takes for a handle, or
// one that is a sub's name.
func (c *compiler) weigh(n node, r int) {
	f := c.weighing[len(c.weighing)-1]
	switch rule(n, r) {
	case "listop ::= LSTOP indirob listexpr", "listop ::= FUNC PERLY_PAREN_OPEN indirob expr PERLY_PAREN_CLOSE":
		f.contradicts = f.contradicts || c.noHandle(c.text(n.Child(r, 0))) // `return $x * $y`
	}
	_, _, _, handle := c.slot(n, r)
	as, class, _, method, several := c.method(n, r)
	f.contradicts = f.contradicts || method && c.beyond(as, class)
	handle = handle || method
	if last := n.Children(r) - 1; last > 0 && n.Child(r, last).Readings() == 1 { // `1, new Foo(1), 2` has a reading for each item
		if as, class, _, method, _ := c.method(n.Child(r, last), 0); method {
			f.contradicts = f.contradicts || c.beyond(as, class)
		}
	}
	for s := range n.Readings() {
		op, word, next, ok := c.slot(n, s)
		if !ok && !several { // `new Cls || die`
			op, word, next, ok, _ = c.method(n, s)
		}
		if ok {
			takes, known := c.takesHandle(op, word, next)
			f.undecided = f.undecided || !known
			if !known {
				call, sure := c.likely(op, word)
				f.either, f.unlikely = f.either || !sure, sure && call == handle
				f.alone = sure && call && strings.HasPrefix(op.Symbol(), "METHCALL")
				f.bare = f.alone && c.bare(word)
			}
			f.contradicts = f.contradicts || known && takes != handle && !several
			if !known && !handle && strings.HasPrefix(op.Symbol(), "METHCALL") {
				f.object = c.pkg + " " + c.text(word)
			}
			break
		}
	}
	switch rule(n, r) {
	case "term ::= BAREWORD":
		d, sub := c.declaredSub(c.text(n), n.Span().Start)
		f.contradicts = f.contradicts || sub && !d.maybe && !c.alone[n]
	case "term ::= FUNC0SUB":
		f.contradicts = f.contradicts || c.alone[n]
	}
}

// beyond is whether what is after word, a class, is no call of op: `new Foo(1) || 2` gives the method what the parentheses
// hold, and `new Foo:: (1) || 2` gives it all.
func (c *compiler) beyond(op, word node) bool {
	if c.maybeSub(op, word) {
		return false
	}
	after := c.src[word.Span().End:]
	if strings.HasSuffix(c.text(word), "::") && len(after) > 0 && after[0] != '(' {
		return op.Symbol() == "METHCALL"
	}
	return op.Symbol() == "METHCALL0" && opensParen.Match(after)
}

// maybeSub is whether op, a word that nothing declares, may be a sub that a module that was not read brings, and takes
// word and all after it for its arguments. It may not where word is surely a class.
func (c *compiler) maybeSub(op, word node) bool {
	name, s, at := c.text(op), c.text(word), word.Span().Start
	if _, sub := c.declaredSub(name, at); sub || !c.gap(name, -1, at) {
		return false
	}
	return !strings.HasSuffix(s, "::") && !everyPackage[s] && !c.packages[s] &&
		!slices.ContainsFunc(c.loaded.Defined, func(d load.Decl) bool { return d.Pos <= at && strings.HasPrefix(d.Name, s+"::") })
}

// method is the call of a method that reading r of n starts with, as slot gives it. several is whether that hangs on
// which reading of a node in it is taken.
func (c *compiler) method(n node, r int) (op, word, next node, ok, several bool) {
	for n.Readings() > 0 && n.Children(r) > 0 {
		if strings.HasPrefix(rule(n, r), "listop ::= METHCALL") {
			op, word, next, ok = c.slot(n, r)
			return op, word, next, ok, false
		}
		if n, r = n.Child(r, 0), 0; n.Readings() > 1 {
			return op, word, next, false, true
		}
	}
	return op, word, next, false, false
}

// methodsOff is whether perl may read name, a declared sub's, as a call of the sub whatever is after it: `use v5.36` turns
// the feature `indirect` off. Where the text before at only names a feature, both are left.
func (c *compiler) methodsOff(name string, at int) bool {
	_, sub := c.declaredSub(name, at)
	return sub && featured.Match(c.src[:at])
}

var featured = regexp.MustCompile(`\bfeature\b|\b(?:use|no)\s+v?5\.0?(?:3[5-9]|[4-9]\d)`)

// takesClass is whether perl takes the word s, at at and after name, for the class of whose method that is, and whether
// that is known.
func (c *compiler) takesClass(name, s string, at int) (takes, known bool) {
	d, sub := c.declaredSub(s, at)
	sub = sub && !d.maybe
	if strings.HasSuffix(s, "::") || !sub && everyPackage[s] {
		return true, !c.methodsOff(name, at)
	}
	if sub {
		return false, true
	}
	if slices.ContainsFunc(c.loaded.Defined, func(d load.Decl) bool {
		return d.Pos <= at && strings.HasPrefix(d.Name, s+"::")
	}) {
		return true, !c.methodsOff(name, at)
	}
	if _, isNew := c.declaredSub(name, at); isNew {
		unnamed := c.unnamed(s, at)
		return !unnamed, unnamed
	}
	return true, !c.gap(s, -1, at)
}

// classCORE is whether perl reads n, a word or a call by name, as the class of the method that the word before names. The
// tree has CORE as no class, so what is around it is not read.
func (c *compiler) classCORE(n node) bool {
	at := n.Span().Start
	if !strings.HasPrefix(c.text(n), "CORE") || !c.classIn(c.wordBefore(at), n) {
		return false
	}
	c.class[at], c.open[at] = true, true
	return true
}

// classOfBlock notes that word, which the tree has as a method of the block or the hash after it, as in `f Cls {1}`, may be
// the class of the method f: the tree has no reading of that either.
func (c *compiler) classOfBlock(word node) {
	at := word.Span().Start
	name := c.wordBefore(at)
	d, sub := c.declaredSub(name, at)
	if takes, _ := c.takesClass(name, c.text(word), at); sub && takes && !strings.HasPrefix(strings.TrimLeft(d.proto, "; "), "*") {
		c.class[at], c.open[at] = true, true
	}
}

// wordBefore is the word that the text before byte at ends with, up to a space.
func (c *compiler) wordBefore(at int) string {
	from := bytes.TrimRight(c.src[:at], " \t\r\n")
	if len(from) == at {
		return ""
	}
	return string(from[1+bytes.LastIndexFunc(from, func(r rune) bool {
		return r != ':' && r != '\'' && r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}):])
}

// classIn is whether a call of the sub name, whose arguments start with the node arg, is one of a method, for certain.
func (c *compiler) classIn(name string, arg node) bool {
	for arg.Readings() == 1 && arg.Children(0) > 0 {
		arg = arg.Child(0, 0)
	}
	if arg.Readings() > 0 || arg.Symbol() != "BAREWORD" && c.text(arg) != "CORE" || fatComma.Match(c.src[arg.Span().End:]) {
		return false
	}
	at := arg.Span().Start
	d, sub := c.declaredSub(name, at)
	takes, known := c.takesClass(name, c.text(arg), at)
	return sub && !strings.HasPrefix(strings.TrimLeft(d.proto, "; "), "*") && takes && known
}

// takesHandle is whether perl takes word, after op and before next, for a handle, or the object of `new Foo`, and not for
// a call, as its toke.c decides; known is false where that turns on what was not read.
func (c *compiler) takesHandle(op, word, next node) (takes, known bool) {
	s, at := c.text(word), word.Span().Start
	if strings.HasPrefix(op.Symbol(), "METHCALL") {
		return c.takesClass(c.text(op), s, at)
	}
	d, sub := c.declaredSub(s, at)
	sub = sub && !d.maybe
	name := strings.TrimPrefix(c.text(op), "CORE::")
	opens := word.Span().End < len(c.src) && c.src[word.Span().End] == '('
	switch after := next.Span().Start; {
	case c.noHandle(name):
		return false, true
	case name == "sort" && !(opens && op.Symbol() == "FUNC"): // what compares, declared or not
		return true, true
	case sub || opens:
		return false, true
	case after < len(c.src) && wordStart(c.src[after]), !startsWith[s] && c.gap(s, -1, at):
		return true, false // the next word may be a class
	}
	return true, true
}

// likely is whether perl takes word, after op, for a call, as if each import that was not read brings what its list names
// and nothing else. sure is false where that does not say it either.
func (c *compiler) likely(op, word node) (call, sure bool) {
	s, at := c.text(word), word.Span().Start
	unsure := false
	for _, u := range c.unread(s, -1, at) {
		switch named := slices.Contains(c.brings[u.Pos], bareName(s)); {
		case named && u.Module != "BEGIN" && !u.Conditional:
			return true, true
		case named, c.partly[u.Pos] && !startsWith[s]:
			unsure = true
		}
	}
	if unsure || !strings.HasPrefix(op.Symbol(), "METHCALL") {
		return false, !unsure
	}
	if _, isNew := c.declaredSub(c.text(op), at); !isNew {
		return false, true
	}
	named := c.mentions(s, at)
	return !named, !named || !c.methodsOff(c.text(op), at)
}

// bare is whether nothing before word loads anything, read or not.
func (c *compiler) bare(word node) bool {
	return len(c.loaded.Loaded) == 0 && len(c.unread(c.text(word), -1, word.Span().Start)) == 0
}

// mentions is whether the file before byte at has name as a package's.
func (c *compiler) mentions(name string, at int) bool {
	name = regexp.QuoteMeta(strings.TrimSuffix(name, "::"))
	return regexp.MustCompile(`\bpackage\s+` + name + `\b|\b(?:use|require)\s+` + name + `\b|\b` + name + `(?:::|\s*->)|['"]` + name + `['"]`).Match(c.src[:at])
}

// startsArgument is whether src, after a word, goes on with what is an argument after a list operator, and an operator
// after a term. shortcut: not where that depends on the text to come, as a pattern or a glob from `/` or `<` does; to find
// these, parse the file with the word as a sub.
func startsArgument(src []byte) bool {
	m := operatorAfter.FindSubmatch(src)
	if m == nil {
		return false
	}
	switch op := string(m[1]); op[0] {
	case '~', '.':
		return true
	default:
		return op != "->" && op != "**" && op != "&&" && op[len(op)-1] != '='
	}
}

var opensParen = regexp.MustCompile(`^(?:\s|#.*\n)*\(`)

var operatorAfter = regexp.MustCompile(`^(?:\s|#.*\n)*(~|\.\d|->|\*\*|&&|[-+*%&]=?)`)

// noHandle is whether the builtin op takes none.
func (c *compiler) noHandle(op string) bool {
	sigs := c.core.Signatures[strings.TrimPrefix(op, "CORE::")]
	return len(sigs) > 0 && !slices.ContainsFunc(sigs, func(s types.Signature) bool { return s.Invocant != nil })
}

// unnamed is whether perl surely has neither a package nor a handle name at byte at: it starts with none, nothing before
// may make one that is not known to make none, and the file does not say the word before, but as a variable or as what a
// method is called on.
func (c *compiler) unnamed(name string, at int) bool {
	name = strings.TrimPrefix(colons(name), "::")
	for strings.HasPrefix(name, "main::") {
		name = strings.TrimPrefix(name, "main::")
	}
	ascii := !strings.ContainsFunc(name, func(r rune) bool { return r >= 0x80 }) // \b below asks for it
	if !ascii || strings.HasSuffix(name, "::") || startPackages[name] || startsWith[name] || mainHandles[name] ||
		c.gap(bareName(name), -1, at) || at > c.firstUnknown() {
		return false
	}
	word := regexp.MustCompile(`([$@%]?)\b` + strings.ReplaceAll(regexp.QuoteMeta(name), "::", "(?:::|')") + `\b(::|'|\s*->)?`)
	for _, m := range word.FindAllSubmatchIndex(c.src[:at], -1) {
		after := ""
		if m[4] >= 0 {
			after = strings.TrimSpace(string(c.src[m[4]:m[5]]))
		}
		if after != "->" && (after != "" || m[2] == m[3]) {
			return false
		}
	}
	return true
}

// firstUnknown is the byte of the first thing in the file that is not known to make no package and no handle as perl
// compiles it. shortcut: a builtin, a string with an escape or a variable in it, a cast and more are unknown, so that the
// error of a word after them is lost; to say more, show with perl what each makes.
func (c *compiler) firstUnknown() int {
	if c.known > 0 {
		return c.known - 1
	}
	first := len(c.src)
	c.each(c.root, func(n node) {
		plain := n.Readings() > 0 || empty(n)
		for r := range n.Readings() {
			plain = plain && (kindOf(rule(n, r)) != aUse || c.plainUse(n, r))
		}
		if !plain && !plainToken(n.Symbol(), c.text(n)) {
			first = min(first, n.Span().Start)
		}
	})
	c.known = 1 + first
	return first
}

// plainUse is whether n is a `use` or a `no` of a version, or of a module that makes no package but usedPackages, with a
// list that calls nothing.
func (c *compiler) plainUse(n node, r int) bool {
	module := ""
	for _, k := range kids(n, r) {
		switch {
		case k.Symbol() == "BAREWORD" && module == "":
			module = c.text(k)
		case k.Symbol() == "optlistexpr":
			for _, x := range leavesUnder(k) {
				switch x.Symbol() {
				case "THING", "QWLIST", "PERLY_COMMA", "PERLY_PAREN_OPEN", "PERLY_PAREN_CLOSE":
				default:
					return empty(x)
				}
			}
		}
	}
	return versionWord.MatchString(module) || module == "strict" || module == "warnings" || module == "utf8" || module == "feature"
}

// plainToken is whether the token text makes no package and no handle beside what it says.
func plainToken(symbol, text string) bool {
	switch symbol {
	case "THING": // no `<A>`, no here-document, whose text stands elsewhere, and no `v102.111`, which may spell any name
		return text[0] != '<' && !vString.MatchString(text)
	case "BAREWORD":
		return bareName(colons(text)) != "BEGIN"
	case "KW_SUB_named", "KW_SUB_named_sig":
		return text == "sub"
	case "ATTRLIST":
		return text == "prototype"
	case "PERLY_DOLLAR", "PERLY_SNAIL", "PERLY_PERCENT_SIGN", "DOLSHARP": // `$!{A}` loads Errno
		return plainVariable.MatchString(text)
	case "UNIOP", "LSTOP":
		return text == "shift" || text == "return"
	case "ADDOP", "MULOP": // of two constants perl makes one string
		return text != "." && text != "x"
	}
	return plainTokens[symbol]
}

var vString = regexp.MustCompile(`^(?:v[\d_]+|[\d_]+\.[\d_]+\.[\d_.]*)`)

var plainVariable = regexp.MustCompile(`^(?:[$@%]|\$#)\w+$`)

var plainTokens = map[string]bool{
	"KW_USE_or_NO": true, "KW_PACKAGE": true, "KW_MY": true, "KW_IF": true, "KW_ELSE": true, "KW_ELSIF": true, "KW_UNLESS": true,
	"KW_FOR": true, "KW_WHILE": true, "KW_UNTIL": true, "KW_SUB_anon": true, "KW_SUB_anon_sig": true,
	"METHCALL0": true, "METHCALL": true, "PRIVATEREF": true, "FUNC0SUB": true, "UNIOPSUB": true, "LSTOPSUB": true, "NOAMP": true,
	"PROTOTYPE": true, "COLONATTR": true, "QWLIST": true, "HASHBRACK": true, "ARROW": true, "REFGEN": true,
	"PERLY_SEMICOLON": true, "PERLY_COMMA": true, "PERLY_BRACE_OPEN": true, "PERLY_BRACE_CLOSE": true, "PERLY_BRACKET_OPEN": true,
	"PERLY_BRACKET_CLOSE": true, "PERLY_PAREN_OPEN": true, "PERLY_PAREN_CLOSE": true,
	"PERLY_PLUS": true, "PERLY_MINUS": true, "PERLY_EXCLAMATION_MARK": true, "PERLY_QUESTION_MARK": true, "PERLY_COLON": true,
	"PERLY_EQUAL_SIGN": true, "ASSIGNOP": true, "CHRELOP": true, "NCRELOP": true, "CHEQOP": true, "NCEQOP": true, "POSTINC": true, "POSTDEC": true,
	"PREINC": true, "PREDEC": true, "ANDAND": true, "OROR": true, "DORDOR": true, "ANDOP": true, "OROP": true, "NOTOP": true,
}

// everyPackage is the packages that perl has before it reads any file.
var everyPackage = map[string]bool{
	"CORE": true, "CORE::GLOBAL": true, "DB": true, "DynaLoader": true, "Exporter": true, "IO": true, "IO::File": true, "IO::Handle": true,
	"Internals": true, "PerlIO": true, "PerlIO::Layer": true, "Regexp": true, "Tie": true, "Tie::Hash": true, "Tie::Hash::NamedCapture": true,
	"UNIVERSAL": true, "builtin": true, "constant": true, "main": true, "mro": true, "re": true, "utf8": true, "version": true,
}

// startPackages are the packages that perl has before it reads a file, or once it has read one of those that plainUse
// takes, and mainHandles the handles that perl has in main by a second name.
var (
	startPackages = map[string]bool{
		"CORE": true, "CORE::GLOBAL": true, "Carp": true, "DB": true, "DynaLoader": true, "Exporter": true, "IO": true, "IO::File": true,
		"IO::Handle": true, "IO::Seekable": true, "Internals": true, "PerlIO": true, "PerlIO::Layer": true, "Regexp": true,
		"Tie": true, "Tie::Hash": true, "Tie::Hash::NamedCapture": true, "UNIVERSAL": true, "builtin": true, "constant": true,
		"feature": true, "main": true, "mro": true, "re": true, "strict": true, "utf8": true, "version": true, "warnings": true,
	}
	mainHandles = map[string]bool{"stderr": true, "stdin": true, "stdout": true}
)

// startsWith is the handles that perl has before it reads a file.
var startsWith = map[string]bool{"ARGV": true, "STDERR": true, "STDIN": true, "STDOUT": true}
