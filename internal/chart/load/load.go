// ABOUTME: The chart's loader: a file's use statements resolved to the declarations they import, each at its position.
// ABOUTME: Modules come from an embedded .tpm or their source parsed by the chart; what is not read is unread, never guessed.

// Package load resolves a file's `use` statements to what they import (M1a §5.4): from a module's embedded `.tpm`
// where one exists, otherwise from its source parsed by the chart, as RD's moduleFacts reads it. The forest never
// loads a module (§5.5); its caller puts the result in scope. A module is read at most once per Load, and nothing
// outlives the call.
package load

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/parse"
	"tamarou.com/pvm/internal/types"
)

// Decl is one name a `use` declares in its caller: its prototype in parentheses ("" for none) where PrototypeKnown,
// the typed signatures a `.tpm` gives it, the byte where the statement bringing it in ends and the package in force
// there. Lexical marks a `use builtin` import, in scope whatever package follows.
type Decl struct {
	Name           string
	Prototype      string
	PrototypeKnown bool
	Signatures     []types.Signature
	Lexical        bool
	Module         string
	Pos            int
	Package        string
}

// Unread is an import whose exports were not read, so a word after Pos cannot be known: the module, the name where
// one name's prototype alone is unknown ("" for the whole import), the position and package, and why.
type Unread struct {
	Module, Name string
	Pos          int
	Package      string
	Reason       string
}

// Operator is an infix operator a `.tpm` brings into scope at Pos, with its level in the chart's order, placed among
// CORE.tpm's and those already in scope by tpm.LibraryLevels.
type Operator struct {
	tpm.Operator
	Module  string
	Pos     int
	Package string
	Level   grammar.LibraryLevel
}

// Refusal is a module the loader refused while loading, and why (M1a §3).
type Refusal struct{ Module, Reason string }

// Result is what one Load found: the file's declarations, operators and unread imports in statement order, every
// module read (in the order first read), every module refused and every BEGIN block of the file skipped.
type Result struct {
	Decls     []Decl
	Operators []Operator
	Unread    []Unread
	Loaded    []string
	Refused   []Refusal
	Skipped   []Skipped
}

// Load builds src's forest and resolves its `use` statements and BEGIN blocks, read from it, searching dirs in order
// for a module's source after the embedded `.tpm` files: Build(src).Load(dirs...).
func Load(src []byte, dirs ...string) *Result {
	return Build(src).Load(dirs...)
}

// ModuleFacts are what the loader reads of one module, by name, searching dirs: from its `.tpm` or its source. ok is
// false when the module was not read, and reason says why. A `.pl` name is a file found as a `require` finds it.
func ModuleFacts(module string, dirs ...string) (f *Facts, reason string, ok bool) {
	s := newSession(dirs, parse.DeclarationFile)
	e := s.module(module)
	return e.facts, e.reason, e.facts != nil
}

// session is one Load: the modules read so far and those still being read.
type session struct {
	dirs   []string
	decl   func(module string) ([]byte, bool)
	tab    *grammar.Tables
	tabErr error
	core   []tpm.Operator
	coreOK bool
	read   map[string]*entry
	res    *Result
}

// entry is one module: its facts once read (nil if not), why not, and, while it compiles, the file and the first
// token of the `use` statement or BEGIN block in it now being resolved.
type entry struct {
	facts     *Facts
	reason    string
	compiling *file
	at        int
	// scope is what the module's own use statements and BEGIN blocks brought in, under which the chart parsed it.
	scope *fileScope
	// defined is what the files its BEGIN blocks require defined, which are the module's own.
	defined []Decl
	// beginUnread is whether one of its BEGIN blocks was skipped or left what it required unread.
	beginUnread bool
}

func newSession(dirs []string, decl func(string) ([]byte, bool)) *session {
	return &session{dirs: dirs, decl: decl, read: map[string]*entry{}, res: &Result{}}
}

// load is Load's work in this session: src built and loaded as the top-level file.
func (s *session) load(src []byte) *Result {
	tab, err := s.tables()
	if err != nil {
		return s.res
	}
	return s.loadFile(build(tab, src, false))
}

