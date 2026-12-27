// ABOUTME: The parser's keyword shapes, derived from CORE.tpm, held to the sets perl was measured to give.
// ABOUTME: Named unary, list operator and niladic: a disagreement names the builtin it is about.

package tpm

import (
	"bytes"
	"maps"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/declarations"
)

// The golden sets, each measured on perl 5.42.0 by deparsing every keyword as
//
//	perl -MO=Deparse,-p -e 'my $x; my $y; KW $x, $y;'
//
// and classifying it by where the comma landed:
//
//	(length($x), $y)     the comma is OUTSIDE   -> named unary
//	print($x, $y)        the comma is INSIDE    -> list operator
//
// and a niladic builtin by taking nothing at all, so that what follows it is
// an operator. `-p` matters: without it Deparse omits the parens that carry
// the answer. These were the parser's hand-kept tables, and CORE.tpm
// replaces them only because it agrees with them. Where CORE.tpm first
// disagreed, perl 5.42.0 was asked again, and the sets say what it answered.
//
// A builtin a feature gates (fc, any, isa and the rest) is
// left out of every set: spelled plainly with no feature on, it is a user's
// sub. So are dump and method, whose parse is their own (plainKeywordShapes).
var goldenNamedUnary = []string{
	"abs", "alarm", "caller", "chdir", "chomp", "chop", "chr", "chroot",
	"close", "closedir", "cos", "dbmclose", "defined", "delete", "do", "each",
	"eof", "eval", "exists", "goto", "exit", "exp", "fileno", "getc",
	"getgrgid", "getgrnam", "gethostbyname", "getnetbyname", "getpeername",
	"getpgrp", "getprotobyname", "getpwnam", "getpwuid", "getsockname",
	"gmtime", "hex", "int", "keys", "lc", "lcfirst", "length", "localtime",
	"lock", "log", "lstat", "oct", "ord", "pop", "pos", "prototype",
	"quotemeta", "rand", "readdir", "readline", "readlink", "ref", "reset",
	"rewinddir", "rmdir", "scalar", "sethostent", "setnetent", "setprotoent",
	"setservent", "shift", "sin", "sleep", "sqrt", "srand", "stat", "study",
	"tell", "telldir", "tied", "uc", "ucfirst", "umask", "undef", "untie",
	"values", "write", "readpipe",
	// `glob` is a list operator, not a named unary as the tables had it:
	// their measurement read `glob $a, $b`'s "Too many arguments for glob"
	// as the comma being outside, but perl refuses it because the comma is
	// INSIDE, as for getprotobynumber below. toke.c reads glob with LOP, and
	// its prototype `_;` makes a list operator of a sub too:
	//
	//	perl -MO=Deparse,-p -e 'our ($a,$b); my $z = glob $a lt 5;'
	//	(my($z) = glob(($a lt 5)));        the comparison is inside
}

var goldenListOperator = []string{
	"accept", "bind", "binmode", "bless", "chmod", "chown", "connect", "crypt",
	"dbmopen", "die", "exec", "fcntl", "flock", "formline", "gethostbyaddr",
	"getnetbyaddr", "getpriority", "getprotobynumber", "getservbyname",
	"getservbyport", "getsockopt", "grep", "index", "ioctl", "kill", "link",
	"listen", "map", "mkdir", "msgctl", "msgget", "msgrcv", "msgsnd", "open",
	"opendir", "pack", "pipe", "print", "printf", "push", "read", "recv",
	"rename", "reverse", "rindex", "seek", "seekdir", "select", "semctl",
	"semget", "semop", "send", "setpgrp", "setpriority", "setsockopt",
	"shmctl", "shmget", "shmread", "shmwrite", "shutdown", "socket",
	"socketpair", "sort", "splice", "sprintf", "substr", "symlink", "syscall",
	"sysopen", "sysread", "sysseek", "system", "syswrite", "tie", "truncate",
	"unlink", "unpack", "unshift", "utime", "vec", "waitpid", "warn",
	"join", "say", "atan2", "glob",
	// return and not take the whole comma list. Each is parsed as its own
	// form, return a statement and not a unary operator, but the shape is
	// the same:
	//
	//	perl -MO=Deparse,-p -e 'sub f { return $a < 1, 2 }'
	//	(return ($a < 1), 2);
	//	perl -MO=Deparse,-p -e 'our ($a,$b); my @z = (not $a < $b, 2);'
	//	(my(@z) = (!(($a < $b), 2)));
	"return", "not",
	// `split` is a list operator, though the sweep's form cannot show it:
	// perl rewrites `split /$x/, $y` into a three-argument form, so the
	// comparison inside its first argument is what places the comma:
	//
	//	perl -MO=Deparse,-p -e 'our ($a,$c); my @z = split /,/, $a < 5, 2;'
	//	(my @z = split(/,/, ($a < 5), 2));
	"split",
}

