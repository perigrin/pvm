// ABOUTME: Tests what pvm module install --version asks for
// ABOUTME: A bare version is that version, not that version or newer

package pm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInstallVersionFlag(t *testing.T) {
	for given, want := range map[string]string{
		"":             "",
		"0.30":         "== 0.30",
		" v1.2.3 ":     "== v1.2.3",
		">= 1.0":       ">= 1.0",
		">= 1.0, != 2": ">= 1.0, != 2",
		"== 0.30":      "== 0.30",
	} {
		assert.Equal(t, want, installVersionConstraint(given), "--version %q", given)
	}
}
