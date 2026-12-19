package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/service"
	"github.com/BeMuCa/jaira/core/web"
)

// fakeSvc stands in for the machine: a home of its own, a command runner that
// records what it was asked and an answer for /api/hello that changes once the
// service was restarted. Nothing here reaches the real service manager.
type fakeSvc struct {
	mu       sync.Mutex
	cmds     []string
	failOn   string
	restarts int
	// hello is what the service answers before a restart, and after one
	// unless stuck is set.
	before, after web.Hello
	stuck, down   bool
	// idle: nothing answers until the service was started, as on a machine
	// that has no board running.
	idle bool
	// foreign: the port a jaira web of someone else, not the service, answers on.
	foreign int
	// stopped: the service was stopped and not started since.
	stopped bool
	// taskExists: the Windows scheduled task is registered.
	taskExists bool
	m          service.Manager
}

func newFakeSvc(t *testing.T, goos string) *fakeSvc {
	t.Helper()
	f := &fakeSvc{before: web.Hello{PID: 10, Version: "1.0.0"}, after: web.Hello{PID: 11, Version: "1.3.0"}}
	f.m = service.Manager{GOOS: goos, Home: t.TempDir(), UID: 501, User: `PC\ann`, Run: f.run}
	prevM, prevH := serviceManager, serviceHello
	prevS, prevR, prevP, prevG := serviceStartWait, serviceRestartWait, servicePoll, serviceStopWait
	serviceManager = func() (service.Manager, error) { return f.m, nil }
	serviceHello = func(port int) (web.Hello, bool) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch {
		case port == f.foreign:
			return web.Hello{PID: 99, Version: "1.0.0"}, true
		case f.down, f.stopped, f.idle && f.restarts == 0:
			return web.Hello{}, false
		case f.restarts > 0 && !f.stuck:
			return f.after, true
		}
		return f.before, true
	}
	serviceStartWait, serviceRestartWait, servicePoll, serviceStopWait = 100*time.Millisecond, 100*time.Millisecond, 5*time.Millisecond, 20*time.Millisecond
	t.Cleanup(func() {
		serviceManager, serviceHello = prevM, prevH
		serviceStartWait, serviceRestartWait, servicePoll, serviceStopWait = prevS, prevR, prevP, prevG
	})
	return f
}

func (f *fakeSvc) run(name string, args ...string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	line := name + " " + strings.Join(args, " ")
	if strings.HasPrefix(line, "schtasks /Query") {
		if f.taskExists {
			return nil, nil
		}
		return nil, errors.New("not found")
	}
	f.cmds = append(f.cmds, line)
	if strings.Contains(line, "restart") || strings.Contains(line, "kickstart") || strings.HasPrefix(line, "schtasks /Run") {
		f.restarts++
	}
	switch {
	case strings.HasPrefix(line, "systemctl --user stop"), strings.HasPrefix(line, "launchctl bootout"), strings.HasPrefix(line, "schtasks /End"):
		f.stopped = true
	case strings.Contains(line, "start"), strings.HasPrefix(line, "launchctl bootstrap"), strings.HasPrefix(line, "schtasks /Run"), strings.Contains(line, "kickstart"):
		f.stopped = false
	}
	if f.failOn != "" && strings.HasPrefix(line, f.failOn) {
		return []byte("boom"), errors.New("exit 1")
	}
	return nil, nil
}

func (f *fakeSvc) ran() string { return strings.Join(f.cmds, "\n") }

func TestWebServiceRefusals(t *testing.T) {
	for _, tc := range []struct {
		goos string
		args []string
		want string
		code int
	}{
		{"linux", []string{"--install-service", "--uninstall-service"}, "cannot be used together", ExitUsage},
		{"linux", []string{"--install-service", "--port", "0"}, "fixed port", ExitUsage},
		{"freebsd", []string{"--install-service"}, "freebsd", ExitUsage},
		{"plan9", []string{"--install-service", "--port", "4747"}, "plan9", ExitUsage},
	} {
		f := newFakeSvc(t, tc.goos)
		out, err := runCLI(t, t.TempDir(), append([]string{"web"}, tc.args...)...)
		if err == nil || exitCode(err) != tc.code || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s %v: exit %d, %v (%s); want %d naming %q", tc.goos, tc.args, exitCode(err), err, out, tc.code, tc.want)
		}
		if len(f.cmds) != 0 {
			t.Errorf("%s %v: ran %v", tc.goos, tc.args, f.cmds)
		}
		if _, err := os.Stat(filepath.Join(f.m.Home, ".config")); err == nil {
			t.Errorf("%s %v: wrote into the home", tc.goos, tc.args)
		}
	}
}

