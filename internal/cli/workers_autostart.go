package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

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

// listenUnit is the service that runs the listener of the clone at root. PATH is
// kept, or the service would not find git and claude.
func listenUnit(exe, root, path string) string {
	return "[Unit]\nDescription=jaira worker listen\n\n[Service]\n" +
		"Environment=" + strings.ReplaceAll(unitWord("PATH="+path), "$$", "$") + "\n" +
		"ExecStart=" + unitWord(exe) + " -C " + unitWord(root) + " worker listen\n" +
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
	if strings.ContainsAny(exe+root+os.Getenv("PATH"), "\n\r") {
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
	if err := ticket.WriteAtomic(filepath.Join(dir, name), []byte(listenUnit(exe, root, os.Getenv("PATH")))); err != nil {
		return err
	}
	for _, args := range [][]string{{"daemon-reload"}, {"enable", "--now", name}} {
		if err := systemctl(args...); err != nil {
			return fail(ExitError, "error", "%v", err)
		}
	}
	w := cmd.OutOrStdout()
	if release := holdListen(node); release != nil {
		release()
	}
	fmt.Fprintf(w, "Done. 'jaira worker listen' runs as %s on %s and starts after login. Its output: journalctl --user -u %s\n", name, hostName(), name)
	return nil
}
