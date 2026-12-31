// ABOUTME: Lowering of what stands in quotes: strings, here-documents, patterns and the code in them. The parse gives
// ABOUTME: each as one leaf, so its variables and its code are parsed here by themselves, at their own bytes.

package flow

import (
	"bytes"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
)

// maxDepth is how deep strings may stand in the code of strings; one deeper is not lowered.
const maxDepth = 4

// quote is a quote-like literal taken apart: its operator, "" for plain quotes, and what is between its delimiters, at
// byte at of the literal, second for `s`, `tr` and `y`.
type quote struct {
	how          string
	open         byte
	body, second string
	at, secondAt int
	flags        string
}

var quoteStart = regexp.MustCompile(`^(qq|qw|qr|qx|q|m|s|tr|y)(?:\s+#[^\n]*\n)*\s*([^\w\s,;)=]|=[^>=~])`)

func quoteLike(s string) bool { return quoteStart.MatchString(s) }

func quoted(s string) quote {
	var q quote
	i := 0
	if m := quoteStart.FindStringSubmatchIndex(s); m != nil {
		q.how, i = s[m[2]:m[3]], m[4]
	}
	if i >= len(s) {
		return q
	}
	q.open = s[i]
	end := closing(s, i)
	q.at = i + 1
	q.body = s[min(q.at, len(s)):max(end, min(q.at, len(s)))]
	if q.how != "s" && q.how != "tr" && q.how != "y" {
		q.flags = s[min(end+1, len(s)):]
		return q
	}
	j := end // `s/a/b/`; in `s{a}{b}` the second has delimiters of its own
	if pair(q.open) != q.open {
		for j++; j < len(s) && strings.IndexByte(" \t\r\n", s[j]) >= 0; j++ {
		}
	}
	if j < len(s) {
		end = closing(s, j)
		q.secondAt = j + 1
		q.second = s[min(j+1, len(s)):max(end, min(j+1, len(s)))]
		q.flags = s[min(end+1, len(s)):]
	}
	return q
}

func pair(c byte) byte {
	if i := strings.IndexByte("([{<", c); i >= 0 {
		return ")]}>"[i]
	}
	return c
}

// closing is where what opens at byte i of s ends, or the end of s.
func closing(s string, i int) int {
	open, end := s[i], pair(s[i])
	for depth, j := 0, i+1; j < len(s); j++ {
		switch {
		case s[j] == '\\' && open != '\\':
			j++
		case s[j] == end:
			if depth == 0 {
				return j
			}
			depth--
		case s[j] == open:
			depth++
		}
	}
	return len(s)
}

// escaped is what a backslash and what follows it stand for between double quotes. The others are left to str: they need
// more than ASCII, or change what comes after them.
var escaped = regexp.MustCompile(`^\\(?:([tnrfbae])|x([0-9a-fA-F]{1,2})|x\{([0-9a-fA-F]+)\}|([0-7]{1,3})|([!-/:-@\[-\x60{-~ \n]))`)

// constantString is the string that s, a term, is, where it interpolates nothing.
func constantString(s string) (string, bool) {
	if s == "" || s[0] != '\'' && s[0] != '"' && !quoteLike(s) {
		return "", false
	}
	q := quoted(s)
	if q.flags != "" { // more than a string: `'a' . 'b'`
		return "", false
	}
	var out []byte
	switch {
	case s[0] == '\'' || q.how == "q":
		for i := 0; i < len(q.body); i++ {
			if c := q.body[i]; c == '\\' && i+1 < len(q.body) && strings.IndexByte(string([]byte{'\\', q.open, pair(q.open)}), q.body[i+1]) >= 0 {
				i++
			}
			out = append(out, q.body[i])
		}
	case s[0] == '"' || q.how == "qq":
		for i := 0; i < len(q.body); i++ {
			switch c := q.body[i]; c {
			case '$', '@':
				return "", false
			case '\\':
				m := escaped.FindStringSubmatch(q.body[i:])
				if m == nil {
					return "", false
				}
				n, err := uint64(0), error(nil)
				switch {
				case m[1] != "":
					n = uint64("\t\n\r\f\b\a\x1b"[strings.Index("tnrfbae", m[1])])
				case m[4] != "":
					n, err = strconv.ParseUint(m[4], 8, 32)
				case m[5] != "":
					n = uint64(m[5][0])
				default:
					n, err = strconv.ParseUint(m[2]+m[3], 16, 32)
				}
				if err != nil || n > 0x7f {
					return "", false
				}
				out = append(out, byte(n))
				i += len(m[0]) - 1
			default:
				out = append(out, c)
			}
		}
	default:
		return "", false
	}
	return string(out), true
}

