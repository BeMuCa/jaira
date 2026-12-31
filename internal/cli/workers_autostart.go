package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/ticket"
)

// systemctl runs 'systemctl --user'; a variable so that a test can stand in.
var systemctl = func(args ...string) error {
	out, err := exec.Command("systemctl", append([]string{"--user"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl --user %s: %v %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// asService runs a command once as the service would: with the user manager's
// environment, not this shell's, plus env. A variable so that a test can stand in.
var asService = func(env []string, args ...string) error {
	run := []string{"--user", "--wait", "--collect", "--quiet", "--pipe", "-p", "RuntimeMaxSec=60", "--", "sh", "-c"}
	// The values go in over stdin: on the command line every user reads them in
	// /proc, and '--setenv=NAME' alone is unknown to older systemd.
	words := append([]string{`while IFS= read -r e; do export "$e"; done; exec "$@"`, "sh"}, args...)
	// systemd puts variables into the arguments, though not into the program.
	for _, a := range words {
		run = append(run, strings.ReplaceAll(a, "$", "$$"))
	}
	c := exec.Command("systemd-run", run...)
	c.Stdin = strings.NewReader(strings.Join(env, "\n") + "\n")
	out, err := c.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v %s", err, inbox.Clean(strings.TrimSpace(string(out))))
	}
	return nil
}

// unitPath is where the user manager looks for units; a variable so that a test can
// stand in.
var unitPath = func() (string, error) {
	out, err := exec.Command("systemctl", "--user", "show", "-p", "UnitPath", "--value").Output()
	return string(out), err
}

// unitDir is where this person's units belong by the manager's own XDG_CONFIG_HOME,
// which need not be the shell's: the first directory it searches is user.control
// beside them.
func unitDir() (string, error) {
	out, err := unitPath()
	first, _, _ := strings.Cut(strings.TrimSpace(out), " ")
	if dir, ok := strings.CutSuffix(first, ".control"); err == nil && ok && filepath.IsAbs(dir) {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".config", "systemd", "user"), err
}

// unitWord is s as one word of a unit file: quoted, with systemd's own signs doubled.
func unitWord(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%", "$", "$$").Replace(s) + `"`
}

// settleFor is how long a service gets to fall over before it counts as running.
var settleFor = 3 * time.Second

// unitEnv is what the listener needs as the shell of setup had it, as NAME=value:
// who it is, which branches it takes, and where git, ssh, claude and jaira's own
// files are. Not SSH_AUTH_SOCK: it is of one login, and the user manager has its own.
func unitEnv(environ []string) []string {
	others := []string{"PATH", "GIT_SSH", "GIT_SSH_COMMAND", "GIT_CONFIG_GLOBAL", "XDG_CONFIG_HOME", "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_TMPDIR"}
	var env []string
	for _, e := range environ {
		k, v, _ := strings.Cut(e, "=")
		// A session id is of the one terminal, not of the computer.
		if v != "" && k != "JAIRA_SESSION_ID" && (strings.HasPrefix(k, "JAIRA_") || slices.Contains(others, k)) {
			env = append(env, e)
		}
	}
	slices.Sort(env)
	return env
}

// listenUnit is the service that runs the listener of the clone at root.
//
// KillMode=process: the workers the listener starts, and Claude Code's background
// service where it started that, live in the unit's control group. The default
// would kill them all with every stop or restart. OOMPolicy=continue: the default
// stops the unit when the kernel kills one of them for memory.
func listenUnit(exe, root string, env []string) string {
	out := "[Unit]\nDescription=jaira worker listen\n\n[Service]\n"
	for _, e := range env {
		// $ means nothing in Environment=, so it is not doubled there.
		out += "Environment=" + strings.ReplaceAll(unitWord(e), "$$", "$") + "\n"
	}
	// The program itself is taken as written too.
	return out + "ExecStart=" + strings.ReplaceAll(unitWord(exe), "$$", "$") + " -C " + unitWord(root) + " worker listen\n" +
		"KillMode=process\nOOMPolicy=continue\nRestart=on-failure\nRestartSec=30\n\n[Install]\nWantedBy=default.target\n"
}

// installListen writes and starts the systemd --user service of this clone.
func installListen(cmd *cobra.Command, node *remote.Node) error {
	if err := systemctl("show-environment"); err != nil {
		return fail(ExitValidation, "no_systemd", "this computer has no systemd --user, so 'jaira worker listen' cannot start by itself: %v. Run it in a terminal of its own", err)
	}
	s, err := openStore()
	if err != nil {
		return err
	}
	root, err := filepath.Abs(s.Root)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	env := unitEnv(os.Environ())
	if strings.ContainsAny(exe+root+strings.Join(env, ""), "\n\r") {
		return fail(ExitValidation, "bad_path", "a path or variable with a line break cannot go into a service file")
	}
	// The one thing the unit cannot carry is this login's ssh agent, so ask the
	// remotes the listener talks to from where it will stand.
	probe := append(slices.Clone(env), "GIT_TERMINAL_PROMPT=0", "SSH_ASKPASS_REQUIRE=never")
	for _, r := range slices.Compact([]string{refs.Repo.RemoteName(), codeRemote()}) {
		if err := asService(probe, "git", "-C", root, "ls-remote", "--quiet", r, "HEAD"); err != nil {
			return fail(ExitValidation, "service_no_remote", "nothing was set up: a service would not reach %q as this terminal does: %v. A service does not have this shell's SSH_AUTH_SOCK or other variables: give ssh a key it can use without them (IdentityFile in ~/.ssh/config), or make your agent's socket part of systemd --user, then run this again", r, err)
		}
	}
	dir, err := unitDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(root))
	name := "jaira-listen-" + hex.EncodeToString(sum[:4]) + ".service"
	// Its own unit may hold the lock already; a listener in a terminal would let the
	// new one exit at once.
	if systemctl("is-active", "--quiet", name) != nil {
		release := holdListen(node)
		if release == nil {
			return fail(ExitValidation, "listening", "'jaira worker listen' runs here already, in a terminal or another clone: end it, then run this again")
		}
		release()
	}
	// Private: GIT_SSH_COMMAND may name a key.
	if err := ticket.WriteAtomicPrivate(filepath.Join(dir, name), []byte(listenUnit(exe, root, env))); err != nil {
		return err
	}
	for _, args := range [][]string{{"daemon-reload"}, {"enable", name}, {"restart", name}} {
		if err := systemctl(args...); err != nil {
			return fail(ExitError, "error", "%v", err)
		}
	}
	time.Sleep(settleFor)
	if err := systemctl("is-active", "--quiet", name); err != nil {
		return fail(ExitError, "not_running", "%s was set up but does not run; see: journalctl --user -u %s", name, name)
	}
	fmt.Fprintf(cmd.OutOrStdout(), `Done. 'jaira worker listen' runs as %[1]s on %[2]s and starts after login.
Its output: journalctl --user -u %[1]s
Stopping or restarting it leaves running workers alone. Workers it starts are background sessions of Claude Code.
Your last logout ends the service and its workers; to keep them: loginctl enable-linger
End it for good: systemctl --user disable --now %[1]s
`, name, hostName())
	return nil
}
