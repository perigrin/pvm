// ABOUTME: Tests that the PR #486 review fixes add no false positive to psc check: each repro of perl 5.42's lib is silent, each control still reported.
// ABOUTME: The repros and controls are testdata/review_regressions; perl 5.42 -w is silent on each repro and warns on each control.

package psc_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// diagLine matches a diagnostic psc check prints: file:line:col: severity.
var diagLine = regexp.MustCompile(`(?m)^\S+:\d+:\d+: (error|warning|info): .*$`)

// TestReviewFixesAddNoFalsePositives: psc check over perl 5.42's lib drew
// 75 lines after the review fixes that it did not before them. Each
// repro here is one root cause of them, in the shape the lib has it, and
// perl 5.42 -w is silent on each, so psc check must be too. Each control
// is the same rule where perl 5.42 -w warns, and psc check must still
// report it at the line perl names. Where the control's undef is one the
// call only may return, it is reported under --warn-possible-undef and
// silent without it. The controls of first_element.pl and handle_name.pl
// are rows of internal/infer's TestAcceptedLostReports.
func TestReviewFixesAddNoFalsePositives(t *testing.T) {
	isolatePerl(t)
	cases := []struct {
		file     string
		want     string // the line:col a control is reported at; "" for a repro
		possible bool   // reported only under --warn-possible-undef
	}{
		{"truthy.pl", "", false},
		{"truthy_control.pl", "t.pl:10:11: error:", true},
		{"assign_guard.pl", "", false},
		{"assign_guard_control.pl", "t.pl:8:11: error:", true},
		{"loop_exit.pl", "", false},
		{"loop_exit_control.pl", "t.pl:11:7: error:", false},
		{"loop_exits_control.pl", "t.pl:12:7: error:", true},
		{"ternary_guard.pl", "", false},
		{"ternary_guard_control.pl", "t.pl:6:16: error:", true},
		{"modifier.pl", "", false},
		{"modifier_control.pl", "t.pl:8:7: info:", false},
		{"aggregate.pl", "", false},
		{"aggregate_control.pl", "t.pl:8:14: error:", false},
		{"first_element.pl", "", false},
		{"glob_value.pl", "", false},
		{"glob_value_control.pl", "t.pl:7:11: error:", false},
		{"ref_eq.pl", "", false},
		{"ref_eq_control.pl", "t.pl:6:14: error:", false},
		{"closure_scope.pl", "", false},
		{"closure_scope_control.pl", "t.pl:7:46: error:", false},
		{"list_assign.pl", "", false},
		{"list_assign_control.pl", "t.pl:8:10: error:", false},
		{"handle_name.pl", "", false},
		{"vstring.pl", "", false},
		{"vstring_control.pl", "t.pl:6:7: warning:", false},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join("testdata", "review_regressions", c.file))
			require.NoError(t, err)
			diags := diagLine.FindAllString(runCheckOn(t, string(source)), -1)
			if c.want == "" {
				assert.Empty(t, diags, "perl 5.42 -w is silent on %s", c.file)
				return
			}
			if c.possible {
				assert.Empty(t, diags, "%s: the undef is only possible", c.file)
				diags = diagLine.FindAllString(runCheckOn(t, string(source), "--warn-possible-undef"), -1)
			}
			found := false
			for _, d := range diags {
				if strings.Contains(d, string(filepath.Separator)+c.want) {
					found = true
				}
			}
			assert.True(t, found, "control: %s is reported at %s, as perl 5.42 -w warns there; got %q", c.file, c.want, diags)
		})
	}
}
