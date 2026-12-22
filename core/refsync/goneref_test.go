package refsync_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// failGit puts a git on PATH that fails any call carrying arg, until restore.
func failGit(t *testing.T, arg string) (restore func()) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the git wrapper is a shell script")
	}
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not on PATH")
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nfor a; do [ \"$a\" = \"" + arg + "\" ] && exit 128; done\nexec \"" + real + "\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	old := os.Getenv("PATH")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+old)
	return func() { os.Setenv("PATH", old) }
}

// A file nobody can place in the ref's history is never pushed: not over the
// ref while it exists, and not as a new ref once somebody took it off.
func TestAWriteWithAnUnknownBaseNeverRecreatesOrOverwritesTheRef(t *testing.T) {
	stamp := func(set func(d *ticket.Doc) error) func(t *testing.T, file string) string {
		return func(t *testing.T, file string) string {
			d, err := ticket.ParseDoc([]byte(file))
			if err != nil {
				t.Fatal(err)
			}
			if err := set(d); err != nil {
				t.Fatal(err)
			}
			return string(d.Bytes())
		}
	}
	body := func(_ *testing.T, file string) string { return file + "- MINE\n" }
	for _, c := range []struct {
		name, fail string
		edit       func(*testing.T, string) string
	}{
		{"other updated-by", "", stamp(func(d *ticket.Doc) error { return d.SetScalar(ticket.FieldUpdatedBy, "somebody") })},
		{"history unreadable", "--reverse", body},
		{"ref unreadable", "show", body},
		{"changed updated-at", "", stamp(func(d *ticket.Doc) error { return d.SetRaw(ticket.FieldUpdatedAt, "2099-01-01T00:00:00Z") })},
		{"removed updated-at", "", stamp(func(d *ticket.Doc) error { return d.Remove(ticket.FieldUpdatedAt) })},
	} {
		for _, ref := range []string{"gone", "there"} {
			t.Run(c.name+"/"+ref, func(t *testing.T) {
				ada, grace, id, remote := bothHold(t)
				put(t, ticketPath(t, ada, id), c.edit(t, fileOf(t, ada, id)))
				if ref == "gone" {
					run(t, remote, "git", "update-ref", "-d", "refs/jaira/tickets/"+id)
				} else {
					setField(t, grace, id, "context", "TEAM")
					sent(t, grace)
					// Fetched only where the file stays newer than the ref.
					if c.fail != "" {
						fetch(t, ada)
					}
				}
				restore := func() {}
				if c.fail != "" {
					restore = failGit(t, c.fail)
				}
				_, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error {
					return tk.Doc().SetScalar("external", "ADA")
				})
				restore()
				if err != nil {
					if ref == "there" {
						return // refused outright: nothing was sent
					}
					t.Fatal(err)
				}
				reports := flush(t, ada)
				if ref == "gone" {
					if len(reports) != 1 || !reports[0].Gone {
						t.Errorf("want 'not sent, taken off the board', got %+v", reports)
					}
					if out := run(t, remote, "git", "for-each-ref", "refs/jaira/tickets/"+id); strings.TrimSpace(out) != "" {
						t.Errorf("the deleted ref is back: %s", out)
					}
					return
				}
				settle(t, ada, id)
				has(t, "the remote", remoteOf(t, remote, id), "TEAM")
			})
		}
	}
}
