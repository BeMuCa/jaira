package refsync_test

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// stamped returns content with its updated-at as named.
func stamped(t *testing.T, content, stamp string) string {
	t.Helper()
	d, err := ticket.ParseDoc([]byte(content))
	if err != nil {
		t.Fatal(err)
	}
	switch stamp {
	case "present":
		err = d.SetRaw(ticket.FieldUpdatedAt, ticket.FormatTime(time.Now().Add(-time.Hour)))
	case "missing":
		err = d.Remove(ticket.FieldUpdatedAt)
	case "unparseable":
		err = d.SetRaw(ticket.FieldUpdatedAt, "yesterday")
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(d.Bytes())
}

// onRef changes the ticket on the ref the way a tool without stamps would.
func onRef(t *testing.T, s side, id string, change func(string) string) {
	t.Helper()
	if err := s.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	content, lease, err := s.syncer.Repo.Read(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.syncer.Repo.Write(id, []byte(change(string(content))), lease); err != nil {
		t.Fatal(err)
	}
}

// Where the two stamps give no order and the file is not the ref's bytes, a
// write does not lease the current ref: nothing of the teammate's goes away.
func TestNoStampOrderNeverOverwritesTheRef(t *testing.T) {
	states := []string{"present", "missing", "unparseable"}
	for _, fileStamp := range states {
		for _, refStamp := range states {
			if fileStamp == "present" && refStamp == "present" {
				continue // the stamps give an order: ticketstates_test.go
			}
			for _, team := range []bool{true, false} {
				for _, fetch := range []bool{true, false} {
					name := "file-" + fileStamp + "/ref-" + refStamp
					if team {
						name += "/teammate"
					}
					if fetch {
						name += "/fetched"
					}
					t.Run(name, func(t *testing.T) {
						ada, grace, id, remote := bothHold(t)
						onRef(t, grace, id, func(c string) string { return stamped(t, c, refStamp) })
						if err := ada.syncer.Repo.Fetch(); err != nil {
							t.Fatal(err)
						}
						content, _, err := ada.syncer.Repo.Read(id)
						if err != nil {
							t.Fatal(err)
						}
						path := ticketPath(t, ada, id)
						file := strings.Replace(stamped(t, string(content), fileStamp), "- one", "- MINE", 1)
						if !strings.Contains(file, "MINE") {
							t.Fatalf("no body line to edit:\n%s", file)
						}
						put(t, path, file)
						if team {
							onRef(t, grace, id, func(c string) string {
								d, err := ticket.ParseDoc([]byte(c))
								if err != nil {
									t.Fatal(err)
								}
								if err := d.SetScalar("context", "TEAM"); err != nil {
									t.Fatal(err)
								}
								return string(d.Bytes())
							})
						}
						if fetch {
							if err := ada.syncer.Repo.Fetch(); err != nil {
								t.Fatal(err)
							}
						}
						before := remoteOf(t, remote, id)

						_, err = ada.store.Mutate(id, func(tk *ticket.Ticket) error {
							return tk.Doc().SetScalar("external", "ADA")
						})
						if err != nil {
							// Refused as stale: nothing was written.
							return
						}
						r := one(t, ada)
						switch {
						case r.Outcome == outbox.Held:
							if got := remoteOf(t, remote, id); got != before {
								t.Errorf("held, but the remote changed:\n%s", got)
							}
						case r.Merged: // goes out next
							sent(t, ada)
						default:
							t.Fatalf("leased over the ref or failed: %s %v", r.Outcome, r.Err)
						}
						has(t, "the file", fileOf(t, ada, id), "MINE", "external: ADA")
						if team {
							has(t, "the remote", remoteOf(t, remote, id), "context: TEAM")
							has(t, "the file", fileOf(t, ada, id), "TEAM")
						}
					})
				}
			}
		}
	}
}

// A file that is the ref's own bytes goes out unheld, stamps or none.
func TestFileEqualToTheRefIsSentUnheld(t *testing.T) {
	for _, stamp := range []string{"present", "missing", "unparseable"} {
		for _, crlf := range []bool{false, true} {
			t.Run(stamp, func(t *testing.T) {
				ada, grace, id, remote := bothHold(t)
				onRef(t, grace, id, func(c string) string { return stamped(t, c, stamp) })
				if err := ada.syncer.Repo.Fetch(); err != nil {
					t.Fatal(err)
				}
				content, _, err := ada.syncer.Repo.Read(id)
				if err != nil {
					t.Fatal(err)
				}
				file := string(content)
				if crlf {
					file = strings.ReplaceAll(file, "\n", "\r\n")
				}
				put(t, ticketPath(t, ada, id), file)
				setField(t, ada, id, "goal", "OURS")
				if r := one(t, ada); r.Outcome != outbox.Sent || r.Merged {
					t.Fatalf("want sent as it is, got %+v", r)
				}
				has(t, "the remote", remoteOf(t, remote, id), "goal: OURS")
			})
		}
	}
}

// The second of two flushes finds the entry gone: sent where the ref holds what
// it pushed, waiting only where it does not.
func TestEntryGoneIsSentWhenTheRefHoldsIt(t *testing.T) {
	ada, _, id, _ := bothHold(t)
	setField(t, ada, id, "goal", "OURS")
	pushed := fileOf(t, ada, id)
	sent(t, ada)
	for content, want := range map[string]outbox.Outcome{pushed: outbox.Sent, pushed + "never sent\n": outbox.Unsent} {
		rep := refsync.Report{Result: outbox.Result{ID: id, Kind: outbox.KindTicket, Op: outbox.OpWrite, Outcome: outbox.Rejected, Content: content}}
		refsync.MergeRefused(ada.syncer, &rep)
		if rep.Outcome != want || rep.Err != nil || rep.Winner != nil {
			t.Errorf("want %s, got %+v", want, rep)
		}
	}
}
