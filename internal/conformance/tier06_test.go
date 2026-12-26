// ABOUTME: Tier 06 checked against the finished tooling, the statement code path rather than tier 04's expression one.
// ABOUTME: Five checks the tier's own issue names plus the code-path claim its title makes.
package conformance

import (
	"regexp"
	"testing"
)

// tierControl is the tier this file is about.
//
// A constant rather than a literal at every call site, for the reason
// tierLiterals is one: the tier number is a POSITION and positions move.
const tierControl = "06_control"

// TestTierControlPerlValidated runs every file in the tier through the
// pinned interpreter before it counts.
//
// The same two claims tier 01 checks -- perl agrees with the parses bit,
// and perl prints what the file pins -- for the same reason: a file whose
// expectation perl contradicts measured nothing about our parser.
//
// This tier needs it more than tier 01 does, because of the ERASURES its
// README records. `if (1) { ... } else { ... }` emits no branch op and
// `while (0) { ... }` compiles to an empty program, and in both cases the
// output test still passes. Running the pinned perl is what makes the
// pinned output an actual measurement of the interpreter rather than a
// transcription of what the author expected it to say.
func TestTierControlPerlValidated(t *testing.T) {
	perl, err := perlPath()
	if err != nil {
		t.Fatalf("%v", err)
	}
	t.Logf("validating %s against %s", tierControl, perl)

	for name, f := range tierFiles(t, tierControl) {
		t.Run(name, func(t *testing.T) {
			compiles, output := askPerl(t, f.Source)

			switch {
			case f.ExpectParses && !compiles:
				t.Errorf("file says `expect parses`, perl -c refuses it")
			case f.ExpectParsent && compiles:
				t.Errorf("file says `expect parsent`, perl -c accepts it")
			}
			if f.ExpectOutput != nil && output != *f.ExpectOutput {
				t.Errorf("pinned output %q, perl prints %q", *f.ExpectOutput, output)
			}
		})
	}
}

// TestTierControlLint runs the dependency lint over the tier.
//
// `TestCorpusLints` runs it over the whole corpus, which is the gate;
// this is the tier's own, so a file reaching forward fails HERE, named as
// this tier's problem.
//
// The lint has already earned its place in this tier once. The README
// records it: `print $i-- while $i > 0` emits `postdec`, which no tier at
// or before 06 claims, so `11_postfix_while.t` spells the decrement
// `$i = $i - 1` instead. The file's subject is the loop frame and the
// lint refused the shorter spelling correctly.
func TestTierControlLint(t *testing.T) {
	tiers, err := readTierOps(corpusDir)
	if err != nil {
		t.Fatalf("reading tier READMEs: %v", err)
	}

	for name, f := range tierFiles(t, tierControl) {
		t.Run(name, func(t *testing.T) {
			if err := lintFile(t, f, tierControl, tiers); err != nil {
				t.Errorf("%s", err)
			}
		})
	}
}

// reControlKeyword matches the keyword a construct file introduces,
// wherever it stands in the file's source.
//
// This tier's constructs are KEYWORDS, not bindings. Tier 01's
// `literalSpelling` reads the literal after a `my $x = `, which is the
// whole construct there; here the construct is `while` or `foreach` or
// `goto` and it appears in statement position, in modifier position, or
// both. So the spelling taken from a construct file is the keyword, and
// the adjacency check asks whether that keyword appears in the adjacency
// file rather than whether some longer text does.
//
// Anchored on a word boundary at both ends so `for` is not satisfied by
// `foreach` -- the two are different optrees, which is precisely the pair
// the README says the disambiguation happens at the open paren for.
//
// `do` and `eval` join the list with the tier's fourth group, the
// block-valued expressions. They are keywords like the rest, but the
// adjacency claim they carry is sharper: `do` appears in TWO of this
// tier's files under two unrelated productions -- `09_do_while.t`'s loop
// and `13_do_block.t`'s expression -- so the adjacency file must hold a
// `do`, and holding one is not by itself evidence it holds both. That
// second half is what the README's group prose states and what no regexp
// over a keyword can check.
//
// `die`, `exit` and `time` join with the tier's fifth and sixth groups
// (issue 01a0c730). They were MISSING from this alternation for a while
// after the tier claimed them, and the omission was invisible because
// `15_die.t` and `16_exit.t` both spell `eval` as their observation
// frame -- a `die` has to be trapped to be printed, and an `exit` has to
// be trapped to be survived. So both files satisfied the gate through a
// keyword they merely USE, while the construct each is named for went
// unchecked. A gate that passes on incidental vocabulary is worse than
// no gate, because it reports coverage it does not have.
var reControlKeyword = regexp.MustCompile(`\b(unless|until|foreach|while|if|for|goto|next|last|redo|eval|do|die|exit|time)\b`)

// controlKeywords returns the keywords a file's source spells, in the
// order the regexp's alternation prefers -- longest first, so a `foreach`
// is never also counted as a `for`.
func controlKeywords(source string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range reControlKeyword.FindAllStringSubmatch(source, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

// TestTierControlStatementPathIsNotTheExpressionPath checks the claim the
// tier's TITLE makes: that a statement is a different code path from an
// expression.
//
// `if ($c) { ... }` is a statement rule of perl's grammar, its condition
// before its block. `print "y" if $c` is an expression statement with a
// modifier, its body before its condition. The ops cannot tell them
// apart: the README measures that the two emit byte-identical op streams
// down to the `nextstate`. The parse is the only place the distinction
// is still there, which is the whole reason this tier measures a parser
// rather than an interpreter.
func TestTierControlStatementPathIsNotTheExpressionPath(t *testing.T) {
	const (
		prelude   = "my $c = $ENV{X} // 1;\n"
		statement = "bare_statement_if ::= KW_IF PERLY_PAREN_OPEN remember mexpr PERLY_PAREN_CLOSE mblock else"
		modifier  = "sideff ::= expr KW_IF condition"
	)
	for _, c := range []struct {
		src                 string
		statement, modifier int
	}{
		{`if ($c) { print "block\n" }`, 1, 0},
		{`print "postfix\n" if $c;`, 0, 1},
	} {
		s, m := countRule(t, prelude+c.src, statement), countRule(t, prelude+c.src, modifier)
		if s != c.statement || m != c.modifier {
			t.Errorf("%q: %d `if` statements and %d `if` modifiers, want %d and %d", c.src, s, m, c.statement, c.modifier)
		}
	}
}
