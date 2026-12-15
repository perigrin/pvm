// ABOUTME: Tests that TokenizeUTF8 follows `use bytes` and `no bytes` in a source decoded from UTF-16, scoped as perl 5.42.0 scopes them.
// ABOUTME: Tokenize is held to ignoring `bytes`; each case is a UTF-16 file perl 5.42.0 was run on.

package lexer

import "testing"

// useBytesCases are UTF-16 sources run on perl 5.42.0 (LE with a mark, BE without). perlDies is whether `my $é` dies
// there ("Can't use global $\xc3 in "my"", the source read as bytes); plain is whether Tokenize, which has the utf8
// pragma at file level and ignores `bytes`, lexes `$é` as one name.
var useBytesCases = []struct {
	name, src string
	perlDies  bool
	plain     bool
}{
	{"use bytes", `use bytes; my $é = 42;`, true, false},
	{"bytes then utf8", `use bytes; use utf8; my $é = 42;`, false, true},
	{"utf8 then bytes", `use utf8; use bytes; my $é = 42;`, false, true},
	{"bytes ended by its block", `{ use bytes; } my $é = 42;`, false, false},
	{"no bytes", `use bytes; no bytes; my $é = 42;`, false, false},
	{"no utf8 under bytes", `use bytes; use utf8; no utf8; my $é = 42;`, true, false},
	{"no bytes in a block", `use bytes; { no bytes; my $é = 42; }`, false, false},
	{"bytes in a nested block", `{ use bytes; { my $é = 1; } }`, true, false},
	{"utf8 in a block", `use bytes; { use utf8; my $é = 42; }`, false, true},
	{"utf8 ended by its block", `use bytes; { use utf8; } my $é = 1;`, true, true},
	{"no utf8 in a block", `use bytes; use utf8; { no utf8; my $é = 1; }`, true, false},
	{"no utf8 ended by its block", `use bytes; use utf8; { no utf8; } my $é = 42;`, false, false},
	{"bytes in a utf8 block", `use utf8; { use bytes; my $é = 42; }`, false, true},
	{"no bytes ended by its block", `use bytes; { no bytes; } my $é = 1;`, true, false},
	{"use bytes ()", `use bytes (); my $é = 42;`, false, false},
	{"require bytes", `use bytes; require bytes; my $é = 42;`, true, false},
	{"-bytes", `use bytes; my $t = -bytes; my $é = 42;`, true, false},
	{"require utf8", `use utf8; use bytes; require utf8; my $é = 42;`, false, true},
	{"use bytes qw()", `use bytes qw(); my $é = 42;`, false, false},
	{"no bytes ()", `use bytes; no bytes (); my $é = 42;`, true, false},
	{"use bytes (1)", `use bytes (1); my $é = 42;`, true, false},
	{"use utf8 ()", `use bytes; use utf8 (); my $é = 42;`, true, true},
	{"use utf8 qw()", `use bytes; use utf8 qw( ); my $é = 42;`, true, true},
	{"no utf8 ()", `use utf8; use bytes; no utf8 (); my $é = 42;`, false, false},
	{"use utf8 (1)", `use bytes; use utf8 (1); my $é = 42;`, false, true},
}

// TestTokenizeUTF8UseBytes: under TokenizeUTF8 `$é` is one name unless perl dies on it, and under Tokenize it is what
// it was before `bytes` was tracked.
func TestTokenizeUTF8UseBytes(t *testing.T) {
	one := func(src string, lex func([]byte) []Token) bool {
		for _, tok := range lex([]byte(src)) {
			if src[tok.Start:tok.End] == "$\u00e9" {
				return true
			}
		}
		return false
	}
	for _, c := range useBytesCases {
		if got := one(c.src, TokenizeUTF8); got == c.perlDies {
			t.Errorf("%s: TokenizeUTF8 %q lexes $é as one name = %v, perl dies = %v", c.name, c.src, got, c.perlDies)
		}
		if got := one(c.src, Tokenize); got != c.plain {
			t.Errorf("%s: Tokenize %q lexes $é as one name = %v, want %v", c.name, c.src, got, c.plain)
		}
	}
	// a string is no identifier: perl 5.42.0 prints é for `use bytes; print "é";`
	const str = `use bytes; print "é";`
	for _, lex := range []func([]byte) []Token{Tokenize, TokenizeUTF8} {
		var quote bool
		for _, tok := range lex([]byte(str)) {
			quote = quote || str[tok.Start:tok.End] == `"é"`
		}
		if !quote {
			t.Errorf(`%q lexes no "é" token`, str)
		}
	}
}
