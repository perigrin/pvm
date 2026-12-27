// ABOUTME: Reads a declaration file's facts as one record, its packages' together, for the tests that hold one file.
// ABOUTME: A file the reader refuses whole is one error and no facts, so a test asks both kinds of refusal one way.

package tpm

import (
	"errors"
	"maps"
	"slices"
	"sync"

	"tamarou.com/pvm/internal/declarations"
	"tamarou.com/pvm/internal/types"
)

// declared is one declaration file's facts, whatever package holds each.
type declared struct {
	errs, warns          []error
	signatures           map[string][]types.Signature
	protos               map[string]string
	variables            map[string]types.Param
	exports, defaults    []string
	tags                 map[string][]string
	syntax               map[string]Syntax
	operators, relations []Operator
}

// readDeclaration reads src's facts.
func readDeclaration(src []byte) declared {
	d := declared{signatures: map[string][]types.Signature{}, protos: map[string]string{},
		variables: map[string]types.Param{}, tags: map[string][]string{}, syntax: map[string]Syntax{}}
	f, err := ReadFacts(src)
	if err != nil {
		d.errs = []error{err}
		return d
	}
	d.errs, d.warns = f.Errors, f.Warnings
	for _, name := range slices.Sorted(maps.Keys(f.Packages)) {
		p := f.Packages[name]
		maps.Copy(d.signatures, p.Signatures)
		maps.Copy(d.protos, p.Protos)
		maps.Copy(d.variables, p.Variables)
		maps.Copy(d.tags, p.Tags)
		maps.Copy(d.syntax, p.Syntax)
		d.exports = append(d.exports, p.Exports...)
		d.defaults = append(d.defaults, p.Defaults...)
		d.operators = append(d.operators, p.Operators...)
		d.relations = append(d.relations, p.Relations...)
	}
	return d
}

// coreFacts is the shipped CORE.tpm's facts, read once.
var coreFacts = sync.OnceValue(func() declared {
	src, ok := declarations.DeclarationFile("CORE")
	if !ok {
		panic("CORE.tpm is not embedded")
	}
	d := readDeclaration(src)
	if len(d.errs) > 0 {
		panic(errors.Join(d.errs...))
	}
	return d
})

// coreSignatures is each builtin's candidates in the shipped CORE.tpm.
func coreSignatures() map[string][]types.Signature { return coreFacts().signatures }

// coreTable is the shipped CORE.tpm's prototypes, as protoTable gives them.
func coreTable() map[string]string { return protoTable(coreFacts()) }

// protoTable is each builtin's prototype without its parentheses; one perl gives none has no entry.
func protoTable(d declared) map[string]string {
	protos := map[string]string{}
	for name, proto := range d.protos {
		if proto != "" {
			protos[name] = trimParens(proto)
		}
	}
	return protos
}

// coreProtos reads a CORE.tpm's prototypes and signatures, or its errors.
func coreProtos(src []byte) (map[string]string, map[string][]types.Signature, error) {
	d := readDeclaration(src)
	if len(d.errs) > 0 {
		return nil, nil, errors.Join(d.errs...)
	}
	return protoTable(d), d.signatures, nil
}

// coreOperator is the candidates the shipped CORE.tpm declares for an operator, and coreBuiltin for a builtin.
func coreOperator(op, fixity string) (sigs []types.Signature) {
	for _, o := range coreFacts().operators {
		if o.Name == op && o.Fixity == fixity {
			sigs = append(sigs, o.Sig)
		}
	}
	return sigs
}

func coreBuiltin(name string) []types.Signature { return coreSignatures()[name] }

// coreSignaturesOf reads a CORE.tpm's signatures alone.
func coreSignaturesOf(src []byte) (map[string][]types.Signature, error) {
	_, sigs, err := coreProtos(src)
	return sigs, err
}

// derivedPrototypes reads a CORE.tpm and gives each builtin the prototype its line gives, without parentheses: the one
// its types derive, or as written where the line is untyped or writes a trailing `;` its types cannot. A derived `@`
// stays `@`, which perl reports as no prototype. A multi, an invocant, `:unary` and `:listop` derive none here.
func derivedPrototypes(src []byte) (map[string]string, error) {
	protos, sigs, err := coreProtos(src)
	if err != nil {
		return nil, err
	}
	for name, s := range sigs {
		if _, ok := protos[name]; !ok && len(s) == 1 && s[0].Invocant == nil && !s[0].Unary && !s[0].ListOp {
			protos[name] = prototypeFromTypes(s[0])
		}
	}
	return protos, nil
}
