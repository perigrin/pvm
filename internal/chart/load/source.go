// ABOUTME: Reads one Perl source file from disk, for the loader and for psc: a regular file of bounded size.
// ABOUTME: A cloned repository's path must neither hang psc nor exhaust its memory.

package load

import (
	"fmt"
	"io"
	"os"
)

// maxSourceBytes is the largest file ReadSource reads: ten times perl
// 5.42's largest library file, Module/CoreList.pm at 1.2 MB.
const maxSourceBytes = 16 << 20

// ReadSource reads the Perl source at path, which must be a regular file
// of at most maxSourceBytes. A cloned repository is untrusted: a FIFO
// named as a module would block the read forever, and a link to
// /dev/zero would never end it.
//
// shortcut: the file is stat'ed by name and then opened, so a FIFO
// swapped in between still blocks the open; O_NONBLOCK closes that
// window where the platform has it, if a repository being rewritten
// while psc reads it matters.
func ReadSource(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	if info.Size() > maxSourceBytes {
		return nil, fmt.Errorf("%s is larger than %d bytes", path, maxSourceBytes)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	src, err := io.ReadAll(io.LimitReader(f, maxSourceBytes+1))
	if err != nil {
		return nil, err
	}
	if len(src) > maxSourceBytes {
		return nil, fmt.Errorf("%s is larger than %d bytes", path, maxSourceBytes)
	}
	return src, nil
}
