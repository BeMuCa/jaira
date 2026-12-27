package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestFetchNamesASkippedMilestoneOnce(t *testing.T) {
	var out bytes.Buffer
	printSkippedMilestones(&out, nil)
	if out.Len() != 0 {
		t.Errorf("nothing skipped, printed %q", out.String())
	}
	printSkippedMilestones(&out, []string{"K3F9QZ (why)"})
	if strings.Count(out.String(), "K3F9QZ") != 1 {
		t.Errorf("printed %q", out.String())
	}
}
