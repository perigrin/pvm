// ABOUTME: Tests of what the editor answers for a file that has a syntax error when it is opened.
// ABOUTME: It is the file read past the error, or where that fails the part before it, until a version can be read whole.

package psc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"tamarou.com/pvm/internal/infer"
)

// openBroken opens text and is what is published for it, last.
func openBroken(t *testing.T, text string) (*kept, []lspDiagnostic) {
	t.Helper()
	h, out := eagerHandler(t)
	return openedWith(t, h, out, text)
}

// openPart is openBroken in an editor with no time to read past a syntax error.
func openPart(t *testing.T, text string) (*kept, []lspDiagnostic) {
	t.Helper()
	h, out := eagerHandler(t)
	h.server.recoverLimit = -1
	return openedWith(t, h, out, text)
}

func openedWith(t *testing.T, h *handler, out *bytes.Buffer, text string) (*kept, []lspDiagnostic) {
	t.Helper()
	k := openIn(t, h, out, text)
	all := publications(t, out, keptURI)
	require.NotEmpty(t, all)
	return k, all[len(all)-1].Diagnostics
}

const beforeError = "my $count = 5;\nsub first {\n    my $one = 'a';\n    return $one;\n}\nprint $count;\nfirst(3);\n"

func TestOpenedBroken(t *testing.T) {
	for _, c := range []struct {
		name, src string
		// listed is what stands before the error beside $count, first and $one, and seen its type by the word
		listed []string
		seen   map[string]string
	}{
		{"at file level", beforeError + "my $n = ;\nmy $late = 1;\n", nil, nil},
		{"half a call", beforeError + "$h->\nmy $late = 1;\n", nil, nil},
		{"an open parenthesis", beforeError + "foo(1, ;\nmy $late = 1;\n", nil, nil},
		{"an unclosed string", beforeError + "my $n = \"abc;\nmy $late = 1;\nprint \"late $late\";\n", nil, nil},
		{"a string that never ends", beforeError + "my $n = \"abc;\nmy $late = 1;\n", nil, nil},
		{"inside a sub", beforeError + "sub second {\n    my $two = 2;\n    print $two + 1;\n    my $n = ;\n    my $late = 1;\n}\n",
			[]string{"$two", "second"}, map[string]string{"$two +": "Int"}},
		{"inside a nested block", beforeError + "sub second {\n    my $two = 2;\n    if ($two) {\n        my $three = 'b';\n        print $three . 'c';\n        $two->\n    }\n}\nmy $late = 1;\n",
			[]string{"$two", "$three", "second"}, map[string]string{"$three .": "Str"}},
		{"inside a sub given to a call", beforeError + "foo(1, sub {\n    my $two = 2;\n    print $two + 1;\n    my $n = ;\n});\nmy $late = 1;\n",
			[]string{"$two"}, map[string]string{"$two +": "Int"}},
		{"a block not closed", beforeError + "if ($count) {\n    my $two = 2;\n    print $two + 1;\n",
			[]string{"$two"}, map[string]string{"$two +": "Int"}},
		{"in a map's block", beforeError + "my $two = 2;\nprint $two + 1;\nmy @x = map { my $in = 1; $_-> } 1;\nmy $late = 1;\n",
			[]string{"$two"}, map[string]string{"$two +": "Int"}},
		{"in a block after a `my sub`", "use v5.26;\n" + beforeError + "my sub second { 1 }\n{\n    my $two = 2;\n    print $two + 1;\n    my $n = ;\n}\nmy $late = 1;\n",
			[]string{"$two", "second"}, map[string]string{"$two +": "Int"}},
		{"in a block after a `our sub`", "use v5.26;\n" + beforeError + "our sub second { 1 }\n{\n    my $two = 2;\n    print $two + 1;\n    my $n = ;\n}\nmy $late = 1;\n",
			[]string{"$two", "second"}, map[string]string{"$two +": "Int"}},
		{"in a block after a `state sub`", "use v5.26;\n" + beforeError + "state sub second { 1 }\n{\n    my $two = 2;\n    print $two + 1;\n    my $n = ;\n}\nmy $late = 1;\n",
			[]string{"$two", "second"}, map[string]string{"$two +": "Int"}},
		{"in a for's parentheses", beforeError + "for (my $i = 0; $i < ; $i++) {\n}\nmy $late = 1;\n", nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			k, diags := openPart(t, c.src)
			require.Len(t, diags, 1, "only the syntax error")
			assert.Contains(t, diags[0].Message, "syntax error: ")
			assert.Contains(t, diags[0].Message, "the outline and the types shown are those of the part before it")
			var names []string
			for name := range k.outline() {
				names = append(names, name)
			}
			assert.ElementsMatch(t, append([]string{"$count", "$one", "first"}, c.listed...), names)
			assert.Equal(t, "Int", k.hover("$count;\nfirst"))
			assert.Equal(t, "Str", k.hover("$one;"))
			assert.Equal(t, beforeError[strings.Index(beforeError, "sub first"):strings.Index(beforeError, "print")-1], k.definition("first(3)"))
			for mark, want := range c.seen {
				assert.Equal(t, want, k.hover(mark), mark)
			}
			if strings.Count(k.text, "$late = 1") == 1 {
				assert.Empty(t, k.hover("$late = 1"), "it stands after the error")
			}
		})
	}
}

