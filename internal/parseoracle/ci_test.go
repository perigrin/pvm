// ABOUTME: Tests the parts of the CI oracle job that can be tested without a GitHub runner.
// ABOUTME: The workflow YAML itself cannot run here, so what it delegates to is tested instead.

package parseoracle_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	pathpkg "path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"tamarou.com/pvm/internal/parseoracle"
)

// repoFile resolves a path relative to the repository root. The tests in this
// file reach outside the package, because what they are checking — a shell
// script and a workflow file — is what CI runs, and testing a copy would
// prove nothing about what ships.
func repoFile(t *testing.T, rel ...string) string {
	t.Helper()
	return filepath.Join(append([]string{"..", ".."}, rel...)...)
}

const (
	pinScript = "parseoracle-pin.sh"
	workflow  = "parse-fidelity.yml"
	oracleJob = "oracle"
)

// TestPinScriptAgreesWithReadPin is the reason the script exists as a script.
//
// The workflow needs the pin's two halves before Go is even set up: the
// interpreter version selects which perl to install, and the revision selects
// which perl5 commit to check out. Reading them in shell means a second
// parser for a file that already has one, so this test pins the two together:
// whatever ReadPin says, the script must say.
func TestPinScriptAgreesWithReadPin(t *testing.T) {
	script := repoFile(t, ".github", "scripts", pinScript)
	pinPath := filepath.Join("testdata", "corpus.pin")

	pin, err := parseoracle.ReadPin(pinPath)
	if err != nil {
		t.Fatalf("ReadPin: %v", err)
	}

	abs, err := filepath.Abs(pinPath)
	if err != nil {
		t.Fatalf("resolving the pin: %v", err)
	}
	out, err := exec.Command("sh", script, abs).Output()
	if err != nil {
		t.Fatalf("%s: %v", script, err)
	}

	got := parseFields(string(out))
	for _, tc := range []struct{ key, want string }{
		{"interpreter", pin.Interpreter},
		{"revision", pin.Revision},
	} {
		if got[tc.key] != tc.want {
			t.Errorf("%s printed %s=%q, ReadPin says %q", pinScript, tc.key, got[tc.key], tc.want)
		}
	}

	// perl_version is the same interpreter in the dotted form
	// actions-setup-perl takes. 5.044000 is 5.44.0; getting this wrong
	// installs a perl the pin does not describe, and every verdict below
	// was measured against something else.
	if want := "5.44.0"; got["perl_version"] != want {
		t.Errorf("%s printed perl_version=%q, want %q for interpreter %q",
			pinScript, got["perl_version"], want, pin.Interpreter)
	}
}

// TestPinScriptConvertsInterpreterVersions covers the arithmetic on its own,
// because the committed pin exercises exactly one value and a conversion that
// is right once may be right by accident.
func TestPinScriptConvertsInterpreterVersions(t *testing.T) {
	script := repoFile(t, ".github", "scripts", pinScript)

	for _, tc := range []struct{ interpreter, want string }{
		{"5.042000", "5.42.0"},
		{"5.036002", "5.36.2"},
		{"5.008009", "5.8.9"},
		{"5.040000", "5.40.0"},
	} {
		t.Run(tc.interpreter, func(t *testing.T) {
			pin := filepath.Join(t.TempDir(), "corpus.pin")
			body := "interpreter = " + tc.interpreter + "\nrevision    = deadbeef\nthreads     = define\n"
			if err := os.WriteFile(pin, []byte(body), 0o644); err != nil {
				t.Fatalf("writing a pin: %v", err)
			}

			out, err := exec.Command("sh", script, pin).Output()
			if err != nil {
				t.Fatalf("%s: %v", script, err)
			}
			if got := parseFields(string(out))["perl_version"]; got != tc.want {
				t.Errorf("interpreter %s -> perl_version %q, want %q", tc.interpreter, got, tc.want)
			}
		})
	}
}

// TestPinScriptFailsOnAnIncompletePin: a pin missing either half must abort
// rather than emit an empty value. An empty revision checks out blead's HEAD,
// which is the drift the pin exists to prevent, and it would do so quietly.
func TestPinScriptFailsOnAnIncompletePin(t *testing.T) {
	script := repoFile(t, ".github", "scripts", pinScript)

	for name, body := range map[string]string{
		"no revision":    "interpreter = 5.042000\nthreads = define\n",
		"no interpreter": "revision = deadbeef\nthreads = define\n",
		"no threads":     "interpreter = 5.042000\nrevision = deadbeef\n",
		"bogus threads":  "interpreter = 5.042000\nrevision = deadbeef\nthreads = yes\n",
		"empty":          "# nothing here\n",
	} {
		t.Run(name, func(t *testing.T) {
			pin := filepath.Join(t.TempDir(), "corpus.pin")
			if err := os.WriteFile(pin, []byte(body), 0o644); err != nil {
				t.Fatalf("writing a pin: %v", err)
			}
			if err := exec.Command("sh", script, pin).Run(); err == nil {
				t.Errorf("%s accepted a pin with %s: CI would run against an "+
					"unpinned world and report the skew as a parser change", pinScript, name)
			}
		})
	}
}

