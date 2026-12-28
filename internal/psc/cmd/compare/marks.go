// ABOUTME: The reasons that a report lost or added may be marked with, and whether each holds.
// ABOUTME: A reason that is a program is run on perl, whose words must be in what it says.

package main

import (
	"context"
	"fmt"
	"maps"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// mark is why a report was lost or added.
type mark struct {
	reason string // "false", "accepted by perigrin" or "perl"
	// program is what shows the error on perl, and says a part of what perl prints then.
	program, says string
}

// marks is the mark of each report, by the line compare prints of it, and which of them were asked for. A nil one has none.
type marks struct {
	of   map[string]mark
	used map[string]bool
}

// parseMarks reads a file of marks: a line each, with blank lines and # comments between.
func parseMarks(text string) (*marks, error) {
	m := &marks{map[string]mark{}, map[string]bool{}}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		added := strings.HasPrefix(f[0], "+ ")
		_, twice := m.of[f[0]]
		switch {
		case !added && !strings.HasPrefix(f[0], "- "):
			return nil, fmt.Errorf("line %d starts with neither `- ` nor `+ `", i+1)
		case twice:
			return nil, fmt.Errorf("line %d marks a report a second time", i+1)
		case len(f) == 2 && f[1] == "accepted by perigrin", len(f) == 2 && f[1] == "false" && !added:
			m.of[f[0]] = mark{reason: f[1]}
		case len(f) == 4 && f[1] == "perl" && added && f[2] != "" && f[3] != "":
			m.of[f[0]] = mark{f[1], f[2], f[3]}
		default:
			return nil, fmt.Errorf("line %d has no reason: a tab and `false`, of a lost report, `accepted by perigrin`, or, of an added one, "+
				"`perl`, a tab, a program, a tab and what perl says of it", i+1)
		}
	}
	return m, nil
}

// verdict is whether a mark holds, and what to print of it.
type verdict struct {
	ok   bool
	said string
}

// holds is the verdict on the mark of line.
func (m *marks) holds(line, perl string) verdict {
	if m == nil {
		return verdict{false, "no mark"}
	}
	why, ok := m.of[line]
	if !ok {
		return verdict{false, "no mark"}
	}
	m.used[line] = true
	if why.reason != "perl" {
		return verdict{true, why.reason}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, perl, "-w", "-e", why.program)
	var said strings.Builder
	cmd.Stderr = &said
	err := cmd.Run()
	if strings.Contains(said.String(), why.says) {
		return verdict{true, "perl says it too"}
	}
	if said.Len() == 0 && err != nil {
		return verdict{false, "perl did not run: " + err.Error()}
	}
	return verdict{false, fmt.Sprintf("perl does not say %q of the program, but %q", why.says, strings.TrimSpace(said.String()))}
}

// stale is the marks no report asked for, in order.
func (m *marks) stale() []string {
	if m == nil {
		return nil
	}
	return slices.DeleteFunc(slices.Sorted(maps.Keys(m.of)), func(line string) bool { return m.used[line] })
}
