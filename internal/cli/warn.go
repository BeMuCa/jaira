package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// warner is where a command's warnings go: stderr for a person, and under
// --json a field of the answer, because stderr then holds nothing but the JSON
// error object.
type warner struct {
	cmd  *cobra.Command
	list []string
}

func (w *warner) add(line string) {
	if g.jsonOut {
		w.list = append(w.list, strings.TrimSpace(line))
		return
	}
	fmt.Fprintln(w.cmd.ErrOrStderr(), line)
}

// onError carries the warnings into the JSON error object of a command that
// fails; deferred with a pointer to the command's named error.
func (w *warner) onError(err *error) {
	if *err != nil && len(w.list) > 0 {
		*err = &warnedError{error: *err, warnings: w.list}
	}
}

type warnedError struct {
	error
	warnings []string
}

func (e *warnedError) Unwrap() error { return e.error }
