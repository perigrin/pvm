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
	"strings"

	"github.com/pmezard/go-difflib/difflib"
	"github.com/spf13/cobra"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/config"
	"tamarou.com/pvm/internal/format"
	reports "tamarou.com/pvm/internal/source"
)

var (
	errLeftAlone    = errors.New("not every file could be formatted")
	errNotFormatted = errors.New("not every file is formatted")
)

func newFmtCommand() *cobra.Command {
	var check bool
	var include []string

	cmd := &cobra.Command{
		Use:   "fmt <file|directory|->...",
		Short: "Format Perl files in one style",
		Long: "Format Perl files where they are, and name those that changed. The style is perlstyle's: it sets blanks and\n" +
			"indentation, and never what a program does. A directory means the .pl, .pm and .t files under it, but for those\n" +
			"in blib and in directories whose name starts with a dot. `-` formats a program from standard input to standard output.\n\n" +
			"The setting line_length, under [psc.fmt] in pvm's configuration, is the most characters a line may have. A longer one\n" +
			"is broken where that can be. Without it no line is broken, and lines are never joined, but for closing brackets.\n" +
			"It is taken from the nearest .pvm/pvm.toml, from the directory psc runs in upwards, and if that does not have it from\n" +
			"your own pvm.toml. Where the file to format is does not matter.\n\n" +
			"A file that psc cannot read, or whose source a module rewrites, is named and stays as it is. So does what stands\n" +
			"between the comments #<<< and #>>>, each on a line of its own.\n\n" +
			"What a call reads as can depend on the module it comes from. Modules are found as psc check finds them, with -I and\n" +
			"PERL5LIB, and a file that cannot be read for sure without one stays as it is.\n\n" +
			"A changed file is replaced by a new one, with its permissions, and its owner where the system allows it. Where a\n" +
			"file has several hard links, the others keep the old text.",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			long, err := config.FmtLineLength(".")
			if err != nil {
				return err
			}
			w, errW := cmd.OutOrStdout(), cmd.ErrOrStderr()
			var failed, differs bool
			// left names a file that stays as it is and says why.
			left := func(path string, src []byte, err error) {
				failed = true
				fmt.Fprintln(errW, leftAlone(path, src, err))
			}
			// one formats src, the text at path, and gives put the result, where --check does not ask for the difference.
			one := func(c *chartChecker, path string, src []byte, put func(out []byte) error) {
				out, err := c.format(path, src, long)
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
			checker := func(target string) *chartChecker {
				c, why := newChartChecker(target, include, Options{})
				if why != "" {
					fmt.Fprintf(errW, "psc: note: %s; @INC is PERL5LIB alone\n", printable(why))
				}
				return c
			}
			for _, target := range args {
				if target == "-" {
					src, err := io.ReadAll(cmd.InOrStdin())
					if err != nil {
						return fmt.Errorf("read standard input: %w", err)
					}
					one(checker("."), "<stdin>", src, func(out []byte) error {
						_, err := w.Write(out)
						return err
					})
					continue
				}
				c := checker(target)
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
						if err := replace(path, src, out); err != nil {
							return err
						}
						_, err := fmt.Fprintln(w, printable(path))
						return err
					})
					return nil
				}, func(path string, err error) { left(path, nil, err) })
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
	includeFlag(cmd, &include)

	return cmd
}

// leftAlone says that the file at path, whose text is src, stays as it is, and why: err, which formatting it gave.
func leftAlone(path string, src []byte, err error) string {
	var refused *reports.Refusal
	if errors.As(err, &refused) {
		d := refusal(refused, src)
		d.Message += "; the file stays as it is"
		return reports.FormatDiagnostic(printable(path), src, d)
	}
	return fmt.Sprintf("%s: left as it is: %v", printable(path), err)
}

// format is source, the file at path, formatted with lines of at most long characters, 0 for any number, on the @INC psc
// check reads it with.
func (c *chartChecker) format(path string, source []byte, long int) ([]byte, error) {
	inc := c.inc
	inc.Include = withShebang(source, c.perlPath, inc.Include)
	return format.Source(path, source, long, inc, c.cache, c.stop)
}

// writeDiff prints what formatting changes of the file at path.
func writeDiff(w io.Writer, path string, before, after []byte) error {
	path = printable(path)
	return difflib.WriteUnifiedDiff(w, difflib.UnifiedDiff{
		A: diffLines(before), B: diffLines(after),
		FromFile: path, ToFile: path + " (formatted)", Context: 3,
	})
}

// diffLines is the lines of text, with a last one that has no line end marked as diff marks it.
func diffLines(text []byte) []string {
	lines := strings.SplitAfter(string(text), "\n")
	last := len(lines) - 1
	if lines[last] == "" {
		return lines[:last]
	}
	lines[last] += "\n\\ No newline at end of file\n"
	return lines
}

// giveOwner is keepOwner. A test puts one that fails in its place, as it does for whoever may not give a file away.
var giveOwner = keepOwner

// replace gives the file at path, or the one a symbolic link there leads to, the text data in one step, so that a crash
// leaves it whole, old or new. It keeps its permissions, and its owner where the system allows it. One that may not be
// written stays, and so does one that no longer holds was, the text that was formatted.
func replace(path string, was, data []byte) (err error) {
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
	if info.Mode().Perm()&0o222 == 0 {
		return errors.New("it is read-only") // root could open it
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
	mode := info.Mode()
	if !giveOwner(tmp, info) {
		mode &^= os.ModeSetuid | os.ModeSetgid // they would run it as another
	}
	if err = tmp.Chmod(mode); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	now, err := load.ReadSource(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(now, was) {
		return errors.New("it was changed while psc was formatting it")
	}
	return os.Rename(tmp.Name(), path)
}
