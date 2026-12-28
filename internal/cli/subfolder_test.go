package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// subfolderBoard is a clone whose board lies in a folder of it.
func subfolderBoard(t *testing.T) (sub string) {
	t.Helper()
	t.Setenv("JAIRA_USER", "ada")
	sub = filepath.Join(cloneWithRemotes(t, "origin"), "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	mustCLI(t, sub, "init")
	return sub
}

// onBothSides reads the ticket off its ref here and off the remote.
func onBothSides(t *testing.T, sub, id string) *ticket.Ticket {
	t.Helper()
	if _, _, err := (&gitref.Repo{Dir: sub}).ReadNewest(id); err != nil {
		t.Errorf("the ticket is not on its ref here: %v", err)
	}
	return remoteTicket(t, sub, id)
}

func TestATicketCreatedInASubfolderIsThere(t *testing.T) {
	sub := subfolderBoard(t)
	mustCLI(t, sub, "create", "in a subfolder")
	flushRefs()
	if tk := onBothSides(t, sub, onlyRefID(t, sub)); tk.Title != "in a subfolder" {
		t.Errorf("title %q", tk.Title)
	}
}

// Each command starts from a ticket the remote has already, so none of them
// leans on create.
func TestAWriteInASubfolderKeepsTheTicket(t *testing.T) {
	const id = "01MAXTTQCNVRWZZJKMWQ2XBQ9C"
	const file = "---\nid: " + id + "\ntitle: a ticket\nstatus: backlog\ncreator: ada\n---\n\n# a ticket\n"
	for name, c := range map[string]struct {
		args  []string
		holds func(*ticket.Ticket) bool
	}{
		"note":  {[]string{"note", id, "found it"}, func(r *ticket.Ticket) bool { return strings.Contains(r.Body, "found it") }},
		"set":   {[]string{"set", id, "goal=a goal"}, func(r *ticket.Ticket) bool { return r.Goal == "a goal" }},
		"move":  {[]string{"move", id, "--to", "todo", "--force"}, func(r *ticket.Ticket) bool { return r.Status == "todo" }},
		"claim": {[]string{"claim", id}, func(r *ticket.Ticket) bool { return r.ClaimedBy != "" }},
	} {
		for _, offline := range []bool{false, true} {
			way := name
			if offline {
				way += " offline, then fetch"
			}
			t.Run(way, func(t *testing.T) {
				sub := subfolderBoard(t)
				if _, err := (&gitref.Repo{Dir: sub}).Write(id, []byte(file), ""); err != nil {
					t.Fatal(err)
				}
				if offline {
					url := strings.TrimSpace(gitOut(t, sub, "remote", "get-url", "origin"))
					gitRun(t, sub, "remote", "set-url", "origin", "http://127.0.0.1:1/none")
					mustCLI(t, sub, c.args...)
					flushRefs()
					gitRun(t, sub, "remote", "set-url", "origin", url)
					mustCLI(t, sub, "fetch")
				} else {
					mustCLI(t, sub, c.args...)
				}
				flushRefs()
				if tk := onBothSides(t, sub, id); !c.holds(tk) {
					t.Errorf("the change is not on the remote: %+v", tk)
				}
			})
		}
	}
}

// A deletion still goes through from a subfolder.
func TestADeletedTicketInASubfolderIsGone(t *testing.T) {
	sub := subfolderBoard(t)
	mustCLI(t, sub, "create", "to delete")
	flushRefs()
	id := onlyRefID(t, sub)
	mustCLI(t, sub, "delete", id, "--force")
	flushRefs()
	if out := gitOut(t, sub, "ls-remote", "origin", gitref.Root+"*"); strings.Contains(out, id) {
		t.Errorf("still on the remote:\n%s", out)
	}
}

func TestMilestonesAndEpicsInASubfolderAreKept(t *testing.T) {
	sub := subfolderBoard(t)
	mustCLI(t, sub, "create", "a member")
	flushRefs()
	id := onlyRefID(t, sub)
	for _, args := range [][]string{
		{"milestone", "create", "round-one"}, {"milestone", "add", "round-one", id},
		{"epic", "create", "login"}, {"epic", "add", "login", id},
		{"fetch"},
	} {
		mustCLI(t, sub, args...)
		flushRefs()
	}
	for _, kind := range []string{gitref.MilestonePrefix, gitref.EpicPrefix} {
		here := strings.Fields(gitOut(t, sub, "for-each-ref", "--format=%(objectname)", kind))
		there := strings.Fields(gitOut(t, sub, "ls-remote", "origin", kind+"*"))
		if len(here) != 1 || len(there) != 2 || here[0] != there[0] {
			t.Fatalf("%s: here %v, on the remote %v", kind, here, there)
		}
		// Every file of the commit, whatever folder git runs in.
		if out := gitOut(t, sub, "show", "--format=", here[0]); !strings.Contains(out, id) {
			t.Errorf("%s does not name the ticket:\n%s", kind, out)
		}
	}
	onBothSides(t, sub, id)

	// Another clone reads both off the remote, in the same subfolder.
	grace := filepath.Join(t.TempDir(), "grace")
	gitRun(t, sub, "clone", "--quiet", strings.TrimSpace(gitOut(t, sub, "remote", "get-url", "origin")), grace)
	grace = filepath.Join(grace, "sub")
	if err := os.MkdirAll(grace, 0o755); err != nil {
		t.Fatal(err)
	}
	mustCLI(t, grace, "init")
	mustCLI(t, grace, "fetch")
	for _, kind := range []string{"milestone", "epic"} {
		if got := jsonOf(t, grace, kind, "ls"); got["count"] != float64(1) {
			t.Errorf("%s ls in the other clone: %v", kind, got)
		}
	}
}
