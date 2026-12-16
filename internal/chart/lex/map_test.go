// ABOUTME: Pins Map's whole output over the T1 corpus to hashes taken before Map was reworked for speed.
// ABOUTME: Under the committed table and under one-class tables drawn from the tdt absence claims, which decide glob and x alone.

package lex

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/lexer"
)

// mapHashes are Map's streams over T1, by table: "committed", pinned at dfd7f9a34, or an absence claim's terminal, kind
// and text, every 16th of unseen-reviewed.txt's, redrawn with the current Map when that list changes;
// "committed" and "THING Quote" are as splitting string, heredoc and readline tokens THING or FUNC moved them.
// ATTRLIST Word, MULOP Word "x" and PERLY_BRACE_OPEN Operator "{" moved when the classes came from the committed
// derivation, which sorts them: a claim's first class is another of the same classes; "committed" did not move.
// Every one moved when a hint the lexer cannot read came to mark each feature maybe, a known-on one too (the hash
// holds each feature change's Maybe).
var mapHashes = map[string]string{
	"ASSIGNOP Word \"x=\"":            "8b2d89e06e872c73",
	"ATTRLIST Word":                   "4786b58f9ba41ad9",
	"BAREWORD Quote":                  "b286bb7f9eaffb21",
	"BAREWORD Word":                   "96e60c34a9e51994",
	"BAREWORD Word \"ADJUST\"":        "b286bb7f9eaffb21",
	"BAREWORD Word \"BEGIN\"":         "f8fad9728c0db236",
	"BAREWORD Word \"DESTROY\"":       "891f8a27820ac8d9",
	"BAREWORD Word \"INIT\"":          "b286bb7f9eaffb21",
	"BAREWORD Word \"__CLASS__\"":     "b286bb7f9eaffb21",
	"BAREWORD Word \"all\"":           "1ef8786528f8abce",
	"BAREWORD Word \"break\"":         "b286bb7f9eaffb21",
	"BAREWORD Word \"catch\"":         "05d09357b14424b2",
	"BAREWORD Word \"default\"":       "375a88c87b8974b2",
	"BAREWORD Word \"evalbytes\"":     "b4bd201e767a1412",
	"BAREWORD Word \"fc\"":            "8b4166d56e109510",
	"BAREWORD Word \"finally\"":       "b286bb7f9eaffb21",
	"BAREWORD Word \"method\"":        "a5d14a0d498c16c7",
	"BAREWORD Word \"q\"":             "b286bb7f9eaffb21",
	"BAREWORD Word \"qr\"":            "b286bb7f9eaffb21",
	"BAREWORD Word \"qw\"":            "b286bb7f9eaffb21",
	"BAREWORD Word \"qx\"":            "b286bb7f9eaffb21",
	"BAREWORD Word \"s\"":             "b286bb7f9eaffb21",
	"BAREWORD Word \"state\"":         "773da66b5128ac41",
	"BAREWORD Word \"try\"":           "2de9e84f95674735",
	"BAREWORD Word \"y\"":             "b286bb7f9eaffb21",
	"CHRELOP Word \"le\"":             "b286bb7f9eaffb21",
	"FUNC Word \"dbmopen\"":           "b286bb7f9eaffb21",
	"FUNC Word \"opendir\"":           "b286bb7f9eaffb21",
	"FUNC Word \"truncate\"":          "b286bb7f9eaffb21",
	"FUNC0 Word \"getppid\"":          "b286bb7f9eaffb21",
	"FUNC0 Word \"getprotoent\"":      "b286bb7f9eaffb21",
	"FUNC0SUB Word \"catch\"":         "b286bb7f9eaffb21",
	"FUNC0SUB Word \"qx\"":            "b286bb7f9eaffb21",
	"FUNC1 Word \"getpwuid\"":         "b286bb7f9eaffb21",
	"FUNC1 Word \"untie\"":            "b286bb7f9eaffb21",
	"KW_DEFAULT Word \"default\"":     "375a88c87b8974b2",
	"KW_MY Word \"our\"":              "a687e693c20e72ba",
	"KW_SUB_named Word \"UNITCHECK\"": "b805cea62dac1831",
	"LSTOP Word \"atan2\"":            "52fc6945ae651a34",
	"LSTOP Word \"getpriority\"":      "b286bb7f9eaffb21",
	"LSTOP Word \"index\"":            "b286bb7f9eaffb21",
	"LSTOP Word \"msgget\"":           "b286bb7f9eaffb21",
	"LSTOP Word \"say\"":              "6e4c03b479ef9cbf",
	"LSTOP Word \"shmctl\"":           "b286bb7f9eaffb21",
	"LSTOP Word \"socket\"":           "b286bb7f9eaffb21",
	"LSTOP Word \"unlink\"":           "00a366a1f061fbd9",
	"LSTOPSUB Word \"BEGIN\"":         "b286bb7f9eaffb21",
	"LSTOPSUB Word \"catch\"":         "b286bb7f9eaffb21",
	"LSTOPSUB Word \"method\"":        "b286bb7f9eaffb21",
	"LSTOPSUB Word \"qr\"":            "b286bb7f9eaffb21",
	"LSTOPSUB Word \"x\"":             "b286bb7f9eaffb21",
	"METHCALL Word \"INIT\"":          "b286bb7f9eaffb21",
	"METHCALL Word \"field\"":         "b286bb7f9eaffb21",
	"METHCALL Word \"tr\"":            "b286bb7f9eaffb21",
	"METHCALL Word \"x\"":             "b286bb7f9eaffb21",
	"METHCALL0 Word \"INIT\"":         "b286bb7f9eaffb21",
	"METHCALL0 Word \"__SUB__\"":      "b286bb7f9eaffb21",
	"METHCALL0 Word \"class\"":        "b286bb7f9eaffb21",
	"METHCALL0 Word \"field\"":        "94b4a359b5b6ad35",
	"METHCALL0 Word \"m\"":            "b286bb7f9eaffb21",
	"METHCALL0 Word \"qq\"":           "b286bb7f9eaffb21",
	"METHCALL0 Word \"try\"":          "b286bb7f9eaffb21",
	"METHCALL0 Word \"x\"":            "b286bb7f9eaffb21",
	"MULOP Word \"x\"":                "246f2332f5600ff4",
	"NOAMP Word \"q\"":                "b286bb7f9eaffb21",
	"PERLY_BRACE_OPEN Operator \"{\"": "660be9dc5fc07d29",
	"PHASER Word \"ADJUST\"":          "b286bb7f9eaffb21",
	"PRIVATEREF Word \"INIT\"":        "b286bb7f9eaffb21",
	"PRIVATEREF Word \"default\"":     "b286bb7f9eaffb21",
	"UNIOP Operator \"-T\"":           "b286bb7f9eaffb21",
	"UNIOP Word \"chomp\"":            "3f6d68a9e72f1634",
	"UNIOP Word \"exp\"":              "b286bb7f9eaffb21",
	"UNIOP Word \"int\"":              "b286bb7f9eaffb21",
	"UNIOP Word \"quotemeta\"":        "b286bb7f9eaffb21",
	"UNIOP Word \"readdir\"":          "abb16e91061bcec8",
	"UNIOP Word \"sqrt\"":             "b286bb7f9eaffb21",
	"committed":                       "2ed96dafc09a1998",
}

