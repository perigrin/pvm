// ABOUTME: Holds one build of psc to another over a list of files: what psc check, psc parse and the editor say of each.
// ABOUTME: Run by hand; usage: compare [-I DIR]... [-opt OPTION]... [-marks FILE] OLD NEW FILE|DIR..., or -record OUT PSC FILE|DIR...

// Command compare runs two builds of psc over the same files. OLD and NEW are each a psc, whose file must be named psc,
// or a record that -record wrote of one. For each file it prints
//
//   - `- REPORT`, a report of psc check that only OLD gives, and `+ REPORT`, one that only NEW gives;
//   - `~ REPORT`, one that NEW words otherwise, in the type found or the hint, with OLD's under it;
//   - `! FILE: ...`, with a checksum of the difference, for what else differs: hovers that are gone or are neither wider
//     nor narrower, definitions that are gone or are others, the outline, the reports as the editor is sent them, their
//     order, the tree of psc parse.
//
// It also prints how many places have a hover type that is narrower or wider in NEW, or a new hover or definition, which
// need no mark. The totals follow, with what was not compared, and the files past whose syntax error psc read nothing.
//
// FILE of -marks says why: a line as printed, a tab, and the reason, once for each time the line is printed. `false` is
// for what was wrong, and not for a `+`; `accepted by perigrin` is for any; `perl`, a tab, a program, a tab and one whole
// message of perl -w about it is for a `+`, and the program is run. compare exits 1 if psc failed on a file, or if a line
// that starts with a sign has no mark that holds, other than a ~ whose type is the same and whose hint is not gone; and
// 2 for a bad invocation.
package main

import (
	"cmp"
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"tamarou.com/pvm/internal/types"
)

// limit is how long one build may take over one file in one way.
const limit = 20 * time.Minute

// finding is what one build says of one file.
type finding struct {
	Path string // quoted, since a name may be no UTF-8
	Sum  uint32 // of the text
	// Failed is each way in which psc did not do what it does of any file: it crashed, or printed what cannot be read here.
	Failed []string
	// Reports is each report as psc check prints it, less the path, its hint after a newline.
	Reports []string
	Tree    uint32 // the checksum of what psc parse prints
	shown
}

// settings is what a record was made with, and is its first line.
type settings struct {
	Include, Options, Env []string
	Most                  int // places asked of in a file
}

// side is one of the two builds.
type side struct {
	psc    string
	with   settings
	record map[string]finding // in place of psc
	first  bool               // OLD, which is asked twice of a file with a syntax error
}

func main() {
	os.Exit(run(os.Stdout, os.Stderr, os.Args[1:]))
}

func run(w, errW io.Writer, args []string) int {
	fail := func(err error) int {
		fmt.Fprintf(errW, "compare: %v\n", err)
		return 2
	}
	var with settings
	for _, name := range []string{"PERL5LIB", "PVM_PERL_VERSION", "PVM_PERL_REGISTRY"} {
		with.Env = append(with.Env, name+"="+os.Getenv(name))
	}
	flags := flag.NewFlagSet("compare", flag.ContinueOnError)
	flags.SetOutput(errW)
	flags.Func("I", "a directory for psc's -I; repeatable", func(d string) error { with.Include = append(with.Include, "-I", d); return nil })
	flags.Func("opt", "an option for psc check and psc lsp, as --strict; repeatable", func(o string) error { with.Options = append(with.Options, o); return nil })
	marksFile := flags.String("marks", "", "the file of reasons")
	perl := flags.String("perl", "perl", "the perl that runs the programs of -marks")
	jobs := flags.Int("j", runtime.GOMAXPROCS(0), "how many files at once")
	record := flags.String("record", "", "write what the one PSC says to this file, compressed")
	places := flags.Int("places", 5, "how many differing places to show of each file, of those that need a mark and of the others")
	flags.IntVar(&with.Most, "most", 10000, "how many places of a file to ask of; psc walks the file for each, so all of one of 500 KB take an hour")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	builds := 2
	if *record != "" {
		builds = 1
	}
	if flags.NArg() <= builds {
		return fail(errors.New("usage: compare [flags] OLD NEW FILE|DIR..., or compare -record OUT PSC FILE|DIR..."))
	}
	var sides []side
	for i, name := range flags.Args()[:builds] {
		s, err := openSide(name, with)
		if err != nil {
			return fail(err)
		}
		s.first = i == 0
		sides = append(sides, s)
	}
	files, err := perlFiles(flags.Args()[builds:])
	if err != nil {
		return fail(err)
	}
	if len(files) == 0 {
		return fail(errors.New("no .pl, .pm or .t file there"))
	}
	m := &marks{of: map[string][]mark{}}
	if *marksFile != "" {
		text, err := os.ReadFile(*marksFile)
		if err != nil {
			return fail(err)
		}
		if m, err = parseMarks(string(text)); err != nil {
			return fail(fmt.Errorf("%s: %w", *marksFile, err))
		}
	}

	found, again, err := findAll(sides, files, max(1, *jobs))
	if err != nil {
		return fail(err)
	}
	if *record != "" {
		if err := writeRecord(*record, with, found); err != nil {
			return fail(err)
		}
		gaveUp(w, files, found, again)
		return failures(w, files, found)
	}
	status := compareAll(w, sides, files, found, m, *perl, with.Most, *places)
	gaveUp(w, files, found, again)
	return status
}

