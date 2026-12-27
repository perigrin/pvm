// ABOUTME: G7's binary: loads the chart's embedded data, loads one module's imports, parses it, prints its stage split.
// ABOUTME: Run by offline/g7.sh, which times it from exec; usage: g7 ROOT... MODULE.pm (the roots are searched in order).

// Command g7 is the chart's share of G7 (M1a design §2): from process start, the embedded tables, the `.tpm`
// grammar, the module's imports loaded uncached and transitively, and the module's first parse result. It prints one
// `stage` line per stage, one `tpm` line per `.tpm` file the closure reads, and `branching=on` or `branching=off`, read
// from the forest.Options it parses the module under.
package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/declarations"
)

func ms(d time.Duration) string { return fmt.Sprintf("%.2f", float64(d.Microseconds())/1000) }

func fail(err error) {
	fmt.Fprintf(os.Stderr, "g7: %v\n", err)
	os.Exit(2)
}

func main() {
	if len(os.Args) < 3 {
		fail(fmt.Errorf("usage: g7 ROOT... MODULE.pm"))
	}
	if err := run(os.Stdout, forest.Options{}, os.Args[1:len(os.Args)-1], os.Args[len(os.Args)-1]); err != nil {
		fail(err)
	}
}

// run is g7 on module, its imports searched for under roots in order, parsed under opt, its lines written to w.
func run(w io.Writer, opt forest.Options, roots []string, module string) error {
	src, err := os.ReadFile(module)
	if err != nil {
		return err
	}
	t0 := time.Now()
	tab, err := recognize.Embedded()
	if err != nil {
		return err
	}
	t1 := time.Now()
	// The `.tpm` grammar loads on first use; an empty file forces it so the stage is its own.
	if _, err := tpm.ReadFacts(nil); err != nil {
		if _, ok := err.(*tpm.Refusal); !ok {
			return err
		}
	}
	t2 := time.Now()
	b := load.Build(src)
	if b.Forest == nil {
		return fmt.Errorf("the chart refuses %s: %s", module, b.Refusal.Reason)
	}
	t3 := time.Now()
	res := b.Load(roots...)
	t4 := time.Now()
	if f, ref := forest.ParseWithOptions(tab, recognize.New(tab, recognize.Options{}), src, res.Scope(), opt); f == nil {
		return fmt.Errorf("the chart refuses %s under its imports: %s (loader gaps %+v)", module, ref.Reason, ref.Gaps)
	}
	t5 := time.Now()

	// Per-file `.tpm` recognition, re-read after the import load, which already recognized each file and left the shared
	// recognizer's cache warm with its transitions: a lower bound on what the load paid, and inside the import load above.
	var tpmTotal time.Duration
	var lines []string
	for _, m := range res.Loaded {
		s, ok := declarations.DeclarationFile(m)
		if !ok {
			continue
		}
		s0 := time.Now()
		_, _ = tpm.ReadFacts(s)
		d := time.Since(s0)
		tpmTotal += d
		lines = append(lines, fmt.Sprintf("tpm file %s %s ms (re-read, cache warm: a lower bound)", m, ms(d)))
	}
	fmt.Fprintf(w, "stage embedded tables %s ms\n", ms(t1.Sub(t0)))
	fmt.Fprintf(w, "stage tpm grammar load %s ms\n", ms(t2.Sub(t1)))
	fmt.Fprintf(w, "stage first recognition %s ms\n", ms(t3.Sub(t2)))
	fmt.Fprintf(w, "stage import load %s ms (modules read %d, includes the tpm recognition below)\n", ms(t4.Sub(t3)), len(res.Loaded))
	fmt.Fprintf(w, "stage parse under imports %s ms\n", ms(t5.Sub(t4)))
	fmt.Fprintf(w, "stage tpm files %d total %s ms (re-read, cache warm: a lower bound)\n", len(lines), ms(tpmTotal))
	for _, l := range lines {
		fmt.Fprintln(w, l)
	}
	branching := "on"
	if opt.Linear {
		branching = "off"
	}
	fmt.Fprintf(w, "branching=%s\n", branching)
	return nil
}
