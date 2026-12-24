// ABOUTME: The feature hook a caller may lex with: what it answers holds from its byte to the end of the block.
// ABOUTME: Without it the lexer's tokens are what they were, for recursive descent and every other caller.

package lexer

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// noFeatures answers that nothing is ever on.
type noFeatures struct{}

func (noFeatures) After([]Token, int, int, Features) Features { return Features{} }

// told answers by byte, and records what it is asked.
type told struct {
	at    map[int]Features
	asked []string
	src   string
}

func (h *told) After(toks []Token, use, end int, on Features) Features {
	stmt := "}"
	if use >= 0 {
		stmt = h.src[toks[use].Start:end]
	}
	h.asked = append(h.asked, stmt)
	if f, ok := h.at[end]; ok {
		return f
	}
	return on
}

// protoSubs is a P or an S for each sub with parentheses in toks: a prototype or a signature.
func protoSubs(src string, toks []Token) string {
	var out strings.Builder
	for i, t := range toks {
		if t.Kind == Prototype {
			out.WriteByte('P')
		} else if src[t.Start:t.End] == "(" && i > 3 && src[toks[i-4].Start:toks[i-4].End] == "sub" {
			out.WriteByte('S')
		}
	}
	return out.String()
}

// TestFeatureHook: the answer holds from the byte asked to the end of the enclosing block, the hook is asked at the end
// of each use and no and at each }, and the file's own words turn nothing on under it.
func TestFeatureHook(t *testing.T) {
	const p = " sub f ($a) { 1 }"
	for _, c := range []struct {
		src   string
		at    string // where signatures turn on: past the first occurrence
		off   string
		want  string
		asked []string
	}{
		{"use M;" + p, "use M;", "", "S", []string{"use M;", "}"}},
		{"use v5.36;" + p, "", "", "P", []string{"use v5.36;", "}"}},
		{"{ use M;" + p + " }" + p, "use M;", "", "SP", []string{"use M;", "}", "}", "}"}},
		{"use M; { no M;" + p + " }" + p, "use M;", "no M;", "PS", []string{"use M;", "no M;", "}", "}", "}"}},
		{"if (1) { ($x, [do { use M;" + p + " }]);" + p + " }" + p, "use M;", "", "SPP", nil},
		{"my %h = (use => 1); 1; use M;" + p, "use M;", "", "S", nil},
		{"$x{use}; use M;" + p, "use M;", "", "S", nil},
		// a statement ends at the ; of the depth it began at, whatever its arguments hold
		{"use M { a => 1 };" + p, "use M { a => 1 };", "", "S", []string{"}", "use M { a => 1 };", "}"}},
		{"use M { a => { b => 1 } }, sub { 1; 2; };" + p, "2; };", "", "S",
			[]string{"}", "}", "}", "use M { a => { b => 1 } }, sub { 1; 2; };", "}"}},
		{"use N do { use M { a => 1 }; 1; };" + p, "use M { a => 1 };", "", "P",
			[]string{"}", "use M { a => 1 };", "}", "use N do { use M { a => 1 }; 1; };", "}"}},
		{"use M (qw{;}, [1, {}]);" + p, "{}]);", "", "S", []string{"}", "use M (qw{;}, [1, {}]);", "}"}},
		{"{ use N { a => 1 } } 1; use M;" + p, "use M;", "", "S", []string{"}", "}", "use M;", "}"}},
		// a word spelled so begins nothing
		{"use M no => 1, use => { no => {}, use => 2 }, X->use, X->no(1), \\&no;" + p, "\\&no;", "", "S",
			[]string{"}", "}", "use M no => 1, use => { no => {}, use => 2 }, X->use, X->no(1), \\&no;", "}"}},
		{"use M $h{use}, $h{ no }, do { no N; 1 };" + p, "1 };", "", "S",
			[]string{"}", "}", "no N;", "}", "use M $h{use}, $h{ no }, do { no N; 1 };", "}"}},
		{"sub no { 1 } use M { a => 1 };" + p, "use M { a => 1 };", "", "S", []string{"}", "}", "use M { a => 1 };", "}"}},
		{"BEGIN { 1 }" + p, "BEGIN { 1 }", "", "S", nil},
	} {
		h := &told{at: map[int]Features{}, src: c.src}
		if c.at != "" {
			h.at[strings.Index(c.src, c.at)+len(c.at)] = Features{Signatures: true}
		}
		if c.off != "" {
			h.at[strings.Index(c.src, c.off)+len(c.off)] = Features{}
		}
		toks := Resume([]byte(c.src), Checkpoint{State: StartState().WithFeatures(h)})
		if got := protoSubs(c.src, toks); got != c.want {
			t.Errorf("%q: subs %s, want %s", c.src, got, c.want)
		}
		if c.asked != nil && !slices.Equal(h.asked, c.asked) {
			t.Errorf("%q: asked at %q, want %q", c.src, h.asked, c.asked)
		}
	}
}

// TestSignatureHookOffChangesNothing: without the hook a file's own words decide signatures for the whole file, as
// before the hook, whatever block they stand in; each row lexes otherwise under one. No package but internal/chart's
// sets it, so recursive descent never does. That every corpus file's tokens are what they were is
// TestLexerModeOffTokensUnchanged's.
func TestSignatureHookOffChangesNothing(t *testing.T) {
	const p = " sub f ($a) { 1 }"
	for src, want := range map[string]string{
		"{ use v5.36; }" + p:                          "S",
		"{ use feature 'signatures'; }" + p:           "S",
		"use v5.36; { no feature 'signatures'; }" + p: "P",
		"use feature ':all';" + p:                     "P",
		"use v5.36; no feature;" + p:                  "S",
	} {
		if got := protoSubs(src, Tokenize([]byte(src))); got != want {
			t.Errorf("%q: Tokenize reads %s, want %s as before the hook", src, got, want)
		}
		if got := protoSubs(src, stepAll(NewCursor([]byte(src), StartState()))); got != want {
			t.Errorf("%q: a Cursor reads %s, want %s", src, got, want)
		}
		l := StartState().l
		if l.hook != nil {
			t.Fatal("StartState carries a hook")
		}
	}
	root, read := filepath.Join("..", ".."), 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			if rel != "." && strings.HasPrefix(d.Name(), ".") || rel == filepath.Join("internal", "chart") || rel == filepath.Join("internal", "lexer") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		read++
		if strings.Contains(string(src), "WithFeatures(") {
			t.Errorf("%s sets the lexer's feature hook", rel)
		}
		return nil
	})
	if err != nil || read < 100 {
		t.Fatalf("read %d files: %v", read, err)
	}
}
