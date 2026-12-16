// ABOUTME: Holds shebangInclude, the -I psc reads off a #! line, to what perl 5.42.0 reads off it.
// ABOUTME: Each line is run under perl, which prints the @INC its #! line added; psc must read the same.

package psc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/perltest"
)

// shebangCases are #! lines and the -I perl 5.42.0 adds from each, as
// shebangInclude must read them, last first. dies marks a line perl dies
// or exits on before compiling the file; psc keeps the -I read before the
// switch perl stops at.
var shebangCases = []struct {
	line string
	want []string
	dies bool
}{
	{line: "#!/usr/bin/perl -Ia -Ib", want: []string{"b", "a"}},
	{line: "#!/usr/bin/perl -I a -I b", want: []string{"b", "a"}},
	{line: "#!/usr/bin/perl -Ia  -Ib", want: []string{"b", "a"}},
	{line: "#!/usr/bin/perl -wIa -Ib", want: []string{"b", "a"}},
	{line: "#!/usr/bin/perl -Ia -wIb", want: []string{"b", "a"}},
	{line: "#!/usr/bin/perl -w  -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl\t-w -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl - -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/env perl -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/env -S perl -Ia", want: []string{"a"}},
	{line: "#! perl -Ia", want: []string{"a"}},
	{line: "#!perl -Ia", want: []string{"a"}},
	{line: "  #!/usr/bin/perl -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl5.42.0 -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/xperl -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perlx -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl5 foo perl -Ia", want: []string{"a"}},
	{line: "#!/bin/sh perl -Ia", want: []string{"a"}},
	{line: "#!/bin/sh -c \"perl\" -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl -Ia\r", want: []string{"a"}},
	{line: "#!/usr/bin/perl -lIa", want: []string{"a"}},
	{line: "#!/usr/bin/perl -l123Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl -wlIa", want: []string{"a"}},
	{line: "#!/usr/bin/perl -0Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl -0777Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl -0lIa", want: []string{"a"}},
	{line: "#!/usr/bin/perl -0777Iab", want: []string{"ab"}},
	{line: "#!/usr/bin/perl -naspucWXUIa", want: []string{"a"}},
	{line: "#!/usr/bin/perl -i.bak -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl -F: -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl -a -F -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl -Ia foo -Ib", want: []string{"b", "a foo"}},
	{line: "#!/usr/bin/perl -Ia foo-bar -Ib", want: []string{"b", "a foo-bar"}},
	{line: "#!/usr/bin/perl -Iq # -Ir", want: []string{"r", "q #"}},
	{line: "#!/usr/bin/perl -Ia\tb -Ic", want: []string{"c", "a\tb"}},
	{line: "#!/usr/bin/perl -Ia perl -Ib", want: []string{"b", "a perl"}},
	{line: "#!/usr/bin/perl -Ia-b", want: []string{"a-b"}},
	{line: "#!/usr/bin/perl -I -w", want: []string{"-w"}},
	{line: "#!/usr/bin/perl -Ia b  ", want: []string{"a b"}},
	{line: "#!/usr/bin/perl -Ia -- -Ib", want: []string{"a"}},
	{line: "#!/usr/bin/perl -Ia -*- -Ib", want: []string{"a"}},
	{line: "#!/usr/bin/perl -Ia -w foo -Ib", want: []string{"a"}},
	{line: "\xef\xbb\xbf#!/usr/bin/perl -Ia", want: []string{"a"}},
	{line: "\xef\xbb\xbf  #!/usr/bin/perl -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl -dIa", want: []string{"a"}},
	{line: "#!/usr/bin/perl -dwIa", want: []string{"a"}},
	{line: "#!/usr/bin/perl -dt -Ia", want: []string{"a"}},
	{line: "#!/usr/bin/perl -Ia -dt -Ib", want: []string{"b", "a"}},
	{line: "#!/usr/bin/perl -Ia\x00 -Ib", want: []string{"a"}},
	{line: "#!/usr/bin/perl"},
	{line: "#!/usr/bin/perl -w"},
	{line: "#!/bin/sh -- # -*- perl -*- -Ia"},
	{line: "#! -*- perl -*- -Ia"},
	{line: "#!/usr/bin/perl -*- -Ia"},
	{line: "#!/usr/bin/perl -* -Ia"},
	{line: "#!/usr/bin/perl -w* -Ia"},
	{line: "#!/usr/bin/perl -w-Ia"},
	{line: "#!/usr/bin/perl -w\t-Ia"},
	{line: "#!/usr/bin/perl -w foo -Ia"},
	{line: "#!/usr/bin/perl - foo -Ia"},
	{line: "#!/usr/bin/perl foo -Ia"},
	{line: "#!/opt/perl -- -Ia"},
	{line: "#!/usr/bin/perl -iIa"},
	{line: "#!/usr/bin/perl -F:Ia"},
	{line: "#!/usr/local/bin/indir -Ia"},
	{line: "# perl -Ia"},
	{line: "#perl -Ia"},
	{line: "use strict; # perl -Ia"},
	// perl runs /bin/sh on this one; psc reads nothing from it.
	{line: "#!/bin/sh -Ia", dies: true},
	{line: "#!/usr/bin/perl -Ia -T -Ib", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/perl -Ia -t -Ib", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/perl -Ia -Mstrict -Ib", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/perl -Ia -CS -Ib", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/perl -Ia -e1 -Ib", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/perl -Ia -0x41 -Ib", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/perl -Ia -I", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/perl -Ia -v -Ib", want: []string{"a"}, dies: true},
	// -d:Mod's module, Devel::Q, is not installed; its import list would
	// be the rest of the line.
	{line: "#!/usr/bin/perl -Ia -d:Q -Ib", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/perl -Ia -d=Q -Ib", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/perl -Ia -dtIb", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/perl -Ia -dt:Q -Ib", want: []string{"a"}, dies: true},
	{line: "#!/usr/bin/\x00perl -Ia", dies: true},
	{line: "#!/usr/bin/perl -I\x00a -Ib", dies: true},
}

// TestShebangIncludeTable holds shebangInclude to shebangCases, with no
// perl needed; TestShebangIncludeFollowsPerl holds the table to perl.
func TestShebangIncludeTable(t *testing.T) {
	for _, c := range shebangCases {
		assert.Equal(t, c.want, shebangInclude([]byte(c.line+"\n1;\n")), "psc on %q", c.line)
	}
}

// TestShebangIncludeFollowsPerl runs each of shebangCases under perl
// 5.42.0, in a directory where none of the -I directories exist so perl
// adds no subdirectory of them, and holds perl to the case's -I. A line
// perl dies or exits on never reaches the BEGIN block that prints @INC.
func TestShebangIncludeFollowsPerl(t *testing.T) {
	p := perltest.Perl542(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "s.pl")
	incFile := filepath.Join(dir, "inc")
	// readINC runs perl with args, which writes @INC to incFile, and
	// returns it, or false where perl wrote nothing: it died or exited
	// first. @INC goes to a file of its own, never to a stream perl or its
	// debugger also prints to (-dt's "Threads support enabled" banner
	// joined the last entry on Windows), and through syswrite on a :raw
	// handle: no -l or -0 record separator, and no CRLF layer, is applied.
	readINC := func(args ...string) ([]string, bool) {
		t.Helper()
		if err := os.Remove(incFile); err != nil && !os.IsNotExist(err) {
			require.NoError(t, err, "no stale @INC")
		}
		cmd := p.Command(args...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Env, "PSC_SHEBANG_INC="+incFile)
		cmd.Stdin = strings.NewReader("")
		_ = cmd.Run() // a line perl dies on is a case, not a failure
		out, err := os.ReadFile(incFile)
		if os.IsNotExist(err) {
			return nil, false
		}
		require.NoError(t, err)
		return strings.Split(string(out), "\x00"), true
	}
	const writeINC = `BEGIN { open my $f, '>:raw', $ENV{PSC_SHEBANG_INC} or die $!; syswrite $f, join(qq{\0}, @INC); close $f; exit }`
	// @INC as the bare perl builds it, which follows what each line adds.
	base, ok := readINC("-e", writeINC)
	require.True(t, ok, "the bare perl writes its @INC")

	for _, c := range shebangCases {
		require.NoError(t, os.WriteFile(file, []byte(c.line+"\n"+writeINC+"\n"), 0o644))
		got, compiled := readINC(file)
		if c.dies {
			assert.False(t, compiled, "perl dies or exits on %q", c.line)
			continue
		}
		if !assert.True(t, compiled, "perl compiles %q", c.line) || !assert.GreaterOrEqual(t, len(got), len(base), "perl on %q wrote %q", c.line, got) {
			continue
		}
		assert.Equal(t, base, got[len(got)-len(base):], "perl on %q keeps its own @INC last", c.line)
		var added []string
		if n := len(got) - len(base); n > 0 {
			added = got[:n]
		}
		assert.Equal(t, c.want, added, "perl on %q", c.line)
	}
}
