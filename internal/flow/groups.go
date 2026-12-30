// ABOUTME: What a match leaves in $1, $2 and so on: which groups a pattern has, and which of them it may pass over.
// ABOUTME: Where perl puts back what was there before, and which calls may run the same match once more.

package flow

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// maybeText is what a group has where nothing more is known of it.
const maybeText = Str | Undef

// unknownGroups is what a pattern leaves that is not known.
var unknownGroups = anyOf(value{Members: maybeText})

var (
	aGroup = regexp.MustCompile(`\$\{?\s*([1-9]\d*)\b`)
	// turnsGroup, after a `for`, and notAGroup give the name `$1` to another place.
	turnsGroup = regexp.MustCompile(`^\s*\$\d`)
	notAGroup  = regexp.MustCompile(`\*\{?['"]?[1-9]\d*['"]?\}?\s*=[^=~]`)
	// flagsAsUsed changes the flags of the patterns after it.
	flagsAsUsed = regexp.MustCompile(`^\s+re\b[^;]*/`)
	// notRead is what turns the text of a pattern into another.
	notRead   = regexp.MustCompile(`\\[QULFlu]`)
	aRepeat   = regexp.MustCompile(`^\{\s*(\d*)\s*(?:,\s*\d*\s*)?\}`)
	someFlags = regexp.MustCompile(`^\?(\^?[a-z]*)(?:-([a-z]*))?([:)])`)
	aNamed    = regexp.MustCompile(`^\?(?:P?<\w|')`)
	groupName = regexp.MustCompile(`^\?(?:P?<\w+>|'\w+')`)
	// resets changes the flags `a` and `m` in a part of the pattern.
	resets     = regexp.MustCompile(`\(\?(?:\^|[a-z]*[adlum])[a-z]*[-:)]|\(\?[a-z]*-[a-z]*[adlum]`)
	looksAside = regexp.MustCompile(`^\?<?[=!]`)
)

// groupNames is a place for each group that the file or a question names.
func (l *lowerer) groupNames(src []byte, questions []Question) {
	l.groups = map[string]varID{}
	turns := func(at int) bool { return turnsGroup.Match(src[at:]) }
	if slices.ContainsFunc(after(src, "for", -1), turns) || slices.ContainsFunc(after(src, "foreach", -1), turns) || notAGroup.Match(src) {
		return
	}
	name := func(text []byte) {
		for _, m := range aGroup.FindAllSubmatch(text, -1) {
			if n, err := strconv.Atoi(string(m[1])); err == nil && l.groups["$"+string(m[1])] == 0 {
				left := l.newCell(cell{name: "$" + string(m[1]), sigil: '$', body: none, group: n})
				l.groups["$"+string(m[1])] = l.newCell(cell{name: "$" + string(m[1]), sigil: '$', body: none, group: n, left: left})
			}
		}
	}
	name(src)
	for _, q := range questions {
		name([]byte(q.Expr))
	}
}

