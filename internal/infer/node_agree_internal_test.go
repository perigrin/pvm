// ABOUTME: Pins that two readings of a node are compared on every field of what a walk records, and that a name they
// ABOUTME: leave otherwise keeps none of what they differ in; a field added to either struct fails until it is here.

package infer

import (
	"reflect"
	"testing"

	"tamarou.com/pvm/internal/types"
)

// TestReadingsComparedOnEveryField sets each field of a Symbol, and of a walkState, in one of two and compares them.
// Only where a symbol is declared, and the mark a warning alone reads, are no difference.
func TestReadingsComparedOnEveryField(t *testing.T) {
	symbols := map[string]struct {
		set    func(*Symbol)
		differ bool
	}{
		"Name":          {func(s *Symbol) { s.Name = "&h" }, true},
		"Type":          {func(s *Symbol) { s.Type = types.Int }, true},
		"ReturnType":    {func(s *Symbol) { s.ReturnType = types.Int }, true},
		"list":          {func(s *Symbol) { s.list = listReturn{{t: types.Int}} }, true},
		"ParamTypes":    {func(s *Symbol) { s.ParamTypes = []types.Type{types.Int} }, true},
		"ParamNames":    {func(s *Symbol) { s.ParamNames = []string{"$x"} }, true},
		"ClassType":     {func(s *Symbol) { s.ClassType = "Foo" }, true},
		"ElemType":      {func(s *Symbol) { s.ElemType = types.Int }, true},
		"KeyTypes":      {func(s *Symbol) { s.KeyTypes = map[string]types.Type{"a": types.Int} }, true},
		"Kind":          {func(s *Symbol) { s.Kind = SymSubroutine }, true},
		"proto":         {func(s *Symbol) { s.proto = "($)" }, true},
		"parens":        {func(s *Symbol) { s.parens = true }, true},
		"body":          {func(s *Symbol) { s.body = true }, true},
		"our":           {func(s *Symbol) { s.our = "main::g" }, true},
		"StartByte":     {func(s *Symbol) { s.StartByte = 1 }, false},
		"EndByte":       {func(s *Symbol) { s.EndByte = 1 }, false},
		"decl":          {func(s *Symbol) { s.decl = 1 }, false},
		"was":           {func(s *Symbol) { s.was = &Symbol{} }, false},
		"written":       {func(s *Symbol) { s.written = "h" }, false},
		"PossibleUndef": {func(s *Symbol) { s.PossibleUndef = true }, false},
		"undefAt":       {func(s *Symbol) { s.undefAt = 1 }, false},
		"earlierTurn":   {func(s *Symbol) { s.earlierTurn = 1 }, false},
		"number":        {func(s *Symbol) { s.number = true }, false},
		"carried":       {func(s *Symbol) { s.carried = true }, false},
		"opened":        {func(s *Symbol) { s.opened = types.Undef }, false},
	}
	typ := reflect.TypeFor[Symbol]()
	for i := range typ.NumField() {
		field := typ.Field(i).Name
		f, ok := symbols[field]
		if !ok {
			t.Errorf("Symbol.%s: say here whether two readings may differ in it", field)
			continue
		}
		a, b := Symbol{Name: "&g"}, Symbol{Name: "&g"}
		f.set(&a)
		c := &comparison{full: true}
		c.symbols(scopedName{name: "&g"}, entry{a, true}, entry{b, true})
		if c.full == f.differ {
			t.Errorf("Symbol.%s: two that differ in it agree: %v, want %v", field, c.full, !f.differ)
		}
		switch got := joinRest(a, b); field {
		case "ReturnType", "list", "ParamTypes", "ParamNames", "ClassType", "KeyTypes", "proto", "parens":
			if !reflect.DeepEqual(got, b) {
				t.Errorf("Symbol.%s: joined to %+v, want it not known", field, got)
			}
		default:
			if !reflect.DeepEqual(got, a) {
				t.Errorf("Symbol.%s: joined to %+v, want %+v", field, got, a)
			}
		}
	}

	states := map[string]func(*walkState){
		"pkg":         func(s *walkState) { s.pkg = "P" },
		"strict":      func(s *walkState) { s.strict.on[strictVars] = true },
		"subs":        func(s *walkState) { s.add(declared{name: "main::g"}) },
		"useVars":     func(s *walkState) { s.useVars["$main::v"] = true },
		"match":       func(s *walkState) { s.match = "/(a)/" },
		"warningsOff": func(s *walkState) { s.warningsOff.numeric = true },
		"bitwise":     func(s *walkState) { s.bitwise = featureOn },
		"elems": func(s *walkState) {
			s.elems = map[scopedName]types.Type{{nil, "$a[0]"}: types.Str}
		},
	}
	typ = reflect.TypeFor[walkState]()
	for i := range typ.NumField() {
		field := typ.Field(i).Name
		a := walkState{subs: map[string][]declared{}, useVars: map[string]bool{}}
		b := walkState{subs: map[string][]declared{}, useVars: map[string]bool{}}
		if !a.same(b) {
			t.Fatalf("two states of nothing differ")
		}
		if set, ok := states[field]; !ok {
			t.Errorf("walkState.%s: set it here", field)
		} else if set(&a); a.same(b) != (field == "match") || b.same(a) != (field == "match") {
			t.Errorf("walkState.%s: two that differ in it are the same: %v", field, a.same(b))
		}
		joined := joinStates([]walkState{a, b}, 0)
		if joined.match != "" || len(joined.elems) != 0 {
			t.Errorf("walkState.%s: joined to the match %q and the elements %v, want neither known", field, joined.match, joined.elems)
		}
	}
}
