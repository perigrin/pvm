// ABOUTME: Tests that "pvm tool run" is pvx
// ABOUTME: Runs a real tool with flags of its own

package pvm

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/cli"
)

func TestToolRunIsPvx(t *testing.T) {
	perlExe, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	cli.ResetGlobalState()
	t.Cleanup(cli.ResetGlobalState)
	t.Chdir(t.TempDir())

	var out bytes.Buffer
	cmd := newToolCommand()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"run", "-p", perlExe, "perl", "-le", "print qq(<@ARGV>)", "--", "-v", "--local"})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, "<-v --local>", strings.TrimSpace(out.String()))
}
