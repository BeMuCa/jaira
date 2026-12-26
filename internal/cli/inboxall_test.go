package cli

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
)

func TestInboxAllAcksEverythingAndRefusesAck(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace := twoBoards(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("baseline fetch: %v\n%s", err, out)
	}
	knowPerson(t, ada, "grace")
	for _, text := range []string{"one", "two"} {
		if out, err := runAndSend(t, ada, "msg", "grace", text); err != nil {
			t.Fatalf("msg: %v\n%s", err, out)
		}
	}
	if out, err := runCLI(t, grace, "inbox", "--all"); err != nil {
		t.Fatalf("inbox --all: %v\n%s", err, out)
	}

	out, err := runCLI(t, grace, "inbox", "--json")
	if err != nil {
		t.Fatalf("inbox --json: %v\n%s", err, out)
	}
	var got struct {
		Entries []json.RawMessage `json:"entries"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(got.Entries) != 0 {
		t.Errorf("inbox after --all still has %d entries: %s", len(got.Entries), out)
	}

	if out, err := runCLI(t, grace, "inbox", "--all", "--ack", "anything"); err == nil || exitCode(err) != ExitUsage {
		t.Errorf("inbox --all --ack: err %v, want exit %d\n%s", err, ExitUsage, out)
	}
}

// An entry another worktree's fetch records between the load and the ack was
// never shown, so --all must leave it waiting.
func TestInboxAllLeavesAnEntryRecordedAfterItLoaded(t *testing.T) {
	dir := t.TempDir()
	if _, err := inbox.Record(dir, inbox.Entry{Key: "loaded", Kind: inbox.Assigned, ID: "AAAAAA", From: "alex", At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	st, err := inbox.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inbox.Record(dir, inbox.Entry{Key: "late", Kind: inbox.Assigned, ID: "BBBBBB", From: "alex", At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := ackLoaded(dir, st.Entries); err != nil {
		t.Fatal(err)
	}
	after, err := inbox.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Entries) != 1 || after.Entries[0].Key != "late" {
		t.Errorf("entries after acking the loaded inbox %v, want only late", after.Entries)
	}
}
