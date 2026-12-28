// ABOUTME: NodeProjectIndex: the analyses of the modules AnalyzeNode's calls reach, each loaded through the chart's loader.
// ABOUTME: Modules are found on the invocation's @INC in perl's order; a module's .tpm governs over its source.

package infer

import (
	"cmp"
	"os"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
	"tamarou.com/pvm/internal/types"
)

// NodeProjectIndex is the analyses of the modules calls reach, for AnalyzeNode. It searches the invocation's @INC and
// nothing else, as perl 5.42.0 does: neither the file's directory nor a project lib the invocation does not name. Each
// module is loaded through the chart's loader on that @INC, parsed under the scope the loader gives, and analysed once.
// It is not for concurrent use.
type NodeProjectIndex struct {
	// Options is what every file is analysed with; the index sets Loaded and Index itself.
	Options Options
	// FollowSource is whether a call into a module without a .tpm is typed from its source, which is then analysed with
	// everything its own calls reach. Off, such a call has no type, and no file but the one asked for is analysed.
	FollowSource bool
	// Cache is what the index's loads read modules through, so that a module many files use is parsed once. The index has
	// one of its own; indexes on different @INCs may be given the same, before either analyses a file.
	Cache *load.ModuleCache
	// Stop, unless nil, is asked again and again while files are loaded and parsed, on the goroutine that parses; an error
	// it gives ends the analysis there, and AnalyzeFile and AnalyzeSource give that error. It may be set anew between their
	// calls. The index and the Cache then hold nothing half read.
	Stop func() error
	// stopped is the error Stop gave in the call now under way, and under how deep in AnalyzeSource and Module that is.
	stopped error
	under   int
	inc     load.INC
	// modules is each module asked for, by name; files each file analysed, or being analysed, by path, empty without
	// FollowSource.
	modules map[string]*nodeModule
	files   map[string]*NodeFileAnalysis
	// analysed is every path analysed, in the order analysed.
	analysed []string
}

// NodeFileAnalysis is AnalyzeNode's analysis of one file, with the parse it walked and what the loader found for it.
type NodeFileAnalysis struct {
	*NodeAnalysis
	SPPF   *cst.SPPF
	Loaded *load.Result
}

// NodeRefusal is the error AnalyzeFile gives for a file the chart refuses.
type NodeRefusal = source.Refusal

// nodeModule is one module as the index knows it: its facts as the loader reads them, and its analysis where its
// source, not a .tpm, declares it.
type nodeModule struct {
	facts    *load.Facts
	analysis *NodeFileAnalysis
}

// NewNodeProjectIndex is an index on inc, the invocation's @INC.
func NewNodeProjectIndex(inc load.INC) *NodeProjectIndex {
	return &NodeProjectIndex{inc: inc, Cache: load.NewModuleCache(), modules: map[string]*nodeModule{}, files: map[string]*NodeFileAnalysis{}}
}

// AnalyzeFile loads the file at path through the chart's loader on the index's @INC, parses it under the scope the
// loader gives, and analyses it with AnalyzeNode over this index. With FollowSource a file is analysed once; asked again,
// or while its analysis is under way, it is the analysis made, which a call back into it reads before its subs are
// known. Without it the index does not hold the analysis, and asked again makes another. A file the chart refuses is an
// error; perl's compile errors at its imports are the analysis's Loaded.Errors.
func (idx *NodeProjectIndex) AnalyzeFile(path string) (*NodeFileAnalysis, error) {
	if a, ok := idx.files[path]; ok {
		return a, nil
	}
	// shortcut: a UTF-16 file (one with a BOM) is read as its raw bytes, not decoded, so the loader and the chart
	// refuse it or misread it; decode it here if such a module turns up on a real @INC.
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return idx.AnalyzeSource(path, src)
}

// AnalyzeSource is AnalyzeFile of the file at path whose text is src, as the caller read it.
func (idx *NodeProjectIndex) AnalyzeSource(path string, src []byte) (*NodeFileAnalysis, error) {
	return idx.AnalyzeBlanked(path, src, nil, nil)
}

// AnalyzeBlanked is AnalyzeSource where the caller blanked some of the file's text in src. untrusted are the names that
// text holds (Options.Untrusted), and unread its imports.
func (idx *NodeProjectIndex) AnalyzeBlanked(path string, src []byte, untrusted map[string]bool, unread []load.Unread) (*NodeFileAnalysis, error) {
	if a, ok := idx.files[path]; ok {
		return a, nil
	}
	defer idx.enter()()
	loaded, err := idx.Cache.LoadUntil(src, idx.inc, idx.stop)
	if err != nil {
		return nil, err
	}
	if len(unread) > 0 {
		loaded.Unread = slices.Concat(loaded.Unread, unread)
		slices.SortStableFunc(loaded.Unread, func(a, b load.Unread) int { return cmp.Compare(a.Pos, b.Pos) })
	}
	s, err := source.Parse(path, src, loaded, idx.stop)
	if err != nil {
		return nil, err
	}
	a := &NodeFileAnalysis{NodeAnalysis: &NodeAnalysis{Symbols: NewSymbolTable()}, SPPF: s, Loaded: loaded}
	if err := idx.stop(); err != nil {
		return nil, err
	}
	if idx.FollowSource {
		idx.files[path] = a // only a call followed into the file reads it again
	}
	idx.analysed = append(idx.analysed, path)
	opts := idx.Options
	opts.Loaded, opts.Index, opts.Untrusted = loaded, idx, untrusted
	res, err := AnalyzeNode(s.Root(), src, opts)
	if err == nil {
		err = idx.stopped // while it read a module that a call reaches
	}
	if err != nil {
		delete(idx.files, path)
		return nil, err
	}
	*a.NodeAnalysis = *res
	return a, nil
}

