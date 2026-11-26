package people

import "testing"

func TestHandedReadsFromAndToOnlyForARealHandover(t *testing.T) {
	l := Parse([]byte("berkc: BeMuCa\nalex: AlSa\n"))
	for _, c := range []struct {
		by, to, want string
	}{
		{"AlSa", "berkc", "alex -> berkc"},
		{"alex", "BeMuCa", "alex -> berkc"},
		{"berkc", "BeMuCa", ""},              // the same person set it
		{"", "berkc", ""},                    // nobody recorded who set it
		{"alex", "", ""},                     // nobody holds it now
		{"carol", "berkc", "carol -> berkc"}, // a name the list does not know
	} {
		if got := l.Handed(c.by, c.to); got != c.want {
			t.Errorf("Handed(%q, %q) = %q, want %q", c.by, c.to, got, c.want)
		}
	}
}
