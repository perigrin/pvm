// ABOUTME: Asks a perl whether it already has a module at the version needed
// ABOUTME: Uses modules that come with perl, so it works on an empty install

package modules

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/cpan"
)

const haveScript = `
use CPAN::Meta::Requirements;
use Config;
use Module::Metadata;
my $self_contained = shift @ARGV;
my @inc = @INC;
# On Windows @INC has C:/Strawberry where Config has C:\STRAWB~1.
sub plain {
	my ($dir) = @_;
	if ($^O eq "MSWin32") {
		require Win32;
		$dir = lc(Win32::GetLongPathName($dir) // $dir) =~ tr{\\}{/}r;
	}
	return $dir;
}
if ($self_contained eq "true") {
	my @own = map { plain($_) } grep { length } split /\Q$Config{path_sep}\E/, $ENV{PERL5LIB} // "";
	my %core = map { plain($_) => 1 } @Config{qw(privlibexp archlibexp)};
	@inc = grep { my $dir = plain($_); $core{$dir} || grep { index($dir, $_) == 0 } @own } @INC;
}
sub have {
	my ($name, $needed) = @_;
	my $have = $];
	if ($name ne 'perl') {
		my $found = Module::Metadata->new_from_module($name, inc => \@inc);
		$have = $found ? $found->version // 0 : undef;
	}
	return defined $have
		&& CPAN::Meta::Requirements->from_string_hash({ $name => $needed || 0 })->accepts_module($name, $have);
}
`

const satisfiedScript = haveScript + `
print have(@ARGV) ? "satisfied" : "missing";
`

// perlSatisfies reports whether perlPath has the module name at a version that
// meets versionConstraint. A perl that is itself too old is an error, because
// no module can be installed to change that.
// With selfContained, only what is under PERL5LIB in env or part of perl counts.
func perlSatisfies(ctx context.Context, perlPath string, env map[string]string, name, versionConstraint string, selfContained bool) (bool, error) {
	out, err := runCommandWithEnv("", []string{perlPath, "-e", satisfiedScript, strconv.FormatBool(selfContained), name, versionConstraint}, ctx, env)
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

// configuredScript prints what a configured distribution needs and does not have.
const configuredScript = haveScript + `
use CPAN::Meta;
my ($file) = grep { -e } qw(MYMETA.json MYMETA.yml) or exit;
my $prereqs = CPAN::Meta->load_file($file)->effective_prereqs;
my $all = CPAN::Meta::Requirements->new;
$all->add_requirements($prereqs->requirements_for($_, 'requires')) for @ARGV;
my $needed = $all->as_string_hash;
print map { "$_\t$needed->{$_}\n" } grep { $_ ne 'perl' && !have($_, $needed->{$_}) } sort keys %$needed;
`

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

// neededOnceConfigured gives what a configured distribution needs in phases and
// perlPath does not have. Configuring can add to what its metadata said.
func neededOnceConfigured(ctx context.Context, perlPath, dir string, env map[string]string, selfContained bool, phases []string) ([]cpan.Dependency, error) {
	args := append([]string{perlPath, "-e", configuredScript, strconv.FormatBool(selfContained)}, phases...)
	out, err := runCommandWithEnv(dir, args, ctx, env)
	if err != nil {
		return nil, fmt.Errorf("%s could not read what %s needs: %w\n%s", perlPath, dir, err, out)
	}
	return parseNeeded(out), nil
}

// parseNeeded reads the lines configuredScript prints: a module, a tab, a version.
func parseNeeded(out string) []cpan.Dependency {
	var needed []cpan.Dependency
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if name, version, ok := strings.Cut(line, "\t"); ok {
			needed = append(needed, cpan.Dependency{Name: name, Version: version})
		}
	}
	return needed
}