// stop asks Stop.
func (idx *NodeProjectIndex) stop() error {
	if idx.Stop != nil && idx.stopped == nil {
		idx.stopped = idx.Stop()
	}
	return idx.stopped
}

// enter begins a call of AnalyzeSource or Module, which what it gives ends. Where the outermost was stopped the index
// forgets every analysis: one made whole may rest on one that was not.
func (idx *NodeProjectIndex) enter() func() {
	idx.under++
	return func() {
		if idx.under--; idx.under == 0 && idx.stopped != nil {
			clear(idx.files)
			clear(idx.modules)
			idx.stopped = nil
		}
	}
}

// Module is the analysis of the module name, found on the index's @INC, and false where no entry holds it, it has a
// .tpm, which declares it in place of its source, or it cannot be analysed.
func (idx *NodeProjectIndex) Module(name string) (*NodeFileAnalysis, bool) {
	defer idx.enter()()
	m := idx.module(name)
	return m.analysis, m.analysis != nil
}

// module is name's entry, read on first ask: its facts from the loader, and, where no .tpm declares it, the analysis
// of the first file @INC holds for it. Without FollowSource it is what its .tpm says, or nothing.
func (idx *NodeProjectIndex) module(name string) *nodeModule {
	if m, ok := idx.modules[name]; ok {
		return m
	}
	m := &nodeModule{}
	idx.modules[name] = m
	if !idx.FollowSource {
		m.facts, _, _ = idx.Cache.ModuleFacts(name, load.INC{Version: idx.inc.Version}) // of an empty @INC, so its .tpm
		return m
	}
	// ModuleFacts and AnalyzeFile each read the module and everything it uses in a load of their own, and the cache has
	// each parsed once.
	m.facts, _, _ = idx.Cache.FactsUntil(name, idx.inc, idx.stop)
	if m.facts != nil && m.facts.Declared {
		return m
	}
	if path, ok := source.Locate(idx.inc, name); ok {
		m.analysis, _ = idx.AnalyzeFile(path)
	}
	return m
}

// callee is what types a call: the candidates a .tpm declares, or the return type an analysis inferred.
type callee struct {
	sigs  []types.Signature
	proto string
	ret   types.Type
	// possible is whether the Undef in ret is only possible, as subReturns says.
	possible bool
	// undefAt is Symbol's, of a sub of the file.
	undefAt int
	// list is what the sub gives in list context, where sigs is empty.
	list listReturn
	// module is the module the sub comes from, "" for one of the file's own or one nothing finds.
	module string
}

// guard is what module's .tpm says a true return of its sub name proves of the argument, `:guard(...)`.
func (idx *NodeProjectIndex) guard(module, name string) (types.GuardPattern, bool) {
	if idx == nil || module == "" {
		return types.GuardPattern{}, false
	}
	if m := idx.module(module); m.facts != nil {
		kind, ok := guardKinds[m.facts.Guards[name]]
		return types.GuardPattern{Kind: kind}, ok
	}
	return types.GuardPattern{}, false
}

// guardKinds is each kind `:guard(...)` names.
var guardKinds = map[string]types.GuardKind{"object": types.GuardIsa, "ref": types.GuardRef, "bool": types.GuardBool}

// sub is the sub sub, by its qualified name, as module declares it: from its .tpm's signatures where it has one,
// else from its analysis. false where neither types it.
//
// shortcut: load.Facts merges a .tpm's packages' signatures under their bare names, so a .tpm declaring one name in
// two packages types both alike; read tpm's packages directly if one does.
func (idx *NodeProjectIndex) sub(module, sub string) (callee, bool) {
	if idx == nil || module == "" {
		return callee{}, false
	}
	m := idx.module(module)
	if m.facts != nil && m.facts.Declared {
		sigs := m.facts.Signatures[sub[strings.LastIndex(sub, "::")+2:]]
		return callee{sigs: sigs}, len(sigs) > 0
	}
	if m.analysis == nil {
		return callee{}, false
	}
	sym, ok := m.analysis.Symbols.Lookup(sub)
	if !ok || sym.Kind != SymSubroutine || sym.ReturnType == types.Unknown {
		return callee{}, false
	}
	return callee{ret: sym.ReturnType, possible: true, list: sym.list.possible()}, true // which of its returns a call takes, its arguments say
}
