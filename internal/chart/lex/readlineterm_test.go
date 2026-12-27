// ABOUTME: IsReadlineTerm on a few forms measured on perl 5.42.0: a handle, a scalar or nothing between the angles.
// ABOUTME: Anything else between them is a glob.

package lex

import "testing"

func TestIsReadlineTerm(t *testing.T) {
	for s, want := range map[string]bool{
		"<>": true, "<$fh>": true, "<FH>": true, "<STDIN>": true, "<My::Handle>": true, "<hòฟ>": true,
		"<*.c>": false, "<$h{x}>": false, "<a b>": false, "<$>": false,
	} {
		if got := IsReadlineTerm(s); got != want {
			t.Errorf("IsReadlineTerm(%s) = %v, want %v", s, got, want)
		}
	}
}
