// ABOUTME: Holds testdata/refusal-probe.txt to every refusal code: perl 5.42.0's verdict, the chart's, and a disposition.
// ABOUTME: Re-runs RD and perl on each probe input; internal/chart's TestRefusalProbeChartVerdicts re-runs the chart.
package conformance

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/parse"
)

// probeLine is one line of testdata/refusal-probe.txt: a refusal code, an input reaching it in RD ("" where no source
// does), what perl 5.42.0 and the chart do with it, the code's disposition at milestone A (§5.3 A), and, where perl
// refuses, who reports it after A (H-R7).
type probeLine struct {
	Code                               parse.RefusalCode
	Input                              string
	Perl, Chart, Disposition, Reported string
}

// Where a perl-refused input is reported after A: the chart's refusal, which the re-key issue keys on, or an infer
// diagnostic, which the issue moving codes into infer builds.
const (
	reportedByChart = "chart refusal, issue 01a27252-ec93-760c-b9fb-33e612619b81"
	reportedByInfer = "infer diagnostic, issue 01a27252-ec80-7992-96c2-26e4cf2b8af8"
)

// bugDisposition is a disagreement with perl 5.42.0 that perigrin ruled a chart defect (2026-12-16) rather than a
// code to re-key or move: chart-bug where perl compiles and the chart refuses, lexer-bug where perl refuses and the
// chart accepts because its lexer reads a different program. Each names the issue that fixes it.
var bugDisposition = regexp.MustCompile(`^(chart-bug|lexer-bug), issue [0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// ruled are the inputs perigrin ruled on, by the disposition they must carry. The columns alone cannot tell a lexer
// disagreement from a semantic refusal (both are perl refuses, the chart accepts), so no moved line may take these.
var ruled = map[string]string{
	"A*\"x\";\n": "chart-bug, issue 01a27f4d-6c8f-762a-939c-37f5a1eb6989",
	"A &y;\n":    "lexer-bug, issue 01a27f4d-75f2-7ac2-b8f3-d0c9cdea6656",
	"A*#\n;\n":   "lexer-bug, issue 01a27f4d-75f2-7ac2-b8f3-d0c9cdea6656",
}

func readProbe(t *testing.T) []probeLine {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("testdata", "refusal-probe.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var out []probeLine
	for n, line := range strings.Split(string(text), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 6 {
			t.Fatalf("refusal-probe.txt:%d: %d tab-separated fields, want 6", n+1, len(f))
		}
		in := ""
		if f[1] != "-" {
			if in, err = strconv.Unquote(f[1]); err != nil {
				t.Fatalf("refusal-probe.txt:%d: input %s: %v", n+1, f[1], err)
			}
		}
		out = append(out, probeLine{parse.RefusalCode(f[0]), in, f[2], f[3], f[4], f[5]})
	}
	return out
}

func perlRefuses(l probeLine) bool { return strings.HasPrefix(l.Perl, "refuses: ") }

// coverageErrors: every code has a line, and every line records perl, the chart and a disposition.
func coverageErrors(lines []probeLine) []string {
	var errs []string
	has := map[parse.RefusalCode]bool{}
	for _, l := range lines {
		has[l.Code] = true
		if l.Perl == "" || l.Chart == "" || l.Disposition == "" || l.Reported == "" {
			errs = append(errs, fmt.Sprintf("%s %q: a blank field", l.Code, l.Input))
		}
	}
	for _, c := range slices.Sorted(maps.Keys(parse.RefusalSites)) {
		if !has[c] {
			errs = append(errs, fmt.Sprintf("%s: no probe line", c))
		}
	}
	return errs
}

// dispositionErrors: each disposition is re-keyed to the chart's reason, moved, dropped, chart-bug or lexer-bug, and
// agrees with the verdicts it rests on; a perl-refused input names who reports it after A.
func dispositionErrors(lines []probeLine) []string {
	var errs []string
	for _, l := range lines {
		bad := func(why string) {
			errs = append(errs, fmt.Sprintf("%s %q: %s %q: %s", l.Code, l.Input, "disposition", l.Disposition, why))
		}
		if want, ok := ruled[l.Input]; ok && l.Disposition != want {
			bad("perigrin ruled this input " + want)
		}
		switch {
		case l.Input == "":
			if l.Disposition != "dropped" {
				bad("no source reaches the code, so there is nothing to key")
			}
		case strings.HasPrefix(l.Disposition, "re-keyed "):
			if !strings.HasPrefix(l.Chart, "refuses "+strings.TrimPrefix(l.Disposition, "re-keyed ")+" at byte ") {
				bad("re-keyed to a reason the chart does not refuse with: " + l.Chart)
			}
			if !perlRefuses(l) {
				bad("perl compiles it, so the chart refusing it is a chart-bug, not a code to key on")
			}
		case strings.HasPrefix(l.Disposition, "chart-bug"):
			if !bugDisposition.MatchString(l.Disposition) || l.Perl != "compiles" || l.Chart == "accepts" {
				bad("chart-bug needs perl to compile, the chart to refuse, and an issue id")
			}
		case strings.HasPrefix(l.Disposition, "lexer-bug"):
			if !bugDisposition.MatchString(l.Disposition) || !perlRefuses(l) || l.Chart != "accepts" {
				bad("lexer-bug needs perl to refuse, the chart to accept, and an issue id")
			}
		case l.Disposition == "moved":
			if !perlRefuses(l) || l.Chart != "accepts" {
				bad("moved needs perl to refuse and the chart to accept")
			}
		case l.Disposition == "dropped":
			if l.Chart != "accepts" {
				bad("the chart refuses, so the code is re-keyed")
			}
		default:
			bad("want re-keyed <chart reason>, moved, dropped, chart-bug or lexer-bug")
		}
		want := "-"
		if perlRefuses(l) {
			want = map[string]string{"moved": reportedByInfer}[l.Disposition]
			if strings.HasPrefix(l.Disposition, "re-keyed ") {
				want = reportedByChart
			}
			if id, ok := strings.CutPrefix(l.Disposition, "lexer-bug, "); ok {
				want = "chart refusal, " + id // the fixed lexer reads perl's program, which the chart then refuses
			}
		}
		if want != "" && l.Reported != want {
			errs = append(errs, fmt.Sprintf("%s %q: reported by %q, want %q", l.Code, l.Input, l.Reported, want))
		}
	}
	return errs
}

// codeSetErrors: the probe's codes are the corpus's, RD's refusal inventory, exactly.
func codeSetErrors(lines []probeLine) []string {
	var errs []string
	for _, l := range lines {
		if _, ok := parse.RefusalSites[l.Code]; !ok {
			errs = append(errs, fmt.Sprintf("%s: not a refusal code the corpus keys on", l.Code))
		}
	}
	return append(errs, coverageErrors(lines)...)
}

// noDropErrors: a code is never dropped on an input perl refuses.
func noDropErrors(lines []probeLine) []string {
	var errs []string
	for _, l := range lines {
		if perlRefuses(l) && l.Disposition == "dropped" {
			errs = append(errs, fmt.Sprintf("%s %q: perl refuses it (%s), so it is moved, never dropped", l.Code, l.Input, l.Perl))
		}
	}
	return errs
}

func reportAll(t *testing.T, errs []string) {
	t.Helper()
	for _, e := range errs {
		t.Error(e)
	}
}

// TestRefusalProbeCoversEveryCode: every refusal code has a probe line with perl's behaviour, the chart's and a
// disposition, and each line's input still reaches its code in RD. The chart's column is held by internal/chart's
// TestRefusalProbeChartVerdicts, since no package outside internal/chart may parse with the chart's internals.
func TestRefusalProbeCoversEveryCode(t *testing.T) {
	lines := readProbe(t)
	reportAll(t, coverageErrors(lines))
	for _, l := range lines {
		if l.Input == "" {
			continue
		}
		if codes := refusalCodes(parse.Parse([]byte(l.Input))); !hasCode(codes, l.Code) {
			t.Errorf("%s %q: RD refuses with %s, not the code", l.Code, l.Input, joinCodes(codes))
		}
	}
}

// TestRefusalProbeDispositionsKnown: every disposition is re-keyed, moved, dropped, or a chart-bug or lexer-bug
// naming its issue; a blank or unknown one fails.
func TestRefusalProbeDispositionsKnown(t *testing.T) {
	reportAll(t, dispositionErrors(readProbe(t)))
}

// TestRefusalProbeCodesMatchCategories: the probe's codes equal the corpus's code list exactly.
func TestRefusalProbeCodesMatchCategories(t *testing.T) {
	reportAll(t, codeSetErrors(readProbe(t)))
}

// TestRefusalProbeNoDropWherePerlRefuses: a code whose input perl refuses and the chart accepts is moved, never dropped.
func TestRefusalProbeNoDropWherePerlRefuses(t *testing.T) {
	reportAll(t, noDropErrors(readProbe(t)))
}

func lineOf(lines []probeLine, input string) int {
	return slices.IndexFunc(lines, func(l probeLine) bool { return l.Input == input })
}

// firstLine is the first line of perl's error output, with line endings normalised: perl ends lines in \r\n on
// Windows, and the probe records them without the \r.
func firstLine(out []byte) string {
	line, _, _ := strings.Cut(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
	return strings.TrimSuffix(line, "\r")
}

func TestRefusalProbeFirstLine(t *testing.T) {
	const want = "syntax error at - line 1, at EOF"
	for name, out := range map[string]string{
		"LF":                want + "\n- had compilation errors.\n",
		"CRLF":              want + "\r\n- had compilation errors.\r\n",
		"one line, CRLF":    want + "\r\n",
		"trailing CR alone": want + "\r",
	} {
		if got := firstLine([]byte(out)); got != want {
			t.Errorf("%s: firstLine(%q) = %q, want %q", name, out, got, want)
		}
	}
}

// TestRefusalProbePerlVerdicts: each probe input still gets the perl verdict the probe records, re-run through the
// pinned perl (perlPath, version-checked) as `perl -c -`: "compiles", or "refuses: " and the first line of its error.
func TestRefusalProbePerlVerdicts(t *testing.T) {
	perl, err := perlPath()
	if err != nil {
		t.Skipf("no pinned perl: %v", err)
	}
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "PERL5LIB=") && !strings.HasPrefix(e, "PERL5OPT=") {
			env = append(env, e)
		}
	}
	dir := t.TempDir()
	for _, l := range readProbe(t) {
		if l.Input == "" {
			continue
		}
		cmd := exec.Command(perl, "-c", "-")
		cmd.Stdin, cmd.Dir, cmd.Env = strings.NewReader(l.Input), dir, env
		out, err := cmd.CombinedOutput()
		got := "compiles"
		if _, refused := err.(*exec.ExitError); refused {
			got = "refuses: " + firstLine(out)
		} else if err != nil {
			t.Fatalf("running %s: %v", perl, err)
		}
		if got != l.Perl {
			t.Errorf("%s %q: perl %s, the probe records %q", l.Code, l.Input, got, l.Perl)
		}
	}
}

// TestRefusalProbeChecksDetect: each check fails on the defect it names and passes the committed probe.
func TestRefusalProbeChecksDetect(t *testing.T) {
	lines := readProbe(t)
	for name, check := range map[string]func([]probeLine) []string{
		"coverage": coverageErrors, "disposition": dispositionErrors, "code set": codeSetErrors, "no drop": noDropErrors,
	} {
		if errs := check(lines); len(errs) > 0 {
			t.Errorf("%s fails the committed probe: %v", name, errs)
		}
	}
	perlRefused := slices.IndexFunc(lines, func(l probeLine) bool { return perlRefuses(l) && l.Disposition == "moved" })
	if perlRefused < 0 {
		t.Fatal("the probe has no moved line to mutate")
	}
	lexerBug, chartBug := lineOf(lines, "A &y;\n"), lineOf(lines, "A*\"x\";\n")
	if lexerBug < 0 || chartBug < 0 {
		t.Fatal("the probe has no lexer-bug or chart-bug line to mutate")
	}
	mutate := func(k int, f func(*probeLine)) []probeLine {
		m := slices.Clone(lines)
		f(&m[k])
		return m
	}
	for name, c := range map[string]struct {
		check func([]probeLine) []string
		lines []probeLine
	}{
		"blank disposition":                            {dispositionErrors, mutate(0, func(l *probeLine) { l.Disposition = "" })},
		"unknown disposition":                          {dispositionErrors, mutate(0, func(l *probeLine) { l.Disposition = "ignored" })},
		"re-keyed to a reason the chart does not give": {dispositionErrors, mutate(perlRefused, func(l *probeLine) { l.Disposition = "re-keyed grammar" })},
		"blank perl verdict":                           {coverageErrors, mutate(0, func(l *probeLine) { l.Perl = "" })},
		"extra code":                                   {codeSetErrors, append(slices.Clone(lines), probeLine{"no_such_code", "1;", "compiles", "accepts", "dropped", "-"})},
		"missing code":                                 {codeSetErrors, slices.DeleteFunc(slices.Clone(lines), func(l probeLine) bool { return l.Code == parse.CallArity })},
		"dropped where perl refuses":                   {noDropErrors, mutate(perlRefused, func(l *probeLine) { l.Disposition = "dropped" })},
		"bug without an issue id":                      {dispositionErrors, mutate(perlRefused, func(l *probeLine) { l.Disposition = "lexer-bug" })},
		"lexer-bug moved to infer":                     {dispositionErrors, mutate(lexerBug, func(l *probeLine) { l.Disposition, l.Reported = "moved", reportedByInfer })},
		"chart-bug re-keyed":                           {dispositionErrors, mutate(chartBug, func(l *probeLine) { l.Disposition = "re-keyed lex-unmapped" })},
		"re-keyed where perl compiles": {dispositionErrors, mutate(perlRefused, func(l *probeLine) {
			l.Perl, l.Chart, l.Disposition, l.Reported = "compiles", "refuses grammar at byte 1", "re-keyed grammar", "-"
		})},
	} {
		if len(c.check(c.lines)) == 0 {
			t.Errorf("%s: the check passes it", name)
		}
	}
}
