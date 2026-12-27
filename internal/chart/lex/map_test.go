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
// Word and LSTOP "say" when a known-off say came to read as a plain word, as perl 5.42.0 does, its handle mark dropped.
// Every one moved, and other claims were drawn, when each feature came to be on or off at every token (01a29ff4): the
// hash no longer holds a Maybe, isa and say take one reading, and the maybe words' claims left the list.
// "committed" moved again when a + or - after a scalar came to read by PL_expect, as toke.c does: ADDOP alone after an
// unmarked scalar, the unary terminal alone after a marked one right after a handle taker's word. A plain say keeps its
// handle mark since. The METHCALL0 key over a marked scalar became seen then and left the ledger, which moved the
// every-16th draw on by one: METHCALL0 "all" is drawn in "when"'s place.
// "committed" and FUNC0SUB "x" moved when x came to be a word where a term is expected: x takes a word's readings there,
// and a word after a sigil, an operator, an opening bracket or a named operator lost the library operators', which can
// stand only after a term. No other hash moved under the old list; the list's new x keys then redrew the claims.
// "committed" moved again when a word and a number in parentheses came to be ones an attribute's argument may hold,
// `:isa(Base 1.2)`: such a number also reads as ATTRLIST.
// "committed" and ATTRLIST Number moved when an attribute's argument became one text: a number, a quote or, after an
// attribute named sort, anything right after a parenthesis no longer also reads as ATTRLIST. No other hash moved under
// the old list; the list's six classes fewer then redrew the claims.
// "committed" moved when PLUGEXPR and PLUGSTMT got classes: the set ids were renumbered, and no token's terminals changed.
var mapHashes = map[string]string{
	"ASSIGNOP Word \"x=\"":            "8acbd995361d4a96",
	"BAREWORD Number":                 "42c0742c9ceac9e5",
	"BAREWORD Quote":                  "d8da22e4e51bd2b4",
	"BAREWORD Word":                   "9c9ab375f90aeba3",
	"BAREWORD Word \"ADJUST\"":        "d8da22e4e51bd2b4",
	"BAREWORD Word \"BEGIN\"":         "9ef7c8870dc0602b",
	"BAREWORD Word \"DESTROY\"":       "514f145ff39d8c44",
	"BAREWORD Word \"UNITCHECK\"":     "d8da22e4e51bd2b4",
	"BAREWORD Word \"__CLASS__\"":     "d8da22e4e51bd2b4",
	"BAREWORD Word \"__SUB__\"":       "3b704a2ed5e3c834",
	"BAREWORD Word \"any\"":           "dd6d18d4ce02da13",
	"BAREWORD Word \"catch\"":         "2f36c0748612dfd7",
	"BAREWORD Word \"class\"":         "7db121b3ab9663d9",
	"BAREWORD Word \"default\"":       "c87e785ffb08351d",
	"BAREWORD Word \"fc\"":            "7652595daa1a546e",
	"BAREWORD Word \"field\"":         "e6d97d9a622859dc",
	"BAREWORD Word \"finally\"":       "d8da22e4e51bd2b4",
	"BAREWORD Word \"m\"":             "d8da22e4e51bd2b4",
	"BAREWORD Word \"method\"":        "2c21b6d7f4d500bd",
	"BAREWORD Word \"q\"":             "d8da22e4e51bd2b4",
	"BAREWORD Word \"qr\"":            "d8da22e4e51bd2b4",
	"BAREWORD Word \"qx\"":            "d8da22e4e51bd2b4",
	"BAREWORD Word \"tr\"":            "d8da22e4e51bd2b4",
	"BAREWORD Word \"try\"":           "82aafa8d1745fdf7",
	"BAREWORD Word \"y\"":             "d8da22e4e51bd2b4",
	"CHRELOP Word \"le\"":             "d8da22e4e51bd2b4",
	"FUNC Word \"exec\"":              "d8da22e4e51bd2b4",
	"FUNC Word \"rindex\"":            "d8da22e4e51bd2b4",
	"FUNC Word \"unshift\"":           "d8da22e4e51bd2b4",
	"FUNC0 Word \"getppid\"":          "d8da22e4e51bd2b4",
	"FUNC0 Word \"getpwent\"":         "d8da22e4e51bd2b4",
	"FUNC0SUB Word \"when\"":          "d8da22e4e51bd2b4",
	"FUNC1 Word \"lcfirst\"":          "d8da22e4e51bd2b4",
	"FUNC1 Word \"values\"":           "d8da22e4e51bd2b4",
	"KW_DEFAULT Word \"default\"":     "c87e785ffb08351d",
	"KW_MY Word \"our\"":              "1b44199167857c5a",
	"KW_SUB_named Word \"UNITCHECK\"": "89bb5a6f1aebb97c",
	"LSTOP Word \"atan2\"":            "87e4c70806b28ba7",
	"LSTOP Word \"getpriority\"":      "d8da22e4e51bd2b4",
	"LSTOP Word \"listen\"":           "d8da22e4e51bd2b4",
	"LSTOP Word \"msgget\"":           "d8da22e4e51bd2b4",
	"LSTOP Word \"say\"":              "d8da22e4e51bd2b4",
	"LSTOP Word \"shmget\"":           "d8da22e4e51bd2b4",
	"LSTOP Word \"socket\"":           "d8da22e4e51bd2b4",
	"LSTOP Word \"unlink\"":           "d160e764bebd6108",
	"LSTOPSUB Word \"BEGIN\"":         "d8da22e4e51bd2b4",
	"LSTOPSUB Word \"defer\"":         "d8da22e4e51bd2b4",
	"LSTOPSUB Word \"tr\"":            "d8da22e4e51bd2b4",
	"LSTOPSUB Word \"when\"":          "d8da22e4e51bd2b4",
	"METHCALL Word \"UNITCHECK\"":     "d8da22e4e51bd2b4",
	"METHCALL Word \"try\"":           "d8da22e4e51bd2b4",
	"METHCALL0 Word \"INIT\"":         "d8da22e4e51bd2b4",
	"METHCALL0 Word \"all\"":          "d8da22e4e51bd2b4",
	"METHCALL0 Word \"class\"":        "d8da22e4e51bd2b4",
	"METHCALL0 Word \"default\"":      "d8da22e4e51bd2b4",
	"METHCALL0 Word \"finally\"":      "d8da22e4e51bd2b4",
	"METHCALL0 Word \"qw\"":           "d8da22e4e51bd2b4",
	"METHCALL0 Word \"s\"":            "d8da22e4e51bd2b4",
	"METHCALL0 Word \"when\"":         "d8da22e4e51bd2b4",
	"MULOP Word \"x\"":                "45a7d353f9f85791",
	"NOAMP Word \"catch\"":            "d8da22e4e51bd2b4",
	"NOAMP Word \"qx\"":               "d8da22e4e51bd2b4",
	"PERLY_BRACE_OPEN Operator \"{\"": "f346be1333b3ebc3",
	"PRIVATEREF Word \"UNITCHECK\"":   "d8da22e4e51bd2b4",
	"PRIVATEREF Word \"method\"":      "d8da22e4e51bd2b4",
	"PRIVATEREF Word \"qq\"":          "d8da22e4e51bd2b4",
	"UNIOP Operator \"-M\"":           "d8da22e4e51bd2b4",
	"UNIOP Word \"chroot\"":           "d8da22e4e51bd2b4",
	"UNIOP Word \"close\"":            "07d14a85e00a386f",
	"UNIOP Word \"getgrgid\"":         "d8da22e4e51bd2b4",
	"UNIOP Word \"lcfirst\"":          "d8da22e4e51bd2b4",
	"UNIOP Word \"length\"":           "6f927e7c3a2420fb",
	"UNIOP Word \"ref\"":              "52acb57d6334612b",
	"UNIOP Word \"tell\"":             "d8da22e4e51bd2b4",
	"UNIOPSUB Word \"m\"":             "d8da22e4e51bd2b4",
	"committed":                       "f41730f306d1a9e7",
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