// openSide is the build name names: a psc, or a record made with the same settings.
func openSide(name string, with settings) (side, error) {
	if !strings.HasSuffix(name, ".gz") {
		path, err := filepath.Abs(name) // so that it is found without a slash too
		if err == nil && strings.TrimSuffix(filepath.Base(path), ".exe") != "psc" {
			err = fmt.Errorf("%s is not named psc, by which a build knows that it is one", name)
		}
		return side{psc: path, with: with}, err
	}
	f, err := os.Open(name)
	if err != nil {
		return side{}, err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return side{}, fmt.Errorf("%s: %w", name, err)
	}
	dec := json.NewDecoder(z)
	var made settings
	if err := dec.Decode(&made); err != nil {
		return side{}, fmt.Errorf("%s: %w", name, err)
	}
	if !reflect.DeepEqual(made, with) {
		return side{}, fmt.Errorf("%s was made with %+v, and this is %+v", name, made, with)
	}
	s := side{record: map[string]finding{}}
	for {
		var f finding
		if err := dec.Decode(&f); err == io.EOF {
			return s, nil
		} else if err != nil {
			return side{}, fmt.Errorf("%s: %w", name, err)
		}
		s.record[f.Path] = f
	}
}

func writeRecord(name string, with settings, found [][]finding) (err error) {
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	z := gzip.NewWriter(f)
	enc := json.NewEncoder(z)
	err = enc.Encode(with)
	for _, one := range found {
		err = errors.Join(err, enc.Encode(one[0]))
	}
	return errors.Join(err, z.Close())
}