// TestOpenedBrokenReportsNothingElse: what the part before the error does wrong waits for the rest of the file.
func TestOpenedBrokenReportsNothingElse(t *testing.T) {
	const wrong = "my $r = [];\nmy $bad = 'abc' + 1;\n"
	_, diags := openPart(t, wrong)
	require.NotEmpty(t, diags, "control: psc reports it of a file it can read")
	k, diags := openPart(t, wrong+"my $n = ;\n")
	require.Len(t, diags, 1, "only the syntax error")
	assert.Contains(t, diags[0].Message, "syntax error: ")

	diags = k.replace("my $n = ;", "my $n = 'x';\nprint $n;")
	for _, d := range diags {
		assert.NotContains(t, d.Message, "syntax error")
	}
	assert.NotEmpty(t, diags, "a version that can be read replaces the part")
	assert.Contains(t, k.outline(), "$n")

	diags = k.replace("print $n;", "print $n\n<<broken>>;")
	assert.Contains(t, diags[len(diags)-1].Message, "; other results are from the last version psc could read")
	assert.Contains(t, k.outline(), "$n", "no part replaces a version that was read whole")
}

// TestOpenedBrokenThenEdited: each version that cannot be read has a part of its own.
func TestOpenedBrokenThenEdited(t *testing.T) {
	k, _ := openPart(t, "my $one = 1;\nmy $n = ;\nmy $two = 2;\nprint $two;\nmy $m = ;\n")
	assert.NotContains(t, k.outline(), "$two")
	k.replace("my $n = ;", "my $n = 3;")
	assert.Contains(t, k.outline(), "$two")
	assert.Equal(t, "Int", k.hover("$two;"))
	diags := k.replace("my $one = 1;", "my $one = ;")
	assert.True(t, strings.HasSuffix(diags[0].Message, uncheckedRest), diags[0].Message)
	assert.Empty(t, k.outline(), "a part does not outlive the text it is of")
}

// TestOpenedBrokenKeepsBackWhatTheRestMayChange: a type the text after the error may change, or a sub it may define
// again, is not shown.
func TestOpenedBrokenKeepsBackWhatTheRestMayChange(t *testing.T) {
	for _, c := range []struct{ name, src, mark, rest string }{
		{"a loop's next turn", "my $x = 1;\nwhile (<STDIN>) {\n    print $x . 'a';\n    my $n = ;\nREST}\n", "$x .", "    $x = 'b';\n"},
		{"an undef a sub sets", "my $x = undef;\nset();\nprint $x;\nmy $n = ;\nREST", "$x;", "sub set { $x = 1 }\n"},
		{"a sub defined again", "sub f { return 1 }\nprint f(2);\nmy $n = ;\nREST", "f(2)", "sub f { return 'a' }\n"},
		{"a sub called with `&`", "sub f { return 1 }\nprint &f(2);\nmy $n = ;\nREST", "&f(2)", "sub f { return 'a' }\n"},
		{"a method defined again", "use v5.38;\nuse experimental 'class';\nclass A {\n    method f { return 1 }\n    method g { print $self->f(2) }\n    my $n = ;\nREST}\n", "f(2)", "    method f { return 'a' }\n"},
		{"a sub defined again as a method", "use v5.38;\nuse experimental 'class';\nclass A {\n    sub f { return 1 }\n    print f(2);\n    my $n = ;\nREST}\n", "f(2)", "    method f { return 'a' }\n"},
		{"a variable not in ASCII", "use utf8;\nmy $été = 1;\nwhile (<STDIN>) {\n    print $été . 'a';\n    my $n = ;\nREST}\n", "$été .", "    $été = 'b';\n"},
		{"a sub not in ASCII", "use utf8;\nsub été { return 1 }\nprint été(2);\nmy $n = ;\nREST", "été(2)", "sub été { return 'a' }\n"},
		{"a variable before a colon", "my $x = 1;\nwhile (<STDIN>) {\n    print $x ? $x: 'a';\n    my $n = ;\nREST}\n", "$x:", "    $x = 'b';\n"},
		{"a loop with a continue", "my $x = 1;\nwhile (<STDIN>) {\n    print $x . 'a';\n} continue {\n    my $n = ;\nREST}\n", "$x .", "    $x = 'b';\n"},
		{"a do with a while", "my $x = 1;\ndo {\n    print $x . 'a';\n    my $n = ;\nREST} while (<STDIN>);\n", "$x .", "    $x = 'b';\n"},
	} {
		k, _ := openPart(t, strings.Replace(c.src, "REST", "", 1))
		assert.NotEmpty(t, k.hover(c.mark), "control: %s: nothing changes it", c.name)
		k, _ = openPart(t, strings.Replace(c.src, "REST", c.rest, 1))
		assert.Empty(t, k.hover(c.mark), c.name)
	}
	k, _ := openPart(t, "sub f { return 1 }\nmy $c = \\&f;\nmy $n = ;\nsub f { return 'a' }\n")
	assert.Empty(t, k.definition("&f;"))
}

