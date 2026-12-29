// ABOUTME: Tests which files count as a terminal.
// ABOUTME: Covers the null device, which a program without input is given.

package cli

import (
	"os"
	"testing"
)

func TestNullDeviceIsNoTerminal(t *testing.T) {
	f, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close() //nolint:errcheck
	if isTerminal(f) {
		t.Error("the null device is taken for a terminal")
	}
}
