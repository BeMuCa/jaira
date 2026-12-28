package refsync_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

func ticketPath(t *testing.T, s side, id string) string {
	t.Helper()
	paths, _ := filepath.Glob(filepath.Join(s.store.TicketsDir(), id+"*.md"))
	if len(paths) != 1 {
		return filepath.Join(s.store.TicketsDir(), id+"-shared.md")
	}
	return paths[0]
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Every state of the file, the queued write and the ref: the teammate's text
// stays on the remote, and where a write is refused, 'pull' is the way out.
//
// The teammate writes first, so the file from before the merge carries the
// same stamp as the merged one would without a newer one of its own.
func TestNoFileStateLosesTheTeammatesTextOrSticks(t *testing.T) {
	for _, entry := range []string{"none", "queued", "held", "sent on the chain"} {
		for _, file := range []string{"current", "before-merge", "before-write", "old-buffer", "missing", "hand-edited", "crlf"} {
			for _, ref := range []string{"unchanged", "moved", "gone"} {
				t.Run(entry+"/"+file+"/"+ref, func(t *testing.T) {
					ada, grace, id, remote := bothHold(t)
					path := ticketPath(t, ada, id)
					beforeWrite := fileOf(t, ada, id)
					setField(t, grace, id, "context", "TEAM")
					if entry == "held" {
						setField(t, grace, id, "goal", "THEIRS")
					}
					sent(t, grace)
					setField(t, ada, id, "goal", "OURS")
					beforeMerge := fileOf(t, ada, id)
					if entry == "none" || entry == "queued" {
						offChain(t, ada, id)
					}
					one(t, ada) // merged, or held
					if entry == "none" {
						sent(t, ada)
					}
					if ref != "unchanged" {
						if err := grace.syncer.Repo.Fetch(); err != nil {
							t.Fatal(err)
						}
						content, lease, err := grace.syncer.Repo.Read(id)
						if err != nil {
							t.Fatal(err)
						}
						if ref == "gone" {
							err = grace.syncer.Repo.Delete(id, lease)
						} else {
							d, perr := ticket.ParseDoc(content)
							if perr != nil {
								t.Fatal(perr)
							}
							if err := d.SetScalar("question", "MOVED"); err != nil {
								t.Fatal(err)
							}
							if err := ticket.Touch(d, time.Now().Add(3*time.Second)); err != nil {
								t.Fatal(err)
							}
							_, err = grace.syncer.Repo.Write(id, d.Bytes(), lease)
						}
						if err != nil {
							t.Fatal(err)
						}
						if err := ada.syncer.Repo.Fetch(); err != nil {
							t.Fatal(err)
						}
					}
					current := fileOf(t, ada, id)
					switch file {
					case "before-merge":
						put(t, path, beforeMerge)
					case "before-write":
						put(t, path, beforeWrite)
					case "old-buffer": // a state jaira never saw
						put(t, path, beforeMerge+"- typed into an old buffer\n")
					case "missing":
						if err := os.Remove(path); err != nil {
							t.Fatal(err)
						}
					case "hand-edited":
						put(t, path, current+"- by hand\n")
					case "crlf":
						put(t, path, strings.ReplaceAll(current, "\n", "\r\n"))
					}

					mutate := func() error {
						_, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error {
							return tk.Doc().SetScalar("external", "ADA")
						})
						return err
					}
					if err := mutate(); err != nil {
						if file == "missing" && (entry == "none" || entry == "sent on the chain") && ref == "gone" {
							return // the ticket is deleted
						}
						if _, err := ada.syncer.Pull(id, false); err != nil {
							t.Fatalf("set refused, and pull too: %v", err)
						}
						if err := mutate(); err != nil {
							t.Fatalf("set still refused after pull: %v", err)
						}
					}
					for range 4 {
						for _, r := range flush(t, ada) {
							switch r.Outcome {
							case outbox.Held:
								resolve(t, ada, id)
							case outbox.Failed:
								t.Fatalf("flush failed: %v", r.Err)
							}
						}
					}
					if e, ok := ada.syncer.Pending(id); ok {
						t.Fatalf("still queued: %s", e.Content)
					}
					if ref == "gone" {
						return
					}
					got := remoteOf(t, remote, id)
					has(t, "the remote", got, "context: TEAM")
					if ref == "moved" {
						has(t, "the remote", got, "question: MOVED")
					}
					if strings.Contains(got, "merge-conflicts") {
						t.Errorf("conflict marks reached the remote:\n%s", got)
					}
				})
			}
		}
	}
}

// A held ticket whose file is gone or old comes back from the queued write,
// with both values in it.
func TestPullPutsTheQueuedWriteBack(t *testing.T) {
	ada, grace, id, _ := bothHold(t)
	before := fileOf(t, ada, id)
	setField(t, grace, id, "goal", "THEIRS")
	sent(t, grace)
	setField(t, ada, id, "goal", "OURS")
	one(t, ada)
	held := fileOf(t, ada, id)
	path := ticketPath(t, ada, id)
	put(t, path, before)

	_, err := ada.store.Mutate(id, func(*ticket.Ticket) error { return nil })
	if !errors.Is(err, ticket.ErrStale) || !strings.Contains(err.Error(), "jaira pull") {
		t.Fatalf("want stale naming pull, got %v", err)
	}
	got, err := ada.syncer.Pull(id, false)
	if err != nil {
		t.Fatal(err)
	}
	if fileOf(t, ada, id) != held {
		t.Errorf("not the held write:\n%s", fileOf(t, ada, id))
	}
	if kept, err := os.ReadFile(got.Kept); err != nil || string(kept) != before {
		t.Errorf("the replaced file was not kept: %v %q", err, got.Kept)
	}

	// Filed away here: the logbook has it, 'restore' is the way.
	if _, err := ada.store.Logbook(id, "ada", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ada.syncer.Pull(id, false); err == nil || !strings.Contains(err.Error(), "jaira restore") {
		t.Fatalf("want a refusal naming restore, got %v", err)
	}
}
