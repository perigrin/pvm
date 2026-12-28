// ABOUTME: Holds one build of psc to another: over a list of files, the reports only one gives and the bytes whose hover differs.
// ABOUTME: Run by hand; usage: compare [-I DIR]... [-marks FILE] [-perl PERL] [-j N] OLD NEW FILE|DIR..., or -record OUT PSC FILE|DIR...

// Command compare runs two builds of psc over the same files. OLD and NEW are each a psc, whose file must be named psc,
// or a record that -record wrote of one. For each file it prints a line `- REPORT` for each report that only OLD gives and
// `+ REPORT` for one that only NEW gives, sorted by kind, `~ REPORT` where NEW words OLD's report otherwise, and how many
// bytes have a hover type that is narrower, wider or neither in NEW, or that only one has. The totals by kind follow.
//
// FILE of -marks says why a report was lost or added: the line as printed, a tab, and the reason. `false` is one that was
// wrong, and is for a lost one alone; `accepted by perigrin` is for either; `perl`, a tab, a program, a tab and a part of
// what perl -w says of it is for an added one, and the program is run. compare exits 1 if a report lost or added has no
// mark, or a mark does not hold; 2 for a bad invocation.
package main

import (
	"bufio"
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
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"tamarou.com/pvm/internal/types"
)

// limit is how long one build may take over one file.
const limit = 10 * time.Minute

// mostPlaces is how many places of a file are asked of. psc walks the file for each, so all of a file of 500 KB take
// minutes.
// shortcut: of a longer file only every so many places are held; raise it once an answer costs no walk.
const mostPlaces = 20000

// finding is what one build says of one file.
type finding struct {
	Path string
	Sum  uint32 // of the text
	// Reports is each report as psc check prints it, less the path, its hint after a newline.
	Reports []string
	// Hover is the type an editor shows on each of places, "" for none; nil where the file has a syntax error, past which
	// psc reads for a limited time, so that two runs may differ.
	Hover []string
}

// side is one of the two builds.
type side struct {
	psc    string
	record map[string]finding // in place of psc
}

func main() {
	os.Exit(run(os.Stdout, os.Stderr, os.Args[1:]))
}

func run(w, errW io.Writer, args []string) int {
	fail := func(err error) int {
		fmt.Fprintf(errW, "compare: %v\n", err)
		return 2
	}
	var include []string
	flags := flag.NewFlagSet("compare", flag.ContinueOnError)
	flags.SetOutput(errW)
	flags.Func("I", "a directory for psc's -I; repeatable", func(d string) error { include = append(include, "-I", d); return nil })
	marksFile := flags.String("marks", "", "the file of reasons")
	perl := flags.String("perl", "perl", "the perl that runs the programs of -marks")
	jobs := flags.Int("j", runtime.GOMAXPROCS(0), "how many files at once")
	record := flags.String("record", "", "write what the one PSC says to this file, compressed")
	places := flags.Int("places", 5, "how many differing hovers to show of each file")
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
	for _, name := range flags.Args()[:builds] {
		s, err := openSide(name)
		if err != nil {
			return fail(err)
		}
		sides = append(sides, s)
	}
	files, err := perlFiles(flags.Args()[builds:])
	if err != nil {
		return fail(err)
	}
	var m *marks
	if *marksFile != "" {
		text, err := os.ReadFile(*marksFile)
		if err != nil {
			return fail(err)
		}
		if m, err = parseMarks(string(text)); err != nil {
			return fail(fmt.Errorf("%s: %w", *marksFile, err))
		}
	}

	found, err := findAll(sides, include, files, max(1, *jobs))
	if err != nil {
		return fail(err)
	}
	if *record != "" {
		if err := writeRecord(*record, found); err != nil {
			return fail(err)
		}
		return 0
	}
	return compareAll(w, files, found, m, *perl, *places)
}

