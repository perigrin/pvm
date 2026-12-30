// ABOUTME: Reads a cpanfile through perl, and records and lists installed releases for cpanfile.snapshot
// ABOUTME: The Perl parts are record.pl and lockfile.pl, which need nothing but perl itself

package modules

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"tamarou.com/pvm/internal/errors"
)

const (
	ErrCpanfile = "PVI-4305" // The cpanfile could not be read or met
	ErrRecord   = "PVI-4306" // An installed release could not be recorded
)

//go:embed record.pl
var recordScript string

//go:embed lockfile.pl
var lockfileScript string

// LockedDistribution is an installed release, as cpanfile.snapshot describes it.
type LockedDistribution struct {
	Name         string             `json:"name"`
	Pathname     string             `json:"pathname"`
	SHA256       string             `json:"sha256"`
	Provides     map[string]*string `json:"provides"` // nil for a package with no version
	Requirements map[string]string  `json:"requirements"`
}

// ReadCpanfile gives what a cpanfile requires, but for what comes with perl:
// at run time, and for development with dev. With all it is every phase and
// feature.
func ReadCpanfile(ctx context.Context, perlPath, cpanfile string, all, dev bool) (map[string]string, error) {
	phases := "runtime"
	switch {
	case all:
		phases = "all"
	case dev:
		phases = "runtime,develop"
	}
	var requirements map[string]string
	err := askLockfile(ctx, &requirements, perlPath, "requirements", cpanfile, phases)
	return requirements, err
}

// LockedDistributions gives the releases in installDir that meet a cpanfile,
// with everything they need. It is an error when one is missing.
func LockedDistributions(ctx context.Context, perlPath, cpanfile, installDir string) ([]LockedDistribution, error) {
	var distributions []LockedDistribution
	err := askLockfile(ctx, &distributions, perlPath, "installed", cpanfile, "all", filepath.Join(installDir, "lib", "perl5"))
	return distributions, err
}

func askLockfile(ctx context.Context, answer any, perlPath string, args ...string) error {
	out, err := runCommandWithEnv("", append([]string{perlPath, "-e", lockfileScript}, args...), ctx, nil)
	if err != nil {
		return errors.NewSystemError(ErrCpanfile, strings.TrimSpace(out), err)
	}
	// What the cpanfile printed comes after the answer.
	if err := json.NewDecoder(strings.NewReader(out)).Decode(answer); err != nil {
		return errors.NewSystemError(ErrCpanfile, "Could not read perl's answer about the cpanfile", err)
	}
	return nil
}

// installing keeps two installations from writing to one library at once.
var installing sync.Mutex

// recordInstall leaves the record of a release that was just installed from moduleDir.
func recordInstall(options *ModuleBuildOptions) error {
	_, pathname, onCPAN := strings.Cut(options.DistributionFile, "authors/id/")
	if !onCPAN {
		return nil
	}
	out, err := runCommandWithEnv(options.ModuleDir, []string{options.PerlPath, "-e", recordScript,
		filepath.Join(options.InstallDir, "lib", "perl5"), options.ModuleName, pathname, options.SHA256}, options.Context, options.Environment)
	if err != nil {
		return errors.NewSystemError(ErrRecord, fmt.Sprintf("Could not record the installation of %s", pathname), fmt.Errorf("%w\n%s", err, out))
	}
	return nil
}

// RecordedReleases gives the releases recorded in installDir for a perl, by
// name and version, with their path on CPAN.
func RecordedReleases(ctx context.Context, perlPath, installDir string) (map[string]string, error) {
	archname, err := runCommandWithEnv("", []string{perlPath, "-MConfig", "-e", "print $Config{archname}"}, ctx, nil)
	if err != nil {
		return nil, errors.NewSystemError(ErrRecord, perlPath+" did not run", fmt.Errorf("%w\n%s", err, archname))
	}
	releases := map[string]string{}
	records, err := os.ReadDir(filepath.Join(installDir, "lib", "perl5", archname, ".meta"))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, dir := range records {
		body, err := os.ReadFile(filepath.Join(installDir, "lib", "perl5", archname, ".meta", dir.Name(), "install.json"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var record struct {
			Pathname string `json:"pathname"`
		}
		if err := json.Unmarshal(body, &record); err != nil {
			return nil, errors.NewSystemError(ErrRecord, "Could not read the record of "+dir.Name(), err)
		}
		releases[dir.Name()] = record.Pathname
	}
	return releases, nil
}
