package lane

import "testing"

// BandOf is the terminal board's snake rule.
func TestBandOf(t *testing.T) {
	ask := &Lane{ID: "human", RequiresQuestion: true}
	sign := &Lane{ID: "signoff", RequiresHumanExit: true}
	work := &Lane{ID: "work", Context: ContextShared}
	fresh := &Lane{ID: "review", Context: ContextFresh}
	done := &Lane{ID: "done", Terminal: true, RequiresQuestion: true}
	for _, c := range []struct {
		name  string
		l     *Lane
		known bool
		live  bool
		want  Band
	}{
		{"question lane, unclaimed", ask, true, false, BandHuman},
		{"signoff lane, unclaimed", sign, true, false, BandHuman},
		{"work lane, live claim", work, true, true, BandAgent},
		{"fresh lane, live claim", fresh, true, true, BandReview},
		{"work lane, no live claim", work, true, false, BandNone},
		{"terminal lane never", done, true, true, BandNone},
		{"unknown lane never", work, false, true, BandNone},
	} {
		if got := BandOf(c.l, c.known, c.live); got != c.want {
			t.Errorf("%s: band = %q, want %q", c.name, got, c.want)
		}
	}
}
