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
		out, err := exec.Command(perl, "-e", `print join "\n", $], @INC`).Output()
		if err != nil {
			t.Fatal(err)
		}
		said := strings.Split(string(out), "\n")
		c.version, c.inc = said[0], said[1:]
		ran, silent := 0, map[string]int{}
		for _, file := range files {
			narrow, n, why := c.against(file)
			if ran += n; n == 0 {
				silent[why]++
				t.Logf("no answer: %s: %s", file, why) // at once, as a run may be cut off
			}
			if len(narrow) > 0 {
				t.Errorf("%s, %s:\n%s", file, perl, strings.Join(narrow, "\n"))
			}
		}
		none := 0
		for _, why := range slices.Sorted(maps.Keys(silent)) {
			none += silent[why]
			t.Logf("%d gave no answer: %s", silent[why], why)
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
	version  string // its $]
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
	name, readAt := moduleIn(path, rel), path
	isModule := false
	if name != "" { // the perl has its own, but not of one that only tests use
		i := slices.IndexFunc(c.inc, func(dir string) bool { _, err := os.Stat(filepath.Join(dir, name)); return err == nil })
		if isModule = i >= 0; isModule {
			readAt = filepath.Join(c.inc[i], name)
		} else if strings.HasPrefix(rel, "lib/") {
			return nil, 0, "this perl does not have the module"
		}
	}
	src, err := os.ReadFile(readAt)
	if err != nil {
		t.Fatal(err)
	}
	c.enter(root)
	copied := filepath.Join(c.dir, rel)
	inc := load.INC{Default: c.inc, Known: true, Version: c.version}
	inc.Cwd, inc.PERL5LIB = c.where(copied)
	s, err := source.Parse(readAt, src, cache.LoadINC(src, inc), nil)
	if err != nil {
		first, _, _ := strings.Cut(err.Error(), "\n")
		return nil, 0, "it does not parse here: " + strings.ReplaceAll(first, readAt, "")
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
	runs := []string{copied}
	if isModule {
		copied = filepath.Join(c.dir, "probed", name)
		defer func() { _ = os.RemoveAll(filepath.Join(c.dir, "probed")) }()
		if err := os.MkdirAll(filepath.Dir(copied), 0o700); err != nil {
			t.Fatal(err)
		}
	} else {
		defer func() { _ = os.WriteFile(copied, src, 0o600) }()
	}
	if isModule { // many tests look in these alone
		for _, lib := range slices.Compact([]string{filepath.Join(c.top, "lib"), filepath.Join(c.dir, "lib")}) {
			defer c.instead(filepath.Join(lib, name), copied)()
		}
	}
	if name != "" {
		runs = c.testsOf(strings.ReplaceAll(strings.TrimSuffix(name, ".pm"), "/", "::"), strings.TrimSuffix(rel, ".pm")+".t", filepath.Join(filepath.Dir(rel), "t", strings.TrimSuffix(filepath.Base(rel), ".pm")+".t"))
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
	first := strings.TrimSpace(says.FindString(last))
	return narrow, ran, "no probe was reached: " + strings.ReplaceAll(first[:min(len(first), 120)], c.top, "")
}

var packageIn = regexp.MustCompile(`(?m)^\s*package\s+([\w:]+)`)

// moduleIn is the file that a program loads the module at path by, or "" for a test. rel is where it is in its distribution,
// which may keep it at the top or below another directory than lib.
func moduleIn(path, rel string) string {
	if !strings.HasSuffix(rel, ".pm") {
		return ""
	}
	if name, ok := strings.CutPrefix(rel, "lib/"); ok {
		return name
	}
	for _, m := range packageIn.FindAllSubmatch(must(os.ReadFile(path)), -1) {
		if name := strings.ReplaceAll(string(m[1]), "::", "/") + ".pm"; filepath.Base(name) == filepath.Base(rel) {
			return name
		}
	}
	return filepath.Base(rel)
}

// instead puts a link to what is at to in the place of the file at path, if its directory is there, and gives what undoes it.
func (c *checkout) instead(path, to string) func() {
	was := path + ".was"
	moved := os.Rename(path, was) == nil
	linked := os.Symlink(to, path) == nil
	return func() {
		if linked {
			_ = os.Remove(path)
		}
		if moved {
			_ = os.Rename(was, path)
		}
	}
}

// testsOf is some tests of the distribution, first of all own, which stand beside the module, and those that name it. Where
// it has none, they are those of perl's own that name it.
func (c *checkout) testsOf(module string, own ...string) []string {
	var naming, others []string
	find := func(dir string) {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && strings.HasPrefix(path, c.top+"/t/") && slices.Contains([]string{"benchmark", "bigmem", "perf", "porting"}, d.Name()) {
				return fs.SkipDir // these take long, or are about the source of perl
			}
			if err == nil && !d.IsDir() && strings.HasSuffix(path, ".t") {
				if src, _ := os.ReadFile(path); slices.Contains(own, strings.TrimPrefix(path, c.dir+"/")) {
					naming = slices.Insert(naming, 0, path)
				} else if bytes.Contains(src, []byte(module)) {
					naming = append(naming, path)
				} else {
					others = append(others, path)
				}
			}
			return nil
		})
	}
	if c.dir != c.top {
		find(c.dir)
	}
	if len(naming)+len(others) == 0 {
		find(filepath.Join(c.top, "lib"))
		find(filepath.Join(c.top, "t"))
		others = nil // these are about everything
	}
	naming = append(naming, others...)
	return naming[:min(len(naming), 12)]
}

