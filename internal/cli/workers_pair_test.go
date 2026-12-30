package cli

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/settings"
)

// setup runs 'jaira worker setup' with what a person types, without agent marks.
func setup(t *testing.T, dir, typed string, args ...string) (string, error) {
	t.Helper()
	on(t, dir)
	for _, k := range []string{"JAIRA_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDECODE"} {
		t.Setenv(k, "")
	}
	var out strings.Builder
	cmd := newRoot("test")
	// The listener at the end of a run goes on until its context ends.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd.SetContext(ctx)
	cmd.SetArgs(append([]string{"-C", dir, "worker", "setup"}, args...))
	cmd.SetIn(strings.NewReader(typed))
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	err := cmd.Execute()
	return out.String(), err
}

func codeOf(out string) string {
	_, rest, _ := strings.Cut(out, "code: ")
	code, _, _ := strings.Cut(rest, " - ")
	return code
}

func TestWorkerSetupPairsTwoComputers(t *testing.T) {
	laptop, server := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	knowPerson(t, on(t, laptop), "grace")
	typedAtTerminal(t, true)

	// The new computer first: nothing to confirm yet, but its key is published.
	if out, err := setup(t, server, "\n"); err == nil {
		t.Fatalf("set up alone:\n%s", out)
	}
	// --check on the laptop says what is missing and publishes nothing.
	out, err := setup(t, laptop, "", "--check")
	if err != nil || !strings.Contains(out, "->") {
		t.Fatalf("check: %v\n%s", err, out)
	}
	// A wrong or empty answer allows nothing.
	if out, err := setup(t, laptop, "n\n", "--send"); err == nil {
		t.Fatalf("send without a yes:\n%s", out)
	}
	sent, err := setup(t, laptop, "y\n", "--send")
	if err != nil {
		t.Fatalf("send: %v\n%s", err, sent)
	}
	if out, err := setup(t, server, "\n"); err == nil {
		t.Fatalf("set up without a yes:\n%s", out)
	}
	if out, _ := setup(t, server, "", "--check"); !strings.Contains(out, "no computer may start workers here") {
		t.Fatalf("something was allowed without a yes:\n%s", out)
	}
	ran, err := setup(t, server, "y\n")
	if err != nil {
		t.Fatalf("run: %v\n%s", err, ran)
	}
	if codeOf(sent) == "" || codeOf(sent) != codeOf(ran) {
		t.Errorf("codes differ: %q and %q", codeOf(sent), codeOf(ran))
	}
	limit, _ := settings.WorkerLimit()
	if limit < 1 {
		t.Errorf("no worker limit set")
	}

	// A second run on each side asks nothing and succeeds.
	for _, c := range []struct {
		dir  string
		args []string
	}{{server, nil}, {laptop, []string{"--send"}}} {
		if out, err := setup(t, c.dir, "", c.args...); err != nil || strings.Contains(out, "[y/N]") {
			t.Errorf("second run %v: %v\n%s", c.args, err, out)
		}
	}
	// The command of the other side says it is on the wrong computer.
	for _, c := range []struct {
		dir  string
		args []string
	}{{server, []string{"--send"}}, {laptop, nil}} {
		if out, err := setup(t, c.dir, "y\ny\n", c.args...); err == nil || !strings.Contains(err.Error(), "this computer") {
			t.Errorf("wrong computer %v: %v\n%s", c.args, err, out)
		}
	}
}

// One person under two git names: the new computer is asked who they are before its
// key goes anywhere, and the pair comes together. The sender is never asked.
func TestWorkerSetupPairsUnderTwoGitNames(t *testing.T) {
	laptop, server := twoBoards(t)
	t.Setenv("JAIRA_USER", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for dir, name := range map[string]string{laptop: "ada", server: "grace"} {
		for k, v := range map[string]string{"user.name": name, "user.email": name + "@example.org"} {
			if out, err := exec.Command("git", "-C", dir, "config", k, v).CombinedOutput(); err != nil {
				t.Fatal(err, string(out))
			}
		}
	}
	typedAtTerminal(t, true)
	knowPerson(t, on(t, laptop), "linus")
	// The laptop has its key up already, as opening the board does.
	if out, err := runAndSend(t, on(t, laptop), "worker", "allow"); err != nil {
		t.Fatal(err, out)
	}

	first, err := setup(t, server, "ada\ny\n")
	if err != nil {
		t.Fatalf("new computer: %v\n%s", err, first)
	}
	sent, err := setup(t, laptop, "y\n", "--send")
	if err != nil || strings.Contains(sent, "If one of these is you") {
		t.Fatalf("send: %v\n%s", err, sent)
	}
	if codeOf(sent) == "" || codeOf(sent) != codeOf(first) {
		t.Errorf("codes differ:\n%s\n%s", first, sent)
	}
	out, err := setup(t, laptop, "", "--check")
	if err != nil || !strings.Contains(out, "nothing to allow") || strings.Contains(out, "max-workers") {
		t.Errorf("check on the sender advises what it refuses: %v\n%s", err, out)
	}
}

// A computer that may read the board and not write it is not set up: its key is on
// no list the other computer reads.
func TestWorkerSetupFailsWhenTheKeyIsNotPushed(t *testing.T) {
	laptop, server := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	knowPerson(t, on(t, laptop), "grace")
	typedAtTerminal(t, true)
	out, err := exec.Command("git", "-C", server, "remote", "get-url", "origin").Output()
	if err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(strings.TrimSpace(string(out)), "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := setup(t, server, "y\n"); err == nil || !strings.Contains(err.Error(), "did not reach the people list") {
		t.Errorf("got %v\n%s", err, got)
	}
}
