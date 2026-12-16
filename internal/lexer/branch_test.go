// ABOUTME: Tests the lexer's opt-in branching mode: off for Tokenize and RD, both segmentations at each branch point,
// ABOUTME: a rejoin that reads the tokens behind the cursor, and a bound on how far a branch is followed before it is closed.

package lexer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// modeOffCorpus is one corpus the mode-off golden covers: its files, by path
// under its root.
type modeOffCorpus struct {
	name, root string
	files      []string
}

// modeOffCorpora are internal/chart's census corpora: T1 (every .t under
// T1_CORPUS), perl.git t/ (every .t under $PERL5_CORPUS/t) and chalk (every
// file under $CHALK_DIR's lib/ and script/). It skips t when T1_CORPUS is
// unset or a root is missing.
func modeOffCorpora(t *testing.T) []modeOffCorpus {
	t1 := os.Getenv("T1_CORPUS")
	if t1 == "" {
		t.Skip("T1_CORPUS is not set")
	}
	perl5 := os.Getenv("PERL5_CORPUS")
	if perl5 == "" {
		perl5 = "/opt/corpora/perl5"
	}
	chalk := os.Getenv("CHALK_DIR")
	if chalk == "" {
		chalk = "/home/user/perigrin/chalk"
	}
	var out []modeOffCorpus
	for _, c := range []struct {
		name, root string
		dirs       []string
		onlyT      bool
	}{
		{"t1", t1, []string{"."}, true},
		{"perlgit", filepath.Join(perl5, "t"), []string{"."}, true},
		{"chalk", chalk, []string{"lib", "script"}, false},
	} {
		if _, err := os.Stat(c.root); err != nil {
			t.Skipf("corpus %s: %v", c.name, err)
		}
		mc := modeOffCorpus{name: c.name, root: c.root}
		for _, d := range c.dirs {
			err := filepath.WalkDir(filepath.Join(c.root, d), func(p string, e fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if !e.IsDir() && (!c.onlyT || strings.HasSuffix(p, ".t")) {
					rel, _ := filepath.Rel(c.root, p)
					mc.files = append(mc.files, rel)
				}
				return nil
			})
			if err != nil {
				t.Fatalf("corpus %s: %v", c.name, err)
			}
		}
		sort.Strings(mc.files)
		out = append(out, mc)
	}
	return out
}

// tokenDigest is a short hash of every field of every token.
func tokenDigest(toks []Token) string {
	h := sha256.New()
	for _, k := range toks {
		fmt.Fprintf(h, "%d %d %d %t %t %t %t\n", k.Kind, k.Start, k.End, k.OpensBlock, k.TermFollows, k.LexSub, k.AttrName)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// TestLexerModeOffTokensUnchanged: with the branching mode off, Tokenize and
// TokenizeTyped, the lexer's entry points RD lexes through, give every file
// of the three corpora the tokens they gave at 100d59c8, before the mode
// existed. testdata/mode-off-tokens.golden was written at 100d59c8 by this
// file's digest over the same corpora; it is never regenerated from a later
// lexer, since that would compare the lexer with itself.
func TestLexerModeOffTokensUnchanged(t *testing.T) {
	cs := modeOffCorpora(t)
	raw, err := os.ReadFile("testdata/mode-off-tokens.golden")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		want[f[0]+"\t"+f[1]] = f[2] + "\t" + f[3]
	}
	n := 0
	for _, c := range cs {
		for _, f := range c.files {
			src, err := os.ReadFile(filepath.Join(c.root, f))
			if err != nil {
				t.Fatal(err)
			}
			key := c.name + "\t" + f
			w, ok := want[key]
			if !ok {
				t.Errorf("%s/%s: not in the golden", c.name, f)
				continue
			}
			delete(want, key)
			n++
			if got := tokenDigest(Tokenize(src)) + "\t" + tokenDigest(TokenizeTyped(src)); got != w {
				t.Errorf("%s/%s: mode-off tokens differ from 100d59c8's (Tokenize, TokenizeTyped digests %s, want %s)", c.name, f, got, w)
			}
		}
	}
	for k := range want {
		t.Errorf("%s: in the golden, not in the corpus", strings.Replace(k, "\t", "/", 1))
	}
	if n == 0 {
		t.Fatal("compared no files")
	}
	t.Logf("%d files compared", n)
}