// perlFiles is each file of args, and each .pl, .pm and .t under a directory of args.
func perlFiles(args []string) ([]string, error) {
	var files []string
	for _, arg := range args {
		err := filepath.WalkDir(arg, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && (path == arg || slices.Contains([]string{".pl", ".pm", ".t"}, strings.ToLower(filepath.Ext(path)))) {
				files = append(files, path)
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// tries is how often a file is asked of again, alone, where psc gave up reading past its syntax error.
const tries = 3

// findAll is what each of sides says of each of files, jobs files at a time, and of how many each was asked again.
func findAll(sides []side, files []string, jobs int) ([][]finding, []int, error) {
	found := make([][]finding, len(files))
	errs := make([]error, jobs)
	next := make(chan int)
	stop := make(chan struct{})
	var once sync.Once
	var wg sync.WaitGroup
	for j := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			editors := make([]*editor, len(sides))
			defer func() {
				for _, e := range editors {
					e.close()
				}
			}()
			for i := range next {
				for k, s := range sides {
					f, err := s.find(&editors[k], files[i])
					if err != nil {
						errs[j] = fmt.Errorf("%s: %w", files[i], err)
						once.Do(func() { close(stop) })
						return
					}
					found[i] = append(found[i], f)
				}
			}
		}()
	}
feed:
	for i := range files {
		select {
		case next <- i:
		case <-stop:
			break feed
		}
	}
	close(next)
	wg.Wait()
	again := make([]int, len(sides))
	if err := errors.Join(errs...); err != nil {
		return nil, nil, err
	}
	for k, s := range sides {
		var e *editor
		for i, path := range files {
			if s.psc == "" || !found[i][k].gaveUp() || len(found[i][k].Failed) > 0 {
				continue
			}
			again[k]++
			for try := 0; try < tries && found[i][k].gaveUp(); try++ {
				f, err := s.find(&e, path)
				if err != nil {
					e.close()
					return nil, nil, fmt.Errorf("%s: %w", path, err)
				}
				found[i][k] = f
			}
		}
		e.close()
	}
	return found, again, nil
}

// gaveUp prints of each side which of files it gave up reading past their syntax error, and how many it was asked again.
func gaveUp(w io.Writer, files []string, found [][]finding, again []int) {
	for k, n := range again {
		var still []string
		for i, path := range files {
			if found[i][k].gaveUp() {
				still = append(still, "\n  "+path)
			}
		}
		fmt.Fprintf(w, "%s: %d files asked again, alone; %d not read past their syntax error%s\n", []string{"OLD", "NEW"}[k], n, len(still), strings.Join(still, ""))
	}
}

// gaveUp is whether psc read nothing past a syntax error, as it does when its time is over.
func (f finding) gaveUp() bool {
	return slices.ContainsFunc(f.Reports, func(r string) bool { return strings.Contains(r, unread) }) || f.shown.gaveUp()
}

// find is what s says of the file at path. e is the language server that s has running, nil for none yet.
func (s side) find(e **editor, path string) (finding, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return finding{}, err
	}
	f := finding{Path: strconv.Quote(path), Sum: crc32.ChecksumIEEE(src)}
	if s.psc == "" {
		was, ok := s.record[f.Path]
		if !ok || was.Sum != f.Sum {
			return finding{}, errors.New("the record is not of this file as it is now")
		}
		return was, nil
	}
	if err := f.check(s.psc, slices.Concat(s.with.Include, s.with.Options), path); err != nil {
		return finding{}, err
	}
	refused, err := f.parse(s.psc, s.with.Include, path)
	if err != nil {
		return finding{}, err
	}
	text := plain(src)
	ask := func() (shown, bool) {
		if *e == nil {
			*e, err = startEditor(s.psc, slices.Concat(s.with.Include, s.with.Options))
		}
		var got shown
		if err == nil {
			got, err = (*e).ask(path, text, refused, s.with.Most)
		}
		if err != nil {
			f.Failed = append(f.Failed, "psc lsp: "+err.Error())
			(*e).close()
			*e = nil
			return shown{}, false
		}
		return got, true
	}
	got, ok := ask()
	f.shown = got
	if ok && refused && s.first {
		// Past a syntax error psc reads for a limited time, so that two runs may differ.
		if again, ok := ask(); ok && got.gaveUp() && !again.gaveUp() {
			f.shown = again
		} else if ok && got.gaveUp() == again.gaveUp() {
			f.agree(again)
		}
	}
	return f, nil
}

// output is what psc prints on stderr for args, and its exit status, -1 where a signal ended it. What it prints on stdout
// goes to out: the tree of a file of 500 KB can take 6 GB.
func output(out io.Writer, psc string, args ...string) (stderr string, status int, err error) {
	cmd := exec.Command(psc, args...)
	var errOut strings.Builder
	cmd.Stdout, cmd.Stderr = out, &errOut
	if err := cmd.Start(); err != nil {
		return "", 0, err
	}
	timer := time.AfterFunc(limit, func() { _ = cmd.Process.Kill() })
	defer timer.Stop()
	err = cmd.Wait()
	if exit := new(exec.ExitError); err != nil && !errors.As(err, &exit) {
		return "", 0, err
	}
	return errOut.String(), cmd.ProcessState.ExitCode(), nil
}

// reportShape is a report as psc check prints it, less its path: line, column, severity, message and code.
var reportShape = regexp.MustCompile(`^(?:.*?:)?(\d+:\d+): (error|warning|info): (.+) (\[[a-z_-]+\])$`)

// saidSo is how a command that has printed an error or a warning ends.
const saidSo = "Error: diagnostics found"

// check takes in what psc check reports of the file at path.
func (f *finding) check(psc string, args []string, path string) error {
	var out strings.Builder
	errOut, status, err := output(&out, psc, slices.Concat([]string{"check"}, args, []string{path})...)
	if err != nil {
		return err
	}
	var odd []string
	f.Reports, odd = parseReports(out.String()+errOut, path)
	if len(odd) > 0 {
		f.Failed = append(f.Failed, fmt.Sprintf("psc check printed %d lines that are no report, the first %q", len(odd), odd[0]))
	}
	fails := slices.ContainsFunc(f.Reports, func(r string) bool { return !strings.HasPrefix(kind(r), "info ") })
	if fails && (status != 1 || !strings.Contains(errOut, saidSo)) || !fails && status != 0 {
		f.Failed = append(f.Failed, fmt.Sprintf("psc check ended with status %d after %d reports", status, len(f.Reports)))
	}
	return nil
}

// parseReports is the reports in out, what psc check printed of the file at path, and the lines that are neither those nor
// what it prints of any file.
func parseReports(out, path string) (reports, odd []string) {
	for _, line := range strings.Split(out, "\n") {
		// A name that has a control character or is no UTF-8 is printed otherwise than it is, and stays on the report.
		r := strings.TrimPrefix(line, path+":")
		switch {
		case strings.HasPrefix(line, "  hint: ") && len(reports) > 0:
			reports[len(reports)-1] += "\n" + line
		case strings.HasPrefix(line, "  "), strings.TrimSpace(line) == "", strings.HasPrefix(line, "psc: note: "), strings.HasSuffix(line, saidSo):
		case reportShape.MatchString(r):
			reports = append(reports, r)
		default:
			odd = append(odd, line)
		}
	}
	return reports, odd
}

// parse takes in the tree that psc parse prints of the file at path, and is whether it refused the file.
func (f *finding) parse(psc string, args []string, path string) (refused bool, err error) {
	tree := crc32.NewIEEE()
	errOut, status, err := output(tree, psc, slices.Concat([]string{"parse"}, args, []string{path})...)
	f.Tree = tree.Sum32()
	refused = status == 1 && strings.Contains(errOut, saidSo)
	if status != 0 && !refused {
		first, _, _ := strings.Cut(strings.TrimSpace(errOut), "\n")
		f.Failed = append(f.Failed, fmt.Sprintf("psc parse ended with status %d: %s", status, first))
	}
	return refused, err
}

// kind is a report's severity and code, `error [type-mismatch]`.
func kind(report string) string {
	head, _, _ := strings.Cut(report, "\n")
	m := reportShape.FindStringSubmatch(head)
	return m[2] + " " + m[4]
}

// got is the type a report says was found.
var got = regexp.MustCompile(`, got [A-Za-z|0-9]+`)

// unworded is a report less what two may differ in and be one: the type found, and the hint.
func unworded(report string) string {
	head, _, _ := strings.Cut(report, "\n")
	return got.ReplaceAllString(head, "")
}

// diffReports is the reports only a holds, those only b holds, and each pair that the two word differently, by kind.
func diffReports(a, b []string) (lost, added []string, reworded [][2]string) {
	a, b = slices.Clone(a), slices.Clone(b)
	take := func(same func(x, y string) bool, found func(x, y string)) {
		b = slices.DeleteFunc(b, func(y string) bool {
			i := slices.IndexFunc(a, func(x string) bool { return same(x, y) })
			if i < 0 {
				return false
			}
			found(a[i], y)
			a = slices.Delete(a, i, i+1)
			return true
		})
	}
	take(func(x, y string) bool { return x == y }, func(x, y string) {})
	take(func(x, y string) bool { return unworded(x) == unworded(y) }, func(x, y string) { reworded = append(reworded, [2]string{x, y}) })
	byKind := func(x, y string) int { return cmp.Compare(kind(x), kind(y)) }
	slices.SortStableFunc(a, byKind)
	slices.SortStableFunc(b, byKind)
	slices.SortStableFunc(reworded, func(x, y [2]string) int { return byKind(x[1], y[1]) })
	return a, b, reworded
}

// The ways a hover type or a definition may differ, in the order they are printed.
var ways = []string{"narrower", "wider", "neither", "another", "gone", "new"}

// way is how the hover type now differs from was, "" where it does not: "gone" and "new" where only one is a type.
func way(was, now string) string {
	switch {
	case was == now:
		return ""
	case now == "":
		return "gone"
	case was == "":
		return "new"
	}
	a, okA := typeOf(was)
	b, okB := typeOf(now)
	switch {
	case okA && okB && a == b:
		return ""
	case okA && okB && a&b == b:
		return "narrower"
	case okA && okB && a&b == a:
		return "wider"
	}
	return "neither"
}

// typeOf is the type s names, `Undef|Int`.
func typeOf(s string) (types.Type, bool) {
	t := types.Unknown
	for _, name := range strings.Split(s, "|") {
		one, err := types.FromName(name)
		if err != nil {
			return t, false
		}
		t |= one
	}
	return t, true
}

// failures prints each way in which a build failed, and is the exit status.
func failures(w io.Writer, files []string, found [][]finding) int {
	status := 0
	for i, path := range files {
		for k, f := range found[i] {
			for _, why := range f.Failed {
				fmt.Fprintf(w, "failed: %s: %s: %s\n", path, []string{"OLD", "NEW"}[k], why)
				status = 1
			}
		}
	}
	return status
}

// tally counts the lines of one kind.
type tally struct{ lost, added, reworded, unmarked int }

// compareAll prints how the two findings of each of files differ, and is the exit status.
func compareAll(w io.Writer, sides []side, files []string, found [][]finding, m *marks, perl string, most, show int) int {
	status := failures(w, files, found)
	totals := map[string]tally{}
	hovers, definitions := map[string]int{}, map[string]int{}
	asked, skipped, unsettled, others := 0, 0, 0, 0
	for i, path := range files {
		old, now := found[i][0], found[i][1]
		src, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(w, "failed: %v\n", err)
			return 2
		}
		// line prints one that needs a mark, and is 1 if none holds.
		line := func(text string) int {
			why := m.holds(text, perl)
			fmt.Fprintf(w, "%s  (%s)\n", text, why.said)
			if why.ok {
				return 0
			}
			return 1
		}
		hint := func(r string) {
			if _, hint, ok := strings.Cut(r, "\n"); ok {
				fmt.Fprintln(w, hint)
			}
		}
		// other prints what else differs, with a checksum of the difference, so that a mark is for no other.
		other := func(difference, format string, args ...any) {
			others += line(fmt.Sprintf("! %s: %s, %08x", path, fmt.Sprintf(format, args...), crc32.ChecksumIEEE([]byte(difference))))
		}

		lost, added, reworded := diffReports(old.Reports, now.Reports)
		for _, r := range lost {
			head, _, _ := strings.Cut(r, "\n")
			n := totals[kind(r)]
			n.lost++
			n.unmarked += line("- " + path + ":" + head)
			totals[kind(r)] = n
			hint(r)
		}
		for _, r := range added {
			head, _, _ := strings.Cut(r, "\n")
			n := totals[kind(r)]
			n.added++
			n.unmarked += line("+ " + path + ":" + head)
			totals[kind(r)] = n
			hint(r)
		}
		for _, pair := range reworded {
			was, r := pair[0], pair[1]
			head, hintNow, _ := strings.Cut(r, "\n")
			headWas, hintWas, _ := strings.Cut(was, "\n")
			n := totals[kind(r)]
			n.reworded++
			if head != headWas || hintWas != "" && hintNow == "" {
				n.unmarked += line("~ " + path + ":" + head)
			} else {
				fmt.Fprintf(w, "~ %s:%s\n", path, head)
			}
			totals[kind(r)] = n
			hint(r)
			fmt.Fprintln(w, "  was: "+strings.ReplaceAll(was, "\n", "\n  "))
		}
		if old.Tree != now.Tree {
			other(fmt.Sprint(old.Tree, now.Tree), "psc parse prints another tree")
		}
		if old.Sent == nil || now.Sent == nil { // the editor failed, which is said above
			continue
		}

		text := plain(src)
		places, left := placesOf(text, most)
		if len(old.Hover) != len(places) || len(now.Hover) != len(places) {
			fmt.Fprintf(w, "failed: the record of %s is by another compare, which asked of other places\n", path)
			return 2
		}
		asked, skipped = asked+len(places), skipped+left
		if left > 0 {
			fmt.Fprintf(w, "  %s: %d places asked of, %d not\n", path, len(places), left)
		}
		here, defined := map[string]int{}, map[string]int{}
		apart := map[string]string{}
		var graver, rest []string // those a mark is needed for, and the others
		differs := func(p place, what, how, was, is string) {
			one := fmt.Sprintf("    %d:%d: %s: %s of %q: %s, now %s\n", p.line+1, p.col+1, how, what, text[p.start:p.end], cmp.Or(was, "none"), cmp.Or(is, "none"))
			apart[what+how] += one
			to := &rest
			if how == "gone" || how == "another" || how == "neither" {
				to = &graver
			}
			if len(*to) < show {
				*to = append(*to, one)
			}
		}
		for j, p := range places {
			was, is := old.Hover[j], now.Hover[j]
			if was == unsure || is == unsure {
				unsettled++
			} else if how := way(was, is); how != "" {
				here[how]++
				hovers[how]++
				differs(p, "hover", how, was, is)
			}
			was, is = old.Definition[j], now.Definition[j]
			if was == unsure || is == unsure {
				unsettled++
			} else if was != is {
				how := "another"
				if is == "" {
					how = "gone"
				} else if was == "" {
					how = "new"
				}
				defined[how]++
				definitions[how]++
				differs(p, "definition", how, was, is)
			}
		}
		if n := here["gone"]; n > 0 {
			other(apart["hovergone"], "the hover is gone at %d places", n)
		}
		if n := here["neither"]; n > 0 {
			other(apart["hoverneither"], "the hover is neither wider nor narrower at %d places", n)
		}
		if n := defined["gone"]; n > 0 {
			other(apart["definitiongone"], "the definition is gone at %d places", n)
		}
		if n := defined["another"]; n > 0 {
			other(apart["definitionanother"], "the definition is another at %d places", n)
		}
		if len(graver)+len(rest) > 0 {
			fmt.Fprintf(w, "  %s: hover: %s; definition: %s\n%s", path, count(here), count(defined), strings.Join(append(graver, rest...), ""))
		}
		type list struct {
			what     string
			was, now []string
		}
		lists := []list{{"the outline", old.Outline, now.Outline}, {"the editor's reports", old.Sent, now.Sent},
			{"the order of the reports", inOrder(old.Reports, now.Reports), inOrder(now.Reports, old.Reports)}}
		for _, c := range lists {
			if slices.Equal(c.was, []string{unsure}) || slices.Equal(c.now, []string{unsure}) {
				unsettled++
			} else if !slices.Equal(c.was, c.now) {
				other(fmt.Sprintf("%q %q", c.was, c.now), "%s: another", c.what)
				j := 0
				for j < min(len(c.was), len(c.now)) && c.was[j] == c.now[j] {
					j++
				}
				at := func(l []string) string { return strings.Join(l[min(j, len(l)):min(j+1, len(l))], "") }
				fmt.Fprintf(w, "    %d, now %d; the first apart: %s, now %s\n", len(c.was), len(c.now), cmp.Or(at(c.was), "none"), cmp.Or(at(c.now), "none"))
			}
		}
	}

	fmt.Fprintf(w, "\n%d files\n", len(files))
	for _, k := range slices.Sorted(maps.Keys(totals)) {
		n := totals[k]
		others += n.unmarked
		fmt.Fprintf(w, "%s: %d lost, %d added, %d reworded, %d without a mark that holds\n", k, n.lost, n.added, n.reworded, n.unmarked)
	}
	fmt.Fprintf(w, "hover: %s\n", count(hovers))
	fmt.Fprintf(w, "definition: %s\n", count(definitions))
	fmt.Fprintf(w, "places: %d asked of, %d not, the most asked of in a file being %d\n", asked, skipped, most)
	for i, s := range sides {
		if n := len(s.record) - len(files); s.record != nil && n > 0 {
			fmt.Fprintf(w, "%d files of %s's record were not asked for\n", n, []string{"OLD", "NEW"}[i])
		}
	}
	fmt.Fprintf(w, "not compared: %d answers of files with a syntax error, where OLD does not agree with itself; psc analyze and psc fmt; "+
		"psc check of a directory, with --verbose, and its note on @INC; the editor after an edit; how long anything takes\n", unsettled)
	stale := m.stale()
	for _, line := range stale {
		fmt.Fprintf(w, "a mark of what is not printed, or not that often: %s\n", line)
	}
	if others > 0 || len(stale) > 0 {
		fmt.Fprintf(w, "%d lines without a mark that holds\n", others)
		return 1
	}
	return status
}

// inOrder is those of reports that others has too, less what two may differ in and be one.
func inOrder(reports, others []string) []string {
	left := map[string]int{}
	for _, r := range others {
		left[unworded(r)]++
	}
	var out []string
	for _, r := range reports {
		if r = unworded(r); left[r] > 0 {
			left[r]--
			out = append(out, r)
		}
	}
	return out
}

// count is n by way: "3 narrower, 1 gone", or "no difference".
func count(n map[string]int) string {
	var out []string
	for _, way := range ways {
		if n[way] > 0 {
			out = append(out, fmt.Sprintf("%d %s", n[way], way))
		}
	}
	return cmp.Or(strings.Join(out, ", "), "no difference")
}
