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
	// @INC as the bare perl builds it, which follows what each line adds.
	out, err := p.Command("-e", `print join "\0", @INC`).Output()
	require.NoError(t, err)
	base := strings.Split(string(out), "\x00")

	for _, c := range shebangCases {
		// syswrite, not print: -l and -0 change what print appends.
		src := c.line + "\nBEGIN { syswrite STDOUT, join(qq{\\0}, q{INC:}, @INC); exit }\n"
		require.NoError(t, os.WriteFile(file, []byte(src), 0o644))
		cmd := p.Command(file)
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader("")
		out, _ := cmd.Output()
		_, rest, compiled := strings.Cut(string(out), "INC:\x00")
		if c.dies {
			assert.False(t, compiled, "perl dies or exits on %q", c.line)
			continue
		}
		got := strings.Split(rest, "\x00")
		if !assert.GreaterOrEqual(t, len(got), len(base), "perl on %q printed %q", c.line, out) {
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
