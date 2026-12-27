package milestone

import (
	"strings"
	"testing"
)

func TestSafeFile(t *testing.T) {
	long := strings.Repeat("ü", 300)
	for _, c := range []struct{ key, file, want string }{
		{"K3F9QZ", "Größe & Übergabe-K3F9QZ.md", "Größe & Übergabe-K3F9QZ.md"},
		{"K3F9QZ", "console-K3F9QZ.md", "console-K3F9QZ.md"},
		{"K3F9QZ", "../../x-K3F9QZ.md", "x-K3F9QZ.md"},
		{"K3F9QZ", `a?*"<>|b-K3F9QZ.md`, "a-b-K3F9QZ.md"},
		{"K3F9QZ", "/.md", "milestone-K3F9QZ.md"},
		{"K3F9QZ", "CON.x-K3F9QZ.md", "milestone-K3F9QZ.md"},
		{"K3F9QZ", "a\xff-K3F9QZ.md", "a-K3F9QZ.md"},
		{"K3F9QZ", "../a-M7P2RT.md", "a-M7P2RT-K3F9QZ.md"},
		{"K3F9QZ", long + "-K3F9QZ.md", strings.Repeat("ü", 51) + "-K3F9QZ.md"},
		{"K3F9QZ", "b.md", "b-K3F9QZ.md"},
		{"K3F9QZ", "b-M7P2RT.md", "b-M7P2RT-K3F9QZ.md"},
		{"K3F9QZ", "K3F9QZ.md", "K3F9QZ-K3F9QZ.md"},
		{"K3F9QZ", "b-k3f9qz.md", "b-k3f9qz-K3F9QZ.md"},
		{"q4", "anything.md", "q4.md"},
		{"nul", "nul.md", "nul-" + LegacyID("nul") + ".md"},
		{"a/b", "a/b.md", "a-b-" + LegacyID("a/b") + ".md"},
	} {
		got := SafeFile(c.key, c.file)
		if got != c.want {
			t.Errorf("SafeFile(%q, %q) = %q, want %q", c.key, c.file, got, c.want)
		}
		if IsID(c.key) && SafeFile(c.key, got) != got {
			t.Errorf("%q does not stay as it is", got)
		}
	}
	// Two refs whose names clean up to the same label.
	if SafeFile("K3F9QZ", "a:b.md") == SafeFile("M7P2RT", "a/b.md") || SafeFile("a/b", "") == SafeFile("a|b", "") {
		t.Error("two refs form the same name")
	}
}
