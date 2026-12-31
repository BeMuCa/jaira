package ship

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ConfigName is the board's file that turns 'jaira ship test' on, in .jaira.
// Without it a project tests a shipment as it did before.
const ConfigName = "ship-tests"

// DefaultWait is how long a finished ticket waits for the others of its
// shipment where the file names no other time.
const DefaultWait = 30 * time.Minute

// Config is what .jaira/ship-tests says.
type Config struct {
	// Command is the full suite: started directly, without a shell, its words
	// being what blanks separate, as in .jaira/tests-once.
	Command []string
	Wait    time.Duration
}

// ParseConfig reads the file: one line holding the command of the full suite,
// and optionally one "wait <time>" line. # starts a comment line. A file that
// says anything else is refused, never read as off: a typo must not be what
// ships tickets untested.
func ParseConfig(content string) (Config, error) {
	c := Config{Wait: DefaultWait}
	waited := false
	for _, line := range strings.Split(content, "\n") {
		words := strings.Fields(line)
		switch {
		case len(words) == 0 || strings.HasPrefix(words[0], "#"):
		case words[0] == "wait":
			if len(words) != 2 || waited {
				return c, fmt.Errorf("%q: write one line 'wait <time>', such as 'wait 30m'", strings.TrimSpace(line))
			}
			d, err := time.ParseDuration(words[1])
			if err != nil || d < 0 {
				return c, fmt.Errorf("wait %q is no time — write it as 30m or 90s", words[1])
			}
			c.Wait, waited = d, true
		case c.Command != nil:
			return c, errors.New("more than one command — put the commands into a script and name that")
		default:
			c.Command = words
		}
	}
	if c.Command == nil {
		return c, errors.New("no command for the full suite")
	}
	return c, nil
}
