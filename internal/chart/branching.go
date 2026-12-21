// ABOUTME: The branch-point census: each user word whose readings by declaration lex the bytes after it differently.
// ABOUTME: It forks internal/lexer's opt-in branching mode at each word, steps every reading to its rejoin, and builds the branched lattice.

package chart

import (
	"container/heap"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/lexer"
)

// BranchBehind is how many significant tokens before the cursor two readings
// must share to rejoin: the furthest back the lexer's scanners read a token.
// The census checks every rejoin by lexing on to the end of the file.
const BranchBehind = 4

// BranchCorpus is a corpus the census reads: its files, by name.
type BranchCorpus struct {
	Name  string
	Root  string   // where perl runs the corpus from
	Files []string // paths under Root
}

// ErrNoCorpus is BranchCorpora's error when a corpus root is not on this
// machine, as opposed to one that is there and cannot be read.
var ErrNoCorpus = errors.New("corpus root is missing")

// BranchCorpora are T1 (every .t under T1_CORPUS), perl.git t/ (every .t under
// $PERL5_CORPUS/t) and chalk (every file under $CHALK_DIR's lib/ and script/),
// or an error naming the first that is missing.
func BranchCorpora() ([]BranchCorpus, error) {
	t1 := os.Getenv("T1_CORPUS")
	if t1 == "" {
		return nil, fmt.Errorf("T1_CORPUS is not set")
	}
	perl5 := os.Getenv("PERL5_CORPUS")
	if perl5 == "" {
		perl5 = "/opt/corpora/perl5"
	}
	chalk := os.Getenv("CHALK_DIR")
	if chalk == "" {
		chalk = "/home/user/perigrin/chalk"
	}
	isT := func(p string) bool { return strings.HasSuffix(p, ".t") }
	all := func(string) bool { return true }
	var out []BranchCorpus
	for _, c := range []struct {
		name, root string
		dirs       []string
		keep       func(string) bool
	}{
		{"t1", t1, []string{"."}, isT},
		{"perlgit", filepath.Join(perl5, "t"), []string{"."}, isT},
		{"chalk", chalk, []string{"lib", "script"}, all},
	} {
		bc := BranchCorpus{Name: c.name, Root: c.root}
		if _, err := os.Stat(c.root); errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("corpus %s: %s: %w", c.name, c.root, ErrNoCorpus)
		}
		for _, d := range c.dirs {
			err := filepath.WalkDir(filepath.Join(c.root, d), func(p string, e fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if !e.IsDir() && c.keep(p) {
					rel, _ := filepath.Rel(c.root, p)
					bc.Files = append(bc.Files, rel)
				}
				return nil
			})
			if err != nil {
				return nil, fmt.Errorf("corpus %s: %w", c.name, err)
			}
		}
		if len(bc.Files) == 0 {
			return nil, fmt.Errorf("corpus %s has no files under %s", c.name, c.root)
		}
		sort.Strings(bc.Files)
		out = append(out, bc)
	}
	return out, nil
}

// BranchReadings are the readings perl can give a word, in the order a
// point lists them; ReadBlock only before a `{`.
var BranchReadings = []lexer.Reading{lexer.ReadOperator, lexer.ReadList, lexer.ReadBlock}

// ReadingName names a reading as constructs.txt and the points files do.
func ReadingName(r lexer.Reading) string {
	switch r {
	case lexer.ReadOperator:
		return "operator"
	case lexer.ReadList:
		return "term"
	case lexer.ReadBlock:
		return "block"
	}
	return "linear"
}

// BranchPath is one reading of a point from the fork to where it rejoins the
// plain lex.
type BranchPath struct {
	Reading lexer.Reading
	// Toks are the reading's tokens from the word to the rejoin.
	Toks []lexer.Token
	// Plain is the index into the plain lex where the reading rejoins it,
	// len(plain) where it never does.
	Plain    int
	Rejoined bool
	// Verified is set where the reading, lexed on from its rejoin, gives the
	// plain lex's tokens to the end of the file.
	Verified bool
}