// distribution is the directory that a test expects to be run in.
func distribution(path string) string {
	for dir := filepath.Dir(path); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if up := filepath.Base(filepath.Dir(dir)); up == "cpan" || up == "dist" || up == "ext" {
			return dir
		} else if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "t", "test.pl")); err == nil { // perl's own
			return filepath.Dir(dir)
		}
	}
	for dir := filepath.Dir(path); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if filepath.Base(dir) == "t" {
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
		beside(filepath.Join(of, "lib"), filepath.Join(c.top, "lib"), "-r") // the tests of perl's own modules
		for _, dir := range slices.Backward(c.inc) {
			if _, err := os.Stat(dir); err == nil {
				beside(dir, filepath.Join(c.top, "lib"), "-rsf")
			}
		}
		for _, dir := range c.inc { // a test that takes itself for one of perl's looks for all modules there
			if _, err := os.Stat(dir); err == nil {
				beside(dir, filepath.Join(c.dir, "lib"), "-rsn")
			}
		}
		all, _ := os.ReadDir(of)
		for _, e := range all { // perl's own tests read its source too
			_ = os.Symlink(filepath.Join(of, e.Name()), filepath.Join(c.top, e.Name())) // but for what is there by now
		}
	}
	if err := os.Mkdir(filepath.Join(c.top, "probe"), 0o700); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(c.top, "probe", "Probe.pm"), []byte("sub Probe::p {} "+probes+"1;\n"), 0o600); err != nil {
		c.t.Fatal(err)
	}
}

// says finds why a test did nothing: that it is skipped, or else the first line that is not of what it passed.
var says = regexp.MustCompile(`(?m)^1\.\.0.*|^(?:[^\do\n].*|o[^k].*)`)

var refused = regexp.MustCompile(`(?:Global symbol|syntax error|Can't redeclare|not allowed|Field \S+ is not accessible|is not imported).*? at \S+ line (\d+)`)

// renumbers is a comment by which perl counts the lines from another one on.
var renumbers = regexp.MustCompile(`(?m)^#[ \t]*line[ \t]+\d.*`)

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
		write := func(text string) {
			if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
				c.t.Fatal(err)
			}
		}
		b.WriteString(src[at:])
		write(renumbers.ReplaceAllString(b.String(), "#"))
		n := len(out)
		for _, m := range refused.FindAllStringSubmatch(c.run(path, "", "-c"), -1) {
			at, _ := strconv.Atoi(m[1])
			out[at] = true
		}
		if len(out) == n {
			write(b.String())
			return at > 0
		}
	}
	return false
}

// where is the directory that file is run in, and PERL5LIB, if perl's own harness sets it.
func (c *checkout) where(file string) (dir string, lib []string) {
	dir = c.dir
	if _, err := os.Stat(filepath.Join(c.top, "t", "test.pl")); err == nil && !strings.HasPrefix(file, c.top+"/cpan/") { // perl's own are run in there
		dir = filepath.Join(c.top, "t")
	}
	if filepath.Base(filepath.Dir(c.from)) != "cpan" {
		lib = []string{filepath.Join(c.top, "t"), filepath.Join(c.top, "lib")}
	}
	return dir, lib
}

// run runs file where its distribution is, with probes that write to out.
func (c *checkout) run(file, out string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if taint := regexp.MustCompile(`^#!.*perl.*\s-\w*([tT])`).FindSubmatch(must(os.ReadFile(file))); taint != nil {
		args = append(args, "-"+string(taint[1]))
	}
	var said bytes.Buffer
	cmd := exec.CommandContext(ctx, c.perl, append(args, "-I"+filepath.Join(c.dir, "probed"), "-I"+filepath.Join(c.top, "probe"), "-MProbe", file)...)
	dir, lib := c.where(file)
	cmd.Dir, cmd.Env = dir, append(os.Environ(), "PROBES="+out)
	if lib != nil {
		cmd.Env = append(cmd.Env, "PERL_CORE=1", "PERL5LIB="+strings.Join(lib, ":"))
	}
	cmd.Stdout, cmd.Stderr = &said, &said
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
	scalarOf   = regexp.MustCompile(`(?:^|[^\\$@%&\w>:])(\$(?:::)?[A-Za-z_]\w*(?:::\w+)*(?:\[-?\d+\]|\{\w+\})?)([\[{]?)`)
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
