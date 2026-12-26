package lane

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/shipped"
)

func olderTesting(t *testing.T, base *Lane) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "testing-catalogue-2fb8f177.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !shipped.Known(shippedKey(base), b) {
		t.Fatal("the testing fixture is not in core/shipped/shipped.sha256; regenerate it: scripts/shipped-history.sh --write")
	}
	return b
}

func builtinByID(t *testing.T, id string) *Lane {
	t.Helper()
	bs, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range bs {
		if b.ID == id {
			return b
		}
	}
	t.Fatalf("no built-in lane %q", id)
	return nil
}

// boardWithTesting is a board that holds testing (the default board leaves it
// off) with the older shipped file on disk. It returns the root and that path.
func boardWithTesting(t *testing.T) (string, string) {
	t.Helper()
	t.Setenv("JAIRA_HOME", t.TempDir())
	root := setUpBoard(t)
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	p, _, _, err := Add(root, set, "testing")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, olderTesting(t, builtinByID(t, "testing")), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, p
}

func refreshAction(t *testing.T, got []Refreshed, id string) string {
	t.Helper()
	for _, r := range got {
		if r.ID == id {
			return r.Action
		}
	}
	t.Fatalf("lane %q not in %+v", id, got)
	return ""
}

// Every lane this binary ships is a version jaira lists, or the next release
// reports its own lanes as edited. The failure prints the lines to append.
func TestEveryBuiltinLaneIsAShippedVersion(t *testing.T) {
	bs, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	var missing []string
	for _, b := range bs {
		raw, err := Bytes(b)
		if err != nil {
			t.Fatal(err)
		}
		key := shippedKey(b)
		if _, err := os.Stat(filepath.Join("..", "..", filepath.FromSlash(key))); err != nil {
			t.Errorf("%s: the key does not name a file in the repository: %v", b.ID, err)
		}
		if !shipped.Known(key, raw) {
			missing = append(missing, shipped.Line(key, raw))
		}
	}
	if len(missing) > 0 {
		t.Errorf("core/shipped/shipped.sha256 lacks the version of %d file(s) this build installs; run scripts/shipped-history.sh --write, or append:\n%s",
			len(missing), strings.Join(missing, "\n"))
	}
}