// BranchPoint is a word whose readings lex what follows it differently.
type BranchPoint struct {
	Byte      int
	Word      string
	Construct string
	// After is the word after the word, for construct "foo Bar".
	After string
	// Stmt is the first byte of the statement the word is in.
	Stmt int
	// Index is the word's index in the plain lex.
	Index int
	Paths []BranchPath
	// Span is the significant tokens on the longest branch, the plain lex's
	// included, from the word to its rejoin.
	Span int
	// End is the byte the last reading rejoins at, the end of the file
	// where one never does.
	End int
	// Nested is set where the word lies inside an earlier point's branches.
	Nested bool
	// Far is the index into the plain lex up to which the readings are
	// compared: the latest rejoin.
	Far int
}

// Seg is the reading b's tokens from the word to p.Far, the plain lex's
// after b rejoins it.
func (p BranchPoint) Seg(plain []lexer.Token, b BranchPath) []lexer.Token {
	return append(slices.Clone(b.Toks), plain[min(b.Plain, p.Far):p.Far]...)
}

// Path is p's reading r, if p has it.
func (p BranchPoint) Path(r lexer.Reading) (BranchPath, bool) {
	for _, b := range p.Paths {
		if b.Reading == r {
			return b, true
		}
	}
	return BranchPath{}, false
}

// Unrejoined reports whether some reading never rejoins.
func (p BranchPoint) Unrejoined() bool {
	for _, b := range p.Paths {
		if !b.Rejoined {
			return true
		}
	}
	return false
}

// BranchFile is one file's census.
type BranchFile struct {
	Name string
	// Tokens counts significant tokens; Candidates the words the branching
	// mode reads; OperatorWords the user words where an operator is expected.
	Tokens, Candidates, OperatorWords int
	// InReading counts the words inside another word's reading that a reading lexes otherwise (lexer.Lattice.
	// InReading); only a file with a candidate has any, and one with no point may, where a reading lexes as the plain
	// lex does but in another state.
	InReading int
	Plain     []lexer.Token
	Source    []byte
	Points    []BranchPoint
}

// CensusFile counts src's branch points. A leading UTF-8 byte order mark is dropped, as lex.Tokenize drops it: the
// census runs on the bytes after it, and every offset it reports is into src.
func CensusFile(name string, src []byte) BranchFile {
	if n := lex.BOM(src); n > 0 {
		f := CensusFile(name, src[n:])
		f.Source = src
		shift := func(ts []lexer.Token) {
			for i := range ts {
				ts[i].Start, ts[i].End = ts[i].Start+n, ts[i].End+n
			}
		}
		shift(f.Plain)
		for i := range f.Points {
			p := &f.Points[i]
			p.Byte, p.Stmt, p.End = p.Byte+n, p.Stmt+n, p.End+n
			for j := range p.Paths {
				shift(p.Paths[j].Toks)
			}
		}
		return f
	}
	plain := lexer.Tokenize(src)
	f := BranchFile{Name: name, Plain: plain, Source: src}
	c := lexer.NewCursor(src, lexer.StartState())
	stmt, end := 0, -1
	for _, t := range plain {
		if !lexer.IsTrivia(t.Kind) {
			f.Tokens++
		}
	}
	// A step lexes one token, or a newline's whitespace and the heredoc
	// bodies it releases; a word is always a step's first token.
	for k := 0; k < len(plain); k = len(c.Tokens()) {
		t := plain[k]
		if !lexer.IsTrivia(t.Kind) && c.StatementStart() {
			stmt = t.Start
		}
		if t.Kind == lexer.Word && c.Expect() == lexer.XOperator && !lexer.IsKeyword(string(src[t.Start:t.End])) {
			f.OperatorWords++
		}
		if c.Candidate(t) {
			f.Candidates++
			if p, ok := branchAt(c, src, plain, k); ok {
				p.Stmt, p.Nested = stmt, p.Byte < end
				end = max(end, p.End)
				f.Points = append(f.Points, p)
			}
		}
		if !c.Step() || !slices.Equal(c.Tokens(), plain[:len(c.Tokens())]) {
			panic(fmt.Sprintf("%s: the unforked cursor parted from Tokenize at byte %d", name, t.Start))
		}
	}
	if f.Candidates > 0 {
		f.InReading = lexer.NewCursor(src, lexer.StartState()).OnDemand().InReading()
	}
	return f
}