// groupsOf is what the groups have once the pattern q has matched, by their numbers, and whether that is known.
func groupsOf(q quote) (groups []Members, known bool) {
	s := q.body
	ascii := strings.Contains(q.flags, "a") && !resets.MatchString(s) // or a \d is a digit of any script
	// Behind a backslash a delimiter that means something in a pattern still means it: `m|a\|b|`.
	if s == "" || notRead.MatchString(s) || strings.IndexByte("|?*+.^$#", q.open) >= 0 && strings.Contains(s, "\\"+string(q.open)) {
		return nil, false
	}
	type level struct {
		first, own int  // the first of the groups in it, and how many are it itself
		at         int  // where its text starts
		looks, bar bool // whether it only looks at what is there, and whether it has arms
		x, n       bool // the flags
	}
	in := []level{{x: strings.Contains(q.flags, "x"), n: strings.Contains(q.flags, "n")}}
	skip := func(i int) int { // blanks and comments
		for i < len(s) {
			end := -1
			switch {
			case strings.HasPrefix(s[i:], "(?#"):
				end = strings.IndexByte(s[i:], ')')
			case in[len(in)-1].x && s[i] == '#':
				end = strings.IndexByte(s[i:], '\n')
			case in[len(in)-1].x && strings.IndexByte(" \t\r\n\f\v", s[i]) >= 0:
				end = 0
			default:
				return i
			}
			if end < 0 {
				return len(s)
			}
			i += end + 1
		}
		return i
	}
	passed := func(from int) {
		for i := from; i < len(groups); i++ {
			groups[i] |= Undef
		}
	}
	for i := skip(0); i < len(s); i = skip(i) {
		top := &in[len(in)-1]
		switch s[i] {
		case '\\':
			if i++; i < len(s) && s[i] == 'c' {
				i++
			}
			i++
		case '[':
			if i = classEnd(s, i); i < 0 {
				return nil, false
			}
		case '|':
			top.bar = true
			i++
		case '(':
			i++
			next := level{first: len(groups), at: i, x: top.x, n: top.n}
			switch rest := s[i:]; {
			case strings.HasPrefix(rest, "*"):
				return nil, false
			case aNamed.MatchString(rest):
				groups, next.own = append(groups, Str), 1
			case looksAside.MatchString(rest):
				next.looks = true
			case strings.HasPrefix(rest, "?>"):
				i += 2 // or its `>` would be read
			case strings.HasPrefix(rest, "?"):
				m := someFlags.FindStringSubmatch(rest)
				if m == nil { // a condition, a recursion, `(?|`
					return nil, false
				}
				if strings.HasPrefix(m[1], "^") {
					next.x, next.n = false, false
				}
				next.x = (next.x || strings.Contains(m[1], "x")) && !strings.Contains(m[2], "x")
				next.n = (next.n || strings.Contains(m[1], "n")) && !strings.Contains(m[2], "n")
				i += len(m[0])
				if m[3] == ")" { // for the rest of what it stands in
					top.x, top.n = next.x, next.n
					continue
				}
			case !top.n:
				groups, next.own = append(groups, Str), 1
			}
			in = append(in, next)
		case ')':
			if len(in) == 1 {
				return nil, false
			}
			if top.own > 0 && numberText(groupName.ReplaceAllString(s[top.at:i], ""), ascii, top.x) {
				groups[top.first] = Clean
			}
			in = in[:len(in)-1]
			i = skip(i + 1)
			m := aRepeat.FindStringSubmatch(s[i:])
			switch {
			case top.looks, i < len(s) && (s[i] == '?' || s[i] == '*'), m != nil && strings.Trim(m[1], "0") == "":
				passed(top.first)
			case top.bar:
				passed(top.first + top.own)
			}
		default:
			i++
		}
	}
	if len(in) > 1 {
		return nil, false
	}
	if in[0].bar {
		passed(0)
	}
	return groups, true
}

// classEnd is where the class that opens at byte i of the pattern s is over.
func classEnd(s string, i int) int {
	i++
	if i < len(s) && s[i] == '^' {
		i++
	}
	for first := true; i < len(s); first = false {
		switch {
		case s[i] == '\\':
			i += 2
		case s[i] == ']' && !first:
			return i + 1
		case strings.HasPrefix(s[i:], "[:") && strings.Contains(s[i:], ":]"):
			i += strings.Index(s[i:], ":]") + 2
		default:
			i++
		}
	}
	return len(s)
}

// A number in the text of a pattern: an optional sign, digits, and an optional point with digits after it.
const (
	aDigit   = `(?:\[[0-9]-[0-9]\]|\\d)`
	fewer    = `(?:` + aDigit + `(?:(?:[*+?]|\{[0-9]+(?:,[0-9]*)?\})[+?]?)?)*`
	digits   = fewer + aDigit + `(?:(?:\+|\{[1-9][0-9]*(?:,[0-9]*)?\})[+?]?)?` + fewer
	fraction = `(?:\\\.|\[\.\])` + digits
	numerals = `(?:(?:\[(?:\+\\?-|\\?-\\?\+|\\\+-|-|\+)\]|\\[+-]|-)\??)?` + digits + `(?:` + fraction + `|\((?:\?:)?` + fraction + `\)\??)?`
)

var (
	onlyNumber = regexp.MustCompile(`^` + numerals + `$`)
	allNumber  = regexp.MustCompile(`^(?:\^|\\A)(?:` + numerals + `|\((?:\?:|\?<\w+>)?` + numerals + `\))(?:\$|\\[zZ])$`)
)

