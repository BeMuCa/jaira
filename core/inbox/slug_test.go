package inbox

import "testing"

// Names that read the same once reduced to a-z and 0-9 keep separate inboxes:
// 'Zoë' and 'Zo' both reduce to 'zo', and two names with no such letters both
// reduce to 'unnamed'.
func TestSlugKeepsNamesThatReadTheSameApart(t *testing.T) {
	for _, pair := range [][2]string{{"Zoë", "Zo"}, {"张伟", "李娜"}} {
		if Slug(pair[0]) == Slug(pair[1]) {
			t.Errorf("%q and %q share the inbox slug %q", pair[0], pair[1], Slug(pair[0]))
		}
	}
}

// Case and the spaces around a name do not change whose inbox it is.
func TestSlugIgnoresCaseAndSurroundingSpace(t *testing.T) {
	if Slug("Berk") != Slug(" berk ") {
		t.Errorf("Berk and ' berk ' give different slugs: %q and %q", Slug("Berk"), Slug(" berk "))
	}
}
