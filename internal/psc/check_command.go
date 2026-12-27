// ABOUTME: The "psc check" command type-checks Perl files for diagnostics.
// ABOUTME: Reports arity and type errors found by the inference engine to stderr.

package psc

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/perl"
)

func newCheckCommand() *cobra.Command {
	var strict, warnLossy, warnPossibleUndef, warnPossibleMismatch bool
	var include []string

	cmd := &cobra.Command{
		Use:   "check <file|directory>",
		Short: "Type-check Perl files and report diagnostics",
		Long: "Type-check Perl files and report diagnostics.\n\n" +
			"The modules a file uses are found in @INC as perl builds it: a -I on the file's #! line, each -I, in the order given, " +
			"then PERL5LIB, then the library directories of the perl the project names. The project's lib is searched only when a -I names it.\n\n" +
			"With --verbose, a note ends with all that psc could not read of the module or block it names.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]
			errW := cmd.ErrOrStderr()

			info, err := os.Stat(target)
			if err != nil {
				return fmt.Errorf("stat %s: %w", target, err)
			}

			opts := infer.Options{Strict: strict, WarnLossyCoercion: warnLossy, WarnPossibleUndef: warnPossibleUndef, WarnPossibleMismatch: warnPossibleMismatch}
			c, why := newChartChecker(target, include, opts)
			c.verbose, _ = cmd.Flags().GetBool("verbose") // the root command's
			if why != "" {
				fmt.Fprintf(errW, "psc: note: %s; @INC is PERL5LIB alone\n", printable(why))
			}
			var foundDiags bool

			if info.IsDir() {
				walkErr := filepath.WalkDir(target, func(path string, d fs.DirEntry, err error) error {
					if err != nil {
						return err
					}
					if d.IsDir() {
						return nil
					}
					if isPerlFile(path) {
						had, checkErr := checkFile(errW, c, path)
						if checkErr != nil {
							return checkErr
						}
						if had {
							foundDiags = true
						}
					}
					return nil
				})
				if walkErr != nil {
					return walkErr
				}
			} else {
				had, checkErr := checkFile(errW, c, target)
				if checkErr != nil {
					return checkErr
				}
				foundDiags = had
			}

			if foundDiags {
				return errDiagnostics
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&strict, "strict", false,
		"report values whose type could not be inferred instead of accepting them")
	cmd.Flags().BoolVar(&warnLossy, "warn-lossy-coercion", false,
		"report coercions perl makes silently that lose the value, such as a reference printed as a string")
	cmd.Flags().BoolVar(&warnPossibleUndef, "warn-possible-undef", false,
		"report an undef from a declared call's return that the call's own arguments do not prove, left silent by default")
	cmd.Flags().BoolVar(&warnPossibleMismatch, "warn-possible-mismatch", false,
		"report an argument whose union type has a member that fits the parameter beside one that does not, left silent by default")
	includeFlag(cmd, &include)

	return cmd
}

// includeFlag gives cmd perl's -I: repeatable, each directory searched in
// the order given, ahead of PERL5LIB.
func includeFlag(cmd *cobra.Command, include *[]string) {
	cmd.Flags().StringArrayVarP(include, "include", "I", nil,
		"prepend a directory to @INC, as perl -I does; repeatable, searched in the order given")
}

// incRoots is the @INC psc check parses each file against, so its use
// statements resolve as perl compiles them: the invocation's -I in the
// order given, then PERL5LIB, then the library directories of the perl
// target's project names (targetPerl). Each -I and each PERL5LIB entry
// comes after the version/arch, version and arch subdirectories of it
// that exist, as perl 5.42.0 adds them (perl.Expand). Neither the file's
// directory nor the project's lib is among them: perl 5.42.0 searches
// neither unless a -I names it. It is built once per run, and never by
// running perl or asking the network: psc check reads untrusted code,
// running perl runs whatever PERL5OPT or sitecustomize.pl says, and a
// version file must not make the checker phone home. With no resolved
// perl it is -I and PERL5LIB alone, neither with subdirectories, since
// the version and arch are unknown. why says why a perl the project
// names was not resolved, and is "" when one was or the project names
// none.
func incRoots(target string, include []string) (roots []string, why string) {
	perlPath, why := targetPerl(target)
	return append(perl.Expand(perlPath, include), perl.INC(perlPath, os.Getenv("PERL5LIB"))...), why
}

// targetPerl is the perl target's project names, resolved statically
// (perl.StaticPerl) from target's directory, or from target itself when
// it is one.
func targetPerl(target string) (perlPath, why string) {
	projectDir := target
	if info, err := os.Stat(target); err == nil && !info.IsDir() {
		projectDir = filepath.Dir(target)
	}
	return perl.StaticPerl(projectDir)
}

// checkFile analyses the file at path with c and prints its diagnostics to w. It returns true if any fails the check: a
// note, whose severity is infer.Info, does not.
func checkFile(w interface{ Write([]byte) (int, error) }, c *chartChecker, path string) (bool, error) {
	source, err := load.ReadSource(path)
	if err != nil {
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	diags, err := c.check(path, source)
	if err != nil {
		return false, err
	}
	failed := false
	for _, d := range diags {
		fmt.Fprintln(w, infer.FormatDiagnostic(printable(path), source, d))
		failed = failed || d.Severity != infer.Info
	}
	return failed, nil
}

// withShebang is roots with the -I switches on src's #! line ahead of
// them, each expanded as the perl at perlPath expands a -I (perl.Expand).
// perl 5.42.0 puts each on the front of @INC, so the last comes first,
// and a relative one names a directory under the invocation's working
// directory, not the file's.
func withShebang(src []byte, perlPath string, roots []string) []string {
	dirs := shebangInclude(src)
	if len(dirs) == 0 {
		return roots
	}
	return append(perl.Expand(perlPath, dirs), roots...)
}

// shebangInclude is the -I directories perl 5.42.0 reads off src's first
// line when it runs src, last first, as it adds them. It follows toke.c
// and perl.c's moreswitches as observed on perl 5.42.0:
//
//   - The first line starts past a UTF-8 byte order mark, which perl's
//     swallow_bom drops, and ends at a newline or at a NUL,
//     since perl reads it as a C string.
//   - The line is perl's only if, past leading white space, it starts with
//     #! and names perl: switches are read after the first "perl -", or
//     failing that the first "perl", anywhere on the line, past the rest
//     of that word and spaces or tabs, if a '-' comes next. A #! line
//     naming no perl makes perl run that program instead, and so does
//     `#!/bin/sh -Ia`; `# perl -Ia` is not a #! line. Both add nothing.
//   - Switches bundle: -wIa and -lIa add a. -l and -0 take octal digits
//     (-0777Ia adds a); -i and -F take the rest of the word (-iIa adds
//     nothing, its extension being "Ia"); a, c, n, p, s, u, U, w, W and X
//     take nothing, and so does -d (-dIa adds a), with a t after it when
//     no word character follows the t (-dt -Ia adds a; in -dtIa the t is
//     -t), unless a ':' or '=' follows: -d:Mod and -d=Mod take the rest of
//     the line as Devel::Mod's import list, so -d:Mod -Ia adds nothing.
//   - A space ends a bundle, and spaces then '-' start the next one;
//     anything else after the spaces ends the switches (-w foo -Ia adds
//     nothing). So does a tab, "--", '*' (`-*- perl -*- -Ia` adds
//     nothing) or the end of the line.
//   - -I's directory starts past any spaces and runs over spaces to the
//     last word before the next word starting with '-': -Ia foo -Ib adds
//     b, then "a foo"; -Iq # -Ir adds r, then "q #".
//   - Any other switch ends the switches. perl dies there (-T and -t
//     must also be on the command line; -M, -m and -C are too late; -e,
//     -E, -x, -S and unknown switches cannot be emulated) or exits (-v,
//     -h); psc keeps the -I read before it, and the file is checked
//     against them.
//
// shortcut: a UTF-16 source, which perl decodes before reading its #!
// line, is read as bytes and adds nothing; decode it here if one in the
// corpus carries a #! -I.
func shebangInclude(src []byte) []string {
	// lex.BOM is the chart's, which a consumer may not import
	// (TestNoConsumerImportsChartInternals), and nothing outside the chart
	// strips one; this is the same three bytes.
	line, _, _ := bytes.Cut(bytes.TrimPrefix(src, []byte("\xef\xbb\xbf")), []byte("\n"))
	line, _, _ = bytes.Cut(line, []byte{0})
	s := string(bytes.TrimLeft(line, " \t\r\f\v"))
	if !strings.HasPrefix(s, "#!") {
		return nil
	}
	at := strings.Index(s, "perl -")
	if at < 0 {
		at = strings.Index(s, "perl")
	}
	if at < 0 {
		return nil
	}
	i := at
	for i < len(s) && !isSpace(s[i]) {
		i++
	}
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i >= len(s) || s[i] != '-' {
		return nil
	}
	var dirs []string
	for i++; i < len(s); {
		switch c := s[i]; {
		case strings.IndexByte("acnpsuUwWX", c) >= 0:
			i++
		case c == 'd':
			// -dt, threaded, when no word character follows the t.
			if i++; i < len(s) && s[i] == 't' && (i+1 == len(s) || !isWordChar(s[i+1])) {
				i++
			}
			if i < len(s) && (s[i] == ':' || s[i] == '=') {
				return dirs // the rest of the line is the module's
			}
		case c == 'l' || c == '0':
			for i++; i < len(s) && s[i] >= '0' && s[i] <= '7'; i++ {
			}
		case c == 'i' || c == 'F':
			for i++; i < len(s) && !isSpace(s[i]); i++ {
			}
		case c == ' ':
			for i < len(s) && s[i] == ' ' {
				i++
			}
			if i >= len(s) || s[i] != '-' {
				return dirs
			}
			i++
		case c == 'I':
			for i++; i < len(s) && isSpace(s[i]); i++ {
			}
			if i >= len(s) {
				return dirs // perl dies: No directory specified for -I
			}
			start, end, p := i, i, i
			for {
				for end = p; end < len(s) && !isSpace(s[end]); end++ {
				}
				for p = end; p < len(s) && isSpace(s[p]); p++ {
				}
				if p >= len(s) || s[p] == '-' {
					break
				}
			}
			dirs = append([]string{s[start:end]}, dirs...)
			if i = p; i < len(s) {
				i++ // past the next switch's '-'
			}
		default:
			return dirs
		}
	}
	return dirs
}

// isWordChar is perl's isWORDCHAR on an ASCII byte.
func isWordChar(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// isSpace is C's isspace in the C locale, as perl's isSPACE.
func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

// printable is s with each control character, and each byte that is not
// UTF-8, written as a \xNN escape: a file name in a cloned repository is
// untrusted, and an escape sequence in one must not reach the terminal.
func printable(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, "\\x%02x", s[i])
		case unicode.IsControl(r):
			fmt.Fprintf(&b, "\\x%02x", r)
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}