func TestWebInstallAndUninstallService(t *testing.T) {
	f := newFakeSvc(t, "linux")
	f.idle = true
	out, err := runCLI(t, t.TempDir(), "web", "--install-service", "--port", "4748")
	if err != nil {
		t.Fatalf("install: %v\n%s", err, out)
	}
	unit := f.m.File()
	b, err := os.ReadFile(unit)
	if err != nil || !strings.Contains(string(b), "web --no-open --port 4748") {
		t.Fatalf("unit %s: %v\n%s", unit, err, b)
	}
	for _, want := range []string{"enable jaira-web.service", "restart jaira-web.service"} {
		if !strings.Contains(f.ran(), want) {
			t.Errorf("did not run %q:\n%s", want, f.ran())
		}
	}
	for _, want := range []string{unit, "answering at http://127.0.0.1:4748/", "enable-linger", "web.log"} {
		if !strings.Contains(out, want) {
			t.Errorf("install output lacks %q:\n%s", want, out)
		}
	}

	out, err = runCLI(t, t.TempDir(), "web", "--uninstall-service")
	if err != nil || !strings.Contains(out, "removed") {
		t.Fatalf("uninstall: %v\n%s", err, out)
	}
	if _, err := os.Stat(unit); err == nil {
		t.Error("unit still there")
	}
	// nothing left: says so, exits 0
	out, err = runCLI(t, t.TempDir(), "web", "--uninstall-service")
	if err != nil || !strings.Contains(out, "no service is installed") {
		t.Errorf("second uninstall: %v\n%s", err, out)
	}
}

// A jaira web in a terminal holds the port: the service's copy would exit 0 on
// it and never be restarted, so nothing is installed and the command fails.
func TestWebInstallServiceRefusesAServedPort(t *testing.T) {
	f := newFakeSvc(t, "linux")
	out, err := runCLI(t, t.TempDir(), "web", "--install-service")
	if err == nil || exitCode(err) != ExitError || !strings.Contains(err.Error(), "already served") {
		t.Fatalf("exit %d, %v\n%s", exitCode(err), err, out)
	}
	if len(f.cmds) != 0 {
		t.Errorf("ran %v", f.cmds)
	}
	if _, err := os.Stat(f.m.File()); err == nil {
		t.Error("unit written")
	}

	// the same answer from an installed service is its own: reinstall goes on
	if err := os.MkdirAll(filepath.Dir(f.m.File()), 0o755); err != nil || os.WriteFile(f.m.File(), []byte("x"), 0o644) != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, t.TempDir(), "web", "--install-service"); err != nil || !strings.Contains(out, "answering at") {
		t.Fatalf("reinstall: %v\n%s", err, out)
	}
}

// A service that is installed answers on its own port - and a terminal 'jaira
// web' answers just the same, so the installed service is stopped before the
// port is probed: who still answers is not the service.
func TestWebInstallServiceAsksWhoHoldsThePort(t *testing.T) {
	const oldUnit = "ExecStart=/x/jaira web --no-open --port 4747\n"
	install := func(t *testing.T, f *fakeSvc, port string) (string, error) {
		t.Helper()
		unit := f.m.File()
		if err := os.MkdirAll(filepath.Dir(unit), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(unit, []byte(oldUnit), 0o644); err != nil {
			t.Fatal(err)
		}
		return runCLI(t, t.TempDir(), "web", "--install-service", "--port", port)
	}
	cases := []struct {
		name    string
		foreign int
		stopped bool
		port    string
		refused bool
	}{
		{"service on the same port", 0, false, "4747", false},
		{"service moves to another port", 0, false, "4800", false},
		{"terminal board on the new port", 4800, false, "4800", true},
		{"service stopped, terminal board on its port", 4747, true, "4747", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeSvc(t, "linux")
			f.stopped = tc.stopped
			f.foreign = tc.foreign
			out, err := install(t, f, tc.port)
			unit, _ := os.ReadFile(f.m.File())
			if !tc.refused {
				if err != nil || !strings.Contains(out, "answering at") || !strings.Contains(string(unit), "--port "+tc.port) {
					t.Fatalf("%v\n%s\n%s", err, out, unit)
				}
				if !strings.Contains(f.ran(), "systemctl --user stop jaira-web.service") {
					t.Errorf("the service was not stopped before the probe:\n%s", f.ran())
				}
				return
			}
			if err == nil || exitCode(err) != ExitError || !strings.Contains(err.Error(), "not the installed service") {
				t.Fatalf("exit %d, %v\n%s", exitCode(err), err, out)
			}
			if strings.Contains(f.ran(), "enable") || strings.Contains(f.ran(), "restart") {
				t.Errorf("a refused install changed the service:\n%s", f.ran())
			}
			if now, _ := os.ReadFile(f.m.File()); string(now) != oldUnit {
				t.Errorf("unit rewritten:\n%s", now)
			}
			// the service that was answering is started again
			if tc.foreign == 4800 && !strings.Contains(f.ran(), "systemctl --user start jaira-web.service") {
				t.Errorf("the old service was not started again:\n%s", f.ran())
			}
		})
	}
}

func TestWebInstallServiceFailureLeavesNothing(t *testing.T) {
	f := newFakeSvc(t, "linux")
	f.idle = true
	f.failOn = "systemctl --user enable"
	out, err := runCLI(t, t.TempDir(), "web", "--install-service")
	if err == nil || exitCode(err) != ExitError || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("exit %d, %v\n%s", exitCode(err), err, out)
	}
	if _, err := os.Stat(f.m.File()); err == nil {
		t.Error("unit left behind")
	}
}