// tables are perly's tables as embedded at build, loaded once per process by recognize.Embedded.
func (s *session) tables() (*grammar.Tables, error) {
	if s.tab == nil && s.tabErr == nil {
		s.tab, s.tabErr = recognize.Embedded()
	}
	return s.tab, s.tabErr
}

// coreOperators are CORE.tpm's operators, relations and shape levels, as tpm.LibraryLevels places a library's among.
func (s *session) coreOperators() ([]tpm.Operator, error) {
	if !s.coreOK {
		src, ok := s.decl("CORE")
		if !ok {
			return nil, fmt.Errorf("CORE.tpm is not embedded")
		}
		f, err := tpm.ReadFacts(src)
		if err != nil {
			return nil, err
		}
		c := f.Packages["CORE"]
		if c == nil {
			return nil, fmt.Errorf("CORE.tpm declares no package CORE")
		}
		s.core, s.coreOK = slices.Concat(c.Operators, c.Relations, tpm.ShapeLevels(c)), true
	}
	return s.core, nil
}

// module is the module's entry, read on first ask: its `.tpm` first, then its source in each directory in order.
func (s *session) module(name string) *entry {
	if e, ok := s.read[name]; ok {
		return e
	}
	e := &entry{}
	s.read[name] = e
	if src, ok := s.decl(name); ok && !isRequiredPath(name) {
		s.res.Loaded = append(s.res.Loaded, name)
		f, err := tpm.ReadFacts(src)
		if err != nil {
			e.reason = fmt.Sprintf("the chart refuses %s.tpm: %v", name, err)
			s.res.Refused = append(s.res.Refused, Refusal{name, e.reason})
			return e
		}
		e.facts = declarationFacts(f)
	} else {
		src, reason := s.find(name)
		if src == nil {
			e.reason = reason
			if reason != notFound {
				s.res.Refused = append(s.res.Refused, Refusal{name, reason})
			}
			return e
		}
		s.res.Loaded = append(s.res.Loaded, name)
		f := scan(src)
		e.compiling = f
		facts, reason := s.readSource(name, f)
		e.compiling = nil
		if facts == nil {
			e.reason = reason
			s.res.Refused = append(s.res.Refused, Refusal{name, reason})
			return e
		}
		e.facts = facts
	}
	if !isRequiredPath(name) {
		if xs, _ := s.find(name + ".xs"); xs != nil {
			e.facts.addXS(name, parse.XSSubs(xs))
		}
	}
	return e
}

// notFound is the reason a module none of the directories holds is not read.
const notFound = "not found"

// find is name's source as parse.DirLoader finds it, each directory in order: a module `My::Mod` as `My/Mod.pm` and
// then `My-Mod/Mod.pm` (`My::Mod.xs` as `.xs`), a required `.pl` file joined as written and never outside the
// directory. A candidate parse.ReadSource refuses, over its 16 MB cap or not a regular file, is passed over as RD
// passes it over, and its error is the reason when no later candidate is found.
func (s *session) find(name string) ([]byte, string) {
	rels := []string{name}
	if isRequiredPath(name) {
		if !filepath.IsLocal(name) {
			return nil, notFound
		}
	} else {
		ext := ".pm"
		if module, ok := strings.CutSuffix(name, ".xs"); ok {
			name, ext = module, ".xs"
		}
		parts := strings.Split(name, "::")
		rels = []string{filepath.Join(parts...) + ext, filepath.Join(strings.Join(parts, "-"), parts[len(parts)-1]+ext)}
	}
	reason := notFound
	for _, dir := range s.dirs {
		for _, rel := range rels {
			path := filepath.Join(dir, rel)
			if _, err := os.Stat(path); err != nil {
				continue
			}
			src, err := parse.ReadSource(path)
			if err != nil {
				if reason == notFound {
					reason = err.Error()
				}
				continue
			}
			return src, ""
		}
	}
	return nil, reason
}

// isRequiredPath is whether a name is a required `.pl` file rather than a module, parse's rule.
func isRequiredPath(name string) bool { return strings.HasSuffix(name, ".pl") }
