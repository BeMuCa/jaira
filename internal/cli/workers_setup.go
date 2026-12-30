package cli

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/settings"
)

// memAvailableGB is the memory the kernel still counts as free, in GiB; 0 when it
// cannot be read, which makes the suggestion fall to one worker.
func memAvailableGB() float64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) >= 2 && f[0] == "MemAvailable:" {
			kb, err := strconv.ParseFloat(f[1], 64)
			if err == nil {
				return kb / (1 << 20)
			}
		}
	}
	return 0
}

// suggestedWorkers is how many workers this computer can carry: half its cores and
// half its free memory in GiB, whichever is less, and never below one.
func suggestedWorkers(cores int, freeGB float64) int {
	n := min(cores/2, int(freeGB/2))
	return max(1, n)
}

// suggestWorkers is suggestedWorkers for this computer now.
func suggestWorkers() int { return suggestedWorkers(runtime.NumCPU(), memAvailableGB()) }

// setWorkerLimit writes "max-workers" in the settings file, keeping the rest of it.
func setWorkerLimit(n int) error {
	if n < 1 {
		return fail(ExitUsage, "bad_value", "max-workers has to be 1 or more, not %d", n)
	}
	_, err := settings.Update(func(s *settings.Settings) { s.MaxWorkers = n })
	return err
}

func newWorkerMaxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "max [<n>]",
		Short: "Show or set how many workers may run on this computer at once",
		Long: `Without a number, shows the limit "max-workers" in ~/.jaira/settings.json and
the suggestion for this computer: half its cores or half its free memory in GiB,
whichever is less, and at least 1.

With a number, writes it. A person types this at a terminal; it is refused
anywhere else, and so inside an agent session.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			w := cmd.OutOrStdout()
			if len(args) == 0 {
				limit, why := settings.WorkerLimit()
				sug := suggestWorkers()
				if g.jsonOut {
					return emit(w, map[string]any{"max": limit, "refused": why, "suggested": sug, "settings": settings.Path()})
				}
				if why != "" {
					fmt.Fprintf(w, "%s\n", why)
				}
				if limit == 0 {
					fmt.Fprintf(w, "no limit set. Suggested for this computer: %d. Set it: jaira worker max %d\n", sug, sug)
					return nil
				}
				fmt.Fprintf(w, "%d workers at once on this computer. Suggested: %d.\n", limit, sug)
				return nil
			}
			n, err := strconv.Atoi(args[0])
			if err != nil {
				return fail(ExitUsage, "bad_value", "%q is not a whole number", args[0])
			}
			if !atATerminal() || forAgent() {
				return fail(ExitValidation, "person_only", "a person sets the worker limit, at a terminal on this computer: jaira worker max %d", n)
			}
			if err := setWorkerLimit(n); err != nil {
				return fail(ExitError, "error", "%v", err)
			}
			if g.jsonOut {
				return emit(w, map[string]any{"max": n, "settings": settings.Path()})
			}
			fmt.Fprintf(w, "%d workers at once on this computer now, in %s\n", n, settings.Path())
			return nil
		},
	}
	return cmd
}