// branchAt forks c at the word plain[k] once per reading and reports the
// point there, if the readings do not all lex alike.
func branchAt(c *lexer.Cursor, src []byte, plain []lexer.Token, k int) (BranchPoint, bool) {
	w := plain[k]
	p := BranchPoint{Byte: w.Start, Word: string(src[w.Start:w.End]), Index: k, End: len(src)}
	next := nextByte(src, w.End)
	for _, r := range BranchReadings {
		if r == lexer.ReadBlock && next != '{' {
			continue
		}
		p.Paths = append(p.Paths, follow(c, w.Start, r, plain, k))
	}
	p.Far = k
	for _, b := range p.Paths {
		p.Far = max(p.Far, b.Plain)
	}
	far := p.Far
	segs := make([][]lexer.Token, len(p.Paths))
	for i, b := range p.Paths {
		segs[i] = p.Seg(plain, b)
	}
	alike := true
	for _, s := range segs[1:] {
		alike = alike && sameSignificant(s, segs[0])
	}
	if alike {
		return p, false
	}
	p.End = 0
	for i, b := range p.Paths {
		if !sameSignificant(segs[i], plain[k:far]) {
			p.Span = max(p.Span, significant(b.Toks), significant(plain[k:b.Plain]))
		}
		if b.Plain < len(plain) {
			p.End = max(p.End, plain[b.Plain].Start)
		} else {
			p.End = len(src)
		}
	}
	p.Construct = construct(c, src, w)
	if p.Construct == "foo Bar" {
		i := w.End
		for i < len(src) && strings.IndexByte(" \t\r\n", src[i]) >= 0 {
			i++
		}
		e := i
		for e < len(src) && (identStart(src[e]) || src[e] >= '0' && src[e] <= '9' || src[e] == ':') {
			e++
		}
		p.After = string(src[i:e])
	}
	return p, true
}

// follow lexes the reading r of the word at byte at beside the plain lex,
// from c, until the two rejoin, then lexes r on to the end of the file to
// check the rejoin held.
func follow(c *lexer.Cursor, at int, r lexer.Reading, plain []lexer.Token, k int) BranchPath {
	f, b := c.Fork(at, r), c.Fork(at, lexer.ReadDefault)
	bp := BranchPath{Reading: r, Plain: len(plain)}
	for {
		if f.Pos() == b.Pos() && len(f.Tokens()) > k && len(b.Tokens()) > k && f.Rejoins(b, BranchBehind) {
			bp.Rejoined, bp.Plain = true, len(b.Tokens())
			break
		}
		var fs, bs bool
		switch {
		case f.Pos() < b.Pos():
			fs, bs = f.Step(), true
		case b.Pos() < f.Pos():
			fs, bs = true, b.Step()
		default:
			fs, bs = f.Step(), b.Step()
		}
		if !fs || !bs {
			for f.Step() {
			}
			break
		}
	}
	n := len(f.Tokens())
	bp.Toks = slices.Clone(f.Tokens()[k:n])
	if bp.Rejoined {
		for f.Step() {
		}
		bp.Verified = slices.Equal(f.Tokens()[n:], plain[bp.Plain:])
	}
	return bp
}

// sameSignificant reports whether a and b have the same significant tokens
// in every field lex.Map reads: kind, span, OpensBlock, TermFollows, LexSub.
func sameSignificant(a, b []lexer.Token) bool {
	x, y := sig(a), sig(b)
	return slices.EqualFunc(x, y, func(s, t lexer.Token) bool {
		return s.Kind == t.Kind && s.Start == t.Start && s.End == t.End && s.OpensBlock == t.OpensBlock &&
			s.TermFollows == t.TermFollows && s.LexSub == t.LexSub
	})
}

func sig(ts []lexer.Token) []lexer.Token {
	return slices.DeleteFunc(slices.Clone(ts), func(t lexer.Token) bool { return lexer.IsTrivia(t.Kind) })
}

func significant(ts []lexer.Token) int { return len(sig(ts)) }

// nextByte is the first byte after i that is not whitespace, or 0.
func nextByte(src []byte, i int) byte {
	for ; i < len(src); i++ {
		if c := src[i]; c != ' ' && c != '\t' && c != '\n' && c != '\r' {
			return c
		}
	}
	return 0
}

