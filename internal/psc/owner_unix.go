// ABOUTME: Gives a file that replaces another the other's owner and group, on Unix.
// ABOUTME: Only root may give a file away, so for others this mostly keeps the group.

//go:build unix

package psc

import (
	"os"
	"syscall"
)

// keepOwner gives f the owner and group of old, as far as the system allows it, and is whether it has both.
func keepOwner(f *os.File, old os.FileInfo) bool {
	was, ok := old.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	uid, gid := int(was.Uid), int(was.Gid)
	if f.Chown(uid, gid) == nil {
		return true
	}
	_ = f.Chown(-1, gid)
	return false
}
