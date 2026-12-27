// ABOUTME: Tells perl's module builders where to install
// ABOUTME: Quotes the directory the way each of them splits its options

package perl

import (
	"runtime"
	"strings"
)

// InstallBaseOptions gives the values of PERL_MM_OPT and PERL_MB_OPT that make
// ExtUtils::MakeMaker and Module::Build install under dir.
func InstallBaseOptions(dir string) (mmOpt, mbOpt string) {
	quoted := "'" + strings.ReplaceAll(dir, "'", `'\''`) + "'"

	// MakeMaker splits like a Unix shell on every system. Old versions split
	// at white space and keep quotes, so a plain path gets none.
	mmOpt = "INSTALL_BASE=" + dir
	if strings.ContainsAny(dir, " \t\\'\"") {
		mmOpt = "INSTALL_BASE=" + quoted
	}

	// Module::Build splits like the system's own shell
	if runtime.GOOS == "windows" {
		quoted = `"` + dir + `"`
	}
	return mmOpt, "--install_base " + quoted
}
