// ABOUTME: Exporter, XSLoader and DynaLoader are read by most core modules, so each must keep
// ABOUTME: every privlib file that uses it resolving identically with its .tpm in place or masked out.
package load

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/declarations"
	"tamarou.com/pvm/internal/perltest"
)

// blockingFS is an overlay of no file that hides blocked, one of the shipped
// files -- the loader's state before an infrastructure module's .tpm
// existed, so a file naming that module falls back to reading its real
// source instead.
type blockingFS struct{ blocked string }

func (b blockingFS) Open(name string) (fs.File, error) {
	if name == b.blocked {
		return nil, fs.ErrPermission
	}
	return nil, fs.ErrNotExist
}

// privlibFilesNaming returns every .pm and .pl file under privlib whose
// source names module as a whole word, sorted: the candidates a `use`,
// `require`, `@ISA`, `use base` or `use parent` of module could appear in.
func privlibFilesNaming(t *testing.T, privlib, module string) []string {
	t.Helper()
	pattern := regexp.MustCompile(`\b` + regexp.QuoteMeta(module) + `\b`)
	var files []string
	err := filepath.WalkDir(privlib, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		ext := filepath.Ext(p)
		if ext != ".pm" && ext != ".pl" {
			return nil
		}
		content, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if pattern.Match(content) {
			files = append(files, p)
		}
		return nil
	})
	require.NoError(t, err)
	sort.Strings(files)
	return files
}

// importsDiffer reports whether after changed what before already knew:
// its prototype, prototype knowledge or scope, or a
// signature before already carried. A name gaining a signature it had
// none of before -- declaring the infrastructure module's own sub adds
// exactly this -- is the point of the .tpm, not a regression, so that
// alone is not a difference.
func importsDiffer(before, after Decl) bool {
	if before.Prototype != after.Prototype || before.PrototypeKnown != after.PrototypeKnown || before.Lexical != after.Lexical {
		return true
	}
	return len(before.Signatures) > 0 && !reflect.DeepEqual(before.Signatures, after.Signatures)
}

// readOnlyWithTPM are the subs the loader sees a privlib file get only with the .tpm in place, each of which perl 5.42.0
// does install: import by `use Exporter 'import'`, and Storable's logcarp, a glob assigned in the BEGIN block that
// reads Exporter and XSLoader.
var readOnlyWithTPM = map[string]bool{"import": true, "logcarp": true}

// keepsResolution loads every privlib file naming module twice: once
// with its .tpm masked out of declarations and once with it in place, sharing module reads within each
// pass through a cache. compared is how many files perl's libraries load cleanly both
// ways; diffs names each whose resolved imports -- names, prototypes,
// prototype knowledge and any signature already known -- differ between
// the two; a name's signature going from unknown to known is not a
// difference (see importsDiffer).
func keepsResolution(t *testing.T, module, tpmPath string) (compared int, diffs []string) {
	t.Helper()
	p := perltest.Perl542(t)
	inc := INC{Default: []string{p.Archlib, p.Privlib}, Known: true, Version: "5.042000", Cwd: t.TempDir()}
	files := privlibFilesNaming(t, p.Privlib, module)
	imports := func() []map[string]Decl {
		cache := NewModuleCache()
		out := make([]map[string]Decl, len(files))
		for i, f := range files {
			src, err := os.ReadFile(f)
			require.NoError(t, err)
			res := cache.LoadINC(src, inc)
			if res.Error != nil {
				continue
			}
			out[i] = map[string]Decl{}
			for _, d := range res.Decls {
				out[i][d.Name] = d
			}
		}
		return out
	}
	restore := declarations.OverlayDeclarations(blockingFS{blocked: path.Join("declarations", tpmPath)})
	before := imports()
	restore()
	for i, after := range imports() {
		if before[i] == nil || after == nil {
			continue
		}
		compared++
		name := relTo(p.Privlib, files[i])
		for sub := range after {
			if _, ok := before[i][sub]; !ok && !readOnlyWithTPM[sub] {
				diffs = append(diffs, fmt.Sprintf("%s: %s is imported only with %s's .tpm in place", name, sub, module))
			}
		}
		for sub, b := range before[i] {
			if a, ok := after[sub]; !ok || importsDiffer(b, a) {
				diffs = append(diffs, fmt.Sprintf("%s: %s differs with %s's .tpm in place: before %#v, after %#v", name, sub, module, b, a))
			}
		}
	}
	sort.Strings(diffs)
	return compared, diffs
}

// relTo is file relative to root, or file itself if that fails.
func relTo(root, file string) string {
	rel, err := filepath.Rel(root, file)
	if err != nil {
		return file
	}
	return rel
}

