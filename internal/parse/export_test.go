// ABOUTME: Exposes package internals to this package's external tests, and only to them.
// ABOUTME: Compiled only under go test.
package parse

import (
	"fmt"
	"strings"

	"tamarou.com/pvm/internal/types"
)

// CoreTable is coreTable, for TestCoreDeclarationsArePerls (coretable_test.go): its test asks
// perl through conformance, which imports this package.
var CoreTable = coreTable

// DerivedPrototypes reads a CORE.tpm as coreProtos does, for
// TestCoreDerivedPrototypesArePerls (coretypes_test.go), and gives each
// builtin the prototype its line gives, without parentheses: the one its
// types derive, or as written where the line is untyped or writes a
// trailing `;` its types cannot (RFC 0001, "A typed signature and a
// prototype say the same thing"). A derived `@` stays `@`, which perl
// reports for a builtin that parses as one with no prototype does.
func DerivedPrototypes(src []byte) (map[string]string, error) {
	protos, sigs, err := coreProtos(src)
	if err != nil {
		return nil, err
	}
	for name, s := range sigs {
		// A multi's candidates derive one prototype by
		// 01a10dc1-3499-7e2b-9e6f-d935084437fa; an invocant derives none,
		// and so do `:unary` and `:listop`.
		if _, ok := protos[name]; !ok && len(s) == 1 && s[0].Invocant == nil && !s[0].Unary && !s[0].ListOp {
			protos[name] = prototypeFromTypes(s[0])
		}
	}
	return protos, nil
}

// CoreSignatures is coreSignatures, for TestCoreTypesMatchMeasuredSignatures
// (coretypes_test.go).
var CoreSignatures = coreSignatures

// CoreSignaturesOf reads a CORE.tpm as coreProtos does and gives its typed
// signatures by builtin, for the batch checks in coretypes_test.go, which
// run over copies of the file as well as the file itself.
func CoreSignaturesOf(src []byte) (map[string][]types.Signature, error) {
	_, sigs, err := coreProtos(src)
	return sigs, err
}

// FaithfulTokens is faithfulTokens, for TestFaithfulTokens and the
// closed-set tests (fidelity_test.go).
var FaithfulTokens = faithfulTokens

// CanonTokens is canonTokens, for TestCanonMarksParenNodePairs
// (fidelity_test.go).
var CanonTokens = canonTokens

// DroppedKinds is droppedKinds, for TestFaithfulForgivenessIsClosed
// (fidelity_test.go).
var DroppedKinds = droppedKinds

// FaithfulStop is where Faithful stops on n: the source and canon token
// indexes of the first difference it could not forgive, for the faithful
// queue (faithful_queue_test.go). differs is false on a faithful tree.
//
// faithfulTokens names only the source index of a token difference, so the
// canon index is counted from what it forgave: an extra-nesting paren
// advances the source alone, a last semicolon the canon alone, and every
// other step both.
func FaithfulStop(n *Node, src []byte) (w, g int, differs bool) {
	ok, forgiven, why := faithfulTokens(significantTokens(src), canonTokens(n, src))
	if ok {
		return 0, 0, false
	}
	if _, err := fmt.Sscanf(why, "token %d:", &w); err == nil {
		g = w
		for _, f := range forgiven {
			switch f.Rule {
			case ruleExtraNesting:
				g--
			case ruleLastSemicolon:
				g++
			}
		}
		return w, g, true
	}
	if i := strings.LastIndex(why, "(matched "); i >= 0 {
		if _, err := fmt.Sscanf(why[i:], "(matched %d and %d)", &w, &g); err == nil {
			return w, g, true
		}
	}
	panic("FaithfulStop: unrecognised verdict " + why)
}

// Triage is triage's strategy name, for TestTriageMatchesDefinedInvalidation
// (incremental_fuzz_test.go), whose §7.7.3 table holds strategy names.
func Triage(old *Node, src []byte, e Edit) string { return triage(old, src, e).String() }

// WidenAnchor is the span of the node widen anchors e at, for the same test.
func WidenAnchor(old *Node, src []byte, e Edit) (start, end int) {
	_, n := widen(old, src, e)
	return n.Start, n.End
}

