package role

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/internal/testhome"
)

// TestMain keeps this package's tests out of the machine's ~/.jaira; see
// internal/testhome. It also removes the jaira the script tests built.
// spawn.sh waits seconds for claude to come up in a real tab; every Herdr stub
// here answers at once, so the script tests run it without those pauses.
func TestMain(m *testing.M) {
	os.Setenv("JAIRA_SPAWN_PAUSE", "0")
	// A machine with memory to spare: on a full one spawn.sh starts nobody.
	os.Setenv("JAIRA_TEST_MACHINE", "8 0 16000 15000")
	dropWindowsPath()
	code := testhome.Run(m)
	if built.dir != "" {
		os.RemoveAll(built.dir)
	}
	os.Exit(code)
}

// windowsDrive is where WSL mounts a drive, /mnt/c; /mnt/data is a Linux disk.
var windowsDrive = regexp.MustCompile(`^/mnt/[a-z](/|$)`)

// dropWindowsPath takes the Windows folders WSL appends to PATH out of it.
// Every lookup of a program that is not there walks all of them over a slow
// file share, and the scripts look up many: one test took 71 s with them and
// 17 s without, near go test's limit for the package on a busy machine.
func dropWindowsPath() {
	if os.Getenv("WSL_DISTRO_NAME") == "" {
		return
	}
	dirs := slices.DeleteFunc(filepath.SplitList(os.Getenv("PATH")), windowsDrive.MatchString)
	os.Setenv("PATH", strings.Join(dirs, string(os.PathListSeparator)))
}