// construct names the construct after the word w as constructs.txt does, or
// "other <bytes>" for one the table has no row for.
func construct(c *lexer.Cursor, src []byte, w lexer.Token) string {
	if c.HandleSlot() {
		return "handle slot"
	}
	i := w.End
	for i < len(src) && (src[i] == ' ' || src[i] == '\t' || src[i] == '\n' || src[i] == '\r') {
		i++
	}
	rest := src[i:]
	at := func(j int) byte {
		if j < len(rest) {
			return rest[j]
		}
		return 0
	}
	isWord := func(b byte) bool {
		return b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'
	}
	switch {
	case at(0) == '{':
		return "{"
	case at(0) == '(':
		return "foo ("
	case at(0) == '?':
		return "foo ?"
	case at(0) == '$':
		return "foo $x"
	case at(0) == '[':
		return "["
	case at(0) == '<' && at(1) == '<':
		return "<<"
	case at(0) == '<' && at(1) == '$':
		return "<$fh>"
	case at(0) == '<':
		return "<"
	case at(0) == '/' && at(1) == '/':
		return "//"
	case at(0) == '/':
		return "/"
	case at(0) == '&':
		return "&"
	case at(0) == '%':
		return "%"
	case at(0) == '*':
		return "*"
	case at(0) == '.' && at(1) >= '0' && at(1) <= '9':
		return ".5"
	case at(0) == 'x' && !isWord(at(1)) || at(0) == 'x' && at(1) >= '0' && at(1) <= '9':
		return "x"
	case at(0) == '-' && strings.IndexByte("rwxoRWXOezsfdlpSbcugktTBAMC", at(1)) >= 0 && at(1) != 0 && !isWord(at(2)):
		return "-e"
	case at(0) == '-' && isWord(at(1)):
		return "-bar"
	case identStart(at(0)):
		return "foo Bar"
	}
	n := min(len(rest), 2)
	return "other " + strings.ReplaceAll(string(rest[:n]), "\n", `\n`)
}

// BranchLattice is the file's lattice with every point's readings beside the
// plain lex: each reading that lexes otherwise than the plain one is a path
// from the node where they part to the node where they meet again.
func BranchLattice(tab *grammar.Tables, narrow func(*lex.Stream) *lex.Lattice[lex.None], src []byte, f BranchFile) (lin, br *lex.Lattice[lex.None]) {
	s, _ := lex.Map(src, f.Plain, tab.Tokens)
	lin = narrow(s)
	nodes := slices.Clone(lin.Nodes)
	edges := slices.Clone(lin.Edges)
	for _, p := range f.Points {
		for _, b := range p.Paths {
			alt := append(append(slices.Clone(f.Plain[:p.Index]), b.Toks...), f.Plain[b.Plain:]...)
			as, _ := lex.Map(src, alt, tab.Tokens)
			al := narrow(as)
			pre := 0
			for pre < len(al.Edges) && pre < len(lin.Edges) && sameEdge(al, lin, pre, pre) {
				pre++
			}
			suf := 0
			for suf < len(al.Edges)-pre && suf < len(lin.Edges)-pre && sameEdge(al, lin, len(al.Edges)-1-suf, len(lin.Edges)-1-suf) {
				suf++
			}
			region := al.Edges[pre : len(al.Edges)-suf]
			if len(region) == 0 {
				continue
			}
			from, to := pre, len(lin.Edges)-suf
			prev := from
			for i, e := range region {
				next := to
				if i < len(region)-1 {
					nodes = append(nodes, lex.Node[lex.None]{Offset: al.Nodes[e.To].Offset})
					next = len(nodes) - 1
				}
				edges = append(edges, lex.Edge{From: prev, To: next, Token: e.Token})
				prev = next
			}
		}
	}
	// Number the nodes so every edge runs forward: a topological order,
	// taking the lowest offset first among the nodes ready.
	indeg := make([]int, len(nodes))
	succ := make([][]int, len(nodes))
	for _, e := range edges {
		indeg[e.To]++
		succ[e.From] = append(succ[e.From], e.To)
	}
	ready := &nodeHeap{nodes: nodes}
	for i, d := range indeg {
		if d == 0 {
			heap.Push(ready, i)
		}
	}
	var order []int
	for ready.Len() > 0 {
		n := heap.Pop(ready).(int)
		order = append(order, n)
		for _, m := range succ[n] {
			if indeg[m]--; indeg[m] == 0 {
				heap.Push(ready, m)
			}
		}
	}
	if len(order) != len(nodes) {
		panic(fmt.Sprintf("%s: the branched lattice has a cycle", f.Name))
	}
	renum := make([]int, len(nodes))
	br = &lex.Lattice[lex.None]{Nodes: make([]lex.Node[lex.None], len(nodes))}
	for i, o := range order {
		renum[o] = i
		br.Nodes[i] = nodes[o]
	}
	for _, e := range edges {
		br.Edges = append(br.Edges, lex.Edge{From: renum[e.From], To: renum[e.To], Token: e.Token})
	}
	return lin, br
}

