// ABOUTME: Module declaration files: what a module defines, stated where its source cannot show it.
// ABOUTME: Embedded, and read in place of the module's own source.

// Package declarations holds one .tpm file per declared module,
// `Moose::Role` at `Moose/Role.tpm`. TypeScript's `@types/Foo` is the
// model: an interface ASSERTED over code psc never reads, for a module
// whose own `import` builds what it defines -- Moose::Exporter, a
// monkey_patch loop -- so that no reading of its source can recover it.
//
// A declaration is written in module syntax: `sub NAME :prototype(PROTO);`
// for each sub and its prototype. What a `use` imports is marked on each
// name with `:export` or `:export_ok`, never in an export list, and a typed
// `our` states a variable's type.
package declarations

import (
	"embed"
	"errors"
	"io/fs"
	"path"
	"strings"
)

// The second pattern takes each directory here whole, however deep.
//
//go:embed *.tpm */*
var embedded embed.FS

// files is where declaration files are read from: the embedded ones, or a
// test's own.
var files fs.FS = embedded

// OverlayDeclarations reads declaration files from dir, a tree holding a
// `declarations` directory, before the ones read now, until the restore
// it returns is called. A test in another package states its fixture
// modules this way; nothing else calls it, as a user's own declarations
// are RFC 0001's open question 6.
func OverlayDeclarations(dir fs.FS) (restore func()) {
	saved := files
	files = layeredFS{top: dir, base: saved}
	return func() { files = saved }
}

// layeredFS reads a file from top's `declarations` directory and falls back
// to base where top has none: the fixture's declarations sit beside the
// shipped ones, so CORE.tpm -- which parsing reads for every builtin call --
// is still there when a test swaps the fixture in first. Any other error
// stands, so a top can hide a shipped file.
type layeredFS struct{ top, base fs.FS }

func (l layeredFS) Open(name string) (fs.File, error) {
	if f, err := l.top.Open(path.Join("declarations", name)); !errors.Is(err, fs.ErrNotExist) {
		return f, err
	}
	return l.base.Open(name)
}

// DeclarationFile returns the declaration file for module, if there is one.
func DeclarationFile(module string) ([]byte, bool) {
	// Rooted and cleaned, as fs.FS takes neither a doubled slash nor a leading one.
	src, err := fs.ReadFile(files, path.Join("/", strings.ReplaceAll(module, "::", "/")+".tpm")[1:])
	return src, err == nil
}
