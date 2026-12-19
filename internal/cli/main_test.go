package cli

import (
	"errors"
	"os"
	"testing"

	"github.com/BeMuCa/jaira/internal/testhome"
)

// TestMain gives the whole package a home and a JAIRA_HOME of its own.
//
// Without it, every test that opens a store and does not set the variable
// itself writes sessions/ and locks/ into the developer's actual ~/.jaira,
// keyed by a t.TempDir() path that stops existing the moment the test ends. One
// run of this package left 34 of them behind; the machine this was found on had
// collected 3115, which buried the two dozen directories that belong to real
// checkouts. It also read that machine's default board, which is
// internal/testhome's reason to exist.
//
// Set here rather than in each test because the leak is the default: a test
// that forgets is silently wrong in a place nobody looks, and there is no
// reason for any test in this package to want the real home.
//
// No test reaches the real systemd, launchd or Task Scheduler either: the
// command runner of the service manager refuses everything unless a test
// swaps in a fake.
func TestMain(m *testing.M) {
	serviceRunner = func(string, ...string) ([]byte, error) {
		return nil, errors.New("no service manager in tests")
	}
	os.Exit(testhome.Run(m))
}
