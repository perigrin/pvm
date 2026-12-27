// ABOUTME: Runs bundle export the way the pm binary does
// ABOUTME: The command is mounted under a root that carries the global flags

package pm

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/cli"
)

func TestBundleExport(t *testing.T) {
	perlPath, err := exec.LookPath("perl")
	if err != nil {
		t.Skip("no perl on PATH")
	}
	out := filepath.Join(t.TempDir(), "bundle.json")

	cmd := cli.NewRootCommand("pm", "")
	cmd.AddCommand(NewCommand().Commands()...)
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"bundle", "export", "--perl", perlPath, out})
	require.NoError(t, cmd.Execute(), buf.String())

	data, err := os.ReadFile(out)
	require.NoError(t, err)
	require.True(t, json.Valid(data))
}