// TestCIPinsTheWorldItMeasuresIn: the workflow must name the pin's two halves
// from the pin file, not from literals of its own. A hardcoded revision in
// YAML is a third copy of the pin that nothing keeps in step, and it drifts
// silently — the failure mode is a job that measures a different corpus while
// reporting on this one.
func TestCIPinsTheWorldItMeasuresIn(t *testing.T) {
	body := readWorkflow(t)

	if !strings.Contains(uncommented(body), pinScript) {
		t.Errorf("the fidelity workflow does not call %s: it must read the pin "+
			"rather than carry its own copy of the version and revision", pinScript)
	}

	pin, err := parseoracle.ReadPin(filepath.Join("testdata", "corpus.pin"))
	if err != nil {
		t.Fatalf("ReadPin: %v", err)
	}
	if strings.Contains(body, pin.Revision) {
		t.Errorf("the fidelity workflow hardcodes the corpus revision %s: "+
			"that is a second copy of the pin, and it will drift", pin.Revision)
	}
}

// TestCIWorkflowIsWellFormed parses the YAML.
//
// It is the cheapest half of "does this workflow work", and the only half
// that can be answered without a runner: a file that does not parse fails on
// GitHub with no job and no red X on the commit, which is indistinguishable
// from having no workflow at all. Substring assertions elsewhere in this file
// would all still pass on a file with a broken indent, so this runs first.
func TestCIWorkflowIsWellFormed(t *testing.T) {
	var parsed struct {
		Name string `yaml:"name"`
		Jobs map[string]struct {
			RunsOn string `yaml:"runs-on"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(readWorkflow(t)), &parsed); err != nil {
		t.Fatalf("%s is not valid YAML: %v — GitHub would run no job at all, "+
			"which looks exactly like having no gate", workflow, err)
	}
	if _, ok := parsed.Jobs[oracleJob]; !ok {
		t.Fatalf("%s has no %q job, only %v", workflow, oracleJob, parsed.Jobs)
	}

	steps := workflowSteps(t, readWorkflow(t))
	if len(steps) == 0 {
		t.Fatal("the oracle job has no steps")
	}
	for i, step := range steps {
		if step.Uses == "" && step.Run == "" {
			t.Errorf("step %d (%q) neither uses an action nor runs a command", i, step.Name)
		}
		// An action must be pinned to a major version at least. An unpinned
		// `uses:` resolves to the default branch, which is a third party's
		// HEAD running in this repo's CI.
		if step.Uses != "" && !strings.Contains(step.Uses, "@") {
			t.Errorf("step %d uses %q with no version", i, step.Uses)
		}
	}
}

// TestCIReportsSkewBeforeTheTests: a runner whose perl does not match the pin
// fails in seconds, with both versions named and the word skew, before the
// held tests run and fail one by one as if the oracle had broken.
func TestCIReportsSkewBeforeTheTests(t *testing.T) {
	guard, held := -1, -1
	steps := workflowSteps(t, readWorkflow(t))
	for i, step := range steps {
		if strings.Contains(step.Run, "perl -e 'print $]'") {
			guard = i
		}
		if step.Name == heldName {
			held = i
		}
	}
	if guard < 0 || held < 0 || guard > held {
		t.Fatalf("the interpreter check is step %d and the held tests step %d: want both, the check first", guard, held)
	}
	for _, want := range []string{"$actual", "$PINNED", "skew"} {
		if !strings.Contains(steps[guard].Run, want) {
			t.Errorf("the interpreter check's message omits %q; it must say which "+
				"perl is present, which the facts were measured on, and that the "+
				"difference is skew", want)
		}
	}
}

// workflowStep is the subset of a step these tests reason about. If
// is read because a skipped step reports success.
type workflowStep struct {
	Name string            `yaml:"name"`
	ID   string            `yaml:"id"`
	Uses string            `yaml:"uses"`
	With map[string]string `yaml:"with"`
	Run  string            `yaml:"run"`
	Env  map[string]string `yaml:"env"`
	If   any               `yaml:"if"`
}

// workflowJob is the subset of a job these tests reason about.
type workflowJob struct {
	If    any            `yaml:"if"`
	Steps []workflowStep `yaml:"steps"`
}

// workflowFile is the subset of the workflow these tests reason about.
type workflowFile struct {
	On struct {
		Push struct {
			Branches []string `yaml:"branches"`
		} `yaml:"push"`
		PullRequest struct {
			Branches []string `yaml:"branches"`
		} `yaml:"pull_request"`
	} `yaml:"on"`
	Jobs map[string]workflowJob `yaml:"jobs"`
}

// parseWorkflow reads the fidelity workflow into workflowFile.
func parseWorkflow(t *testing.T) workflowFile {
	t.Helper()
	var wf workflowFile
	if err := yaml.Unmarshal([]byte(readWorkflow(t)), &wf); err != nil {
		t.Fatalf("%s is not valid YAML: %v", workflow, err)
	}
	return wf
}

// workflowSteps parses the oracle job's steps in order.
func workflowSteps(t *testing.T, body string) []workflowStep {
	t.Helper()

	var parsed workflowFile
	if err := yaml.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatalf("%s is not valid YAML: %v", workflow, err)
	}
	return parsed.Jobs[oracleJob].Steps
}

// readWorkflow reads the fidelity workflow, failing rather than skipping when
// it is absent: these tests exist to notice its removal.
func readWorkflow(t *testing.T) string {
	t.Helper()
	path := repoFile(t, ".github", "workflows", workflow)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(data)
}

// uncommented drops YAML comments, leaving roughly what the runner executes.
//
// It is line-oriented and cuts at the first `#` on a line, so it does not
// understand a `#` inside a quoted string or a parameter expansion. That
// makes it fit for MUST-CONTAIN checks only, where dropping text can only
// make the check stricter. For a must-NOT-contain check it is a sieve:
// `-parallel "${#RUNNER_ARCH}" || true` is executed in full by the shell and
// truncated to `-parallel "${` here, so the `|| true` is invisible to every
// substring assertion and live on the runner.
func uncommented(body string) string {
	var kept []string
	for _, line := range strings.Split(body, "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

// TestUncommentedDropsOnlyComments guards the helper the two assertions above
// lean on. A stripper that dropped everything would make them both vacuous.
func TestUncommentedDropsOnlyComments(t *testing.T) {
	const in = "run: go test -v\n# never -short\nkey: value # trailing\n"

	got := uncommented(in)
	if strings.Contains(got, "-short") {
		t.Error("uncommented kept a commented-out flag")
	}
	for _, want := range []string{"-v", "key: value"} {
		if !strings.Contains(got, want) {
			t.Errorf("uncommented dropped %q, which is not a comment", want)
		}
	}
}

// parseFields reads `key=value` lines, which is the form GITHUB_OUTPUT takes.
func parseFields(out string) map[string]string {
	fields := make(map[string]string)
	for _, line := range strings.Split(out, "\n") {
		if key, value, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			fields[key] = value
		}
	}
	return fields
}

// requirePinnedEnv turns perltest.PinnedPerl's skip into a failure. The
// oracle's workflow sets it on the step that runs the tests held to the
// pinned perl; ci.yml's 5.42 jobs never set it, so there
// those tests skip.
const requirePinnedEnv = "PVM_REQUIRE_PINNED_PERL"

// heldName is the name of parse-fidelity.yml's step that runs every test
// held to the pinned perl.
const heldName = "Run the 5.44-held tests"

// TestCIRequiresThePinnedPerl: the step that runs the tests held to the
// pinned perl sets PVM_REQUIRE_PINNED_PERL, so a held test that cannot find that perl fails
// there rather than skipping. No ci.yml job sets it: those jobs install
// 5.42, and a held test must skip there, not fail.
func TestCIRequiresThePinnedPerl(t *testing.T) {
	wf := parseWorkflow(t)
	held := false
	for _, step := range wf.Jobs[oracleJob].Steps {
		if step.Name == heldName {
			held = true
			if step.Env[requirePinnedEnv] != "1" {
				t.Errorf("step %q sets %s=%q, want '1'", heldName, requirePinnedEnv, step.Env[requirePinnedEnv])
			}
		}
	}
	if !held {
		t.Errorf("%s has no step named %q", workflow, heldName)
	}

	ci, err := os.ReadFile(repoFile(t, ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(uncommented(string(ci)), requirePinnedEnv) {
		t.Errorf("ci.yml sets %s: its jobs install perl 5.42, so every test held to "+
			"the pinned perl would fail there instead of skipping", requirePinnedEnv)
	}
}

// TestCIGateCannotBeAdvisory: `continue-on-error: true` reports a failed job or
// step as a success. Anywhere in this workflow it turns the gate into
// decoration: the tests fail and the commit gets a green check anyway.
//
// Both levels matter. GitHub honours the key on a job and on each step
// independently, so guarding one leaves the other open, and the step level is
// the one that hides best: a `continue-on-error` on the held step alone is
// four words in the middle of a long file.
func TestCIGateCannotBeAdvisory(t *testing.T) {
	const key = "continue-on-error"

	// Comments are stripped first, because the header above discusses this
	// very construct in prose and an earlier assertion in this suite failed
	// against its own explanatory text. A `#`-commented key is inert on the
	// runner, so it must be inert here too.
	if !strings.Contains(uncommented(readWorkflow(t)), key) {
		return // nothing set anywhere: the common case, and the passing one
	}

	var parsed struct {
		Jobs map[string]struct {
			ContinueOnError any `yaml:"continue-on-error"`
			Steps           []struct {
				Name            string `yaml:"name"`
				ContinueOnError any    `yaml:"continue-on-error"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(readWorkflow(t)), &parsed); err != nil {
		t.Fatalf("%s is not valid YAML: %v", workflow, err)
	}

	for name, job := range parsed.Jobs {
		if job.ContinueOnError != nil {
			t.Errorf("job %q sets %s: %v. A failing gate that reports success is "+
				"not a gate", name, key, job.ContinueOnError)
		}
		for i, step := range job.Steps {
			if step.ContinueOnError != nil {
				t.Errorf("job %q step %d (%q) sets %s: %v. The same bypass one level "+
					"down, and harder to see in review", name, i, step.Name, key, step.ContinueOnError)
			}
		}
	}
}

// TestCIGateCannotBeSkipped: an `if:` on the job or on a step that sets
// PVM_REQUIRE_PINNED_PERL, or triggers that never name pu, each leave a
// workflow that parses and never runs.
func TestCIGateCannotBeSkipped(t *testing.T) {
	wf := parseWorkflow(t)

	for _, branches := range []struct {
		trigger string
		list    []string
	}{{"push", wf.On.Push.Branches}, {"pull_request", wf.On.PullRequest.Branches}} {
		named := false
		for _, b := range branches.list {
			if b == "pu" {
				named = true
			}
		}
		if !named {
			t.Errorf("on.%s.branches is %v and does not name pu: the gate would never "+
				"run for the branch it protects", branches.trigger, branches.list)
		}
	}

	for _, problem := range skipProblems(wf) {
		t.Error(problem)
	}
}

// skipProblems names every `if:` that could turn the gate off: on the
// oracle job, and on every step that sets PVM_REQUIRE_PINNED_PERL.
func skipProblems(wf workflowFile) []string {
	var problems []string
	job := wf.Jobs[oracleJob]
	if job.If != nil {
		problems = append(problems, fmt.Sprintf(
			"the oracle job carries if: %v -- a skipped job reports success to a required check", job.If))
	}
	for _, step := range job.Steps {
		if step.Env[requirePinnedEnv] != "" && step.If != nil {
			problems = append(problems, fmt.Sprintf(
				"step %q carries if: %v -- a skipped step leaves nothing to fail", step.Name, step.If))
		}
	}
	return problems
}

// TestCIGateCannotBeSkippedFlagsAnIf: an `if:` on the held step is flagged.
func TestCIGateCannotBeSkippedFlagsAnIf(t *testing.T) {
	wf := requireFixtureWorkflow(t)
	wf.Jobs[oracleJob].Steps[0].If = false
	if problems := skipProblems(wf); len(problems) != 1 || !strings.Contains(problems[0], heldName) {
		t.Errorf("an if: on the held step must be flagged; got %q", problems)
	}
}

// TestEveryPinnedPerlTestIsRequired: every test function in
// internal/parseoracle that calls perltest.PinnedPerl is named in the
// -run pattern of a step that sets PVM_REQUIRE_PINNED_PERL, and that
// step's package list covers the test's package: `go test` of another
// package runs nothing and exits 0. No other function may call PinnedPerl: a helper that does
// hides the held test behind it. And each REQUIRE step's fail-unless-PASS
// loop names exactly its -run names, so the two cannot drift.
func TestEveryPinnedPerlTestIsRequired(t *testing.T) {
	files := map[string][]byte{}
	paths, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files["internal/parseoracle/"+path] = src
	}
	if len(files) == 0 {
		t.Fatal("no test files found to scan")
	}
	for _, problem := range pinnedPerlProblems(t, parseWorkflow(t), files) {
		t.Error(problem)
	}
}

// TestEveryPinnedPerlTestIsRequiredRejectsHelperCaller: a test that reaches
// PinnedPerl only through a helper is invisible to the coverage check, so
// the helper is flagged.
func TestEveryPinnedPerlTestIsRequiredRejectsHelperCaller(t *testing.T) {
	problems := pinnedPerlProblems(t, requireFixtureWorkflow(t), map[string][]byte{
		"internal/parseoracle/x_test.go": []byte(`package parseoracle_test
func pinned(t *testing.T) perltest.Perl { return perltest.PinnedPerl(t) }
func TestHeld(t *testing.T) { _ = pinned(t) }
`),
	})
	if !anyContains(problems, "pinned") {
		t.Errorf("a helper that calls PinnedPerl was not flagged; got %q", problems)
	}
}

// TestEveryPinnedPerlTestIsRequiredRejectsIndirectReferences: PinnedPerl
// reached through a package-level func literal or a function value hides
// the test that uses it just as a helper does, and PinnedPerlAt outside
// givenperl_test.go is a way round the check altogether. Each is flagged.
func TestEveryPinnedPerlTestIsRequiredRejectsIndirectReferences(t *testing.T) {
	for name, src := range map[string]string{
		"func literal": `package parseoracle_test
var pinned = func(t *testing.T) perltest.Perl { return perltest.PinnedPerl(t) }
func TestHeldA(t *testing.T) { _ = pinned(t) }
`,
		"function value": `package parseoracle_test
var pp = perltest.PinnedPerl
func TestHeldC(t *testing.T) { _ = pp(t) }
`,
		"PinnedPerlAt": `package parseoracle_test
func TestHeldB(t *testing.T) { _ = perltest.PinnedPerlAt(t, "testdata/corpus.pin") }
`,
	} {
		t.Run(name, func(t *testing.T) {
			problems := pinnedPerlProblems(t, requireFixtureWorkflow(t), map[string][]byte{
				"internal/parseoracle/x_test.go": []byte(src),
			})
			if len(problems) == 0 {
				t.Errorf("a %s reaching PinnedPerl was not flagged", name)
			}
		})
	}
}

// TestEveryPinnedPerlTestIsRequiredFlagsUnlistedTest: a held test
// named in no REQUIRE step is flagged, even one whose name is a
// prefix-sharing neighbour of a listed one.
func TestEveryPinnedPerlTestIsRequiredFlagsUnlistedTest(t *testing.T) {
	problems := pinnedPerlProblems(t, requireFixtureWorkflow(t), map[string][]byte{
		"internal/parseoracle/r_test.go": []byte(`package parseoracle_test
func TestOracleStderr(t *testing.T) { _ = perltest.PinnedPerl(t) }
`),
	})
	if !anyContains(problems, "TestOracleStderr") {
		t.Errorf("a held test in no REQUIRE step was not flagged; got %q", problems)
	}
}

// TestEveryPinnedPerlTestIsRequiredChecksThePackage: a held test in
// another package, named only by a step that tests internal/parseoracle,
// never runs, and is flagged.
func TestEveryPinnedPerlTestIsRequiredChecksThePackage(t *testing.T) {
	problems := pinnedPerlProblems(t, requireFixtureWorkflow(t), map[string][]byte{
		"internal/other/p_test.go": []byte(`package other
func TestOracle(t *testing.T) { _ = perltest.PinnedPerl(t) }
`),
	})
	if !anyContains(problems, "TestOracle") {
		t.Errorf("a held internal/other test run only against internal/parseoracle was not flagged; got %q", problems)
	}
}

// TestEveryPinnedPerlTestIsRequiredMatchesTheLoop: a REQUIRE step whose
// fail-unless-PASS loop names fewer tests than its -run is flagged, since
// a test it no longer checks can skip unnoticed.
func TestEveryPinnedPerlTestIsRequiredMatchesTheLoop(t *testing.T) {
	var wf workflowFile
	if err := yaml.Unmarshal([]byte(`
jobs:
  oracle:
    steps:
    - name: Run the 5.44-held tests
      env:
        PVM_REQUIRE_PINNED_PERL: '1'
      run: |
        go test ./internal/parseoracle/ -run '^(TestA|TestB)$' -v 2>&1 | tee held.log
        for t in TestA; do grep -q "^--- PASS: $t (" held.log; done
`), &wf); err != nil {
		t.Fatal(err)
	}
	if problems := pinnedPerlProblems(t, wf, nil); !anyContains(problems, "TestB") {
		t.Errorf("a loop that drops TestB from -run was not flagged; got %q", problems)
	}
}

// requireFixtureWorkflow is a workflow with the REQUIRE step's shape: the
// held step naming TestOracle, over internal/parseoracle only.
func requireFixtureWorkflow(t *testing.T) workflowFile {
	t.Helper()
	var wf workflowFile
	if err := yaml.Unmarshal([]byte(`
jobs:
  oracle:
    steps:
    - name: Run the 5.44-held tests
      env:
        PVM_REQUIRE_PINNED_PERL: '1'
      run: |
        go test ./internal/parseoracle/ -run '^(TestOracle)$' -v 2>&1 | tee held.log
        for t in TestOracle; do grep -q "^--- PASS: $t (" held.log; done
`), &wf); err != nil {
		t.Fatal(err)
	}
	return wf
}

func anyContains(list []string, needle string) bool {
	for _, s := range list {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}

var (
	// runPattern is a step's -run, written '^(TestA|TestB)$' so the names
	// can be read back exactly.
	runPattern = regexp.MustCompile(`-run[ =]'\^\(([\w|]+)\)\$'`)
	// loopPattern is a step's fail-unless-PASS loop header.
	loopPattern = regexp.MustCompile(`for \w+ in ([\w\s\\]+?); do`)
	// pkgPattern is a package path handed to go test.
	pkgPattern = regexp.MustCompile(`\./(internal/[\w/]*\w)/?(?:\s|$)`)
)

// requireStep is a step that sets PVM_REQUIRE_PINNED_PERL, read from its
// uncommented script.
type requireStep struct {
	name      string
	run, loop []string
	pkgs      map[string]bool
}

// requireSteps reads every step in wf that sets PVM_REQUIRE_PINNED_PERL.
func requireSteps(wf workflowFile) []requireStep {
	var steps []requireStep
	for _, job := range wf.Jobs {
		for _, step := range job.Steps {
			if step.Env[requirePinnedEnv] == "" {
				continue
			}
			body := uncommented(step.Run)
			s := requireStep{name: step.Name, pkgs: map[string]bool{}}
			if m := runPattern.FindStringSubmatch(body); m != nil {
				s.run = strings.Split(m[1], "|")
			}
			if m := loopPattern.FindStringSubmatch(body); m != nil {
				s.loop = strings.Fields(strings.ReplaceAll(m[1], `\`, " "))
			}
			for _, m := range pkgPattern.FindAllStringSubmatch(body, -1) {
				s.pkgs[m[1]] = true
			}
			steps = append(steps, s)
		}
	}
	return steps
}

// pinnedPerlProblems checks files (keyed by repository path) against wf:
// every Test function that calls PinnedPerl must be named in some REQUIRE
// step's -run whose package list holds its package, no other function may
// call PinnedPerl, and each REQUIRE step's loop must name exactly its -run.
func pinnedPerlProblems(t *testing.T, wf workflowFile, files map[string][]byte) []string {
	t.Helper()
	var problems []string
	steps := requireSteps(wf)
	if len(steps) == 0 {
		problems = append(problems, "no step sets "+requirePinnedEnv)
	}
	for _, s := range steps {
		if len(s.run) == 0 {
			problems = append(problems, fmt.Sprintf("step %q sets %s but has no -run '^(...)$' to read", s.name, requirePinnedEnv))
		}
		if !sameNames(s.run, s.loop) {
			problems = append(problems, fmt.Sprintf("step %q runs %v but its fail-unless-PASS loop checks %v",
				s.name, s.run, s.loop))
		}
	}

	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	fset := token.NewFileSet()
	for _, path := range paths {
		f, err := parser.ParseFile(fset, path, files[path], 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", path, err)
		}
		pkg := pathpkg.Dir(path)
		if pathpkg.Base(path) != pinnedPerlAtFile && references(f, "PinnedPerlAt") {
			problems = append(problems, fmt.Sprintf("%s refers to PinnedPerlAt, which only %s may: "+
				"elsewhere it reaches a pinned perl that no REQUIRE step holds", path, pinnedPerlAtFile))
		}
		for _, decl := range f.Decls {
			if !references(decl, "PinnedPerl") {
				continue
			}
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") {
				problems = append(problems, fmt.Sprintf("%s: %s refers to PinnedPerl, but only a test "+
					"function may; take a perltest.Perl parameter instead so the test that uses it is "+
					"visible", path, declName(decl)))
				continue
			}
			name := fn.Name.Name
			covered := false
			for _, s := range steps {
				if s.pkgs[pkg] && containsName(s.run, name) {
					covered = true
				}
			}
			if !covered {
				problems = append(problems, fmt.Sprintf("%s: %s calls PinnedPerl, but no step that sets %s "+
					"names it in -run with ./%s/ in its package list, so CI never requires it to run",
					path, name, requirePinnedEnv, pkg))
			}
		}
	}
	return problems
}

// pinnedPerlAtFile is the one test file that may use PinnedPerlAt: its
// tests write their own pins, so none is held to the committed one.
const pinnedPerlAtFile = "givenperl_test.go"

// references reports whether node names the identifier name anywhere: a
// call, a package selector, a function value, a func literal's body.
// Matching references rather than calls is what keeps `var pp =
// perltest.PinnedPerl` from hiding the tests that call pp.
func references(node ast.Node, name string) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// declName names a declaration for a problem message.
func declName(decl ast.Decl) string {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return d.Name.Name
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			if v, ok := spec.(*ast.ValueSpec); ok && len(v.Names) > 0 {
				return v.Names[0].Name
			}
		}
	}
	return "a declaration"
}

func containsName(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}

// sameNames reports whether a and b hold the same names, in any order.
func sameNames(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for _, n := range a {
		if !containsName(b, n) {
			return false
		}
	}
	return true
}

// The two perls CI installs, each from its own pin. The parse oracle is
// judged by corpus.pin's perl; the .tpm libraries, the conformance corpus
// and the CORE.tpm check are judged by perl 5.42.0, from perl542.pin.
const (
	oraclePin  = "internal/parseoracle/testdata/corpus.pin"
	perl542Pin = "internal/perltest/testdata/perl542.pin"
)

// workflowPerls names every job in every workflow and the pin its perl is
// installed from, "" for a job that installs none. A job added later is
// unclassified until it is named here, which fails the build.
var workflowPerls = map[string]string{
	"build-perl-binaries.yml/prepare":      "",
	"build-perl-binaries.yml/build":        "",
	"build-perl-binaries.yml/upload":       "",
	"build-perl-binaries.yml/summary":      "",
	"ci.yml/test":                          perl542Pin,
	"ci.yml/ratchets":                      perl542Pin,
	"ci.yml/smoke-test":                    "",
	"chart-ratchet.yml/chart-ratchet":      perl542Pin,
	"parse-fidelity.yml/oracle":            oraclePin,
	"parser-fuzz.yml/fuzz-chart-recognize": "",
	"release.yml/build-matrix":             "",
	"release.yml/create-release":           "",
}

var (
	// perlVersionOutput is the only perl-version a setup-perl step may
	// take: the output of a step in the same job that read a pin.
	perlVersionOutput = regexp.MustCompile(`^\$\{\{\s*steps\.([\w-]+)\.outputs\.perl_version\s*\}\}$`)
	// pinScriptCall is the pin script's invocation, with its optional pin
	// argument; corpus.pin is the script's default.
	pinScriptCall = regexp.MustCompile(`sh \.github/scripts/parseoracle-pin\.sh(?:[ \t]+([^\s>]+))?[ \t]*>>`)
)

// installedPin is the pin each actions-setup-perl step in job installs
// from, as repository paths, with the problems found tracing them.
func installedPin(job workflowJob) ([]string, []string) {
	var pins, problems []string
	for _, step := range job.Steps {
		if !strings.HasPrefix(step.Uses, "shogo82148/actions-setup-perl@") {
			continue
		}
		m := perlVersionOutput.FindStringSubmatch(step.With["perl-version"])
		if m == nil {
			problems = append(problems, fmt.Sprintf("step %q installs perl-version %q, not a pin's perl_version",
				step.Name, step.With["perl-version"]))
			continue
		}
		found := false
		for _, src := range job.Steps {
			if src.ID != m[1] {
				continue
			}
			found = true
			call := pinScriptCall.FindStringSubmatch(uncommented(src.Run))
			switch {
			case call == nil:
				problems = append(problems, fmt.Sprintf("step %q does not read a pin with %s", src.Name, pinScript))
			case call[1] == "":
				pins = append(pins, oraclePin)
			default:
				pins = append(pins, call[1])
			}
		}
		if !found {
			problems = append(problems, fmt.Sprintf("step %q reads steps.%s, which no step in its job is", step.Name, m[1]))
		}
	}
	return pins, problems
}

// readsPin reports whether the script run names pin, by its path or, for
// corpus.pin, by calling the pin script with no argument.
func readsPin(run, pin string) bool {
	body := uncommented(run)
	if strings.Contains(body, pin) {
		return true
	}
	if pin != oraclePin {
		return false
	}
	for _, call := range pinScriptCall.FindAllStringSubmatch(body, -1) {
		if call[1] == "" {
			return true
		}
	}
	return false
}

// workflowPinProblems checks every job in workflows (keyed by file name)
// against want: each job is classified, installs perl from exactly its
// pin, and never names the other pin.
func workflowPinProblems(workflows map[string]workflowFile, want map[string]string) []string {
	var problems []string
	seen := map[string]bool{}
	for file, wf := range workflows {
		for name, job := range wf.Jobs {
			key := file + "/" + name
			seen[key] = true
			pin, ok := want[key]
			if !ok {
				problems = append(problems, fmt.Sprintf("%s is not classified: name the perl it installs in workflowPerls", key))
				continue
			}
			pins, traced := installedPin(job)
			for _, p := range traced {
				problems = append(problems, key+": "+p)
			}
			if pin == "" && len(pins) > 0 {
				problems = append(problems, fmt.Sprintf("%s installs perl from %v, but is classified as installing none", key, pins))
			}
			if pin != "" && len(pins) == 0 && len(traced) == 0 {
				problems = append(problems, fmt.Sprintf("%s installs no perl, but is classified as installing %s's", key, pin))
			}
			for _, p := range pins {
				if p != pin {
					problems = append(problems, fmt.Sprintf("%s installs perl from %s, want %s", key, p, pin))
				}
			}
			if pin == "" {
				continue
			}
			// The full path, since t1corpus.pin ends in corpus.pin too.
			other := oraclePin
			if pin == oraclePin {
				other = perl542Pin
			}
			for _, step := range job.Steps {
				if readsPin(step.Run, other) {
					problems = append(problems, fmt.Sprintf("%s step %q reads %s, the other perl's pin", key, step.Name, other))
				}
			}
		}
	}
	for key := range want {
		if !seen[key] {
			problems = append(problems, fmt.Sprintf("workflowPerls names %s, which no workflow has", key))
		}
	}
	sort.Strings(problems)
	return problems
}

// TestCIWorkflowsPinTheirPerls: the oracle's job installs corpus.pin's
// perl, and ci.yml's jobs -- the Test matrix, whose go test ./... runs the
// conformance and CORE.tpm checks, and "Ratchets (corpus-backed)" -- install
// perl 5.42.0 from perl542.pin. Both pins measure the same perl5 corpus.
func TestCIWorkflowsPinTheirPerls(t *testing.T) {
	paths, err := filepath.Glob(repoFile(t, ".github", "workflows", "*.yml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no workflows found: %v", err)
	}
	workflows := map[string]workflowFile{}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var wf workflowFile
		if err := yaml.Unmarshal(data, &wf); err != nil {
			t.Fatalf("%s is not valid YAML: %v", path, err)
		}
		workflows[filepath.Base(path)] = wf
	}
	for _, p := range workflowPinProblems(workflows, workflowPerls) {
		t.Error(p)
	}

	oracle, err := parseoracle.ReadPin(repoFile(t, oraclePin))
	if err != nil {
		t.Fatal(err)
	}
	p542, err := parseoracle.ReadPin(repoFile(t, perl542Pin))
	if err != nil {
		t.Fatal(err)
	}
	if p542.Interpreter != "5.042000" {
		t.Errorf("%s pins %s; the 5.42 jobs judge the .tpm libraries with 5.042000", perl542Pin, p542.Interpreter)
	}
	if p542.Revision != oracle.Revision {
		t.Errorf("%s records perl5 at %s and %s at %s: the ratchets job and the oracle measure one corpus",
			perl542Pin, p542.Revision, oraclePin, oracle.Revision)
	}
}

// TestCIWorkflowsPinTheirPerlsRejectsSharedPin: a 5.42 job that installs
// from, or reads, corpus.pin fails, and so does the oracle job reading
// perl542.pin.
func TestCIWorkflowsPinTheirPerlsRejectsSharedPin(t *testing.T) {
	as542 := map[string]string{"w.yml/test": perl542Pin}
	asOracle := map[string]string{"w.yml/test": oraclePin}
	for name, tc := range map[string]struct {
		want map[string]string
		body string
	}{
		"5.42 job installs from corpus.pin": {as542, `
jobs:
  test:
    steps:
    - id: perlpin
      run: sh .github/scripts/parseoracle-pin.sh >> "$GITHUB_OUTPUT"
    - uses: shogo82148/actions-setup-perl@v1
      with:
        perl-version: ${{ steps.perlpin.outputs.perl_version }}
`},
		"5.42 job reads corpus.pin": {as542, `
jobs:
  test:
    steps:
    - id: perlpin
      run: sh .github/scripts/parseoracle-pin.sh internal/perltest/testdata/perl542.pin >> "$GITHUB_OUTPUT"
    - uses: shogo82148/actions-setup-perl@v1
      with:
        perl-version: ${{ steps.perlpin.outputs.perl_version }}
    - run: grep revision internal/parseoracle/testdata/corpus.pin
`},
		"5.42 job reads corpus.pin through the script's default": {as542, `
jobs:
  test:
    steps:
    - id: perlpin
      run: sh .github/scripts/parseoracle-pin.sh internal/perltest/testdata/perl542.pin >> "$GITHUB_OUTPUT"
    - id: opin
      run: sh .github/scripts/parseoracle-pin.sh >> "$GITHUB_OUTPUT"
    - uses: actions/checkout@v5
      with:
        ref: ${{ steps.opin.outputs.revision }}
    - uses: shogo82148/actions-setup-perl@v1
      with:
        perl-version: ${{ steps.perlpin.outputs.perl_version }}
        multi-thread: ${{ steps.opin.outputs.threads == 'define' }}
`},
		"5.42 job names its own version": {as542, `
jobs:
  test:
    steps:
    - uses: shogo82148/actions-setup-perl@v1
      with:
        perl-version: '5.42.0'
`},
		"oracle job installs from perl542.pin": {asOracle, `
jobs:
  test:
    steps:
    - id: pin
      run: sh .github/scripts/parseoracle-pin.sh internal/perltest/testdata/perl542.pin >> "$GITHUB_OUTPUT"
    - uses: shogo82148/actions-setup-perl@v1
      with:
        perl-version: ${{ steps.pin.outputs.perl_version }}
`},
		"oracle job reads perl542.pin": {asOracle, `
jobs:
  test:
    steps:
    - id: pin
      run: sh .github/scripts/parseoracle-pin.sh >> "$GITHUB_OUTPUT"
    - uses: shogo82148/actions-setup-perl@v1
      with:
        perl-version: ${{ steps.pin.outputs.perl_version }}
    - run: cat internal/perltest/testdata/perl542.pin
`},
	} {
		t.Run(name, func(t *testing.T) {
			var wf workflowFile
			if err := yaml.Unmarshal([]byte(tc.body), &wf); err != nil {
				t.Fatal(err)
			}
			if problems := workflowPinProblems(map[string]workflowFile{"w.yml": wf}, tc.want); len(problems) == 0 {
				t.Errorf("%s passed the workflow pin check", name)
			}
		})
	}
}
