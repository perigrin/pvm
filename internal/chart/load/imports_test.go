// ABOUTME: The tests of what the loader reads of an import: versions, arguments, flags, gotos, and other files' code.
// ABOUTME: Each row's hints are perl 5.42.0's, or its gap says why the loader does not decide them.

package load

import (
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/recognize"
)

// utf8pm is perl 5.42.0's utf8.pm less its documentation, version and AUTOLOAD.
const utf8pm = `package utf8;
use strict;
use warnings;
our $utf8_hint_bits = 0x00800000;
our $ascii_hint_bits = 0x00000010;
sub import {
    $^H |= $utf8_hint_bits;
    $^H &= ~$ascii_hint_bits;
}
sub unimport {
    $^H &= ~$utf8_hint_bits;
}
1;
`

// importRow is a module M (and what else mods holds), a use of it, and the hint calls it makes, as `[no ]pragma args`;
// gap is part of the hint gap at the use, "" for none. bare is the same with no perl version given, where it differs.
type importRow struct {
	name, body, src string
	want            []string
	gap             string
	bare            *importRow
	mods            map[string]string
}

// hintGaps are the reasons of res's gaps in what an import sets.
func hintGaps(res *Result) (gaps []string) {
	for _, u := range res.Unread {
		// what the import may define, and the names of a list it reads itself, are not hints
		if !strings.Contains(u.Reason, "may define subs in its caller") && u.Reason != "the import list is computed" && !strings.Contains(u.Reason, "does not export") {
			gaps = append(gaps, u.Reason)
		}
	}
	return gaps
}

// check loads r under inc's @INC and reports hints other than r's, or a gap where it has none or without its text.
func (r importRow) check(t *testing.T, version string, inc func(dir string) INC) {
	t.Helper()
	mods := map[string]string{"utf8.pm": utf8pm}
	if r.body != "" {
		mods["M.pm"] = "package M;\nrequire feature; require strict; require warnings; require utf8;\n" + r.body + "\n1;\n"
	}
	for name, src := range r.mods {
		mods[name] = src
	}
	res := LoadINC([]byte(r.src), inc(modules(t, mods)))
	var got []string
	for _, h := range res.Hints {
		got = append(got, strings.TrimSpace(map[bool]string{false: "no "}[h.On]+h.Pragma+" "+strings.Join(h.Args, " ")))
	}
	if gaps := hintGaps(res); !slices.Equal(got, r.want) || (r.gap == "") != (len(gaps) == 0) || r.gap != "" && !strings.Contains(strings.Join(gaps, "\n"), r.gap) {
		t.Errorf("%s, perl %q: hints %q, want %q; gaps %q, want %q", r.name, version, got, r.want, gaps, r.gap)
	}
}

// checkImports checks rows with perl 5.42.0 resolved, and with no perl.
func checkImports(t *testing.T, rows []importRow) {
	t.Helper()
	for _, r := range rows {
		for _, version := range []string{"5.042000", ""} {
			if version == "" && r.bare != nil {
				r.want, r.gap = r.bare.want, r.bare.gap
			}
			r.check(t, version, func(dir string) INC { return INC{Include: []string{dir}, Version: version} })
		}
	}
}

// versionRows: tests of $], a nested experimental import and utf8.
var versionRows = []importRow{
	{name: "a modifier that holds", body: "sub import { feature->import('say') if $] >= 5.010; feature->unimport('indirect') unless $] < 5.034 }", src: "use M;\n",
		want: []string{"feature say", "no feature indirect"}, bare: &importRow{gap: "guarded by if"}},
	{name: "a modifier that does not", body: "sub import { feature->import('say') if $] < 5.010; feature->import('fc') }", src: "use M;\n",
		want: []string{"feature fc"}, bare: &importRow{want: []string{"feature fc"}, gap: "guarded by if"}},
	{name: "parentheses and an exit", body: "sub import { die 'old' if ($] < 5.010); return unless ($] > 5.01); feature->import('say') }", src: "use M;\n",
		want: []string{"feature say"}, bare: &importRow{gap: "whose die not every use takes"}},
	{name: "a return that is taken", body: "sub import { return if $] >= 5.010; feature->import('say') }", src: "use M;\n",
		bare: &importRow{gap: "whose return not every use takes"}},
	{name: "a chain", body: "sub import { if ($] < 5.010) { return } elsif ($] >= 5.018) { feature->import('fc') } else { feature->import('say') } feature->import('state') }", src: "use M;\n",
		gap: "which the loader does not decide"},
	{name: "an unless with an else", body: "sub import { unless ($] >= 5.010) { return } else { feature->import('say') } }", src: "use M;\n",
		gap: "which the loader does not decide"},
	{name: "a chain after a test not decided", body: "sub import { if ($ENV{NOPE}) { return } elsif ($] >= 5.010) { feature->import('say') } }", src: "use M;\n",
		gap: "which the loader does not decide"},
	{name: "a test not of the version alone", body: "sub import { feature->import('say') if $] >= 5.010 && !$ENV{NOPE} }", src: "use M;\n", gap: "guarded by if"},
	{name: "a list a test chooses", body: "sub import { feature->import($] < 5.010 ? 'fc' : ('say', 'state')) }", src: "use M;\n",
		want: []string{"feature say state"}, bare: &importRow{gap: "passes a computed list to feature->import"}},
	{name: "a list another test chooses", body: "sub import { feature->import($ENV{NOPE} ? 'fc' : 'say') }", src: "use M;\n", gap: "passes a computed list to feature->import"},
	{name: "a nested experimental", body: "sub import { experimental->import($_) for qw(signatures postderef) }", src: "use M;\n",
		want: []string{"feature signatures", "feature postderef_qq"}, bare: &importRow{gap: "experimental's, which is not read"}},
	{name: "a nested experimental's unimport", body: "sub import { experimental->unimport('defer') }", src: "use M;\n", gap: "an unimport"},
	{name: "a nested experimental with a computed list", body: "sub import { my @f = 'say'; experimental->import(@f) }", src: "use M;\n", gap: "experimental", bare: &importRow{gap: "experimental's, which is not read"}},
	{name: "utf8", body: "sub import { $_->import for qw(strict utf8) }", src: "use M;\n", want: []string{"strict", "utf8"}},
	{name: "utf8 itself", body: "", src: "use utf8;\nno utf8;\nBEGIN { utf8->import }\n", want: []string{"utf8"}},
}

// TestLoaderReadsVersionTests: a test of $] is decided on the resolved perl, and with none resolved is a gap.
func TestLoaderReadsVersionTests(t *testing.T) { checkImports(t, versionRows) }

// flags is a module in the shape of Mojo::Base's import, whose flags select its hint calls.
const flags = `sub import {
  my ($class, $caller) = (shift, caller);
  return unless my @flags = @_;
  $_->import for qw(strict warnings);
  feature->import(':5.16');
  while (my $flag = shift @flags) {
    if ($flag eq '-base') { push @flags, $class }
    elsif ($flag eq '-roles') { die 'roles' unless $ENV{NOPE} }
    elsif ($flag eq '-async') { M::Async->import_into($caller) }
    elsif ($flag eq '-signatures') {
      die 'no signatures' if $] < 5.020;
      feature->import($_) for qw(signatures postderef_qq);
    }
    elsif ($flag !~ /^-/) { no strict 'refs'; push @{"${caller}::ISA"}, $flag }
    elsif ($flag ne '-strict') { die "unsupported $flag" }
  }
}`

