package cli

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestListenUnit(t *testing.T) {
	got := listenUnit("/opt/my $tools/jaira", `/home/a/50% "done"`, []string{"PATH=/usr/bin", "JAIRA_HOME=/j$h"})
	for _, want := range []string{
		`ExecStart="/opt/my $tools/jaira" -C "/home/a/50%% \"done\"" worker listen`,
		`Environment="PATH=/usr/bin"`, `Environment="JAIRA_HOME=/j$h"`,
		// Neither a stop, a restart nor one worker out of memory ends the others.
		"\nKillMode=process\n", "\nOOMPolicy=continue\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}
}

func TestListenUnitEnv(t *testing.T) {
	got := unitEnv([]string{"PATH=/usr/bin", "JAIRA_USER=ada", "JAIRA_BRANCH_PREFIX=fix", "GIT_SSH_COMMAND=ssh -i k",
		"SSH_AUTH_SOCK=/tmp/agent", "JAIRA_SESSION_ID=s", "JAIRA_HOME=", "EDITOR=vi"})
	want := []string{"GIT_SSH_COMMAND=ssh -i k", "JAIRA_BRANCH_PREFIX=fix", "JAIRA_USER=ada", "PATH=/usr/bin"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// --autostart sets the service up, and refuses without systemd or where the
// service would not reach the remote; a refusal writes no unit.
func TestWorkerSetupAutostart(t *testing.T) {
	oldCtl, oldRun, oldPath, oldSettle := systemctl, asService, unitPath, settleFor
	t.Cleanup(func() { systemctl, asService, unitPath, settleFor = oldCtl, oldRun, oldPath, oldSettle })
	settleFor = 0
	laptop, server := twoBoards(t)
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("JAIRA_BRANCH_PREFIX", "fix")
	t.Setenv("JAIRA_USER", "ada")
	knowPerson(t, on(t, laptop), "grace")
	typedAtTerminal(t, true)
	// The pair first: the new computer's key, then the yes on the sender.
	if out, err := setup(t, server, "\n"); err == nil {
		t.Fatalf("set up alone:\n%s", out)
	}
	if out, err := setup(t, laptop, "y\n", "--send"); err != nil {
		t.Fatalf("send: %v\n%s", err, out)
	}
	if out, err := setup(t, server, "y\n", "--autostart", "--check"); err == nil {
		t.Fatalf("--autostart with --check:\n%s", out)
	}

	var calls []string
	var noSystemd, noRemote error
	systemctl = func(args ...string) error {
		calls = append(calls, strings.Join(args, " "))
		if args[0] == "show-environment" {
			return noSystemd
		}
		return nil
	}
	// The manager's config directory, not the shell's, is where the unit belongs.
	managers := t.TempDir()
	unitPath = func() (string, error) {
		return filepath.Join(managers, "systemd", "user.control") + " /run/user/1/systemd/user.control\n", nil
	}
	asService = func(env []string, args ...string) error {
		if !slices.Contains(env, "JAIRA_BRANCH_PREFIX=fix") || !slices.Contains(args, "ls-remote") {
			t.Errorf("probe %q %q", env, args)
		}
		return noRemote
	}
	units := func() []string {
		m, _ := filepath.Glob(filepath.Join(managers, "systemd", "user", "*.service"))
		return m
	}
	noSystemd = errors.New("no bus")
	if out, err := setup(t, server, "y\n", "--autostart"); err == nil || !strings.Contains(err.Error(), "no systemd --user") {
		t.Fatalf("without systemd: %v\n%s", err, out)
	}
	noSystemd, noRemote = nil, errors.New("Permission denied (publickey)")
	if out, err := setup(t, server, "", "--autostart"); err == nil || !strings.Contains(err.Error(), "Permission denied") || len(units()) != 0 {
		t.Fatalf("without the remote: %v %v\n%s", err, units(), out)
	}
	noRemote, calls = nil, nil
	out, err := setup(t, server, "", "--autostart")
	if err != nil {
		t.Fatalf("autostart: %v\n%s", err, out)
	}
	if len(units()) != 1 {
		t.Fatalf("units: %v", units())
	}
	b, err := os.ReadFile(units()[0])
	if err != nil || !strings.Contains(string(b), `"JAIRA_BRANCH_PREFIX=fix"`) {
		t.Errorf("unit: %v\n%s", err, b)
	}
	name := filepath.Base(units()[0])
	for _, want := range []string{"daemon-reload", "enable " + name, "restart " + name} {
		if !slices.Contains(calls, want) {
			t.Errorf("no %q in %q", want, calls)
		}
	}
	if !strings.Contains(out, name) {
		t.Errorf("output names no unit:\n%s", out)
	}
}

// The real asService against a systemd-run that only writes down what it was given:
// the values on stdin as they are and never on the command line, "$" doubled in the
// arguments.
func TestAsServiceCommandLine(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a shell script stands in for systemd-run")
	}
	dir := t.TempDir()
	said := filepath.Join(dir, "said")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" >'" + said + "'\ncat >>'" + said + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "systemd-run"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	value := `GIT_SSH_COMMAND=sshpass -p "se cret" \ $HOME ssh `
	if err := asService([]string{value}, "git", "-C", "/a/${HOME}"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(said)
	got := string(b)
	if err != nil || strings.Count(got, "se cret") != 1 || !strings.HasSuffix(got, "\n"+value+"\n") || !strings.Contains(got, "\n/a/$${HOME}\n") {
		t.Errorf("%v\n%s", err, got)
	}
}