// openSide is the build name names: a psc, or a record.
func openSide(name string) (side, error) {
	if !strings.HasSuffix(name, ".gz") {
		path, err := filepath.Abs(name) // so that it is found without a slash too
		if err == nil && strings.TrimSuffix(filepath.Base(path), ".exe") != "psc" {
			err = fmt.Errorf("%s is not named psc, by which a build knows that it is one", name)
		}
		return side{psc: path}, err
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
	s := side{record: map[string]finding{}}
	for dec := json.NewDecoder(z); ; {
		var f finding
		if err := dec.Decode(&f); err == io.EOF {
			return s, nil
		} else if err != nil {
			return side{}, fmt.Errorf("%s: %w", name, err)
		}
		s.record[f.Path] = f
	}
}

func writeRecord(name string, found [][]finding) (err error) {
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	z := gzip.NewWriter(f)
	enc := json.NewEncoder(z)
	for _, one := range found {
		if err := enc.Encode(one[0]); err != nil {
			return err
		}
	}
	return z.Close()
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

// findAll is what each of sides says of each of files, jobs files at a time.
func findAll(sides []side, include, files []string, jobs int) ([][]finding, error) {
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
					f, err := s.find(&editors[k], include, files[i])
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
	return found, errors.Join(errs...)
}

// find is what s says of the file at path. e is the language server that s has running, nil for none yet.
func (s side) find(e **editor, include []string, path string) (finding, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return finding{}, err
	}
	sum := crc32.ChecksumIEEE(src)
	if s.psc == "" {
		f, ok := s.record[path]
		if !ok || f.Sum != sum {
			return finding{}, errors.New("the record is not of this file as it is now")
		}
		return f, nil
	}
	f := finding{Path: path, Sum: sum}
	if f.Reports, err = check(s.psc, include, path); err != nil {
		return finding{}, err
	}
	if slices.ContainsFunc(f.Reports, func(r string) bool { return kind(r) == "failed" || strings.HasSuffix(kind(r), "[syntax]") }) {
		return f, nil
	}
	if *e == nil {
		if *e, err = startEditor(s.psc, include); err != nil {
			return finding{}, err
		}
	}
	if f.Hover, err = (*e).hover(path, plain(src)); err != nil {
		(*e).close()
		*e = nil
		f.Reports = append(f.Reports, "failed: psc lsp: "+err.Error())
	}
	return f, nil
}

// reportShape is a report as psc check prints it, less its path: line, column, severity, message and code.
var reportShape = regexp.MustCompile(`^(\d+:\d+): (error|warning|info): (.+) (\[[a-z_-]+\])$`)

// check is what psc check reports of the file at path. A run that fails in another way is a report too, `failed: ...`.
func check(psc string, include []string, path string) ([]string, error) {
	cmd := exec.Command(psc, append(append([]string{"check"}, include...), path)...)
	timer := time.AfterFunc(limit, func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	})
	defer timer.Stop()
	var out strings.Builder
	cmd.Stderr = &out
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return nil, err
	}
	reports := parseReports(out.String(), path)
	if err != nil && !strings.Contains(strings.ToLower(out.String()), "diagnostics found") {
		text, _, _ := strings.Cut(strings.TrimSpace(out.String()), "\n")
		reports = append(reports, "failed: "+err.Error()+": "+text)
	}
	return reports, nil
}

// parseReports is the reports in out, what psc check printed of the file at path.
func parseReports(out, path string) []string {
	var reports []string
	for _, line := range strings.Split(out, "\n") {
		if r, ok := strings.CutPrefix(line, path+":"); ok && reportShape.MatchString(r) {
			reports = append(reports, r)
		} else if strings.HasPrefix(line, "  hint: ") && len(reports) > 0 {
			reports[len(reports)-1] += "\n" + line
		}
	}
	return reports
}

// plain is src as an editor can send it: a byte that is no UTF-8 is a `?`, so that every other keeps its place.
func plain(src []byte) string {
	var b strings.Builder
	for len(src) > 0 {
		r, n := utf8.DecodeRune(src)
		if r == utf8.RuneError && n == 1 {
			b.WriteByte('?')
		} else {
			b.Write(src[:n])
		}
		src = src[n:]
	}
	return b.String()
}

// place is a word of a text, or a character that is neither a word's nor blank: its bytes, and where it is, line and
// column from 0, the column in UTF-16 units.
type place struct{ start, end, line, col int }

// placesOf is each place of text, or mostPlaces at most, spread over all of it. A word is asked of once.
// shortcut: a word perl reads as two tokens, the x3 of `"a"x3`, shows the type of the first only; ask of each byte if
// that hides a difference.
func placesOf(text string) []place {
	var out []place
	line, col, inWord := 0, 0, false
	for i, r := range text {
		n := utf8.RuneLen(r)
		word := r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
		switch {
		case word && inWord:
			out[len(out)-1].end = i + n
		case !unicode.IsSpace(r):
			out = append(out, place{i, i + n, line, col})
		}
		inWord = word
		col++
		if r > 0xFFFF {
			col++
		}
		if r == '\n' {
			line, col = line+1, 0
		}
	}
	if step := (len(out) + mostPlaces - 1) / mostPlaces; step > 1 {
		var some []place
		for i := 0; i < len(out); i += step {
			some = append(some, out[i])
		}
		return some
	}
	return out
}

