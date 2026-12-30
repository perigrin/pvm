# ABOUTME: Reads a cpanfile, and lists the installed releases that meet it
# ABOUTME: A cpanfile is Perl, so perl evaluates it; uses only modules that come with perl

use strict;
use warnings;
use Config;
use CPAN::Meta;
use CPAN::Meta::Requirements;
use JSON::PP;
use Module::CoreList;

my ($command, $file, $want, $lib) = @ARGV;

# What the cpanfile prints must not mix with the answer.
open my $answer, '>&', \*STDOUT or die $!;
open STDOUT, '>&', \*STDERR or die $!;

my (%wanted, @requirements);
@wanted{ split /,/, $want } = ();

{
	package PVM::Cpanfile;
	our ($phase, $feature) = ('runtime', undef);

	sub requires {
		my $module = shift;
		my $version = (@_ % 2 ? shift : undef) // 0;
		my %options = @_;
		return unless exists $wanted{all} || !defined $feature && exists $wanted{$phase};
		for my $source (qw(git url dist)) {
			die "$module: pvm cannot install from $source => '$options{$source}'\n" if $options{$source};
		}
		push @requirements, [ $module, $version || 0 ];
	}
	sub on { local $phase = $_[0]; $_[1]->() }
	sub feature { local $feature = $_[0]; $_[-1]->() }
	sub configure_requires { local $phase = 'configure'; &requires }
	sub build_requires     { local $phase = 'build';     &requires }
	sub test_requires      { local $phase = 'test';      &requires }
	sub author_requires    { local $phase = 'develop';   &requires }
	# Named for people, and for other tools.
	sub recommends { } sub suggests { } sub conflicts { }
	sub osname { } sub mirror { }

	sub evaluate {
		my ($file, $code) = @_;
		eval "no strict; no warnings; package PVM::Cpanfile;\n#line 1 \"$file\"\n$code\n;1" or die $@;
	}
}

open my $in, '<', $file or die "$file: $!\n";
PVM::Cpanfile::evaluate($file, do { local $/; <$in> });

my $needed = CPAN::Meta::Requirements->new;
$needed->add_string_requirement(@$_) for @requirements;

die "$file needs perl ", $needed->requirements_for_module('perl'), ", and this is $]\n"
	unless $needed->accepts_module('perl', $]);
$needed->clear_requirement('perl');

# shortcut: a perl newer than this Module::CoreList is taken as the newest it
# knows, until pvm asks a newer Module::CoreList.
my ($known) = grep { $_ <= $] } sort { $b <=> $a } keys %Module::CoreList::version;
sub in_core {
	my ($module, $version) = @_;
	my $core = $Module::CoreList::version{$known};
	return unless exists $core->{$module} && !Module::CoreList::is_deprecated($module, $known);
	my $path = $module =~ s{::}{/}gr . '.pm';
	return unless grep { -e "$_/$path" } @Config{qw(privlibexp archlibexp)};
	return accepts($module, $version, $core->{$module});
}
sub accepts {
	my ($module, $version, $have) = @_;
	return CPAN::Meta::Requirements->from_string_hash({ $module => $version })->accepts_module($module, $have // 0);
}

my %roots = %{ $needed->as_string_hash };
delete @roots{ grep { in_core($_, $roots{$_}) } keys %roots };

if ($command eq 'requirements') {
	print {$answer} JSON::PP->new->utf8->canonical->encode(\%roots);
	exit;
}

# The releases recorded in the library, by the packages they provide.
my (%provider, %release);
my $records = "$lib/$Config{archname}/.meta";
if (opendir my $handle, $records) {
	for my $dist (sort grep { -e "$records/$_/install.json" } readdir $handle) {
		open my $record, '<', "$records/$dist/install.json" or die "$records/$dist: $!\n";
		my $release = decode_json(do { local $/; <$record> });
		my $prereqs = CPAN::Meta->load_file("$records/$dist/MYMETA.json")->effective_prereqs;
		my $requires = CPAN::Meta::Requirements->new;
		$requires->add_requirements($prereqs->requirements_for($_, 'requires')) for qw(configure build runtime);
		$release->{requirements} = $requires->as_string_hash;
		$release->{provides} = { map { $_ => $release->{provides}{$_}{version} } keys %{ $release->{provides} } };
		$release{$dist} = $release;
		$provider{$_} //= $dist for sort keys %{ $release->{provides} };
	}
}

my (%locked, @missing);
my @todo = map { [ $_, $roots{$_}, $file ] } sort keys %roots;
while (my $next = shift @todo) {
	my ($module, $version, $who) = @$next;
	next if $module eq 'perl' || in_core($module, $version);
	my $dist = $provider{$module};
	if (!defined $dist || !accepts($module, $version, $release{$dist}{provides}{$module})) {
		push @missing, "$module $version, which $who needs" . (defined $dist ? " ($dist is installed)" : '');
		next;
	}
	next if $locked{$dist}++;
	my $requires = $release{$dist}{requirements};
	push @todo, map { [ $_, $requires->{$_}, $dist ] } sort keys %$requires;
}
die "Not installed: ", join("; ", @missing), "\n" if @missing;
print {$answer} JSON::PP->new->utf8->canonical->encode([ map { {
	name => $_, pathname => $release{$_}{pathname}, sha256 => $release{$_}{sha256},
	provides => $release{$_}{provides}, requirements => $release{$_}{requirements},
} } sort keys %locked ]);
