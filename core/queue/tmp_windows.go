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

// tempRoots are the folders runs' folders are made in: on disk beside the
// queue. Not under os.TempDir(), which is TMP, the very variable a run sets.
func tempRoots(queueDir string) []string {
	return []string{filepath.Join(filepath.Dir(queueDir), "tmp")}
}

func tempRoot(queueDir string) (string, error) {
	root := tempRoots(queueDir)[0]
	return root, os.MkdirAll(root, 0o700)
}
