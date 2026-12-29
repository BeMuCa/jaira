package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// ticketLift is what 'jaira update' did with the ticket files of every checkout of
// this clone, or would do.
type ticketLift struct {
	files []refsync.Lifted
	// offline says the remote was not reached, so nothing was looked at.
	offline bool
	err     error
}

// liftTickets brings what only a ticket file holds onto the ticket's ref. What
// waits to be sent goes out first: a file is judged against what became of it.
func liftTickets(s *ticket.Store, dry bool) (l ticketLift) {
	if refs.Usable() != nil {
		return l
	}
	if !dry {
		reports, others, err := refs.FlushAll()
		printReports(reports)
		warnOtherTrees(others)
		if err == nil && slices.ContainsFunc(reports, func(r refsync.Report) bool { return r.Merged && len(r.Fields) == 0 }) {
			// Merged into somebody else's write, which only queued it again.
			reports, others, err = refs.FlushAll()
			printReports(reports)
			warnOtherTrees(others)
		}
		if err != nil {
			l.err = err
			return l
		}
	}
	var roots []string
	for _, w := range worktrees(s.Root) {
		roots = append(roots, w.dir)
	}
	l.files, l.err = refs.Lift(roots, dry)
	if errors.Is(l.err, gitref.ErrOffline) {
		l.offline, l.err = true, nil
	}
	return l
}

// failure is what the command ends with when a file could not be brought in.
func (l ticketLift) failure() error {
	if l.err == nil {
		return nil
	}
	return fail(ExitError, "tickets_failed", "not every ticket file could be compared with its ref, and those are unchanged: %v", l.err)
}

func (l ticketLift) json(m map[string]any) map[string]any {
	if l.files == nil {
		l.files = []refsync.Lifted{}
	}
	m["tickets"] = l.files
	if l.offline {
		m["tickets_offline"] = true
	}
	return m
}

func (l ticketLift) lines(dry bool) string {
	var b strings.Builder
	var off []string
	for _, f := range l.files {
		h := ticket.Handle(f.ID)
		switch {
		case f.Action == refsync.LiftCreated && dry:
			fmt.Fprintf(&b, "Would put %s on a ref, it has none: %s\n", h, f.Path)
		case f.Action == refsync.LiftCreated:
			fmt.Fprintf(&b, "Put %s on a ref, it had none: %s\n", h, f.Path)
		case f.Action == refsync.LiftOff:
			if !slices.Contains(off, h) {
				off = append(off, h)
			}
		case f.Action == refsync.LiftLeft:
			fmt.Fprintf(&b, "Left %s alone, %s: %s\n", h, f.Why, f.Path)
		case f.Action == refsync.LiftTaken && dry:
			fmt.Fprintf(&b, "Would take over the file of %s: %s\n", h, f.Path)
		case f.Action == refsync.LiftTaken:
			fmt.Fprintf(&b, "Took over the file of %s, a note on it shows what that changed: %s\n  a copy of the file is kept in %s\n", h, f.Path, f.Kept)
		case dry:
			fmt.Fprintf(&b, "Would leave %s as it is and note on it how its file differs: %s\n", h, f.Path)
		default:
			fmt.Fprintf(&b, "Left %s as it is, a note on it shows how its file differs: %s\n  a copy of the file is kept in %s\n", h, f.Path, f.Kept)
		}
	}
	if len(off) > 0 {
		fmt.Fprintf(&b, "Left alone, filed away or deleted although a file is still here: %s\n  'jaira update --json' says how and where; any command that changes one, like 'jaira note', puts a deleted one back\n", strings.Join(off, ", "))
	}
	if l.offline {
		b.WriteString("The ticket files were not compared with their refs: the remote was not reached. Run 'jaira update' again once it is.\n")
	}
	return b.String()
}
