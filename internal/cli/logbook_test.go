package cli

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ticket"
)

// syncoutFixture builds a real git repository with a jaira store at its root
// and one ticket sitting in the terminal lane, its file committed alongside a
// commit naming the ticket by id — so 'jaira logbook' has something for git to
// find. Built at test runtime rather than as a committed fixture, per this
// repo's test conventions.
func syncoutFixture(t *testing.T) (dir, id string) {
	t.Helper()
	if !gitrepo.Available() {
		t.Skip("git is not on PATH")
	}
	dir = t.TempDir()
	t.Setenv("JAIRA_USER", "Alexander Sacharov")
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))

	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	run("init", "-q")
	run("config", "user.email", "fixture@example.com")
	run("config", "user.name", "Fixture")

	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	// Bypasses the gate deliberately: this test exercises 'jaira logbook', not
	// the pipeline that gets a ticket into the terminal lane.
	id = ticket.NewID(time.Now())
	tk, err := s.Create(map[string]string{
		ticket.FieldID:     id,
		ticket.FieldTitle:  "t",
		ticket.FieldStatus: "done",
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}

	run("add", ".")
	run("commit", "-q", "-m", "feat: implements "+id)
	return dir, tk.ID
}

func TestLogbookStampsCommitsBeforeMoving(t *testing.T) {
	dir, id := syncoutFixture(t)

	out, err := runCLI(t, dir, "logbook", id, "--json")
	if err != nil {
		t.Fatalf("logbook: %v\n%s", err, out)
	}
	var payload struct {
		Logged  bool     `json:"logged"`
		ID      string   `json:"id"`
		Handle  string   `json:"handle"`
		Path    string   `json:"path"`
		File    string   `json:"file"`
		Commits []string `json:"commits"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("unmarshal %q: %v", out, err)
	}
	if !payload.Logged {
		t.Errorf("logged = false, want true")
	}
	if payload.ID != id {
		t.Errorf("id = %q, want %q", payload.ID, id)
	}
	if payload.Handle != ticket.Handle(id) {
		t.Errorf("handle = %q, want %q", payload.Handle, ticket.Handle(id))
	}
	if len(payload.Commits) == 0 {
		t.Errorf("commits = %v, want at least the commit naming the ticket", payload.Commits)
	}
	if _, err := os.Stat(payload.Path); err != nil {
		t.Errorf("logged file not found at %q: %v", payload.Path, err)
	}
	if !strings.Contains(payload.Path, filepath.Join(".jaira", "logbook")) {
		t.Errorf("path = %q, want it under .jaira/logbook/", payload.Path)
	}

	// The commits are on the file BEFORE it moves: read the moved file's raw
	// frontmatter and confirm it carries them, not just the JSON payload.
	// Load can no longer find it by id — it has left the board — so the file
	// is read directly at the path the command reported.
	raw, err := os.ReadFile(payload.Path)
	if err != nil {
		t.Fatalf("reading the synced file: %v", err)
	}
	if !strings.Contains(string(raw), "commits:") {
		t.Errorf("synced ticket frontmatter = %q, want it to carry the stamped commits field", raw)
	}
}

func TestLogbookFolderIsInitialsAndDate(t *testing.T) {
	dir, id := syncoutFixture(t)

	if out, err := runCLI(t, dir, "logbook", id); err != nil {
		t.Fatalf("logbook: %v\n%s", err, out)
	}
	wantFolder := "as-" + time.Now().Format("20060102")
	if _, err := os.Stat(filepath.Join(dir, ".jaira", "logbook", wantFolder)); err != nil {
		t.Errorf(".jaira/logbook/%s does not exist: %v", wantFolder, err)
	}
}

func TestLogbookRefusesNonTerminalTicket(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	tk, err := s.Create(map[string]string{
		ticket.FieldID:     ticket.NewID(time.Now()),
		ticket.FieldTitle:  "t",
		ticket.FieldStatus: "todo",
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}

	out, err := runCLI(t, dir, "logbook", tk.ID, "--json")
	if err == nil {
		t.Fatalf("expected logbook of a non-terminal ticket to fail, got %s", out)
	}
	var ce *codedError
	if !errors.As(err, &ce) {
		t.Fatalf("error is not a codedError: %v", err)
	}
	if ce.code != ExitValidation {
		t.Errorf("code = %d, want %d", ce.code, ExitValidation)
	}
	if ce.reason != "not_terminal" {
		t.Errorf("reason = %q, want %q", ce.reason, "not_terminal")
	}
	if !strings.Contains(err.Error(), "todo") || !strings.Contains(err.Error(), "done") || !strings.Contains(err.Error(), "jaira move") {
		t.Errorf("error %q does not name the current lane, the terminal lane, and the move command", err)
	}
}

func TestLogbookWithNoArgumentListsLikeArchive(t *testing.T) {
	dir, id := syncoutFixture(t)

	if out, err := runCLI(t, dir, "logbook"); err != nil {
		t.Fatalf("bare logbook on an empty area: %v\n%s", err, out)
	} else if !strings.Contains(out, "logbook is empty") {
		t.Errorf("bare logbook on an empty area = %q, want it to say the area is empty", out)
	}

	if out, err := runCLI(t, dir, "logbook", id); err != nil {
		t.Fatalf("logbook: %v\n%s", err, out)
	}

	out, err := runCLI(t, dir, "logbook")
	if err != nil {
		t.Fatalf("bare logbook: %v\n%s", err, out)
	}
	if !strings.Contains(out, "jaira restore") {
		t.Errorf("bare logbook listing = %q, want it to end with the restore hint", out)
	}

	jout, err := runCLI(t, dir, "logbook", "--json")
	if err != nil {
		t.Fatalf("bare logbook --json: %v\n%s", err, jout)
	}
	var payload struct {
		Logbook []string `json:"logbook"`
		Count   int      `json:"count"`
	}
	if err := json.Unmarshal([]byte(jout), &payload); err != nil {
		t.Fatalf("unmarshal %q: %v", jout, err)
	}
	if payload.Count != 1 || len(payload.Logbook) != 1 {
		t.Errorf("bare logbook --json = %+v, want exactly one entry", payload)
	}
}

func TestLogbookTwoArgumentsIsUsageError(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}

	_, err = runCLI(t, dir, "logbook", "a", "b")
	if err == nil {
		t.Fatal("expected 'sync a b' to fail")
	}
	var ce *codedError
	if !errors.As(err, &ce) {
		t.Fatalf("error is not a codedError: %v", err)
	}
	if ce.code != ExitUsage {
		t.Errorf("code = %d, want %d", ce.code, ExitUsage)
	}
}

func TestArchiveStampsCommitsBeforeMoving(t *testing.T) {
	dir, id := syncoutFixture(t)

	out, err := runCLI(t, dir, "archive", id)
	if err != nil {
		t.Fatalf("archive: %v\n%s", err, out)
	}
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(s.ArchiveDir())
	if err != nil {
		t.Fatalf("reading archive dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("archive dir has %d entries, want 1", len(entries))
	}
	raw, err := os.ReadFile(filepath.Join(s.ArchiveDir(), entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "commits:") {
		t.Errorf("archived ticket frontmatter = %q, want it to carry a stamped commits field", raw)
	}
}

func TestLogbookAndSyncTasksBothResolve(t *testing.T) {
	dir := t.TempDir()
	if out, err := runCLI(t, dir, "logbook", "--help"); err != nil {
		t.Fatalf("sync --help: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "sync-tasks", "--help"); err != nil {
		t.Fatalf("sync-tasks --help: %v\n%s", err, out)
	}
}

// The bare listing shows what recently left the board, not the whole history:
// four weeks by default, --since to widen or narrow it, --since 0 for all of
// it — and it says how much it left out, so nothing on disk goes unmentioned.
func TestLogbookListsTheLastFourWeeksByDefault(t *testing.T) {
	dir, _ := syncoutFixture(t)
	lb := filepath.Join(dir, ".jaira", "logbook")
	now := time.Now()
	put := func(folder, file string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(lb, folder), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(lb, folder, file), []byte("---\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("as-"+now.AddDate(0, 0, -3).Format("20060102"), "recent.md")
	put("as-"+now.AddDate(0, 0, -20).Format("20060102"), "three-weeks.md")
	put("as-"+now.AddDate(0, 0, -60).Format("20060102"), "old.md")
	put("undated", "kept.md")

	out, err := runCLI(t, dir, "logbook")
	if err != nil {
		t.Fatalf("bare logbook: %v\n%s", err, out)
	}
	for _, want := range []string{"recent.md", "three-weeks.md", "kept.md", "1 older not listed", "--since 0"} {
		if !strings.Contains(out, want) {
			t.Errorf("bare logbook = %q, want it to contain %q", out, want)
		}
	}
	if strings.Contains(out, "old.md") {
		t.Errorf("bare logbook = %q, want the entry from sixty days ago left out", out)
	}

	out, err = runCLI(t, dir, "logbook", "--since", "1w")
	if err != nil {
		t.Fatalf("logbook --since 1w: %v\n%s", err, out)
	}
	if strings.Contains(out, "three-weeks.md") || !strings.Contains(out, "recent.md") || !strings.Contains(out, "2 older not listed") {
		t.Errorf("logbook --since 1w = %q, want only the recent and the undated entry, two left out", out)
	}

	jout, err := runCLI(t, dir, "logbook", "--since", "0", "--json")
	if err != nil {
		t.Fatalf("logbook --since 0 --json: %v\n%s", err, jout)
	}
	var payload struct {
		Logbook []string `json:"logbook"`
		Count   int      `json:"count"`
		Hidden  int      `json:"hidden"`
		Since   string   `json:"since"`
	}
	if err := json.Unmarshal([]byte(jout), &payload); err != nil {
		t.Fatalf("unmarshal %q: %v", jout, err)
	}
	if payload.Count != 4 || payload.Hidden != 0 || payload.Since != "" {
		t.Errorf("logbook --since 0 --json = %+v, want all four entries, none hidden, no since", payload)
	}

	jout, err = runCLI(t, dir, "logbook", "--json")
	if err != nil {
		t.Fatalf("logbook --json: %v\n%s", err, jout)
	}
	payload.Since = ""
	if err := json.Unmarshal([]byte(jout), &payload); err != nil {
		t.Fatalf("unmarshal %q: %v", jout, err)
	}
	if payload.Count != 3 || payload.Hidden != 1 || payload.Since == "" {
		t.Errorf("logbook --json = %+v, want three entries, one hidden, the since day named", payload)
	}
}

// Without --since the listing reaches back as far as logbook-days says — the
// same window the board shows — and --since still wins over it.
func TestLogbookListingFollowsLogbookDays(t *testing.T) {
	dir, _ := syncoutFixture(t)
	home := filepath.Join(dir, "settings-home")
	t.Setenv("JAIRA_HOME", home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(`{"logbook-days": 7}`), 0o644); err != nil {
		t.Fatal(err)
	}
	lb := filepath.Join(dir, ".jaira", "logbook")
	now := time.Now()
	for folder, file := range map[string]string{
		"as-" + now.AddDate(0, 0, -3).Format("20060102"):  "recent.md",
		"as-" + now.AddDate(0, 0, -20).Format("20060102"): "three-weeks.md",
	} {
		if err := os.MkdirAll(filepath.Join(lb, folder), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(lb, folder, file), []byte("---\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	out, err := runCLI(t, dir, "logbook")
	if err != nil {
		t.Fatalf("bare logbook: %v\n%s", err, out)
	}
	if !strings.Contains(out, "recent.md") || strings.Contains(out, "three-weeks.md") || !strings.Contains(out, "logbook-days 7") {
		t.Errorf("bare logbook with logbook-days 7 = %q, want only the entry from three days ago, the setting named", out)
	}

	out, err = runCLI(t, dir, "logbook", "--since", "4w")
	if err != nil {
		t.Fatalf("logbook --since 4w: %v\n%s", err, out)
	}
	if !strings.Contains(out, "three-weeks.md") || !strings.Contains(out, "--since 4w") {
		t.Errorf("logbook --since 4w = %q, want --since to win over logbook-days", out)
	}
}

func TestLogbookSinceRefusesWhatItCannotMean(t *testing.T) {
	dir, id := syncoutFixture(t)
	for _, args := range [][]string{
		{"logbook", "--since", "4"},
		{"logbook", "--since", "48h"},
		{"logbook", "--since", "-1w"},
		{"logbook", "--since", "1w", "--all"},
		{"logbook", "--since", "1w", id},
	} {
		if out, err := runCLI(t, dir, args...); err == nil {
			t.Errorf("%v succeeded, want a usage error\n%s", args, out)
		}
	}
}

// 'jaira dod --after-done' writes the step a person promised after acceptance,
// 'jaira logbook' refuses the ticket with exit 3 while it is open, and the
// same call that ticks it lets the ticket go.
func TestLogbookRefusesUntilAfterDoneStepsAreKept(t *testing.T) {
	dir, id := syncoutFixture(t)

	if out, err := runCLI(t, dir, "dod", id, "--after-done", "--add", "upload the video"); err != nil {
		t.Fatalf("dod --after-done --add: %v\n%s", err, out)
	}
	jout, err := runCLI(t, dir, "show", id, "--json")
	if err != nil {
		t.Fatalf("show: %v\n%s", err, jout)
	}
	var shown struct {
		AfterDone []map[string]any `json:"after_done_items"`
		DoD       []map[string]any `json:"dod_items"`
	}
	if err := json.Unmarshal([]byte(jout), &shown); err != nil {
		t.Fatalf("unmarshal %q: %v", jout, err)
	}
	if len(shown.AfterDone) != 1 || shown.AfterDone[0]["text"] != "upload the video" || len(shown.DoD) != 0 {
		t.Fatalf("show --json after_done_items = %v, dod_items = %v; want the step after done only", shown.AfterDone, shown.DoD)
	}

	out, err := runCLI(t, dir, "logbook", id)
	var ce *codedError
	if !errors.As(err, &ce) || ce.code != ExitValidation || ce.reason != "after_done_open" {
		t.Fatalf("logbook with an open after-done step = %v (%s), want exit %d after_done_open", err, out, ExitValidation)
	}
	if !strings.Contains(err.Error(), "upload the video") {
		t.Errorf("refusal %q does not name the open step", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, ".jaira", "logbook")); statErr == nil {
		if entries, _ := os.ReadDir(filepath.Join(dir, ".jaira", "logbook")); len(entries) > 0 {
			t.Errorf("the refused ticket was filed anyway: %v", entries)
		}
	}

	if out, err := runCLI(t, dir, "dod", id, "1", "--after-done", "--done", "--proof", "uploaded 14.12."); err != nil {
		t.Fatalf("dod 1 --after-done --done: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "logbook", id); err != nil {
		t.Fatalf("logbook after the step was kept: %v\n%s", err, out)
	}
}

func TestDoDRefusesPlanAndAfterDoneTogether(t *testing.T) {
	dir, id := syncoutFixture(t)
	_, err := runCLI(t, dir, "dod", id, "--plan", "--after-done", "--add", "x")
	var ce *codedError
	if !errors.As(err, &ce) || ce.code != ExitUsage {
		t.Fatalf("dod --plan --after-done = %v, want a usage error", err)
	}
}
