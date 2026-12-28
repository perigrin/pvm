// ABOUTME: The "psc fmt" command formats Perl files where they are, in one style.
// ABOUTME: --check shows what it would change and changes nothing; "-" formats what it reads to what it prints.

package psc

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/pmezard/go-difflib/difflib"
	"github.com/spf13/cobra"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/format"
	"tamarou.com/pvm/internal/infer"
)

var (
	errLeftAlone    = errors.New("not every file could be formatted")
	errNotFormatted = errors.New("not every file is formatted")
)

func newFmtCommand() *cobra.Command {
	var check bool

	cmd := &cobra.Command{
		Use:   "fmt <file|directory|->...",
		Short: "Format Perl files in one style",
		Long: "Format Perl files where they are, and name those that changed. The style is perlstyle's: it sets blanks and\n" +
			"indentation, and never what a program does. A directory means the .pl, .pm and .t files under it, and `-` formats\n" +
			"a program from standard input to standard output.\n\n" +
			"A file that psc cannot read, or whose source a module rewrites, is named and stays as it is. So does what stands\n" +
			"between the comments #<<< and #>>>, each on a line of its own.",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			w, errW := cmd.OutOrStdout(), cmd.ErrOrStderr()
			var failed, differs bool
			// left names a file that stays as it is and says why.
			left := func(path string, src []byte, err error) {
				failed = true
				var refused *infer.NodeRefusal
				if errors.As(err, &refused) {
					d := refusal(refused, src)
					d.Message += "; the file stays as it is"
					fmt.Fprintln(errW, infer.FormatDiagnostic(printable(path), src, d))
					return
				}
				fmt.Fprintf(errW, "%s: left as it is: %v\n", printable(path), err)
			}
			// one formats src, the text at path, and gives put the result, where --check does not ask for the difference.
			one := func(c *chartChecker, path string, src []byte, put func(out []byte) error) {
				out, err := c.format(path, src)
				switch {
				case err != nil:
				case !check:
					err = put(out)
				case !bytes.Equal(src, out):
					differs = true
					err = writeDiff(w, path, src, out)
				}
				if err != nil {
					left(path, src, err)
				}
			}
			for _, target := range args {
				if target == "-" {
					src, err := io.ReadAll(cmd.InOrStdin())
					if err != nil {
						return fmt.Errorf("read standard input: %w", err)
					}
					c, _ := newChartChecker(".", nil, infer.Options{})
					one(c, "<stdin>", src, func(out []byte) error {
						_, err := w.Write(out)
						return err
					})
					continue
				}
				c, _ := newChartChecker(target, nil, infer.Options{})
				err := perlFiles(target, func(path string) error {
					src, err := load.ReadSource(path)
					if err != nil {
						left(path, nil, err)
						return nil // the others are still formatted
					}
					one(c, path, src, func(out []byte) error {
						if bytes.Equal(src, out) {
							return nil
						}
						if err := replace(path, out); err != nil {
							return err
						}
						_, err := fmt.Fprintln(w, printable(path))
						return err
					})
					return nil
				})
				if err != nil {
					left(target, nil, err)
				}
			}
			switch {
			case failed:
				return errLeftAlone
			case differs:
				return errNotFormatted
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "change nothing, show the differences, and fail if there are any")

	return cmd
}

// format is source, the file at path, formatted, on the @INC psc check reads it with.
func (c *chartChecker) format(path string, source []byte) ([]byte, error) {
	inc := c.inc
	inc.Include = withShebang(source, c.perlPath, inc.Include)
	return format.Source(path, source, inc, c.cache)
}

// writeDiff prints what formatting changes of the file at path.
func writeDiff(w io.Writer, path string, before, after []byte) error {
	path = printable(path)
	return difflib.WriteUnifiedDiff(w, difflib.UnifiedDiff{
		A: difflib.SplitLines(string(before)), B: difflib.SplitLines(string(after)),
		FromFile: path, ToFile: path + " (formatted)", Context: 3,
	})
}

// replace gives the file at path, or the one a symbolic link there leads to, the text data in one step, so that a crash
// leaves it whole, old or new. It keeps its permissions, and one that may not be written stays.
func replace(path string, data []byte) (err error) {
	if path, err = filepath.EvalSymlinks(path); err != nil {
		return err
	}
	old, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	info, err := old.Stat()
	_ = old.Close()
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".psc-fmt-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Chmod(info.Mode()); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
