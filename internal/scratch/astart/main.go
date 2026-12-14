// ABOUTME: SCRATCH PROTOTYPE, never merged: A's start measurements over the prototyped loader tags.
// ABOUTME: Subcommands print raw figures; docs/assessments/chart-consumer-api/a-start.md records them.

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/conformance"
	"tamarou.com/pvm/internal/lexer"
)

func main() {
	var err error
	switch os.Args[1] {
	case "hints":
		src, _ := os.ReadFile(os.Args[2])
		for pos, t := range load.HintTags(src, os.Args[3:]) {
			fmt.Printf("%d on=%b off=%b maybe=%b\n", pos, t.On, t.Off, t.Maybe)
		}
	case "mdtest":
		err = mdtest(os.Args[2], os.Args[3])
	case "scan":
		err = scan(os.Args[2])
	case "subs":
		err = subs(os.Args[2], os.Args[3:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

// mdtest writes each conformance case expecting parses to outdir, one file each, and prints "key\tpath".
func mdtest(corpus, outdir string) error {
	cases, err := conformance.AllCases(corpus)
	if err != nil {
		return err
	}
	for i, c := range cases {
		if !c.ExpectParses {
			continue
		}
		p := filepath.Join(outdir, fmt.Sprintf("%04d.pl", i))
		if err := os.WriteFile(p, []byte(c.Source), 0o644); err != nil {
			return err
		}
		fmt.Printf("%s\t%s\n", c.Key, p)
	}
	return nil
}

// scan reads lines "path\tdir:dir..." and prints, per file, the chart's verdict and multi-reading sites with
// untaggable imports taken as absent (A) and opened (B), every unread import, and every use lib / @INC edit.
func scan(list string) error {
	tab, err := recognize.Embedded()
	if err != nil {
		return err
	}
	f, err := os.Open(list)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Split(sc.Text(), "\t")
		path, dirs := fields[0], strings.Split(fields[1], ":")
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if len(fields) > 2 { // the invocation's cwd: the file's computable use lib arguments go first, as perl searches them
			dirs = append(useLib(path, src, fields[2]), dirs...)
		}
		res := load.Load(src, dirs...)
		scope := forest.Scope{}
		if lex.ProtoMode == "tags" {
			scope.Hints = load.HintTags(src, dirs)
		}
		for _, d := range res.Decls {
			scope.Imports = append(scope.Imports, forest.Import{Name: d.Name, Prototype: d.Prototype,
				PrototypeKnown: d.PrototypeKnown, Lexical: d.Lexical, Pos: d.Pos, Package: d.Package})
		}
		for _, op := range res.Operators {
			scope.LibraryOperators = append(scope.LibraryOperators, forest.LibraryOperator{Name: op.Name, Level: op.Level, Pos: op.Pos})
		}
		for _, u := range res.Unread {
			scope.Untaggable = append(scope.Untaggable, forest.Import{Name: u.Name, Pos: u.Pos, Package: u.Package})
			fmt.Printf("U\t%s\t%s\t%s\t%d\t%s\n", path, u.Module, u.Name, line(src, u.Pos), u.Reason)
		}
		run := func(open bool) (string, map[string]int) {
			forest.ProtoOpen(open)
			fo, at, ref := forest.ProtoParse(tab, src, scope)
			if fo == nil {
				return fmt.Sprintf("refused:%s@%d", ref.Reason, line(src, ref.Byte)), nil
			}
			sites := map[string]int{}
			for _, s := range fo.ProtoSites(tab) {
				sites[fmt.Sprintf("%d-%d %s", s.From, s.To, s.Key)] = line(src, at(s.From))
			}
			return "ok", sites
		}
		va, sa := run(false)
		vb, sb := run(true)
		var diff []int
		for k, l := range sa {
			if _, ok := sb[k]; !ok {
				diff = append(diff, l)
			}
		}
		for k, l := range sb {
			if _, ok := sa[k]; !ok {
				diff = append(diff, l)
			}
		}
		slices.Sort(diff)
		fmt.Printf("F\t%s\t%s\t%d\t%s\t%d\t%d\t%s\n", path, va, len(sa), vb, len(sb), len(diff), strings.Trim(fmt.Sprint(diff), "[]"))
		incEdits(path, src)
	}
	return sc.Err()
}

// useLib is src's use lib arguments the loader can compute, most recent first, relative ones against cwd: literal
// strings, and "$FindBin::Bin" as the script's own directory.
func useLib(path string, src []byte, cwd string) []string {
	text := string(src)
	var toks []lexer.Token
	for _, t := range lexer.Tokenize(src) {
		if !lexer.IsTrivia(t.Kind) && t.Kind != lexer.HeredocBody {
			toks = append(toks, t)
		}
	}
	var out []string
	for i := 0; i+1 < len(toks); i++ {
		if text[toks[i].Start:toks[i].End] != "use" || text[toks[i+1].Start:toks[i+1].End] != "lib" {
			continue
		}
		var these []string
		for j := i + 2; j < len(toks) && toks[j].Kind != lexer.Semicolon; j++ {
			if toks[j].Kind != lexer.Quote {
				continue
			}
			q := text[toks[j].Start:toks[j].End]
			var names []string
			switch {
			case strings.HasPrefix(q, "qw"):
				names = lex.QuotedNames(q)
			case len(q) > 2:
				names = []string{strings.ReplaceAll(q[1:len(q)-1], "$FindBin::Bin", filepath.Dir(path))}
			}
			for _, n := range names {
				if strings.ContainsAny(n, "$@") {
					continue
				}
				if !filepath.IsAbs(n) {
					n = filepath.Join(cwd, n)
				}
				these = append(these, n)
			}
		}
		out = append(these, out...)
	}
	return out
}

// incEdits prints each use lib and each @INC edit in src, with its argument text.
func incEdits(path string, src []byte) {
	text := string(src)
	var toks []lexer.Token
	for _, t := range lexer.Tokenize(src) {
		if !lexer.IsTrivia(t.Kind) && t.Kind != lexer.HeredocBody {
			toks = append(toks, t)
		}
	}
	tx := func(i int) string { return text[toks[i].Start:toks[i].End] }
	for i := 0; i+1 < len(toks); i++ {
		kind := ""
		switch {
		case (tx(i) == "use" || tx(i) == "no") && tx(i+1) == "lib":
			kind = tx(i) + " lib"
		case toks[i].Kind == lexer.Variable && tx(i) == "@INC":
			kind = "@INC"
		default:
			continue
		}
		j := i + 1
		for j < len(toks) && toks[j].Kind != lexer.Semicolon {
			j++
		}
		end := len(text)
		if j < len(toks) {
			end = toks[j].Start
		}
		start := toks[i].Start
		if kind == "@INC" && i > 0 { // the statement around it
			k := i - 1
			for k > 0 && toks[k].Kind != lexer.Semicolon && tx(k) != "{" && tx(k) != "}" {
				k--
			}
			start = toks[k].End
		}
		stmt := strings.Join(strings.Fields(text[start:end]), " ")
		fmt.Printf("L\t%s\t%d\t%s\t%s\n", path, line(src, toks[i].Start), kind, stmt)
	}
}

// subs times what tagging every sub of every module the file loads adds: each loaded module's source found in dirs,
// lexed and every sub definition and glob assignment counted, median of seven.
func subs(file string, dirs []string) error {
	src, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	res := load.Load(src, dirs...)
	var srcs [][]byte
	for _, m := range res.Loaded {
		rel := filepath.Join(strings.Split(m, "::")...) + ".pm"
		for _, d := range dirs {
			if b, err := os.ReadFile(filepath.Join(d, rel)); err == nil {
				srcs = append(srcs, b)
				break
			}
		}
	}
	var times []time.Duration
	var n int
	for range 7 {
		t0 := time.Now()
		n = 0
		for _, b := range srcs {
			text := string(b)
			var prev string
			for _, t := range lexer.Tokenize(b) {
				if lexer.IsTrivia(t.Kind) {
					continue
				}
				w := text[t.Start:t.End]
				if prev == "sub" && t.Kind == lexer.Word || t.Kind == lexer.Variable && strings.HasPrefix(w, "*") {
					n++
				}
				prev = w
			}
		}
		times = append(times, time.Since(t0))
	}
	slices.Sort(times)
	t0 := time.Now()
	load.Load(src, dirs...)
	loadTime := time.Since(t0)
	fmt.Printf("loaded %d modules (%d sources read), %d sub/glob definitions; tag scan median %v; one Load %v\n",
		len(res.Loaded), len(srcs), n, times[3], loadTime)
	return nil
}

// line is the 1-based line of byte at in src.
func line(src []byte, at int) int {
	return bytes.Count(src[:min(at, len(src))], []byte("\n")) + 1
}