// thing lowers a literal: a number, a string that interpolates nothing, or what is read from a handle.
func (l *lowerer) thing(n node, s string, ctx Context) Operand {
	fixed, ok := constantString(s)
	switch {
	case s[0] == '<' && (!strings.HasPrefix(s, "<<") || s == "<<>>"):
		if l.isSub("readline") || l.tying {
			return l.call(n, nil, ctx, "")
		}
		handle := l.made(n, one(Glob))
		if of := s[1 : len(s)-1]; strings.HasPrefix(of, "$") && aWord.MatchString(of[1:]) {
			handle = l.scalarNamed(n, of)
		}
		op := Op{Kind: opBuiltin, Name: "readline", Args: []Operand{handle}, Context: ctx, Type: one(Str | Undef), runs: runsObject}
		if ctx == ListContext {
			op.Type = anyOf(value{Members: Str})
		}
		return result(l.emit(n, op))
	case l.strings:
		return l.unknown(n, ScalarContext)
	case ok:
		return Operand{kind: literal, fixed: text(fixed)}
	case s[0] >= '0' && s[0] <= '9' || s[0] == '.':
		if l.numbers {
			return l.unknown(n, ScalarContext)
		}
		if c, ok := literalNumber(s); ok {
			return Operand{kind: literal, fixed: c}
		}
	}
	return l.made(n, one(Str)) // escapes, a v-string
}

// str lowers a string that interpolates, or a command.
func (l *lowerer) str(n node, s string, ctx Context) Operand {
	at := n.Span().Start
	if strings.HasPrefix(s, "<<") {
		from, to, ok := l.hereBody(l.at+at, s)
		if !ok { // it is in a string that is parsed by itself
			return l.notDone(at, n.Span().End, mention{vars: l.inSight(), text: string(l.file)}, ScalarContext)
		}
		if strings.HasSuffix(s, "'") {
			return l.made(n, one(Str))
		}
		return l.parts(n, string(l.file[from:to]), from)
	}
	if fixed, ok := constantString(s); ok {
		return Operand{kind: literal, fixed: text(fixed)}
	}
	q := quoted(s)
	runs := "" // the builtin that it calls
	switch {
	case q.open == '`' && q.how == "" || q.how == "qx":
		runs = "readpipe"
	case s[0] == '<':
		runs = "glob"
	}
	x := l.made(n, one(Str))
	if q.open != '\'' || q.how == "qq" {
		x = l.parts(n, q.body, l.at+at+q.at)
	}
	if runs != "" && l.isSub(runs) {
		return l.call(n, []Operand{x}, ctx, "")
	}
	if runs != "" {
		op := Op{Kind: opBuiltin, Name: runs, Args: []Operand{x}, Context: ctx, Type: one(Str | Undef)}
		if ctx == ListContext {
			op.Type = anyOf(value{Members: Str})
		}
		return result(l.emit(n, op))
	}
	return x
}

var hereStart = regexp.MustCompile(`<<(~?)\s*(?:"([^"\n]*)"|'([^'\n]*)'|\\?(\w+))`)

