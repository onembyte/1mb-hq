package shipped

import (
	"reflect"
	"testing"
)

// A private word inside a phrase the maintainer allows (a "+" line in HQ_PRIVATE_WORDS, such as the website's own
// host) does not count; the same word anywhere else still does.
func TestAllowedPhrasesExcuseOnlyThemselves(t *testing.T) {
	text := "See https://Docs.Acme.test/install/ or mail acme about docs.acme.testing and acme_x."
	got := hits(text, []string{"acme"}, []string{"docs.acme.test"})
	// "docs.acme.test" is allowed twice over (any case); "acme" alone is not, nor inside "docs.acme.testing", which
	// is a longer word than the allowed phrase; "acme_x" is another word.
	want := []hit{{word: 0, at: 44}, {word: 0, at: 60}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("hits = %+v, want %+v", got, want)
	}
	if got := hits(text, []string{"acme"}, nil); len(got) != 3 {
		t.Errorf("with nothing allowed, %d hits, want 3", len(got))
	}
}