func TestRefreshShippedUpdatesAnOlderShippedLane(t *testing.T) {
	root, p := boardWithTesting(t)
	got, err := RefreshShipped(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if a := refreshAction(t, got, "testing"); a != RefreshUpdated {
		t.Errorf("testing: %q, want %q", a, RefreshUpdated)
	}
	for _, r := range got {
		if r.ID != "testing" && r.Action != RefreshUnchanged {
			t.Errorf("%s: %q, want unchanged", r.ID, r.Action)
		}
	}
	want, err := Bytes(builtinByID(t, "testing"))
	if err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(have) != string(want) {
		t.Error("the lane file is not the shipped one after the refresh")
	}
	again, err := RefreshShipped(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if a := refreshAction(t, again, "testing"); a != RefreshUnchanged {
		t.Errorf("second run: testing %q, want unchanged", a)
	}
}

func TestRefreshShippedLeavesAnEditedLaneAlone(t *testing.T) {
	root, p := boardWithTesting(t)
	edited := append(olderTesting(t, builtinByID(t, "testing")), []byte("\nAlso run the linter.\n")...)
	if err := os.WriteFile(p, edited, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := RefreshShipped(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if a := refreshAction(t, got, "testing"); a != RefreshSkipped {
		t.Errorf("testing: %q, want %q", a, RefreshSkipped)
	}
	have, _ := os.ReadFile(p)
	if string(have) != string(edited) {
		t.Error("an edited lane file was touched")
	}
}

func TestRefreshShippedIgnoresLanesItDoesNotShip(t *testing.T) {
	root, _ := boardWithTesting(t)
	custom := filepath.Join(ProjectLanesDir(root), "mine.md")
	body := "---\nid: mine\nname: Mine\nafter: todo\n---\n"
	if err := os.WriteFile(custom, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := RefreshShipped(root, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range got {
		if r.ID == "mine" {
			t.Errorf("a lane jaira does not ship was visited: %+v", r)
		}
	}
	have, _ := os.ReadFile(custom)
	if string(have) != body {
		t.Error("a lane jaira does not ship was touched")
	}
}

func TestRefreshShippedDryRunWritesNothing(t *testing.T) {
	root, p := boardWithTesting(t)
	older := olderTesting(t, builtinByID(t, "testing"))
	got, err := RefreshShipped(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if a := refreshAction(t, got, "testing"); a != RefreshUpdated {
		t.Errorf("testing: %q, want %q", a, RefreshUpdated)
	}
	have, _ := os.ReadFile(p)
	if string(have) != string(older) {
		t.Error("a dry run wrote the lane file")
	}
}

// A dry run writes no lane, so the agent note it previews has to come from
// the lanes as the refresh would leave them: the stale testing lane on disk
// owes test-verdict alone, the shipped one also hunt-verdict.
func TestPreviewRefreshReadsTheRefreshedLanes(t *testing.T) {
	root, p := boardWithTesting(t)
	before, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	rs, err := RefreshShipped(root, true)
	if err != nil {
		t.Fatal(err)
	}
	set, err := PreviewRefresh(root, rs)
	if err != nil {
		t.Fatal(err)
	}
	l, ok := set.Get("testing")
	if !ok {
		t.Fatal("testing missing from the preview")
	}
	if want := builtinByID(t, "testing").OutputProduces; strings.Join(l.OutputProduces, ",") != strings.Join(want, ",") {
		t.Errorf("preview testing produces %v, want the shipped %v", l.OutputProduces, want)
	}
	if after, _ := os.ReadFile(p); string(after) != string(before) {
		t.Error("PreviewRefresh wrote the lane file")
	}
}

// Whatever a person did to a lane, the notice depends on the version it was
// made from: an older one says something newer ships, the current one says
// nothing. The changed line is one both versions have.
func TestOriginFollowsTheVersionTheEditWasMadeFrom(t *testing.T) {
	base := builtinByID(t, "testing")
	current, err := Bytes(base)
	if err != nil {
		t.Fatal(err)
	}
	older := olderTesting(t, base)
	edits := map[string]func(string) string{
		"nothing":       func(s string) string { return s },
		"lines added":   func(s string) string { return s + "\nAlso run the linter.\nTwice.\n" },
		"line changed":  func(s string) string { return strings.Replace(s, "name: Testing", "name: Tests", 1) },
		"lines deleted": func(s string) string { ls := strings.SplitAfter(s, "\n"); return strings.Join(ls[:len(ls)*4/5], "") },
		"CRLF":          func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") },
		"creator line":  func(s string) string { return string(stampCreatorLine([]byte(s), "grace")) },
	}
	for name, edit := range edits {
		t.Run(name, func(t *testing.T) {
			if name != "nothing" && edit(string(older)) == string(older) {
				t.Fatal("the edit changed nothing")
			}
			if from, err := Origin("testing", []byte(edit(string(older))), current); err != nil || from == nil {
				t.Errorf("made from an older version: origin %q, err %v; want an older version", from, err)
			}
			if from, err := Origin("testing", []byte(edit(string(current))), current); err != nil || from != nil {
				t.Errorf("made from the current version: origin %.60q, err %v; want none", from, err)
			}
		})
	}
	for name, own := range map[string]string{
		"empty":             "",
		"a lane of its own": "---\nid: testing\nname: Testing\n---\n\n# Prompt\n\nAsk grace.\n",
	} {
		t.Run(name, func(t *testing.T) {
			if from, err := Origin("testing", []byte(own), current); err != nil || from != nil {
				t.Errorf("origin %.60q, err %v; want none", from, err)
			}
		})
	}
}

// Every released version of every lane, edited by one line, is told apart from
// the current one. A release that only touched the line edited here would be a
// tie, so the edit is an added line.
func TestOriginKnowsEveryReleasedVersion(t *testing.T) {
	bs, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range bs {
		current, err := Bytes(b)
		if err != nil {
			t.Fatal(err)
		}
		versions, err := shipped.LaneVersions(b.ID)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, v := range versions {
			if !shipped.Known(shippedKey(b), v) {
				t.Errorf("%s: an archived version is not in core/shipped/shipped.sha256", b.ID)
			}
			isCurrent := string(v) == string(current)
			found = found || isCurrent
			from, err := Origin(b.ID, append(append([]byte{}, v...), "\nmine\n"...), current)
			if err != nil {
				t.Fatal(err)
			}
			if (from == nil) != isCurrent {
				t.Errorf("%s %.12s: origin found = %v, want %v", b.ID, shipped.Line("", v), from != nil, !isCurrent)
			}
		}
		if !found {
			t.Errorf("core/shipped/lanes lacks the version of %s this build ships; run scripts/shipped-history.sh --write", b.ID)
		}
	}
}

func TestRefreshShippedIsQuietAboutAnEditOfTheCurrentVersion(t *testing.T) {
	root, p := boardWithTesting(t)
	current, err := Bytes(builtinByID(t, "testing"))
	if err != nil {
		t.Fatal(err)
	}
	edited := append(append([]byte{}, current...), "\nAlso run the linter.\n"...)
	if err := os.WriteFile(p, edited, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := RefreshShipped(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if a := refreshAction(t, got, "testing"); a != RefreshUnchanged {
		t.Errorf("testing: %q, want %q", a, RefreshUnchanged)
	}
	if have, _ := os.ReadFile(p); string(have) != string(edited) {
		t.Error("an edited lane file was touched")
	}
}

// An edit of any one line of the current version is still an edit of the
// current version, also where an older version lacks that very line.
func TestOriginIsQuietAboutAnyEditedLineOfTheCurrentVersion(t *testing.T) {
	bs, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range bs {
		t.Run(b.ID, func(t *testing.T) {
			t.Parallel()
			current, err := Bytes(b)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(current), "\n")
			for i, l := range lines {
				words := strings.Fields(l)
				if len(words) < 2 {
					continue // one word changed is the whole line: no trace is left of which
				}
				for name, edited := range map[string]string{
					"last word changed": strings.Join(append(append([]string{}, words[:len(words)-1]...), "mine"), " "),
					"word added":        l + " mine",
				} {
					lines[i] = edited
					from, err := Origin(b.ID, []byte(strings.Join(lines, "\n")), current)
					if err != nil {
						t.Fatal(err)
					}
					if from != nil {
						t.Errorf("%s line %d, %s (%q): taken for an older version", b.ID, i+1, name, edited)
					}
				}
				lines[i] = l
			}
		})
	}
}
