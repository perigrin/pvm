//go:build !windows

// ABOUTME: Tests that ReadSource reads only regular files of bounded size, so a FIFO or /dev/zero is an error.
// ABOUTME: A cloned repository's path must neither hang psc nor exhaust its memory.

package load

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// TestReadSourceReadsRegularFilesOnly: a FIFO, a symlink to one or to /dev/zero, and a file over maxSourceBytes are
// errors, promptly, while a regular file beside them is read.
func TestReadSourceReadsRegularFilesOnly(t *testing.T) {
	dir := t.TempDir()
	at := func(name string) string { return filepath.Join(dir, name) }
	big, err := os.Create(at("Big.pm"))
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{
		big.Truncate(maxSourceBytes + 1), big.Close(),
		syscall.Mkfifo(at("fifo"), 0o644), os.Symlink("fifo", at("Hang.pm")), os.Symlink("/dev/zero", at("Zero.pm")),
		os.WriteFile(at("Ok.pm"), []byte("package Ok;\n1;\n"), 0o644),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"fifo", "Hang.pm", "Zero.pm", "Big.pm"} {
		done := make(chan error, 1)
		go func() {
			_, err := ReadSource(at(name))
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil {
				t.Errorf("%s was read", name)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("ReadSource hung on %s", name)
		}
	}
	if src, err := ReadSource(at("Ok.pm")); err != nil || string(src) != "package Ok;\n1;\n" {
		t.Errorf("Ok.pm: %q, %v", src, err)
	}
}
