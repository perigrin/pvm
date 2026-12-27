// ABOUTME: The lexer's resumable State, the safe checkpoints a full lex records, and Resume (spec §6.3.1).
// ABOUTME: Lexing from a checkpoint to EOF reproduces the full Tokenize* stream's suffix from that byte.

package lexer

import (
	"bytes"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// State is everything the lexer carries from one token to the next: the
// expect state, the bracket stack, the heredoc queue, the pragmas, the
// declared names and every one-token carry. If two states are Equal, lexing
// forward from the same byte of the same source produces identical tokens.
//
// It is the lexer itself with its cursor, source and output cleared, so a
// field added to lexer is part of the state without anyone remembering to add
// it. TestLexStateClonesEveryReference holds Clone to the same rule.
//
// Quotes, regexes, POD, heredoc bodies and format bodies are each one token,
// scanned within a single step, so the lexer has no sublex or delimiter stack
// for a state to carry: a step boundary is never inside one.
type State struct{ l lexer }

// Checkpoint is a byte offset and the state the lexer had there.
type Checkpoint struct {
	Byte  int
	State State
}

// checkpointStride is the minimum spacing between recorded checkpoints, so a
// 5,000-line file holds hundreds rather than thousands (spec §6.3.1).
const checkpointStride = 512

// StartState is Tokenize's state at byte 0.
func StartState() State { return StartStateBarewords(BarewordOperators) }

// StartStateBarewords is TokenizeBarewords's state at byte 0.
func StartStateBarewords(barewordOps []string) State {
	return State{lexer{expect: XState, barewordOps: barewordOps}}
}

// StartStateTyped is TokenizeTyped's state at byte 0.
func StartStateTyped() State {
	return State{lexer{expect: XState, signatures: true, typed: true, barewordOps: BarewordOperators}}
}

// Checkpoints lexes src from start, as the Tokenize* call start belongs to
// does, and returns its tokens with the safe checkpoints it passed: byte 0,
// then at most one per checkpointStride bytes.
func Checkpoints(src []byte, start State) ([]Token, []Checkpoint) {
	return checkpoints(src, start, checkpointStride)
}

func checkpoints(src []byte, start State, stride int) ([]Token, []Checkpoint) {
	l := start.Clone().l
	l.src = src
	cps := []Checkpoint{{Byte: 0, State: start.Clone()}}
	for l.pos < len(l.src) {
		l.step(scanOne)
		if l.pos-cps[len(cps)-1].Byte >= stride && l.atCheckpoint() {
			cps = append(cps, Checkpoint{Byte: l.pos, State: State{l}.Clone()})
		}
	}
	return l.toks, cps
}

// Resume lexes src from cp to the end of input. src must hold the same bytes
// before cp.Byte as the source cp was recorded on: a scanner reads a few
// bytes and tokens behind the cursor, and a checkpoint only follows a `;` or
// a block's `}`, which none of those reads looks past.
func Resume(src []byte, cp Checkpoint) []Token {
	l := cp.State.Clone().l
	l.src, l.pos = src, cp.Byte
	return tokenize(&l)
}

// atCheckpoint reports whether the cursor sits just after a `;` or a block's
// `}` at bracket depth 0, in a safe state, with no lookahead having decided a
// token by a byte past it -- so the tokens before it depend only on the bytes
// before it, and an edit after it leaves them as they are.
func (l *lexer) atCheckpoint() bool {
	t := l.toks[len(l.toks)-1]
	return t.End == l.pos && (t.Kind == Semicolon || t.Kind == CloseBracket && l.src[t.Start] == '}') &&
		l.safe() && l.peekEnd <= l.pos
}

// safe is spec §6.3.1's safe-checkpoint condition in this lexer's terms: a
// statement is starting, no bracket is open, no heredoc is queued and no
// format body is about to begin. No `[` may be open by count either:
// containerTypeSigil walks back over raw `[`/`]` with no stop at `;`, and
// would otherwise cross the checkpoint to reach one (review of #509).
func (l *lexer) safe() bool {
	return l.expect == XState && len(l.brackets) == 0 && len(l.pending) == 0 &&
		!l.pendingFormat && !l.inFormat && l.openSquares == 0
}

// Equal reports whether s and o lex forward identically. An empty collection
// equals a missing one.
func (s State) Equal(o State) bool {
	return reflect.DeepEqual(s.Clone().l, o.Clone().l)
}

// Clone is a deep copy, so the lexer going on from a checkpoint cannot write
// into it. Empty collections become nil, which is what lets Equal compare
// with reflect.DeepEqual.
func (s State) Clone() State {
	c := s.l
	c.src, c.pos, c.toks, c.peekEnd, c.declsShared = nil, 0, nil, 0, false
	c.barewordOps = cloneOrNil(c.barewordOps)
	c.brackets = cloneOrNil(c.brackets)
	c.lexSubs = cloneOrNil(c.lexSubs)
	c.packages = cloneOrNil(c.packages)
	c.pragmaScopes = cloneOrNil(c.pragmaScopes)
	c.lexSubBodies = cloneOrNil(c.lexSubBodies)
	c.toldScopes = cloneOrNil(c.toldScopes)
	c.openUses = cloneOrNil(c.openUses)
	c.pending = cloneOrNil(c.pending)
	for i := range c.pending {
		c.pending[i].term = bytes.Clone(c.pending[i].term)
	}
	if len(c.constSubs) == 0 {
		c.constSubs = nil
	} else {
		c.constSubs = maps.Clone(c.constSubs)
	}
	if len(c.subs) == 0 {
		c.subs = nil
	} else {
		c.subs = maps.Clone(c.subs)
	}
	return State{c}
}

func cloneOrNil[T any](s []T) []T {
	if len(s) == 0 {
		return nil
	}
	return slices.Clone(s)
}

// Reading is how the opt-in branching mode reads one user word: as one of
// the declarations toke.c tells apart would have it read. Tokenize reads
// every word as ReadDefault.
type Reading int

const (
	// ReadDefault is Tokenize's own reading.
	ReadDefault Reading = iota
	// ReadOperator reads the word as a value, so an operator follows it: a
	// word no sub is declared for, or a sub with the empty prototype.
	ReadOperator
	// ReadList reads it as a sub called with arguments, so a term follows:
	// its `{` opens an anonymous hash, and a scalar after it fills the
	// operator's first slot as a print's handle does. A declared sub, or an
	// undeclared word before a scalar where an indirect object is read.
	ReadList
	// ReadBlock reads the `{` after it as a block: a sub whose prototype
	// starts with `&`, or an undeclared word where an indirect object's
	// block is read.
	ReadBlock
)

// branch is the reading a Cursor's fork gives the word at byte at. A zero
// branch reads nothing, and the word spends it, so a fork that has passed its
// word carries the state an unforked lexer does.
type branch struct {
	at int
	as Reading
}

// Cursor is the opt-in branching mode: a lexer stepped one token at a time,
// which a caller forks before a word to lex on with that word read as a
// declaration would have it. Tokenize never makes one, and a Cursor never
// forked lexes exactly as Tokenize does.
//
// The mode records no checkpoints, and Checkpoints and Resume lex with it
// off: checkpoints in branching mode are left to incremental reparse, which
// is built after milestone C only if G3 fails without it (the chart
// consumer-API design, §5.3).
type Cursor struct{ l lexer }

// NewCursor starts a Cursor on src from start.
func NewCursor(src []byte, start State) *Cursor {
	l := start.Clone().l
	l.src = src
	return &Cursor{l}
}

// Step lexes one token, and reports false at the end of input.
func (c *Cursor) Step() bool {
	if c.l.pos >= len(c.l.src) {
		return false
	}
	c.l.step(scanOne)
	return true
}

// Pos is the byte the next token starts at.
func (c *Cursor) Pos() int { return c.l.pos }

// Tokens are the tokens lexed so far. The caller must not change them.
func (c *Cursor) Tokens() []Token { return c.l.toks }

// Fork returns a copy of c that reads the word starting at byte at as r.
// c must not have lexed that word yet.
func (c *Cursor) Fork(at int, r Reading) *Cursor {
	f := &Cursor{State{c.l}.Clone().l}
	f.l.src, f.l.pos, f.l.peekEnd = c.l.src, c.l.pos, c.l.peekEnd
	f.l.toks = slices.Clone(c.l.toks)
	if r != ReadDefault {
		f.l.branch = branch{at: at, as: r}
	}
	return f
}

// Candidate reports whether word, the next token c lexes, is a word toke.c
// reads by what it is declared as: a user word where a term may stand, not
// one the file declared before it, and not a name a keyword or sigil before
// it takes (a sub's, a package's, a loop label's, a method's, an
// attribute's).
func (c *Cursor) Candidate(word Token) bool {
	l := &c.l
	w := string(l.src[word.Start:word.End])
	if word.Kind != Word || perlKeywords[w] && w != "x" && !word.LexSub || strings.HasPrefix(w, "CORE::") ||
		l.expect == XOperator || l.expect == XPostDeref || l.globStar || l.sawAttrColon || l.attrArgDepth > 0 || l.decl == declAttrs {
		return false
	}
	if _, ok := l.declaredSub(w); ok && w != "x" || l.lexSubInScope(w) {
		return false
	}
	return l.mayCall(len(l.toks))
}

// mayCall is whether a word at toks[i] may call a sub: no keyword or sigil
// before it takes it as a name.
func (l *lexer) mayCall(i int) bool {
	j := l.significantBefore(i)
	if j < 0 {
		return true
	}
	if l.toks[j].Kind == FuncSigil {
		return false
	}
	switch string(l.src[l.toks[j].Start:l.toks[j].End]) {
	case "->", "use", "no", "require", "package", "sub", "format", "class", "method", "goto", "last", "next", "redo", "dump":
		return false
	}
	return true
}

// HandleSlot reports whether the next token c lexes stands in a print's
// handle slot, or another handle-taking builtin's.
func (c *Cursor) HandleSlot() bool { return c.l.inHandleSlot(len(c.l.toks)) }

// StatementStart reports whether c's position is the start of a statement
// as the source spells one: the start of input, or after a `;`, a block's
// `{` or a statement block's `}`, inside no bracket but a block's, with no
// heredoc body or format to come. After a `}` the word at c's position must
// not continue the block's statement: `else`, `elsif` and `continue` do, and
// a `do {}`'s `}` leaves an operator expected, so its `while` is no start.
func (c *Cursor) StatementStart() bool {
	l := &c.l
	if len(l.pending) > 0 || l.pendingFormat || l.inFormat {
		return false
	}
	if n := len(l.brackets); n > 0 && l.brackets[n-1] != braceBlock && l.brackets[n-1] != braceTermBlock {
		return false
	}
	j := l.significantBefore(len(l.toks))
	if j >= 0 && l.toks[j].Kind == CloseBracket && l.src[l.toks[j].Start] == '}' && l.expect == XState {
		e := l.pos
		for e < len(l.src) && isWordByte(l.src[e]) {
			e++
		}
		w := string(l.src[l.pos:e])
		return w != "else" && w != "elsif" && w != "continue"
	}
	return j < 0 || l.toks[j].Kind == Semicolon || l.toks[j].OpensBlock && l.src[l.toks[j].Start] == '{'
}

// Rejoins reports whether c and o, forked from one Cursor, have met again:
// at one byte, with Equal states and the same last behind significant
// tokens and the trivia among them. A State does not carry the tokens a
// scanner reads behind the cursor, so equal states alone are not a rejoin.
func (c *Cursor) Rejoins(o *Cursor, behind int) bool {
	if c.l.pos != o.l.pos {
		return false
	}
	a, b := c.l.toks[tail(c.l.toks, behind):], o.l.toks[tail(o.l.toks, behind):]
	return slices.Equal(a, b) && State{c.l}.Equal(State{o.l})
}

// tail is the index of the n-th significant token from the end of toks, or 0.
func tail(toks []Token, n int) int {
	for i := len(toks) - 1; i >= 0; i-- {
		if !IsTrivia(toks[i].Kind) {
			if n--; n == 0 {
				return i
			}
		}
	}
	return 0
}

// Expect is the expect state the next token is lexed in.
func (c *Cursor) Expect() Expect { return c.l.expect }

// BranchBound is how many significant tokens past its word Branch follows a
// reading before closing it unrejoined. internal/chart's census
// (testdata/branching/census.txt and points/) measured the longest branch
// that rejoins at 56 significant tokens, a heredoc in perl.git's op/sub.t,
// and the spike's at 73; 128 is the spike's figure with about 75% headroom.
// Every longer census branch ran to the end of input without rejoining, so
// the bound closes those sooner and moves no rejoin.
const BranchBound = 128

// rejoinBehind is how many significant tokens before the cursor two readings
// must share to rejoin: as far back as the lexer's scanners read a token
// (significantBefore, afterUserWord), save two that read further. endsTerm
// recurses through a run of `x` words with no limit, and containerTypeSigil,
// in typed mode, walks back to balance `[` and `]`. So a rejoin on this
// window is a candidate, and follow verifies it, as internal/chart's census
// does, by lexing both readings on to the end of input.
const rejoinBehind = 4

// Point is a word whose readings lex what follows it differently.
type Point struct {
	Word Token
	// Branches are the readings that lex otherwise than the default one,
	// each beside it.
	Branches []Branch
}

// Branch is one reading of a Point, beside the default reading.
type Branch struct {
	Reading Reading
	// Toks are the reading's tokens and Default the default reading's, each
	// from the word to where the two rejoin, or to where the branch closed.
	Toks, Default []Token
	// Rejoined is false where the branch was closed unrejoined, at
	// BranchBound or at the end of input. That is the report: the fix-up
	// decides such a point by the same rule as any other, and nothing is
	// marked.
	Rejoined bool
}

// Branch is the opt-in mode's emission at word, the next token c lexes: each
// reading a declaration could give it, followed beside the default reading
// until they rejoin, and false where word is no Candidate or every reading
// lexes as the default does. It takes no declarations and decides nothing:
// which reading stands is decided after loading. A word inside a branch is
// a point by the same rule: fork c with that branch's reading, step to the
// word and call Branch there.
func (c *Cursor) Branch(word Token) (Point, bool) {
	if !c.Candidate(word) {
		return Point{}, false
	}
	p := Point{Word: word}
	for _, r := range []Reading{ReadOperator, ReadList, ReadBlock} {
		if r == ReadBlock && !c.braceAfter(word) {
			continue
		}
		if b := c.follow(word.Start, r); !b.Rejoined || !slices.Equal(b.Toks, b.Default) {
			p.Branches = append(p.Branches, b)
		}
	}
	return p, len(p.Branches) > 0
}

// braceAfter reports whether a `{` is the first byte after word past
// whitespace and comments: only there is the word's block reading a reading.
// Past a POD block it is none: perl 5.42.0 refuses `mk\n=pod\n\n=cut\n{ 1 }`
// for a `sub mk(&)`.
func (c *Cursor) braceAfter(word Token) bool {
	i := skipSpaceAndCommentsFrom(c.l.src, word.End)
	return i < len(c.l.src) && c.l.src[i] == '{'
}

// follow lexes the word at byte at as r beside the default reading, stepping
// whichever is behind, until the two rejoin, one has lexed BranchBound
// significant tokens past the word, or the one behind is at the end of input.
// A rejoin counts only where the two, lexed on to the end of input from it,
// give the same tokens: a false one is stepped past, never reported. Where
// the readings' tokens since the fork are equal, so is everything a step
// reads, and the end-of-input lex is skipped.
func (c *Cursor) follow(at int, r Reading) Branch {
	k := len(c.l.toks)
	f, d := c.Fork(at, r), c.Fork(at, ReadDefault)
	b := Branch{Reading: r}
	for {
		if len(f.l.toks) > k && len(d.l.toks) > k && f.Rejoins(d, rejoinBehind) &&
			(slices.Equal(f.l.toks[k:], d.l.toks[k:]) || f.sameToEnd(d)) {
			b.Rejoined = true
			break
		}
		if significantCount(f.l.toks[k:]) > BranchBound || significantCount(d.l.toks[k:]) > BranchBound {
			break
		}
		fs, ds := true, true
		switch {
		case f.Pos() < d.Pos():
			fs = f.Step()
		case d.Pos() < f.Pos():
			ds = d.Step()
		default:
			fs, ds = f.Step(), d.Step()
		}
		if !fs || !ds {
			break
		}
	}
	b.Toks, b.Default = slices.Clone(f.l.toks[k:]), slices.Clone(d.l.toks[k:])
	return b
}

// sameToEnd reports whether c and o, lexed on from where they are to the end
// of input, give the same tokens. Neither is moved.
func (c *Cursor) sameToEnd(o *Cursor) bool {
	x, y := c.Fork(-1, ReadDefault), o.Fork(-1, ReadDefault)
	for x.Step() {
	}
	for y.Step() {
	}
	return slices.Equal(x.l.toks[len(c.l.toks):], y.l.toks[len(o.l.toks):])
}

// significantCount counts the tokens of toks that are not trivia.
func significantCount(toks []Token) int {
	n := 0
	for _, t := range toks {
		if !IsTrivia(t.Kind) {
			n++
		}
	}
	return n
}