// mapHash hashes everything Map returns for each file in order: the int, and each token's index, set, kind and offsets,
// each body and each feature change.
func mapHash(files [][]byte, raws [][]lexer.Token, tt *grammar.TokenTable) string {
	h := sha256.New()
	var b []byte
	for i, src := range files {
		s, first := Map(src, raws[i], tt)
		b = binary.AppendVarint(b[:0], int64(first))
		for _, t := range s.Tokens {
			r := s.Raw[t.Index]
			b = binary.AppendVarint(b, int64(t.Index))
			b = binary.AppendVarint(b, int64(t.TerminalSet))
			b = binary.AppendVarint(b, int64(r.Kind))
			b = binary.AppendVarint(b, int64(r.Start))
			b = binary.AppendVarint(b, int64(r.End))
		}
		b = append(b, 0xff)
		for _, o := range s.Bodies {
			b = binary.AppendVarint(b, int64(o.Opener))
			b = binary.AppendVarint(b, int64(o.Kind))
			b = binary.AppendVarint(b, int64(o.Start))
			b = binary.AppendVarint(b, int64(o.End))
		}
		b = append(b, 0xff)
		for _, f := range s.Features {
			b = binary.AppendVarint(b, int64(f.At))
			b = binary.AppendVarint(b, int64(f.On))
			b = binary.AppendVarint(b, int64(f.Maybe))
		}
		h.Write(b)
	}
	return fmt.Sprintf("%x", h.Sum(nil)[:8])
}

