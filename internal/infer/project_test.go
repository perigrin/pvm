// ABOUTME: Tests for the cross-file analysis index (ProjectIndex).
// ABOUTME: Covers ResolveModule, AnalyzeFile, LookupSymbol, and Prefetch.

package infer_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/parse"
	"tamarou.com/pvm/internal/types"
)

func TestResolveModule(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "lib", "Foo"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "lib", "Foo", "Bar.pm"), []byte("package Foo::Bar;\n"), 0644))
	idx := infer.NewProjectIndex(dir, filepath.Join(dir, "lib"))
	path, err := idx.ResolveModule("Foo::Bar")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "lib", "Foo", "Bar.pm"), path)
}

func TestResolveModuleNotFound(t *testing.T) {
	dir := t.TempDir()
	idx := infer.NewProjectIndex(dir)
	_, err := idx.ResolveModule("Nonexistent::Module")
	assert.Error(t, err)
}

func TestResolveModuleTopLevel(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "lib"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "lib", "Foo.pm"), []byte("package Foo;\n"), 0644))
	idx := infer.NewProjectIndex(dir, filepath.Join(dir, "lib"))
	path, err := idx.ResolveModule("Foo")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "lib", "Foo.pm"), path)
}

func TestAnalyzeFile(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "lib", "Foo"), 0755))
	require.NoError(t, os.WriteFile(
		filepath.Join(dir, "lib", "Foo", "Bar.pm"),
		[]byte("package Foo::Bar;\nsub baz { return 42; }\n"),
		0644,
	))
	idx := infer.NewProjectIndex(dir, filepath.Join(dir, "lib"))
	result, err := idx.AnalyzeFile(filepath.Join(dir, "lib", "Foo", "Bar.pm"))
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.Symbols)
	sym, ok := result.Symbols.Lookup("baz")
	assert.True(t, ok, "baz should be in symbol table")
	assert.Equal(t, types.Int, sym.ReturnType, "baz returns Int")
	assert.Equal(t, "Foo::Bar", result.Package, "the package statement names the file's package")
}

func TestAnalyzeFileCached(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "lib"), 0755))
	path := filepath.Join(dir, "lib", "Simple.pm")
	require.NoError(t, os.WriteFile(path, []byte("package Simple;\n"), 0644))
	idx := infer.NewProjectIndex(dir, filepath.Join(dir, "lib"))
	r1, err1 := idx.AnalyzeFile(path)
	require.NoError(t, err1)
	r2, err2 := idx.AnalyzeFile(path)
	require.NoError(t, err2)
	assert.True(t, r1 == r2, "second call should return cached pointer")
}

func TestLookupSymbol(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "lib", "Foo"), 0755))
	require.NoError(t, os.WriteFile(
		filepath.Join(dir, "lib", "Foo", "Bar.pm"),
		[]byte("package Foo::Bar;\nsub baz { return 42; }\n"),
		0644,
	))
	idx := infer.NewProjectIndex(dir, filepath.Join(dir, "lib"))
	sym, ok := idx.LookupSymbol("Foo::Bar", "baz")
	assert.True(t, ok, "should find baz")
	assert.Equal(t, types.Int, sym.ReturnType)
}

func TestLookupSymbolMissing(t *testing.T) {
	dir := t.TempDir()
	idx := infer.NewProjectIndex(dir)
	_, ok := idx.LookupSymbol("Nonexistent", "foo")
	assert.False(t, ok)
}

func TestPrefetch(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "lib", "A"), 0755))
	require.NoError(t, os.WriteFile(
		filepath.Join(dir, "lib", "A", "B.pm"),
		[]byte("package A::B;\nsub x { return 1; }\n"),
		0644,
	))
	idx := infer.NewProjectIndex(dir, filepath.Join(dir, "lib"))
	idx.Prefetch()
	sym, ok := idx.LookupSymbol("A::B", "x")
	assert.True(t, ok)
	assert.Equal(t, types.Int, sym.ReturnType)
}

// TestProjectIndexParsesLikeCheck: the index parses a module as psc check
// does, against @INC, so a parenless call to a
// sub imported from @INC is the call perl compiles, and the mismatch in its
// block is the one check reports. perl 5.42 -w, given that @INC, warns
// "length() used on @ARGV" at Foo.pm line 3.
func TestProjectIndexParsesLikeCheck(t *testing.T) {
	dir, inc := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "lib"), 0755))
	path := filepath.Join(dir, "lib", "Foo.pm")
	require.NoError(t, os.WriteFile(path,
		[]byte("package Foo;\nuse My::Block;\nsub f { block 'inner' => sub { my $y = length(@ARGV); }; }\n1;\n"), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(inc, "My"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(inc, "My", "Block.pm"),
		[]byte("package My::Block;\nuse Exporter 'import';\nour @EXPORT = qw(block);\nsub block($&) { 1 }\n1;\n"), 0644))

	root, err := parse.NewSession().ParseFileFrom(path, inc)
	require.NoError(t, err)
	want := infer.AnalyzeParsed(root, nil, infer.Options{}).Diagnostics
	require.NotEmpty(t, want, "control: check reports the mismatch inside block's body")

	got, err := infer.NewProjectIndex(dir, inc).AnalyzeFile(path)
	require.NoError(t, err)
	assert.Equal(t, want, got.Diagnostics)
}

// TestNewProjectIndexNoImplicitLib: the index searches the invocation's
// @INC and nothing else. perl 5.42.0, run from a project's root, does not
// search its lib unless -Ilib names it, so neither does an index rooted
// there; given the lib, it finds the module.
func TestNewProjectIndexNoImplicitLib(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "lib")
	require.NoError(t, os.MkdirAll(filepath.Join(lib, "Foo"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(lib, "Foo", "Bar.pm"), []byte("package Foo::Bar;\nsub baz { return 42; }\n"), 0644))

	idx := infer.NewProjectIndex(dir)
	_, err := idx.ResolveModule("Foo::Bar")
	assert.Error(t, err, "the project's lib is not searched unless @INC names it")
	_, ok := idx.LookupSymbol("Foo::Bar", "baz")
	assert.False(t, ok)
	idx.Prefetch()
	_, ok = idx.LookupSymbol("Foo::Bar", "baz")
	assert.False(t, ok, "nor walked by Prefetch")

	// The control: the lib, named as the invocation's @INC, is searched.
	path, err := infer.NewProjectIndex(dir, lib).ResolveModule("Foo::Bar")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(lib, "Foo", "Bar.pm"), path)
}
