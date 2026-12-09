// ABOUTME: What recognize.New derives from the tables, embedded at build (M1a §4.3): the grammar-only tables and the judgement.
// ABOUTME: Embedded is the chart's entry point: it loads perly's tables and their derivation and computes nothing from the grammar.

package recognize

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/prectab"
)

// buildGrammarCalls and judgementCalls count buildGrammar's and newJudgement's calls: the test hooks that show
// start-up loads what New derives rather than deriving it.
var buildGrammarCalls, judgementCalls atomic.Int64

// BuildGrammarCalls is how many times buildGrammar has been called in this process.
func BuildGrammarCalls() int64 { return buildGrammarCalls.Load() }

// JudgementCalls is how many times newJudgement, the judgement NewJudged derives, has been called in this process.
func JudgementCalls() int64 { return judgementCalls.Load() }

// judgedData is a judged recognizer's derivation as embedded: its grammar-only tables (grammarTables, with the
// classes of the tables' terminal sets), its judgement, and the precedence that judges, less the tables it is over.
type judgedData struct {
	LHS              [][]int
	Follow           [][]uint64
	EOF, Semi, Brace int
	Leo              [][3]int // (state, symbol, LHS), sorted, so the encoding is the same every time
	LeoSym           []bool
	EOFBits          []uint64
	Bits             [][]uint64
	Closes           []bool
	Rule             [][]int32
	Need, Parent     []int32
	NNeed, Start     int
	Ctx              []int
	Completed        []bool
	Prec             *prectab.Precedence // its Tab and States left out: the tables are loaded beside it, and States is below
	States           []stateData
}

// stateData is a prectab.State with its goto map as sorted pairs.
type stateData struct {
	Shift, Reduce []int32
	LA            [][]int32
	Next          [][2]int32
}

// EncodeJudged is r's derivation as the embedded file holds it: what NewJudged derived over r's tables, which
// DecodeJudged loads beside them. r must judge precedence.
func EncodeJudged(r *Recognizer) ([]byte, error) {
	if r.judge == nil || r.err != nil {
		return nil, fmt.Errorf("the recognizer judges no precedence to embed: %v", r.err)
	}
	g, j := r.g, r.judge
	cls := g.cls.Load()
	d := judgedData{LHS: g.lhs, EOF: g.eof, Semi: g.semi, Brace: g.brace, LeoSym: g.leoSym, EOFBits: g.eofBits,
		Closes: cls.closes, Rule: j.rule, Need: j.need, Parent: j.parent, NNeed: j.nneed, Start: j.start, Ctx: j.ctx,
		Completed: j.completed}
	for _, b := range g.follow {
		d.Follow = append(d.Follow, b)
	}
	for _, b := range cls.bits {
		d.Bits = append(d.Bits, b)
	}
	for k, lhs := range g.leo {
		d.Leo = append(d.Leo, [3]int{k[0], k[1], lhs})
	}
	slices.SortFunc(d.Leo, func(a, b [3]int) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) })
	p := *j.p
	p.Tab, p.States = nil, nil
	d.Prec = &p
	for _, st := range j.p.States {
		sd := stateData{Shift: st.Shift, Reduce: st.Reduce, LA: st.LA}
		for k, v := range st.Next {
			sd.Next = append(sd.Next, [2]int32{k, v})
		}
		slices.SortFunc(sd.Next, func(a, b [2]int32) int { return cmp.Compare(a[0], b[0]) })
		d.States = append(d.States, sd)
	}
	return grammar.Seal(d)
}

// explicit is a judgement loaded beside a tables value, which NewJudged reads for its precedence rather than
// deriving it (grammar.Derived); nil for tables nothing was loaded beside.
type explicit struct{ j *judgement }

func noExplicit(*grammar.Tables) explicit { return explicit{} }

