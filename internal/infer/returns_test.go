// ABOUTME: Tests for a sub's return type and user guards: which returns are the sub's own, and what each says.
// ABOUTME: Each silent case is one perl 5.42 -w is silent on, and each control one perl warns about.

package infer_test

import (
	"fmt"
	"testing"

	"tamarou.com/pvm/internal/infer"
)

// A sub one of whose returns, or whose fall-through value, is of no known
// type has no known return type: the arms that are known do not say what
// it returns. perl 5.42 -w prints 5 silently for the first, and warns
// "Use of uninitialized value $u in addition" on the control, whose only
// return is undef.
func TestReturnTypeKeepsUnknownArms(t *testing.T) {
	wantSilent(t, "sub k { my $x = shift; return undef unless $x; eval { 4 } }\nmy $u = k(3);\nprint $u + 1, \"\\n\";\n")
	wantReported(t, "sub k { my $x = shift; return undef }\nmy $u = k(3);\nprint $u + 1, \"\\n\";\n", infer.CodeCoercionMismatch)
}

// A return in a sub nested in another, anonymous or named, returns from
// the nested sub, so it is no arm of the outer sub's return type, nor of
// what a guard or a builtin-result judgement reads of it. perl 5.42 -w
// prints 2 silently for the first two, and warns "Use of uninitialized
// value in addition" on the control, whose own return is undef.
func TestNestedSubReturnDoesNotLeak(t *testing.T) {
	wantSilent(t, "sub outer { my $cb = sub { return undef }; return 1 }\nmy $r = outer() + 1;\nprint \"$r\\n\";\n")
	wantSilent(t, "sub outer { sub inner { return undef } return 1 }\nmy $r = outer() + 1;\nprint \"$r\\n\";\n")
	wantSilent(t, "sub fd { sub one { return 1 } return fileno $_[0] }\nprint fd(\\*STDOUT) . \">\\n\";\n")
	wantReported(t, "sub outer { my $cb = sub { return 1 }; return undef }\nmy $r = outer() + 1;\nprint \"$r\\n\";\n", infer.CodeCoercionMismatch)
}

// A user guard narrows only its parameter, and only through a returned
// expression that is every value the sub hands back. chk tests its own
// $t, not the caller's, and isnull returns 1 whenever $strict is false,
// so neither narrows the caller's Undef|Int to Undef: perl 5.42 -w prints
// 6 for each with @ARGV empty, and warns "Use of uninitialized value" in
// the addition with an argument, which is the Undef|Int psc reports. The
// guard on a parameter still narrows: perl warns "Use of uninitialized
// value $w in addition" on the control with @ARGV empty, and psc reports
// the Undef.
func TestUserGuardOnlyNarrowsParameters(t *testing.T) {
	wantReportedWith(t, "sub chk { my $v = shift; my $t = $v; return !defined $t }\nmy $t = @ARGV ? undef : 5;\nmy $w;\nif (chk($w)) { my $q = $t + 1; print \"$q\\n\" }\n", infer.CodeCoercionMismatch, "Undef|Int")
	wantReportedWith(t, "our $strict = 0;\nsub isnull { my $v = shift; return !defined $v if $strict; 1 }\nmy $y = @ARGV ? undef : 5;\nif (isnull($y)) { my $q = $y + 1; print \"$q\\n\" }\n", infer.CodeCoercionMismatch, "Undef|Int")
	wantReportedWith(t, "sub chk { my $v = shift; return !defined $v }\nmy $w = @ARGV ? 5 : undef;\nif (chk($w)) { my $q = $w + 1; print \"$q\\n\" }\n", infer.CodeCoercionMismatch, "got Undef")
}