// numberText is whether what s matches, a pattern or a part of one, is a number in digits and nothing else.
func numberText(s string, ascii, blanks bool) bool {
	return onlyNumber.MatchString(unspaced(s, blanks)) && (ascii || !strings.Contains(s, `\d`))
}

// matchesNumbers is whether only a number matches the pattern q.
func matchesNumbers(q quote) bool {
	return !strings.Contains(q.flags, "m") && allNumber.MatchString(unspaced(q.body, strings.Contains(q.flags, "x"))) &&
		(strings.Contains(q.flags, "a") || !strings.Contains(q.body, `\d`))
}

// unspaced is s without the blanks that count for nothing. One with a comment stays, and is no number then. In a class a blank
// counts: only /xx drops it there.
func unspaced(s string, blanks bool) string {
	if !blanks || strings.ContainsAny(s, `#`) || strings.Contains(s, `\ `) {
		return s
	}
	class := false
	return strings.Map(func(c rune) rune {
		class = c == '[' || class && c != ']'
		if !class && unicode.IsSpace(c) {
			return -1
		}
		return c
	}, s)
}

// tookAll is the list that groups are once a match has set them.
func tookAll(groups []Members) Type {
	l := list{sure: len(groups)}
	for _, m := range groups {
		l.at = append(l.at, value{Members: m})
	}
	return l.typ()
}

// sets is what lowers that a match has set the groups to t, or nil where nobody names one.
func (l *lowerer) sets(n node, t Type) func() {
	if len(l.groups) == 0 || l.quiet {
		return nil
	}
	return func() { l.setsGroups(n, Op{Kind: opTook, Type: t}) }
}

func (l *lowerer) setsGroups(n node, op Op) {
	op.writes = l.groupPlaces()
	l.matches++
	l.emit(n, op)
}

func (l *lowerer) groupPlaces() (out []varID) {
	for _, v := range l.groups {
		out = append(out, v, l.Program.vars[v].left)
	}
	slices.Sort(out)
	return out
}

// moment is a point between two operations, and how many matches were lowered before it.
type moment struct {
	block   blockID
	at      OpID
	matches int
}

func (l *lowerer) now() moment { return moment{l.cur, OpID(len(l.ops)), l.matches} }

// putGroupsBack has each group what it had at m, as perl does at the end of a block.
func (l *lowerer) putGroupsBack(n node, m moment) {
	if len(l.groups) > 0 && l.matches > m.matches && !l.quiet {
		l.setsGroups(n, l.putsBack(m))
	}
}

func (l *lowerer) putsBack(m moment) Op {
	return Op{Kind: opPutBack, Index: int(m.block), Step: int(m.at), writes: l.groupPlaces()}
}

// scoped is what inside lowers, as a block does that puts the groups back.
func (l *lowerer) scoped(n node, inside func() Operand) Operand {
	from := l.now()
	x := inside()
	if l.matches > from.matches && x != (Operand{}) && slices.ContainsFunc(l.operand(x).vars, func(v varID) bool { return l.Program.vars[v].group > 0 }) {
		x = result(l.emit(n, Op{Kind: opArm, Context: ListContext, Args: []Operand{x}, Keep: [2]Members{everything}})) // a copy
	}
	l.putGroupsBack(n, from)
	return x
}

// group is what group v has after operation id, which may set it.
func (r *run) group(id OpID, op *Op, v varID) Type {
	switch x := &r.vars[v]; op.Kind {
	case opTook:
		x := op.Type.list.position(x.group - 1)
		if x.none() {
			x.Members = Undef
		}
		return single(x)
	case opPutBack:
		if r.rematches[id] { // a label in between leads here too
			return r.callers(v)
		}
		t := r.before(blockID(op.Index), OpID(op.Step), v)
		if r.repeats && !t.none() { // an empty pattern may have used the one that set them
			t.value = t.with(maybeText)
		}
		return t
	default:
		if slices.Contains(op.writes, v) {
			return r.callers(v)
		}
		left := r.before(op.block, id, x.left).Members
		switch {
		case left&^maybeText != 0:
			return one(maybeText)
		case r.rematches[id]:
			return one(left)
		}
		return r.before(op.block, id, v)
	}
}

