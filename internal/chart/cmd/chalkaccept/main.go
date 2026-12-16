// ABOUTME: G1's chalk acceptance count: runs the chart's loader and forest.Parse over each file named, from the working directory.
// ABOUTME: Run by offline/chalk-accept.sh from chalk's root; usage: chalkaccept [--report] [-Idir]... FILE...

// Command chalkaccept prints `chalk-accept: -I <dir>...` (the roots the loader was given), `chalk-accept: <accepted> of <total>` and, before it, one `refused FILE: reason` line
// per file the chart does not accept. A file is accepted when the loader finds no compile error in its `use`
// statements and forest.Parse, under the scope the loader built, gives it a forest (the ratchet's verdict, which
// ignores the loader's compile error; here perl would refuse that file, so it is refused). Each -I is passed as perl's
// -I would be, relative to the working directory, with no perl resolved. It exits 1 if any file is refused, or 0 with
// --report; 2 for a bad invocation or an unreadable file.
package main

import (
	"fmt"
	"os"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
)

func main() {
	var inc load.INC
	var files []string
	report := false
	for _, a := range os.Args[1:] {
		switch {
		case a == "--report":
			report = true
		case strings.HasPrefix(a, "-I") && len(a) > 2:
			inc.Include = append(inc.Include, a[2:])
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "chalkaccept: unknown argument %q\nusage: chalkaccept [--report] [-Idir]... FILE...\n", a)
			os.Exit(2)
		default:
			files = append(files, a)
		}
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "chalkaccept: usage: chalkaccept [--report] [-Idir]... FILE...")
		os.Exit(2)
	}
	tab, err := recognize.Embedded()
	if err != nil {
		fmt.Fprintf(os.Stderr, "chalkaccept: %v\n", err)
		os.Exit(2)
	}
	// The roots as the loader is given them, so that a dropped -I shows here.
	fmt.Printf("chalk-accept: -I %s\n", strings.Join(inc.Include, " -I "))
	accepted := 0
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "chalkaccept: %v\n", err)
			os.Exit(2)
		}
		if reason := refusal(tab, src, inc); reason != "" {
			fmt.Printf("refused %s: %s\n", name, reason)
		} else {
			accepted++
		}
	}
	fmt.Printf("chalk-accept: %d of %d\n", accepted, len(files))
	if accepted < len(files) && !report {
		os.Exit(1)
	}
}

// refusal is why the chart does not accept src, "" if it does.
func refusal(tab *grammar.Tables, src []byte, inc load.INC) string {
	res := load.LoadINC(src, inc)
	if res.Error != nil {
		return fmt.Sprintf("compile error at line %d: %s", res.Error.Line, res.Error.Message)
	}
	var sc forest.Scope
	for _, d := range res.Decls {
		sc.Imports = append(sc.Imports, forest.Import{Name: d.Name, Prototype: d.Prototype, PrototypeKnown: d.PrototypeKnown,
			Lexical: d.Lexical, Pos: d.Pos, Package: d.Package})
	}
	for _, op := range res.Operators {
		sc.LibraryOperators = append(sc.LibraryOperators, forest.LibraryOperator{Name: op.Name, Level: op.Level, Pos: op.Pos, Off: op.Off})
	}
	if _, ref := forest.Parse(tab, src, sc); ref.Reason != "" {
		return fmt.Sprintf("%s at byte %d", ref.Reason, ref.Byte)
	}
	return ""
}