var goldenNiladic = []string{
	"time", "times", "wantarray", "wait", "fork", "getppid", "getlogin",
	"getgrent", "gethostent", "getnetent", "getprotoent", "getpwent",
	"getservent", "setgrent", "setpwent", "endgrent", "endhostent",
	"endnetent", "endprotoent", "endpwent", "endservent",
	// __FILE__, __LINE__ and __PACKAGE__ are terms, and continue, outside a
	// when block, takes nothing either: what follows each is an operator.
	//
	//	perl -MO=Deparse,-p -e 'my $z = __LINE__ + 1, 2;'
	//	((my($z) = 2), '???');               __LINE__ + 1, folded
	//	perl -MO=Deparse,-p -e 'my @z = (__FILE__ . "x", 2);'
	//	(my(@z) = ('-ex', 2));
	//	perl -MO=Deparse,-p -e 'my @z = (continue + 1);'
	//	(my(@z) = ((continue) + 1));
	"__FILE__", "__LINE__", "__PACKAGE__", "continue",
}

func goldenShapes() map[string]string {
	golden := map[string]string{}
	for _, set := range []struct {
		names []string
		shape string
	}{{goldenNamedUnary, "unary"}, {goldenListOperator, "list"}, {goldenNiladic, "niladic"}} {
		for _, name := range set.names {
			golden[name] = set.shape
		}
	}
	return golden
}

// TestCoreDerivedShapes: the named unaries, list operators and niladic
// builtins CORE.tpm derives are the ones perl was measured to give.
func TestCoreDerivedShapes(t *testing.T) {
	core, err := CORE()
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range shapeDisagreements(plainKeywordShapes(core), goldenShapes()) {
		t.Error(d)
	}
}

// TestCoreDerivedShapesCatchesMismatch: the comparison is not tautological.
// A golden set short a name, and a CORE.tpm line with a wrong `:unary`, are
// each reported as a disagreement naming the builtin.
func TestCoreDerivedShapesCatchesMismatch(t *testing.T) {
	core, err := CORE()
	if err != nil {
		t.Fatal(err)
	}
	derived := plainKeywordShapes(core)

	golden := goldenShapes()
	delete(golden, "abs")
	if got := shapeDisagreements(derived, golden); len(got) != 1 || !strings.Contains(got[0], "abs") {
		t.Errorf("a golden set without abs: got %q, want one disagreement naming abs", got)
	}

	src, _ := declarations.DeclarationFile("CORE")
	// delete has no prototype, so only `:unary` makes it a named unary;
	// without it, it derives a list operator.
	wrong := bytes.ReplaceAll(src, []byte("multi sub delete :unary"), []byte("multi sub delete"))
	if bytes.Equal(wrong, src) {
		t.Fatal("CORE.tpm has no `multi sub delete :unary` line to unmark")
	}
	got := shapeDisagreements(plainKeywordShapes(readFacts(t, string(wrong)).Packages["CORE"]), goldenShapes())
	if len(got) != 1 || !strings.Contains(got[0], "delete") {
		t.Errorf("delete without :unary: got %q, want one disagreement naming delete", got)
	}
}

// plainKeywordShapes is the shape of each builtin core declares as it is spelled plainly in a file with no feature on:
// less the builtins a feature gates, isa the operator among them, which are then a user's sub, and less dump and method. perl reports the prototype
// `()` for those two and neither takes nothing: `CORE::dump + 1` deparses as `CORE::dump 1` on 5.42.0, and method is a
// declarator under the class feature and an ordinary word without it.
func plainKeywordShapes(core *Package) map[string]string {
	plain := map[string]string{}
	for _, b := range GrammarBuiltins(core) {
		if !forest.FeatureGated(b.Name) && !slices.Contains([]string{"isa", "dump", "method"}, b.Name) {
			plain[b.Name] = b.Shape
		}
	}
	return plain
}

// shapeDisagreements is each builtin whose derived shape is not its golden
// one, in name order, naming the builtin first.
func shapeDisagreements(derived, golden map[string]string) []string {
	var out []string
	names := maps.Clone(golden)
	maps.Copy(names, derived)
	for _, name := range slices.Sorted(maps.Keys(names)) {
		d, dok := derived[name]
		g, gok := golden[name]
		switch {
		case !gok:
			out = append(out, name+": CORE.tpm derives "+d+", the measured sets give it none")
		case !dok:
			out = append(out, name+": CORE.tpm derives no keyword shape, perl was measured to give "+g)
		case d != g:
			out = append(out, name+": CORE.tpm derives "+d+", perl was measured to give "+g)
		}
	}
	return out
}
