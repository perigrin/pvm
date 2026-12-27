// ABOUTME: Holds the fixed convergence-edit lists of spec §8: 200 single-statement edits to std5k.pl, and the corpus's.
// ABOUTME: Holds each edit inside the statement it names, and the edited file to one the chart accepts.

package chart

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
)

// convergenceEdit is one line of a list. Offsets are bytes into the file the
// edit applies to: Removed bytes at Offset are replaced by Inserted, and the
// edit lies inside the statement [StmtStart, StmtEnd). Case names the
// corpus case file and is empty for std5k.pl.
type convergenceEdit struct {
	Case      string `json:"case,omitempty"`
	Kind      string `json:"kind"`
	Offset    int    `json:"offset"`
	Removed   int    `json:"removed"`
	Inserted  string `json:"inserted"`
	StmtStart int    `json:"stmt_start"`
	StmtEnd   int    `json:"stmt_end"`
}

// readConvergenceEdits reads a list, one JSON object per line. Every field
// but case is required, so `{}` is an error and not an empty edit at 0.
func readConvergenceEdits(path string, wantCase bool) ([]convergenceEdit, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	required := []string{"kind", "offset", "removed", "inserted", "stmt_start", "stmt_end"}
	if wantCase {
		required = append(required, "case")
	}
	var edits []convergenceEdit
	sc := bufio.NewScanner(f)
	for line := 1; sc.Scan(); line++ {
		where := fmt.Sprintf("%s:%d", filepath.Base(path), line)
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(sc.Bytes(), &fields); err != nil {
			return nil, fmt.Errorf("%s: %w", where, err)
		}
		for _, k := range required {
			if _, ok := fields[k]; !ok {
				return nil, fmt.Errorf("%s: no %q field", where, k)
			}
		}
		var e convergenceEdit
		dec := json.NewDecoder(bytes.NewReader(sc.Bytes()))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&e); err != nil {
			return nil, fmt.Errorf("%s: %w", where, err)
		}
		edits = append(edits, e)
	}
	return edits, sc.Err()
}

// TestConvergenceEditsHold: each committed list holds its count of edits, none twice, each inside the statement it names,
// which ends in `;`, and leaving a file the chart accepts. A list is fixed: a later one goes beside it.
func TestConvergenceEditsHold(t *testing.T) {
	tab, err := committed()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range []struct {
		list, dir string
		count     int
	}{
		{"convergence-edits.jsonl", "", 200},
		{"convergence-edits-guacamole.jsonl", "guacamole/parses", 20},
	} {
		edits, err := readConvergenceEdits(filepath.Join("testdata", l.list), l.dir != "")
		if err != nil {
			t.Fatal(err)
		}
		if len(edits) != l.count {
			t.Errorf("%s holds %d edits, want %d", l.list, len(edits), l.count)
		}
		for i, e := range edits {
			t.Run(fmt.Sprintf("%s:%d", l.list, i+1), func(t *testing.T) {
				t.Parallel()
				path := std5kPath
				if l.dir != "" {
					path = filepath.Join("testdata", l.dir, e.Case)
				}
				src, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if first := slices.Index(edits, e); first != i {
					t.Errorf("repeats the edit on line %d", first+1)
				}
				end := e.Offset + e.Removed
				if e.StmtStart < 0 || e.Offset < e.StmtStart || e.Removed < 0 || end > e.StmtEnd || e.StmtEnd > len(src) || src[e.StmtEnd-1] != ';' {
					t.Fatalf("bytes [%d,%d) are not inside a statement [%d,%d) of the file's %d bytes", e.Offset, end, e.StmtStart, e.StmtEnd, len(src))
				}
				edited := slices.Concat(src[:e.Offset], []byte(e.Inserted), src[end:])
				if f, ref := load.Load(edited).Parse(tab, edited); f == nil {
					t.Errorf("the edited file is refused at byte %d (%s)", ref.Byte, ref.Reason)
				}
			})
		}
	}
}
