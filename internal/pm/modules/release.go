// ABOUTME: Chooses the release of a module to install when the latest does not meet the version asked for
// ABOUTME: Versions are compared by perl, as Perl's rules for them are its own

package modules

import (
	"context"
	"fmt"
	"strings"

	"tamarou.com/pvm/internal/cpan"
	"tamarou.com/pvm/internal/errors"
)

const acceptsScript = `
use CPAN::Meta::Requirements;
my ($name, $needed, $have) = @ARGV;
print CPAN::Meta::Requirements->from_string_hash({ $name => $needed })->accepts_module($name, $have) ? "yes" : "no";
`

// findRelease gives the release of a module that meets versionConstraint, or
// nil where the latest does.
func findRelease(ctx context.Context, provider cpan.Provider, perlPath, name, versionConstraint string) (*cpan.ModuleInfo, error) {
	if versionConstraint == "" || versionConstraint == "0" {
		return nil, nil
	}
	latest, err := provider.GetModuleInfo(ctx, name)
	if err != nil {
		return nil, errors.NewSystemError(ErrModuleNotResolved, "Failed to get information for module "+name, err)
	}
	accepts := func(version string) (bool, error) {
		out, err := runCommandWithEnv("", []string{perlPath, "-e", acceptsScript, name, versionConstraint, version}, ctx, nil)
		if err != nil {
			return false, errors.NewSystemError(ErrModuleNotResolved,
				fmt.Sprintf("%s could not compare %s %s with %s", perlPath, name, versionConstraint, version), fmt.Errorf("%w\n%s", err, out))
		}
		return strings.HasPrefix(out, "yes"), nil
	}
	if met, err := accepts(latest.Version); err != nil || met {
		return nil, err
	}
	none := func(cause error) error {
		return errors.NewSystemError(ErrModuleNotResolved,
			fmt.Sprintf("Found no release that is %s %s; the latest is %s", name, versionConstraint, latest.Version), cause)
	}
	finder, ok := provider.(cpan.ReleaseFinder)
	if !ok {
		return nil, none(fmt.Errorf("%s has only the latest release", provider.Name()))
	}
	release, err := finder.FindRelease(ctx, name, versionConstraint)
	if err != nil {
		return nil, none(err)
	}
	if met, err := accepts(release.Version); err != nil {
		return nil, err
	} else if !met {
		return nil, none(fmt.Errorf("%s gave %s", provider.Name(), release.Version))
	}
	return release, nil
}

// releaseProvider answers for one module with a release that is not its latest.
type releaseProvider struct {
	cpan.Provider
	name    string
	release *cpan.ModuleInfo
}

func (p *releaseProvider) GetModuleInfo(ctx context.Context, name string) (*cpan.ModuleInfo, error) {
	if name == p.name {
		return p.release, nil
	}
	return p.Provider.GetModuleInfo(ctx, name)
}

func (p *releaseProvider) GetDependencies(ctx context.Context, name string) ([]*cpan.Dependency, error) {
	if name == p.name {
		return p.release.Dependencies, nil
	}
	return p.Provider.GetDependencies(ctx, name)
}