// RepairedSpan is the span, in src, of the statement Session.Repair
// re-parsed, and Repair's ok, for TestRepairInvalidationMatchesSpec.
func RepairedSpan(old *Node, e Edit, path string, src []byte, roots ...string) (start, end int, ok bool) {
	_, n, ok := sessionRepair(old, e, path, src, roots, nil)
	if !ok {
		return 0, 0, false
	}
	return n.Start, n.End, true
}

// ModuleCacheParses is how many modules the parses sharing c parsed rather
// than replayed, for modulecache_test.go.
func ModuleCacheParses(c *ModuleCache) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.parses
}

// ModuleCacheHolds reports that c holds an entry for the module name.
func ModuleCacheHolds(c *ModuleCache, name string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := range c.entries {
		if k.name == name {
			return true
		}
	}
	return false
}

// DeclaredOperator is an operatorDecl as plain data, for DeclarationFacts.
type DeclaredOperator struct {
	Name, Fixity, Class    string
	Sig                    types.Signature
	Multi                  bool
	Tighter, Looser, Equiv []string
	Assoc                  string
}

// DeclaredSyntax is a declaredSyntax as plain data, for DeclarationFacts.
type DeclaredSyntax struct {
	Prefix, Statement bool
	Pieces            []string
}

// DeclarationFacts is every field of moduleFacts, as readDeclaration fills it, for the chart's differential
// against it (TestTPMDifferentialAgainstReadDeclaration, decision M1a §5.2). Errors and warnings are their text.
type DeclarationFacts struct {
	Signatures           map[string][]types.Signature
	Operators, Relations []DeclaredOperator
	Variables            map[string]types.Param
	Exports, Defaults    []string
	Tags                 map[string][]string
	Protos               map[string]string
	Syntax               map[string]DeclaredSyntax
	Declared             bool
	Errors, Warnings     []string
	Packages, Globs      []string
	Opaque, Dynamic      bool
	Builder, LoadsXS     bool
}

// ReadDeclarationFacts is readDeclaration of src, as the resolver reads a .tpm, as DeclarationFacts.
func ReadDeclarationFacts(src []byte) DeclarationFacts {
	return declarationFactsOf(readDeclaration(src, nil))
}

// ModuleFactsOf is what a fresh resolver searching dirs reads of module, a `.pl` name as a required file, as
// DeclarationFacts, for the loader's differential against RD (TestLoaderMatchesRDModuleFacts, perigrin: "Move it into
// internal/parse (Recommended)"). ok is false where the resolver reaches nothing.
func ModuleFactsOf(module string, dirs []string) (DeclarationFacts, bool) {
	r := newResolver(dirs, false)
	resolve := r.resolve
	if isRequiredPath(module) {
		resolve = r.resolveFile
	}
	f, ok := resolve(module)
	if !ok {
		return DeclarationFacts{}, false
	}
	return declarationFactsOf(f), true
}

// InterpreterSubs is interpreterSubs, and BuiltinBundle builtinBundle, for TestLoaderBuiltinsMatchRD: the loader keeps
// a copy of their builtin:: entries until RD goes (perigrin: "Chart copy until RD goes (Recommended)").
var (
	InterpreterSubs = interpreterSubs
	BuiltinBundle   = builtinBundle
)

// declarationFactsOf is f as DeclarationFacts.
func declarationFactsOf(f moduleFacts) DeclarationFacts {
	ops := func(in []operatorDecl) []DeclaredOperator {
		var out []DeclaredOperator
		for _, op := range in {
			out = append(out, DeclaredOperator{op.name, op.fixity, op.class, op.sig, op.multi, op.tighter, op.looser, op.equiv, op.assoc})
		}
		return out
	}
	text := func(errs []error) []string {
		var out []string
		for _, err := range errs {
			out = append(out, err.Error())
		}
		return out
	}
	syntax := map[string]DeclaredSyntax{}
	for name, s := range f.syntax {
		syntax[name] = DeclaredSyntax{s.prefix, s.statement, s.pieces}
	}
	return DeclarationFacts{
		Signatures: f.signatures, Operators: ops(f.operators), Relations: ops(f.relations), Variables: f.variables,
		Exports: f.exports, Defaults: f.defaults, Tags: f.tags, Protos: f.protos, Syntax: syntax,
		Declared: f.declared, Errors: text(f.errs), Warnings: text(f.warns),
		Packages: f.packages, Globs: f.globs, Opaque: f.opaque, Dynamic: f.dynamic, Builder: f.builder, LoadsXS: f.loadsXS,
	}
}
