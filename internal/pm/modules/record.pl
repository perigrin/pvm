# ABOUTME: Records an installed release in its library, as Carton and Caravan do
# ABOUTME: Run in the built distribution's directory; uses only modules that come with perl

use strict;
use warnings;
use Config;
use CPAN::Meta;
use File::Find;
use File::Path qw(make_path remove_tree);
use JSON::PP;
use Module::Metadata;

my ($lib, $target, $pathname, $sha256) = @ARGV;
my ($dist) = $pathname =~ m{([^/]+?)\.(?:tar\.(?:gz|bz2|xz|Z)|tgz|tbz|zip)\z}i
	or die "$pathname does not name a CPAN archive\n";

my $meta;
for my $file (qw(MYMETA.json MYMETA.yml META.json META.yml)) {
	last if -e $file && ($meta = eval { CPAN::Meta->load_file($file) });
}
die "$dist has no metadata that can be read\n" unless $meta;

my %provides = %{ $meta->provides };
unless (%provides) {
	my @files;
	find({ no_chdir => 1, wanted => sub {
		my $file = $File::Find::name =~ s{\A\./}{}r;
		return if !-f || $file !~ /\.pm\z/ || $file =~ m{\A(?:x?t|inc|local|perl5|fatlib|_build|blib)/};
		push @files, $file if $meta->should_index_file($file);
	} }, '.');
	my $found = Module::Metadata->package_versions_from_directory(undef, [ sort @files ]);
	%provides = map { $_ => $found->{$_} } grep { $meta->should_index_package($_) } keys %$found;
}
for my $package (values %provides) {
	$package->{file} =~ s{\\}{/}g if defined $package->{file}; # as on every other system
	$package->{version} = "$package->{version}" if defined $package->{version};
}

my $name = $meta->name =~ s/-/::/gr;
$name = $target unless $provides{$name};
my $records = "$lib/$Config{archname}/.meta";

# The library has one release of a distribution: the one installed last.
for my $old (glob_dirs($records)) {
	my $other = eval { CPAN::Meta->load_file("$records/$old/MYMETA.json") } or next;
	remove_tree("$records/$old") if $other->name eq $meta->name;
}
make_path("$records/$dist");
$meta->save("$records/$dist/MYMETA.json", { version => 2 });
my $record = JSON::PP->new->utf8->canonical->encode({
	dist     => $dist,
	name     => $name,
	pathname => $pathname,
	provides => \%provides,
	sha256   => $sha256,
	target   => $target,
	version  => $provides{$name}{version} // $meta->version,
});
# Last, as its presence is what says the release is installed.
open my $out, '>', "$records/$dist/install.json" or die "$records/$dist/install.json: $!\n";
print {$out} $record;
close $out or die "$records/$dist/install.json: $!\n";

sub glob_dirs {
	my ($dir) = @_;
	opendir my $handle, $dir or return;
	return grep { !/\A\./ && -d "$dir/$_" } readdir $handle;
}
