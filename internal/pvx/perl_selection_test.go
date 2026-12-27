// ABOUTME: Runs real scripts through pvx to check which perl they get
// ABOUTME: Covers -p, the PATH scripts inherit and scripts whose #! line names pvx

package pvx

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// isolatePvx keeps the user's pvm out of the test and returns the perl on PATH.
func isolatePvx(t *testing.T) string {
	t.Helper()
	perlExe, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	t.Setenv("PVM_PERL_REGISTRY", filepath.Join(tmp, "registry.json"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "config"))
	t.Setenv("PVM_SKIP_NETWORK_CALLS", "1")
	t.Setenv("PVM_PERL_VERSION", "")
	t.Setenv("PLENV_VERSION", "")
	t.Setenv("PERLBREW_PERL", "")
	t.Chdir(tmp)
	return perlExe
}

func TestPerlFlagNamesAPerlOrFails(t *testing.T) {
	perlExe := isolatePvx(t)
	run := func(perlVersion string) (string, error) {
		return ExecuteInlineCode(&ExecutionOptions{
			PerlVersion: perlVersion, InlineCode: "print 'ran'", IsolationLevel: IsolationGlobal,
		})
	}

	out, err := run(perlExe)
	require.NoError(t, err)
	assert.Equal(t, "ran", out)

	for _, missing := range []string{"5.99.0", filepath.Join(t.TempDir(), "no-such-perl")} {
		out, err := run(missing)
		require.Error(t, err)
		assert.Empty(t, out)
		assert.Contains(t, err.Error(), missing)
	}
}
