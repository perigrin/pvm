// ABOUTME: Installs from a snapshot and makes one again, with a real perl
// ABOUTME: The archives come from a local server that stands for a CPAN mirror

package pm

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// lockedMirror serves Pvm-Base-1.5 and Pvm-App-0.5, which needs it to be built.
func lockedMirror(t *testing.T) (url string, snapshot *Snapshot, downloads *atomic.Int32) {
	t.Helper()
	for _, tool := range []string{"perl", "make"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("no %s on PATH", tool)
		}
	}
	for _, name := range []string{"XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, t.TempDir())
	}
	archives := map[string][]byte{}
	snapshot = &Snapshot{Distributions: map[string]SnapshotEntry{}}
	add := func(name, version, use, requires string, requirements map[string]string) {
		dist := "Pvm-" + name + "-" + version
		var body bytes.Buffer
		gz := gzip.NewWriter(&body)
		tw := tar.NewWriter(gz)
		for _, file := range [][2]string{
			{"Makefile.PL", use + "use ExtUtils::MakeMaker; WriteMakefile(NAME => 'Pvm::" + name + "', VERSION_FROM => 'lib/Pvm/" + name + ".pm', PREREQ_PM => {" + requires + "});\n"},
			{"lib/Pvm/" + name + ".pm", "package Pvm::" + name + ";\nour $VERSION = '" + version + "';\n1;\n"},
		} {
			require.NoError(t, tw.WriteHeader(&tar.Header{Name: dist + "/" + file[0], Mode: 0o644, Size: int64(len(file[1])), Typeflag: tar.TypeReg}))
			_, err := tw.Write([]byte(file[1]))
			require.NoError(t, err)
		}
		require.NoError(t, tw.Close())
		require.NoError(t, gz.Close())
		pathname := "T/TE/TESTER/" + dist + ".tar.gz"
		archives["/authors/id/"+pathname] = body.Bytes()
		sum := sha256.Sum256(body.Bytes())
		requirements["ExtUtils::MakeMaker"] = "0"
		snapshot.Distributions[dist] = SnapshotEntry{Distribution: dist, Pathname: pathname, Checksum: hex.EncodeToString(sum[:]),
			Provides: map[string]string{"Pvm::" + name: version}, Requirements: requirements}
	}
	add("App", "0.5", "use Pvm::Base;\n", "'Pvm::Base' => '1.2'", map[string]string{"Pvm::Base": "1.2"})
	add("Base", "1.5", "", "", map[string]string{})
	downloads = &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		downloads.Add(1)
		if body, ok := archives[r.URL.Path]; ok {
			_, _ = w.Write(body)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)
	return server.URL, snapshot, downloads
}

func TestInstallLockedThenGenerateGivesTheSameSnapshot(t *testing.T) {
	mirror, snapshot, downloads := lockedMirror(t)
	perlPath, _ := exec.LookPath("perl")
	project := t.TempDir()
	t.Chdir(project)
	installDir := filepath.Join(project, "local")
	var installed []string
	install := func() {
		t.Helper()
		installed = nil
		require.NoError(t, installLocked(context.Background(), snapshot, perlPath, installDir, mirror, func(name string) { installed = append(installed, name) }))
	}
	install()
	assert.Equal(t, []string{"Pvm-Base-1.5", "Pvm-App-0.5"}, installed, "what a release needs comes first")

	require.NoError(t, os.WriteFile("cpanfile", []byte("requires \"Pvm::App\", '0.4';\n"), 0o644))
	manager := NewCpanfileManager(filepath.Join(project, "cpanfile"))
	again, err := manager.GenerateSnapshot(context.Background(), perlPath, installDir)
	require.NoError(t, err)
	assert.Equal(t, snapshot, again)

	before := downloads.Load()
	install()
	assert.Empty(t, installed, "the second time there is nothing to do")
	assert.Equal(t, before, downloads.Load())

	for body, want := range map[string]string{
		"requires 'Pvm::App', '0.6';":  "Pvm::App 0.6",
		"requires 'Pvm::Other';":       "Pvm::Other",
		"requires 'Pvm::App', '== 9';": "Pvm-App-0.5 is installed",
	} {
		require.NoError(t, os.WriteFile("cpanfile", []byte(body), 0o644))
		_, err := manager.GenerateSnapshot(context.Background(), perlPath, installDir)
		require.Error(t, err, body)
		assert.Contains(t, err.Error(), want)
	}
}

func TestInstallLockedRefusesAChangedArchive(t *testing.T) {
	mirror, snapshot, _ := lockedMirror(t)
	perlPath, _ := exec.LookPath("perl")
	t.Chdir(t.TempDir())
	entry := snapshot.Distributions["Pvm-Base-1.5"]
	entry.Checksum = strings.Repeat("0", 64)
	snapshot.Distributions["Pvm-Base-1.5"] = entry
	var installed []string
	err := installLocked(context.Background(), snapshot, perlPath, filepath.Join(t.TempDir(), "local"), mirror, func(name string) { installed = append(installed, name) })
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Pvm-Base-1.5")
	assert.Contains(t, err.Error(), "checksum")
	assert.Empty(t, installed, "nor what needs it")
}
