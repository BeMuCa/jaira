package gitref

import (
	"os/exec"
	"strconv"
)

// ownTree makes ending cmd end the processes it started too.
//
// shortcut: taskkill does not let git remove its lock files; if one is left
// behind after a hung fetch, ask git to stop first.
func ownTree(cmd *exec.Cmd) (kill func()) {
	cmd.Cancel = func() error {
		return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
	}
	return func() {}
}
