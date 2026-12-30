package cli

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/worker"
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

// spawnToolsOnPath is for a test whose 'worker start' reaches spawn.sh: it asks for a
// claude and a jaira on PATH, and a CI runner has neither.
func spawnToolsOnPath(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	buildJaira(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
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
	spawnToolsOnPath(t)
	laptop, server, onLaptop, onServer := twoOfOnePerson(t)
	id := workedOn(t, laptop, onServer)
	for _, args := range [][]string{{"worker", "start", id}, {"worker", "claim", id}} {
		if out, err := runAndSend(t, laptop, args...); exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "--here") {
			t.Errorf("%v: %v\n%s", args, err, out)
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
	pressed(t)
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

func TestNotedParent(t *testing.T) {
	dir, err := os.MkdirTemp("", "s") // t.TempDir is too long for a socket on some systems
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	sock := filepath.Join(dir, "1.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	dead := filepath.Join(filepath.Dir(sock), "2.sock")
	if err := os.WriteFile(dead, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	note := func(text string) string { return "- **2026-12-29 03:00 · t** — " + text + "\n" }
	for body, want := range map[string]string{
		note("parent session: uds:/gone") + note("parent session: `uds:"+sock+"`"): "uds:" + sock,
		note("parent session: uds:"+sock) + note("parent session: uds:/gone"):      "",
		note("parent session: uds:" + dead):                                        "",
		note("parent session: ticket"):                                             "",
		note("something else"):                                                     "",
		// A teammate's note names a session of theirs, not of this person's.
		"- **2026-12-29 03:00 · other** — parent session: uds:" + sock + "\n": "",
	} {
		if got := notedParent(&ticket.Ticket{Body: "## Progress\n\n" + body}, func(who string) bool { return who == "t" }); got != want {
			t.Errorf("%q: got %q", body, got)
		}
	}
}

func TestAStartElsewhereNeedsAHome(t *testing.T) {
	laptop, _, _, onServer := twoOfOnePerson(t)
	id := workedOn(t, laptop, "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("JAIRA_HOME", "")
	for _, what := range []string{"start", "continue"} {
		if _, err := runAndSend(t, laptop, "worker", what, id, "--on", onServer); err == nil || !strings.Contains(err.Error(), "no home directory") {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// Which computers there are cannot be read: that is not the same as none.
func TestADamagedPeerFileRefusesAStart(t *testing.T) {
	laptop, _, _, onServer := twoOfOnePerson(t)
	id := workedOn(t, laptop, onServer)
	var broken int
	err := filepath.WalkDir(os.Getenv("JAIRA_HOME"), func(path string, d os.DirEntry, err error) error {
		if err == nil && d.Name() == "remote-names.json" || err == nil && d.Name() == "known-keys.json" {
			broken++
			return os.WriteFile(path, []byte("{"), 0o600)
		}
		return err
	})
	if err != nil || broken == 0 {
		t.Fatalf("broke %d files: %v", broken, err)
	}
	if _, err := runAndSend(t, laptop, "worker", "claim", id); exitCode(err) != ExitValidation { // what stops spawn.sh
		t.Errorf("a ticket worked elsewhere was claimed: %v", err)
	}
	if out, err := runAndSend(t, laptop, "worker", "continue", id, "--here"); err == nil {
		t.Errorf("continue --here went on\n%s", out)
	}
}

// Without a home directory there is no list of clones, and a file of that name in the
// repository is not one.
func TestNoHomeReadsNoClonesFromTheRepository(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"HOME", "USERPROFILE", "JAIRA_HOME"} {
		t.Setenv(name, "")
	}
	if err := os.Mkdir("repos", 0o755); err != nil { // reading it would fail
		t.Fatal(err)
	}
	if got, err := otherClones("ABC123"); got != nil || err != nil {
		t.Errorf("%v, %v", got, err)
	}
}

// The worktrees of a bare repository are linked ones as well.
func TestOnlyTheMainCheckoutIsShared(t *testing.T) {
	dir := t.TempDir()
	main, bare := filepath.Join(dir, "main"), filepath.Join(dir, "bare.git")
	for _, args := range [][]string{
		{"init", "-q", main},
		{"-C", main, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "one"},
		{"-C", main, "worktree", "add", "-q", "-b", "a", filepath.Join(dir, "linked")},
		{"clone", "-q", "--bare", main, bare},
		{"-C", bare, "worktree", "add", "-q", "-b", "b", filepath.Join(dir, "of-bare")},
	} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
	}
	for name, want := range map[string]bool{"main": true, "linked": false, "of-bare": false} {
		if got := inMainCheckout(worker.Record{Worktree: filepath.Join(dir, name)}); got != want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// A start that finds no room writes nothing onto the ticket: else every start on another
// computer is refused until somebody takes it over.
func TestAStartWithoutRoomClaimsNothing(t *testing.T) {
	skipOnWindows(t)
	spawnToolsOnPath(t)
	laptop, _, _, _ := twoOfOnePerson(t)
	id := workedOn(t, laptop, "")
	if err := os.WriteFile(filepath.Join(os.Getenv("JAIRA_HOME"), "settings.json"), []byte(`{"max-workers":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	places := settings.WorkersDir()
	if err := os.MkdirAll(places, 0o755); err != nil {
		t.Fatal(err)
	}
	// A place held by a spawn.sh that still runs.
	held := fmt.Sprintf("ticket=OTHER1\nrepo=/x\nsince=2026-12-29T00:00\npid=%d\n", os.Getpid())
	if err := os.WriteFile(filepath.Join(places, "held.place"), []byte(held), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runAndSend(t, laptop, "worker", "start", id, "--starter", "claude-bg", "--no-parent")
	var code commandExit
	if !errors.As(err, &code) || code != 3 {
		t.Fatalf("start on a full machine: %v\n%s", err, out)
	}
	tk, _, err := ticketOnRef(id)
	if err != nil {
		t.Fatal(err)
	}
	if on, _ := workerOn(tk); on != "" {
		t.Errorf("the ticket names %s", on)
	}
}

// A take-over that is refused claims nothing and tells nobody to stop, and the commands
// it names work while the ticket still names the other computer.
func TestARefusedTakeOverStopsNobodyAndNamesCommandsThatWork(t *testing.T) {
	skipOnWindows(t)
	quickly(t)
	laptop, _, _, onServer := twoOfOnePerson(t)
	id := workedOn(t, laptop, onServer)
	recordWorker(t, laptop, ticket.Handle(id), "idle")
	_, err := runAndSend(t, laptop, "worker", "continue", id, "--here")
	there := "'jaira worker continue " + ticket.Handle(id) + "'"
	if exitCode(err) != ExitValidation || !strings.Contains(err.Error(), there) || strings.Contains(err.Error(), "worker start") {
		t.Errorf("continue --here: %v", err)
	}
	tk, _, err := ticketOnRef(id)
	if err != nil {
		t.Fatal(err)
	}
	if on, _ := workerOn(tk); on != inbox.TypedID(onServer) {
		t.Errorf("the ticket names %q, not the server any more", on)
	}
}
