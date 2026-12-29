package cli

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/remote"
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
	if out, err := runAndSend(t, laptop, "move", id, "--to", "done", "--force"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := runAndSend(t, laptop, "worker", "continue", id); err == nil || !strings.Contains(err.Error(), "no worker goes on") {
		t.Errorf("%v", err)
	}
}

func TestWasGivenBack(t *testing.T) {
	set, err := lane.LoadBoard(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	person := ""
	for _, l := range set.Lanes {
		if l.RequiresHumanExit || l.RequiresQuestion {
			person = l.ID
		}
	}
	if person == "" {
		t.Skip("no lane of a person in the built-in ones")
	}
	for _, c := range []struct {
		from, to string
		want     bool
	}{{person, "in-progress", true}, {person, "backlog", false}, {person, "done", false}, {"in-progress", "todo", false}, {"nowhere", "in-progress", false}} {
		if got := wasGivenBack(set, c.from, c.to); got != c.want {
			t.Errorf("%s -> %s: %v", c.from, c.to, got)
		}
	}
}
