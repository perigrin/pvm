// ABOUTME: The committed derivation: perly's classes, levels, rule precedences and refused rules, keyed by name.
// ABOUTME: make chart-tables writes it beside the LR(0) tables; its loader fails loudly and never falls back to the generator.

package grammar

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"

	"tamarou.com/pvm/internal/lexer"
)

// DerivationFile is the committed derivation's name in the tables' directory (M1a amendment §2.2, row 2). The .json
// extension keeps it out of the LR(0) tables' .txt files, which WriteTables owns and TablesDrift compares.
const DerivationFile = "derivation.json"

// derivationPath is the committed derivation's path in the package, where make chart-tables writes it.
const derivationPath = "testdata/tables/" + DerivationFile

//go:embed testdata/tables/derivation.json
var committedFS embed.FS

// Derivation is perly's grammar beyond its rules, as the generator derives it and the committed derivation holds it,
// one build behind: the token classes, before finishClasses derives the rest from them; the precedence levels,
// loosest first; each rule's %prec, by the rule's text and citation; and the rules the ledger marks
// refused-by-precedence. Each is keyed by name, never by symbol id: ids shift when a rule is added, and the .tpm
// grammar adds rules (R16).
type Derivation struct {
	Classes  []ClassDecl
	Levels   []Level
	RulePrec []RulePrec
	Refused  []Rule
}

// RulePrec is one rule's %prec token, the rule named by its text and the perly.y line it cites,
// `lhs ::= rhs # perly.y:N`.
type RulePrec struct {
	Rule, Prec string
}

// ruleKey is a rule's name in the derivation: its text and its citation's perly.y line, without the citation's fitting
// note or the %prec. Two of perly.go's rules share a text and differ in their alternative and %prec (perly.y:1650 and
// :1659, `term ::= term ARROW CAST_STAR`), so the text alone names neither.
func ruleKey(r Rule) string {
	k := ruleText(r, "::=")
	if cite, _, _ := strings.Cut(r.Cite, ","); cite != "" {
		k += " # " + cite
	}
	return k
}

// RuleKeys is the name of each rule of BuildTables(g)'s tables, by rule id: ruleKey's, so two rules of one text are told
// apart by their perly.y lines. A sequence rule's two expansions are named as the rules they are, with its citation.
func RuleKeys(g *Grammar) []string {
	var out []string
	for _, r := range g.G1 {
		if r.Seq == NotSeq {
			out = append(out, ruleKey(r))
			continue
		}
		first := Rule{LHS: r.LHS, Cite: r.Cite} // X ::= Y* is X ::= (empty) | X Y
		if r.Seq == Plus {                      // X ::= Y+ is X ::= Y | X Y
			first.RHS = r.RHS
		}
		again := Rule{LHS: r.LHS, RHS: []Symbol{{Kind: Name, Text: r.LHS}, r.RHS[0]}, Cite: r.Cite}
		out = append(out, ruleKey(first), ruleKey(again))
	}
	return out
}

// derivationOf is the derivation of rules with classes, levels and refused: the classes in one order, whatever order
// they were declared in, which compiles to the same token table, and each level without its citation, which no
// precedence reads. Two rules of one name are refused if their %prec differs.
func derivationOf(rules []Rule, classes []ClassDecl, levels []Level, refused []Rule) (*Derivation, error) {
	classes = slices.Clone(classes)
	slices.SortStableFunc(classes, func(a, b ClassDecl) int {
		return bytes.Compare(compactJSON(reflect.ValueOf(a)), compactJSON(reflect.ValueOf(b)))
	})
	d := &Derivation{Classes: classes, Refused: refused}
	for i, l := range levels {
		d.Levels = append(d.Levels, Level{N: i + 1, Assoc: l.Assoc, Tokens: l.Tokens})
	}
	prec := map[string]string{}
	for _, r := range rules {
		k := ruleKey(r)
		if p, ok := prec[k]; ok {
			if p != r.Prec {
				return nil, fmt.Errorf("two rules are %s, with %%prec %q and %q: the derivation names a rule by its text and citation", k, p, r.Prec)
			}
			continue
		}
		prec[k] = r.Prec
		if r.Prec != "" {
			d.RulePrec = append(d.RulePrec, RulePrec{k, r.Prec})
		}
	}
	return d, nil
}

