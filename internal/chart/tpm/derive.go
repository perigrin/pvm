// ABOUTME: The chart's derivation between a .tpm sub's prototype and its types, RFC 0001's table read both ways.
// ABOUTME: Ported from RD's derive.go, which retires with RD in M6; the differential holds the two to one answer meanwhile.

// A copy of internal/parse/derive.go, ruled "Accept copy until RD goes (Recommended)" (2026-12-07): the differential catches drift.

package tpm

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/types"
)

// typesFromPrototype reads a prototype, without its parentheses, into the coarse typed signature RFC 0001's table
// gives each character, `;` making each parameter after it optional. derived is false for `\*` and `\[...]`, which
// no parameter spells.
func typesFromPrototype(proto string) (sig types.Signature, derived bool, err error) {
	// The type each backslashed character's parameter takes: the one
	// container the caller writes.
	aliasTypes := map[byte]types.Type{'$': types.Scalar, '@': types.Array, '%': types.Hash, '&': types.Code}
	optional, list := false, -1
	for i := 0; i < len(proto); i++ {
		c := proto[i]
		if c == ';' {
			optional = true
			continue
		}
		// The `@` or `%` takes every argument, so nothing after it can be
		// filled: the final-List rule, as the typed reader enforces it.
		if list >= 0 {
			container, kind := "Array", "array"
			if proto[list] == '%' {
				container, kind = "Hash", "hash"
			}
			return types.Signature{}, false, fmt.Errorf(`prototype (%s): List parameter %c is not last; a single %s followed by more parameters is %s \%c, as in (%s\%s)`,
				proto, proto[list], kind, container, proto[list], proto[:list], proto[list:])
		}
		var p types.Param
		switch c {
		case '$':
			p = types.Param{Sigil: '$', Type: types.Scalar}
		case '_':
			p = types.Param{Sigil: '$', Type: types.Scalar, Default: "$_"}
		case '+':
			p = types.Param{Sigil: '$', Type: types.Array | types.Hash | types.Scalar}
		case '@', '%':
			p = types.Param{Sigil: c, Type: types.List}
			list = i
		case '&':
			p = types.Param{Sigil: '&', Type: types.Code}
		case '*':
			p = types.Param{Sigil: '*', Type: types.Glob}
		case '\\':
			if i+1 < len(proto) && strings.IndexByte("$@%&", proto[i+1]) >= 0 {
				i++
				p = types.Param{Sigil: proto[i], Type: aliasTypes[proto[i]], Alias: true}
				break
			}
			if i+1 < len(proto) && strings.IndexByte("*[", proto[i+1]) >= 0 {
				return types.Signature{}, false, nil
			}
			return types.Signature{}, false, fmt.Errorf("prototype (%s) has %q, which is not a prototype character", proto, proto[i:min(i+2, len(proto))])
		default:
			return types.Signature{}, false, fmt.Errorf("prototype (%s) has %q, which is not a prototype character", proto, proto[i:i+1])
		}
		p.Required = !p.Slurpy() && c != '_' && !optional
		sig.Params = append(sig.Params, p)
	}
	return sig, true, nil
}

// prototypeFromTypes gives the prototype, without its parentheses, that a typed signature's parameters state: the
// table read the other way, `+` for a `$` typed exactly Array|Hash|Scalar (or that and Void), `_` for one defaulting
// to `$_`, and a `;` before the first optional parameter other than `_`. A wider type stays `$`: measured on 5.42,
// `f(@a)` passes an ARRAY reference under `+` but the count under `$`; and Void does not change the character: measured
// on 5.42, `f(())` under `+` passes one undef.
func prototypeFromTypes(sig types.Signature) string {
	var b strings.Builder
	semicolon := false
	for _, p := range sig.Params {
		slurpy := p.Slurpy()
		topic := p.Sigil == '$' && p.Default == "$_"
		if !p.Required && !slurpy && !topic && !semicolon {
			b.WriteByte(';')
			semicolon = true
		}
		switch {
		case p.Alias:
			b.WriteByte('\\')
			b.WriteByte(p.Sigil)
		case p.Sigil == '$' && p.Type|types.Void == types.List:
			b.WriteByte('+')
		case topic:
			b.WriteByte('_')
		default:
			b.WriteByte(p.Sigil)
		}
	}
	return b.String()
}