// sameEdge reports whether a's edge i and b's edge j span the same bytes as
// the same terminal set.
func sameEdge(a, b *lex.Lattice[lex.None], i, j int) bool {
	ea, eb := a.Edges[i], b.Edges[j]
	return ea.Token.TerminalSet == eb.Token.TerminalSet && a.Nodes[ea.From].Offset == b.Nodes[eb.From].Offset &&
		a.Nodes[ea.To].Offset == b.Nodes[eb.To].Offset
}

// PerlReading is the reading toke.c gives p's word, from what perl reported
// at the start of its statement: whether a sub of that name exists, its
// prototype ("-" for none, else "P" and the prototype) and whether the
// indirect feature is on. constructs.txt holds each rule against perl 5.42.0.
func PerlReading(p BranchPoint, declared bool, proto string, indirect bool) lexer.Reading {
	_, brace := p.Path(lexer.ReadBlock)
	if declared {
		switch body := strings.TrimLeft(strings.TrimPrefix(proto, "P"), ";"); {
		case proto == "P":
			return lexer.ReadOperator
		case strings.HasPrefix(proto, "P") && strings.HasPrefix(body, "&") && brace:
			return lexer.ReadBlock
		}
		return lexer.ReadList
	}
	switch {
	case p.Construct == "handle slot", p.Construct == "foo (":
		return lexer.ReadList
	case brace && indirect:
		return lexer.ReadBlock
	case indirect && p.Construct == "foo $x":
		return lexer.ReadList
	case indirect && p.Construct == "foo Bar" && !lexer.IsKeyword(p.After):
		// toke.c's intuit_method reads a word after the word as an indirect
		// object's class unless it is a keyword.
		return lexer.ReadList
	}
	return lexer.ReadOperator
}

