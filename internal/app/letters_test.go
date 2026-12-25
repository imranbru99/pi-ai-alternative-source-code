package app

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Some letters change their length when they are lower-cased. That must not move a cut.
func TestLettersThatChangeLength(t *testing.T) {
	for _, l := range []string{"İ", "Ⱥ", "K"} {
		for _, w := range []string{" but x", " because of rain", " so i left"} {
			name := "Zoe" + strings.Repeat(l, 9)
			got := Suggest("Please remember that " + name + w)
			if !utf8.ValidString(got) || !strings.HasSuffix(got, name) {
				t.Errorf("%q%s: %q", l, w, got)
			}
		}
	}
}