// TestOpenedBrokenWithNoPart: where nothing before the error can be read, only the error is shown.
func TestOpenedBrokenWithNoPart(t *testing.T) {
	for _, src := range []string{"my $n = ;\n", "}\n", "print <<A; my $n = ;\nbody\nA\n"} {
		k, diags := openPart(t, src)
		require.Len(t, diags, 1, src)
		assert.True(t, strings.HasSuffix(diags[0].Message, uncheckedRest), diags[0].Message)
		assert.Empty(t, k.outline(), src)
	}
}

// TestOpenedBrokenPastTheError: a file opened with a syntax error has its outline, types, definitions and type errors on
// both sides of the statement that is broken, and nothing of what that names.
func TestOpenedBrokenPastTheError(t *testing.T) {
	const after = "my $late = 'a';\nsub second {\n    my $two = 2;\n    return $two;\n}\nprint $late, 1;\nsecond(4);\nmy $bad = undef() + 1;\nprint $maybe . 'x';\n"
	for _, c := range []struct{ name, broken, said string }{
		{"no value", "my $n = $maybe + ;\n", "; line 9 was not checked"},
		{"half a call", "$h->$maybe->\n", "; line 9 was not checked"},
		{"an open parenthesis", "foo($maybe, 1, ;\n", "; line 9 was not checked"},
		{"a sub without its `}`", "sub third {\n    print $maybe;\n", "; the rest was checked as if a `}` stood at the end of line 10"},
	} {
		t.Run(c.name, func(t *testing.T) {
			k, diags := openBroken(t, beforeError+"my $maybe = 1;\n"+c.broken+after)
			require.Len(t, diags, 2, "the syntax error and the type error after it")
			if diags[0].Code != CodeSyntax { // the lost `}` is missed at the end of the file
				diags[0], diags[1] = diags[1], diags[0]
			}
			assert.Contains(t, diags[0].Message, "syntax error: ")
			assert.True(t, strings.HasSuffix(diags[0].Message, c.said), diags[0].Message)
			assert.Equal(t, "undef()", k.in(diags[1].Range))
			for _, name := range []string{"$count", "first", "$one", "$late", "second", "$two", "$bad"} {
				assert.Contains(t, k.outline(), name)
			}
			assert.Equal(t, "Int", k.hover("$count;\nfirst"))
			assert.Equal(t, "Str", k.hover("$late,"))
			assert.Equal(t, "Int", k.hover("$two;"))
			assert.Equal(t, "$late", k.definition("$late,"))
			assert.Contains(t, k.definition("second(4)"), "sub second {")
			assert.Empty(t, k.hover("$maybe ."), "the broken statement may have set it")
			assert.Equal(t, "$maybe", k.definition("$maybe ."), "but does not declare it")
		})
	}
	k, _ := openBroken(t, "my $x = 1;\nmy $x = 'a' . ;\nprint $x;\nmy $y = 1;\n")
	assert.Empty(t, k.definition("$x;"), "the broken statement declares it")
	assert.Empty(t, k.hover("$x = 'a'"), "no version of the statement was read")
	assert.Empty(t, k.definition("$x = 'a'"))
}

