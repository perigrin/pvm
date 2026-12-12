// ABOUTME: Holds testdata/branching/ to its rules: the construct table's rows and columns, the census recomputed from
// ABOUTME: the corpora against census.txt and points/, and the census inside the stop the spike's range sets.

package chart

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

// branchConstructs are the constructs constructs.txt has a row for, each named by what follows the word.
var branchConstructs = []string{"&", "/", "<", "%", "<<", "{", "*", ".5", "x", "//", "-e", "-bar", "[", "<$fh>",
	"handle slot", "foo (", "foo ?", "foo $x", ":infix"}

// constructRow is one record of constructs.txt.
type constructRow struct {
	disposition string
	cols        map[string]string // column -> reading
	cells       map[string]string // column -> the whole cell
}

func readConstructs(t *testing.T) (map[string]*constructRow, []string) {
	t.Helper()
	f, err := os.Open("testdata/branching/constructs.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := map[string]*constructRow{}
	var order []string
	var cur *constructRow
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case l == "" || strings.HasPrefix(l, "#"):
		case strings.HasPrefix(l, "row "):
			name := strings.TrimPrefix(l, "row ")
			cur = &constructRow{cols: map[string]string{}, cells: map[string]string{}}
			rows[name] = cur
			order = append(order, name)
		case cur == nil:
			t.Fatalf("constructs.txt: %q before any row", l)
		case strings.HasPrefix(l, "disposition: "):
			cur.disposition = strings.TrimPrefix(l, "disposition: ")
		case strings.HasPrefix(l, "note: "):
		default:
			col, cell, ok := strings.Cut(l, ": ")
			parts := strings.Split(cell, " | ")
			if !ok || len(parts) < 3 || !strings.HasPrefix(parts[len(parts)-1], "perl -MO=") {
				t.Errorf("constructs.txt: %q is not \"<column>: <reading> | <perl's output> | <one-liner>\"", l)
				continue
			}
			cur.cols[col], cur.cells[col] = parts[0], cell
		}
	}
	return rows, order
}

// TestBranchConstructTable: every construct has a row with a disposition, and a branched row carries perl
// 5.42.0's reading in every declaration column.
func TestBranchConstructTable(t *testing.T) {
	rows, _ := readConstructs(t)
	readings := map[string]bool{"operator": true, "term": true, "block": true, "call": true, "syntax-error": true}
	for _, name := range branchConstructs {
		r := rows[name]
		if r == nil {
			t.Errorf("constructs.txt has no row for %q", name)
			continue
		}
		switch d := r.disposition; {
		case d == "branched":
			for _, col := range []string{"undeclared", "sub foo();", "sub foo;", "($)", "(&…)"} {
				if !readings[r.cols[col]] {
					t.Errorf("row %q, branched, has no reading in column %q (got %q)", name, col, r.cols[col])
				}
			}
		case strings.HasPrefix(d, "same segmentation: "), strings.HasPrefix(d, "excluded: "):
			if len(r.cols) == 0 {
				t.Errorf("row %q gives no perl reading for its disposition", name)
			}
		default:
			t.Errorf("row %q: disposition %q is not branched, same segmentation: <why> or excluded: <why>", name, d)
		}
		for col, rd := range r.cols {
			if !readings[rd] {
				t.Errorf("row %q, column %q: reading %q is none of operator, term, block, call, syntax-error", name, col, rd)
			}
		}
	}
}

// TestBranchConstructTableBraceUsesIndirect: the `{` row is decided by the indirect feature and the `(&…)`
// prototype, not by the empty prototype alone.
func TestBranchConstructTableBraceUsesIndirect(t *testing.T) {
	rows, _ := readConstructs(t)
	r := rows["{"]
	if r == nil {
		t.Fatal("constructs.txt has no `{` row")
	}
	for _, col := range []string{"indirect on", "indirect off", "(&…)"} {
		if r.cols[col] == "" {
			t.Errorf("the `{` row has no %q column", col)
		}
	}
	if r.cols["indirect on"] == r.cols["indirect off"] {
		t.Errorf("the `{` row reads %q with indirect on and off alike", r.cols["indirect on"])
	}
	if r.cols["(&…)"] != "block" {
		t.Errorf("the `{` row's (&…) column reads %q, want block", r.cols["(&…)"])
	}
}
