// ABOUTME: Tests that sameKey, the on-demand lattice's merge test, sees a change in every field of the lexer's state.
// ABOUTME: Fields are walked by reflection, nested ones included, so one added later fails here until it is compared.

package lexer

import (
	"reflect"
	"testing"
)

// notCompared are the lexer's fields sameKey leaves out, each with the reason. A field a merge may ignore goes here;
// any other goes into sameKey.
var notCompared = map[string]string{
	"src":         "every path of one lattice lexes the same source",
	"pos":         "sameKey is asked only of nodes at one byte",
	"peekEnd":     "read only where a checkpoint is recorded, which lexing on demand never does",
	"hook":        "every path of one lattice asks the hook it was started with",
	"replaced":    "asked as the hook is, and as constant",
	"declsShared": "says who may write the declared-subs sets, not what they hold",
}

// TestSameKeyListsEveryLexerField: a merge is final and nothing verifies it, so a field sameKey missed would merge two
// paths that lex on differently. Each field of lexer, and of every struct it holds, is changed in one of two equal
// states: sameKey must tell them apart, or, for a field notCompared lists, must not. toks is compared as keyWindow,
// which holds the one token here.
func TestSameKeyListsEveryLexerField(t *testing.T) {
	src := []byte("  ")
	typ := reflect.TypeFor[lexer]()
	for name := range notCompared {
		if _, ok := typ.FieldByName(name); !ok {
			t.Errorf("notCompared lists %s, which lexer does not have", name)
		}
	}
	for i := range typ.NumField() {
		name := typ.Field(i).Name
		_, left := notCompared[name]
		for path, vary := range variations(t, name, typ.Field(i).Type) {
			a, b := lexer{src: src}, lexer{src: src}
			set := func(l *lexer, v reflect.Value) {
				f := reflect.ValueOf(l).Elem().Field(i)
				reflect.NewAt(f.Type(), f.Addr().UnsafePointer()).Elem().Set(v)
			}
			x, y := vary()
			set(&a, x)
			set(&b, x)
			if !sameKey(&a, &b) {
				t.Errorf("%s: sameKey tells two equal states apart", path)
			}
			set(&b, y)
			switch same := sameKey(&a, &b); {
			case same && !left:
				t.Errorf("sameKey does not compare lexer.%s: compare it, or list it in notCompared with the reason", path)
			case !same && left:
				t.Errorf("sameKey compares lexer.%s, which notCompared lists as left out", path)
			}
		}
	}
}

// variations are pairs of values of typ that differ in one place, by the path to it: a scalar's value, each field of a
// struct, a slice's length and each place in its element, a map's length, key and each place in its value.
func variations(t *testing.T, path string, typ reflect.Type) map[string]func() (x, y reflect.Value) {
	out := map[string]func() (x, y reflect.Value){}
	fixed := func(path string, x, y reflect.Value) {
		out[path] = func() (reflect.Value, reflect.Value) { return x, y }
	}
	zero := reflect.Zero(typ)
	one := reflect.New(typ).Elem()
	switch typ.Kind() {
	case reflect.Bool:
		one.SetBool(true)
		fixed(path, zero, one)
	case reflect.Int:
		one.SetInt(1)
		fixed(path, zero, one)
	case reflect.Uint8:
		one.SetUint(1)
		fixed(path, zero, one)
	case reflect.String:
		one.SetString("x")
		fixed(path, zero, one)
	case reflect.Struct:
		for i := range typ.NumField() {
			for p, vary := range variations(t, path+"."+typ.Field(i).Name, typ.Field(i).Type) {
				out[p] = func() (reflect.Value, reflect.Value) {
					fx, fy := vary()
					x, y := reflect.New(typ).Elem(), reflect.New(typ).Elem()
					for v, f := range map[reflect.Value]reflect.Value{x: fx, y: fy} {
						reflect.NewAt(f.Type(), v.Field(i).Addr().UnsafePointer()).Elem().Set(f)
					}
					return x, y
				}
			}
		}
	case reflect.Slice:
		slice := func(e reflect.Value) reflect.Value { return reflect.Append(zero, e) }
		fixed(path+" (length)", zero, slice(reflect.Zero(typ.Elem())))
		for p, vary := range variations(t, path+"[]", typ.Elem()) {
			out[p] = func() (reflect.Value, reflect.Value) { x, y := vary(); return slice(x), slice(y) }
		}
	case reflect.Map:
		entry := func(k, v reflect.Value) reflect.Value {
			m := reflect.MakeMap(typ)
			m.SetMapIndex(k, v)
			return m
		}
		k, v := reflect.Zero(typ.Key()), reflect.Zero(typ.Elem())
		fixed(path+" (length)", zero, entry(k, v))
		for p, vary := range variations(t, path+" (key)", typ.Key()) {
			out[p] = func() (reflect.Value, reflect.Value) { x, y := vary(); return entry(x, v), entry(y, v) }
		}
		for p, vary := range variations(t, path+"{}", typ.Elem()) {
			out[p] = func() (reflect.Value, reflect.Value) { x, y := vary(); return entry(k, x), entry(k, y) }
		}
	case reflect.Func: // replaced, the only one
		one.Set(reflect.ValueOf(func(string, string, int) int { return 0 }))
		fixed(path, zero, one)
	case reflect.Interface: // the hook, the only one
		one.Set(reflect.ValueOf(noFeatures{}))
		fixed(path, zero, one)
	default:
		t.Fatalf("lexer.%s is a %s, which this test cannot vary: teach it to", path, typ.Kind())
	}
	return out
}