// TestBlankedTextKeepsAnswers: in the statement that is broken the last version that could be read answers, and what that
// reported stays where the broken statement keeps psc from telling, so nothing comes and goes while it is typed.
func TestBlankedTextKeepsAnswers(t *testing.T) {
	k, diags := openBroken(t, "my $none = undef;\nmy $num = 1;\nmy %all = (\n    one => $num,\n    two => $none + 2,\n    three => 3,\n);\nprint $none . 'a';\nmy $str = 'b';\nprint $str;\n")
	require.Len(t, diags, 2)
	outline := k.outline()

	diags = k.replace("three => 3,", "three => 3 + ,")
	require.Len(t, diags, 3)
	assert.Equal(t, "$none", k.in(diags[0].Range))
	assert.Equal(t, CodeSyntax, diags[1].Code)
	assert.Contains(t, diags[1].Message, "; lines 3 to 7 were not checked, and some results are from the last version psc could read")
	assert.Equal(t, "$none", k.in(diags[2].Range), "past the statement, which names it")

	k.replace("my $num", "# more\n\nmy $num")
	assert.Equal(t, outline, k.outline(), "%all is still listed")
	assert.True(t, slices.IsSortedFunc(k.h.server.Outline(keptURI), func(a, b infer.Symbol) int { return int(a.StartByte) - int(b.StartByte) }), "in its place")
	assert.Equal(t, "Int", k.hover("$num,"))
	assert.Equal(t, "$num", k.definition("$num,"))
	assert.Equal(t, "Str", k.hover("$str;"), "control: past the statement the version that is broken answers")
	assert.Empty(t, k.hover("$none ."), "but not on what the statement names")
	assert.Empty(t, k.hover("3 +"), "nor does what an edit touched have an answer")

	diags = k.replace("3 + ,", "3 + 1,")
	assert.Len(t, diags, 2)
	assert.Nil(t, k.h.server.snapshot(keptURI).rec)
	assert.Nil(t, k.h.server.snapshot(keptURI).old)
}

// TestFirstErrorIsNotHeldBack: the first syntax error is published while the rest is still read, with what the last
// version said, and an error that is still true is in both that and what follows.
func TestFirstErrorIsNotHeldBack(t *testing.T) {
	h, out := eagerHandler(t)
	analyze, publish := h.server.compute, h.server.publish
	shown := make(chan struct{}, 10)
	h.server.publish = func(doc *document, err error) { publish(doc, err); shown <- struct{}{} }
	h.server.compute = func(ctx context.Context, uri string, text []byte) (*document, error) {
		doc, err := analyze(ctx, uri, text)
		var refused *refusedError
		if errors.As(err, &refused) {
			rest := refused.rest
			refused.rest = func(old *document) (*document, error) {
				await(t, shown, "the first error is published")
				return rest(old)
			}
		}
		return doc, err
	}
	open := func(text string) [][]lspDiagnostic {
		h.server.open(keptURI, 1, []byte(text))
		settle(h, keptURI)
		var all [][]lspDiagnostic
		for _, p := range publications(t, out, keptURI) {
			all = append(all, p.Diagnostics)
		}
		return all
	}
	const wrong = "print undef() + 1;\n"
	all := open("my $x = ;\n" + wrong)
	require.Len(t, all, 2)
	require.Len(t, all[0], 1)
	assert.NotContains(t, all[0][0].Message, "checked", "nothing is said of the rest yet")
	require.Len(t, all[1], 2)
	assert.Equal(t, all[0][0].Range, all[1][0].Range)
	<-shown

	require.Len(t, open("my $x = 1;\n"+wrong), 1)
	<-shown
	h.server.change(keptURI, 2, []byte("my $x = ;\n"+wrong))
	settle(h, keptURI)
	edited := publications(t, out, keptURI)
	require.Len(t, edited, 2)
	for _, p := range edited {
		require.Len(t, p.Diagnostics, 2, "the type error does not go away in between")
		assert.Equal(t, edited[0].Diagnostics[1].Range, p.Diagnostics[1].Range)
	}
}

// TestKeptErrorGoesWithItsCause: an error that only the last version without a syntax error has stays while nothing but
// the broken statement has changed. A change elsewhere may have settled it, and so it goes unless it is found again.
func TestKeptErrorGoesWithItsCause(t *testing.T) {
	const undef = "my $x = undef;\nmy $y = 2;\nprint $x + 1;\nprint $x . 'a';\n"
	const above = "my $x = undef;\nprint $x . 'a';\nmy $y = 2;\nprint $x + 1;\nprint $y;\n"
	const proto = "sub f($) { 1 }\nmy $y = 2;\nf(1, 2);\nprint f(3) . 'a';\n"
	for _, c := range []struct {
		name, src, old, text string
		is                   string // what the error is on
	}{
		{"its value changes", undef, "my $x = undef;", "my $x = 5;", "$x"},
		{"it is assigned above", undef, "my $y = 2;", "my $y = 2; $x = 5;", "$x"},
		{"the prototype changes", proto, "sub f($)", "sub f($$)", "f(1, 2)"},
		{"it is assigned in a block that is being typed", undef, "my $y = 2;\n", "{\n    $x = 5;\n    my $y = ;\n", "$x"},
		{"the sub is deleted", proto, "sub f($) { 1 }\n", "", "f(1, 2)"},
		{"it is now pod", above, "my $y = 2;\n", "\n=pod\n\n", "$x"},
		{"it is past the end now", above, "my $y = 2;\n", "__END__\n", "$x"},
		{"it is a here-document now", above, "my $y = 2;\n", "print <<EOT;\n", "$x"},
	} {
		t.Run(c.name, func(t *testing.T) {
			k, _ := openBroken(t, c.src)
			count := func(diags []lspDiagnostic) (n int) {
				for _, d := range diags {
					if d.Code != CodeSyntax && strings.HasPrefix(k.in(d.Range), c.is) {
						n++
					}
				}
				return n
			}
			broken := k.replace(". 'a'", ". ")
			require.NotZero(t, count(broken), "control: %v", broken)
			assert.Zero(t, count(k.replace(c.old, c.text)))
		})
	}

	// The same words elsewhere are another error.
	k, _ := openBroken(t, "my $x = undef;\nmy $z = undef;\nprint $x + 1;\nprint $z + 1;\nmy $k = 1;\n")
	require.Len(t, k.replace("my $k = 1;", "my $k = ;"), 3)
	left := k.replace("my $x = undef;", "my $x = 5;")
	require.Len(t, left, 2)
	assert.Equal(t, "$z", k.in(left[0].Range))

	// Past a quote that lost its end nothing is reported, but what is found there again is no less true than it was.
	k, diags := openBroken(t, "my $y = 2;\nmy $s = 'a';\nprint undef() + 1;\nprint 'b';\n")
	require.Len(t, diags, 1)
	k.replace("'a';", "'a;")
	diags = k.replace("my $y = 2;", "my $y = 3;")
	require.Len(t, diags, 2)
	assert.Equal(t, "undef()", k.in(diags[0].Range))
	assert.Contains(t, diags[1].Message, "syntax error")
}