// editor is a running psc lsp.
type editor struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
}

func startEditor(psc string, include []string) (*editor, error) {
	cmd := exec.Command(psc, append([]string{"lsp"}, include...)...)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	e := &editor{cmd, in, bufio.NewReader(out)}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	if err := writeMessage(in, map[string]any{"id": -1, "method": "initialize", "params": map[string]any{}}); err != nil {
		return nil, err
	}
	_, err = e.answer()
	return e, err
}

func (e *editor) close() {
	if e != nil {
		e.in.Close()
		_ = e.cmd.Process.Kill()
		_ = e.cmd.Wait()
	}
}

func writeMessage(w io.Writer, m map[string]any) error {
	m["jsonrpc"] = "2.0"
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}

// response is what a psc lsp sends back: ID is nil on what it sends unasked.
type response struct {
	ID     *int
	Result *struct{ Contents struct{ Value string } }
	Error  *struct{ Message string }
}

// answer is the next answer to a request.
func (e *editor) answer() (response, error) {
	for {
		length := -1
		for {
			line, err := e.out.ReadString('\n')
			if err != nil {
				return response{}, fmt.Errorf("it ended: %w", err)
			}
			if line = strings.TrimSpace(line); line == "" {
				break
			}
			if v, ok := strings.CutPrefix(line, "Content-Length: "); ok {
				if length, err = strconv.Atoi(v); err != nil {
					return response{}, err
				}
			}
		}
		body := make([]byte, max(length, 0))
		if _, err := io.ReadFull(e.out, body); err != nil {
			return response{}, err
		}
		var r response
		if err := json.Unmarshal(body, &r); err != nil {
			return response{}, err
		}
		if r.Error != nil {
			return response{}, errors.New(r.Error.Message)
		}
		if r.ID != nil {
			return r, nil
		}
	}
}

// hover is the type e shows on each place of text, the file at path.
func (e *editor) hover(path, text string) ([]string, error) {
	timer := time.AfterFunc(limit, func() { _ = e.cmd.Process.Kill() })
	defer timer.Stop()
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	doc := map[string]any{"uri": (&url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}).String()}
	places := placesOf(text)
	sent := make(chan error, 1)
	go func() {
		w := bufio.NewWriter(e.in)
		err := writeMessage(w, map[string]any{"method": "textDocument/didOpen", "params": map[string]any{
			"textDocument": map[string]any{"uri": doc["uri"], "languageId": "perl", "version": 1, "text": text}}})
		for i, p := range places {
			err = errors.Join(err, writeMessage(w, map[string]any{"id": i, "method": "textDocument/hover", "params": map[string]any{
				"textDocument": doc, "position": map[string]int{"line": p.line, "character": p.col}}}))
			if err != nil {
				break
			}
		}
		err = errors.Join(err, writeMessage(w, map[string]any{"method": "textDocument/didClose", "params": map[string]any{"textDocument": doc}}), w.Flush())
		sent <- err
	}()
	shown := make([]string, len(places))
	for range places {
		r, err := e.answer()
		if err != nil {
			return nil, err
		}
		if r.Result != nil && *r.ID >= 0 && *r.ID < len(shown) {
			shown[*r.ID] = strings.TrimSuffix(strings.TrimPrefix(r.Result.Contents.Value, "**Type:** `"), "`")
		}
	}
	return shown, <-sent
}

// kind is a report's severity and code, `error [type-mismatch]`, or "failed".
func kind(report string) string {
	head, _, _ := strings.Cut(report, "\n")
	if m := reportShape.FindStringSubmatch(head); m != nil {
		return m[2] + " " + m[4]
	}
	return "failed"
}

// wording is what two reports may differ in and be one: the type found, and the hint.
var wording = regexp.MustCompile(`(?s), got [A-Za-z|0-9]+|\n  hint: .*`)

func unworded(report string) string { return wording.ReplaceAllString(report, "") }

