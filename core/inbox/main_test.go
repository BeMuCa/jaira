package inbox

import (
	"os"
	"testing"

	"github.com/BeMuCa/jaira/internal/testhome"
)

// TestMain keeps this package's tests out of the machine's ~/.jaira; see
// internal/testhome.
func TestMain(m *testing.M) {
	TypedHere = true // the tests write as a person at a terminal does
	os.Exit(testhome.Run(m))
}