// callers is what group v has where it may be of a match that is not in this sub. One that says what a match leaves has a
// Scalar there, which no match leaves: any match that runs may be that one.
func (r *run) callers(v varID) Type {
	if r.vars[v].left == 0 {
		return one(Scalar)
	}
	return one(maybeText)
}

// matchesRun has a group written by each operation that may run a match, as perl keeps what a match took with the match
// itself: when a call has run it once more, the one around it finds what that took. Program.rematches says whether the match
// may be one of the sub that the operation is in; else it is one of a caller. Code that is not known may call each sub of
// the file, by a callback or by its name.
func (p *Program) matchesRun() (groups []varID) {
	for v := range p.vars {
		if p.vars[v].left != 0 {
			groups = append(groups, varID(v))
		}
	}
	if len(groups) == 0 {
		return nil
	}
	var unknown []bodyID // which that may be; 0 stands for code that is not in the file
	matches := make([]bool, len(p.bodies))
	matches[0] = true
	for b := range p.bodies {
		if p.bodies[b].code != 0 {
			unknown = append(unknown, bodyID(b))
		}
	}
	calls := func(op *Op) (codes []bodyID, any bool) {
		switch {
		case op.runs == runsNothing || op.runs == runsObject && !p.overloads:
			return nil, false
		case op.Kind == opCall && op.code != 0 && !p.vars[op.code].unknown:
			return p.vars[op.code].codes, false
		}
		return nil, true
	}
	next := make([]map[bodyID]bool, len(p.bodies)) // what the code of each body calls
	for b := range next {
		next[b] = map[bodyID]bool{}
	}
	all := make([]bool, len(p.bodies)) // and whether that may be unknown
	for i := range p.ops {
		op := &p.ops[i]
		b := p.blocks[op.block].body
		matches[b] = matches[b] || op.Kind == opTook
		codes, any := calls(op)
		all[b] = all[b] || any
		for _, c := range codes {
			next[b][c] = true
		}
	}
	var follow func(to map[bodyID]bool, b bodyID) // has to be what a call of b leads to as well
	follow = func(to map[bodyID]bool, b bodyID) {
		if to[b] {
			return
		}
		to[b] = true
		for c := range next[b] {
			follow(to, c)
		}
		if all[b] {
			follow(to, 0)
		}
		if b == 0 {
			for _, c := range unknown {
				follow(to, c)
			}
		}
	}
	leads := make([]map[bodyID]bool, len(p.bodies)) // to which bodies a call of each may lead, 0 being one that is unknown
	some := make([]bool, len(p.bodies))             // and whether one of them has a match
	called := func(c bodyID) {
		if leads[c] == nil {
			leads[c] = map[bodyID]bool{}
			follow(leads[c], c)
			for to := range leads[c] {
				some[c] = some[c] || matches[to]
			}
		}
	}
	p.rematches = map[OpID]bool{}
	for i := range p.ops {
		op := &p.ops[i]
		b := p.blocks[op.block].body
		if op.Kind == opPutBack && p.gotos {
			p.rematches[OpID(i)] = p.entered(op, OpID(i))
		}
		codes, any := calls(op)
		if any {
			codes = append(slices.Clip(codes), 0)
		}
		for _, c := range codes {
			if called(c); some[c] {
				p.rematches[OpID(i)] = p.rematches[OpID(i)] || b != 0 && matches[b] && leads[c][b]
			}
		}
	}
	return groups
}

// entered is whether a goto may lead to a label between op, which puts groups back, at id and the moment that they are
// taken from, from outside of that.
func (p *Program) entered(op *Op, id OpID) bool {
	at, from := blockID(op.Index), OpID(op.Step)
	for i, x := range p.blocks {
		if x.start < x.end && blockID(i) != at && x.body == p.blocks[at].body && from <= x.start && x.start <= id && (x.entry || slices.ContainsFunc(x.preds, func(e edge) bool {
			return e.from != at && p.blocks[e.from].end <= from || p.blocks[e.from].start > id
		})) {
			return true
		}
	}
	return false
}
