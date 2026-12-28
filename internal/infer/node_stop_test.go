// ABOUTME: Tests that an analysis stopped partway gives the error it was stopped by and leaves its index and cache whole.
// ABOUTME: Each is stopped at points spread over all of it, the modules its calls reach among them, then made again.

package infer_test

import (
	"errors"
	"reflect"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// TestStoppedAnalysisLeavesNothing: an index stopped anywhere gives, asked again, what one never stopped gives.
func TestStoppedAnalysisLeavesNothing(t *testing.T) {
	inc := load.INC{Include: []string{writeFiles(t, t.TempDir(), map[string]string{
		"Mod.pm":   "package Mod;\nuse Exporter 'import';\nuse Other;\nour @EXPORT = 'f';\nsub f { Other::g(1) }\nsub h { 'a' }\n1;\n",
		"Other.pm": "package Other;\nuse Mod;\nsub g { [] }\nsub k { Mod::h() }\n1;\n",
	})}}
	stopped := errors.New("stopped")
	for _, c := range []struct{ name, src string }{
		{"calls into modules", "use Mod;\nuse Other;\nmy $x = f(1);\nmy $y = Other::k();\nprint $x + 1, $y + 1;\n"},
		{"a word an import not read may have brought", "use Gone;\nmy $x = 'a' + 1;\nfoo 'a';\n"},
		{"a refusal", "use Mod;\nmy $x = f(1);\nmy $y = = 2;\n"},
	} {
		analyse := func(idx *infer.NodeProjectIndex) (a *infer.NodeFileAnalysis, shape, report string, err error) {
			if a, err = idx.AnalyzeSource("main.pl", []byte(c.src)); err != nil {
				return nil, "", "", err
			}
			return a, sppfShape(a.SPPF), goldenReport(a.Diagnostics, a.Symbols), nil
		}
		index := func(cache *load.ModuleCache) *infer.NodeProjectIndex {
			idx := infer.NewNodeProjectIndex(inc)
			idx.Cache, idx.FollowSource = cache, true
			return idx
		}
		asked, at := 0, 0
		stop := func() error {
			if asked++; asked == at { // once: what is asked for after it must not go on as if it had not been
				return stopped
			}
			return nil
		}
		idx := index(load.NewModuleCache())
		idx.Stop = stop
		want, wantShape, wantReport, wantErr := analyse(idx)
		all := asked
		if all < 10 {
			t.Fatalf("%s: asked %d times, want more to stop at", c.name, all)
		}
		kept := load.NewModuleCache()
		for at = 1; at <= all; at += max(1, all/60) {
			for _, cache := range []*load.ModuleCache{load.NewModuleCache(), kept} {
				idx := index(cache)
				asked, idx.Stop = 0, stop
				a, _, _, err := analyse(idx)
				if asked >= at && (a != nil || !errors.Is(err, stopped)) {
					t.Fatalf("%s: stopped at %d of %d: %v, %v", c.name, at, all, a, err)
				}
				idx.Stop = nil
				got, shape, report, err := analyse(idx)
				if !reflect.DeepEqual(err, wantErr) || shape != wantShape || report != wantReport {
					t.Fatalf("%s: after a stop at %d of %d: %v\n%s\nwant %v\n%s", c.name, at, all, err, report, wantErr, wantReport)
				}
				if got != nil && !reflect.DeepEqual(got.Loaded.Unread, want.Loaded.Unread) {
					t.Fatalf("%s: after a stop at %d of %d: unread %v, want %v", c.name, at, all, got.Loaded.Unread, want.Loaded.Unread)
				}
				for _, m := range []string{"Mod", "Other"} {
					if _, ok := idx.Module(m); !ok {
						t.Fatalf("%s: after a stop at %d of %d: %s is not analysed", c.name, at, all, m)
					}
				}
			}
		}
	}
}