// notesOf are the notes on imports among diags, by their words.
func notesOf(diags []lspDiagnostic) (out []string) {
	for _, d := range diags {
		if d.Code == CodeUnreadImport {
			out = append(out, d.Message)
		}
	}
	return out
}

// TestNoteOnImportKeepsItsWords: from the last version without a syntax error to the next, all that is published has the
// note on an import once and as it was, while that import is still not read.
func TestNoteOnImportKeepsItsWords(t *testing.T) {
	const block = "BEGIN { *{'main::' . $y} = 1 }\n"
	for _, c := range []struct {
		name, src, old, text string
		say                  string // in the note
	}{
		{"a name is typed", "use Nope;\none 'a', 1;\n# here\n", "# here", "{\n    two 'a', 2;\n}\nmy $z = ;", "`one` is"},
		{"a name is typed above the others", "use Nope;\n# here\none 'a', 1;\n", "# here", "two 'a', 2;\nmy $z = ;", "`one` is"},
		{"it stands at the import", "BEGIN { @INC = grep { $_ ne '.' } @INC, $ENV{X} }\nuse Nope;\n# here\n", "# here", "my $z = ;", "line 1: an @INC edit"},
		{"its line stays", block + "print foo(1);\n# here\n", "# here", "\n\nmy $z = ;", "at line 1,"},
		{"nothing names it now", "use Nope;\none 'a', 1;\n# here\n", "one 'a', 1;", "my $z = ;", "`one` is"},
		{"it is in what was blanked", "# here\nuse Nope;\none 'a', 1;\n", "# here", "foo(", "`one` is"},
		{"it moves", "# here\nuse Nope;\none 'a', 1;\n", "# here", "\n\nmy $z = ;", "`one` is"},
		{"two of them", "use Nope;\nuse Gone;\nNope::a 'a', 1;\nGone::b 'b', 1;\n# here\n", "# here", "my $z = ;", "Nope::a"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h, out := eagerHandler(t)
			k := openIn(t, h, out, c.src)
			opened := publications(t, out, keptURI)
			was := notesOf(opened[0].Diagnostics)
			require.NotEmpty(t, was)
			require.Contains(t, was[0], c.say)
			change(t, h, keptURI, 2, strings.Replace(c.src, c.old, c.text, 1))
			settle(h, keptURI)
			all := publications(t, out, keptURI)
			require.Greater(t, len(all), 1)
			k.text = strings.Replace(c.src, c.old, c.text, 1)
			for _, p := range all[1:] {
				assert.Equal(t, was, notesOf(p.Diagnostics))
			}
		})
	}

	k, _ := openBroken(t, "use Nope;\none 'a', 1;\n# here\n")
	diags := k.replace("one 'a', 1;", "my $z = ;")
	require.Len(t, notesOf(diags), 1)
	assert.Equal(t, CodeUnreadImport, diags[0].Code)
	assert.Equal(t, 0, diags[0].Range.Start.Line, "nothing it names is left: it stands at the import")

	// Another import below may bring the name too: it is in one note. One that only what is typed now needs
	// has its own.
	for _, module := range []string{"Nope", "Gone"} {
		k, diags = openBroken(t, "use Nope;\none 'a', 1;\n# here\nmy $k = 1;\n")
		was := notesOf(diags)
		require.Len(t, was, 1)
		k.replace("my $k = 1;", "my $k = ;")
		assert.Equal(t, was, notesOf(k.replace("use Nope;\n", "use Nope;\nuse "+module+";\n")), module)
		k, _ = openBroken(t, "use Nope;\none 'a', 1;\n# here\nmy $k = 1;\n")
		k.replace("my $k = 1;", "my $k = ;")
		now := notesOf(k.replace("# here", "use "+module+";\ntwo 'a', 2;"))
		require.Len(t, now, 2, module)
		assert.Equal(t, was[0], now[0])
		assert.Contains(t, now[1], "`two` is")
	}

	// The import at the same place may be another module's.
	k, diags = openBroken(t, "use Nope\n  'a';\none 'a', 1;\nmy $k = 1;\n")
	require.Contains(t, notesOf(diags)[0], "Nope")
	k.replace("my $k = 1;", "my $k = ;")
	gone := notesOf(k.replace("Nope", "Gone"))
	require.Len(t, gone, 1)
	assert.Contains(t, gone[0], "Gone")

	// A line it names is not said once it is another, and it goes with its import.
	k, diags = openBroken(t, "# here\n"+block+"print foo(1);\n")
	require.Contains(t, notesOf(diags)[0], "at line 2,")
	moved := notesOf(k.replace("# here", "\n\nmy $z = ;"))
	require.Len(t, moved, 1)
	assert.NotContains(t, moved[0], "line")
	for _, gone := range []string{"", "\n=pod\n\n"} {
		k, _ = openBroken(t, "use Nope;\none 'a', 1;\n# here\n")
		require.Len(t, notesOf(k.replace("# here", "my $z = ;")), 1)
		assert.Empty(t, notesOf(k.replace("use Nope;\n", gone)))
	}
}