// hereBody is where in the file the body of the here-document is that opens at byte at. Those that open before it on its
// line have their bodies first.
func (l *lowerer) hereBody(at int, opener string) (from, to int, ok bool) {
	if at >= len(l.file) || !strings.HasPrefix(string(l.file[at:min(len(l.file), at+len(opener))]), opener) {
		return 0, 0, false
	}
	line := bytes.LastIndexByte(l.file[:at], '\n') + 1
	rest := bytes.IndexByte(l.file[at:], '\n')
	if rest < 0 {
		return 0, 0, false
	}
	next := at + rest + 1
	for _, m := range hereStart.FindAllStringSubmatchIndex(string(l.file[line:at+len(opener)]), -1) {
		text := string(l.file[line : at+len(opener)])
		word := ""
		for g := 4; g <= 8; g += 2 {
			if m[g] >= 0 {
				word = text[m[g]:m[g+1]]
			}
		}
		end, after := l.hereEnd(next, word, m[3] > m[2])
		if end < 0 {
			continue
		}
		if line+m[0] == at {
			return next, end, true
		}
		next = after
	}
	return 0, 0, false
}

// hereEnd is the start of the line that ends the here-document from byte from on, and of the line after it, or -1.
func (l *lowerer) hereEnd(from int, word string, indented bool) (end, after int) {
	for at := from; at < len(l.file); {
		next := len(l.file)
		if i := bytes.IndexByte(l.file[at:], '\n'); i >= 0 {
			next = at + i + 1
		}
		s := strings.TrimRight(string(l.file[at:next]), "\r\n")
		if indented {
			s = strings.TrimLeft(s, " \t")
		}
		if s == word {
			return at, next
		}
		at = next
	}
	return -1, -1
}

// givesList is whether root, the code of a piece of a string, is an array or a slice, whose values the string joins.
func givesList(root node) bool {
	for n := root; ; {
		u, k, text := core(n)
		switch k {
		case aVariable:
			return !strings.HasPrefix(text, "scalar ::=")
		case aSlice:
			return true
		case aCast:
			return strings.HasSuffix(text, "CAST_SNAIL")
		case other:
		default:
			return false
		}
		if u.Readings() != 1 {
			return u.Readings() == 0 || !strings.HasSuffix(rule(u, 0), "CAST_STAR") // which it is is not known, but `$x->$*` is one
		}
		below := kids(u, 0)
		if len(below) == 0 {
			return false
		}
		n = slices.MaxFunc(below, func(a, b node) int { // a statement, down to its term
			return (a.Span().End - a.Span().Start) - (b.Span().End - b.Span().Start)
		})
	}
}

// parts lowers s, the inside of a string at byte at of the file, and is the string they make.
func (l *lowerer) parts(n node, s string, at int) Operand {
	pieces, plain := l.pieces(n, s, at, false)
	if len(pieces) == 1 && plain {
		return l.operator(n, "text", pieces[0])
	}
	x := result(l.emit(n, Op{Kind: opMade, Name: "text", Type: one(Str)}))
	if l.overloads && len(pieces) > 0 { // an object that comes first has its `.` called with what is after it
		x, pieces = pieces[0], pieces[1:]
	}
	for _, p := range pieces {
		x = l.operator(n, ".", x, p)
	}
	if l.overloads && len(pieces) > 1 { // `$x = "a$o-b"` makes a string of what the last `.` gives, where `my $x = "a$o-b"` does not
		x = l.choice(n, []Operand{x, l.made(n, one(Str))}, ScalarContext)
	}
	return x
}

var (
	simpleVariable = regexp.MustCompile(strings.ReplaceAll(
		`^(?:\$(?:\{\s*\^?W+\s*\}|(?:::)?W+(?:(?:::|')W+)*|::W+|[&!@/\\,;.0-9])|@(?:\{\s*W+\s*\}|(?:::)?W+(?:::W+)*))`, "W", `[\w\p{L}\p{N}]`))
	arrayName  = regexp.MustCompile(`^@[\w:\p{L}]`)
	anIndex    = regexp.MustCompile(`^\[\s*[-$\w]`)
	inPattern  = regexp.MustCompile(`^\[(?:-?\d+|\$\w+)\]`)
	quantifier = regexp.MustCompile(`^\{\s*\d*\s*,?\s*\d*\s*\}`)
)

