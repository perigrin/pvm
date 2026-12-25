// ABOUTME: Tests of what psc check says of imports that were not read in full.
// ABOUTME: Each file is checked with a lib directory of its own and no perl resolved.

package psc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// TestUnreadImportNote: an import not read in full gets a note only where the file uses a name nothing read declares,
// at the first such name, and naming only the import whose list names it where one does.
func TestUnreadImportNote(t *testing.T) {
	lib := t.TempDir()
	for name, src := range map[string]string{
		"Open.pm":  "package Open;\nsub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\nsub names { 'a' }\n1;\n",
		"Other.pm": "package Other;\nsub import { my $c = caller; no strict 'refs'; *{\"${c}::$_\"} = sub { 1 } for names() }\nsub names { 'b' }\n1;\n",
	} {
		if err := os.WriteFile(filepath.Join(lib, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const both = "use Open;\nuse Other;\n"
	for _, c := range []struct{ name, src, want string }{
		{"nothing used", both + "my $x = 1;\nsub own { 1 }\nown($x);\nlater();\nsub later { 1 }\n", ""},
		{"a call", both + "foo(1);\nfoo(2);\nbar(3);\n",
			"3: nothing psc read declares `foo` (or 1 more after it); it may come from Open or Other, not read in full: "},
		{"a call the parse rests on", both + "foo \"a\", 1;\n", "3: nothing psc read declares `foo`; it may come from Open or Other, not read in full: "},
		{"a word", both + "use strict;\nmy $x = FOO;\n", "4: nothing psc read declares `FOO`; it may come from Open or Other, not read in full: "},
		{"a variable", both + "use strict;\n$main = 1;\n", "4: nothing psc read declares `$main`; it may come from Open or Other, not read in full: "},
		{"one the list names", "use Open;\nuse Other qw(foo);\nfoo(1);\n", "3: nothing psc read declares `foo`; it may come from Other, not read in full: "},
		{"one before the import", "foo(1);\nuse Open;\n", ""},
		{"another package's", "package P;\nuse Open;\npackage main;\nfoo(1);\n", ""},
	} {
		k := &chartChecker{inc: load.INC{Include: []string{lib}}, indexes: map[string]*infer.NodeProjectIndex{}, cache: load.NewModuleCache()}
		diags, err := k.check(c.name, []byte(c.src))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		var got []string
		for _, d := range diags {
			if d.Code == CodeUnreadImport {
				if d.Severity != infer.Info {
					t.Errorf("%s: %s is no note", c.name, d.Message)
				}
				line := 1 + strings.Count(c.src[:d.StartByte], "\n")
				got = append(got, string(rune('0'+line))+": "+d.Message)
			}
		}
		if c.want == "" && len(got) > 0 || c.want != "" && (len(got) != 1 || !strings.HasPrefix(got[0], c.want)) {
			t.Errorf("%s: notes\n%s\nwant %q", c.name, strings.Join(got, "\n"), c.want)
		}
	}
}
