package cli

import (
	"encoding/json"
	"testing"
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
