// ABOUTME: Asks a perl whether it already has a module at the version needed
// ABOUTME: Uses modules that come with perl, so it works on an empty install

package modules

import (
	"context"
	"fmt"
	"strings"
)

const satisfiedScript = `
use CPAN::Meta::Requirements;
use Module::Metadata;
my ($name, $needed) = @ARGV;
my $have = $];
if ($name ne 'perl') {
	my $found = Module::Metadata->new_from_module($name);
	$have = $found ? $found->version // 0 : undef;
}
my $met = defined $have
	&& CPAN::Meta::Requirements->from_string_hash({ $name => $needed || 0 })->accepts_module($name, $have);
print $met ? "satisfied" : "missing";
`

// perlSatisfies reports whether perlPath has the module name at a version that
// meets versionConstraint. A perl that is itself too old is an error, because
// no module can be installed to change that.
func perlSatisfies(ctx context.Context, perlPath string, env map[string]string, name, versionConstraint string) (bool, error) {
	out, err := runCommandWithEnv("", []string{perlPath, "-e", satisfiedScript, name, versionConstraint}, ctx, env)
	if err != nil {
		return false, fmt.Errorf("%s could not look for %s %s: %w\n%s", perlPath, name, versionConstraint, err, out)
	}
	if strings.HasPrefix(out, "satisfied") {
		return true, nil
	}
	if name == "perl" {
		return false, fmt.Errorf("perl %s is needed, and %s is older", versionConstraint, perlPath)
	}
	return false, nil
}

const coreScript = `
use CPAN::Meta::Requirements;
use Module::CoreList;
my ($perl, $name, $needed) = @ARGV;
$perl = $perl ? version->parse($perl)->numify + 0 : $] + 0;
# shortcut: a perl newer than this Module::CoreList is taken as the newest it
# knows, until pvm asks a newer Module::CoreList.
my ($known) = grep { $_ <= $perl } sort { $b <=> $a } keys %Module::CoreList::version;
my $core = $Module::CoreList::version{ $known // die "There is no perl $perl\n" };
my $have = $name eq 'perl' ? $perl : exists $core->{$name} ? $core->{$name} // 0 : undef;
my $met = defined $have
	&& CPAN::Meta::Requirements->from_string_hash({ $name => $needed || 0 })->accepts_module($name, $have);
print $met ? "core" : "not core";
`

// CoreSatisfies reports whether perlVersion comes with the module name at a
// version that meets versionConstraint. Empty means the version of perlPath,
// which is the perl that is asked.
func CoreSatisfies(ctx context.Context, perlPath, perlVersion, name, versionConstraint string) (bool, error) {
	out, err := runCommandWithEnv("", []string{perlPath, "-e", coreScript, perlVersion, name, versionConstraint}, ctx, nil)
	if err != nil {
		return false, fmt.Errorf("%s could not look for %s in perl's core: %w\n%s", perlPath, name, err, out)
	}
	return strings.HasPrefix(out, "core"), nil
}
