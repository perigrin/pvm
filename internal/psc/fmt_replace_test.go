// ABOUTME: Tests how psc fmt puts a formatted file in the place of the one it read: in one step, or not at all.
// ABOUTME: What it leaves is looked at after each way it can fail: an edit made meanwhile and a read-only file.

package psc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReplace(t *testing.T) {
	file := func(t *testing.T, mode os.FileMode) string {
		path := filepath.Join(t.TempDir(), "a.pl")
		require.NoError(t, os.WriteFile(path, []byte("old"), mode))
		return path
	}
	holds := func(t *testing.T, path, want string) {
		t.Helper()
		got, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, want, string(got))
	}
	alone := func(t *testing.T, path string, n int) {
		t.Helper()
		names, err := os.ReadDir(filepath.Dir(path))
		require.NoError(t, err)
		assert.Len(t, names, n, "a temporary file is left")
	}

	t.Run("in one step", func(t *testing.T) {
		path := file(t, 0o640)
		link := path + ".link"
		if err := os.Link(path, link); err != nil {
			t.Skip(err)
		}
		require.NoError(t, replace(path, []byte("old"), []byte("new")))
		holds(t, path, "new")
		holds(t, link, "old") // so the old file was not written to
		alone(t, path, 2)
	})
	t.Run("not over an edit made meanwhile", func(t *testing.T) {
		path := file(t, 0o640)
		assert.ErrorContains(t, replace(path, []byte("what was read"), []byte("new")), "changed while")
		holds(t, path, "old")
		alone(t, path, 1)
	})
	t.Run("not a read-only file", func(t *testing.T) {
		path := file(t, 0o440)
		assert.ErrorContains(t, replace(path, []byte("old"), []byte("new")), "read-only")
		holds(t, path, "old")
		alone(t, path, 1)
	})
	t.Run("a file that gets another owner does not run as that one", func(t *testing.T) {
		defer func(was func(*os.File, os.FileInfo) bool) { giveOwner = was }(giveOwner)
		giveOwner = func(*os.File, os.FileInfo) bool { return false }
		path := file(t, 0o640)
		require.NoError(t, os.Chmod(path, 0o750|os.ModeSetuid|os.ModeSetgid))
		require.NoError(t, replace(path, []byte("old"), []byte("new")))
		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Zero(t, info.Mode()&(os.ModeSetuid|os.ModeSetgid))
		holds(t, path, "new")
	})
}
