package queue

import (
	"os"
	"path/filepath"
	"strings"
)

var tempVars = []string{"TMP", "TEMP"}

// usualTemp says that v is the temporary folder Windows hands out, however it
// is written, and no choice of anybody's.
func usualTemp(v string) bool {
	usual := filepath.Join(os.Getenv("LOCALAPPDATA"), "Temp")
	a, errA := os.Stat(v)
	b, errB := os.Stat(usual)
	return strings.EqualFold(filepath.Clean(v), usual) || errA == nil && errB == nil && os.SameFile(a, b)
}

// tempRoot is where the folders of the runs are made: on disk, in the user's
// own temporary folder.
func tempRoot(string) (string, error) {
	root := filepath.Join(os.TempDir(), "jaira-runs")
	return root, os.MkdirAll(root, 0o700)
}
