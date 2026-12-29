package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/ticket"
)

// workedOn puts a new ticket of the laptop's into in-progress, as worked on the
// computer with that fingerprint ("" for none known), and returns its id.
func workedOn(t *testing.T, laptop, fingerprint string) string {
	t.Helper()
	on(t, laptop)
	handle := createTicket(t, laptop, "Ask me")
	for _, args := range [][]string{{"pull", handle}, {"move", handle, "--to", "in-progress", "--force"}} {
		if out, err := runAndSend(t, laptop, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(handle)
	if err != nil {
		t.Fatal(err)
	}
	if fingerprint != "" {
		if err := claimWorker(tk.ID, "", remote.Peer{Fingerprint: fingerprint}); err != nil {
			t.Fatal(err)
		}
		if err := bringUp(tk.ID); err != nil {
			t.Fatal(err)
		}
	}
	return tk.ID
}

func quickly(t *testing.T) {
	t.Helper()
	old := continueWait
	continueWait = 10 * time.Millisecond
	t.Cleanup(func() { continueWait = old })
}

// The ticket goes back whether or not the other computer is there, and the person is
// told what to do when it is not.
func TestAGiveBackSaysWhenTheOtherComputerIsSilent(t *testing.T) {
	quickly(t)
	laptop, _, _, onServer := twoOfOnePerson(t)
	id := workedOn(t, laptop, onServer)
	for _, args := range [][]string{{"move", id, "--to", "human", "--question", "red?", "--force"}, {"move", id, "--to", "in-progress"}} {
		if out, err := runAndSend(t, laptop, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		} else if args[3] == "in-progress" && (!strings.Contains(out, "does not answer") || !strings.Contains(out, "--here") || !strings.Contains(out, "was not pushed")) {
			t.Errorf("the give-back said\n%s", out)
		}
	}
	out, err := runAndSend(t, laptop, "worker", "continue", id, "--json")
	if err == nil || !strings.Contains(out, `"went": "silent"`) || !strings.Contains(out, onServer) {
		t.Errorf("continue: %v\n%s", err, out)
	}
	if _, err := runAndSend(t, laptop, "move", id, "--to", "human", "--question", "red?", "--force"); err != nil {
		t.Fatal(err)
	}
	if out, err := runAndSend(t, laptop, "move", id, "--to", "in-progress", "--no-continue"); err != nil || strings.Contains(out, "does not answer") {
		t.Errorf("--no-continue: %v\n%s", err, out)
	}
}

// Who works without workers gets none unasked.
func TestAGiveBackStartsNothingWhereNoWorkerIsKnown(t *testing.T) {
	laptop, _, _, _ := twoOfOnePerson(t)
	id := workedOn(t, laptop, "")
	if _, err := runAndSend(t, laptop, "move", id, "--to", "human", "--question", "red?", "--force"); err != nil {
		t.Fatal(err)
	}
	out, err := runAndSend(t, laptop, "move", id, "--to", "in-progress")
	if err != nil || strings.Contains(out, "goes on") {
		t.Errorf("%v\n%s", err, out)
	}
}

func TestATicketWorkedElsewhereGetsNoWorkerHere(t *testing.T) {
	laptop, server, onLaptop, onServer := twoOfOnePerson(t)
	id := workedOn(t, laptop, onServer)
	for _, args := range [][]string{{"worker", "start", id}, {"worker", "claim", id}} {
		if _, err := runAndSend(t, laptop, args...); exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "--here") {
			t.Errorf("%v: %v", args, err)
		}
	}
	on(t, server)
	if out, err := runAndSend(t, server, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, server, "worker", "claim", id); err != nil {
		t.Fatalf("claim on the computer that works it: %v\n%s", err, out)
	}

	// Two computers at the same moment: one gets it.
	at, err := (remoteHost{}).State(t.Context(), id)
	if err != nil || at.Blob == "" {
		t.Fatalf("%+v %v", at, err)
	}
	if err := claimWorker(id, at.Blob, remote.Peer{Fingerprint: onLaptop}); err != nil {
		t.Fatal(err)
	}
	if _, err := (remoteHost{}).Claim(t.Context(), id, at.Blob); !errors.Is(err, remote.ErrLost) {
		t.Errorf("the second claim: %v", err)
	}
	if now, err := (remoteHost{}).State(t.Context(), id); err != nil || now.Stand == at.Stand {
		t.Errorf("a take-over does not show: %+v %v", now, err)
	}
}

func TestATicketWithAPersonGetsNoWorker(t *testing.T) {
	laptop, _, _, onServer := twoOfOnePerson(t)
	id := workedOn(t, laptop, onServer)
	for _, to := range [][]string{{"human", "--question", "red?"}, {"done"}} {
		if out, err := runAndSend(t, laptop, append([]string{"move", id, "--force", "--to"}, to...)...); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if _, err := runAndSend(t, laptop, "worker", "continue", id); err == nil || !strings.Contains(err.Error(), "no worker goes on") {
			t.Errorf("in %s: %v", to[0], err)
		}
	}
}

// A computer that listed its workers well after it was written onto the ticket, and none
// of the ticket among them, keeps nobody else from starting one.
func TestATicketWhoseWorkerEndedIsFree(t *testing.T) {
	since := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	of := func(state string) []remote.Worker {
		return []remote.Worker{{Ticket: "ABC123", Role: "worker", State: state}}
	}
	for name, c := range map[string]struct {
		told remote.Computer
		want bool
	}{
		"none any more":    {remote.Computer{Listed: since.Add(time.Hour)}, true},
		"its claude ended": {remote.Computer{Listed: since.Add(time.Hour), Workers: of("gone")}, true},
		"still there":      {remote.Computer{Listed: since.Add(time.Hour), Workers: of("idle")}, false},
		"told before":      {remote.Computer{Listed: since.Add(-time.Hour)}, false},
		"may be starting":  {remote.Computer{Listed: since.Add(time.Minute)}, false},
		"never told":       {remote.Computer{}, false},
		"not all listed":   {remote.Computer{Listed: since.Add(time.Hour), Problem: "3 more workers run there"}, false},
	} {
		if got := toldItLeft(c.told, "ABC123", since); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestNotedParent(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "1.sock")
	if err := os.WriteFile(sock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	note := func(text string) string { return "- **2026-12-29 03:00 · t** — " + text + "\n" }
	for body, want := range map[string]string{
		note("parent session: uds:/gone") + note("parent session: `uds:"+sock+"`"): "uds:" + sock,
		note("parent session: uds:"+sock) + note("parent session: uds:/gone"):      "",
		note("parent session: ticket"):                                             "",
		note("something else"):                                                     "",
	} {
		if got := notedParent(&ticket.Ticket{Body: "## Progress\n\n" + body}); got != want {
			t.Errorf("%q: got %q", body, got)
		}
	}
}
