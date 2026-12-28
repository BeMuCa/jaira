package selfupdate

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/internal/testhome"
)

// TestMain keeps this package's tests out of the machine's ~/.jaira; see
// internal/testhome.
//
// The two early returns are TestSpawnRefreshReapsItsChild running a copy of
// this binary as jaira. They come before testhome.Run so the copy keeps the
// JAIRA_HOME the test gave it.
func TestMain(m *testing.M) {
	// The refresh child SpawnRefresh starts: say it ran, touch no network. It
	// only does so once SpawnRefresh has returned, so a SpawnRefresh that waits
	// for its child never gets the marker.
	if len(os.Args) > 1 && os.Args[1] == "self" {
		returned := filepath.Join(os.Getenv("JAIRA_HOME"), returnedMarker)
		for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			if _, err := os.Stat(returned); err == nil {
				break
			}
			if time.Now().After(deadline) {
				os.Exit(1)
			}
		}
		if err := os.WriteFile(filepath.Join(os.Getenv("JAIRA_HOME"), childMarker), nil, 0o644); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	// The long-running parent: spawn, then live until stdin closes.
	if os.Getenv(spawnEnv) == "1" {
		if err := spawnCheck(os.Args[0]); err != nil {
			os.Exit(1)
		}
		if err := os.WriteFile(filepath.Join(os.Getenv("JAIRA_HOME"), returnedMarker), nil, 0o644); err != nil {
			os.Exit(1)
		}
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	}
	os.Exit(testhome.Run(m))
}
