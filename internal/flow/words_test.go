package flow

import (
	"regexp"
	"slices"
	"testing"
)

// TestWords: the index of a text has the same words at the same places as a search for each of them.
func TestWords(t *testing.T) {
	src := []byte("use strict; use_ok(1); use; $use{no} no9 9no é_no éno use::if ->import('import') tie\ntied use")
	w := wordsOf(src)
	for _, word := range []string{"use", "no", "import", "tie", "tied", "strict", "use_ok", "if", "s", "absent"} {
		var want []int
		for _, m := range regexp.MustCompile(`(?:^|[^0-9A-Za-z_])(`+word+`)\b`).FindAllSubmatchIndex(src, -1) {
			want = append(want, m[3])
		}
		if got := w.after(word); !slices.Equal(got, want) || w.has(word) != (len(want) > 0) {
			t.Errorf("%s ends at %v, want %v", word, got, want)
		}
	}
	if empty := wordsOf(nil); empty.has("use") {
		t.Error("a word in no text")
	}
}

func TestGlobsIn(t *testing.T) {
	src := "*x 2 * 3 ** *y * # *no\n{z} $r->** *;"
	if got, want := globsIn([]byte(src)), []int{0, 5, 12, 15, 31}; !slices.Equal(got, want) {
		t.Errorf("globs at %v, want %v", got, want)
	}
}