// Grammar is perly.go's rules with d's classes, finished (finishClasses), levels, rule precedences and refused
// rules, and the reference list. A %prec perly.go's rules carry is replaced by d's, so a rule's precedence is the
// derivation's; one d names for no rule refuses the grammar, as a stale derivation.
func (d *Derivation) Grammar() (*Grammar, []Entry, error) {
	g, ref, err := perlyGrammar(finishClasses(d.Classes), d.Levels, d.Refused)
	if err != nil {
		return nil, nil, err
	}
	prec := map[string]string{}
	for _, rp := range d.RulePrec {
		prec[rp.Rule] = rp.Prec
	}
	used := map[string]bool{}
	for i := range g.G1 {
		k := ruleKey(g.G1[i])
		g.G1[i].Prec, used[k] = prec[k], true
	}
	for _, rp := range d.RulePrec {
		if !used[rp.Rule] {
			return nil, nil, fmt.Errorf("the derivation gives %s %%prec %s, and no rule of perly.go is that rule", rp.Rule, rp.Prec)
		}
	}
	return g, ref, nil
}

// Text is d as the committed file holds it: a JSON object of four arrays, one element per line, so a change is a
// line. A class is written with its zero-valued fields left out, which reads back as the same class.
func (d *Derivation) Text() []byte {
	var b bytes.Buffer
	section := func(name string, n int, item func(int) []byte, last bool) {
		fmt.Fprintf(&b, "%q: [\n", name)
		for i := range n {
			b.Write(item(i))
			if i < n-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString("]")
		if !last {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	marshal := func(v any) []byte {
		j, err := json.Marshal(v)
		if err != nil {
			panic(err) // the derivation's types are plain data
		}
		return j
	}
	b.WriteString("{\n")
	section("classes", len(d.Classes), func(i int) []byte { return compactJSON(reflect.ValueOf(d.Classes[i])) }, false)
	section("levels", len(d.Levels), func(i int) []byte { return marshal(levelJSON{d.Levels[i].Assoc, d.Levels[i].Tokens}) }, false)
	section("rulePrec", len(d.RulePrec), func(i int) []byte { return marshal(d.RulePrec[i]) }, false)
	section("refused", len(d.Refused), func(i int) []byte {
		return marshal(rhsLine(d.Refused[i]))
	}, true)
	b.WriteString("}\n")
	return b.Bytes()
}

// rhsLine is a refused rule as ParseRules reads it back: `lhs: rhs # cite`.
func rhsLine(r Rule) string { return r.LHS + ": " + rhsText(r) + " # " + r.Cite }

// levelJSON is a level as the derivation holds it: its number is its place, and its citation is no fact the
// precedence reads.
type levelJSON struct {
	Assoc  string
	Tokens []string
}

// compactJSON is v as JSON with every zero-valued struct field left out: an absent field decodes to its zero value,
// so the result decodes to a value equal to v, a nil pointer as nil and a pointer to false as that pointer.
func compactJSON(v reflect.Value) []byte {
	switch v.Kind() {
	case reflect.Pointer:
		return compactJSON(v.Elem())
	case reflect.Struct:
		var parts []string
		for i := range v.NumField() {
			if f := v.Field(i); !f.IsZero() {
				parts = append(parts, fmt.Sprintf("%q:%s", v.Type().Field(i).Name, compactJSON(f)))
			}
		}
		return []byte("{" + strings.Join(parts, ",") + "}")
	case reflect.Slice:
		parts := make([]string, v.Len())
		for i := range v.Len() {
			parts[i] = string(compactJSON(v.Index(i)))
		}
		return []byte("[" + strings.Join(parts, ",") + "]")
	}
	j, err := json.Marshal(v.Interface())
	if err != nil {
		panic(err)
	}
	return j
}

// derivationJSON is the committed file's shape, every field required.
type derivationJSON struct {
	Classes  []ClassDecl `json:"classes"`
	Levels   []levelJSON `json:"levels"`
	RulePrec []RulePrec  `json:"rulePrec"`
	Refused  []string    `json:"refused"`
}

// LoadDerivation reads the derivation name in fsys. A missing, empty, truncated or corrupt one is an error naming
// it, and nothing else is tried: a lost derivation comes back from git history, never from the generator (M1a
// amendment §2.2, "Recovery").
func LoadDerivation(fsys fs.FS, name string) (*Derivation, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("the committed derivation %s cannot be read (restore it from git history): %w", name, err)
	}
	d, err := parseDerivation(data)
	if err != nil {
		return nil, fmt.Errorf("the committed derivation %s is truncated or corrupt (restore it from git history): %w", name, err)
	}
	return d, nil
}

func parseDerivation(data []byte) (*Derivation, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("it is empty")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var j derivationJSON
	if err := dec.Decode(&j); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, errors.New("it holds more than one JSON value")
	}
	if len(j.Classes) == 0 || len(j.Levels) == 0 || len(j.RulePrec) == 0 || len(j.Refused) == 0 {
		return nil, errors.New("a section is missing or empty: classes, levels, rulePrec and refused each hold entries")
	}
	d := &Derivation{Classes: j.Classes, RulePrec: j.RulePrec}
	for i, c := range j.Classes {
		if c.Terminal == "" || c.Key.Terminals != nil {
			return nil, fmt.Errorf("class %d names no terminal, or names terminal ids, which shift when a rule is added", i+1)
		}
	}
	for i, l := range j.Levels {
		if !slices.Contains([]string{"left", "right", "nonassoc"}, l.Assoc) || len(l.Tokens) == 0 {
			return nil, fmt.Errorf("level %d is not an associativity and its tokens: %+v", i+1, l)
		}
		d.Levels = append(d.Levels, Level{N: i + 1, Assoc: l.Assoc, Tokens: l.Tokens})
	}
	for _, rp := range j.RulePrec {
		if rp.Rule == "" || rp.Prec == "" {
			return nil, fmt.Errorf("a rule precedence names no rule or no token: %+v", rp)
		}
	}
	for _, line := range j.Refused {
		rs, err := ParseRules(line)
		if err != nil || len(rs) != 1 {
			return nil, fmt.Errorf("refused rule %q is not one `lhs: rhs # perly.y:N`: %v", line, err)
		}
		d.Refused = append(d.Refused, rs[0])
	}
	return d, nil
}

// CommittedDerivation is the derivation committed beside the tables, as embedded at build.
func CommittedDerivation() (*Derivation, error) {
	return LoadDerivation(committedFS, derivationPath)
}

// perlyDerivation is the derivation of perly.go's rules and the ledger's refused rules with classes and levels.
func perlyDerivation(classes []ClassDecl, levels []Level) (*Derivation, error) {
	rules, err := ParseRules(perlyRules)
	if err != nil {
		return nil, err
	}
	refused, err := ledgerRefused()
	if err != nil {
		return nil, err
	}
	return derivationOf(rules, classes, levels, refused)
}

// generatorCalls counts DeriveFromCORE's calls: the test hook that shows reading a .tpm file never derives from CORE.tpm.
var generatorCalls atomic.Int64

// GeneratorCalls is how many times DeriveFromCORE has been called in this process.
func GeneratorCalls() int64 { return generatorCalls.Load() }

// DeriveFromCORE is the derivation whose classes and levels are derived from CORE.tpm's levels and subs (DeriveCORE,
// deriveBuiltins), beside perly.go's own classes, which name no builtin or operator CORE.tpm declares.
func DeriveFromCORE(levels []CORELevel, builtins []COREBuiltin) (*Derivation, error) {
	generatorCalls.Add(1)
	ops, prec, err := DeriveCORE(levels)
	if err != nil {
		return nil, err
	}
	derived, err := DeriveOperators(levels)
	if err != nil {
		return nil, err
	}
	others := slices.Concat(perlyClasses, ops)
	classes, err := deriveBuiltins(builtins, derived, others, boundTerminals)
	if err != nil {
		return nil, err
	}
	classes = slices.Concat(others, classes)
	for _, b := range builtins {
		for i, c := range classes {
			if k := c.Key; b.Strong && k.Kind != nil && *k.Kind == lexer.Word && k.Text != nil && *k.Text == b.Name {
				classes[i].Key.Strong = true // goto's class too, which is perly.go's own
			}
		}
	}
	return perlyDerivation(classes, prec)
}