// pieces lowers each variable and block that s interpolates, in order. plain is whether s is nothing but one of them.
func (l *lowerer) pieces(n node, s string, at int, pattern bool) (out []Operand, plain bool) {
	plain = true
	last := 0
	for i := 0; i < len(s); {
		end := i
		switch {
		case s[i] == '\\':
			i += 2
			plain = false
			continue
		case s[i] == '$' && i+1 < len(s) && s[i+1] == '$' && (i+2 >= len(s) || !strings.ContainsAny(s[i+2:i+3], "{$_abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")):
			i += 2 // the process
			plain = false
			continue
		case (s[i] == '$' || s[i] == '@') && !(pattern && s[i] == '$' && (i+1 == len(s) || strings.IndexByte(")|", s[i+1]) >= 0)):
			end = l.piece1(s, i, pattern)
		}
		if end == i {
			i++
			plain = false
			continue
		}
		code := s[i:end]
		if l.overloads && !pattern && i > last { // the text between two is what the `.` of an object is given
			out = append(out, l.made(n, one(Str)))
		}
		last = end
		plain = plain && i == 0 && end == len(s)
		if m := simpleVariable.FindString(code); m == code && code[0] == '$' {
			x := l.scalarNamed(n, code)
			x.start, x.end = at+i, at+end
			out = append(out, x)
		} else if m == code {
			x := l.aggregate(n, code, ListContext)
			if plain = false; l.overloads && !pattern {
				x = l.operator(n, "text", x) // each of them by itself, before any `.`
			}
			out = append(out, x)
		} else {
			many, each := true, false
			x := l.piece(code, at+i, true, func(root node) Operand {
				many = givesList(root)
				each = many && l.overloads && !pattern
				return l.statements(root, 0, 0, listIf(each), true)
			})
			if each {
				x = l.operator(n, "text", x)
			}
			plain = plain && !many
			out = append(out, x)
		}
		i = end
	}
	if l.overloads && !pattern && last < len(s) {
		out = append(out, l.made(n, one(Str)))
	}
	return out, plain && len(out) == 1
}

// piece1 is the end of the variable or block that stands at byte i of s with all that is looked up in it, or i where a
// sigil is only itself.
func (l *lowerer) piece1(s string, i int, pattern bool) int {
	j := i + 1
	for j < len(s) && s[j] == '$' { // $$x, @$x
		j++
	}
	switch {
	case j < len(s) && s[j] == '{':
		j = min(closing(s, j)+1, len(s))
	default:
		start := j - 1
		m := simpleVariable.FindString(s[start:])
		if j > i+1 {
			m = simpleVariable.FindString("$" + s[j:])
		}
		if m == "" || s[i] == '@' && j == i+1 && !arrayName.MatchString(m) {
			return i
		}
		j = start + len(m)
	}
	for first := true; j < len(s); first = false {
		k := j
		if strings.HasPrefix(s[k:], "->") {
			if k += 2; k < len(s) && (strings.HasPrefix(s[k:], "@*") || strings.HasPrefix(s[k:], "%*") || strings.HasPrefix(s[k:], "$*")) {
				return k + 2
			}
			if k < len(s) && s[k] == '@' {
				k++
			}
		}
		switch {
		case k < len(s) && s[k] == '[' && (!pattern && anIndex.MatchString(s[k:]) || inPattern.MatchString(s[k:]) && (k > j || !first || l.hasArray(s[i:j]))):
			j = min(closing(s, k)+1, len(s))
		case k < len(s) && s[k] == '{' && !(pattern && quantifier.MatchString(s[k:])):
			j = min(closing(s, k)+1, len(s))
		default:
			return j
		}
	}
	return j
}

// hasArray is whether an array has the name of the scalar s, so that a bracket after it in a pattern is an index.
func (l *lowerer) hasArray(s string) bool {
	_, ok := l.seek("@" + plainName(s)[1:])
	return ok
}

