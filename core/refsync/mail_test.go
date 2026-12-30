package refsync_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/inbox"
)

// onHome makes the next calls run on this side's own computer: a home of its own,
// with a key of its own.
func onHome(t *testing.T, s side) side {
	t.Helper()
	t.Setenv("JAIRA_HOME", s.dir+"-home")
	return s
}

func mailIn(t *testing.T, s side) []inbox.Entry {
	t.Helper()
	onHome(t, s)
	if _, err := s.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	return entriesOf(t, s)
}

// twoWriters are ada and grace, each with a key on the people list. Grace has read
// the entry about ada's first key.
func twoWriters(t *testing.T) (ada, grace side) {
	t.Helper()
	ada, grace, _ = twoSides(t)
	ada.syncer.Me, grace.syncer.Me = []string{"ada"}, []string{"grace"}
	grace.syncer.IsMine = me("grace")
	sent(t, onHome(t, ada), "makes the board a shared one")
	for _, s := range []side{ada, grace, ada} {
		mailIn(t, s)
		if _, err := s.syncer.Mail().OpenMailbox(); err != nil {
			t.Fatal(err)
		}
	}
	es := entriesOf(t, onHome(t, grace))
	if len(es) != 1 || es[0].Kind != inbox.FirstKey {
		t.Fatalf("entries %+v, want the one about first keys", es)
	}
	if err := inbox.Ack(grace.syncer.RepoState(), es[0].Key); err != nil {
		t.Fatal(err)
	}
	return ada, grace
}

func write(t *testing.T, s side, to, text string) {
	t.Helper()
	onHome(t, s)
	m := inbox.Mail{To: to, Text: text, Ask: inbox.AskInfo, About: "master", Lang: "en"}
	if _, err := s.syncer.Mail().Send(m); err != nil {
		t.Fatal(err)
	}
}

// A message reaches its person with a fetch, once.
func TestAMessageArrivesInTheRecipientsInbox(t *testing.T) {
	ada, grace := twoWriters(t)
	write(t, ada, "grace", "look at this")
	for range 2 {
		got := mailIn(t, grace)
		if len(got) != 1 || got[0].Kind != inbox.Message || got[0].Text != "look at this" || got[0].From != "ada" {
			t.Fatalf("entries %+v, want one message from ada", got)
		}
	}
}

// What is wrong with messages is said once in the inbox and never stops a fetch:
// a ticket assigned afterwards is still recorded.
func TestBrokenMessagesDoNotStopAFetch(t *testing.T) {
	to, from := inbox.Slug("grace"), inbox.Slug("ada")
	for name, c := range map[string]struct {
		kind  inbox.Kind
		spoil func(t *testing.T, ada, grace side)
	}{
		"a line that is no message": {inbox.Forged, func(t *testing.T, ada, _ side) {
			if _, err := ada.syncer.Repo.WriteInbox(to, from, []byte("not json\n"), ""); err != nil {
				t.Fatal(err)
			}
		}},
		"a ref with no messages file": {inbox.Forged, func(t *testing.T, ada, _ side) {
			sha := run(t, ada.dir, "git", "commit-tree", "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "-m", "no messages file")
			run(t, ada.dir, "git", "push", "--quiet", "origin", strings.TrimSpace(sha)+":"+gitref.InboxRefName(to, from))
		}},
		"a damaged key file": {inbox.Unopened, func(t *testing.T, _, grace side) {
			if err := os.WriteFile(filepath.Join(grace.dir+"-home", inbox.MachineKeyFile), []byte("{"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			ada, grace := twoWriters(t)
			id := sent(t, onHome(t, ada), "assigned afterwards")
			c.spoil(t, ada, grace)
			for range 2 {
				if got := mailIn(t, grace); len(got) != 1 || got[0].Kind != c.kind {
					t.Fatalf("entries %+v, want one of kind %s", got, c.kind)
				}
			}
			assign(t, onHome(t, ada), id, "grace")
			assigned := false
			for _, e := range mailIn(t, grace) {
				assigned = assigned || e.ID == id
			}
			if !assigned {
				t.Error("the assignment after it is not recorded")
			}
		})
	}
}

// Offline nothing is published and nothing is said; the next try with the remote
// back does it.
func TestAKeyThatCouldNotBePublishedOfflineIsTriedAgain(t *testing.T) {
	ada, _, remote := twoSides(t)
	ada.syncer.Me = []string{"ada"}
	sent(t, onHome(t, ada), "makes the board a shared one")
	if err := os.Rename(remote, remote+".away"); err != nil {
		t.Fatal(err)
	}
	if err := ada.syncer.Repo.Fetch(); !errors.Is(err, gitref.ErrOffline) && !errors.Is(err, gitref.ErrNoRepo) {
		t.Fatalf("fetch from a remote that is gone: %v", err)
	}
	if got, err := ada.syncer.Mail().OpenMailbox(); got != inbox.MailboxWanted || err != nil {
		t.Errorf("a mailbox with no remote: %v, %v", got, err)
	}
	if did, _ := ada.syncer.PublishKey(); did {
		t.Error("a key was published with no remote")
	}
	if err := os.Rename(remote+".away", remote); err != nil {
		t.Fatal(err)
	}
	if did, _ := ada.syncer.PublishKey(); !did {
		t.Error("the key was not published once the remote was back")
	}
	if did, _ := ada.syncer.PublishKey(); did {
		t.Error("the key was published twice")
	}
}

// Who has no mailbox still gets everything a fetch records, and the fetch makes none.
func TestAnAssignmentArrivesWithoutAMailbox(t *testing.T) {
	ada, grace, _ := twoSides(t)
	ada.syncer.Me, grace.syncer.Me = []string{"ada"}, []string{"grace"}
	grace.syncer.IsMine = me("grace")
	id := sent(t, onHome(t, ada), "Rate limit the login")
	mailIn(t, grace)
	assign(t, onHome(t, ada), id, "grace")
	got := mailIn(t, grace)
	if len(got) != 1 || got[0].Kind != inbox.Assigned || got[0].ID != id {
		t.Errorf("entries %+v, want the assignment", got)
	}
	if did, _ := grace.syncer.PublishKey(); did {
		t.Error("the fetch made a mailbox")
	}
}
