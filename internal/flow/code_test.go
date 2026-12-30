// ABOUTME: Real code against perl: the scalars around each statement of test files and modules are asked for, and each
// ABOUTME: value that perl has there while the tests run is one that the type allows. It needs PVM_FLOW_PERL.

//go:build unix

package flow

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
)

// TestCodeAgainstPerl takes the files that PVM_FLOW_FILES lists, one to a line, or some of those in T1_CORPUS and
// PERL5_CORPUS. A file is a test, or a module below the lib of its distribution, whose tests are run.
func TestCodeAgainstPerl(t *testing.T) {
	perls := os.Getenv("PVM_FLOW_PERL")
	if perls == "" {
		t.Skip("PVM_FLOW_PERL names no perl")
	}
	files := codeFiles(t)
	if len(files) == 0 {
		t.Skip("neither PVM_FLOW_FILES nor T1_CORPUS nor PERL5_CORPUS is set")
	}
	for _, perl := range strings.Split(perls, ":") {
		c := &checkout{t: t, perl: perl}
		out, err := exec.Command(perl, "-e", `print join "\n", @INC`).Output()
		if err != nil {
			t.Fatal(err)
		}
		c.inc = strings.Split(string(out), "\n")
		ran, silent := 0, map[string][]string{}
		for _, file := range files {
			narrow, n, why := c.against(file)
			if ran += n; n == 0 {
				silent[why] = append(silent[why], file)
			}
			if len(narrow) > 0 {
				t.Errorf("%s, %s:\n%s", file, perl, strings.Join(narrow, "\n"))
			}
		}
		none := 0
		for _, why := range slices.Sorted(maps.Keys(silent)) {
			none += len(silent[why])
			t.Logf("%d gave no answer: %s\n%s", len(silent[why]), why, strings.Join(silent[why], "\n"))
		}
		t.Logf("%s: %d answers over %d files; %d gave none", perl, ran, len(files), none)
		if 2*none > len(files) {
			t.Error("too few files run")
		}
	}
}

func codeFiles(t *testing.T) (files []string) {
	t.Helper()
	if list := os.Getenv("PVM_FLOW_FILES"); list != "" {
		b, err := os.ReadFile(list)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Fields(string(b))
	}
	for _, c := range []struct {
		root string
		wild []string
	}{
		{os.Getenv("T1_CORPUS"), []string{"*.t"}},
		{os.Getenv("PERL5_CORPUS"), []string{"t/op/*.t", "t/re/*.t", "cpan/*/t/*.t", "dist/*/t/*.t", "cpan/*/lib/*/*.pm", "dist/*/lib/*/*.pm"}},
	} {
		for _, w := range c.wild {
			all, _ := filepath.Glob(filepath.Join(c.root, w))
			for i := 0; c.root != "" && i < len(all); i += 1 + len(all)/8 {
				files = append(files, all[i])
			}
		}
	}
	return files
}

// checkout is a copy of the distribution that the last file was of, for its tests to run in.
type checkout struct {
	t        *testing.T
	perl     string
	inc      []string
	from     string
	top, dir string // of the copy, and in it of the distribution
}

