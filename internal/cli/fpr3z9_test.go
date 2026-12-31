package cli

import (
	"os"
	"path/filepath"
	"strings"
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

// On a board without a remote the file is the ticket and keeps its name; the
// heading follows the title.
func TestNewTitleRewritesTheHeading(t *testing.T) {
	dir := newTwoBoards(t)
	id := jsonCLI(t, dir, "create", "an  old title", "--goal", "g", "--context", "c", "--dod", "d")["handle"].(string)
	path := jsonCLI(t, dir, "show", id)["path"].(string)
	body := func() string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	heading := func(from, to string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(strings.Replace(body(), "\n# "+from+"\n", "\n# "+to+"\n", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustCLI(t, dir, "set", id, "title=new title")
	if !strings.Contains(body(), "\n# new title\n") {
		t.Errorf("heading did not follow:\n%s", body())
	}
	// Renamed by an older jaira: the heading still says what named the file.
	heading("new title", "An Old  Title")
	mustCLI(t, dir, "set", id, "title=new title")
	if !strings.Contains(body(), "\n# new title\n") {
		t.Errorf("setting the title again did not bring it up:\n%s", body())
	}
	heading("new title", "my own words")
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

// A writer that found the file before an export renamed it writes to the new one.
func TestAWriterWaitingBesideARenameLands(t *testing.T) {
	dir := newTwoBoards(t)
	id := jsonCLI(t, dir, "create", "t", "--goal", "g", "--context", "c", "--dod", "d")["id"].(string)
	s := ticketStore(t, dir)
	path := mustLoad(t, dir, id).Path
	unlock, err := s.LockTicket(id)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := s.Mutate(id, func(tk *ticket.Ticket) error {
			return ticket.AppendNote(tk.Doc(), "late", time.Now(), "ada")
		})
		done <- err
	}()
	// Long enough for the writer to have found the file and to wait.
	time.Sleep(500 * time.Millisecond)
	if err := os.Rename(path, strings.Replace(path, "-t.md", "-renamed.md", 1)); err != nil {
		t.Fatal(err)
	}
	unlock()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if n := len(ticket.Notes(mustLoad(t, dir, id).Body)); n != 1 {
		t.Errorf("%d notes landed", n)
	}
}

// Export never writes over a second file of the ticket that holds the new name.
func TestExportLeavesATakenNameAlone(t *testing.T) {
	clone, h, _ := exportBoard(t)
	mustCLI(t, clone, "claim", h)
	mustCLI(t, clone, "export", h)
	first := jsonCLI(t, clone, "show", h)["path"].(string)
	mustCLI(t, clone, "set", h, "title=zzz")
	other := filepath.Join(filepath.Dir(first), jsonCLI(t, clone, "show", h)["id"].(string)+"-zzz.md")
	if err := os.WriteFile(other, []byte("written by hand\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, clone, "export", h); err != nil {
		t.Logf("export: %v\n%s", err, out)
	}
	if b, err := os.ReadFile(other); err != nil || string(b) != "written by hand\n" {
		t.Errorf("the second file was written over: %q, %v", b, err)
	}
}
