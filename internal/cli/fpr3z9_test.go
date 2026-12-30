package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

func TestDoDRewordAndTodoTakeTheProofAway(t *testing.T) {
	dir := newTwoBoards(t)
	id := jsonCLI(t, dir, "create", "t", "--goal", "g", "--context", "c", "--dod", "one", "--assignee", "berk")["handle"].(string)
	item := func() map[string]any {
		return jsonCLI(t, dir, "show", id)["dod_items"].([]any)[0].(map[string]any)
	}
	tick := func() { mustCLI(t, dir, "dod", id, "1", "--done", "--proof", "old proof") }
	for _, tc := range []struct {
		name        string
		args        []string
		done        bool
		proof, said string
	}{
		{"reword", []string{"--text", "other"}, false, "", "unticked, proof removed"},
		{"same words", []string{"--text", "other"}, true, "old proof", ""},
		{"typo", []string{"--text", "othr", "--keep"}, true, "old proof", ""},
		{"reword with a new proof", []string{"--text", "two", "--done", "--proof", "new"}, true, "new", "proof removed"},
		{"todo", []string{"--todo"}, false, "", "proof removed"},
		{"todo kept", []string{"--todo", "--keep"}, false, "old proof", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tick()
			out := output(t, dir, append([]string{"dod", id, "1"}, tc.args...)...)
			got := item()
			if got["done"] != tc.done || got["proof"] != tc.proof {
				t.Errorf("done %v proof %q, want %v %q", got["done"], got["proof"], tc.done, tc.proof)
			}
			if tc.said != "" && !strings.Contains(out, tc.said) {
				t.Errorf("output does not say %q:\n%s", tc.said, out)
			}
		})
	}
	if body := jsonCLI(t, dir, "show", id)["body"].(string); !strings.Contains(body, "and the proof: old proof") {
		t.Errorf("the removed proof is on no note:\n%s", body)
	}
}