// aSignature is the start of a sub with a signature or, where that is not on, a prototype.
var aSignature = regexp.MustCompile(`\bsub\b[^{;]*\(`)

// signatures is whether subs have signatures at byte at of the file, and whether that is known.
func (l *lowerer) signatures(at int) (on, known bool) {
	first, all := -1, true // the first `use VERSION`, and whether each of them turns signatures on
	for _, u := range l.index.after("use") {
		if m := perlVersion.FindSubmatch(l.file[u:]); m != nil {
			minor, _ := strconv.Atoi(string(m[1]))
			if first < 0 {
				first = u
			}
			on, all = on || minor >= 35, all && minor >= 35
		}
	}
	if l.index.has("signatures") || l.hinted {
		return false, false
	}
	if !on {
		return false, len(l.unread) == 0
	}
	return true, all && first < at && !bytes.Contains(l.file[:first], []byte("{"))
}

// piece parses code, which stands at byte at of the file, by itself, and has use lower it. shortcut: it is parsed with
// no import in scope, so a call without parentheses may not parse; code that does not is not lowered. counted is
// whether it is code of the program, which may be inside a string for only so deep.
func (l *lowerer) piece(code string, at int, counted bool, use func(root node) Operand) Operand {
	src, was := l.src, l.at
	says, known := "", true
	if l.utf8 {
		says = "use utf8;"
	}
	if aSignature.MatchString(code) {
		var on bool
		if on, known = l.signatures(at); on {
			says += "use feature 'signatures';"
		}
	}
	l.src, l.at = []byte(says+code), at-len(says)
	defer func() { l.src, l.at = src, was }()
	if counted {
		l.depth++
		defer func() { l.depth-- }()
	}
	if l.depth <= maxDepth && known {
		if s, _, err := cst.Parse(l.src, new(load.Result).Scope()); err == nil && s != nil {
			return use(s.Root())
		}
	}
	return l.notDone(0, len(l.src), mention{vars: l.inSight(), text: code}, ScalarContext)
}

// matching is a match: what it gives, what it gives where it succeeds in a list,
// whether it is negated by a `!~`, and what follows on a success, or nil.
type matching struct {
	Operand
	gives Type // where it matched in a list
	not   bool
	won   func()
}

// tries lowers n up to where it is known whether it matched, if n is a match.
func (l *lowerer) tries(n node, ctx Context) (m matching, ok bool) {
	if is(n, "term ::= PMFUNC") {
		n = n.Child(0, 0)
	}
	switch {
	case n.Symbol() == "PMFUNC":
		m = l.match(n, l.text(n), l.topic(n), ctx)
		l.gave(n, m.Operand)
		return m, true
	case is(n, "termbinop ::= term MATCHOP term"):
		return l.bind(n, kids(n, 0), ctx), true
	}
	return m, false
}

// settled is what the match m gives, once what follows a success is lowered.
func (l *lowerer) settled(n node, m matching) Operand {
	if m.won != nil {
		won, end := l.newBlock(), l.newBlock()
		l.either(won, end)
		l.start(won)
		m.won()
		l.jump(end)
		l.start(end)
	}
	if m.not {
		return l.operator(n, "!", m.Operand)
	}
	return m.Operand
}

// fork ends the block with test, which goes to out[0] or to out[1], and lowers won, if there is one, on the way to out[at].
func (l *lowerer) fork(test OpID, out [2]blockID, at int, won func()) {
	if won == nil {
		l.branch(test, out[0], out[1])
		return
	}
	to := out[at]
	out[at] = l.newBlock()
	l.branch(test, out[0], out[1])
	l.start(out[at])
	won()
	l.jump(to)
	l.test = test
}

