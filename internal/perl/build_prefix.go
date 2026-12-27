// ABOUTME: Makes an unpacked perl name the directory it is installed in
// ABOUTME: Its scripts and Config hold the directory it was built for until then

package perl

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

var perlpathRegex = regexp.MustCompile(`(?m)^perlpath='(.+)/bin/perl[^/']*'`)

// ReplaceBuildPrefix rewrites the directory a perl was built for to installDir
// in the scripts under bin/ and in the files Config and later module installs
// read it from. Without that every #! line names a perl that is not there.
// It changes nothing in a perl that already names installDir.
func ReplaceBuildPrefix(installDir string) error {
	if runtime.GOOS == "windows" {
		return nil // no #! lines, and Strawberry Perl relocates itself
	}
	var heavyPath string
	err := filepath.WalkDir(filepath.Join(installDir, "lib"), func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.Name() == "Config_heavy.pl" {
			heavyPath = path
			return fs.SkipAll
		}
		return err
	})
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if heavyPath == "" {
		return nil
	}
	heavy, err := os.ReadFile(heavyPath)
	if err != nil {
		return err
	}
	m := perlpathRegex.FindSubmatch(heavy)
	if m == nil || string(m[1]) == installDir {
		return nil
	}
	prefix := m[1]

	// Only the prefix itself and its bin/: a perl built for /usr/local still
	// finds libraries in /usr/local/lib.
	prefixOrBin := regexp.MustCompile(regexp.QuoteMeta(string(prefix)) + `(/bin\b|['"])`)
	inText := func(old []byte) []byte {
		return prefixOrBin.ReplaceAllFunc(old, func(match []byte) []byte {
			return append([]byte(installDir), match[len(prefix):]...)
		})
	}
	// Every path in .packlist is this perl's own.
	inPacklist := func(old []byte) []byte {
		return bytes.ReplaceAll(old, append(bytes.Clone(prefix), '/'), []byte(installDir+"/"))
	}

	replace := func(path string, rewrite func([]byte) []byte) error {
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		old, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if bytes.IndexByte(old, 0) >= 0 {
			return nil // a program, not a script
		}
		changed := rewrite(old)
		if bytes.Equal(old, changed) {
			return nil
		}
		if err := os.Chmod(path, info.Mode().Perm()|0o200); err != nil {
			return err
		}
		return os.WriteFile(path, changed, info.Mode().Perm())
	}

	scripts, err := os.ReadDir(filepath.Join(installDir, "bin"))
	if err != nil {
		return err
	}
	for _, script := range scripts {
		if err := replace(filepath.Join(installDir, "bin", script.Name()), inText); err != nil {
			return err
		}
	}
	archDir := filepath.Dir(heavyPath)
	if err := replace(filepath.Join(archDir, ".packlist"), inPacklist); err != nil {
		return err
	}
	if err := replace(filepath.Join(archDir, "CORE", "config.h"), inText); err != nil {
		return err
	}
	// Last: until it changes, a run that failed halfway starts over.
	return replace(heavyPath, inText)
}

// checkScriptRuns runs prove by its #! line, the way a shell would.
func checkScriptRuns(installDir string) error {
	prove := filepath.Join(installDir, "bin", "prove")
	if _, err := os.Stat(prove); runtime.GOOS == "windows" || os.IsNotExist(err) {
		return nil
	}
	if out, err := exec.Command(prove, "--version").CombinedOutput(); err != nil {
		return fmt.Errorf("%s does not run: %w %s", prove, err, strings.TrimSpace(string(out)))
	}
	return nil
}
