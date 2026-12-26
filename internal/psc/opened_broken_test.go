// ABOUTME: Tests of what the editor answers for a file that has a syntax error when it is opened.
// ABOUTME: It is the part before the error, with only the syntax error shown, until a version can be read whole.

package psc

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openBroken opens text and is what is published for it.
func openBroken(t *testing.T, text string) (*kept, []lspDiagnostic) {
	t.Helper()
	k := openKept(t, text)
	var params lspPublishDiagnosticsParams
	require.NoError(t, json.Unmarshal(readResponse(t, k.out).Params, &params))
	return k, params.Diagnostics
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
			[]string{"$two", "$three", "second"}, map[string]string{"$three .": "Str", "$two) {": "Int"}},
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
			k, diags := openBroken(t, c.src)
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
	_, diags := openBroken(t, wrong)
	require.NotEmpty(t, diags, "control: psc reports it of a file it can read")
	k, diags := openBroken(t, wrong+"my $n = ;\n")
	require.Len(t, diags, 1, "only the syntax error")
	assert.Contains(t, diags[0].Message, "syntax error: ")

	diags = k.replace("my $n = ;", "my $n = 'x';\nprint $n;")
	for _, d := range diags {
		assert.NotContains(t, d.Message, "syntax error")
	}
	assert.NotEmpty(t, diags, "a version that can be read replaces the part")
	assert.Contains(t, k.outline(), "$n")

	diags = k.replace("print $n;", "print $n\n<<broken>>;")
	assert.Contains(t, diags[0].Message, "; other results are from the last version psc could read")
	assert.Contains(t, k.outline(), "$n", "no part replaces a version that was read whole")
}

// TestOpenedBrokenThenEdited: each version that cannot be read has a part of its own.
func TestOpenedBrokenThenEdited(t *testing.T) {
	k, _ := openBroken(t, "my $one = 1;\nmy $n = ;\nmy $two = 2;\nprint $two;\nmy $m = ;\n")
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
		k, _ := openBroken(t, strings.Replace(c.src, "REST", "", 1))
		assert.NotEmpty(t, k.hover(c.mark), "control: %s: nothing changes it", c.name)
		k, _ = openBroken(t, strings.Replace(c.src, "REST", c.rest, 1))
		assert.Empty(t, k.hover(c.mark), c.name)
	}
	k, _ := openBroken(t, "sub f { return 1 }\nmy $c = \\&f;\nmy $n = ;\nsub f { return 'a' }\n")
	assert.Empty(t, k.definition("&f;"))
	k, _ = openBroken(t, "sub f {\n    my ($p) = @_;\n    print $p;\n    my $n = ;\n    $p = 1;\n}\n")
	assert.Equal(t, "Scalar", k.hover("$p;"), "any scalar at all stays that")
}

// TestOpenedBrokenWithNoPart: where nothing before the error can be read, only the error is shown.
func TestOpenedBrokenWithNoPart(t *testing.T) {
	for _, src := range []string{"my $n = ;\n", "}\n", "print <<A; my $n = ;\nbody\nA\n"} {
		k, diags := openBroken(t, src)
		require.Len(t, diags, 1, src)
		assert.True(t, strings.HasSuffix(diags[0].Message, uncheckedRest), diags[0].Message)
		assert.Empty(t, k.outline(), src)
	}
}