// bind lowers `x =~ y`.
func (l *lowerer) bind(n node, k []node, ctx Context) (m matching) {
	x := l.expr(k[0], ScalarContext)
	p := down(k[2], false)
	if p.Symbol() == "term" && is(p, "term ::= PMFUNC") {
		p = p.Child(0, 0)
	}
	not := l.text(k[1]) == "!~"
	if not {
		ctx = ScalarContext
	}
	if p.Symbol() == "PMFUNC" && quoted(l.text(p)).how != "qr" {
		m = l.match(p, l.text(p), x, ctx)
	} else {
		y := l.expr(p, ScalarContext)
		if l.evalled {
			l.evalString(n, VoidContext, y)
		}
		m.Operand = l.matched(n, []Operand{x, y}, ctx, unknownGroups)
		m.won, m.gives = l.sets(n, unknownGroups), unknownGroups
	}
	m.not = not
	l.gave(k[2], m.Operand)
	if not {
		l.note(n, valueAt{is: Boolean})
	} else {
		l.gave(n, m.Operand)
	}
	return m
}

// matched is what a match gives: a truth, or gives where it succeeds and nothing where it fails.
func (l *lowerer) matched(n node, args []Operand, ctx Context, gives Type) Operand {
	op := Op{Kind: opBuiltin, Name: "=~", Args: args, Context: ctx, Type: one(Boolean), runs: runsObject}
	if l.anytime || l.patterns { // a qr// may hold code
		l.looks(n, "text", args...)
		op.runs = runsAny
	}
	if ctx == ListContext {
		op.Type = join(list{}.typ(), gives)
	}
	return result(l.emit(n, op))
}

var codeInPattern = regexp.MustCompile(`\((?:\?\??|\*)\{`)

// uncommented is the pattern body with a blank for each byte of a comment, in which perl finds neither a variable nor code:
// `(?#...)`, and, with the flag x, from a `#` to the end of its line. Neither starts in a class, which ends for perl at the
// first `]`, variable, or `\U` and its like.
func (l *lowerer) uncommented(body string, x bool) string {
	out, class := []byte(body), false
	for i := 0; i < len(body); i++ {
		end := 0
		switch c := body[i]; {
		case c == '\\':
			i++
			class = class && !strings.ContainsAny(body[i:min(i+1, len(body))], "lLuUEQF")
		case c == '[':
			class = true
		case c == ']':
			class = false
		case c == '$' || c == '@':
			if to := l.piece1(body, i, true); to > i {
				class, i = false, to-1
			}
		case class:
		case c == '(' && codeStart.MatchString(body[i:]):
			i = closing(body, i+strings.IndexByte(body[i:], '{'))
		case c == '#' && x:
			end = strings.IndexByte(body[i:]+"\n", '\n')
		case strings.HasPrefix(body[i:], "(?#"):
			end = strings.IndexByte(body[i:]+")", ')')
		}
		for ; end > 0 && i < len(body); end-- {
			out[i] = ' '
			i++
		}
	}
	return string(out)
}

var codeStart = regexp.MustCompile("^" + codeInPattern.String())

