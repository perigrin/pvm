// ABOUTME: Measures PSC inference precision against types observed in a real perl run.
// ABOUTME: Perl is the oracle, so no hand-written annotations are needed.

package infer_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/infer/knownmiss"
	"tamarou.com/pvm/internal/types"
)

// RECALL AND PRECISION ARE DIFFERENT MEASUREMENTS, and PSC only had the first.
//
// "96.8% of value nodes typed" says how OFTEN inference answers. It says
// nothing about whether the answer is RIGHT, and the two move independently:
// a change that turns Unknowns into confident-but-wrong types raises coverage
// and makes the checker worse. TypeEvalPy names these recall and precision and
// reports them separately, for exactly that reason.
//
// The hard part is ground truth, since perl has no annotations to harvest. So
// perl itself is the oracle: testdata/precision_corpus.pl runs, records what
// each variable ACTUALLY held, and this test compares that against what PSC
// predicted statically.
//
// The limit is real and worth stating plainly: only executed paths are
// covered. A branch never taken contributes nothing. That is a KNOWN limit,
// where a hand-written expectation table has an unknown one.

type observation struct {
	Line int    `json:"line"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// observedToLattice maps an observed type name to the PSC type it should be.
var observedToLattice = map[string]types.Type{
	"Undef":      types.Undef,
	"Inf":        types.Inf,
	"NaN":        types.NaN,
	"Boolean":    types.Boolean,
	"DualVar":    types.DualVar,
	"Int":        types.Int,
	"Num":        types.Num,
	"Str":        types.Str,
	"Regex":      types.Regex,
	"ScalarRef":  types.ScalarRef,
	"ArrayRef":   types.ArrayRef,
	"HashRef":    types.HashRef,
	"CodeRef":    types.CodeRef,
	"Glob":       types.Glob,
	"GlobRef":    types.GlobRef,
	"BlessedRef": types.BlessedRef,
	"Object":     types.Object,
}

func runObserver(t *testing.T) []observation {
	t.Helper()
	perl, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("perl not found in PATH — the precision oracle runs a real interpreter")
	}

	cmd := exec.Command(perl, "internal/infer/testdata/precision_corpus.pl")
	cmd.Dir = repoRoot(t)
	out, err := cmd.Output()
	var stderr []byte
	if exitErr, ok := err.(*exec.ExitError); ok {
		stderr = exitErr.Stderr
	}
	require.NoError(t, err, "precision corpus failed to run (perl %s): %s", perl, stderr)

	var line string
	for _, l := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "[") {
			line = strings.TrimSpace(l)
		}
	}
	require.NotEmpty(t, line, "observer produced no JSON")

	var obs []observation
	require.NoError(t, json.Unmarshal([]byte(line), &obs), "observer emitted invalid JSON")
	require.NotEmpty(t, obs, "observer recorded nothing")
	return obs
}

// latticeDistance counts how many steps up the subtype chain separate the
// observed type from the inferred one.
//
// It walks the named types between them: Int -> Num -> Str -> Scalar. A
// distance of 1 means PSC gave the immediate supertype, which on the numeric
// spine is exactly the shape a genuine Num-vs-Str confusion takes.
func latticeDistance(observed, inferred types.Type) int {
	chain := []types.Type{types.Int, types.Num, types.Str, types.Scalar, types.List}

	start := -1
	for i, ty := range chain {
		if ty == observed {
			start = i
			break
		}
	}
	if start < 0 {
		return -1 // observed type is not on the scalar spine
	}
	for i := start + 1; i < len(chain); i++ {
		if chain[i] == inferred {
			return i - start
		}
	}
	return -1
}

// repoRoot returns the module root, since the corpus requires the observer by
// a repo-relative path.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	require.NoError(t, err)
	// tests run in internal/infer, two directories below the root, and the
	// separator is the platform's: a "/internal/infer" suffix never matches
	// on Windows.
	return filepath.Dir(filepath.Dir(wd))
}

// TestInferencePrecision reports how often PSC's inferred type agrees with the
// type observed at runtime, and prints every disagreement.
func TestInferencePrecision(t *testing.T) {
	obs := runObserver(t)

	corpus := filepath.Join(repoRoot(t), "internal", "infer", "testdata", "precision_corpus.pl")
	res, err := infer.NewNodeProjectIndex(load.INC{}).AnalyzeFile(corpus)
	require.NoError(t, err)
	st := res.Symbols
	misses := readKnownMisses(t)
	exactAt := map[string]bool{}

	var exact, compatible, wrong, unknown, nearMiss int
	var disagreements []string
	var widened []string

	for _, o := range obs {
		want, ok := observedToLattice[o.Type]
		if !ok {
			t.Fatalf("observed type %q has no lattice mapping", o.Type)
		}

		key := fmt.Sprintf("%s%d:%s", knownmiss.PrecisionPrefix, o.Line, o.Name)
		exactAt[key] = false
		sym, found := st.Lookup(o.Name)
		if !found || sym.Type == types.Unknown {
			unknown++
			continue
		}
		got := sym.Type

		switch {
		case got == want:
			exact++
			exactAt[key] = true
		case types.IsSubtype(want, got):
			// PSC was wider than the observed value but not wrong: an Int
			// really is a Num. Correct, less precise.
			//
			// The DISTANCE matters, and this bucket is less benign than its
			// name suggests. Str is a genuine supertype of Int in this
			// lattice, so a real numeric/string confusion — the single most
			// likely inference defect — lands here looking identical to
			// honest imprecision. bson hit this verifying its own oracle: it
			// injected Str where Int was expected, and the check PASSED
			// because the injection was not wrong, only wider.
			//
			// One hop up the Int -> Num -> Str spine is where a defect would
			// hide; three hops to Scalar is inference declining to commit.
			compatible++
			d := latticeDistance(want, got)
			if d == 1 {
				nearMiss++
			}
			widened = append(widened,
				fmt.Sprintf("  line %d %-9s observed %-9s PSC said %-9s (%d hop)",
					o.Line, o.Name, o.Type, got, d))
		case misses[key] != (knownmiss.Miss{}):
			// A listed miss has the type of a reading perl does not have: it is counted below, not here.
		default:
			wrong++
			disagreements = append(disagreements,
				fmt.Sprintf("  line %d %-9s observed %-9s PSC said %s",
					o.Line, o.Name, o.Type, got))
		}
	}

	total := len(obs)
	pct := func(n int) float64 { return 100 * float64(n) / float64(total) }

	fmt.Printf("\nPRECISION against %d observed values:\n", total)
	fmt.Printf("  exact:      %3d (%.1f%%)\n", exact, pct(exact))
	fmt.Printf("  wider:      %3d (%.1f%%)  correct but less precise\n", compatible, pct(compatible))
	fmt.Printf("    of which one hop: %d — the Int/Num/Str spine, where a real\n", nearMiss)
	fmt.Printf("    numeric-vs-string defect would be indistinguishable\n")
	fmt.Printf("  WRONG:      %3d (%.1f%%)\n", wrong, pct(wrong))
	fmt.Printf("  no answer:  %3d (%.1f%%)\n", unknown, pct(unknown))
	if len(widened) > 0 {
		sort.Strings(widened)
		fmt.Printf("\nwider than observed (correct, less precise):\n%s\n", strings.Join(widened, "\n"))
	}
	if len(disagreements) > 0 {
		sort.Strings(disagreements)
		fmt.Printf("\ndisagreements:\n%s\n", strings.Join(disagreements, "\n"))
	}

	// A wrong answer is the failure that matters: it is worse than saying
	// nothing, because a consumer acts on it.
	assert.Zero(t, wrong,
		"PSC inferred a type the value does not have; see the disagreements above")

	for _, key := range notExact {
		assert.False(t, exactAt[key], "%s is typed exactly now: take it off notExact and raise precisionFloor", key)
	}
	listed, err := listedPrecisionMisses(misses, exactAt)
	assert.NoError(t, err)
	assert.NoError(t, checkPrecisionFloor(exact+listed))
}

// notExact are the corpus's variables AnalyzeNode does not type exactly though it picks no wrong reading: its type is
// wider, or it has none. The floor never counted them, so none can be a known miss.
var notExact = []string{
	knownmiss.PrecisionPrefix + "22:$sum", knownmiss.PrecisionPrefix + "23:$quot", knownmiss.PrecisionPrefix + "55:$deref",
	knownmiss.PrecisionPrefix + "57:$hderef", knownmiss.PrecisionPrefix + "71:$n", knownmiss.PrecisionPrefix + "75:$k",
	knownmiss.PrecisionPrefix + "80:$t_int", knownmiss.PrecisionPrefix + "87:$first", knownmiss.PrecisionPrefix + "123:$aliased",
	knownmiss.PrecisionPrefix + "136:$cap_d", knownmiss.PrecisionPrefix + "159:$md",
}

// listedPrecisionMisses is how many of the variables exactAt scores are known misses, which the floor counts as listed
// and not as lost. A listed one typed exactly, one of notExact, or one the corpus does not hold is an error.
func listedPrecisionMisses(misses knownmiss.List, exactAt map[string]bool) (int, error) {
	n := 0
	for key := range misses {
		if !strings.HasPrefix(key, knownmiss.PrecisionPrefix) {
			continue
		}
		switch exact, scored := exactAt[key]; {
		case !scored:
			return 0, fmt.Errorf("%s: listed as a known miss but the corpus observes no such variable", key)
		case exact:
			return 0, fmt.Errorf("%s: listed as a known miss but typed exactly; take it off the list", key)
		case slices.Contains(notExact, key):
			return 0, fmt.Errorf("%s: listed as a known miss but never typed exactly, so the floor does not count it", key)
		}
		n++
	}
	return n, nil
}

// TestInferencePrecisionKnownMiss: a listed miss counts toward the floor, one not listed does not, and an entry that is
// typed exactly or names no variable of the corpus is an error.
func TestInferencePrecisionKnownMiss(t *testing.T) {
	const lost, fine = knownmiss.PrecisionPrefix + "1:$a", knownmiss.PrecisionPrefix + "2:$b"
	scored := map[string]bool{lost: false, fine: true}
	entry := func(keys ...string) knownmiss.List {
		l := knownmiss.List{}
		for _, k := range keys {
			l[k] = knownmiss.Miss{Fixture: k}
		}
		return l
	}
	n, err := listedPrecisionMisses(entry(lost, "flow/x.pl"), scored)
	require.NoError(t, err)
	assert.Equal(t, 1, n, "the listed variable, and not the fixture")
	assert.NoError(t, checkPrecisionFloor(precisionFloor-1+n), "one exact answer fewer, listed, is at the floor")
	n, err = listedPrecisionMisses(entry(), scored)
	require.NoError(t, err)
	assert.Error(t, checkPrecisionFloor(precisionFloor-1+n), "the same answer lost and not listed is a regression")
	_, err = listedPrecisionMisses(entry(fine), scored)
	assert.ErrorContains(t, err, "typed exactly")
	_, err = listedPrecisionMisses(entry(knownmiss.PrecisionPrefix+"9:$none"), scored)
	assert.ErrorContains(t, err, "no such variable")
	_, err = listedPrecisionMisses(entry(notExact[0]), map[string]bool{notExact[0]: false})
	assert.ErrorContains(t, err, "never typed exactly")
}

// precisionFloor is how many observed values PSC must type exactly: 65 of
// the 76 were exact when the floor was set, and a change that loses one is
// a regression even if nothing it says is wrong.
const precisionFloor = 65

// checkPrecisionFloor returns an error when exact is below precisionFloor.
func checkPrecisionFloor(exact int) error {
	if exact < precisionFloor {
		return fmt.Errorf("PSC is exactly right about %d observed values, fewer than the floor of %d", exact, precisionFloor)
	}
	return nil
}

// TestPrecisionFloorRejectsADrop holds the floor's check to its number: one
// exact answer fewer than the floor fails it, and the floor itself passes.
func TestPrecisionFloorRejectsADrop(t *testing.T) {
	assert.Error(t, checkPrecisionFloor(64), "an exact count of 64 is below the floor")
	assert.NoError(t, checkPrecisionFloor(65), "an exact count of 65 is the floor")
}

// TestObserverNamesBlessedRefAndObject: the observer is the ground truth the
// precision test scores against, so it must name a blessed reference as the
// lattice does. Measured on 5.42: `bless {}` is blessed with reftype HASH (a
// BlessedRef), a `class` instance has reftype OBJECT (an Object), and qr// is
// a Regex. Reporting every blessed value as Object scored a correct
// BlessedRef inference as wider than the truth.
func TestObserverNamesBlessedRefAndObject(t *testing.T) {
	perl, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("perl not found in PATH — the observer runs a real interpreter")
	}
	src := `require "./internal/infer/testdata/observe_types.pl";
my @v = (bless({}, "X"), qr/x/);
push @v, eval q{use experimental "class"; class Obs::C { } Obs::C->new} if $] >= 5.038;
print join(",", map { observe($_) } @v), "\n";`
	cmd := exec.Command(perl, "-e", src)
	cmd.Dir = repoRoot(t)
	out, err := cmd.Output()
	require.NoError(t, err)
	got := strings.Split(strings.TrimSpace(strings.Split(string(out), "\n")[0]), ",")
	assert.Equal(t, "BlessedRef", got[0], "bless {} is a BlessedRef")
	assert.Equal(t, "Regex", got[1], "qr// is a Regex")
	if len(got) > 2 {
		assert.Equal(t, "Object", got[2], "a class instance is an Object")
	}
	for name, want := range map[string]types.Type{"BlessedRef": types.BlessedRef, "Object": types.Object} {
		assert.Equal(t, want, observedToLattice[name], "observedToLattice[%q]", name)
	}
}
