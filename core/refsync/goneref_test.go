package refsync_test

import (
	"os"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// failGit puts a git on PATH that fails any call carrying arg, until restore.
func failGit(t *testing.T, arg string) (restore func()) {
	t.Helper()
	old := os.Getenv("PATH")
	t.Setenv("FAIL", arg)
	wrapGit(t, `#!/bin/sh
for a; do [ "$a" = "$FAIL" ] && exit 128; done
exec "$REAL" "$@"
`)
	return func() { t.Setenv("PATH", old) }
}

// A file nobody can place in the ref's history is never pushed: not over the
// ref while it exists, and not as a new ref once somebody took it off.
func TestAWriteWithAnUnknownBaseNeverRecreatesOrOverwritesTheRef(t *testing.T) {
	field := func(key, val string) func(*testing.T, string) string {
		return func(t *testing.T, file string) string { return fm(t, file, key, val) }
	}
	body := func(_ *testing.T, file string) string { return file + "- MINE\n" }
	for _, c := range []struct {
		name, fail string
		edit       func(*testing.T, string) string
	}{
		{"other updated-by", "", field(ticket.FieldUpdatedBy, "somebody")},
		{"history unreadable", "--reverse", body},
		{"ref unreadable", "show", body},
		{"changed updated-at", "", field(ticket.FieldUpdatedAt, "2099-01-01T00:00:00Z")},
		{"removed updated-at", "", func(t *testing.T, file string) string { return stamped(t, file, "missing") }},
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
				_, err := ada.store.Mutate(id, setting("external", "ADA"))
				restore()
				if err != nil {
					if ref == "there" || c.fail == "show" {
						return // refused outright: nothing was sent
					}
					t.Fatal(err)
				}
				reports := flush(t, ada)
				if ref == "gone" {
					if len(reports) != 1 || !reports[0].OffBoard {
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