// A user guard's parameter is found however the sub takes it: a
// signature, `my $v = shift`, `my ($v) = @_`, or $_[0]. So `!is_ref($y)`
// leaves an Int|HashRef $y Int, which no lossy coercion reaches; perl
// 5.42 -w prints 2 silently for each. And a positive guard narrows away
// the Undef: perl prints 2 silently for the first is_def case, and warns
// "Use of uninitialized value $y in addition" on the control with @ARGV
// empty.
func TestUserGuardListAssignParam(t *testing.T) {
	use := "my $y = 0 ? {} : 1;\nif (!is_ref($y)) { my $m = $y + 1; print \"$m\\n\" }\n"
	for _, sub := range []string{
		"sub is_ref { my ($v) = @_; return ref $v }\n",
		"sub is_ref { my $v = shift; return ref $v }\n",
		"sub is_ref { return ref $_[0] }\n",
		"use v5.36;\nsub is_ref ($v) { return ref $v }\n",
	} {
		for _, d := range lossyDiags(t, sub+use) {
			t.Errorf("%q: diagnostic %q, want none", sub+use, d.Message)
		}
	}
	wantSilent(t, "sub is_def { my ($v) = @_; return defined $v }\nmy $y = @ARGV ? 1 : undef;\nif (is_def($y)) { my $m = $y + 1; print \"$m\\n\" }\n")
	wantReported(t, "sub is_def { my ($v) = @_; return defined $v }\nmy $y = @ARGV ? 1 : undef;\nif (!is_def($y)) { my $m = $y + 1; print \"$m\\n\" }\n", infer.CodeCoercionMismatch)
}

// TestDeclaredKeywordsAreUnknown: what a declared keyword gives is not known, and an async sub gives a Future, not what
// its body does: perl 5.42.0 -w with Future::AsyncAwait 0.73 says ref(f()) is Future for a body that returns undef, 5 or
// nothing. A return in a CANCEL block is the block's. Each control reports what the same code without the keyword does.
func TestDeclaredKeywordsAreUnknown(t *testing.T) {
	const use = "use Future::AsyncAwait;\n"
	wantSilent(t, use+"async sub f { return undef }\nmy $r = f();\nprint $r->is_done, lc($r), $r + 1, \"\\n\";\n")
	wantReported(t, use+"sub f { return undef }\nmy $r = f();\nprint $r + 1, \"\\n\";\n", infer.CodeCoercionMismatch)
	wantSilent(t, use+"use v5.36;\nasync sub f ($x) { return undef }\nprint f(1) + 1;\n")
	wantSilent(t, use+"my async sub f { return undef }\nprint f() + 1;\n")
	wantSilent(t, use+"async sub f { my $x; my $r = await undef; my $s = await($x); print $r + 1, $s + 1; }\nf();\n")
	wantSilent(t, use+"async sub f { my @l = await(1, 2); push @l, await 3; return keys(await 1); }\nf();\n")
	wantSilent(t, use+"async sub f { return 1 }\nf(1, 2);\nasync sub g () { return 1 }\ng(await 1, 2);\n")
	wantSilent(t, use+"async sub f { my $x; if (await g($x)) { return $x } CANCEL { return undef } return 1 }\nasync sub g { return defined $_[0] }\n")
	wantSilent(t, use+"sub f { CANCEL { return undef } return 1 }\nmy $r = f() + 1;\n")
	wantReported(t, use+"async sub f { my $x = undef; await $x + 1; await(1); }\n", infer.CodeCoercionMismatch)
	const class = "use v5.40;\nuse feature 'class';\n" + use
	wantSilent(t, class+"class A { async method m { return undef } }\nmy $o = A->new;\nmy $z = $o->m;\nprint $z + 1;\n")
	wantSilent(t, class+"class A { async method m ($x) { return undef } }\nmy $o = A->new;\nmy $z = $o->m(1);\nprint $z + 1;\n")
	wantSilent(t, class+"class A { async method m { return } }\nmy $o = A->new;\nmy $z = $o->m;\nprint $z + 1;\n")
	wantReported(t, class+"class A { method m { return undef } }\nmy $o = A->new;\nmy $z = $o->m;\nprint $z + 1;\n", infer.CodeCoercionMismatch)
	// a keyword may die, as a call may, so the undef after it in the eval is one path's
	const died = "async sub f { my $x = 1; eval { %s$x = undef; }; print $x + 1; }\n"
	wantReportedWith(t, use+fmt.Sprintf(died, "await $_[0]; "), infer.CodeCoercionMismatch, "on one path of several")
	wantReportedWith(t, use+fmt.Sprintf(died, ""), infer.CodeCoercionMismatch, "expected Num, got Undef")
	// a guard's answer is a Future, true whatever it tells
	wantSilent(t, use+"async sub isnull { my ($t) = @_; return !defined $t }\nmy $u = @ARGV ? undef : 5;\nif (!isnull($u)) { print 1 } else { print $u + 1 }\n")
}
