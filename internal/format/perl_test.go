// ABOUTME: TestPerl holds psc fmt to perl itself: B::Deparse gives the same for a program before and after formatting.
// ABOUTME: PVM_FORMAT_ALL=1 runs it over every file of the corpora and more random programs. Without perl 5.42.0 it is skipped.

package format

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/perltest"
)

// deparse prints what perl makes of each file named on its standard input: how B::Deparse writes it, in full brackets, or
// that perl refuses it. A program is one sub's body, so that one perl can read them all.
const deparse = `use B::Deparse; use POSIX (); $| = 1; chdir $ARGV[0];
while (my $f = <STDIN>) { chomp $f;
  my $pid = fork // die; if (!$pid) { alarm 10; open STDERR, '>', '/dev/null'; open STDIN, '<', '/dev/null';
    open my $h, '<:raw', $f or die; my $src = do { local $/; <$h> };
    my $sub = eval "no strict; sub {\n$src\n}";
    print $sub ? "perl reads it as\n" . B::Deparse->new('-p')->coderef2text($sub) : 'perl refuses it'; POSIX::_exit(0) }
  waitpid $pid, 0; print "\0" }
`

var masks = []struct {
	of   *regexp.Regexp
	with string
}{
	{regexp.MustCompile(`0x[0-9a-f]+|\b1[0-9]{14}\b|\b[0-9a-f]{12}\b`), "ADDRESS"},
	{regexp.MustCompile(`(?m)^#line .*\n| line \d+`), ""},
}

func masked(out []byte) string {
	s := string(out)
	for _, m := range masks {
		s = m.of.ReplaceAllString(s, m.with)
	}
	return s
}

// pair is a program before and after formatting.
type pair struct{ name, before, after string }

func TestPerl(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the script that asks perl forks, sets alarms and leaves by _exit; how a file is formatted rests on no system")
	}
	perl := perltest.Perl542(t).Path
	all := os.Getenv("PVM_FORMAT_ALL") != ""

	t.Run("small programs", func(t *testing.T) {
		r := rand.New(rand.NewSource(7))
		text, err := os.ReadFile("testdata/programs.txt")
		if err != nil {
			t.Fatal(err)
		}
		var pairs []pair
		faults := 0 // of random programs: psc then says so and leaves the file, which is safe
		add := func(name, src string, long int) {
			if out, err := formatAt(src, long); err == nil {
				pairs = append(pairs, pair{fmt.Sprintf("%s at %d", name, long), src, out})
			} else if strings.Contains(err.Error(), "fault") && strings.HasPrefix(name, "random") {
				faults++
			} else if strings.Contains(err.Error(), "fault") {
				t.Errorf("%v\nof\n%s", err, src)
			}
		}
		given := 0
		for _, p := range strings.Split(string(text), "==== ")[1:] {
			name, src, _ := strings.Cut(p, "\n")
			for _, long := range lengths {
				add(name, src, long)
			}
			// Each statement by itself too, since perl refuses a program for one it does not know.
			for _, line := range strings.Split(src, "; ") {
				add(name, line+";\n", 0)
				add(name, line+";\n", 10)
			}
			given++
		}
		n := 600
		if all {
			n = 20000
		}
		for i := range n {
			add(fmt.Sprintf("random program %d", i), randomProgram(r), lengths[i%len(lengths)])
		}
		read := 0
		for i, out := range deparsed(t, perl, pairs) {
			p := pairs[i]
			if strings.HasPrefix(out[0], "perl refuses") {
				continue
			}
			read++
			if out[0] != out[1] {
				t.Errorf("%s: perl reads\n%s\nas\n%s\nand formatted\n%s\nas\n%s", p.name, p.before, out[0], p.after, out[1])
			}
		}
		if given < 30 || read < n/20 {
			t.Errorf("only %d programs given, and %d that perl reads", given, read)
		}
		if faults > n/1000 {
			t.Errorf("%d results failed the check", faults)
		}
		t.Logf("%d programs formatted, %d of them read by perl, %d failed the check", len(pairs), read, faults)
	})

	t.Run("corpora", func(t *testing.T) {
		type file struct {
			path string
			long int
		}
		files := make(chan file)
		var wg sync.WaitGroup
		var mu sync.Mutex
		same, not := 0, 0
		for range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				dir := t.TempDir()
				for f := range files {
					path := fmt.Sprintf("%s at %d", f.path, f.long)
					was, read := deparsedFile(t, perl, dir, f.path, f.long)
					mu.Lock()
					switch {
					case !read:
						not++
					case was != "":
						t.Errorf("%s: perl reads it otherwise once formatted:\n%s", path, was)
					default:
						same++
					}
					mu.Unlock()
				}
			}()
		}
		for _, c := range corpora[1:] {
			if _, err := os.Stat(c.dir); err != nil {
				t.Logf("no corpus at %q", c.dir)
				continue
			}
			err := filepath.WalkDir(c.dir, func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || !perlFile(path) || !all && sumOf(path)%(3*c.share) != 0 {
					return err
				}
				for k, long := range lengths {
					if all || int(sumOf(path)/3/c.share)%len(lengths) == k {
						files <- file{path, long}
					}
				}
				return err
			})
			if err != nil {
				t.Error(err)
			}
		}
		close(files)
		wg.Wait()
		t.Logf("%d files are the same to perl, %d it does not compile or psc does not change", same, not)
	})
}

