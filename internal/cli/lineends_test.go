package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

func boardHere(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A text with Windows line ends is stored with LF by every way in.
func TestEveryWayInStoresLF(t *testing.T) {
	for name, eol := range map[string]string{"CRLF": "\r\n", "CR": "\r"} {
		t.Run(name, func(t *testing.T) {
			dir := boardHere(t)
			text, want := "one"+eol+"two", "one\ntwo"
			id := jsonOf(t, dir, "create", "T", "--goal", text, "--context", text, "--dod", text, "--assignee", "al")["id"].(string)
			file := ticketFiles(t, dir)[0]
			check := func(step string) {
				t.Helper()
				raw, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(raw), "\r") {
					t.Errorf("after %s a carriage return is left:\n%q", step, raw)
				}
				if got := jsonOf(t, dir, "show", id); got["goal"] != want || got["context"] != want {
					t.Errorf("after %s goal = %q, context = %q", step, got["goal"], got["context"])
				}
			}
			check("create")
			for _, args := range [][]string{
				{"set", id, "goal=" + text, "context=" + text},
				{"note", id, text},
				{"dod", id, "--add", text},
				{"dod", id, "1", "--text", text},
				{"set", id, "assignee=berk"},
			} {
				if out, err := runCLI(t, dir, args...); err != nil {
					t.Fatalf("%q: %v\n%s", args, err, out)
				}
				check(args[0])
			}
		})
	}
}

func TestThePageStoresLF(t *testing.T) {
	for name, eol := range map[string]string{"CRLF": "\r\n", "CR": "\r"} {
		t.Run(name, func(t *testing.T) {
			b := newWriteBoard(t)
			body, err := json.Marshal(map[string]any{"title": "T", "goal": "one" + eol + "two", "context": "a" + eol + "b", "dod": []string{"d"}, "assignee": "grace"})
			if err != nil {
				t.Fatal(err)
			}
			id := b.want(200, "POST", "", "{"+b.follows()+","+string(body[1:]))["id"].(string)
			stored := func(step string) {
				for _, file := range ticketFiles(t, b.dir) {
					raw, err := os.ReadFile(file)
					if err != nil {
						t.Fatal(err)
					}
					if strings.Contains(string(raw), "\r") {
						t.Errorf("after %s a carriage return is left:\n%q", step, raw)
					}
				}
			}
			stored("create")
			text := quote("x" + eol + "y")
			b.want(200, "PATCH", "/"+id, `{"goal":`+text+`}`)
			b.want(200, "POST", "/"+id+"/notes", `{"text":`+text+`}`)
			b.want(200, "POST", "/"+id+"/dod", `{"section":"dod","items":[`+text+`]}`)
			stored("the edits")
		})
	}
}

// A ticket an older jaira wrote with carriage returns can be read and changed.
func TestATicketWithCarriageReturnsCanBeChanged(t *testing.T) {
	dir := boardHere(t)
	id := jsonOf(t, dir, "create", "T", "--goal", "GOAL", "--context", "CONTEXT", "--dod", "d", "--assignee", "al")["id"].(string)
	file := ticketFiles(t, dir)[0]
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	old := strings.NewReplacer("GOAL", "\"one\r\\ntwo\"", "CONTEXT", "a\rb").Replace(string(raw))
	if err := os.WriteFile(file, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"note", id, "n"}, {"set", id, "assignee=berk"}, {"dod", id, "1", "--done", "--proof", "p"}} {
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Fatalf("%q: %v\n%s", args, err, out)
		}
	}
	got := jsonOf(t, dir, "show", id)
	if got["goal"] != "one\ntwo" || got["context"] != "a\nb" || got["assignee"] != "berk" {
		t.Errorf("goal = %q, context = %q, assignee = %q", got["goal"], got["context"], got["assignee"])
	}
}

// Its carriage returns do not hide that a file is older than its ref: the
// history is asked for the file as it is, not as it was mended.
func TestAWriteOnAnOldFileWithCarriageReturnsStartsFromItsRef(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	h := ticketIn(t, clone, "T")
	id := jsonOf(t, clone, "show", h)["id"].(string)
	repo := &gitref.Repo{Dir: clone}
	write := func(old, new string) {
		t.Helper()
		raw, lease, err := repo.Read(id)
		if err != nil {
			t.Fatal(err)
		}
		changed := strings.Replace(string(raw), old, new, 1)
		if changed == string(raw) {
			t.Fatalf("no %q in\n%s", old, raw)
		}
		if _, err := repo.Write(id, []byte(changed), lease); err != nil {
			t.Fatal(err)
		}
	}
	write("\nstatus: backlog\n", "\nstatus: backlog\nmodel-tier: \"a\r\\nb\"\n")
	if out, err := runCLI(t, clone, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	write("\nstatus: backlog\n", "\nstatus: todo\n") // in the same second, elsewhere
	mustCLI(t, clone, "note", h, "on top")
	flushRefs()
	if r := remoteTicket(t, clone, id); r.Status != "todo" {
		t.Errorf("the note put the old lane back on the ref: %s", r.Status)
	}
}