// namesIn reports whether a privlib file's source matches pattern, for the
// not-vacuous checks: the comparison must exercise each form a module
// reaches an infrastructure module by, not only the commonest one.
func namesIn(t *testing.T, file string, pattern *regexp.Regexp) bool {
	t.Helper()
	content, err := os.ReadFile(file)
	require.NoError(t, err)
	return pattern.Match(content)
}

var (
	useBaseExporter   = regexp.MustCompile(`use\s+base\b[^;]*Exporter`)
	useParentExporter = regexp.MustCompile(`use\s+parent\b[^;]*Exporter`)
	isaExporter       = regexp.MustCompile(`@ISA\s*=[^;]*\bExporter\b`)
	requireExporter   = regexp.MustCompile(`require\s+Exporter\b`)

	isaDynaLoader     = regexp.MustCompile(`@ISA\s*=[^;]*\bDynaLoader\b`)
	requireDynaLoader = regexp.MustCompile(`require\s+DynaLoader\b`)
)

// TestExporterKeepsResolution: every privlib module using Exporter resolves
// as it did without the declaration.
func TestExporterKeepsResolution(t *testing.T) {
	_, diffs := keepsResolution(t, "Exporter", "Exporter.tpm")
	for _, d := range diffs {
		t.Error(d)
	}
}

// TestExporterKeepsResolutionIsNotVacuous: the comparison is not vacuous,
// and it exercises every form a module reaches Exporter by -- use base,
// use parent, @ISA and require alike -- not only the commonest.
func TestExporterKeepsResolutionIsNotVacuous(t *testing.T) {
	p := perltest.Perl542(t)
	files := privlibFilesNaming(t, p.Privlib, "Exporter")
	compared, _ := keepsResolution(t, "Exporter", "Exporter.tpm")
	require.Greater(t, compared, 0, "compared no file where privlib is present")

	var sawBase, sawParent, sawISA, sawRequire bool
	for _, f := range files {
		sawBase = sawBase || namesIn(t, f, useBaseExporter)
		sawParent = sawParent || namesIn(t, f, useParentExporter)
		sawISA = sawISA || namesIn(t, f, isaExporter)
		sawRequire = sawRequire || namesIn(t, f, requireExporter)
	}
	assert.True(t, sawBase, "no privlib file reaches Exporter by use base")
	assert.True(t, sawParent, "no privlib file reaches Exporter by use parent")
	assert.True(t, sawISA, "no privlib file reaches Exporter by @ISA")
	assert.True(t, sawRequire, "no privlib file reaches Exporter by require")
}

// TestXSLoaderKeepsResolution: every privlib module using XSLoader
// resolves as it did without the declaration.
func TestXSLoaderKeepsResolution(t *testing.T) {
	_, diffs := keepsResolution(t, "XSLoader", "XSLoader.tpm")
	for _, d := range diffs {
		t.Error(d)
	}
}

// TestXSLoaderKeepsResolutionIsNotVacuous: the comparison is not vacuous.
func TestXSLoaderKeepsResolutionIsNotVacuous(t *testing.T) {
	compared, _ := keepsResolution(t, "XSLoader", "XSLoader.tpm")
	require.Greater(t, compared, 0, "compared no file where privlib is present")
}

// TestDynaLoaderKeepsResolution: every privlib module using DynaLoader
// resolves as it did without the declaration.
func TestDynaLoaderKeepsResolution(t *testing.T) {
	_, diffs := keepsResolution(t, "DynaLoader", "DynaLoader.tpm")
	for _, d := range diffs {
		t.Error(d)
	}
}

// TestDynaLoaderKeepsResolutionIsNotVacuous: the comparison is not
// vacuous, and it exercises both forms a module reaches DynaLoader by --
// @ISA and require alike.
func TestDynaLoaderKeepsResolutionIsNotVacuous(t *testing.T) {
	p := perltest.Perl542(t)
	files := privlibFilesNaming(t, p.Privlib, "DynaLoader")
	compared, _ := keepsResolution(t, "DynaLoader", "DynaLoader.tpm")
	require.Greater(t, compared, 0, "compared no file where privlib is present")

	var sawISA, sawRequire bool
	for _, f := range files {
		sawISA = sawISA || namesIn(t, f, isaDynaLoader)
		sawRequire = sawRequire || namesIn(t, f, requireDynaLoader)
	}
	assert.True(t, sawISA, "no privlib file reaches DynaLoader by @ISA")
	assert.True(t, sawRequire, "no privlib file reaches DynaLoader by require")
}
