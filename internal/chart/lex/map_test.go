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
// holds each feature change's Maybe), and again when Map came to track the P7 features and utf8 from the default
// bundle, and say took both readings while maybe.
var mapHashes = map[string]string{
	"ASSIGNOP Word \"x=\"":            "d3be92118e7b9235",
	"ATTRLIST Word":                   "8d64eabf15f4726f",
	"BAREWORD Quote":                  "3abb4530b1caffa7",
	"BAREWORD Word":                   "e18c767eb6bac2f2",
	"BAREWORD Word \"ADJUST\"":        "3abb4530b1caffa7",
	"BAREWORD Word \"BEGIN\"":         "c0ccae80867338b9",
	"BAREWORD Word \"DESTROY\"":       "4547bdfa653f7534",
	"BAREWORD Word \"INIT\"":          "3abb4530b1caffa7",
	"BAREWORD Word \"__CLASS__\"":     "3abb4530b1caffa7",
	"BAREWORD Word \"all\"":           "f683c79bbf90b7bd",
	"BAREWORD Word \"break\"":         "3abb4530b1caffa7",
	"BAREWORD Word \"catch\"":         "660ee3088d1c2242",
	"BAREWORD Word \"default\"":       "3a4863dea151ae7d",
	"BAREWORD Word \"evalbytes\"":     "bf33f685863ce159",
	"BAREWORD Word \"fc\"":            "142886a8d32f9da0",
	"BAREWORD Word \"finally\"":       "3abb4530b1caffa7",
	"BAREWORD Word \"method\"":        "ef206cb99baf451e",
	"BAREWORD Word \"q\"":             "3abb4530b1caffa7",
	"BAREWORD Word \"qr\"":            "3abb4530b1caffa7",
	"BAREWORD Word \"qw\"":            "3abb4530b1caffa7",
	"BAREWORD Word \"qx\"":            "3abb4530b1caffa7",
	"BAREWORD Word \"s\"":             "3abb4530b1caffa7",
	"BAREWORD Word \"state\"":         "d41e6f93cc7b48eb",
	"BAREWORD Word \"try\"":           "91f54b42cd3d55ad",
	"BAREWORD Word \"y\"":             "3abb4530b1caffa7",
	"CHRELOP Word \"le\"":             "3abb4530b1caffa7",
	"FUNC Word \"dbmopen\"":           "3abb4530b1caffa7",
	"FUNC Word \"opendir\"":           "3abb4530b1caffa7",
	"FUNC Word \"truncate\"":          "3abb4530b1caffa7",
	"FUNC0 Word \"getppid\"":          "3abb4530b1caffa7",
	"FUNC0 Word \"getprotoent\"":      "3abb4530b1caffa7",
	"FUNC0SUB Word \"catch\"":         "3abb4530b1caffa7",
	"FUNC0SUB Word \"qx\"":            "3abb4530b1caffa7",
	"FUNC1 Word \"getpwuid\"":         "3abb4530b1caffa7",
	"FUNC1 Word \"untie\"":            "3abb4530b1caffa7",
	"KW_DEFAULT Word \"default\"":     "3a4863dea151ae7d",
	"KW_MY Word \"our\"":              "63055759ef491a90",
	"KW_SUB_named Word \"UNITCHECK\"": "645e9bf0c5b32544",
	"LSTOP Word \"atan2\"":            "2ffcf716e15048a3",
	"LSTOP Word \"getpriority\"":      "3abb4530b1caffa7",
	"LSTOP Word \"index\"":            "3abb4530b1caffa7",
	"LSTOP Word \"msgget\"":           "3abb4530b1caffa7",
	"LSTOP Word \"say\"":              "b83a86d335812cc9",
	"LSTOP Word \"shmctl\"":           "3abb4530b1caffa7",
	"LSTOP Word \"socket\"":           "3abb4530b1caffa7",
	"LSTOP Word \"unlink\"":           "8768f58bb0387bd1",
	"LSTOPSUB Word \"BEGIN\"":         "3abb4530b1caffa7",
	"LSTOPSUB Word \"catch\"":         "3abb4530b1caffa7",
	"LSTOPSUB Word \"method\"":        "3abb4530b1caffa7",
	"LSTOPSUB Word \"qr\"":            "3abb4530b1caffa7",
	"LSTOPSUB Word \"x\"":             "3abb4530b1caffa7",
	"METHCALL Word \"INIT\"":          "3abb4530b1caffa7",
	"METHCALL Word \"field\"":         "3abb4530b1caffa7",
	"METHCALL Word \"tr\"":            "3abb4530b1caffa7",
	"METHCALL Word \"x\"":             "3abb4530b1caffa7",
	"METHCALL0 Word \"INIT\"":         "3abb4530b1caffa7",
	"METHCALL0 Word \"__SUB__\"":      "3abb4530b1caffa7",
	"METHCALL0 Word \"class\"":        "3abb4530b1caffa7",
	"METHCALL0 Word \"field\"":        "4fbb862cf0cbd6c6",
	"METHCALL0 Word \"m\"":            "3abb4530b1caffa7",
	"METHCALL0 Word \"qq\"":           "3abb4530b1caffa7",
	"METHCALL0 Word \"try\"":          "3abb4530b1caffa7",
	"METHCALL0 Word \"x\"":            "3abb4530b1caffa7",
	"MULOP Word \"x\"":                "8d41d937fc76f6f4",
	"NOAMP Word \"q\"":                "3abb4530b1caffa7",
	"PERLY_BRACE_OPEN Operator \"{\"": "df444cf0cfc2119c",
	"PHASER Word \"ADJUST\"":          "3abb4530b1caffa7",
	"PRIVATEREF Word \"INIT\"":        "3abb4530b1caffa7",
	"PRIVATEREF Word \"default\"":     "3abb4530b1caffa7",
	"UNIOP Operator \"-T\"":           "3abb4530b1caffa7",
	"UNIOP Word \"chomp\"":            "6012924a4198a63f",
	"UNIOP Word \"exp\"":              "3abb4530b1caffa7",
	"UNIOP Word \"int\"":              "3abb4530b1caffa7",
	"UNIOP Word \"quotemeta\"":        "3abb4530b1caffa7",
	"UNIOP Word \"readdir\"":          "cc716ce771c27782",
	"UNIOP Word \"sqrt\"":             "3abb4530b1caffa7",
	"committed":                       "c64a652ad883e09f",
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
