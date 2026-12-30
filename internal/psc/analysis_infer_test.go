// ABOUTME: Tests that look at what internal/infer keeps of an analysis, which a build with the tag flow does not have.
// ABOUTME: They go with internal/infer; every other test of psc runs with either analysis.

//go:build !flow

package psc

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/types"
)

// TestFlowBuildCompiles: the build with the tag flow, which nothing else makes, compiles with its tests.
func TestFlowBuildCompiles(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "vet", "-tags", "flow", ".", "../../cmd/psc").CombinedOutput()
	require.NoError(t, err, string(out))
}

// TestModuleSourceIsNotAnalysed: a call into a module that has no declarations does not have its source analysed.
func TestModuleSourceIsNotAnalysed(t *testing.T) {
	lib := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(lib, "Mod.pm"), []byte("package Mod;\nsub none { undef }\n1;\n"), 0o644))
	k := &chartChecker{inc: load.INC{Default: []string{lib}, Known: true}, indexes: map[string]*analyzer{}, cache: load.NewModuleCache()}
	_, err := k.check("a.pl", []byte("use Mod;\nprint Mod::none() + 1;\n"))
	require.NoError(t, err)
	require.NotEmpty(t, k.indexes)
	for _, idx := range k.indexes {
		_, ok := idx.Module("Mod")
		assert.False(t, ok)
	}
}

// TestCursorInUnsettledNodeReportsJoin: `new Foo (1), 2` is Foo->new(1) or new(Foo(1), 2), and nothing read says which.
// The hover is infer's join of the two, which is no type where they differ, and not the first reading's. Where the
// readings agree, it is the type they give.
func TestCursorInUnsettledNodeReportsJoin(t *testing.T) {
	k := openKept(t, "my $x = new Foo (1), 2;\nmy $y = new Bar (1);\n")
	a := k.h.server.snapshot(keptURI).analysis
	unsettled := 0
	for id, kept := range a.Kept {
		if _, ok := a.Settled[id]; !ok && len(kept) == 2 && a.Readings[id][0] == types.BlessedRef {
			unsettled++
			assert.Equal(t, types.Unknown, a.Types[id])
		}
	}
	require.Equal(t, 1, unsettled, "one node keeps two readings that differ")
	assert.Empty(t, k.hover("new Foo"))
	assert.Equal(t, "BlessedRef", k.hover("new Bar"))
}
