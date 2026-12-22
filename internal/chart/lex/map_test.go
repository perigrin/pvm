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
// bundle, and say took both readings while maybe; and when a maybe feature stopped being on as well (N10). "committed"
// moved again when the token after a maybe isa or say took a plain word's successor classes too, and with BAREWORD
// Word and LSTOP "say" when a known-off say came to read as a plain word, as perl 5.42.0 does, its handle mark dropped;
// and "committed" alone when a + or - after a scalar came to read by PL_expect, as toke.c does: ADDOP alone after an
// unmarked scalar, the unary terminal alone after a marked one right after a handle taker's word. A plain say keeps
// its handle mark since, which moved none of these. The METHCALL0 key over a marked scalar became seen then and left
// the ledger, which moved the every-16th draw on by one: METHCALL0 "all" is drawn in "when"'s place.
var mapHashes = map[string]string{
	"ASSIGNOP Word \"x=\"":            "af783ffc0d77817a",
	"ATTRLIST Word":                   "74fbaa50015e98a2",
	"BAREWORD Quote":                  "ff07399931f97b8d",
	"BAREWORD Word":                   "7aa22f6da28c6952",
	"BAREWORD Word \"ADJUST\"":        "ff07399931f97b8d",
	"BAREWORD Word \"BEGIN\"":         "4519e1a8f56bc41c",
	"BAREWORD Word \"DESTROY\"":       "429987bfe6914c3f",
	"BAREWORD Word \"INIT\"":          "ff07399931f97b8d",
	"BAREWORD Word \"__CLASS__\"":     "ff07399931f97b8d",
	"BAREWORD Word \"all\"":           "ab42228a2b39d3d3",
	"BAREWORD Word \"break\"":         "ff07399931f97b8d",
	"BAREWORD Word \"catch\"":         "9a2e7f5e1ee38c1c",
	"BAREWORD Word \"default\"":       "7831579b75bdd8ff",
	"BAREWORD Word \"evalbytes\"":     "71be7ffa59ba1c6f",
	"BAREWORD Word \"fc\"":            "d556009f98c38142",
	"BAREWORD Word \"finally\"":       "ff07399931f97b8d",
	"BAREWORD Word \"method\"":        "3c1d3a2a720facde",
	"BAREWORD Word \"q\"":             "ff07399931f97b8d",
	"BAREWORD Word \"qr\"":            "ff07399931f97b8d",
	"BAREWORD Word \"qw\"":            "ff07399931f97b8d",
	"BAREWORD Word \"qx\"":            "ff07399931f97b8d",
	"BAREWORD Word \"s\"":             "ff07399931f97b8d",
	"BAREWORD Word \"state\"":         "c813b795fcfbfc36",
	"BAREWORD Word \"try\"":           "ed80bd3f642d273f",
	"BAREWORD Word \"y\"":             "ff07399931f97b8d",
	"CHRELOP Word \"le\"":             "ff07399931f97b8d",
	"FUNC Word \"dbmopen\"":           "ff07399931f97b8d",
	"FUNC Word \"opendir\"":           "ff07399931f97b8d",
	"FUNC Word \"truncate\"":          "ff07399931f97b8d",
	"FUNC0 Word \"getppid\"":          "ff07399931f97b8d",
	"FUNC0 Word \"getprotoent\"":      "ff07399931f97b8d",
	"FUNC0SUB Word \"catch\"":         "ff07399931f97b8d",
	"FUNC0SUB Word \"qx\"":            "ff07399931f97b8d",
	"FUNC1 Word \"getpwuid\"":         "ff07399931f97b8d",
	"FUNC1 Word \"untie\"":            "ff07399931f97b8d",
	"KW_DEFAULT Word \"default\"":     "7831579b75bdd8ff",
	"KW_MY Word \"our\"":              "eac504ff89ab008a",
	"KW_SUB_named Word \"UNITCHECK\"": "1bba304c520ffb64",
	"LSTOP Word \"atan2\"":            "724a3b70878b1180",
	"LSTOP Word \"getpriority\"":      "ff07399931f97b8d",
	"LSTOP Word \"index\"":            "ff07399931f97b8d",
	"LSTOP Word \"msgget\"":           "ff07399931f97b8d",
	"LSTOP Word \"say\"":              "6b6f96d0f3026a3d",
	"LSTOP Word \"shmctl\"":           "ff07399931f97b8d",
	"LSTOP Word \"socket\"":           "ff07399931f97b8d",
	"LSTOP Word \"unlink\"":           "a6d6f71282e4e03c",
	"LSTOPSUB Word \"BEGIN\"":         "ff07399931f97b8d",
	"LSTOPSUB Word \"catch\"":         "ff07399931f97b8d",
	"LSTOPSUB Word \"method\"":        "ff07399931f97b8d",
	"LSTOPSUB Word \"qr\"":            "ff07399931f97b8d",
	"LSTOPSUB Word \"x\"":             "ff07399931f97b8d",
	"METHCALL Word \"INIT\"":          "ff07399931f97b8d",
	"METHCALL Word \"field\"":         "ff07399931f97b8d",
	"METHCALL Word \"tr\"":            "ff07399931f97b8d",
	"METHCALL Word \"x\"":             "ff07399931f97b8d",
	"METHCALL0 Word \"INIT\"":         "ff07399931f97b8d",
	"METHCALL0 Word \"__SUB__\"":      "ff07399931f97b8d",
	"METHCALL0 Word \"all\"":          "ff07399931f97b8d",
	"METHCALL0 Word \"class\"":        "ff07399931f97b8d",
	"METHCALL0 Word \"field\"":        "ff07399931f97b8d",
	"METHCALL0 Word \"m\"":            "ff07399931f97b8d",
	"METHCALL0 Word \"qq\"":           "ff07399931f97b8d",
	"METHCALL0 Word \"try\"":          "ff07399931f97b8d",
	"METHCALL0 Word \"x\"":            "ff07399931f97b8d",
	"MULOP Word \"x\"":                "bcc35f78dd7a89f8",
	"NOAMP Word \"q\"":                "ff07399931f97b8d",
	"PERLY_BRACE_OPEN Operator \"{\"": "6b21ad51a035e6bc",
	"PHASER Word \"ADJUST\"":          "ff07399931f97b8d",
	"PRIVATEREF Word \"INIT\"":        "ff07399931f97b8d",
	"PRIVATEREF Word \"default\"":     "ff07399931f97b8d",
	"UNIOP Operator \"-T\"":           "ff07399931f97b8d",
	"UNIOP Word \"chomp\"":            "cc63de5bb4d21b09",
	"UNIOP Word \"exp\"":              "ff07399931f97b8d",
	"UNIOP Word \"int\"":              "ff07399931f97b8d",
	"UNIOP Word \"quotemeta\"":        "ff07399931f97b8d",
	"UNIOP Word \"readdir\"":          "5c82abab23dbbe61",
	"UNIOP Word \"sqrt\"":             "ff07399931f97b8d",
	"committed":                       "2da065137459aa96",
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
