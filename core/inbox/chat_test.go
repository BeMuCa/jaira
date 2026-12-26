package inbox

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
)

// chatClones is a bare remote with two clones, ada and grace, which write and
// fetch the inbox refs of one another.
func chatClones(t *testing.T) (ada, grace *gitref.Repo) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	bare := filepath.Join(root, "board.git")
	chatGit(t, root, "init", "--bare", "--quiet", bare)
	mk := func(name string) *gitref.Repo {
		dir := filepath.Join(root, name)
		chatGit(t, root, "clone", "--quiet", bare, dir)
		chatGit(t, dir, "config", "user.name", name)
		chatGit(t, dir, "config", "user.email", name+"@example.test")
		return &gitref.Repo{Dir: dir, Remote: "origin", AuthorName: name, AuthorEmail: name + "@example.test"}
	}
	return mk("ada"), mk("grace")
}

func chatGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.test",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.test",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

var chatT0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func sendMail(t *testing.T, from *gitref.Repo, to, sender string, at time.Duration, text string) {
	t.Helper()
	m := Mail{At: chatT0.Add(at), From: sender, Text: text}
	if err := Send(from, Slug(to), Slug(sender), m); err != nil {
		t.Fatal(err)
	}
}

// Both directions of one conversation come back merged, oldest first, each line
// marked with whether the reader wrote it.
func TestChatMergesBothDirectionsOldestFirst(t *testing.T) {
	ada, grace := chatClones(t)
	sendMail(t, grace, "ada", "grace", time.Minute, "hi ada")
	sendMail(t, ada, "grace", "ada", 2*time.Minute, "hi grace")
	sendMail(t, grace, "ada", "grace", 3*time.Minute, "second from grace")
	if err := ada.Fetch(); err != nil {
		t.Fatal(err)
	}

	got, err := Chat(ada, []string{Slug("ada")}, Slug("grace"))
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		text string
		out  bool
	}{{"hi ada", false}, {"hi grace", true}, {"second from grace", false}}
	if len(got) != len(want) {
		t.Fatalf("chat has %d lines, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].Text != w.text || got[i].Out != w.out {
			t.Errorf("line %d = %q out=%v, want %q out=%v", i, got[i].Text, got[i].Out, w.text, w.out)
		}
	}
}

// A conversation nobody has started is empty, not an error.
func TestChatWithNobodyIsEmpty(t *testing.T) {
	ada, _ := chatClones(t)
	got, err := Chat(ada, []string{Slug("ada")}, Slug("nobody"))
	if err != nil || len(got) != 0 {
		t.Errorf("chat with nobody: %+v, %v; want none and no error", got, err)
	}
}

// A line that does not parse is skipped; the readable lines of the same ref
// still come back.
func TestChatSkipsAnUnreadableLine(t *testing.T) {
	ada, grace := chatClones(t)
	sendMail(t, grace, "ada", "grace", time.Minute, "readable")
	if err := ada.Fetch(); err != nil {
		t.Fatal(err)
	}
	content, lease, err := grace.ReadInbox(Slug("ada"), Slug("grace"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grace.WriteInbox(Slug("ada"), Slug("grace"), append([]byte("not json\n"), content...), lease); err != nil {
		t.Fatal(err)
	}
	if err := ada.Fetch(); err != nil {
		t.Fatal(err)
	}
	got, err := Chat(ada, []string{Slug("ada")}, Slug("grace"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Text != "readable" {
		t.Errorf("chat %+v, want only the readable message", got)
	}
}

// A partner is listed from either direction: one who wrote to me, and one I
// wrote to who never wrote back.
func TestPartnersAreListedFromEitherDirection(t *testing.T) {
	ada, grace := chatClones(t)
	sendMail(t, grace, "ada", "grace", time.Minute, "to ada")
	sendMail(t, ada, "carol", "ada", time.Minute, "to carol")
	if err := ada.Fetch(); err != nil {
		t.Fatal(err)
	}
	got, err := Partners(ada, []string{Slug("ada")})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{Slug("carol"), Slug("grace")}; !slices.Equal(got, want) {
		t.Errorf("partners %v, want %v", got, want)
	}
}

// The names a reader holds are plain, but the refs are written under the slug
// of each name. Chat and Partners take slugs, so a second alias of the same
// person joins one conversation, and a person with no mail has none.
func TestChatReadsTheSlugsTheWriterUses(t *testing.T) {
	ada, grace := chatClones(t)
	mine := []string{Slug("ada"), Slug("Ada Lovelace")}
	sendMail(t, grace, "ada", "grace", time.Minute, "to ada")
	sendMail(t, grace, "Ada Lovelace", "grace", 2*time.Minute, "to the alias")
	if err := ada.Fetch(); err != nil {
		t.Fatal(err)
	}
	partners, err := Partners(ada, mine)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(partners, []string{Slug("grace")}) {
		t.Fatalf("partners %v, want only grace's slug", partners)
	}
	got, err := Chat(ada, mine, partners[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Text != "to ada" || got[1].Text != "to the alias" {
		t.Errorf("chat %+v, want both messages to either alias oldest first", got)
	}
	none, err := Chat(ada, mine, Slug("nobody"))
	if err != nil || len(none) != 0 {
		t.Errorf("chat with a person with no mail: %+v, %v; want none", none, err)
	}
}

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