// against puts probes into a copy of the file at path, runs it or the tests of it, and says what against does, and why
// where there was no answer.
func (c *checkout) against(path string) (narrow []string, ran int, why string) {
	t := c.t
	root := distribution(path)
	rel, _ := filepath.Rel(root, path)
	name, isModule := strings.CutPrefix(rel, "lib/")
	isModule = isModule && !strings.HasSuffix(rel, ".t")
	readAt := path
	if isModule { // the perl has its own
		i := slices.IndexFunc(c.inc, func(dir string) bool { _, err := os.Stat(filepath.Join(dir, name)); return err == nil })
		if i < 0 {
			return nil, 0, "this perl does not have the module"
		}
		readAt = filepath.Join(c.inc[i], name)
	}
	src, err := os.ReadFile(readAt)
	if err != nil {
		t.Fatal(err)
	}
	inc := load.INC{Default: c.inc}
	s, err := source.Parse(readAt, src, cache.LoadINC(src, inc), nil)
	if err != nil {
		return nil, 0, "it does not parse here"
	}
	var ask []Question
	scalarsAround(s.Root(), string(src), &ask)
	if len(ask) == 0 {
		return nil, 0, "it has nothing to ask for"
	}
	a, err := Analyze(readAt, src, cache, inc, ask...)
	if err != nil {
		t.Errorf("%s: %v", path, err)
		return nil, 0, "an error"
	}
	if a.GaveUp() {
		return nil, 0, "it was given up"
	}
	c.enter(root)
	copied := filepath.Join(c.dir, rel)
	runs := []string{copied}
	if isModule {
		copied = filepath.Join(c.dir, "probed", name)
		defer func() { _ = os.RemoveAll(filepath.Join(c.dir, "probed")) }()
		runs = c.testsOf(strings.ReplaceAll(strings.TrimSuffix(name, ".pm"), "/", "::"))
		if err := os.MkdirAll(filepath.Dir(copied), 0o700); err != nil {
			t.Fatal(err)
		}
	} else {
		defer func() { _ = os.WriteFile(copied, src, 0o600) }()
	}
	if !c.probed(copied, string(src), ask) {
		return nil, 0, "perl does not take it with the probes"
	}
	out := filepath.Join(c.dir, "probes.txt")
	_ = os.Remove(out)
	last := ""
	for _, file := range runs {
		last = c.run(file, out)
	}
	said, _ := os.ReadFile(out)
	narrow, ran = leftOut(t, a, string(src), ask, string(said))
	if len(runs) == 0 {
		return narrow, ran, "it has no tests"
	}
	first, _, _ := strings.Cut(strings.TrimSpace(last), "\n")
	return narrow, ran, "no probe was reached: " + strings.ReplaceAll(first[:min(len(first), 120)], c.top, "")
}

// testsOf is some tests of the distribution, first of all those that name module.
func (c *checkout) testsOf(module string) []string {
	var naming, others []string
	_ = filepath.WalkDir(filepath.Join(c.dir, "t"), func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".t") {
			if src, _ := os.ReadFile(path); bytes.Contains(src, []byte(module)) {
				naming = append(naming, path)
			} else {
				others = append(others, path)
			}
		}
		return nil
	})
	naming = append(naming, others...)
	return naming[:min(len(naming), 12)]
}

// distribution is the directory that a test expects to be run in.
func distribution(path string) string {
	for dir := filepath.Dir(path); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if up := filepath.Base(filepath.Dir(dir)); up == "cpan" || up == "dist" || up == "ext" {
			return dir
		} else if filepath.Base(dir) == "t" {
			return filepath.Dir(dir)
		} else if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "t", "test.pl")); err == nil && filepath.Base(dir) == "lib" { // perl's own
			return filepath.Dir(dir)
		}
	}
	return filepath.Dir(path)
}

// enter copies the distribution at root, with what perl's own tests look for beside them.
func (c *checkout) enter(root string) {
	if c.from == root {
		return
	}
	if c.top != "" {
		_ = os.RemoveAll(c.top)
	}
	c.from, c.top = root, c.t.TempDir()
	c.dir = c.top
	beside := func(from, to string, args ...string) {
		if out, err := exec.Command("cp", append(args, from+"/.", to)...).CombinedOutput(); err != nil {
			c.t.Fatalf("cp %s: %s", from, out)
		}
	}
	of := root
	if _, err := os.Stat(filepath.Join(root, "t", "test.pl")); err != nil || filepath.Base(filepath.Dir(root)) == "cpan" {
		of = filepath.Dir(filepath.Dir(root))
		c.dir = filepath.Join(c.top, "cpan", filepath.Base(root))
		if err := os.MkdirAll(c.dir, 0o700); err != nil {
			c.t.Fatal(err)
		}
		beside(root, c.dir, "-r")
	}
	if _, err := os.Stat(filepath.Join(of, "t", "test.pl")); err == nil {
		beside(filepath.Join(of, "t"), filepath.Join(c.top, "t"), "-r")
		for _, dir := range slices.Backward(c.inc) {
			if _, err := os.Stat(dir); err == nil {
				beside(dir, filepath.Join(c.top, "lib"), "-rsf")
			}
		}
	}
	if err := os.Mkdir(filepath.Join(c.top, "probe"), 0o700); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(c.top, "probe", "Probe.pm"), []byte(probes+"1;\n"), 0o600); err != nil {
		c.t.Fatal(err)
	}
}

var refused = regexp.MustCompile(`(?:Global symbol|syntax error|Can't redeclare|not allowed|Field \S+ is not accessible).*? at \S+ line (\d+)`)

