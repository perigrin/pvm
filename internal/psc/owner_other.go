// ABOUTME: Where there is no Unix owner and group, a file that replaces another has nothing of them to keep.
// ABOUTME: owner_unix.go does it on Unix.

//go:build !unix

package psc

import "os"

func keepOwner(*os.File, os.FileInfo) bool { return true }
