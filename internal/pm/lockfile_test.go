// ABOUTME: Tests that pvm reads and writes cpanfile.snapshot as Caravan does
// ABOUTME: testdata/caravan-1.0.2 holds the two files Caravan 1.0.2 wrote for one cpanfile

package pm

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSnapshotRoundTripsCaravansFiles(t *testing.T) {
	dir := t.TempDir()
	want := map[string]string{}
	for _, name := range []string{"cpanfile.snapshot", "cpanfile.snapshot.sha256"} {
		body, err := os.ReadFile(filepath.Join("testdata", "caravan-1.0.2", name))
		require.NoError(t, err)
		want[name] = string(body)
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), body, 0o644))
	}
	manager := NewCpanfileManager(filepath.Join(dir, "cpanfile"))
	snapshot, err := manager.ReadSnapshot()
	require.NoError(t, err)
	tiny := snapshot.Distributions["Try-Tiny-0.32"]
	assert.Equal(t, "E/ET/ETHER/Try-Tiny-0.32.tar.gz", tiny.Pathname)
	assert.Equal(t, map[string]string{"Try::Tiny": "0.32"}, tiny.Provides)
	assert.Equal(t, "5.57", tiny.Requirements["Exporter"])
	assert.Len(t, tiny.Checksum, 64)

	for name := range want {
		require.NoError(t, os.Remove(filepath.Join(dir, name)))
	}
	require.NoError(t, manager.WriteSnapshot(snapshot))
	for name, body := range want {
		got, err := os.ReadFile(filepath.Join(dir, name))
		require.NoError(t, err)
		assert.Equal(t, body, string(got), name)
	}
}

func TestReadSnapshotRefusesWhatItCannotTrust(t *testing.T) {
	for body, want := range map[string]string{
		"# carton snapshot format v1.0\nDISTRIBUTIONS\n":                                              "made up",
		"# carton snapshot format: version 2.0\nDISTRIBUTIONS\n":                                      "version 2.0",
		"# carton snapshot format: version 1.0\nDISTRIBUTIONS\n<<<<<<< HEAD\n":                        "line 3",
		"# carton snapshot format: version 1.0\nDISTRIBUTIONS\n  Foo-1\n    provides:\n      Foo 1\n": "Foo-1",
		"": "empty",
	} {
		path := filepath.Join(t.TempDir(), "cpanfile")
		require.NoError(t, os.WriteFile(path+".snapshot", []byte(body), 0o644))
		_, err := NewCpanfileManager(path).ReadSnapshot()
		require.Error(t, err, body)
		assert.Contains(t, err.Error(), want)
	}
}

func TestASnapshotOfNothingRoundTrips(t *testing.T) {
	manager := NewCpanfileManager(filepath.Join(t.TempDir(), "cpanfile"))
	empty := &Snapshot{Distributions: map[string]SnapshotEntry{}}
	require.NoError(t, manager.WriteSnapshot(empty))
	got, err := manager.ReadSnapshot()
	require.NoError(t, err)
	assert.Equal(t, empty, got)
}

func TestResolveModulesReadsTheVersions(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("cpanfile", []byte(`requires "Path::Tiny", "0.100"; on develop => sub { requires 'Test::Deep', '== 1.1' };`), 0o644))
	names, versions, err := resolveModules(nil, false)
	require.NoError(t, err)
	assert.Equal(t, []string{"Path::Tiny"}, names)
	assert.Equal(t, map[string]string{"Path::Tiny": "0.100"}, versions)
	names, versions, err = resolveModules(nil, true)
	require.NoError(t, err)
	assert.Equal(t, []string{"Path::Tiny", "Test::Deep"}, names)
	assert.Equal(t, "== 1.1", versions["Test::Deep"])
	names, versions, err = resolveModules([]string{"Any::Module"}, false)
	require.NoError(t, err)
	assert.Equal(t, []string{"Any::Module"}, names)
	assert.Empty(t, versions)
}
