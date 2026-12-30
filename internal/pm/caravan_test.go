// ABOUTME: Compares pvm's cpanfile.snapshot with the one Caravan writes, and has each install from the other's
// ABOUTME: Needs the network and a Caravan: PVM_CARAVAN=/path/to/caravan go test ./internal/pm -run Caravan

package pm

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"tamarou.com/pvm/internal/perl"
)

// The version the comparison is made with. Where a later one differs, ask
// Carton which of the two is right.
const caravanVersion = "caravan 1.0.2"

func TestSnapshotIsCaravans(t *testing.T) {
	caravan := os.Getenv("PVM_CARAVAN")
	if caravan == "" {
		t.Skip("PVM_CARAVAN does not name a caravan")
	}
	out, err := exec.Command(caravan, "--version").Output()
	require.NoError(t, err)
	require.Equal(t, caravanVersion+"\n", string(out))
	// pvm's own choice; PVM_PERL_VERSION gives another
	perlPath, err := perl.GetCurrentPerlPath()
	require.NoError(t, err)
	// Caravan hides what a perl has beside its core while it builds, and pvm
	// does not. JSON::MaybeXS asks for less where it finds JSON::XS.
	if exec.Command(perlPath, "-MJSON::XS", "-e1").Run() == nil {
		t.Skipf("%s has JSON::XS, as Apple's does", perlPath)
	}
	for _, name := range []string{"XDG_CACHE_HOME", "CARAVAN_HOME"} {
		t.Setenv(name, t.TempDir())
	}
	t.Setenv("CARAVAN_PERL", perlPath)
	t.Setenv("CARAVAN_NO_AUDIT", "1")
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command(caravan, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
	}
	same := func(want, got string) {
		t.Helper()
		for _, name := range []string{"cpanfile.snapshot", "cpanfile.snapshot.sha256"} {
			a, err := os.ReadFile(filepath.Join(want, name))
			require.NoError(t, err)
			b, err := os.ReadFile(filepath.Join(got, name))
			require.NoError(t, err)
			assert.Equal(t, string(a), string(b), name)
		}
	}
	// Quoting of each kind, an exact older version, Module::Build::Tiny, and a
	// distribution that adds a requirement when it is configured.
	cpanfile := []byte(`requires 'Try::Tiny', '== 0.30';
requires "Path::Tiny", "0.100";
requires q(JSON::MaybeXS);
requires 'Module::Build::Tiny';
on develop => sub { requires 'Test::Deep'; };
`)
	theirs, ours := t.TempDir(), t.TempDir()
	for _, dir := range []string{theirs, ours} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "cpanfile"), cpanfile, 0o644))
	}
	run(theirs, "install")

	t.Chdir(ours)
	sync := newSyncCommand()
	sync.SetArgs(nil)
	require.NoError(t, sync.ExecuteContext(context.Background()))
	same(theirs, ours)
	run(ours, "install", "--frozen")

	// Installing from theirs gives what theirs says.
	manager := NewCpanfileManager(filepath.Join(theirs, "cpanfile"))
	snapshot, err := manager.ReadSnapshot()
	require.NoError(t, err)
	fromTheirs := filepath.Join(t.TempDir(), "local")
	require.NoError(t, installLocked(context.Background(), snapshot, perlPath, fromTheirs, "https://cpan.metacpan.org", func(string) {}))
	again, err := manager.GenerateSnapshot(context.Background(), perlPath, fromTheirs)
	require.NoError(t, err)
	assert.Equal(t, snapshot, again)
}
