// ABOUTME: Tests BuiltinShape, a builtin word's shape read from perly's token classes.
// ABOUTME: One word of each shape, and a word no class names a builtin.

package grammar

import "testing"

func TestBuiltinShape(t *testing.T) {
	for word, want := range map[string]string{"time": "niladic", "abs": "unary", "print": "list", "g": ""} {
		if got := BuiltinShape(word); got != want {
			t.Errorf("BuiltinShape(%q) = %q, want %q", word, got, want)
		}
	}
}
