// ABOUTME: Parse: a file's parse under what the loader found for it, or the chart's Refusal of it.
// ABOUTME: Locate: the file perl's require takes for a module on an @INC.

package source

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
)

// Refusal is the error Parse gives for a file the chart refuses: the byte it is refused at, the chart's reason
// ("grammar", or "scope" where only the words Undeclared, which nothing declares, stand in its way), and what the loader
// found for it, whose Unread may be why.
type Refusal struct {
	Path       string
	Byte       int
	Reason     string
	Undeclared []string
	Loaded     *load.Result
}

// Error says where the chart refuses the file and why.
func (r *Refusal) Error() string {
	return fmt.Sprintf("%s: the chart refuses it at byte %d: %s", r.Path, r.Byte, r.Reason)
}

// Parse is the parse of src, the text of the file at path, under loaded, what the loader found for it. A file the chart
// refuses is a *Refusal. stop, unless nil, is asked as the parse goes on, and an error it gives ends the parse with it.
func Parse(path string, src []byte, loaded *load.Result, stop func() error) (*cst.SPPF, error) {
	built, err := loaded.Resolved(src, stop)
	if err != nil {
		return nil, err
	}
	s, ref, err := cst.ParseFrom(built, src, loaded.Scope(), stop)
	if err != nil {
		return nil, err
	}
	if s == nil {
		f, err := loaded.Retry(src, ref, stop)
		if err != nil {
			return nil, err
		}
		if f != nil {
			if s, _, err = cst.ParseFrom(f, src, loaded.Scope(), stop); err != nil {
				return nil, err
			}
		}
	}
	if s == nil {
		refused := &Refusal{Path: path, Byte: ref.Byte, Reason: ref.Reason, Loaded: loaded}
		for _, w := range ref.Wants {
			if w.Byte >= ref.Byte { // one before it is not what stops the parse
				refused.Undeclared = append(refused.Undeclared, w.Name)
			}
		}
		return nil, refused
	}
	return s, nil
}

// Locate is the first file of module name on inc, as perl's require finds it: `Foo::Bar` as `Foo/Bar.pm` in each entry
// in order, -I, then PERL5LIB, then the resolved perl's default, a relative entry against the invocation's working
// directory.
func Locate(inc load.INC, name string) (string, bool) {
	rel := filepath.Join(strings.Split(name, "::")...) + ".pm"
	for _, dir := range [][]string{inc.Include, inc.PERL5LIB, inc.Default} {
		for _, d := range dir {
			if inc.Cwd != "" && !filepath.IsAbs(d) {
				d = filepath.Join(inc.Cwd, d)
			}
			path := filepath.Join(d, rel)
			if fi, err := os.Stat(path); err == nil && fi.Mode().IsRegular() {
				return path, true
			}
		}
	}
	return "", false
}