// agreement reports a declared prototype, in its parentheses, that disagrees with the one its types give, reading the
// declared one through the table first; a `\[...]` is compared as written, less a trailing `;`, since perl keeps it as
// written (measured on 5.42, `sub f (\[@%])` reports `\[@%]`).
func agreement(declared, fromTypes string) error {
	proto := strings.TrimSuffix(strings.TrimPrefix(declared, "("), ")")
	canon := strings.TrimRight(proto, ";")
	if !strings.Contains(proto, `\[`) {
		sig, derived, err := typesFromPrototype(proto)
		if err != nil || !derived {
			return err
		}
		canon = prototypeFromTypes(sig)
	}
	if canon != fromTypes {
		return fmt.Errorf(":prototype%s disagrees with its types, which give (%s)", declared, fromTypes)
	}
	return nil
}

// candidatesDifferInArity reports whether a multi's candidates differ in arity: least, unbounded, or, when bounded,
// how many parameters they take at most.
func candidatesDifferInArity(sigs []types.Signature) bool {
	if len(sigs) == 0 {
		return false
	}
	wantLeast, wantUnbounded := sigs[0].Arity()
	wantMost := len(sigs[0].Params)
	for _, s := range sigs[1:] {
		least, unbounded := s.Arity()
		if least != wantLeast || unbounded != wantUnbounded {
			return true
		}
		if !unbounded && len(s.Params) != wantMost {
			return true
		}
	}
	return false
}

// prototypeAdmitsArity reports whether declared, stated for a multi whose candidates differ only in arity, admits
// every candidate's arity (List::Util::sum's `@`); false for a prototype typesFromPrototype cannot read.
func prototypeAdmitsArity(declared string, sigs []types.Signature) bool {
	proto := strings.TrimSuffix(strings.TrimPrefix(declared, "("), ")")
	sig, derived, err := typesFromPrototype(strings.TrimRight(proto, ";"))
	if err != nil || !derived {
		return false
	}
	declLeast, declUnbounded := sig.Arity()
	for _, s := range sigs {
		if s.Invocant != nil {
			return false
		}
		candLeast, candUnbounded := s.Arity()
		if declLeast > candLeast {
			return false
		}
		switch {
		case candUnbounded && !declUnbounded:
			return false
		case !candUnbounded && !declUnbounded && len(sig.Params) < len(s.Params):
			return false
		}
	}
	return true
}

// prototypeFromCandidates gives the one prototype a multi's candidates state together: candidates differing only in
// which container one aliased parameter takes derive `\[...]` of those containers in declaration order; any other
// difference, or an invocant, derives none, and err says why.
func prototypeFromCandidates(sigs []types.Signature) (proto string, err error) {
	// Candidates group by their parameters, as the prototype sees them:
	// the return type never splits a group, so `keys`' four candidates
	// are two groups and `localtime`'s two are one.
	var protos []string
	for _, s := range sigs {
		if s.Invocant != nil {
			return "", errors.New("an invocant colon derives no prototype")
		}
		if p := prototypeFromTypes(s); !slices.Contains(protos, p) {
			protos = append(protos, p)
		}
	}
	// A `\` is always followed by its sigil, so one differing byte after
	// a shared `\` is one aliased position whose container differs.
	inexpressible := fmt.Errorf("its candidates give (%s), which no one prototype states", strings.Join(protos, "), ("))
	at := -1
	for _, p := range protos[1:] {
		if len(p) != len(protos[0]) {
			return "", inexpressible
		}
	}
	for i := range len(protos[0]) {
		for _, p := range protos[1:] {
			if p[i] != protos[0][i] && at != i {
				if at >= 0 || i == 0 || protos[0][i-1] != '\\' {
					return "", inexpressible
				}
				at = i
			}
		}
	}
	if at < 0 {
		return protos[0], nil
	}
	var union strings.Builder
	for _, p := range protos {
		union.WriteByte(p[at])
	}
	return protos[0][:at-1] + `\[` + union.String() + "]" + protos[0][at+1:], nil
}
