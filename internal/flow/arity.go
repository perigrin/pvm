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
	class       string // whose constructor it is, that perl makes, or ""
}

// named is a parameter that a call gives by name.
type named struct {
	name     string
	required bool
	class    string // that has the field it is for, or ""
}

// arities reports the calls whose arguments the signature of the sub refuses.
func (a *Analysis) arities() {
	r := a.run
	a.agreed(source.CodeArityMismatch, func(id OpID, op *Op, say func(start, end int, how source.Severity, text string)) {
		if op.Kind != opCall {
			return
		}
		text := ""
		if b, args := r.ownSub(id, op); b != none && op.shares == 0 && r.bodies[b].asks != nil {
			if s := r.bodies[b].asks; s.class == "" || !r.mayEnd(id) { // it looks at the names when all else is done
				text = r.refuses(s, args, id)
			}
		}
		say(op.Start, op.End, source.Error, text)
	})
}

// lacking reports the calls of a method that the class of what it is called on, or one of its classes, does not have.
func (a *Analysis) lacking() {
	r := a.run
	tested := map[[2]int]bool{}
	for i := range r.ops {
		if op := &r.ops[i]; op.Kind == opTest && op.finds() != "" {
			tested[[2]int{op.Start, op.End}] = true
		}
	}
	a.agreed(source.CodeTypeMismatch, func(id OpID, op *Op, say func(start, end int, how source.Severity, text string)) {
		name := op.finds()
		if name == "" || strings.Contains(name, "::") || op.Kind == opCall && tested[[2]int{op.Start, op.End}] {
			return
		}
		on := r.arg(op, id, 0)
		of, any := r.classesOf(on)
		if any {
			return
		}
		without, all := "", on.Members&^asNames&callable == 0
		for i := range of.len() {
			c := of.at(i)
			if c <= numbers {
				continue
			}
			if some, _ := r.proven(c, proof{mayCall, name}); some {
				all = false
			} else if name := r.vars[c].class.name; without == "" || without == "main" {
				without = name
			}
		}
		switch {
		case without == "", without == "main" && !all: // that a `bless` may get no class is not known
			say(op.Start, op.End, source.Error, "")
		case all && !r.byCall(op.Args[0], on.Members, id):
			say(op.Start, op.End, source.Error, fmt.Sprintf(textNoMethod, name, without))
		default:
			say(op.Start, op.End, source.Info, fmt.Sprintf(textNoMethod, name, without)+onlySome)
		}
	})
}

// agreed reports what each operation says of a place, where all that are of the same place say the same: a text may be
// lowered more than once. An empty text is that there is nothing to say.
func (a *Analysis) agreed(code string, of func(id OpID, op *Op, say func(start, end int, how source.Severity, text string))) {
	if a.GaveUp() {
		return
	}
	type place struct{ start, end int }
	type report struct {
		how  source.Severity
		text string
	}
	said, order := map[place]report{}, []place(nil)
	for _, id := range a.operations() {
		of(id, &a.run.ops[id], func(start, end int, how source.Severity, text string) {
			p, x := place{start, end}, report{how, text}
			if was, ok := said[p]; !ok {
				order = append(order, p)
			} else if was != x {
				x = report{}
			}
			said[p] = x
		})
	}
	for _, p := range order {
		if x := said[p]; x.text != "" {
			a.Diagnostics = append(a.Diagnostics, source.Diagnostic{StartByte: uint32(p.start), EndByte: uint32(p.end),
				Code: code, Severity: x.how, Message: x.text})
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
	case n > s.most && s.rest == 0 && len(s.named) == 0 && s.class == "":
		return arityText("many", s, n, s.most, s.most > s.least, "most")
	case n > s.most && (n-s.most)%2 != 0 && s.class != "": // perl warns, and takes an undef for the last
		return ""
	case n > s.most && (n-s.most)%2 != 0 && s.rest != '@':
		return "Odd name/value argument for subroutine '" + s.sub + "'"
	case len(s.named) == 0 && s.class == "":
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
			if p.class != "" { // perl dies of the first
				return "Required parameter '" + p.name + `' is missing for "` + p.class + `" constructor`
			}
			missing = append(missing, p.name)
		}
	}
	switch {
	case s.class != "" && len(unknown) > 0:
		return `Unrecognized parameters for "` + s.class + `" constructor: ` + strings.Join(unknown, ", ")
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