func TestNewTitleRenamesHeadingAndFileOfAFileBoard(t *testing.T) {
	dir := newTwoBoards(t)
	id := jsonCLI(t, dir, "create", "alter titel", "--goal", "g", "--context", "c", "--dod", "d")["handle"].(string)
	files := func() []string {
		m, err := filepath.Glob(filepath.Join(dir, ".jaira", "tickets", "*.md"))
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	mustCLI(t, dir, "set", id, "title=new title")
	if f := files(); len(f) != 1 || !strings.HasSuffix(f[0], "-new-title.md") {
		t.Fatalf("files: %v", f)
	}
	body := func() string { b, _ := os.ReadFile(files()[0]); return string(b) }
	if !strings.Contains(body(), "\n# new title\n") {
		t.Errorf("heading did not follow:\n%s", body())
	}

	// Renamed by an older jaira: the heading still says what named the file.
	old := files()[0]
	stale := strings.Replace(body(), "\n# new title\n", "\n# Alter Titel\n", 1)
	if err := os.WriteFile(old, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(old, strings.Replace(old, "-new-title.md", "-alter-titel.md", 1)); err != nil {
		t.Fatal(err)
	}
	mustCLI(t, dir, "set", id, "title=new title")
	if !strings.Contains(body(), "\n# new title\n") || !strings.HasSuffix(files()[0], "-new-title.md") {
		t.Errorf("setting the title again did not bring it up: %v\n%s", files(), body())
	}

	// One written by hand stays.
	hand := strings.Replace(body(), "\n# new title\n", "\n# my own words\n", 1)
	if err := os.WriteFile(files()[0], []byte(hand), 0o644); err != nil {
		t.Fatal(err)
	}
	mustCLI(t, dir, "set", id, "title=third")
	if !strings.Contains(body(), "\n# my own words\n") {
		t.Errorf("a hand-written heading was replaced:\n%s", body())
	}
}

func TestExportAndHookRenameTheFileOfARetitledTicket(t *testing.T) {
	hookBin(t)
	for name, commitIt := range map[string]func(t *testing.T, dir string){
		"git add": func(t *testing.T, dir string) {
			gitRun(t, dir, "add", "a.go")
			gitRun(t, dir, "commit", "--quiet", "-m", "x")
		},
		"commit <path>": func(t *testing.T, dir string) {
			gitRun(t, dir, "commit", "--quiet", "-m", "x", "--", "a.go")
		},
	} {
		t.Run(name, func(t *testing.T) {
			clone, h, id := exportBoard(t)
			mustCLI(t, clone, "claim", h)
			code(t, clone, "a.go", "one")
			gitRun(t, clone, "add", "-N", "a.go")
			commitIt(t, clone)
			mustCLI(t, clone, "set", h, "title=another name")
			code(t, clone, "a.go", "two")
			commitIt(t, clone)
			carriesTheRef(t, clone, id)
			if got := gitOut(t, clone, "ls-tree", "--name-only", "HEAD", ".jaira/tickets/"); !strings.Contains(got, "-another-name.md") {
				t.Errorf("file in the commit: %s", got)
			}
			if got := output(t, clone, "show", h, "--full"); !strings.Contains(got, "# another name") {
				t.Errorf("heading did not follow:\n%s", got)
			}
		})
	}
}

// A heading left behind by an older rename, on a ticket whose file name says
// nothing about it: the ref still knows the title it was.
func TestSettingTheTitleAgainReadsTheRefHistory(t *testing.T) {
	clone, h, _ := exportBoard(t)
	mustCLI(t, clone, "claim", h)
	mustCLI(t, clone, "set", h, "title=second")
	past := newSyncer(ticketStore(t, clone), []string{"ada"}, shownName).PastTitles(jsonCLI(t, clone, "show", h)["id"].(string))
	if len(past) == 0 || past[0] != "a change" {
		t.Fatalf("past titles: %v", past)
	}
}

func TestTasksAndTagsUseTheLanesOfTheTicketsOwnBoard(t *testing.T) {
	dir := newTwoBoards(t)
	lanes := filepath.Join(dir, ".jaira", "boards", "video", "lanes")
	// The other board ends in a lane today's board does not have.
	for name, body := range map[string]string{
		"published.md": "---\nid: published\nname: Published\nafter: render\nprecedence: 50\nterminal: true\n---\n",
		"done.md":      "---\nid: done\nname: Done\nafter: published\nprecedence: 60\n---\n",
		"order":        "script\nrender\npublished\ndone\n",
	} {
		if err := os.WriteFile(filepath.Join(lanes, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for title, lane := range map[string]string{"finished one": "published", "open one": "done"} {
		id := jsonCLI(t, dir, "create", title, "--board", "video", "--goal", "g", "--context", "c", "--dod", "d", "--tag", "x", "--assignee", "berk")["handle"].(string)
		path := jsonCLI(t, dir, "show", id)["path"].(string)
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(b), "status: script", "status: "+lane, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := output(t, dir, "tasks")
	if strings.Contains(out, "finished one") || !strings.Contains(out, "open one") {
		t.Errorf("tasks:\n%s", out)
	}
	row := jsonCLI(t, dir, "tags")["tags"].([]any)[0].(map[string]any)
	if row["open"] != float64(1) {
		t.Errorf("tags: %v", row)
	}
}

func output(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := runCLI(t, dir, args...)
	if err != nil {
		t.Fatalf("jaira %v: %v\n%s", args, err, out)
	}
	return out
}

// A writer that found the file before a rename writes to the new one.
func TestANoteBesideARetitleLands(t *testing.T) {
	dir := newTwoBoards(t)
	id := jsonCLI(t, dir, "create", "t", "--goal", "g", "--context", "c", "--dod", "d")["handle"].(string)
	gitRun(t, dir, "init", "--quiet")
	gitRun(t, dir, "add", "-A")
	s := ticketStore(t, dir)
	s.Actor = "ada"
	const writers = 20
	var wg sync.WaitGroup
	errs := make(chan error, 2*writers)
	for i := range writers {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, err := s.Mutate(id, func(tk *ticket.Ticket) error {
				return tk.Doc().SetScalar(ticket.FieldTitle, fmt.Sprintf("title %d", i))
			})
			errs <- err
		}()
		go func() {
			defer wg.Done()
			_, err := s.Mutate(id, func(tk *ticket.Ticket) error {
				return ticket.AppendNote(tk.Doc(), fmt.Sprintf("note %d.", i), time.Now(), "ada")
			})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	if got := len(ticket.Notes(mustLoad(t, dir, id).Body)); got != writers {
		t.Errorf("%d notes of %d landed", got, writers)
	}
	// git was told of each rename: one file, and nothing left untracked.
	if st := gitOut(t, dir, "ls-files", "--others", "--", ".jaira/tickets"); st != "" {
		t.Errorf("untracked ticket files: %s", st)
	}
	if st := gitOut(t, dir, "ls-files", "--", ".jaira/tickets"); strings.Count(st, ".md") != 1 {
		t.Errorf("tracked ticket files: %s", st)
	}
}
