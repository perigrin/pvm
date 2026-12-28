// ABOUTME: Tests that a load stopped partway gives the error it was stopped by and leaves its ModuleCache whole.
// ABOUTME: Each load is stopped at points spread over all of it, then made again and compared with a fresh one.
package load

import (
	"errors"
	"fmt"
	"testing"
)

var errStopped = errors.New("stopped")

// stopAt is a stop that says so the n-th time it is asked, and after; asked is how often it was.
func stopAt(n int) (stop func() error, asked *int) {
	asked = new(int)
	return func() error {
		if *asked++; *asked >= n {
			return errStopped
		}
		return nil
	}, asked
}

// TestStoppedLoadLeavesNothing: through one cache, a load stopped anywhere, at most asked once more than it had been,
// changes nothing of what the next one gives, nor does one stopped in the modules a load has already read.
func TestStoppedLoadLeavesNothing(t *testing.T) {
	const points = 12
	for _, c := range cacheCases {
		t.Run(c.name, func(t *testing.T) {
			dir, cache := t.TempDir(), NewModuleCache()
			inc := known(dir, perlLib)
			inc.Cwd, inc.Version = dir, "5.042000"
			for i, files := range c.steps {
				inc = applyStep(t, dir, files, inc)
				src, want := []byte(c.src), LoadINC([]byte(c.src), inc)
				stop, all := stopAt(1 << 30)
				if _, err := NewModuleCache().LoadUntil(src, inc, stop); err != nil || *all == 0 {
					t.Fatalf("load %d: asked %d times, %v", i+1, *all, err)
				}
				for k := range points {
					n := 1 + k*(*all-1)/(points-1)
					fresh := NewModuleCache()
					stop, asked := stopAt(n)
					if r, err := fresh.LoadUntil(src, inc, stop); !errors.Is(err, errStopped) || r != nil || *asked != n {
						t.Fatalf("load %d stopped at %d of %d: %v, asked %d times", i+1, n, *all, err, *asked)
					}
					sameResult(t, fmt.Sprintf("load %d after a stop at %d of %d", i+1, n, *all), fresh.LoadINC(src, inc), want)
					// This cache holds the readings of the steps before, so fewer asks may do.
					stop, _ = stopAt(n)
					if _, err := cache.LoadUntil(src, inc, stop); err != nil && !errors.Is(err, errStopped) {
						t.Fatal(err)
					}
				}
				sameResult(t, fmt.Sprintf("load %d after the stops", i+1), cache.LoadINC(src, inc), want)
			}
		})
	}
}
