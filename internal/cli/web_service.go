package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/service"
	"github.com/BeMuCa/jaira/core/web"
)

// serviceRunner runs the service manager's commands. A variable so a test can
// hand it a fake: no test may reach the real systemd, launchd or Task Scheduler.
var serviceRunner service.Runner = service.ExecRunner

// serviceManager is the service of the person running the command. A variable
// so a test can point it at a fake home.
var serviceManager = func() (service.Manager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return service.Manager{}, err
	}
	m := service.Manager{GOOS: runtime.GOOS, Home: home, StateDir: filepath.Dir(webLogPath("")), UID: os.Getuid(), Run: serviceRunner}
	if x := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(x) {
		m.ConfigHome = x
	}
	if u, err := user.Current(); err == nil {
		m.User = u.Username
	}
	return m, nil
}

// How long the commands wait for the service to answer.
var (
	serviceStartWait   = 5 * time.Second
	serviceRestartWait = 20 * time.Second
	serviceStopWait    = 3 * time.Second
	servicePoll        = 200 * time.Millisecond
)

// serviceHello asks the server on port who it is. A variable for tests.
var serviceHello = webHello

// webHello is what /api/hello on port answers; false when nothing jaira web
// does.
func webHello(port int) (web.Hello, bool) {
	c := &http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/hello", port))
	if err != nil {
		return web.Hello{}, false
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var h web.Hello
	if err != nil || resp.StatusCode != http.StatusOK || !web.IsHello(body) || json.Unmarshal(body, &h) != nil {
		return web.Hello{}, false
	}
	return h, true
}

// serviceExecutable is the binary the service runs. The path the person types
// (found on PATH) when it is the running file: a Homebrew link survives a
// 'brew upgrade', the resolved Cellar path it points at does not.
func serviceExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if p, err := exec.LookPath("jaira"); err == nil {
		if abs, err := filepath.Abs(p); err == nil && milestone.SameFile(abs, exe) {
			return abs, nil
		}
	}
	return exe, nil
}

func installService(cmd *cobra.Command, port int) error {
	m, err := serviceManager()
	if err != nil {
		return err
	}
	exe, err := serviceExecutable()
	if err != nil {
		return err
	}
	// A service manager starts what it runs with a thin environment: the PATH
	// of this shell is how it finds git, and JAIRA_HOME where the project list is.
	spec := service.Spec{Exe: exe, Port: port, Env: []string{"PATH=" + os.Getenv("PATH")}}
	if h := os.Getenv("JAIRA_HOME"); h != "" {
		spec.Env = append(spec.Env, "JAIRA_HOME="+h)
	}
	if err := spec.Validate(m.GOOS); err != nil {
		return fail(ExitUsage, "usage", "%v", err)
	}
	// Whatever answers on the port must be the service's own process, and only
	// the service manager can tell: a 'jaira web' run in a terminal would make the
	// service's copy find the port taken and exit 0, which no service manager
	// restarts, while this command reported the board as answering. So an
	// installed service is stopped first and the port probed once it is quiet;
	// who still answers is a stranger, and the old service is started again.
	wasUp := false
	if !m.Installed() {
		if h, serving := serviceHello(port); serving {
			return fail(ExitError, "service", "port %d is already served by a jaira web (pid %d); stop it, then run --install-service again", port, h.PID)
		}
	} else {
		oldPort := m.Port()
		if oldPort == 0 {
			oldPort = webDefaultPort
		}
		_, wasUp = serviceHello(oldPort)
		_ = m.Stop()
		waitGone(oldPort, serviceStopWait)
		if h, serving := serviceHello(port); serving {
			if wasUp {
				_ = m.Start()
			}
			return fail(ExitError, "service", "port %d is already served by a jaira web (pid %d) that is not the installed service; stop it, then run --install-service again", port, h.PID)
		}
	}
	if err := m.Install(spec); err != nil {
		// Install's rollback does not always get the old service running again
		// (a file that cannot be written, a Windows task re-created and not run);
		// starting one that is up already is harmless, and its error is not the one that matters.
		if wasUp {
			_ = m.Start()
		}
		return fail(ExitError, "service", "%v", err)
	}
	w := cmd.OutOrStdout()
	where := m.File()
	if where == "" {
		where = "scheduled task " + service.TaskName
	}
	fmt.Fprintf(w, "jaira web: service installed (%s) and started; it runs %s web --no-open --port %d at every login\n", where, exe, port)
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	if waitHello(port, serviceStartWait, 0, "") {
		fmt.Fprintf(w, "jaira web: answering at %s\n", url)
	} else {
		fmt.Fprintf(cmd.ErrOrStderr(), "jaira web: the service did not answer at %s within %s; its log is %s\n", url, serviceStartWait, webLogPath(""))
	}
	fmt.Fprintf(w, "jaira web: log %s\n", webLogPath(""))
	if m.GOOS == "linux" {
		fmt.Fprintf(w, "jaira web: it starts when you log in; to have it start at boot as well run: loginctl enable-linger $USER\n")
	}
	return nil
}

func uninstallService(cmd *cobra.Command) error {
	m, err := serviceManager()
	if err != nil {
		return err
	}
	removed, err := m.Uninstall()
	if err != nil {
		return fail(ExitError, "service", "%v", err)
	}
	if !removed {
		fmt.Fprintln(cmd.OutOrStdout(), "jaira web: no service is installed; nothing to remove")
		return nil
	}
	fmt.Fprintln(cmd.OutOrStdout(), "jaira web: service stopped and removed")
	return nil
}

// waitHello polls until the server on port answers, and, when they are given,
// with a pid other than notPID and with version.
func waitHello(port int, wait time.Duration, notPID int, version string) bool {
	deadline := time.Now().Add(wait)
	for {
		h, ok := serviceHello(port)
		if ok && (notPID == 0 || h.PID != notPID) && (version == "" || h.Version == version) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(servicePoll)
	}
}

// waitGone polls until nothing answers on port, or wait is over: a stop that
// returns before the process has closed its socket must not look like a stranger.
func waitGone(port int, wait time.Duration) {
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		if _, ok := serviceHello(port); !ok {
			return
		}
		time.Sleep(servicePoll)
	}
}

// restartService restarts an installed service after 'self upgrade' replaced
// the binary - a running service keeps the old one until it is started again -
// and confirms through /api/hello that a new process of the new version
// answers. It reports whether it did; a service that is not installed, or does
// not come back, only warns on errw: the binary was replaced either way, and a
// non-zero exit would have a script run the upgrade again.
func restartService(out, errw io.Writer, version string) bool {
	m, err := serviceManager()
	if err != nil || !m.Installed() {
		return false
	}
	port := m.Port()
	if port == 0 {
		port = webDefaultPort
	}
	before, _ := serviceHello(port)
	if err := m.Restart(); err != nil {
		fmt.Fprintf(errw, "warning: could not restart the jaira web service (%v); restart it yourself, or run 'jaira web --install-service'\n", err)
		return false
	}
	if !waitHello(port, serviceRestartWait, before.PID, version) {
		fmt.Fprintf(errw, "warning: the jaira web service did not come back as %s on port %d within %s; its log is %s\n", version, port, serviceRestartWait, webLogPath(""))
		return false
	}
	fmt.Fprintf(out, "restarted the jaira web service on port %d (jaira %s)\n", port, version)
	return true
}
