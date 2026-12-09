// ABOUTME: The chart grammar's generator entry point: reads CORE.tpm with the committed derivation, writes the tables and their embedded form.
// ABOUTME: Run by `make chart-tables` from the repository root; a CORE.tpm unread, unsettled or refused writes nothing.

// Command gen writes the chart parser's tables and, beside them, the committed derivation (M1a amendment §2.2) and
// what start-up loads in their place (M1a §4.3; grammar/embed.go). It
// reads CORE.tpm with the committed derivation, derives, and requires that reading CORE.tpm with what it derived
// yields the same facts. A CORE.tpm the committed derivation cannot read, one that has not settled, and an
// inconsistent grammar are refused: the offences go to stderr, nothing is written and it exits 1.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/prectab"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/chart/tpm"
)

func main() {
	core, err := os.ReadFile(filepath.Join("internal", "parse", "declarations", "CORE.tpm"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "chart-tables: %v\n", err)
		os.Exit(1)
	}
	os.Exit(generate(core, filepath.Join("internal", "chart", "grammar", "testdata", "tables"), os.Stderr))
}

// generate derives from core, CORE.tpm's text, read with the committed derivation, writes the tables and the
// derivation into dir, and returns the exit code.
func generate(core []byte, dir string, stderr io.Writer) int {
	g, ref, d, err := derive(core)
	if err != nil {
		fmt.Fprintf(stderr, "chart-tables: %v\n", err)
		return 1
	}
	embedded, err := tpm.EmbeddedFiles(d)
	if err != nil {
		fmt.Fprintf(stderr, "chart-tables: %v\n", err)
		return 1
	}
	return run(g, ref, dir, stderr, append(embedded, grammar.TableFile{Name: grammar.DerivationFile, Data: d.Text()})...)
}

func derive(core []byte) (*grammar.Grammar, []grammar.Entry, *grammar.Derivation, error) {
	committed, err := grammar.CommittedDerivation()
	if err != nil {
		return nil, nil, nil, err
	}
	d, err := tpm.FixedPoint(core, committed, tpm.COREGenerator)
	if err != nil {
		return nil, nil, nil, err
	}
	g, ref, err := d.Grammar()
	return g, ref, d, err
}

// run generates g's tables into dir, with what start-up embeds of them and extra beside them, and returns the exit
// code.
func run(g *grammar.Grammar, ref []grammar.Entry, dir string, stderr io.Writer, extra ...grammar.TableFile) int {
	t, err := grammar.Generate(g, ref)
	var embedded []grammar.TableFile
	if err == nil {
		embedded, err = embed(g, t)
	}
	if err == nil {
		err = grammar.WriteTables(dir, slices.Concat(t.Files(), embedded, extra))
	}
	if err != nil {
		fmt.Fprintf(stderr, "chart-tables: %v\n", err)
		return 1
	}
	return 0
}

// embed is t, generated from g, as start-up loads it (M1a §4.3): the tables, and what recognize.New derives from them,
// judged with g's precedence, which is what prectab.ParsePrecedence reads from the committed derivation once this
// run's is committed.
func embed(g *grammar.Grammar, t *grammar.Tables) ([]grammar.TableFile, error) {
	tables, err := grammar.EncodeTables(t)
	if err != nil {
		return nil, err
	}
	rulePrec := make([]string, len(g.G1))
	for r, rule := range g.G1 {
		rulePrec[r] = rule.Prec
	}
	p, err := prectab.NewPrecedence(t, g.Levels, rulePrec, g.Refused)
	if err != nil {
		return nil, err
	}
	r, err := recognize.NewJudged(t, p, recognize.Options{})
	if err != nil {
		return nil, err
	}
	judged, err := recognize.EncodeJudged(r)
	if err != nil {
		return nil, err
	}
	return []grammar.TableFile{{Name: grammar.EmbeddedTablesFile, Data: tables}, {Name: grammar.EmbeddedJudgedFile, Data: judged}}, nil
}