// TestBrokenImportErrorShownOnce: an error on an import before the syntax error is one, in each thing published.
func TestBrokenImportErrorShownOnce(t *testing.T) {
	h, out := eagerHandler(t)
	const use = "BEGIN { @INC = grep { $_ ne '.' } @INC, $ENV{X} }\nuse Nope::X;\n"
	k := openIn(t, h, out, use+"my $x = 1;\n")
	k.text = use + "my $x = ;\n"
	for version, all := range [][]lspPublishDiagnosticsParams{publications(t, out, keptURI), nil} {
		if all == nil {
			change(t, h, keptURI, version+1, k.text)
			settle(h, keptURI)
			all = publications(t, out, keptURI)
			require.Len(t, all, 2)
		}
		for _, p := range all {
			n := 0
			for _, d := range p.Diagnostics {
				if d.Code != CodeSyntax {
					n++
				}
			}
			assert.Equal(t, 1, n, "%v", p.Diagnostics)
		}
	}
}

// TestBlankedTextLeadsToWhereItIsNow: what the last version says of the blanked text is placed in the text of now, also
// where no version since could be read.
func TestBlankedTextLeadsToWhereItIsNow(t *testing.T) {
	const f = "sub f { 1 }"
	h, out := eagerHandler(t)
	k := openIn(t, h, out, "my $y = 1;\n"+f+"\nprint f(2), 'a';\n")
	k.replace(", 'a'", ", ")
	require.Equal(t, f, k.definition("f(2)"))
	h.server.recoverLimit = -1
	k.replace("my $y = 1;", "my $y = 1;\nmy $longer = 'than before, by more than the whole of what it was';")
	assert.Equal(t, f, k.definition("f(2)"))
}

// slowRest is a rig whose texts that start with `!` have a syntax error, read past by what rest does.
func slowRest(t *testing.T, rest func(ctx context.Context) (*document, error)) *rig {
	r := newRig(t, nil)
	whole := r.s.compute
	r.s.compute = func(ctx context.Context, uri string, text []byte) (*document, error) {
		if text[0] == '!' {
			return nil, &refusedError{[]infer.Diagnostic{{Message: "broken"}}, func(*document) (*document, error) { return rest(ctx) },
				func() (*document, error) {
					return &document{analysis: &infer.NodeFileAnalysis{}, rec: &recovered{part: true}}, nil
				}}
		}
		return whole(ctx, uri, text)
	}
	return r
}

// TestEditCancelsRecovery: an edit ends the reading past a syntax error, and nothing of that is shown or kept.
func TestEditCancelsRecovery(t *testing.T) {
	reading, cancelled := make(chan struct{}), make(chan struct{})
	r := slowRest(t, func(ctx context.Context) (*document, error) {
		close(reading)
		<-ctx.Done()
		close(cancelled)
		return nil, ctx.Err()
	})
	r.s.parseDelay, r.s.diagDelay = 0, 0
	r.s.open(ownedURI, 1, []byte("!1"))
	assert.ErrorContains(t, r.next(t).err, "broken")
	await(t, reading, "the rest is read")
	r.s.change(ownedURI, 2, []byte("v2"))
	await(t, cancelled, "the edit cancels it")
	assert.Equal(t, publication{version: 2}, r.next(t))
	r.quiet(t, ownedURI)

	// The real one: it ends with the cancel's error, not as one out of time, and reads no part.
	for _, limit := range []time.Duration{editorLimit, -1} {
		s := NewLSPServer()
		s.recoverLimit = limit
		ctx, cancel := context.WithCancel(context.Background())
		_, err := s.analyze(ctx, keptURI, []byte(beforeError+"my $x = ;\n"))
		var refused *refusedError
		require.ErrorAs(t, err, &refused)
		cancel()
		doc, err := refused.rest(nil)
		assert.Nil(t, doc)
		assert.ErrorIs(t, err, context.Canceled)
	}
}

