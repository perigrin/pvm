// ABOUTME: The tables embedded at build (M1a §4.3): what Generate builds, written by make chart-tables and loaded at start-up.
// ABOUTME: Each file is deflated gob under a SHA-256 seal, so a truncated or corrupt one fails its load and nothing is built in its place.

package grammar

import (
	"bytes"
	"cmp"
	"compress/flate"
	"crypto/sha256"
	"embed"
	"encoding/gob"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync/atomic"
)

// The embedded files, beside the tables in testdata/tables, where make chart-tables writes them: perly's tables and
// what recognize.New derives from them, and the same two for the .tpm grammar (M1a amendment §2.3).
const (
	EmbeddedTablesFile    = "tables.gob"
	EmbeddedJudgedFile    = "judged.gob"
	EmbeddedTPMTablesFile = "tpm-tables.gob"
	EmbeddedTPMJudgedFile = "tpm-judged.gob"
	// EmbeddedTPMFactsFile is the shipped .tpm files' facts (tpm.ShippedFacts).
	EmbeddedTPMFactsFile = "tpm-facts.gob"
)

//go:embed testdata/tables/*.gob
var embeddedFS embed.FS

// Embedded is the embedded file name's bytes, as make chart-tables wrote it.
func Embedded(name string) ([]byte, error) {
	data, err := embeddedFS.ReadFile("testdata/tables/" + name)
	if err != nil {
		return nil, fmt.Errorf("the embedded %s cannot be read (run make chart-tables): %w", name, err)
	}
	return data, nil
}

// Seal is v as an embedded file holds it: v's gob encoding, deflated, after the SHA-256 of what follows it.
func Seal(v any) ([]byte, error) {
	var b bytes.Buffer
	b.Write(make([]byte, sha256.Size))
	z, err := flate.NewWriter(&b, flate.BestCompression)
	if err != nil {
		return nil, err
	}
	if err := gob.NewEncoder(z).Encode(v); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	data := b.Bytes()
	sum := sha256.Sum256(data[sha256.Size:])
	copy(data, sum[:])
	return data, nil
}

// Unseal decodes the embedded file name's data, Seal's, into v. Data shorter than its seal, or whose seal does not
// match it, is truncated or corrupt, and so is data that does not inflate and decode: each is an error naming the file.
func Unseal(name string, data []byte, v any) error {
	corrupt := func(why string) error {
		return fmt.Errorf("the embedded %s is truncated or corrupt (run make chart-tables): %s", name, why)
	}
	if len(data) < sha256.Size {
		return corrupt(fmt.Sprintf("%d bytes, fewer than its seal", len(data)))
	}
	if sum := sha256.Sum256(data[sha256.Size:]); !bytes.Equal(sum[:], data[:sha256.Size]) {
		return corrupt("its seal does not match its content")
	}
	if err := gob.NewDecoder(flate.NewReader(bytes.NewReader(data[sha256.Size:]))).Decode(v); err != nil {
		return corrupt(err.Error())
	}
	return nil
}

// embeddedTables is Tables as embedded: every exported field but Tokens, which is tokensData.
type embeddedTables struct {
	Tables *Tables
	Tokens tokensData
}

// tokensData is a TokenTable as embedded: what index does not rebuild, its sets being the tables' TerminalSets.
type tokensData struct {
	Texts  []string
	Nbs    []Neighbour
	Done   []Neighbour // sorted as nbs are, so the encoding is the same every time
	Strong []string    // sorted
	Name   []bool
	Top    uint16
	Nodes  []nodeData
}

// nodeData is a laid-out node as embedded: its kids are its default but at the values At, whose refs are To, so the
// nine tenths of kids that are their node's default are not written out. Its kids' offset is the sum of its
// predecessors' counts, as flatten lays them out.
type nodeData struct {
	N, Def uint16
	Part   uint8
	At, To []uint16
}

// EncodeTables is t as the embedded file holds it, t's token table included.
func EncodeTables(t *Tables) ([]byte, error) {
	if t.Tokens == nil {
		return nil, errors.New("the tables have no token table to embed")
	}
	tt := t.Tokens
	c := *t
	c.Tokens = nil
	d := tokensData{Texts: tt.texts, Nbs: tt.nbs, Name: tt.name, Top: tt.top}
	d.Done = slices.SortedFunc(maps.Keys(tt.done), func(a, b Neighbour) int { return cmp.Compare(fmt.Sprintf("%+v", a), fmt.Sprintf("%+v", b)) })
	d.Strong = slices.Sorted(maps.Keys(tt.strong))
	for i, n := range tt.nodes {
		if i > 0 && n.off != tt.nodes[i-1].off+uint32(tt.nodes[i-1].n) {
			return nil, fmt.Errorf("token table node %d's kids are not laid out after its predecessor's", i)
		}
		nd := nodeData{N: n.n, Def: n.def, Part: n.part}
		for v, k := range tt.kids[n.off : n.off+uint32(n.n)] {
			if k != n.def {
				nd.At, nd.To = append(nd.At, uint16(v)), append(nd.To, k)
			}
		}
		d.Nodes = append(d.Nodes, nd)
	}
	return Seal(embeddedTables{&c, d})
}

// DecodeTables is the tables the embedded file name holds, data, with its token table: nothing is built from the
// grammar. A truncated or corrupt file is an error, and nothing is generated in its place.
func DecodeTables(name string, data []byte) (*Tables, error) {
	var e embeddedTables
	if err := Unseal(name, data, &e); err != nil {
		return nil, err
	}
	t, d := e.Tables, e.Tokens
	if t == nil || len(t.TerminalSets) == 0 {
		return nil, fmt.Errorf("the embedded %s holds no terminal sets (run make chart-tables)", name)
	}
	tt := &TokenTable{Sets: t.TerminalSets, texts: d.Texts, nbs: d.Nbs, name: d.Name, top: d.Top, done: map[Neighbour]bool{}, strong: map[string]bool{}}
	tt.index()
	for _, n := range d.Done {
		tt.done[n] = true
	}
	for _, w := range d.Strong {
		tt.strong[w] = true
	}
	for _, n := range d.Nodes {
		if len(n.At) != len(n.To) {
			return nil, fmt.Errorf("the embedded %s has a token table node of %d values and %d refs (run make chart-tables)", name, len(n.At), len(n.To))
		}
		off := uint32(len(tt.kids))
		tt.nodes = append(tt.nodes, flatNode{off, n.N, n.Def, n.Part})
		tt.kids = append(tt.kids, slices.Repeat([]uint16{n.Def}, int(n.N))...)
		for i, v := range n.At {
			if v >= n.N {
				return nil, fmt.Errorf("the embedded %s has a token table node value out of range (run make chart-tables)", name)
			}
			tt.kids[off+uint32(v)] = n.To[i]
		}
	}
	t.Tokens = tt
	return t, nil
}

// generateCalls and buildTablesCalls count Generate's and BuildTables's calls: the test hooks that show start-up
// loads the embedded tables and builds none.
var generateCalls, buildTablesCalls atomic.Int64

// GenerateCalls is how many times Generate has been called in this process.
func GenerateCalls() int64 { return generateCalls.Load() }

// BuildTablesCalls is how many times BuildTables has been called in this process, Generate's calls included.
func BuildTablesCalls() int64 { return buildTablesCalls.Load() }