func identStart(b byte) bool { return b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

// LinearAs reports whether the plain lex already segments p as perl's
// reading r does: "yes" or "no".
func LinearAs(f BranchFile, p BranchPoint, r lexer.Reading) string {
	b, ok := p.Path(r)
	if ok && sameSignificant(p.Seg(f.Plain, b), f.Plain[p.Index:p.Far]) {
		return "yes"
	}
	return "no"
}

// PointHeader names PointColumns' columns.
var PointHeader = []string{"file", "byte", "word", "construct", "stmt", "span", "rejoin", "nested", "operator", "term", "block", "linear"}

// PointColumns is p's line in a points file, as far as the lexer settles it:
// where it is, its branches, and the first tokens after the word on each
// reading and on the plain lex.
func PointColumns(f BranchFile, p BranchPoint) []string {
	rejoin := fmt.Sprint(p.End)
	if p.Unrejoined() {
		rejoin = "eof"
	}
	nested := "0"
	if p.Nested {
		nested = "1"
	}
	cols := []string{f.Name, fmt.Sprint(p.Byte), p.Word, p.Construct, fmt.Sprint(p.Stmt), fmt.Sprint(p.Span), rejoin, nested}
	for _, r := range BranchReadings {
		b, ok := p.Path(r)
		if !ok {
			cols = append(cols, "-")
			continue
		}
		cols = append(cols, render(f.Source, p.Seg(f.Plain, b)))
	}
	return append(cols, render(f.Source, f.Plain[p.Index:p.Far]))
}

// render is the first significant tokens after the word, each its kind and
// text, then + where it opens or closes a block and > where a term follows it.
func render(src []byte, ts []lexer.Token) string {
	ts = sig(ts)
	if len(ts) > 0 {
		ts = ts[1:]
	}
	var out []string
	for i, t := range ts {
		if i == 5 {
			out = append(out, "...")
			break
		}
		tx := string(src[t.Start:t.End])
		if len(tx) > 16 {
			tx = tx[:16] + "..."
		}
		s := fmt.Sprintf("%s%q", t.Kind, tx)
		if t.OpensBlock {
			s += "+"
		}
		if t.TermFollows {
			s += ">"
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return "(end)"
	}
	return strings.Join(out, " ")
}

// CensusLines are census.txt's lexer lines for one corpus.
func CensusLines(corpus string, files []BranchFile) []string {
	var tokens, cands, points, forked, opWords, nested, inReading, unrejoined, rejoined, verified int
	var spans []int
	constructs := map[string]int{}
	for _, f := range files {
		tokens += f.Tokens
		cands += f.Candidates
		opWords += f.OperatorWords
		inReading += f.InReading
		points += len(f.Points)
		if len(f.Points) > 0 {
			forked++
		}
		for _, p := range f.Points {
			constructs[p.Construct]++
			spans = append(spans, p.Span)
			if p.Nested {
				nested++
			}
			if p.Unrejoined() {
				unrejoined++
			}
			for _, b := range p.Paths {
				if b.Rejoined {
					rejoined++
					if b.Verified {
						verified++
					}
				}
			}
		}
	}
	lines := []string{
		fmt.Sprintf("corpus %s files %d tokens %d candidates %d points %d forked-files %d operator-words %d",
			corpus, len(files), tokens, cands, points, forked, opWords),
		fmt.Sprintf("rate %s %.3f", corpus, 1000*float64(points)/float64(max(1, tokens))),
	}
	var names []string
	for c := range constructs {
		names = append(names, c)
	}
	sort.Strings(names)
	for _, c := range names {
		lines = append(lines, fmt.Sprintf("construct %s %d %s", corpus, constructs[c], c))
	}
	return append(lines,
		fmt.Sprintf("span %s median %d p90 %d p99 %d max %d", corpus, pct(spans, .5), pct(spans, .9), pct(spans, .99), pct(spans, 1)),
		fmt.Sprintf("nesting %s nested %d", corpus, nested),
		fmt.Sprintf("in-reading %s %d", corpus, inReading),
		fmt.Sprintf("unrejoined %s %d", corpus, unrejoined),
		fmt.Sprintf("rejoin-verified %s %d of %d", corpus, verified, rejoined))
}

// AggregateRate is census.txt's aggregate-rate line: points per thousand
// significant tokens over every corpus.
func AggregateRate(files []BranchFile) string {
	tokens, points := 0, 0
	for _, f := range files {
		tokens += f.Tokens
		points += len(f.Points)
	}
	return fmt.Sprintf("aggregate-rate %.3f", 1000*float64(points)/float64(max(1, tokens)))
}

// pct is the p-th quantile of xs, 0 for none.
func pct(xs []int, p float64) int {
	if len(xs) == 0 {
		return 0
	}
	s := slices.Clone(xs)
	sort.Ints(s)
	return s[min(len(s)-1, int(p*float64(len(s))))]
}

// nodeHeap orders node indexes by offset, then index.
type nodeHeap struct {
	nodes []lex.Node[lex.None]
	ids   []int
}

func (h *nodeHeap) Len() int { return len(h.ids) }
func (h *nodeHeap) Less(i, j int) bool {
	a, b := h.ids[i], h.ids[j]
	return h.nodes[a].Offset < h.nodes[b].Offset || h.nodes[a].Offset == h.nodes[b].Offset && a < b
}
func (h *nodeHeap) Swap(i, j int) { h.ids[i], h.ids[j] = h.ids[j], h.ids[i] }
func (h *nodeHeap) Push(x any)    { h.ids = append(h.ids, x.(int)) }
func (h *nodeHeap) Pop() any {
	x := h.ids[len(h.ids)-1]
	h.ids = h.ids[:len(h.ids)-1]
	return x
}