// match lowers the pattern literal s with x for what it is matched to.
func (l *lowerer) match(n node, s string, x Operand, ctx Context) matching {
	q := quoted(s)
	plain := func(x Operand) matching { return matching{Operand: x} }
	groups, known := groupsOf(q)
	at := l.at + n.Span().Start
	args := []Operand{x}
	if q.how != "tr" && q.how != "y" {
		body := l.uncommented(q.body, strings.Contains(q.flags, "x"))
		whole := body
		for _, m := range codeInPattern.FindAllStringIndex(whole, -1) { // it runs in this match, or in one with a qr// that is kept
			l.coded = true
			open := m[1] - 1
			end := closing(whole, open)
			body = body[:m[0]] + strings.Repeat(" ", end-m[0]) + body[end:]
			l.inBody(false, false, func() {
				l.piece(whole[open+1:end], at+q.at+open+1, true, func(root node) Operand { return l.statements(root, 0, 0, ScalarContext, true) })
			})
		}
		if q.open == '\'' { // nothing else in it is code
			body = ""
		}
		more, _ := l.pieces(n, body, at+q.at, true)
		args = append(args, more...)
		known = known && !l.flagged && len(more) == 0 && !codeInPattern.MatchString(q.body)
		l.repeats = l.repeats || q.body == ""
		if l.evalled && strings.ContainsAny(body, "$@") {
			l.evalString(n, VoidContext, more...)
		}
	}
	switch q.how {
	case "qr":
		l.looks(n, "text", args[1:]...)
		return plain(l.made(n, one(Regex)))
	case "tr", "y":
		if strings.Contains(q.flags, "r") {
			return plain(l.operator(n, "text", x))
		}
		if q.second == "" && !strings.ContainsAny(q.flags, "ds") { // it only counts
			l.operator(n, "text", x)
			return plain(l.made(n, one(Int)))
		}
		if l.elemental(x) { // `tr/a-c/abc/` only counts too
			l.maybe(func() { l.writeText(n, x, false) })
		} else {
			l.writeText(n, x, false)
		}
		return plain(l.made(n, one(Int)))
	}
	t := unknownGroups
	if known {
		t = tookAll(groups)
	}
	won := l.sets(n, t)
	if len(groups) > maxPositions {
		won = l.sets(n, unknownGroups)
	}
	if q.how == "s" {
		m := matching{Operand: l.matched(n, args, ScalarContext, t)}
		l.ops[m.op].Type = one(Int | False)
		var got []Operand
		copies := strings.Contains(q.flags, "r")
		m.won = func() {
			if won != nil {
				won()
			}
			if !copies && (strings.Contains(q.flags, "e") || strings.ContainsAny(q.second, "$@")) { // the code finds a text there
				l.writeText(n, x, false)
			}
			got = l.replaced(n, q, at)
			l.looks(n, "text", got...)
			if !copies { // the code may have taken an element away
				l.writeText(n, x, x.kind == variable && strings.Contains(q.flags, "e"))
			}
		}
		if copies {
			l.settled(n, m)
			return plain(result(l.emit(n, Op{Kind: opBuiltin, Name: "s///r", Args: append(args, got...), Type: one(Str), runs: runsObject, names: l.operand(x)}))) // x itself, where nothing is replaced
		}
		return m
	}
	if known && matchesNumbers(q) && !l.quiet {
		sets := won
		won = func() {
			on := l.newBlock()
			l.edge(on, l.emit(n, Op{Kind: opTest, Args: []Operand{x}, Keep: isNumber}), 0)
			l.stop()
			if l.start(on); sets != nil {
				sets()
			}
		}
	}
	switch every := strings.Contains(q.flags, "g"); {
	case known && len(groups) == 0 && !every:
		t = one(Int)
	case known && len(groups) == 0:
		t = list{at: []value{{Members: Str}}, sure: 1, rest: value{Members: Str}}.typ()
	case known && every:
		l := *t.list
		l.rest = l.all()
		t = l.typ()
	}
	return matching{Operand: l.matched(n, args, ctx, t), gives: t, won: won}
}

// replaced lowers the second part of an `s///`.
func (l *lowerer) replaced(n node, q quote, at int) []Operand {
	switch {
	case strings.Count(q.flags, "e") > 1:
		l.evalString(n, VoidContext)
		return nil
	case strings.Contains(q.flags, "e"):
		scope, pkg := l.scope, l.pkg // it is a block
		defer func() { l.scope, l.pkg = scope, pkg }()
		l.maybe(func() {
			l.looks(n, "text", l.piece(q.second, at+q.secondAt, true, func(root node) Operand {
				return l.scoped(n, func() Operand { return l.statements(root, 0, 0, ScalarContext, true) })
			}))
		})
		return nil
	case q.open == '\'':
		return nil
	}
	out, _ := l.pieces(n, q.second, at+q.secondAt, false)
	return out
}

// maybe has what inside lowers run any number of times, or not at all.
func (l *lowerer) maybe(inside func()) {
	head, turn, end := l.newBlock(), l.newBlock(), l.newBlock()
	l.jump(head)
	start := OpID(len(l.ops))
	l.start(head)
	l.either(turn, end)
	l.start(turn)
	inside()
	l.jump(head)
	l.repeated(start)
	l.start(end)
}
