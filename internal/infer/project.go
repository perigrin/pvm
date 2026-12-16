// ABOUTME: Cross-file analysis index for the PSC type inference engine.
// ABOUTME: Manages module resolution, per-file analysis caching, and cross-file symbol lookup.

package infer

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"tamarou.com/pvm/internal/lower"
	"tamarou.com/pvm/internal/parse"
	"tamarou.com/pvm/internal/types"
)

// ProjectIndex manages cross-file analysis for a Perl project. It resolves
// module names to file paths through the invocation's @INC, caches
// per-file analysis results, and exposes cross-file symbol lookup.
type ProjectIndex struct {
	inc   []string
	cache map[string]*FileAnalysis
	mu    sync.RWMutex
}

// FileAnalysis holds the results of analysing a single Perl file: its
// lowered tree and position map, each node's type keyed by node id, the
// diagnostics, the symbol table, and the package the file declares.
type FileAnalysis struct {
	File        *lower.File
	Positions   *lower.Positions
	Annotations map[lower.ID]types.Type
	Diagnostics []Diagnostic
	Symbols     *SymbolTable
	Package     string

	// Walked is, for an analysis Reanalyze made, the top-level subs it
	// walked, in walk order; it replayed every other. Nil for a full one.
	Walked []string

	// traces is what walking each top-level sub did, by anchor, for
	// Reanalyze to replay; assigned is AssignedNames of File.
	traces   map[string]*subTrace
	assigned map[string]bool
}

// NewProjectIndex creates a ProjectIndex that searches inc, the
// invocation's @INC, and nothing else: a project's lib is searched only
// when inc names it, as perl 5.42.0 searches it only under -Ilib. Each
// file it analyses is parsed as psc check parses it, against inc.
func NewProjectIndex(inc ...string) *ProjectIndex {
	return &ProjectIndex{
		inc:   inc,
		cache: make(map[string]*FileAnalysis),
	}
}

// ResolveModule converts a Perl module name (e.g. "Foo::Bar") to a file
// path by searching each @INC entry in order for a matching .pm file, as
// perl's require does. Returns an error if no entry holds one.
func (idx *ProjectIndex) ResolveModule(name string) (string, error) {
	rel := strings.ReplaceAll(name, "::", string(filepath.Separator)) + ".pm"
	for _, dir := range idx.inc {
		candidate := filepath.Join(dir, rel)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("module %q not found in %v", name, idx.inc)
}

// AnalyzeFile parses and analyses the .pm file at path, caches the result,
// and returns it. Subsequent calls with the same path return the cached
// *FileAnalysis without re-parsing.
func (idx *ProjectIndex) AnalyzeFile(path string) (*FileAnalysis, error) {
	// Fast path: check the cache under a read lock.
	idx.mu.RLock()
	if cached, ok := idx.cache[path]; ok {
		idx.mu.RUnlock()
		return cached, nil
	}
	idx.mu.RUnlock()

	// Parse the file, resolving its use statements against its directory
	// and then inc. A Session would share module facts across files, but
	// is not for concurrent use, and AnalyzeFile parses outside the lock.
	root, err := parse.ParseFileFrom(path, idx.inc...)
	if err != nil {
		return nil, fmt.Errorf("AnalyzeFile: read %q: %w", path, err)
	}

	result := AnalyzeParsed(root, nil, Options{})

	// Store in cache under a write lock.
	idx.mu.Lock()
	idx.cache[path] = result
	idx.mu.Unlock()

	return result, nil
}

// LookupSymbol resolves the module for pkg, analyses the corresponding file,
// and searches its symbol table for name. Returns the Symbol and true if
// found, or the zero Symbol and false otherwise.
func (idx *ProjectIndex) LookupSymbol(pkg, name string) (Symbol, bool) {
	path, err := idx.ResolveModule(pkg)
	if err != nil {
		return Symbol{}, false
	}

	result, err := idx.AnalyzeFile(path)
	if err != nil {
		return Symbol{}, false
	}

	return result.Symbols.Lookup(name)
}

// Prefetch walks every @INC entry recursively, analyses all .pm files it
// finds, and populates the cache. This allows later LookupSymbol calls to
// return cached results without any I/O.
//
// shortcut: given a whole invocation @INC, this parses perl's entire core
// and site library; no production caller prefetches today. Bound it to
// the project's own entries if one does.
func (idx *ProjectIndex) Prefetch() {
	for _, root := range idx.inc {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if strings.HasSuffix(path, ".pm") {
				// Errors are intentionally swallowed; Prefetch is best-effort.
				_, _ = idx.AnalyzeFile(path)
			}
			return nil
		})
	}
}