// diffReports is the reports only a holds, those only b holds, and those of b that a words otherwise, by kind.
func diffReports(a, b []string) (lost, added, reworded []string) {
	a, b = slices.Clone(a), slices.Clone(b)
	take := func(same func(x, y string) bool, found func(y string)) {
		b = slices.DeleteFunc(b, func(y string) bool {
			i := slices.IndexFunc(a, func(x string) bool { return same(x, y) })
			if i < 0 {
				return false
			}
			a = slices.Delete(a, i, i+1)
			if found != nil {
				found(y)
			}
			return true
		})
	}
	take(func(x, y string) bool { return x == y }, nil)
	take(func(x, y string) bool { return unworded(x) == unworded(y) }, func(y string) { reworded = append(reworded, y) })
	for _, s := range [][]string{a, b, reworded} {
		slices.SortStableFunc(s, func(x, y string) int { return cmp.Compare(kind(x), kind(y)) })
	}
	return a, b, reworded
}

// The ways a hover type may differ, in the order they are printed.
var ways = []string{"narrower", "wider", "neither", "gone", "new"}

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

// compareAll prints how the two findings of each of files differ, and is the exit status.
func compareAll(w io.Writer, files []string, found [][]finding, m *marks, perl string, show int) int {
	totals := map[string][4]int{} // by kind: lost, added, reworded, unmarked
	bytes, asked, unread := map[string]int{}, 0, 0
	for i, path := range files {
		old, now := found[i][0], found[i][1]
		lost, added, reworded := diffReports(old.Reports, now.Reports)
		for at, list := range [][]string{lost, added, reworded} {
			for _, r := range list {
				head, hint, _ := strings.Cut(r, "\n")
				line := "-+~"[at:at+1] + " " + path + ":" + head
				n := totals[kind(r)]
				n[at]++
				note := ""
				if at < 2 {
					why := m.holds(line, perl)
					if note = "  (" + why.said + ")"; !why.ok {
						n[3]++
					}
				}
				totals[kind(r)] = n
				fmt.Fprintln(w, line+note)
				if hint != "" {
					fmt.Fprintln(w, hint)
				}
			}
		}
		if old.Hover == nil || now.Hover == nil {
			if old.Hover != nil || now.Hover != nil {
				fmt.Fprintf(w, "  %s: only one build reads it without a syntax error, so its hovers are not compared\n", path)
			}
			unread++
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(w, "failed: %v\n", err)
			return 2
		}
		places := placesOf(plain(src))
		if len(old.Hover) != len(places) || len(now.Hover) != len(places) {
			fmt.Fprintf(w, "failed: the record of %s is by another compare, which asked of other places\n", path)
			return 2
		}
		here, shown := map[string]int{}, 0
		var first []string
		for j, p := range places {
			asked += p.end - p.start
			how := way(old.Hover[j], now.Hover[j])
			if how == "" {
				continue
			}
			here[how] += p.end - p.start
			bytes[how] += p.end - p.start
			if shown++; shown <= show {
				first = append(first, fmt.Sprintf("    %d:%d: %s: `%s`: %s, now %s", p.line+1, p.col+1, how, src[p.start:p.end],
					cmp.Or(old.Hover[j], "none"), cmp.Or(now.Hover[j], "none")))
			}
		}
		if shown > 0 {
			fmt.Fprintf(w, "  %s: hover differs: %s\n%s\n", path, count(here), strings.Join(first, "\n"))
		}
	}
	unmarked := 0
	fmt.Fprintf(w, "\n%d files, %d of them with a syntax error, where no hover is compared\n", len(files), unread)
	for _, k := range slices.Sorted(maps.Keys(totals)) {
		n := totals[k]
		unmarked += n[3]
		fmt.Fprintf(w, "%s: %d lost, %d added, %d reworded, %d without a mark that holds\n", k, n[0], n[1], n[2], n[3])
	}
	fmt.Fprintf(w, "hover: %s, of %d bytes asked of\n", cmp.Or(count(bytes), "no difference"), asked)
	stale := m.stale()
	for _, line := range stale {
		fmt.Fprintf(w, "a mark of what is not lost or added: %s\n", line)
	}
	if unmarked > 0 || len(stale) > 0 {
		return 1
	}
	return 0
}

// count is n by way: "3 bytes narrower, 1 bytes gone".
func count(n map[string]int) string {
	var out []string
	for _, way := range ways {
		if n[way] > 0 {
			out = append(out, fmt.Sprintf("%d bytes %s", n[way], way))
		}
	}
	return strings.Join(out, ", ")
}
