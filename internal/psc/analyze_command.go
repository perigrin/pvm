// ABOUTME: The "psc analyze" command walks Perl files and extracts dependencies.
// ABOUTME: Lists the modules each .pl/.pm/.t file loads, read from its use, no and require statements.

package psc

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	reports "tamarou.com/pvm/internal/source"
)

func newAnalyzeCommand() *cobra.Command {
	var include []string

	cmd := &cobra.Command{
		Use:   "analyze <file|directory>",
		Short: "Analyze Perl files and list their dependencies",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]
			w, errW := cmd.OutOrStdout(), cmd.ErrOrStderr()

			// Each file is parsed as psc check parses it.
			c, _ := newChartChecker(target, include, Options{})

			refused := false
			err := perlFiles(target, func(path string) error {
				err := analyzeFile(w, errW, c, path)
				if !errors.Is(err, errDiagnostics) {
					return err
				}
				refused = true
				return nil
			}, nil)
			if err == nil && refused {
				return errDiagnostics
			}
			return err
		},
	}
	includeFlag(cmd, &include)

	return cmd
}

// perlFiles calls do with target, or, where it is a directory, with each Perl file under it, until do gives an error.
// unread, unless nil, is called with a directory under it that cannot be read, and the others go on; and, for a do that
// writes, those that hold a tool's own files or a build's are passed over: blib, and each whose name starts with a dot.
func perlFiles(target string, do func(path string) error, unread func(path string, err error)) error {
	info, err := os.Stat(target)
	if err != nil {
		return fmt.Errorf("stat %s: %w", target, err)
	}
	if !info.IsDir() {
		return do(target)
	}
	return filepath.WalkDir(target, func(path string, d fs.DirEntry, err error) error {
		if err != nil && unread != nil {
			unread(path, err)
			return nil
		}
		if unread != nil && d.IsDir() && path != target && (d.Name()[0] == '.' || d.Name() == "blib") {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() || !isPerlFile(path) {
			return err
		}
		return do(path)
	})
}

// isPerlFile reports whether the path looks like a Perl source file.
func isPerlFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".pl" || ext == ".pm" || ext == ".t"
}

// analyzeFile analyses the file at path with c and prints to w the modules its use, no and require statements name. Of a
// file the chart refuses those are the ones use and no name before the refusal, which goes to errW and is errDiagnostics.
func analyzeFile(w, errW io.Writer, c *chartChecker, path string) error {
	source, err := load.ReadSource(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	var deps []string
	res, err := c.analyze(path, source)
	var refused *reports.Refusal
	switch {
	case err == nil:
		deps = collectDependencies(res.SPPF.Root(), source)
	case errors.As(err, &refused):
		deps = refused.Loaded.File.Uses(refused.Byte)
	}
	if len(deps) > 0 {
		fmt.Fprintf(w, "%s:\n", path)
		for _, dep := range deps {
			fmt.Fprintf(w, "  %s\n", dep)
		}
	}
	return refusalError(errW, path, source, err)
}

// moduleName is a word perl reads as a module's name after use, no or require; v5.36 is a version there.
var moduleName = regexp.MustCompile(`^(?:[A-Za-z_]\w*)(?:(?:::|')\w+)*$`)

// versionWord is a version written as a word: v5, v5.36.
var versionWord = regexp.MustCompile(`^v\d+$`)

// collectDependencies lists the module each use, no and require names, in source order, each statement once however
// many readings hold it. `use VERSION`, `require VERSION` and `require EXPR` name no module and list nothing.
func collectDependencies(root cst.SPPFNode, src []byte) []string {
	type dep struct {
		at   int
		name string
	}
	var deps []dep
	seen := map[cst.ID]bool{}
	var walk func(n cst.SPPFNode)
	walk = func(n cst.SPPFNode) {
		if seen[n.ID()] {
			return
		}
		seen[n.ID()] = true
		for r := range n.Readings() {
			var name cst.SPPFNode
			switch rule := n.Rule(r); {
			case strings.HasPrefix(rule, "bare_statement_utilize ::= KW_USE_or_NO"):
				name = n.Child(r, 2)
			case strings.HasPrefix(rule, "term ::= KW_REQUIRE term"):
				name = n.Child(r, 1)
			default:
				for i := range n.Children(r) {
					walk(n.Child(r, i))
				}
				continue
			}
			sp := name.Span()
			if text := string(src[sp.Start:sp.End]); moduleName.MatchString(text) && !versionWord.MatchString(text) {
				if d := (dep{sp.Start, text}); !slices.Contains(deps, d) {
					deps = append(deps, d)
				}
			}
			for i := range n.Children(r) {
				walk(n.Child(r, i))
			}
		}
	}
	walk(root)
	slices.SortStableFunc(deps, func(a, b dep) int { return a.at - b.at })
	var out []string
	for _, d := range deps {
		out = append(out, d.name)
	}
	return out
}
