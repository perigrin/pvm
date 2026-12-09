// ABOUTME: Holds the builtin classes derived from CORE.tpm against parse.CoreShapes(), RD's, as a reviewed list until M6.
// ABOUTME: Also shows the comparison can fail, and that every listed entry names both sides and a reason.

package grammar

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/parse"
)

const coreShapeList = "testdata/core-shape-differences.txt"

// listEntries are the committed list's entries without their reasons; blank lines and comment lines are skipped.
func listEntries(t *testing.T, path string) (entries, raw []string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimRight(l, " "); l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		raw = append(raw, l)
		entry, _, _ := strings.Cut(l, "\t# ")
		entries = append(entries, entry)
	}
	return entries, raw
}

// diffAgainstList describes how the computed differences and a list disagree, "" when they are equal.
func diffAgainstList(got, list []string) string {
	var out []string
	for i, l := range list {
		if slices.Contains(list[:i], l) {
			out = append(out, "listed twice: "+l)
		}
	}
	for _, g := range got {
		if !slices.Contains(list, g) {
			out = append(out, "not in the list: "+g)
		}
	}
	for _, l := range list {
		if !slices.Contains(got, l) {
			out = append(out, "listed but not a difference: "+l)
		}
	}
	return strings.Join(out, "\n")
}

func TestCoreShapeDifferences(t *testing.T) {
	list, _ := listEntries(t, coreShapeList)
	if d := diffAgainstList(CoreShapeDifferences(parse.CoreShapes(), committedClasses()), list); d != "" {
		t.Errorf("the builtin classes differ from parse.CoreShapes() other than as %s lists; review each and edit the list:\n%s", coreShapeList, d)
	}
}

func TestCoreShapeDifferencesDetects(t *testing.T) {
	cls := func(terminal, word string) ClassDecl { return ClassDecl{terminal, TokenClass{Text: ptr(word)}} }
	shapes := map[string]parse.Shape{
		"coreonly": parse.ShapeUnary,
		"uni":      parse.ShapeUnary, "fun": parse.ShapeUnary, "both": parse.ShapeUnary,
		"unil": parse.ShapeUnary, "mix": parse.ShapeUnary, "nilu": parse.ShapeNiladic,
		"nil": parse.ShapeNiladic, "nilop": parse.ShapeNiladic, "lst": parse.ShapeList,
	}
	classes := []ClassDecl{
		cls("UNIOP", "uni"), cls("FUNC1", "fun"), cls("UNIOP", "both"), cls("FUNC1", "both"),
		cls("LSTOP", "unil"), cls("UNIOP", "mix"), cls("LSTOP", "mix"), cls("UNIOP", "nilu"), cls("FUNC0", "nil"), cls("FUNC0OP", "nilop"), cls("LSTOP", "lst"),
		cls("LSTOP", "portonly"), cls("KW_DO", "other"),
	}
	want := []string{
		"coreonly\tcore: unary\tport: none",
		"mix\tcore: unary\tport: LSTOP/UNIOP",
		"nilu\tcore: niladic\tport: UNIOP",
		"portonly\tcore: none\tport: LSTOP",
		"unil\tcore: unary\tport: LSTOP",
	}
	got := CoreShapeDifferences(shapes, classes)
	if !slices.Equal(got, want) {
		t.Errorf("synthetic differences:\n got %q\nwant %q", got, want)
	}
	if d := diffAgainstList(got, want); d != "" {
		t.Errorf("the equal list was refused:\n%s", d)
	}
	if diffAgainstList(got, want[1:]) == "" {
		t.Error("a list omitting an entry passed")
	}
	if diffAgainstList(got, append(slices.Clone(want), want[0])) == "" {
		t.Error("a list repeating an entry passed")
	}
	if diffAgainstList(got, append(slices.Clone(want), "extra\tcore: list\tport: none")) == "" {
		t.Error("a list adding an entry passed")
	}
}

var listForm = regexp.MustCompile(`^\S+\tcore: (niladic|unary|list|block|none)\tport: (none|[A-Z0-9]+(/[A-Z0-9]+)*)\t# \S.*$`)

func TestCoreShapeDifferencesListForm(t *testing.T) {
	_, raw := listEntries(t, coreShapeList)
	for _, l := range raw {
		if !listForm.MatchString(l) {
			t.Errorf("entry does not name both sides and a reason (`name<TAB>core: <shape|none><TAB>port: <terminals|none><TAB># reason`): %q", l)
		}
	}
	for _, bad := range []string{"abs", "abs\tcore: unary", "abs\tcore: unary\tport: LSTOP", "abs\tcore: unary\tport: LSTOP\t# "} {
		if listForm.MatchString(bad) {
			t.Errorf("the form accepts %q", bad)
		}
	}
	if !listForm.MatchString("abs\tcore: unary\tport: LSTOP\t# why") {
		t.Error("the form refuses a whole entry")
	}
}

// shapeTerminals is the correspondence of parse shapes to token types: niladic to FUNC0, unary to UNIOP or
// FUNC1 (toke.c's FUN1 or UNI, decided by the next token), list to LSTOP. It is a hypothesis, amended once:
// FUNC0OP is FUNC0 for a word that yields an op (toke.c:263 FUN0OP differs from :262 FUN0 only in the token
// and the lvalue it returns; both leave PL_expect at XOPERATOR), so __FILE__ and its kin are niladic. A
// block shape corresponds to nothing, and BLKLSTOP is deliberately not LSTOP: `any {...} @l` is the list
// form with a block first, which a list shape does not say.
var shapeTerminals = map[parse.Shape][]string{
	parse.ShapeNiladic: {"FUNC0", "FUNC0OP"},
	parse.ShapeUnary:   {"UNIOP", "FUNC1"},
	parse.ShapeList:    {"LSTOP"},
}

// CoreShapeDifferences lists every builtin the shapes and the classes disagree on, one line each naming both
// sides: `name<TAB>core: <shape or none><TAB>port: <terminals or none>`, sorted by name. A builtin differs when
// it has a shape and no builtin class, a class and no shape, or any class its shape does not correspond to.
func CoreShapeDifferences(shapes map[string]parse.Shape, classes []ClassDecl) []string {
	port := map[string][]string{}
	for _, d := range classes {
		if d.Key.Text != nil && slices.Contains(builtinTerminals, d.Terminal) && !slices.Contains(port[*d.Key.Text], d.Terminal) {
			port[*d.Key.Text] = append(port[*d.Key.Text], d.Terminal)
		}
	}
	names := map[string]bool{}
	for n := range shapes {
		names[n] = true
	}
	for n := range port {
		names[n] = true
	}
	var diffs []string
	for _, n := range slices.Sorted(maps.Keys(names)) {
		shape, hasShape := shapes[n]
		ts := slices.Sorted(slices.Values(port[n]))
		want := shapeTerminals[shape]
		if hasShape && len(ts) > 0 && !slices.ContainsFunc(ts, func(t string) bool { return !slices.Contains(want, t) }) {
			continue
		}
		core, got := "none", "none"
		if hasShape {
			core = shape.String()
		}
		if len(ts) > 0 {
			got = strings.Join(ts, "/")
		}
		diffs = append(diffs, fmt.Sprintf("%s\tcore: %s\tport: %s", n, core, got))
	}
	return diffs
}