// argumentRows: what an import takes from its arguments, by shift, unshift and return unless.
var argumentRows = []importRow{
	{name: "the flags shape, no list", body: flags, src: "use M;\n"},
	{name: "the flags shape", body: flags, src: "use M '-signatures';\n", want: []string{"strict", "warnings", "feature :5.16", "feature signatures", "feature postderef_qq"},
		bare: &importRow{want: []string{"strict", "warnings", "feature :5.16"}, gap: "whose die not every use takes"}},
	{name: "the flags shape, others", body: flags, src: "use M '-base', 'Base';\n", want: []string{"strict", "warnings", "feature :5.16"}},
	{name: "the flags shape, a flag after a base", body: flags, src: "use M 'Base', -signatures;\n", want: []string{"strict", "warnings", "feature :5.16", "feature signatures", "feature postderef_qq"},
		bare: &importRow{want: []string{"strict", "warnings", "feature :5.16"}, gap: "whose die not every use takes"}},
	{name: "the flags shape, an exit's flag after", body: flags, src: "use M '-signatures', '-roles';\n", want: []string{"strict", "warnings", "feature :5.16"}, gap: "whose die not every use takes"},
	{name: "the flags shape, import_into", body: flags, src: "use M '-async';\n", want: []string{"strict", "warnings", "feature :5.16"}, gap: "by import_into"},
	{name: "a return unless", body: "sub import { my $c = shift; return unless @_; feature->import('say') }", src: "use M;\nuse M 'a';\n", want: []string{"feature say"}},
	{name: "a return unless, the class not shifted", body: "sub import { return unless @_; feature->import('say') }", src: "use M;\n", want: []string{"feature say"}},
	{name: "a return if not", body: "sub import { my $c = shift; return if not @_; feature->import('say') }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "a return unless two", body: "sub import { my ($c, $n) = (shift, shift); return unless @_; feature->import('say') }", src: "use M 'a';\nuse M 'a', 'b';\n", want: []string{"feature say"}},
	{name: "a shift that may not run", body: "sub import { my $c = shift; my $x = $ENV{NOPE} && shift; return unless @_; feature->import('say') }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "a shift in a block", body: "sub import { my $c = shift; if ($ENV{NOPE}) { my $x = shift } return unless @_; feature->import('say') }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "a push", body: "sub import { my $c = shift; push @_, 'x'; return unless @_; feature->import('say') }", src: "use M;\n", gap: "whose return not every use takes"},
	{name: "a croak for want of arguments", body: "sub import { my $c = shift; die 'none' unless @_; feature->import('say') }", src: "use M 'a';\n", gap: "whose die not every use takes"},
	{name: "a count", body: "sub import { return unless @_ > 1; feature->import('say') }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "a for with $_ in a string", body: "sub import { feature->import(\"$_\") for qw(say) }", src: "use M;\n", gap: "passes a computed list to feature->import"},
	{name: "an exit's flag and a computed list", body: "sub import { my $c = shift; while (my $f = shift) { if ($f eq '-stop') { return } } feature->import('say') }", src: "our @x; use M @x;\n", gap: "the use list is computed"},
	{name: "an exit's flag", body: "sub import { my $c = shift; while (my $f = shift) { if ($f eq '-stop') { return } } feature->import('say') }", src: "use M 'a';\n", want: []string{"feature say"}},
	{name: "an or die", body: "sub import { my $c = shift; eval \"package M; 1\" or die $@; feature->import('say') }", src: "use M;\n", want: []string{"feature say"}},
	{name: "a shift with the class's method", body: "sub new { 1 }\nsub import { my $app = shift->new(a => 1); return unless @_; feature->import('say') }", src: "use M;\nuse M 'a';\n", want: []string{"feature say"}},
	{name: "words unshift puts in front", body: "sub import { my $c = shift; unshift @_, 'x'; return unless @_; feature->import('say') }", src: "use M;\n", want: []string{"feature say"}},
}

// TestLoaderReadsArguments: which uses reach a hint call, by what the import has taken of its arguments.
func TestLoaderReadsArguments(t *testing.T) { checkImports(t, argumentRows) }

// shapeRows: each a shape an import may hold around a hint call, that perl 5.42.0 turns signatures on in or not; the
// loader gives perl's answer or a gap.
var shapeRows = []importRow{
	{name: "return on()", body: "sub on { feature->import('signatures'); }\nsub import { return on() }", src: "use M;\n", gap: "names or calls on, which may make a hint call"},
	{name: "return on() unless @_", body: "sub on { feature->import('signatures'); }\nsub import { my $c = shift; return on() unless @_; }", src: "use M;\n", gap: "names or calls on, which may make a hint call"},
	{name: "return import unless @_", body: "sub import { my $c = shift; return feature->import('signatures') unless @_; }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "s/^-// in the loop", body: "sub import { my $c = shift; return unless my @a = @_; while (my $f = shift @a) { $f =~ s/^-//; if ($f eq 'sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "s/^-// on $_", body: "sub import { my $c = shift; return unless my @a = @_; while (my $f = shift @a) { s/^-// for $f; if ($f eq 'sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "push before the loop", body: "sub import { my $c = shift; return unless my @a = @_; push @a, '-sig'; while (my $f = shift @a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M 'a';\n", gap: "not over the import's arguments"},
	{name: "push in the loop", body: "sub import { my $c = shift; return unless my @a = @_; while (my $f = shift @a) { if ($f eq '-all') { push @a, '-sig' } elsif ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-all';\n", gap: "not over the import's arguments"},
	{name: "lc $f", body: "sub import { my $c = shift; return unless my @a = @_; while (my $f = shift @a) { $f = lc $f; if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-SIG';\n", gap: "not over the import's arguments"},
	{name: "$f given to a sub", body: "sub low { $_[0] = lc $_[0] }\nsub import { my $c = shift; return unless my @a = @_; while (my $f = shift @a) { low($f); if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-SIG';\n", gap: "not over the import's arguments"},
	{name: "lc $f exit", body: "sub import { my $c = shift; return unless my @a = @_; while (my $f = shift @a) { $f = lc $f; if ($f eq '-none') { return } } feature->import('signatures'); }", src: "use M '-NONE';\n", gap: "not every use takes"},
	{name: "an option's value", body: "sub import { my $c = shift; return unless my @a = @_; while (my $f = shift @a) { if ($f eq '-with') { my $v = shift @a } elsif ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-with', '-sig';\n", gap: "not over the import's arguments"},
	{name: "on() if @a; on()", body: "sub on { feature->import('signatures'); }\nsub import { my ($c, @a) = @_; on() if @a; on() }", src: "use M;\n", want: []string{"feature signatures"}, gap: "calls a sub guarded by if"},
	{name: "on() if cond; on()", body: "sub on { feature->import('signatures'); }\nsub import { on() if $ENV{NOPE}; on() }", src: "use M;\n", want: []string{"feature signatures"}, gap: "calls a sub guarded by if"},
	{name: "map { shift }", body: "sub import { my $c = shift; my %o = map { $_ => shift } 1..1; return unless @_; feature->import('signatures'); }", src: "use M 'a', 'b';\n", gap: "not every use takes"},
	{name: "map { shift } two", body: "sub import { my $c = shift; my @o = map { shift } 1..2; return unless @_; feature->import('signatures'); }", src: "use M 'a', 'b';\n", gap: "not every use takes"},
	{name: "$INC{shift}", body: "sub import { my $c = shift; my $x = $INC{shift}; return unless @_; feature->import('signatures'); }", src: "use M 'a';\n", gap: "not every use takes"},
	{name: "$INC{shift()}", body: "sub import { my $c = shift; my $x = $INC{shift()}; return unless @_; feature->import('signatures'); }", src: "use M 'a';\n", gap: "not every use takes"},
	{name: "zap(@a)", body: "sub zap (\\@) { @{$_[0]} = () }\nsub import { my ($c, @a) = @_; zap(@a); return unless @a; feature->import('signatures'); }", src: "use M 'a';\n", gap: "not every use takes"},
	{name: "an inner my @f", body: "sub import { my ($c, @f) = @_; { my @f = @_; } return unless @f; feature->import('signatures'); }", src: "use M;\n", gap: "not every use takes"},
	{name: "an inner my @f, shifted", body: "sub import { my ($c, @f) = @_; { my @f = @_; shift @f; } return unless @f; feature->import('signatures'); }", src: "use M;\n"},
	{name: "an inner my @f, shifted, an element", body: "sub import { my ($c, @f) = @_; { my @f = @_; shift @f; } return unless @f; feature->import('signatures'); }", src: "use M 'x';\n", want: []string{"feature signatures"}},
	{name: "@_ or return", body: "sub import { my $c = shift; @_ or return; feature->import('signatures'); }", src: "use M;\n", gap: "whose return not every use takes"},
	{name: "@_ && return", body: "sub import { my $c = shift; @_ && return; feature->import('signatures'); }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "do { return }", body: "sub import { my $c = shift; do { return } unless @_; feature->import('signatures'); }", src: "use M;\n", gap: "whose return not every use takes"},
	{name: "last in a flag loop", body: "sub import { my $c = shift; return unless my @a = @_; while (my $o = shift @a) { last if $o eq 'x'; if ($o eq '-sig') { feature->import('signatures'); } } }", src: "use M 'x', '-sig';\n", gap: "not over the import's arguments"},
	{name: "next in a flag loop", body: "sub import { my $c = shift; return unless my @a = @_; while (my $o = shift @a) { next unless $o =~ /^x/; if ($o eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "last under a flag", body: "sub import { my $c = shift; return unless my @a = @_; while (my $o = shift @a) { if ($o eq '-stop') { last } elsif ($o eq '-sig') { feature->import('signatures'); } } }", src: "use M '-stop', '-sig';\n", gap: "whose last not every use takes"},
	{name: "last under a flag, then a hint", body: "sub import { my $c = shift; return unless my @a = @_; while (my $o = shift @a) { if ($o eq '-stop') { last } } feature->import('signatures'); }", src: "use M '-stop';\n", gap: "whose last not every use takes"},
	{name: "return after a flag's hint", body: "sub import { my $c = shift; return unless my @a = @_; while (my $o = shift @a) { if ($o eq '-sig') { feature->import('signatures'); } return if $o =~ /x/ } }", src: "use M 'x', '-sig';\n", gap: "whose return not every use takes"},
	{name: "$c->on", body: "sub on { feature->import('signatures'); }\nsub import { my $c = shift; $c->on }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "shift->on", body: "sub on { feature->import('signatures'); }\nsub import { shift->on }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "goto &on", body: "sub on { feature->import('signatures'); }\nsub import { goto &on }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "H::on()", body: "sub H::on { feature->import('signatures'); }\nsub import { H::on() }", src: "use M;\n", want: []string{"feature signatures"}},
	{name: "&on", body: "sub on { feature->import('signatures'); }\nsub import { &on }", src: "use M;\n", want: []string{"feature signatures"}},
	{name: "a code reference", body: "sub on { feature->import('signatures'); }\nsub import { my $f = \\&on; $f->() }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "a code reference outside", body: "sub on { feature->import('signatures'); }\nour $F = \\&on;\nsub import { $F->() }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "a computed method", body: "sub on { feature->import('signatures'); }\nsub import { my $m = join '', 'o', 'n'; M->$m }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "a pragma's computed method", body: "sub import { my $m = 'import'; feature->$m('signatures') }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "a reference to a pragma's import", body: "my $i = \\&feature::import;\nsub import { $i->('feature', 'signatures') }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "$^H read", body: "sub import { my $h = $^H; my $n = $^H & 2; if (($^H & 2)) { $n = 1 } elsif ($^H{x}) { $n = $^H{y} } my %h = %^H; }", src: "use M;\n"},
	{name: "$^H written in a string eval", body: "sub import { eval '$^H |= 0x4000000; $^H{feature_say} = 1' }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "$^H written by a reference", body: "sub import { my $h = \\$^H; $$h |= 2 }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "$^H written by an alias", body: "sub w { $_[0] |= 2 }\nsub import { w($^H) }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "$^H written by ++", body: "sub import { my $x = (++$^H & 1) }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "$^H written after a read", body: "sub import { my $x = $^H & 2; $^H{feature_say} = $x + 1; $^H |= 0x1c000000 }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "%^H written within", body: "sub import { my $x = delete $^H{y}; }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "a reference taken", body: "sub on { feature->import('signatures'); }\nour %T = (a => sub { $_[0]->() });\nsub import { no strict 'refs'; my ($c, $n) = ('main', 'M::f'); *{$c . '::f'} = \\&$n; *{$c . '::g'} = \\&{'M::f'}; }", src: "use M;\n"},
	{name: "a computed call", body: "sub on { feature->import('signatures'); }\nsub import { no strict 'refs'; my $n = 'M::on'; &$n() }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "a computed reference called", body: "sub on { feature->import('signatures'); }\nsub import { no strict 'refs'; my $n = 'M::on'; my $f = \\&$n; $f->() }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "a stored import, its name in a string", body: "sub import { no strict 'refs'; my $c = 'feature'; my $i = \\&{$c . '::import'}; $i->($c, 'signatures') }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "a lexical sub", body: "sub import { my sub on2 { feature->import('signatures'); } on2() }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "a table", body: "sub on { feature->import('signatures'); }\nour %T = (a => \\&on);\nsub import { $T{a}->() }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "import feature", body: "sub import { import feature 'signatures' }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "can('import')", body: "sub import { feature->can('import')->('feature', 'signatures') }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "on() in a list", body: "sub on { feature->import('signatures'); }\nsub import { my @x = (1, on()) }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "on() and", body: "sub on { feature->import('signatures'); }\nsub import { on() and 1 }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "a string eval", body: "sub import { eval \"feature->import('signatures'); 1\" or die $@ }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "a string eval that uses", body: "sub import { eval \"use feature 'signatures'; 1\" or die $@ }", src: "use M;\n"},
	{name: "a computed eval", body: "sub import { my $x = \"feature->import('signatures')\"; eval $x }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "s///e", body: "sub on { feature->import('signatures'); }\nsub import { my $x = 'a'; $x =~ s/a/on()/e }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "in a string", body: "sub on { feature->import('signatures'); }\nsub import { my $x = \"@{[on()]}\" }", src: "use M;\n", gap: "may make a hint call, where the loader does not follow it"},
	{name: "flag order", body: "sub import { my $c = shift; return unless my @a = @_; while (my $o = shift @a) { if ($o eq '-on') { feature->import('signatures'); } elsif ($o eq '-off') { feature->unimport('signatures') } } }", src: "use M '-off', '-on';\n", want: []string{"no feature signatures", "feature signatures"}},
	{name: "flag order, other", body: "sub import { my $c = shift; return unless my @a = @_; while (my $o = shift @a) { if ($o eq '-off') { feature->unimport('signatures') } elsif ($o eq '-on') { feature->import('signatures'); } } }", src: "use M '-on', '-off';\n", want: []string{"feature signatures", "no feature signatures"}},
	{name: "flag order, twice", body: "sub import { my $c = shift; return unless my @a = @_; while (my $o = shift @a) { if ($o eq '-off') { feature->unimport('signatures') } elsif ($o eq '-on') { feature->import('signatures'); } } }", src: "use M '-on', '-off', '-on';\n", want: []string{"feature signatures", "no feature signatures", "feature signatures"}},
	{name: "two imports", body: "no warnings;\nsub import { feature->import('signatures'); }\nsub import { strict->import }", src: "use M;\n", want: []string{"strict"}},
	{name: "two helpers", body: "no warnings;\nsub on { feature->import('signatures'); }\nsub on { strict->import }\nsub import { on() }", src: "use M;\n", want: []string{"strict"}},
	{name: "a glob over import", body: "sub import { feature->import('signatures'); }\n{ no warnings; *import = sub { }; }", src: "use M;\n", gap: "assigns *import"},
	{name: "a glob over a helper", body: "sub on { feature->import('signatures'); }\n{ no warnings; *on = sub { }; }\nsub import { on() }", src: "use M;\n", gap: "a glob assignment may replace"},
	{name: "a glob import", body: "*import = sub { feature->import('signatures'); };", src: "use M;\n", gap: "assigns *import"},
	{name: "a glob import by reference", body: "sub on { feature->import('signatures'); }\n*import = \\&on;", src: "use M;\n", gap: "assigns *import"},
	{name: "a while stops at 0", body: "sub import { my $c = shift; return unless my @a = @_; while (my $f = shift @a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M 'a', '0', '-sig';\n"},
	{name: "the first element left out", body: "sub import { my ($c, $n) = (shift, shift); while (my $o = shift) { if ($o eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n"},
	{name: "a next in a loop before", body: "sub import { for my $x (1, 2) { next if $x == 1; 1 } feature->import('signatures') }", src: "use M;\n", want: []string{"feature signatures"}},
	{name: "last to an outer loop", body: "sub import { my $c = shift; L: for my $x (1) { while (my $f = shift) { if ($f eq '-stop') { last L } } } feature->import('signatures') }", src: "use M 'a';\n", gap: "whose last not every use takes"},
	{name: "unshift of a constant", body: "use constant SIGFLAG => '-sig';\nsub import { my $c = shift; unshift @_, SIGFLAG(); while (my $f = shift) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M 'a';\n", gap: "not over the import's arguments"},
	{name: "a loop in a loop", body: "sub import { for my $x (1, 2) { feature->import('signatures') } }", src: "use M;\n", gap: "may run any number of times"},
	{name: "a loop with a call under no flag", body: "sub import { my $c = shift; while (my $f = shift) { feature->import('signatures') } }", src: "use M 'a';\n", gap: "runs once per pass of a loop"},
}

// TestLoaderReadsShapes: no shape around a hint call is read as another.
func TestLoaderReadsShapes(t *testing.T) { checkImports(t, shapeRows) }

// argumentLoopRows: the ways an import commonly takes its arguments and goes over them, with those that only look so, and what else in an import
// changes them unseen.
var argumentLoopRows = []importRow{
	{name: "a for over the arguments", body: "sub import { my $c = shift; for my $f (@_) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", want: []string{"feature signatures"}},
	{name: "a for passes a false element", body: "sub import { my $c = shift; for my $f (@_) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '0', '-sig';\n", want: []string{"feature signatures"}},
	{name: "a for, the flag not given", body: "sub import { my ($c, @a) = @_; for my $f (@a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-x';\n"},
	{name: "two fors", body: "sub import { my ($c, @a) = @_; for my $f (@a) { if ($f eq '-x') { strict->import } } for my $f (@a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", want: []string{"feature signatures"}},
	{name: "a for whose variable changes", body: "sub import { my ($c, @a) = @_; for my $f (@a) { $f =~ s/^-//; if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "a for that changes its array", body: "sub import { my ($c, @a) = @_; for my $f (@a) { $f = '-sig' } for my $f (@a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-x';\n", gap: "not over the import's arguments"},
	{name: "a for over an array since emptied", body: "sub import { my ($c, @a) = @_; @a = (); for my $f (@a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "a for over $_", body: "sub import { my $c = shift; for (@_) { if ($_ eq '-sig') { feature->import('signatures') } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "a list assignment of @_", body: "sub import { my ($c, @a) = @_; while (my $f = shift @a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", want: []string{"feature signatures"}},
	{name: "a list assignment, more scalars", body: "sub import { my ($c, $x, @a) = @_; for my $f (@a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n"},
	{name: "a list assignment, more scalars, the second", body: "sub import { my ($c, undef, @a) = @_; for my $f (@a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M 'x', '-sig';\n", want: []string{"feature signatures"}},
	{name: "a list assignment, a hash first", body: "sub import { my ($c, %h, @a) = @_; for my $f (@a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "an array of all of @_", body: "sub import { my @a = @_; for my $f (@a) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", want: []string{"feature signatures"}},
	{name: "a count is no class", body: "sub import { my $c = @_; while (my $f = shift) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "a shift alone", body: "sub import { shift; while (my $f = shift) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", want: []string{"feature signatures"}},
	{name: "two shifts alone", body: "sub import { shift; shift(@_); while (my $f = shift) { if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n"},
	{name: "the string first", body: "sub import { my $c = shift; while (my $f = shift) { if ('-sig' eq $f) { feature->import('signatures'); } } }", src: "use M '-sig';\n", want: []string{"feature signatures"}},
	{name: "a next at the end of a branch", body: "sub import { my ($c, @a) = @_; for my $f (@a) { if ($f eq '-sig') { feature->import('signatures'); next } die if $f eq 'z' } }", src: "use M '-sig';\n", want: []string{"feature signatures"}},
	{name: "a next before the test", body: "sub import { my ($c, @a) = @_; for my $f (@a) { if ($f eq '-sig') { next } if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "after a next for it"},
	{name: "a next in a bare block", body: "sub import { my ($c, @a) = @_; for my $f (@a) { if ($f eq '-sig') { { next } feature->import('signatures') } } }", src: "use M '-sig';\n", gap: "whose next not every use takes"},
	{name: "a last before the test", body: "sub import { my ($c, @a) = @_; for my $f (@a) { last; if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "a last under a flag", body: "sub import { my ($c, @a) = @_; for my $f (@a) { if ($f eq '-x') { last } if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-x', '-sig';\n", gap: "whose last not every use takes"},
	{name: "a next in a loop's loop", body: "sub import { for my $x (1) { for my $y (1) { next if $y } next if $x } feature->import('signatures') }", src: "use M;\n", want: []string{"feature signatures"}},
	{name: "a last of an outer loop", body: "sub import { L: for my $x (1) { for my $y (1) { last L if $y } } feature->import('signatures') }", src: "use M;\n", gap: "whose last not every use takes"},
	{name: "the flag changed in a test", body: "sub import { my $c = shift; while (my $f = shift) { if ($f =~ s/^-//) { 1 } if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "the flag assigned in a test", body: "sub import { my $c = shift; while (my $f = shift) { if ($f = 'q') { 1 } if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "the flag changed in a loop", body: "sub import { my $c = shift; while (my $f = shift) { for (1) { $f = 'q' } if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", gap: "not over the import's arguments"},
	{name: "the flag tested alone", body: "sub import { my $c = shift; while (my $f = shift) { if ($f) { 1 } if (!$f) { 1 } if ($f eq '-sig') { feature->import('signatures'); } } }", src: "use M '-sig';\n", want: []string{"feature signatures"}},
	{name: "a shift in a three-token test", body: "sub import { my $c = shift; if (shift eq 'a') { 1 } return unless @_; feature->import('signatures') }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "a write to $^H in a test", body: "sub import { if ($^H |= 2) { 1 } }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "a sub called in a test", body: "sub on { feature->import('signatures') }\nsub import { if (on()) { 1 } }", src: "use M;\n", gap: "names or calls on"},
	{name: "a method called in a test", body: "sub on { feature->import('signatures') }\nsub import { if (__PACKAGE__->on) { 1 } }", src: "use M;\n", gap: "names or calls on"},
	{name: "a forward declaration after", body: "sub import { feature->import('signatures') }\nsub import;", src: "use M;\n", want: []string{"feature signatures"}},
	{name: "a forward declaration of a helper after", body: "sub on { feature->import('signatures') }\nsub on;\nsub import { on() }", src: "use M;\n", want: []string{"feature signatures"}},
	{name: "CORE::shift", body: "sub import { my $x = CORE::shift; return unless @_; feature->import('signatures') }", src: "use M;\n", gap: "whose return not every use takes"},
	{name: "@::_ emptied", body: "sub import { my $c = shift; @::_ = (); return unless @_; feature->import('signatures') }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "@main::_ emptied", body: "sub import { my $c = shift; @main::_ = (); return unless @_; feature->import('signatures') }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "@{'_'} emptied", body: "sub import { my $c = shift; no strict 'refs'; @{'_'} = (); return unless @_; feature->import('signatures') }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "undef *_", body: "sub import { my $c = shift; undef *_; return unless @_; feature->import('signatures') }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "*_ assigned", body: "sub import { my $c = shift; no warnings; *_ = []; return unless @_; feature->import('signatures') }", src: "use M 'a';\n", gap: "whose return not every use takes"},
	{name: "a shift in a hint call's list", body: "sub import { my $c = shift; feature->import(shift) }", src: "use M 'signatures';\n", gap: "passes a computed list"},
	{name: "a constant in a hint call's list", body: "use constant SGN => 'signatures';\nsub import { feature->import(SGN) }", src: "use M;\n", gap: "feature->import"},
	{name: "a word before =>", body: "sub import { my $c = shift; while (my $f = shift) { if ($f eq 'sig') { feature->import('signatures') } } }", src: "use M sig => 'x';\n", want: []string{"feature signatures"}},
	{name: "a constant in the use list", body: "sub import { my $c = shift; while (my $f = shift) {  if ($f eq '-sig') { feature->import('signatures') } } }", src: "use constant SGN => '-sig'; use M SGN;\n", gap: "the use list is computed"},
	{name: "__PACKAGE__ in the use list", body: "sub import { my $c = shift; while (my $f = shift) { if ($f eq 'main') { feature->import('signatures') } } }", src: "use M __PACKAGE__;\n", gap: "the use list is computed"},
	{name: "a constant unshifted", body: "use constant FLAG => '-sig';\nsub import { my $c = shift; unshift @_, 'x', FLAG; while (my $f = shift) { if ($f eq '-sig') { feature->import('signatures') } } }", src: "use M;\n", gap: "not over the import's arguments"},
	{name: "an escape in qq", body: "sub import { feature->import(qq(signatur\\x65s)) }", src: "use M;\n", gap: "passes a computed list"},
	{name: "an escape in a flag's test", body: "sub import { my $c = shift; while (my $f = shift) { if ($f eq qq(-s\\x69g)) { feature->import('signatures') } } }", src: "use M '-sig';\n", gap: "which the loader does not decide"},
	{name: "an octal version", body: "sub import { feature->import('signatures') if $] < 05.010 }", src: "use M;\n", gap: "guarded by if"},
	{name: "the flag changed in unless", body: "sub import { my $c = shift; while (my $f = shift) { unless ($f =~ tr/x/-/) { 1 } if ($f eq '-sig') { feature->import('signatures') } } }", src: "use M 'xsig';\n", gap: "not over the import's arguments"},
	{name: "the flag changed under a for modifier", body: "sub import { my $c = shift; while (my $f = shift) { s/^x/-/ for $f; if ($f eq '-sig') { feature->import('signatures') } } }", src: "use M 'xsig';\n", gap: "not over the import's arguments"},
	{name: "the flag changed in a for", body: "sub import { my $c = shift; while (my $f = shift) { for ($f) { s/^x/-/ } if ($f eq '-sig') { feature->import('signatures') } } }", src: "use M 'xsig';\n", gap: "not over the import's arguments"},
	{name: "the flag changed in a while's test", body: "sub import { my $c = shift; while (my $f = shift) { while ($f =~ s/^x/-/) { } if ($f eq '-sig') { feature->import('signatures') } } }", src: "use M 'xsig';\n", gap: "not over the import's arguments"},
	{name: "the class pushed and tested", body: "sub import { my $c = shift; return unless my @a = @_; while (my $f = shift @a) { if ($f eq '-b') { push @a, $c } elsif ($f eq 'M') { feature->import('signatures') } } }", src: "use M '-b';\n", gap: "not over the import's arguments"},
	{name: "import in a heredoc that only names it", body: "sub import { my $x = <<\"E\";\nfeature->import\nE\nfeature->import('signatures') }", src: "use M;\n", want: []string{"feature signatures"}},
	{name: "&name(...)", body: "sub on { feature->import('signatures') }\nsub import { &on() }", src: "use M;\n", want: []string{"feature signatures"}},
}

// TestLoaderReadsArgumentLoops: a list assignment of @_, a shift alone and a for over the arguments are read.
func TestLoaderReadsArgumentLoops(t *testing.T) { checkImports(t, argumentLoopRows) }

// leftOutRows: shapes that are not read, a gap each. perl 5.42.0 turns signatures on in every one.
var leftOutRows = []importRow{
	{name: "a call if @a", body: "sub import { my $c = shift; feature->import('signatures') if @_ }", src: "use M 'a';\n", gap: "guarded by if"},
	{name: "a block under $]", body: "sub import { if ($] >= 5.010) { feature->import('signatures') } }", src: "use M;\n", gap: "which the loader does not decide"},
}

// TestLoaderLeavesOutUnneededShapes: a call under a condition on the arguments or a block under one on the version is a
// gap.
func TestLoaderLeavesOutUnneededShapes(t *testing.T) { checkImports(t, leftOutRows) }

// sourceRows are of TestLoaderKeepsSourceTags.
var sourceRows = []importRow{
	{name: "an import", body: "sub import { feature->import('signatures') }", src: "use M;\n", want: []string{"feature signatures"}},
	{name: "an unimport", body: "sub import { }\nsub unimport { feature->unimport('signatures'); strict->unimport }", src: "no M;\n", want: []string{"no feature signatures", "no strict"}},
	{name: "a no with an empty list", body: "sub import { }\nsub unimport { feature->unimport('signatures') }", src: "no M ();\n"},
	{name: "an unimport guarded", body: "sub import { }\nsub unimport { strict->unimport if $ENV{NOPE} }", src: "no M;\n", gap: "guarded by if"},
	{name: "top level", body: "sub import { }\nfeature->import('signatures');", src: "use M ();\n", want: []string{"feature signatures"}},
	{name: "top level, twice", body: "sub import { }\nfeature->import('signatures');", src: "use M; no feature; use M;\n", want: []string{"feature signatures"}},
	{name: "a lexical export", body: "sub foo ($) { 1 }\nsub import { builtin::export_lexically(foo => \\&foo) }", src: "use M;\n", want: []string{"lexical foo ($)"}},
	{name: "another module's export_lexically", body: "sub foo ($) { 1 }\nBEGIN { package Oth; sub export_lexically { 1 } }\nsub import { Oth::export_lexically(foo => \\&foo) }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "a lexical export by the builtin's bare name", body: "use builtin 'export_lexically';\nno warnings;\nsub foo ($) { 1 }\nsub import { export_lexically(foo => \\&foo) }", src: "use M;\n", want: []string{"lexical foo ($)"}},
	{name: "a lexical export under a flag", body: "sub foo ($) { 1 }\nsub import { my $c = shift; for my $f (@_) { if ($f eq '-x') { builtin::export_lexically(foo => \\&foo) } } }", src: "use M '-x';\n", want: []string{"lexical foo ($)"}},
	{name: "a lexical export, its flag not given", body: "sub foo ($) { 1 }\nsub import { my $c = shift; for my $f (@_) { if ($f eq '-x') { builtin::export_lexically(foo => \\&foo) } } }", src: "use M '-y';\n"},
	{name: "a lexical export of a computed value", body: "sub foo ($) { 1 }\nsub import { builtin::export_lexically(foo => do { feature->import('signatures'); \\&foo }) }", src: "use M;\n", want: []string{"lexical foo "}, gap: "its prototype is not read"},
	{name: "a lexical export with no name", body: "sub foo ($) { 1 }\nsub import { builtin::export_lexically('' => \\&foo) }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "a lexical export of a computed name", body: "sub foo ($) { 1 }\nmy $n = 'foo';\nsub import { builtin::export_lexically($n => \\&foo) }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "a lexical export after an exit", body: "sub foo ($) { 1 }\nsub import { return if @_ > 1; builtin::export_lexically(foo => \\&foo) }", src: "use M;\n", gap: "whose return not every use takes"},
}

// TestLoaderKeepsSourceTags: behind a .tpm that declares an import and no :hint, the source's unimport, its top level
// and its lexical exports reach the caller as they do with no .tpm.
func TestLoaderKeepsSourceTags(t *testing.T) {
	decl := func(name string) ([]byte, bool) {
		return []byte("package M;\nsub import (Str $class: List @args) Void;\n"), name == "M"
	}
	for _, r := range sourceRows {
		dir := modules(t, map[string]string{"M.pm": "package M;\nrequire feature; require strict;\n" + r.body + "\n1;\n"})
		res := newSession(INC{Include: []string{dir}, Version: "5.042000"}, decl).load([]byte(r.src))
		var got []string
		for _, h := range res.Hints {
			got = append(got, strings.TrimSpace(map[bool]string{false: "no "}[h.On]+h.Pragma+" "+strings.Join(h.Args, " ")))
		}
		for _, d := range res.Decls {
			if d.Lexical {
				got = append(got, "lexical "+d.Name+" "+d.Prototype)
			}
		}
		if gaps := hintGaps(res); !slices.Equal(got, r.want) || (r.gap == "") != (len(gaps) == 0) || r.gap != "" && !strings.Contains(strings.Join(gaps, "\n"), r.gap) {
			t.Errorf("%s: hints %q, want %q; gaps %q, want %q", r.name, got, r.want, gaps, r.gap)
		}
	}
}

// TestLoaderExporterSetsNoHints: perl's own Exporter, found or not, leaves nothing unread; one found in a directory perl
// searches before its default ones is read as any module is.
func TestLoaderExporterSetsNoHints(t *testing.T) {
	// what the loader does not read in full, as it does not perl's own
	own := modules(t, map[string]string{"Exporter.pm": "package Exporter;\nsub import { my $f = shift; feature->import($f) }\n1;\n"})
	for what, c := range map[string]struct {
		inc INC
		src string
		gap bool
	}{
		"no perl":        {inc: INC{}},
		"not found":      {inc: INC{Include: []string{t.TempDir()}, Default: []string{t.TempDir()}, Known: true}},
		"perl's own":     {inc: INC{Default: []string{own}, Known: true}},
		"under -I":       {inc: INC{Include: []string{own}, Known: true}, gap: true},
		"under PERL5LIB": {inc: INC{PERL5LIB: []string{own}, Default: []string{t.TempDir()}, Known: true}, gap: true},
		"under use lib":  {inc: INC{Default: []string{t.TempDir()}}, src: "use lib '" + own + "'; ", gap: true},
	} {
		if got := hintGaps(LoadINC([]byte(c.src+"use Exporter; use Exporter 'import';\n"), c.inc)); (len(got) > 0) != c.gap {
			t.Errorf("%s: gaps %q, want some %v", what, got, c.gap)
		}
	}
}

// elsewhereRows: an import that runs another file's code by a name it gives, where perl 5.42.0 turns signatures on in
// every row with a gap.
var elsewhereRows = []importRow{
	{name: "a qualified call", body: "require On;\nsub import { On::on() }", src: "use M;\n", gap: "names or calls On's on, which may"},
	{name: "a qualified call with &", body: "require On;\nsub import { &On::on }", src: "use M;\n", gap: "names or calls On's on, which may"},
	{name: "a call through a sub of its file", body: "require On;\nsub import { On::through() }", src: "use M;\n", gap: "names or calls On's through, which may"},
	{name: "a class's method", body: "require On;\nsub import { On->on }", src: "use M;\n", gap: "names or calls On's on, which may"},
	{name: "an imported sub", body: "use On 'on';\nsub import { on() }", src: "use M;\n", gap: "names or calls On's on, which may"},
	{name: "an imported sub, no parentheses", body: "use On 'on';\nsub import { on }", src: "use M;\n", gap: "names or calls On's on, which may"},
	{name: "a sub's sub", body: "require On;\nsub f { On::on() }\nsub import { f() }", src: "use M;\n", gap: "names or calls On's on, which may"},
	{name: "a reference to one", body: "require On;\nsub import { my $f = \\&On::on; $f->() }", src: "use M;\n", gap: "names or calls On's on, which may"},
	{name: "require", body: "sub import { require Top }", src: "use M;\n", gap: "requires Top, which may"},
	{name: "require under a flag not given", body: "sub import { while (my $f = shift) { if ($f eq '-top') { require Top } } }", src: "use M '-x';\n"},
	{name: "require of what is loaded", body: "use Top;\nsub import { require Top }", src: "use M;\n"},
	{name: "an import another module exports", body: "use Gives 'import';", src: "use M;\n", gap: "M's import is one Gives gives it"},
	{name: "an import another file defines", body: "use Gives ();", src: "use M;\n", gap: "M's import is one Gives gives it", mods: map[string]string{
		"Gives.pm": "package Gives;\nrequire feature;\nsub M::import { feature->import('signatures') }\n1;\n"}},
	{name: "Exporter's import imported", body: "use Exporter 'import';\nour @EXPORT_OK = 'f';", src: "use M;\n"},
	{name: "a module refused", body: "sub import { Bad::on() }", src: "use M;\n", gap: "names or calls Bad's on, which may"},
	{name: "a module refused that names no hint", body: "sub import { Quiet::on() }", src: "use M;\n"},
	{name: "a sub its BEGIN assigns", body: "sub off { 1 }\nBEGIN { *f = \\&off }\nsub import { f() }", src: "use M;\n"},
	{name: "a hint sub its BEGIN assigns", body: "require On;\nBEGIN { *f = \\&On::on }\nsub import { f() }", src: "use M;\n", gap: "names or calls On's on, which may"},
	{name: "a hint sub a glob assigns", body: "require On;\n*f = \\&On::on;\nsub import { f() }", src: "use M;\n", gap: "names or calls On's on, which may"},
	{name: "an imported sub a glob may replace", body: "use On 'on';\nBEGIN { *on = sub { 1 } if $ENV{NOPE} }\nsub import { on() }", src: "use M;\n", gap: "names or calls On's on, which may"},
	{name: "a module refused with a block eval", body: "sub import { Tries::on() }", src: "use M;\n"},
	{name: "a module refused with a string eval", body: "sub import { Evals::on() }", src: "use M;\n", gap: "names or calls Evals's on, which may"},
	{name: "a module not found", body: "sub import { Gone::on() if $ENV{NOPE} }", src: "use M;\n", gap: "names or calls Gone's on, which may"},
	{name: "subs that make none", body: "use On 'off';\nsub import { off(); On::off(); On->off; require On; require strict; feature->import('say') }", src: "use M;\n", want: []string{"feature say"}},
	{name: "a glob named by a string over import", body: "BEGIN { no strict 'refs'; *{'import'} = sub { feature->import('signatures') } }", src: "use M;\n", gap: "a computed glob"},
	{name: "a glob named by a string over import, at the top", body: "no strict 'refs'; no warnings; sub import { 1 }\n*{'import'} = sub { feature->import('signatures') };", src: "use M;\n", gap: "a glob assignment not read"},
	{name: "a glob named by a string over a helper", body: "require On;\nBEGIN { require On; no strict 'refs'; *{'setup'} = \\&On::on }\nsub import { setup() }", src: "use M;\n", gap: "a computed glob"},
	{name: "a glob named by a string over a helper, at the top", body: "require On;\nno strict 'refs'; no warnings; sub setup { 1 }\n*{'setup'} = \\&On::on;\nsub import { setup() }", src: "use M;\n", gap: "a glob assignment not read"},
	{name: "require of a file", body: "sub import { require 'Top.pm' }", src: "use M;\n", gap: "requires a file, whose top level"},
	{name: "an unqualified class a sub shadows", body: "use Base ();\nsub Base { 'strict' }\nsub import { Base->import }", src: "use M;\n", gap: "whatever the sub Base returns"},
	{name: "an unqualified class a glob shadows", body: "use Base ();\nBEGIN { *Base = sub { 'strict' } }\nsub import { Base->import }", src: "use M;\n", gap: "whatever the sub Base returns"},
	{name: "an unqualified class after an unread load", body: "BEGIN { my $n = 'M::Base'; no strict 'refs'; *$n = sub { 'strict' } }\nuse Base ();\nsub import { Base->import }", src: "use M;\n", want: []string{"feature say"}, gap: "reads Base as the class"},
	{name: "an unqualified class after a computed constant name", body: "my $n; BEGIN { $n = 'Base' }\nuse constant $n => 'strict';\nuse Base ();\nsub import { Base->import }", src: "use M;\n", want: []string{"feature say"}, gap: "reads Base as the class, and what is not read before it may declare a sub of that name: constant: use constant computes a name"},
	{name: "an imported sub beside a computed constant name", body: "use Beside 'on';\nsub import { on() }", src: "use M;\n", gap: "names or calls Beside's on, which may"},
	{name: "require of a file, in parentheses", body: "sub import { require('Top.pm') }", src: "use M;\n", gap: "requires a file, whose top level"},
	{name: "require of a word in parentheses", body: "sub import { require(Top) }", src: "use M;\n", gap: "requires a file, whose top level"},
	{name: "require of a file, more after it", body: "sub import { require(\"Top.pm\") || 1 }", src: "use M;\n", gap: "requires a file, whose top level"},
	{name: "require of a name put together", body: "sub import { require 'T'.'op.pm' }", src: "use M;\n", gap: "requires a file, whose top level"},
	{name: "CORE::require", body: "sub import { CORE::require Top }", src: "use M;\n", gap: "requires Top, which may"},
	{name: "a class written ::feature", body: "sub import { ::feature->import('signatures') }", src: "use M;\n", gap: "reads more than one way"},
}

// TestLoaderMarksCallsElsewhere: a hint call in another file is not followed, and is a gap where the code names it. Bad
// and Quiet stand for modules the chart refuses.
func TestLoaderMarksCallsElsewhere(t *testing.T) {
	for i := range elsewhereRows {
		if elsewhereRows[i].mods != nil {
			continue
		}
		elsewhereRows[i].mods = map[string]string{
			"Gives.pm":  "package Gives;\nrequire Exporter; require feature;\nour @EXPORT_OK = 'import';\nsub import { goto &Exporter::import if $_[1]; feature->import('signatures') }\n1;\n",
			"Beside.pm": "package Beside;\nrequire Exporter; require feature;\nour @ISA = 'Exporter'; our @EXPORT_OK = 'on';\nmy $n; BEGIN { $n = 'X' }\nuse constant $n => 1;\nsub on { feature->import('signatures') }\n1;\n",
			"Base.pm":   "package Base;\nrequire feature;\nsub import { feature->import('say') }\n1;\n",
			"On.pm":     "package On;\nrequire Exporter; require feature;\nour @ISA = 'Exporter'; our @EXPORT_OK = ('on', 'off');\nsub on { feature->import('signatures') }\nsub through { on() }\nsub off { 1 }\n1;\n",
			"Bad.pm":    "package Bad;\nrequire feature;\nsub on { feature->import('signatures') }\n1 +* ;\n",
			"Quiet.pm":  "package Quiet;\nsub on { 1 +* }\n1;\n",
			"Tries.pm":  "package Tries;\nsub on { eval { 1 +* } }\n1;\n",
			"Evals.pm":  "package Evals;\nsub on { eval $_[0]; 1 +* }\n1;\n",
			"Top.pm":    "package Top;\nrequire feature;\nfeature->import('signatures');\n1;\n"}
	}
	for i := range mutantRows {
		mutantRows[i].mods = elsewhereRows[0].mods
	}
	checkImports(t, elsewhereRows)
	checkImports(t, mutantRows)
}

// mutantRows: each fails under a change to hints.go that no other row notices.
var mutantRows = []importRow{
	{name: "the string first, under unless", body: "sub import { my ($c, @a) = @_; for my $f (@a) { unless ('-say' eq $f) { feature->import('fc') } } }", src: "use M '-say';\n", gap: "which the loader does not decide"},
	{name: "a flag's test after one of another variable", body: "sub import { my ($c, @a) = @_; for my $f (@a) { if ($f eq '-x') { 1 } elsif ($c eq 'M') { 1 } elsif ($f eq '-say') { feature->import('say') } } }", src: "use M '-say';\n", gap: "which the loader does not decide"},
	{name: "a for over $_ that changes the array of a later one", body: "sub import { my @a = @_; local $_; for (@a) { s/^x/-/ } for my $f (@a) { if ($f eq '-say') { feature->import('say') } if ($f eq '-fc') { feature->import('fc') } } }", src: "use M 'xsay';\n", gap: "not over the import's arguments"},
	{name: "an export_lexically of the module's own", body: "no warnings;\nsub q1 ($) { 1 }\nsub export_lexically { feature->import('say') }\nsub import { { use builtin 'export_lexically'; } export_lexically(q1 => \\&q1); }", src: "use M;\n", gap: "calls a sub in a statement that reads more than one way"},
	{name: "a glob named alone", body: "no warnings;\nsub on { feature->import('say') }\nsub import { *on; }", src: "use M;\n"},
	{name: "a write to ${^WARNING_BITS}", body: "sub import { ${^WARNING_BITS} = 'U' x 20; }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "require of a call", body: "sub import { require join('', 'Top', '.pm'); }", src: "use M;\n", gap: "requires a file, whose top level"},
	{name: "an export_lexically a glob gives", body: "sub q1 ($) { 1 }\nuse builtin ();\nBEGIN { no warnings; *export_lexically = \\&builtin::export_lexically }\nsub import { export_lexically(q1 => \\&q1); }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "unshift with =>", body: "sub import { my ($c, @a) = @_; unshift @a => '-say'; for my $f (@a) { if ($f eq '-say') { feature->import('say') } } }", src: "use M;\n", gap: "not over the import's arguments"},
	{name: "Exporter's import by can", body: "require Exporter;\nsub import { Exporter->can('import')->('feature'); }", src: "use M;\n"},
	{name: "a pragma's other method", body: "sub import { strict->VERSION; }", src: "use M;\n"},
	{name: "a method of what pop gives", body: "sub import { my $z = pop->can('on'); }", src: "use M;\n"},
}

// base is what the goto rows hand their @_ to: it reads its list's flags.
const gotoBase = "package Base;\nrequire feature;\nsub import { my $c = shift; return unless my @f = @_; feature->import('say'); while (my $f = shift @f) { if ($f eq '-fc') { feature->import('fc') } } }\n1;\n"

// gotoRows: a goto hands another module's import the @_ it is reached with.
var gotoRows = []importRow{
	{name: "goto, @_ as it came", body: "use Base ();\nsub import { goto &Base::import }", src: "use M '-fc';\n", want: []string{"feature say", "feature fc"}},
	{name: "goto, nothing given", body: "use Base ();\nsub import { goto &Base::import }", src: "use M;\n"},
	{name: "goto after shift and unshift", body: "use Base ();\nsub import { my $app = shift->can('x'); my $g = sub { shift->() }; unshift @_, 'Base', '-strict'; goto &Base::import; }", src: "use M '-fc';\n", want: []string{"feature say", "feature fc"}},
	{name: "goto after shift and unshift, nothing given", body: "use Base ();\nsub import { my $app = shift; unshift @_, 'Base', '-strict'; goto &Base::import }", src: "use M;\n", want: []string{"feature say"}},
	{name: "goto after an unshift in parentheses", body: "use Base ();\nsub import { my $app = shift; unshift(@_, 'Base', '-strict'); goto &Base::import }", src: "use M;\n", gap: "the use list is computed"},
	{name: "goto Exporter's", body: "require Exporter;\nour @EXPORT_OK = 'f';\nsub import { goto &Exporter::import if $ENV{NOPE}; goto &Exporter::import }", src: "use M;\n"},
	{name: "goto after shift, an element the class", body: "use Base ();\nsub import { my $c = shift; goto &Base::import }", src: "use M '-fc';\n"},
	{name: "goto after two shifts of what unshift put", body: "use Base ();\nsub import { unshift @_, 'x', 'y'; my $x = shift; my $y = shift; goto &Base::import }", src: "use M '-fc';\n", want: []string{"feature say", "feature fc"}},
	{name: "goto after a computed unshift", body: "use Base ();\nour $x = 'Base';\nsub import { my $c = shift; unshift @_, $x; goto &Base::import }", src: "use M '-fc';\n", gap: "the use list is computed"},
	{name: "goto after an element assigned", body: "use Base ();\nsub import { my $c = shift; unshift @_, 'a', 'b'; $_[1] = '-fc'; goto &Base::import }", src: "use M 'a';\n", gap: "the use list is computed"},
	{name: "goto after an element read", body: "use Base ();\nsub import { my $x = $_[1] == 1; goto &Base::import }", src: "use M '-fc';\n", gap: "the use list is computed"},
	{name: "goto after a string eval", body: "use Base ();\nsub import { eval 'shift @_; shift @_'; goto &Base::import }", src: "use M '-fc';\n", gap: "the use list is computed"},
	{name: "goto by a reference", body: "use Base ();\nsub import { goto &{\\&Base::import} }", src: "use M '-fc';\n", gap: "makes a hint call the loader does not read"},
	{name: "goto by can", body: "use Base ();\nsub import { goto Base->can('import') }", src: "use M '-fc';\n", gap: "makes a hint call the loader does not read"},
	{name: "an import called as a sub", body: "use Base ();\nsub import { Base::import('Base', '-fc') }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "an import called with &", body: "use Base ();\nsub import { &Base::import }", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "an import returned", body: "use Base ();\nsub import { return $_[0]->SUPER::import('-fc') }\nour @ISA = 'Base';", src: "use M;\n", gap: "makes a hint call the loader does not read"},
	{name: "Exporter's import", body: "require Exporter;\nour @EXPORT_OK = 'f';\nsub import { my $c = shift; local $Exporter::ExportLevel = 1; $c->Exporter::import(@_); feature->import('say') }", src: "use M;\n", want: []string{"feature say"}},
	{name: "goto with a computed list", body: "use Base ();\nsub import { goto &Base::import }", src: "my @x; use M @x;\n", gap: "the use list is computed"},
	{name: "goto that is guarded", body: "use Base ();\nsub import { goto &Base::import if $ENV{NOPE}; feature->import('state') }", src: "use M 'a';\n", gap: "a goto guarded by if"},
}

// TestLoaderFollowsGoto: `goto &X::import` passes X's import the @_ left by shift and unshift.
func TestLoaderFollowsGoto(t *testing.T) {
	for i := range gotoRows {
		gotoRows[i].mods = map[string]string{"Base.pm": gotoBase}
	}
	checkImports(t, gotoRows)
}

// TestLoaderReadsSourceForHints: a .tpm that declares an import and no :hint has its hints read from the module's
// source on @INC (perigrin, 2026-12-23: "Read the source (Recommended)"). The .tpm says what the module exports and
// defines, and nothing else of the source is reported; a source missing, refused or with no import of its own is a gap.
func TestLoaderReadsSourceForHints(t *testing.T) {
	decl := func(name string) ([]byte, bool) {
		if name == "Lite" || name == "Other" {
			return []byte("package " + name + ";\nsub import (Str $class: List @args) Void;\nsub get :export;\n"), true
		}
		return nil, false
	}
	load := func(src string, mods map[string]string) *Result {
		mods["Base.pm"] = gotoBase
		return newSession(INC{Include: []string{modules(t, mods)}, Version: "5.042000"}, decl).load([]byte(src))
	}
	lite := "package Lite;\nuse Base ();\nuse Gone;\nour @EXPORT = 'wrong';\nsub wrong { 1 }\nsub import { my $c = shift; unshift @_, 'Base', '-strict'; goto &Base::import }\n1;\n"
	res := load("use Lite '-fc';\nsub f { 1 }\n", map[string]string{"Lite.pm": lite})
	wantHints(t, res, "Lite: feature say @15", "Lite: feature fc @15")
	if len(hintGaps(res)) != 0 || len(res.Refused) != 0 || !slices.Equal(res.Loaded, []string{"Lite"}) {
		t.Errorf("unread %+v, refused %+v, loaded %v; want Lite alone, from its .tpm", res.Unread, res.Refused, res.Loaded)
	}
	names := func(ds []Decl) (out []string) {
		for _, d := range ds {
			out = append(out, d.Name)
		}
		return out
	}
	if !slices.Contains(names(res.Decls), "get") || slices.Contains(names(res.Decls), "wrong") || slices.Contains(names(res.Defined), "Lite::wrong") {
		t.Errorf("decls %v, defined %v; want get and no wrong", names(res.Decls), names(res.Defined))
	}
	noGap(t, load("use Lite ();\n", map[string]string{}), "no :hint")
	// another module's import reaching it, and it another .tpm's
	res = load("use Out;\n", map[string]string{"Lite.pm": "package Lite;\nuse Other ();\nsub import { Other->import('-fc') }\n1;\n",
		"Other.pm": strings.Replace(gotoBase, "package Base", "package Other", 1), "Out.pm": "package Out;\nuse Lite ();\nsub import { Lite->import }\n1;\n"})
	wantHints(t, res, "Out: feature say @8", "Out: feature fc @8")
	for want, mods := range map[string]map[string]string{
		"not found":                       {},
		"the chart refuses Lite":          {"Lite.pm": "package Lite;\nsub import { 1 +* }\n1;\n"},
		"declares no sub import":          {"Lite.pm": "package Lite;\nour @ISA = 'Base';\n1;\n"},
		"under the condition at line 3":   {"Lite.pm": "package Lite;\nrequire feature;\nsub import { if ($ENV{NOPE}) { feature->import('say') } }\n1;\n"},
		"whose croak not every use takes": {"Lite.pm": "package Lite;\nrequire feature;\nsub import { croak('x') if $ENV{NOPE}; feature->import('say') }\n1;\n"},
	} {
		res := load("use Lite;\n", mods)
		wantHints(t, res)
		wantGap(t, res, "Lite", want)
	}
	// a module is read once, on @INC as it stands at its use
	a, b := modules(t, map[string]string{"Lite.pm": "package Lite;\nrequire feature;\nsub import { feature->import('say') }\n1;\n"}), modules(t, map[string]string{"Lite.pm": "package Lite;\nrequire feature;\nsub import { feature->import('fc') }\n1;\n"})
	res = newSession(INC{Include: []string{a}}, decl).load([]byte("use Lite;\nuse lib '" + b + "';\nuse Lite;\n"))
	if len(res.Hints) != 2 || res.Hints[0].Args[0] != "say" || res.Hints[1].Args[0] != "say" {
		t.Errorf("hints %+v, want say twice", res.Hints)
	}
}

// TestCommonFeatureModules: small modules in the shapes of the imports of Mojo::Base 9.55, ojo, Dist::Zilla::Pragmas
// and Mojolicious::Lite, the last behind a .tpm with no :hint, are read with no gap at the `use`, and a file using them
// is accepted or refused as perl 5.42.0 does with the same modules.
func TestCommonFeatureModules(t *testing.T) {
	dir := modules(t, map[string]string{
		"utf8.pm": utf8pm,
		"MyBase.pm": `package MyBase;
use strict; use warnings; use utf8; use feature ':5.16';
use experimental ();
sub import {
  my ($class, $caller) = (shift, caller);
  return unless my @flags = @_;
  $_->import for qw(strict warnings utf8);
  feature->import(':5.16');
  while (my $flag = shift @flags) {
    if ($flag eq '-base') { push @flags, $class }
    elsif ($flag eq '-signatures') {
      die 'no signatures' if $] < 5.020;
      experimental->import($_) for qw(signatures postderef_qq);
    }
  }
}
1;
`,
		"My/Lite.pm": `package My::Lite;
use MyBase ();
sub import {
  my $caller = caller;
  my $app = shift->new(name => $caller);
  for my $name (qw(get post)) { no strict 'refs'; *{"${caller}::$name"} = sub { $app->$name(@_) } }
  unshift @_, 'MyBase', '-strict';
  goto &MyBase::import;
}
sub new { bless {}, shift }
1;
`,
		"MyOjo.pm": `package MyOjo;
use MyBase -strict;
sub import {
  my $caller = caller;
  eval "package $caller; 1" or die $@;
  MyBase->import(-strict, $] < 5.020 ? () : (-signatures));
  my $ua = $caller->can('ua');
}
1;
`,
		"My/Pragmas.pm": `package My::Pragmas;
use strict (); use warnings; use utf8;
use experimental qw(signatures);
sub import {
  strict->import; warnings->import; utf8->import;
  feature->unimport(':all'); feature->import(':5.20'); feature->unimport('switch');
  experimental->import(qw(
    lexical_subs
    postderef
    signatures
  ));
  feature->unimport('multidimensional') if $] >= 5.034;
}
1;
`,
	})
	base := []string{"strict", "warnings", "utf8", "feature :5.16"}
	signatures := []string{"feature signatures", "feature postderef_qq"}
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for src, want := range map[string][]string{
		"use MyBase;\n":               nil,
		"use MyBase -strict;\n":       base,
		"use MyBase -base;\n":         base,
		"use MyBase -signatures;\n":   slices.Concat(base, signatures),
		"use My::Lite;\n":             base,
		"use My::Lite -signatures;\n": slices.Concat(base, signatures),
		"use MyOjo;\n":                slices.Concat(base, signatures),
		"use My::Pragmas;\n": slices.Concat(base[:3], []string{"no feature :all", "feature :5.20", "no feature switch"},
			[]string{"feature postderef_qq", "feature signatures", "no feature multidimensional"}),
	} {
		// perl 5.42.0's verdicts: where signatures are off, a sub's first ) ends its prototype
		for body, needs := range map[string]string{"say 1;\n": "say", "sub f ($x = \")\") { $x }\n": "signatures"} {
			file := []byte(src + body)
			res := newSession(INC{Include: []string{dir}, Version: "5.042000"}, func(name string) ([]byte, bool) {
				return []byte("package My::Lite;\nsub import (Str $class: List @args) Void;\n"), name == "My::Lite"
			}).load(file)
			var got []string
			for _, h := range res.Hints {
				got = append(got, strings.TrimSpace(map[bool]string{false: "no "}[h.On]+h.Pragma+" "+strings.Join(h.Args, " ")))
			}
			if !slices.Equal(got, want) || len(hintGaps(res)) != 0 {
				t.Errorf("%s: hints %q, want %q; gaps %q, want none", src, got, want, hintGaps(res))
			}
			on := len(want) > 0 && (needs == "say" || slices.Contains(want, "feature signatures"))
			if f, ref := forest.Parse(tab, file, res.Scope()); (f != nil) != on {
				t.Errorf("%s%s: accepted %v, want %v (%+v)", src, body, f != nil, on, ref)
			}
		}
	}
}

// TestGapOfHintsAlone: an assignment to $^H, %^H or ${^WARNING_BITS} the loader does not read brings no name, so its gap
// is one of hints alone, unless it calls a sub or runs a string, which may bring one.
func TestGapOfHintsAlone(t *testing.T) {
	for stmt, alone := range map[string]bool{
		"$^H |= $M::bits;":            true,
		"$^H &= ~$M::bits;":           true,
		"$^H{sort} //= 0;":            true,
		"${^WARNING_BITS} = $M::set;": true,
		"$^H |= bits();":              false,
		"$^H |= &$M::code;":           false,
		"$^H |= M->bits;":             false,
		"$^H |= $M::obj->bits;":       false,
		"$^H |= \"@{[ bits() ]}\";":   false,
		"$^H{x} |= do { $M::bits };":  false,
		"$^H |= $M::a[0](1);":         false,
		"$^H |= !(*$n = $c);":         false,
		"$^H |= *$n = $c;":            false,
		"$M::x = ($^H |= $M::bits);":  false,
		"M::set($^H);":                false,
	} {
		dir := modules(t, map[string]string{"M.pm": "package M;\nsub import { " + stmt + " }\n1;\n"})
		found := false
		for _, u := range Load([]byte("use M;\n"), dir).Unread {
			if strings.Contains(u.Reason, "makes a hint call") {
				if found = true; u.Hints != alone {
					t.Errorf("%s: Hints is %v, want %v: %s", stmt, u.Hints, alone, u.Reason)
				}
			}
		}
		if !found {
			t.Errorf("%s: no gap", stmt)
		}
	}
}
