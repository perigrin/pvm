// ABOUTME: Tests the v-string after a package or class name, which toke.c's force_strict_version reads.
// ABOUTME: Only a strict dotted version is one token there.

package lexer

import "testing"

// TestPackageVString: on perl 5.42.0, `package Foo v6.0.2;` and `package Foo v6.0.2 { 1; }` compile, and `package Foo
// v6;`, `v01.2.3` and `v1.2345.6` are refused.
func TestPackageVString(t *testing.T) {
	for src, want := range map[string]string{
		"package Foo v6.0.2;":        "v6.0.2",
		"package Foo v6.0.2 { 1; }":  "v6.0.2",
		"package Foo v1.2.3{ 1 }":    "v1.2.3",
		"package Foo v6;":            "",
		"package Foo v01.2.3;":       "",
		"package Foo v1.2345.6;":     "",
		"class Bar :isa(Foo v1.2);":  "v1.2",
		"class Bar v1.2.3 :isa(Foo)": "v1.2.3",
	} {
		got := ""
		if tok, ok := firstOfKind(src, Quote); ok {
			got = src[tok.Start:tok.End]
		}
		if got != want {
			t.Errorf("%s: v-string %q, want %q", src, got, want)
		}
	}
	for _, tok := range Tokenize([]byte("package Foo v6.0.2 { 1; }")) {
		if tok.Kind == Operator && tok.Start == 19 && !tok.OpensBlock {
			t.Error("package Foo v6.0.2 {: the brace opens no block")
		}
	}
}