// TestMapCorpusUnchanged: Map's output over T1 is what it was before it was made faster, under the committed table and
// under a table of one class for each of every 16th absence claim in unseen-reviewed.txt (its terminal's first class of
// that kind and text, as falseAbsences compiles a claim alone).
func TestMapCorpusUnchanged(t *testing.T) {
	tt, _ := committed(t)
	g, _, err := grammar.Committed()
	if err != nil {
		t.Fatal(err)
	}
	t1 := os.Getenv("T1_CORPUS")
	if t1 == "" {
		t1 = "../../../testdata/perlonjava/unit"
	}
	paths, err := filepath.Glob(filepath.Join(t1, "*.t"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no T1 file under %s", t1)
	}
	var files [][]byte
	var raws [][]lexer.Token
	for _, p := range paths {
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		files, raws = append(files, src), append(raws, lexer.Tokenize(src))
	}
	reviewed, err := os.ReadFile("../testdata/tdt/unseen-reviewed.txt")
	if err != nil {
		t.Fatal(err)
	}
	tables := map[string]*grammar.TokenTable{"committed": tt}
	absent, n := false, 0
	for _, l := range strings.Split(string(reviewed), "\n") {
		if r, ok := strings.CutPrefix(l, "reason:"); ok {
			absent = strings.Contains(r, "no corpus token matches the key")
			continue
		}
		if !absent || l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if n++; n%16 != 1 {
			continue
		}
		key, c := claimClass(t, g.Classes, l)
		if _, ok := tables[key]; ok {
			continue
		}
		c.Terminals = []int{0}
		if tables[key], err = grammar.CompileTokens([]grammar.TokenClass{c}); err != nil {
			t.Fatal(err)
		}
	}
	got := map[string]string{}
	for key, tt := range tables {
		got[key] = mapHash(files, raws, tt)
	}
	if len(got) < 20 {
		t.Fatalf("%d tables: the sample proves nothing", len(got))
	}
	if !maps.Equal(got, mapHashes) {
		var b strings.Builder
		for _, k := range slices.Sorted(maps.Keys(got)) {
			fmt.Fprintf(&b, "\t%q: %q,\n", k, got[k])
		}
		t.Errorf("Map's output over %d T1 files changed (or the claims drawn did); got:\n%s", len(files), b.String())
	}
}

// claimClass is the first class of a claim's terminal, kind and text, and those three as the claim's key.
func claimClass(t *testing.T, decls []grammar.ClassDecl, line string) (string, grammar.TokenClass) {
	t.Helper()
	term, rest, _ := strings.Cut(line, " ")
	kind, rest, _ := strings.Cut(strings.TrimPrefix(rest, "Kind="), " ")
	var text *string
	if q, ok := strings.CutPrefix(rest, "Text="); ok {
		q, err := strconv.QuotedPrefix(q)
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		s, _ := strconv.Unquote(q)
		text = &s
	}
	for _, d := range decls {
		if d.Terminal == term && d.Key.Kind != nil && d.Key.Kind.String() == kind && (text == nil) == (d.Key.Text == nil) &&
			(text == nil || *text == *d.Key.Text) {
			k := term + " " + kind
			if text != nil {
				k += " " + strconv.Quote(*text)
			}
			return k, d.Key
		}
	}
	t.Fatalf("no class for the claim %s", line)
	return "", grammar.TokenClass{}
}
