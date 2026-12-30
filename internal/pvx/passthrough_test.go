// ABOUTME: Checks that pvx gets out of the way of the command it runs
// ABOUTME: Covers output as it is written, both streams, input and exit codes

package pvx

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/cli"
)

func TestExitCodeIsTheCommands(t *testing.T) {
	perlExe := inProject(t)
	require.NoError(t, os.WriteFile("exit.pl", []byte("exit shift"), 0o644))

	for _, args := range [][]string{
		{"exit.pl", "7"},
		{"-e", "exit 7"},
		{"perl", "-e", "exit 7"},
	} {
		out, code := runPvx(t, append([]string{"-p", perlExe}, args...)...)
		assert.Equal(t, 7, code, args)
		assert.Empty(t, out, args)
	}

	if runtime.GOOS != "windows" {
		_, code := runPvx(t, "-p", perlExe, "-e", "kill 9, $$; sleep 5")
		assert.Equal(t, 128+9, code, "as a shell reports a signal")
	}
}

func TestOutputAppearsAsItIsWritten(t *testing.T) {
	perlExe := inProject(t)
	require.NoError(t, os.WriteFile("wait.pl", []byte(
		`$| = 1; print "first\n"; my $n = 0; until (-e "go") { die "nobody read it\n" if $n++ > 100; select undef, undef, undef, 0.1 } print "last\n"`), 0o644))
	cli.ResetGlobalState()
	t.Cleanup(cli.ResetGlobalState)

	reader, writer := io.Pipe()
	cmd := NewCommand()
	cmd.SetOut(writer)
	cmd.SetErr(writer)
	cmd.SetArgs([]string{"-p", perlExe, "wait.pl"})
	done := make(chan error, 1)
	go func() {
		err := cmd.Execute()
		writer.Close()
		done <- err
	}()

	first := make([]byte, 5)
	_, err := io.ReadFull(reader, first)
	require.NoError(t, err)
	assert.Equal(t, "first", string(first))
	require.NoError(t, os.WriteFile("go", nil, 0o644)) // the script ends only now
	rest, err := io.ReadAll(reader)
	require.NoError(t, err)
	assert.Contains(t, string(rest), "last")
	require.NoError(t, <-done)
}

func TestStreamsStayApart(t *testing.T) {
	perlExe := inProject(t)
	cli.ResetGlobalState()
	t.Cleanup(cli.ResetGlobalState)

	var stdout, stderr bytes.Buffer
	cmd := NewCommand()
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetIn(bytes.NewBufferString("typed"))
	cmd.SetArgs([]string{"-p", perlExe, "-e", `print <STDIN>; print STDERR "oops"`})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, "typed", stdout.String())
	assert.Equal(t, "oops", stderr.String())
}

// A server or a long import runs until it is done. A caller can set a limit.
func TestOnlyACallerSetsATimeLimit(t *testing.T) {
	perlExe := isolatePvx(t)
	script := filepath.Join(t.TempDir(), "sleep.pl")
	require.NoError(t, os.WriteFile(script, []byte("sleep 20"), 0o644))

	start := time.Now()
	_, err := ExecuteScript(&ExecutionOptions{
		PerlVersion: perlExe, ScriptPath: script, IsolationLevel: IsolationGlobal, Timeout: 200 * time.Millisecond,
	})
	require.ErrorContains(t, err, "timed out after 200ms")
	assert.Less(t, time.Since(start), 10*time.Second)
}
