// ABOUTME: The calls that perl ends the program at, as the sub's signature asks for other arguments.
// ABOUTME: Said only where the number of arguments is known, and in perl's words.

package flow

import (
	"fmt"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/source"
)

// signature is what a signature asks of a call.
type signature struct {
	sub         string // the name that perl has for the sub
	least, most int    // how many arguments by position
	rest        byte   // '@' or '%' where it takes what follows, or 0
	named       []named
}

// named is a parameter that a call gives by name.
type named struct {
	name     string
	required bool
}

// arities reports the calls whose arguments the signature of the sub refuses.
func (a *Analysis) arities() {
	r := a.run
	type place struct{ start, end int }
	said, order := map[place]string{}, []place(nil)
	for i := range r.ops {
		id, op := OpID(i), &r.ops[i]
		if op.Kind != opCall || op.looks || !r.reached(op.block) || a.leftOut(id, op) {
			continue
		}
		text := ""
		if b, args := r.ownSub(id, op); b != none && op.shares == 0 && r.bodies[b].asks != nil {
			text = r.refuses(r.bodies[b].asks, args, id)
		}
		p := place{op.Start, op.End}
		if was, ok := said[p]; !ok {
			order = append(order, p)
		} else if was != text { // the readings differ
			text = ""
		}
		said[p] = text
	}
	for _, p := range order {
		if said[p] != "" {
			a.Diagnostics = append(a.Diagnostics, source.Diagnostic{StartByte: uint32(p.start), EndByte: uint32(p.end),
				Code: source.CodeArityMismatch, Severity: source.Error, Message: said[p]})
		}
	}
}

// refuses is what perl says of a call that gives args, or nothing where it takes them, or may.
func (r *run) refuses(s *signature, args []Operand, id OpID) string {
	n := 0
	var given []Operand // each that is one value
	for _, o := range args {
		t := r.typeOf(o, id)
		if t.list == nil {
			given = append(given, o)
			n++
			continue
		}
		if t.list.loose || t.list.sure != len(t.list.at) || !t.list.rest.none() {
			return ""
		}
		n += t.list.sure
		given = append(given, make([]Operand, t.list.sure)...)
	}
	switch {
	case n < s.least:
		return arityText("few", s, n, s.least, s.most > s.least || s.rest != 0 || len(s.named) > 0, "least")
	case n > s.most && s.rest == 0 && len(s.named) == 0:
		return arityText("many", s, n, s.most, s.most > s.least, "most")
	case n > s.most && (n-s.most)%2 != 0 && s.rest != '@':
		return "Odd name/value argument for subroutine '" + s.sub + "'"
	case len(s.named) == 0:
		return ""
	}
	var names []string
	for i := s.most; i < n; i += 2 {
		if given[i].kind != literal {
			return ""
		}
		names = append(names, given[i].fixed.text)
	}
	var unknown, missing []string
	for _, x := range names {
		if s.rest == 0 && !slices.ContainsFunc(s.named, func(p named) bool { return p.name == x }) {
			unknown = append(unknown, x)
		}
	}
	for _, p := range s.named {
		if p.required && !slices.Contains(names, p.name) {
			missing = append(missing, p.name)
		}
	}
	switch {
	case len(unknown) > 0:
		return "Unrecognized " + inQuotes(unknown) + " to subroutine '" + s.sub + "'"
	case len(missing) > 0:
		return "Missing required " + inQuotes(missing) + " to subroutine '" + s.sub + "'"
	}
	return ""
}

func arityText(how string, s *signature, got, want int, open bool, bound string) string {
	expected := fmt.Sprint(want)
	if open {
		expected = "at " + bound + " " + expected
	}
	return fmt.Sprintf("Too %s arguments for subroutine '%s' (got %d; expected %s)", how, s.sub, got, expected)
}

func inQuotes(names []string) string {
	s := ""
	if len(names) > 1 {
		s = "s"
	}
	more := ""
	if len(names) > 5 { // perl names no more than these
		names, more = names[:5], ", ..."
	}
	return "named parameter" + s + " '" + strings.ReplaceAll(strings.Join(names, "', '"), "\n", `\n`) + "'" + more
}
