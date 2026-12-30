package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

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

// unitWord is s as one word of a unit file: quoted, with systemd's own signs doubled.
func unitWord(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%", "$", "$$").Replace(s) + `"`
}

// settleFor is how long a service gets to fall over before it counts as running.
var settleFor = 3 * time.Second

// unitEnv are the variables the listener needs as setup had them: where git and
// claude are, and where jaira keeps its settings and keys. Not SSH_AUTH_SOCK: it is
// of one login, and the user manager has its own.
var unitEnv = []string{"PATH", "JAIRA_HOME", "JAIRA_STARTER"}

// listenUnit is the service that runs the listener of the clone at root.
func listenUnit(exe, root string, env map[string]string) string {
	out := "[Unit]\nDescription=jaira worker listen\n\n[Service]\n"
	for _, k := range unitEnv {
		if v := env[k]; v != "" {
			// $ means nothing in Environment=, so it is not doubled there.
			out += "Environment=" + strings.ReplaceAll(unitWord(k+"="+v), "$$", "$") + "\n"
		}
	}
	return out + "ExecStart=" + unitWord(exe) + " -C " + unitWord(root) + " worker listen\n" +
		"Restart=on-failure\nRestartSec=30\n\n[Install]\nWantedBy=default.target\n"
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
	env := map[string]string{}
	all := exe + root
	for _, k := range unitEnv {
		env[k] = os.Getenv(k)
		all += env[k]
	}
	if strings.ContainsAny(all, "\n\r") {
		return fail(ExitValidation, "bad_path", "a path with a line break cannot go into a service file")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "systemd", "user")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(root))
	name := "jaira-listen-" + hex.EncodeToString(sum[:4]) + ".service"
	if err := ticket.WriteAtomic(filepath.Join(dir, name), []byte(listenUnit(exe, root, env))); err != nil {
		return err
	}
	// Its own unit may hold the lock already; a listener in a terminal would let the
	// new one exit at once.
	if systemctl("is-active", "--quiet", name) != nil {
		release := holdListen(node)
		if release == nil {
			return fail(ExitValidation, "listening", "'jaira worker listen' runs here already, in a terminal or another clone: end it, then run this again")
		}
		release()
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
	fmt.Fprintf(cmd.OutOrStdout(), "Done. 'jaira worker listen' runs as %s on %s and starts after login. Its output: journalctl --user -u %s\n", name, hostName(), name)
	return nil
}