// TestFirstErrorWaitsForThePause: while someone types, the first error waits for the pause every diagnostic waits for,
// and no longer than that.
func TestFirstErrorWaitsForThePause(t *testing.T) {
	proceed, reading := make(chan struct{}), make(chan struct{})
	r := slowRest(t, func(context.Context) (*document, error) {
		close(reading)
		<-proceed
		return &document{analysis: &infer.NodeFileAnalysis{}}, nil
	})
	r.s.open(ownedURI, 1, []byte("v1"))
	assert.Equal(t, 1, r.next(t).version)
	r.s.change(ownedURI, 2, []byte("!2"))
	r.clk.Advance(parseDebounce)
	await(t, reading, "the first error is found")
	r.quiet(t, ownedURI)
	r.clk.Advance(diagnosticsDebounce)
	p := r.next(t)
	assert.Equal(t, 2, p.version)
	assert.ErrorContains(t, p.err, "broken")
	close(proceed)
	assert.Equal(t, publication{version: 2}, r.next(t))
	r.quiet(t, ownedURI)
}

// asked has o serve a request, and gives what it is served once that is.
func asked(t *testing.T, r *rig, uri string) <-chan *document {
	t.Helper()
	o, got := r.s.owner(uri), make(chan *document, 1)
	var before, n int
	o.call(func() { before = len(o.waiters) })
	go func() { got <- o.current() }()
	for n = before; n == before; {
		o.call(func() { n = len(o.waiters) })
	}
	return got
}

// TestRequestWaitsForRecoveryNoLongerThanItsLimit: a request then is answered from the last version that was read, or,
// where there is none, from the part before the error, and no edit begins its wait again.
func TestRequestWaitsForRecoveryNoLongerThanItsLimit(t *testing.T) {
	reading := make(chan struct{}, 10)
	r := slowRest(t, func(ctx context.Context) (*document, error) {
		reading <- struct{}{}
		<-ctx.Done()
		return nil, ctx.Err()
	})
	r.s.parseDelay, r.s.diagDelay = 0, 0
	answer := func(got <-chan *document) *document {
		t.Helper()
		select {
		case d := <-got:
			return d
		case <-time.After(10 * time.Second):
			t.Fatal("no answer")
			return nil
		}
	}

	r.s.open(ownedURI, 1, []byte("!1"))
	<-reading
	got := asked(t, r, ownedURI)
	o := r.s.owner(ownedURI)
	until := func(is func() bool) {
		for done := false; !done; time.Sleep(time.Millisecond) {
			o.call(func() { done = is() })
		}
	}
	until(func() bool { return o.waiting })
	r.clk.Advance(requestWait - time.Millisecond)
	second := asked(t, r, ownedURI)
	o.call(func() {})
	assert.Empty(t, got)
	r.clk.Advance(time.Millisecond) // the second does not begin the wait again
	assert.True(t, answer(got).rec.part)
	assert.True(t, answer(second).rec.part)
	assert.True(t, r.s.snapshot(ownedURI).rec.part, "it has been waited for, and the clock stands")

	r.s.change(ownedURI, 2, []byte("v2"))
	require.Nil(t, r.s.snapshot(ownedURI).rec)
	r.s.change(ownedURI, 3, []byte("!3"))
	<-reading
	got = asked(t, r, ownedURI)
	until(func() bool { return o.waiting })
	r.clk.Advance(requestWait / 5)
	o.call(func() {})
	assert.Empty(t, got, "a version was read since: its recovery is waited for")
	r.s.change(ownedURI, 4, []byte("!4"))
	d := answer(got)
	assert.Nil(t, d.rec)
	assert.Equal(t, "!3", string(d.text.Text), "a key overtakes the request")
	assert.Len(t, d.edits, 1)
	<-reading
	d = r.s.snapshot(ownedURI) // the clock stands: it waits for no recovery between two keys
	assert.Equal(t, "!4", string(d.text.Text))
	assert.Len(t, d.edits, 2)
}