// deparsed is what perl makes of each pair, before and after.
func deparsed(t *testing.T, perl string, pairs []pair) [][2]string {
	dir := t.TempDir()
	unk := "package Unk; " + subs + " use Exporter 'import'; our @EXPORT = qw(foo one none blk);" +
		" *{\"Other::$_\"} = \\&$_ for qw(foo none); 1;"
	if err := os.WriteFile(filepath.Join(dir, "Unk.pm"), []byte(unk), 0o600); err != nil {
		t.Fatal(err)
	}
	var names strings.Builder
	for i, p := range pairs {
		for k, src := range []string{p.before, p.after} {
			name := filepath.Join(dir, fmt.Sprint(i, "-", k))
			if err := os.WriteFile(name, []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintln(&names, name)
		}
	}
	cmd := exec.Command(perl, "-I", dir, "-e", deparse, dir)
	cmd.Stdin = strings.NewReader(names.String())
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(masked(out), "\x00")
	if len(parts) != 2*len(pairs)+1 {
		t.Fatalf("%d answers for %d programs", len(parts)-1, 2*len(pairs))
	}
	got := make([][2]string, len(pairs))
	for i := range got {
		got[i] = [2]string{parts[2*i], parts[2*i+1]}
	}
	return got
}

// deparsedFile is how perl reads the file at path otherwise once it is formatted at long characters, "" for not at all, and whether psc
// changes it and perl compiles it. A copy without __LINE__ is read, since that changes by design.
func deparsedFile(t *testing.T, perl, dir, path string, long int) (string, bool) {
	src, err := load.ReadSource(path)
	if err != nil {
		return "", false
	}
	before := strings.ReplaceAll(string(src), "__LINE__", "12345678")
	after, err := formatAt(before, long)
	if err != nil || after == before {
		return "", false
	}
	read := func(src string) (string, bool) {
		if err := os.WriteFile(filepath.Join(dir, "x.pl"), []byte(src), 0o600); err != nil {
			t.Error(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, perl, "-MO=Deparse,-p", "x.pl")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PERL_HASH_SEED=0", "PERL_PERTURB_KEYS=0")
		var said bytes.Buffer
		cmd.Stderr = &said
		out, err := cmd.Output()
		return masked(out) + "\n" + masked(said.Bytes()), err == nil
	}
	a, ok := read(before)
	if !ok {
		return "", false
	}
	b, _ := read(after)
	if a == b {
		return "", true
	}
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range min(len(x), len(y)) {
		if x[i] != y[i] {
			return fmt.Sprintf("%.300s\nis now\n%.300s", x[i], y[i]), true
		}
	}
	return "one is longer", true
}

var (
	terms = strings.Split("$x|$y|@x|%h|$h{a}|$x[0]|$#x|$#{$r}|$#$r|@{$r}|@{foo}|@{shift}|@$r|%$r|${$r}|$$r[0]|$r->{a}|$r->[1]|"+
		"foo|foo($x)|foo $x|foo(@x)|one $x|one($x)|none|none()|1|.5|1.|1.5|0x1f|1e3|'a'|\"$x a\"|q(a)|-e $x|-e($x)|-foo|time|shift|"+
		"/a/|m{a}x|<STDIN>|<$x>|[1,2]|{a=>1}|{}|sub {$x}|(1)|($x,$y)|do {1}|sort foo @x|sort(foo(@x))|sort foo(@x)|sort {$a} @x|"+
		"map {$_} @x|map(foo($_),@x)|grep {$_ => 1} @x|map lc,grep /a/,@x|map {$_} grep {$_} @x|sort foo map {$_} @x,1|reverse sort {$a} grep foo($_,1),@x|sort $x map {$_} %h|join(',',@x)|join $x,@x|$$|$;|$&|$-|$+|$.|@-|%+|\\$x|\\@x|&foo|&$r|*foo|defined $x|"+
		"ref $x|Foo->new|new Foo(1)|new Foo|v1.2|qw(a b)|my $z|undef|print $x|print {$x} 1|print(1)|return|eval {1}|print $x# c\n|system $x|print ${x}|Other::foo|Other::foo $x|Other::none|blk {1} 2|lc", "|")
	between = strings.Fields("+ - * / % x . ** << >> < > <= >= == != <=> eq lt cmp && || // and or xor & | ^ |. &. ^. ~~ =~ !~ .. ... , => = += -= .= x= *= ||= //= **= <<= |= |.= ? ;")
	prefix  = strings.Fields("- + ! ~ \\ -- ++ not - - ! ~.")
)

// subs are what the terms call.
const subs = "sub foo { 1 } sub one($) { 1 } sub none() { 1 } sub blk(&@) { 1 }"

// randomProgram is a few terms and operators with random blanks, or none, between them.
func randomProgram(r *rand.Rand) string {
	pick := func(from []string) string { return from[r.Intn(len(from))] }
	blank := func() string { return pick([]string{"", "", " ", " ", " ", "  ", "\n", " #c\n"}) }
	var b strings.Builder
	if r.Intn(2) == 0 {
		b.WriteString("use Unk;\n") // which perl has, and psc does not
	} else {
		b.WriteString(subs + "\n")
	}
	if r.Intn(4) == 0 {
		b.WriteString("use v5.36; no strict; ")
	}
	term := func() {
		if r.Intn(5) == 0 {
			b.WriteString(pick(prefix) + blank())
		}
		for _, part := range inner.FindAllString(pick(terms), -1) {
			if sigiled.MatchString(part) && r.Intn(8) == 0 {
				b.WriteString(part[:1] + blank())
				part = part[1:]
			}
			b.WriteString(part)
			if r.Intn(4) == 0 && len(part) == 1 {
				b.WriteString(blank())
			}
		}
	}
	term()
	for range 1 + r.Intn(4) {
		op := pick(between)
		b.WriteString(blank() + op + blank())
		term()
		if op == "?" {
			b.WriteString(blank() + ":" + blank())
			term()
		}
	}
	b.WriteString(blank() + ";\n")
	return b.String()
}

// sigiled is a variable's name with its sigil, or several.
var sigiled = regexp.MustCompile(`^[$@%&*]+\w`)

// inner is the parts of a term that blanks may stand between.
var inner = regexp.MustCompile(`'[^']*'|"[^"]*"|/a/|m\{a\}x|<[^>]*>|q\(a\)|qw\(a b\)|v?[\d.]+\w*|-e|[$@%&*]*[#]?\w+|\w+|->|=>|\s+|[$@%&*]+#?|.`)
