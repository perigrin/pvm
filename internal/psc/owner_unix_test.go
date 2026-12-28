// ABOUTME: Tests that psc fmt keeps a file's owner and group, which only root can see.
// ABOUTME: Without root a file cannot be given to another, and the test is skipped.

//go:build unix

package psc

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReplaceKeepsOwner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.pl")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0o640))
	if err := os.Chown(path, 12345, 23456); err != nil {
		t.Skip(err)
	}
	require.NoError(t, os.Chmod(path, 0o640|os.ModeSetuid))
	require.NoError(t, replace(path, []byte("old"), []byte("new")))
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, []uint32{12345, 23456}, []uint32{info.Sys().(*syscall.Stat_t).Uid, info.Sys().(*syscall.Stat_t).Gid})
	assert.Equal(t, 0o640|os.ModeSetuid, info.Mode())
}