// A reinstall stops the running service first; when Install fails and its own
// rollback leaves the old one down, it is started again.
func TestWebInstallServiceFailedReinstallStartsTheOldOneAgain(t *testing.T) {
	last := func(f *fakeSvc) string { return f.cmds[len(f.cmds)-1] }
	f := newFakeSvc(t, "windows")
	f.taskExists, f.failOn = true, "schtasks /Create"
	if _, err := runCLI(t, t.TempDir(), "web", "--install-service"); err == nil {
		t.Fatal("no error")
	}
	if got := last(f); !strings.HasPrefix(got, "schtasks /Run") || f.stopped {
		t.Errorf("windows: last command %q, stopped %v:\n%s", got, f.stopped, f.ran())
	}

	f = newFakeSvc(t, "linux")
	unit := f.m.File() // a directory the unit cannot be written over
	if err := os.MkdirAll(filepath.Join(unit, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLI(t, t.TempDir(), "web", "--install-service"); err == nil {
		t.Fatal("no error")
	}
	if got := last(f); got != "systemctl --user start jaira-web.service" || f.stopped {
		t.Errorf("linux: last command %q, stopped %v:\n%s", got, f.stopped, f.ran())
	}
}

func upgradeJSON(t *testing.T, args ...string) (map[string]any, string) {
	t.Helper()
	setCurrent(t, "1.0.0")
	selfTestRelease(t, "v1.3.0", "latest-bytes", "v1.1.0", "pin-bytes")
	selfUpgradeTarget(t)
	recordUpgraded(t, `{}`, 0, nil)
	out, err := runSelf(t, t.TempDir(), append([]string{"upgrade", "--json"}, args...)...)
	if err != nil {
		t.Fatalf("self upgrade: %v\n%s", err, out)
	}
	// the warning goes to the same buffer as the JSON; the object is the last line of stdout
	i := strings.Index(out, "{")
	var p map[string]any
	dec := json.NewDecoder(strings.NewReader(out[i:]))
	if err := dec.Decode(&p); err != nil {
		t.Fatalf("no JSON in %q: %v", out, err)
	}
	return p, out
}

func TestSelfUpgradeRestartsAnInstalledService(t *testing.T) {
	f := newFakeSvc(t, "linux")
	if err := f.m.Install(service.Spec{Exe: "/x/jaira", Port: 4748}); err != nil {
		t.Fatal(err)
	}
	f.cmds, f.restarts = nil, 0
	p, out := upgradeJSON(t)
	if p["service_restarted"] != true || !strings.Contains(f.ran(), "systemctl --user try-restart jaira-web.service") {
		t.Errorf("service_restarted = %v, commands:\n%s\n%s", p["service_restarted"], f.ran(), out)
	}
}

func TestSelfUpgradeWarnsWhenTheServiceDoesNotComeBack(t *testing.T) {
	for name, set := range map[string]func(f *fakeSvc){
		"restart fails": func(f *fakeSvc) { f.failOn = "systemctl --user try-restart" },
		"old pid stays": func(f *fakeSvc) { f.stuck = true },
		"never answers": func(f *fakeSvc) { f.down = true },
	} {
		f := newFakeSvc(t, "linux")
		if err := f.m.Install(service.Spec{Exe: "/x/jaira", Port: 4748}); err != nil {
			t.Fatal(err)
		}
		f.cmds, f.restarts = nil, 0
		set(f)
		p, out := upgradeJSON(t)
		if p["service_restarted"] != false || !strings.Contains(out, "warning:") || !strings.Contains(out, "jaira web service") {
			t.Errorf("%s: service_restarted = %v\n%s", name, p["service_restarted"], out)
		}
		if p["upgraded"] != true {
			t.Errorf("%s: upgraded = %v; the binary was replaced", name, p["upgraded"])
		}
	}
}

func TestSelfUpgradeLeavesNoServiceAlone(t *testing.T) {
	f := newFakeSvc(t, "linux")
	p, out := upgradeJSON(t)
	if p["service_restarted"] != false || len(f.cmds) != 0 || strings.Contains(out, "warning:") {
		t.Errorf("service_restarted = %v, commands %v\n%s", p["service_restarted"], f.cmds, out)
	}
}

func TestSelfUpgradeTextSaysTheServiceRestarted(t *testing.T) {
	f := newFakeSvc(t, "linux")
	if err := f.m.Install(service.Spec{Exe: "/x/jaira", Port: 4748}); err != nil {
		t.Fatal(err)
	}
	f.cmds, f.restarts = nil, 0
	setCurrent(t, "1.0.0")
	selfTestRelease(t, "v1.3.0", "latest-bytes", "v1.1.0", "pin-bytes")
	selfUpgradeTarget(t)
	recordUpgraded(t, "", 0, nil)
	out, err := runSelf(t, t.TempDir(), "upgrade")
	if err != nil || !strings.Contains(out, "restarted the jaira web service on port 4748") {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestServiceManagerStateDirFollowsJairaHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	m, err := serviceManager()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "web-service.log"); m.LogPath() != want {
		t.Errorf("LogPath = %s, want %s", m.LogPath(), want)
	}
}
