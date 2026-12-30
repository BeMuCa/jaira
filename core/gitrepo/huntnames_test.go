package gitrepo

import (
	"slices"
	"strings"
	"testing"
)

// The closing line is pasted into a shell inside quotes: nothing in a name may
// run there or break the line, and the list reads back the same names.
func TestHuntFileNamesCannotRunInAShell(t *testing.T) {
	names := []string{"a b.go", "$(rm -rf x).go", "`id`.go", `q"'\!.go`, "new\nline\t.go", "100%25.go", "no\u00a0break.go", "bad\xff.go", "Ümlaut.go"}
	line := JoinHuntFiles(names)
	if strings.ContainsAny(line, "$`\"'!\n\t") || strings.Contains(strings.ReplaceAll(line, `\ `, ""), `\`) {
		t.Errorf("unsafe line: %q", line)
	}
	if got := splitHuntFiles(line); !slices.Equal(got, names) {
		t.Errorf("read back %q", got)
	}
	if !strings.Contains(line, "Ümlaut.go") {
		t.Errorf("an ordinary name was changed: %q", line)
	}
}
