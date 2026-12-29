// ABOUTME: The reasons that a line of compare may be marked with, and whether each holds.
// ABOUTME: A reason that is a program is run on perl, which must say the whole message that the mark gives.

package main

import (
	"context"
	"fmt"
	"maps"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
)

// mark is why what one line says is so.
type mark struct {
	reason string // "false", "accepted by perigrin" or "perl"
	// program is what shows the error on perl, and says the message perl prints then.
	program, says string
}

// marks is the marks that no line has used yet, by the line: one for each time it is to be printed.
type marks struct{ of map[string][]mark }

var (
	// perlMessage is one that perl gives: a program run by -e has no other name.
	perlMessage = regexp.MustCompile(`.+ at -e line \d+\.$`)
	// speaks is what a program may print by itself.
	speaks = regexp.MustCompile("\\b(print|printf|say|warn|die|carp|cluck|croak|confess|write|syswrite|open|exec|system|qx|STDERR|SIG)\\b|`")
)

// parseMarks reads a file of marks: a line each, with blank lines and # comments between.
func parseMarks(text string) (*marks, error) {
	m := &marks{map[string][]mark{}}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		added := strings.HasPrefix(f[0], "+ ")
		var why mark
		switch {
		case len(f[0]) < 3 || !strings.Contains("-+~!", f[0][:1]) || f[0][1] != ' ':
			return nil, fmt.Errorf("line %d starts with none of `- `, `+ `, `~ ` and `! `", i+1)
		case len(f) == 2 && f[1] == "accepted by perigrin", len(f) == 2 && f[1] == "false" && !added:
			why = mark{reason: f[1]}
		case len(f) == 4 && f[1] == "perl" && added:
			why = mark{f[1], f[2], f[3]}
			if !perlMessage.MatchString(why.says) {
				return nil, fmt.Errorf("line %d: %q is no whole message of perl, which ends in ` at -e line N.`", i+1, why.says)
			}
			if by := speaks.FindString(why.program); by != "" {
				return nil, fmt.Errorf("line %d: the program may print by itself, with %q", i+1, by)
			}
		default:
			return nil, fmt.Errorf("line %d has no reason: a tab and `accepted by perigrin`, `false`, of any but an added report, or, of an added one, "+
				"`perl`, a tab, a program, a tab and what perl says of it", i+1)
		}
		m.of[f[0]] = append(m.of[f[0]], why)
	}
	return m, nil
}

// verdict is whether a mark holds, and what to print of it.
type verdict struct {
	ok   bool
	said string
}

// holds is the verdict on the next mark of line, which it uses up. Whether perl's message is about what the report says is
// for the reader, so both are in it.
func (m *marks) holds(line, perl string) verdict {
	left := m.of[line]
	if len(left) == 0 {
		return verdict{false, "no mark"}
	}
	why := left[0]
	if m.of[line] = left[1:]; len(left) == 1 {
		delete(m.of, line)
	}
	if why.reason != "perl" {
		return verdict{true, why.reason}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, perl, "-w", "-e", why.program)
	var said strings.Builder
	cmd.Stderr = &said
	err := cmd.Run()
	lines := strings.Split(strings.ReplaceAll(said.String(), "\r\n", "\n"), "\n") // perl on Windows ends a line so
	if slices.Contains(lines, why.says) {
		return verdict{true, fmt.Sprintf("perl says of `%s`: %s", why.program, why.says)}
	}
	if said.Len() == 0 && err != nil {
		return verdict{false, "perl did not run: " + err.Error()}
	}
	return verdict{false, fmt.Sprintf("perl does not say %q of `%s`, but %q", why.says, why.program, strings.TrimSpace(said.String()))}
}

// stale is the lines whose marks were not all used, in order.
func (m *marks) stale() []string { return slices.Sorted(maps.Keys(m.of)) }