// DecodeJudged loads the derivation the embedded file name holds, data, EncodeJudged's, beside tab, which must be
// the tables it was encoded over, and returns its precedence: NewJudged(tab, p) then derives nothing. A truncated or
// corrupt file is an error, and nothing is derived in its place. Call it before any recognizer is made over tab.
func DecodeJudged(tab *grammar.Tables, name string, data []byte) (*prectab.Precedence, error) {
	j, err := decodeJudged(tab, name, data)
	if err != nil {
		return nil, err
	}
	return j.p, nil
}

func decodeJudged(tab *grammar.Tables, name string, data []byte) (*judgement, error) {
	var d judgedData
	if err := grammar.Unseal(name, data, &d); err != nil {
		return nil, err
	}
	if d.Prec == nil || len(d.LHS) != len(tab.States) || len(d.Bits) != len(tab.TerminalSets) || len(d.States) == 0 {
		return nil, fmt.Errorf("the embedded %s is not over these tables: %d states and %d terminal sets for their %d and %d (run make chart-tables)",
			name, len(d.LHS), len(d.Bits), len(tab.States), len(tab.TerminalSets))
	}
	g := &grammarTables{lhs: d.LHS, eof: d.EOF, semi: d.Semi, brace: d.Brace, leo: map[[2]int]int{}, leoSym: d.LeoSym, eofBits: d.EOFBits}
	for _, b := range d.Follow {
		g.follow = append(g.follow, b)
	}
	for _, l := range d.Leo {
		g.leo[[2]int{l[0], l[1]}] = l[2]
	}
	c := &classes{terms: tab.TerminalSets[:len(d.Bits):len(d.Bits)], closes: d.Closes}
	for _, b := range d.Bits {
		c.bits = append(c.bits, b)
	}
	g.cls.Store(c)
	g.narrowed.cls.Store(&classes{})
	p := d.Prec
	p.Tab = tab
	for _, sd := range d.States {
		st := prectab.State{Shift: sd.Shift, Reduce: sd.Reduce, LA: sd.LA, Next: map[int32]int32{}}
		for _, kv := range sd.Next {
			st.Next[kv[0]] = kv[1]
		}
		p.States = append(p.States, st)
	}
	j := &judgement{p: p, rule: d.Rule, need: d.Need, parent: d.Parent, nneed: d.NNeed, ctx: d.Ctx, start: d.Start, completed: d.Completed}
	if grammar.Derived(tab, func(*grammar.Tables) *grammarTables { return g }) != g {
		return nil, errors.New("a recognizer was made over the tables before their derivation was loaded")
	}
	grammar.Derived(tab, func(*grammar.Tables) explicit { return explicit{j} })
	return j, nil
}

// loadPerly is perly's tables from the embedded files' data, with New's derived form loaded beside them: the
// judgement, and the precedence prectab.ParsePrecedence would derive.
func loadPerly(tables, judged []byte) (*grammar.Tables, error) {
	tab, err := grammar.DecodeTables(grammar.EmbeddedTablesFile, tables)
	if err != nil {
		return nil, err
	}
	j, err := decodeJudged(tab, grammar.EmbeddedJudgedFile, judged)
	if err != nil {
		return nil, err
	}
	grammar.Derived(tab, func(*grammar.Tables) derived { return derived{j: j} })
	grammar.Derived(tab, func(*grammar.Tables) prectab.Parsed { return prectab.Parsed{P: j.p} })
	return tab, nil
}

// Embedded is perly's tables as embedded at build, loaded once per process, with what New derives from them loaded
// beside them: New over them derives nothing, and neither grammar.Generate nor buildGrammar runs (M1a §4.3). It is the
// chart's entry point. A missing, truncated or corrupt embedded file is an error, and nothing is generated in its place.
func Embedded() (*grammar.Tables, error) { return embedded() }

var embedded = sync.OnceValues(loadEmbedded)

// loadEmbedded is Embedded's tables, loaded from the embedded files each call.
func loadEmbedded() (*grammar.Tables, error) {
	tables, err := grammar.Embedded(grammar.EmbeddedTablesFile)
	if err != nil {
		return nil, err
	}
	judged, err := grammar.Embedded(grammar.EmbeddedJudgedFile)
	if err != nil {
		return nil, err
	}
	return loadPerly(tables, judged)
}
