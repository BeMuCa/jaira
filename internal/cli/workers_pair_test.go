package cli

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/settings"
)

// setup runs 'jaira worker setup' with what a person types, without agent marks.
func setup(t *testing.T, dir, typed string, args ...string) (string, error) {
	t.Helper()
	on(t, dir)
	for _, k := range []string{"JAIRA_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDECODE"} {
		t.Setenv(k, "")
	}
	// The listener at the end would run until ended.
	old := systemctl
	systemctl = func(...string) error { return nil }
	t.Cleanup(func() { systemctl = old })
	var out strings.Builder
	cmd := newRoot("test")
	cmd.SetContext(context.Background())
	cmd.SetArgs(append([]string{"-C", dir, "worker", "setup"}, args...))
	cmd.SetIn(strings.NewReader(typed))
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	err := cmd.Execute()
	return out.String(), err
}

func codeOf(out string) string {
	_, rest, _ := strings.Cut(out, "code: ")
	code, _, _ := strings.Cut(rest, " ")
	return code
}

func TestWorkerSetupPairsTwoComputers(t *testing.T) {
	laptop, server := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	knowPerson(t, on(t, laptop), "grace")
	typedAtTerminal(t, true)

	// The new computer first: nothing to confirm yet, but its key is published.
	if out, err := setup(t, server, "\n", "--autostart"); err == nil {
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
	if out, err := setup(t, server, "\n", "--autostart"); err == nil {
		t.Fatalf("set up without a yes:\n%s", out)
	}
	if out, _ := setup(t, server, "", "--check"); !strings.Contains(out, "no computer may start workers here") {
		t.Fatalf("something was allowed without a yes:\n%s", out)
	}
	ran, err := setup(t, server, "y\n", "--autostart")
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
	}{{server, []string{"--autostart"}}, {laptop, []string{"--send"}}} {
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

func TestAutostartWithoutSystemdSaysSo(t *testing.T) {
	old := systemctl
	systemctl = func(...string) error { return errors.New("no bus") }
	t.Cleanup(func() { systemctl = old })
	if err := installListen(nil, nil); err == nil || !strings.Contains(err.Error(), "no systemd --user") {
		t.Errorf("got %v", err)
	}
}

func TestListenUnitQuotesPaths(t *testing.T) {
	got := listenUnit("/opt/my tools/jaira", `/home/a/50% "done"`, "/usr/bin")
	for _, want := range []string{`ExecStart="/opt/my tools/jaira" -C "/home/a/50%% \"done\"" worker listen`, `Environment="PATH=/usr/bin"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}
}