// probed writes src to the file at path with a probe for each question, but for those on lines that perl refuses then.
func (c *checkout) probed(path, src string, ask []Question) bool {
	line := func(q Question) int { return 1 + strings.Count(src[:q.Byte], "\n") }
	out := map[int]bool{}
	for range 400 {
		var b strings.Builder
		at := 0
		for i, q := range ask {
			if !out[line(q)] {
				fmt.Fprintf(&b, "%sProbe::p(%d, scalar(do { %s })); ", src[at:q.Byte], i, q.Expr)
				at = q.Byte
			}
		}
		if err := os.WriteFile(path, []byte(b.String()+src[at:]), 0o600); err != nil {
			c.t.Fatal(err)
		}
		n := len(out)
		for _, m := range refused.FindAllStringSubmatch(c.run(path, "", "-c"), -1) {
			at, _ := strconv.Atoi(m[1])
			out[at] = true
		}
		if len(out) == n {
			return len(out) < len(ask)
		}
	}
	return false
}

// run runs file where its distribution is, with probes that write to out.
func (c *checkout) run(file, out string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if first, _, _ := bytes.Cut(must(os.ReadFile(file)), []byte("\n")); regexp.MustCompile(`^#!.*perl.*\s-\w*T`).Match(first) {
		args = append(args, "-T")
	}
	var said bytes.Buffer
	cmd := exec.CommandContext(ctx, c.perl, append(args, "-I"+filepath.Join(c.dir, "probed"), "-I"+filepath.Join(c.top, "probe"), "-MProbe", file)...)
	cmd.Dir, cmd.Env = c.dir, append(os.Environ(), "PROBES="+out)
	if _, err := os.Stat(filepath.Join(c.dir, "t", "test.pl")); err == nil && c.dir == c.top { // perl's own are run in there
		cmd.Dir = filepath.Join(c.dir, "t")
	}
	cmd.Stderr = &said
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	end := func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) } // it, and what it started
	cmd.Cancel, cmd.WaitDelay = end, time.Second
	if err := cmd.Start(); err != nil {
		c.t.Fatal(err)
	}
	_ = cmd.Wait() // a test may fail or die: what it had until then counts
	for late := time.Now().Add(10 * time.Second); end() == nil; time.Sleep(time.Millisecond) {
		if time.Now().After(late) {
			c.t.Fatalf("%s started something that does not end", file)
		}
	}
	return said.String()
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

// scalarOf finds what is asked for. A look through a reference would make what it leads to.
var (
	scalarOf   = regexp.MustCompile(`(?:^|[^\\$@%&\w>:])(\$[A-Za-z_]\w*(?:\[-?\d+\]|\{\w+\})?)([\[{]?)`)
	ofClass    = regexp.MustCompile(`^(?:class|field|method|ADJUST)\b|^\{(?s:.*)\bclass [A-Z]`)
	declaresIn = regexp.MustCompile(`\b(?:my|our|state|local)\b[^;=]*`)
)

// scalarsAround asks, before each statement below n, for some scalars that it or the one before it names.
func scalarsAround(n cst.SPPFNode, src string, ask *[]Question) {
	if n.Readings() != 1 {
		return
	}
	if n.Symbol() != "stmtseq" {
		for i := range n.Children(0) {
			scalarsAround(n.Child(0, i), src, ask)
		}
		return
	}
	var all []node
	for ; n.Readings() == 1 && rule(n, 0) == "stmtseq ::= stmtseq fullstmt"; n = n.Child(0, 0) {
		all = append(all, n.Child(0, 1))
	}
	before := ""
	for i, s := range slices.Backward(all) {
		text := src[s.Span().Start:s.Span().End]
		if ofClass.MatchString(text) { // a name that perl does not know there may crash it
			before = ""
			scalarsAround(s, src, ask)
			continue
		}
		if text != "" && (i < len(all)-1 || text[0] != '{') { // or it may be a hash after a statement
			var names []string
			for k, from := range []string{before, declaresIn.ReplaceAllString(text, "")} {
				for _, m := range scalarOf.FindAllStringSubmatch(from[:min(len(from), 400)], -1) {
					if m[2] == "" && !slices.Contains(names, m[1]) && len(names) < 2+2*k {
						names = append(names, m[1])
					}
				}
			}
			for _, name := range names {
				*ask = append(*ask, Question{Byte: s.Span().Start, Expr: name})
			}
		}
		before = text
		scalarsAround(s, src, ask)
	}
}