// TestRequestWaitsForTheParse: an outline is asked for once, so in a file without a syntax error it is that of the text
// of now, however long the parse takes. In one with a syntax error, where key after key ends the parse, a request is
// answered at the next key.
func TestRequestWaitsForTheParse(t *testing.T) {
	r := slowRest(t, func(context.Context) (*document, error) { return nil, &refusedError{} })
	whole, slow := r.s.compute, make(chan struct{})
	r.s.compute = func(ctx context.Context, uri string, text []byte) (*document, error) {
		if bytes.HasSuffix(text, []byte("slow")) {
			select {
			case <-slow:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return whole(ctx, uri, text)
	}
	r.s.open(ownedURI, 1, []byte("v1"))
	require.NotNil(t, r.s.snapshot(ownedURI))
	r.s.change(ownedURI, 2, []byte("!2"))
	require.Len(t, r.s.snapshot(ownedURI).edits, 1)
	r.s.change(ownedURI, 3, []byte("!3 slow"))
	got := asked(t, r, ownedURI)
	r.s.change(ownedURI, 4, []byte("!4 slow"))
	select {
	case d := <-got:
		assert.Equal(t, "!3 slow", string(d.text.Text))
	case <-time.After(10 * time.Second):
		t.Fatal("no answer")
	}

	r.s.change(ownedURI, 5, []byte("v5"))
	require.Empty(t, r.s.snapshot(ownedURI).edits)
	r.s.change(ownedURI, 6, []byte("v6 slow"))
	got = asked(t, r, ownedURI)
	r.s.change(ownedURI, 7, []byte("v7 slow"))
	r.clk.Advance(10 * requestWait)
	r.s.owner(ownedURI).call(func() {})
	assert.Empty(t, got)
	close(slow)
	d := <-got
	assert.Equal(t, 7, d.version)
	assert.Empty(t, d.edits)
}

// TestLatePartIsNotServed: the part before the error that is read after the recovery ended changes nothing.
func TestLatePartIsNotServed(t *testing.T) {
	r := slowRest(t, func(context.Context) (*document, error) {
		return &document{analysis: &infer.NodeFileAnalysis{}, rec: &recovered{}}, nil
	})
	r.s.open(ownedURI, 1, []byte("!1"))
	require.False(t, r.s.snapshot(ownedURI).rec.part)
	o := r.s.owner(ownedURI)
	o.send(parseResult{gen: 1, doc: &document{rec: &recovered{part: true}}, more: true})
	assert.False(t, r.s.snapshot(ownedURI).rec.part)
}

// TestPartServedStays: where the recovery fails after a request was answered from the part before the error, that part
// stays the answer, and what was served is not written again.
func TestPartServedStays(t *testing.T) {
	h, out := eagerHandler(t)
	s, clk, fail := h.server, &fakeClock{}, make(chan struct{})
	s.clock = clk
	analyze := s.compute
	s.compute = func(ctx context.Context, uri string, text []byte) (*document, error) {
		doc, err := analyze(ctx, uri, text)
		var refused *refusedError
		if errors.As(err, &refused) {
			refused.rest = func(*document) (*document, error) { <-fail; return nil, &refusedError{diags: refused.diags} }
		}
		return doc, err
	}
	r := &rig{s: s, clk: clk}
	s.open(keptURI, 1, []byte(beforeError+"my $n = ;\n"))
	got := asked(t, r, keptURI)
	o := s.owner(keptURI)
	for begun := false; !begun; {
		o.call(func() { begun = o.waiting })
	}
	clk.Advance(s.waitLimit)
	d := <-got
	require.True(t, d.rec.part)
	o.call(func() {
		close(fail)
		assert.Equal(t, 1, o.snap.version) // a write of it now is a race
	})
	for ended := false; !ended; {
		o.call(func() { ended = o.finished == o.gen })
	}
	assert.True(t, s.snapshot(keptURI).rec.part)
	all := publications(t, out, keptURI)
	assert.Contains(t, all[len(all)-1].Diagnostics[0].Message, "those of the part before it")
}

// TestOneRecoveryAtATime: of many broken files one is read past its error at a time, and no parse waits for that.
func TestOneRecoveryAtATime(t *testing.T) {
	var running atomic.Int32
	proceed, reading := make(chan struct{}), make(chan struct{}, 10)
	r := slowRest(t, func(context.Context) (*document, error) {
		assert.EqualValues(t, 1, running.Add(1))
		reading <- struct{}{}
		<-proceed
		running.Add(-1)
		return &document{analysis: &infer.NodeFileAnalysis{}}, nil
	})
	n := cap(parseSlots) + 2
	for i := range n {
		r.s.open(fmt.Sprintf("file:///%d.pl", i), 1, []byte("!"))
		assert.ErrorContains(t, r.next(t).err, "broken", "each first error is shown")
	}
	<-reading
	r.s.open(ownedURI, 7, []byte("v7"))
	assert.Equal(t, publication{version: 7}, r.next(t))
	close(proceed)
	for range n {
		assert.NoError(t, r.next(t).err)
	}
}
