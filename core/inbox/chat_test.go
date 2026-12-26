package inbox

import (
	"strings"
	"testing"
)

func TestMentionsAreTheNamesAfterAnAtSignEachOnce(t *testing.T) {
	got := Mentions("see @GK1QGT and @q4-release. then @GK1QGT again, mail me@ nobody")
	want := []string{"GK1QGT", "q4-release"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("Mentions = %q, want %q", got, want)
	}
	if got := Mentions("no mention here"); len(got) != 0 {
		t.Errorf("Mentions of plain text = %q, want none", got)
	}
}
