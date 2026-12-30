package cli

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/bgrun"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/notify"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// background is whether this process is the detached fetch another command
// started: nobody reads its output.
var background bool

// errFetchRunning ends a background fetch that found another one running.
var errFetchRunning = errors.New("another background fetch of this repository is running")

// firstFetchLimit is how long the first command in a clone waits for the remote.
const firstFetchLimit = 30 * time.Second

// saidNotFetched keeps a command that opens its store twice to one line.
var saidNotFetched bool

// firstFetch brings the board's tickets into a clone that has never fetched
// them, and says so when they may be missing.
func firstFetch(s *ticket.Store) {
	// The fetch writes milestone files, and a dry run promised to write nothing.
	if g.dryRun || refsync.FetchDisabled() {
		if refs.NeverFetched() {
			sayNotFetched(nil)
		}
		return
	}
	came, err := refs.FirstFetch(firstFetchLimit)
	if err != nil {
		sayNotFetched(err)
		return
	}
	if !came {
		return
	}
	// The people list came with it, and may know this person by another name.
	peopleCache = nil
	refs.Me = setActor(s)
	refs.Actor, refs.Repo.AuthorName = s.Actor, s.Actor
	conflicts, err := firstMilestones(s)
	if err != nil {
		warnRef(map[string]any{"error": err.Error()},
			"jaira: warning: the milestones could not be written here: %v", err)
	}
	reportConflicts(conflicts)
}

// firstMilestones writes the files of the milestones that came on refs: one is
// read from its file, not from its ref. Files from before IDs are not moved, as
// fetchMilestones would: the command may only read, and the fetch in the
// background moves them.
func firstMilestones(s *ticket.Store) ([]milestone.Conflict, error) {
	unlock, err := s.Lock(milestone.LockName)
	if err != nil {
		return nil, err
	}
	defer unlock()
	_, _, _, conflicts, err := refs.IncomingMilestones(s.Root)
	return conflicts, warnIfRecordOnly(err)
}

// sayNotFetched is the one line about a clone that may not show every ticket.
func sayNotFetched(why error) {
	if saidNotFetched {
		return
	}
	saidNotFetched = true
	payload := map[string]any{"warning": "not_fetched", "remote": refs.Repo.RemoteName(), "run": "jaira fetch"}
	reason := ""
	if why != nil && !errors.Is(why, refsync.ErrNotFetched) {
		reason = strings.ReplaceAll(why.Error(), "\n", " ")
		payload["error"] = reason
		reason = " (" + reason + ")"
	}
	warnRef(payload, "jaira: warning: tickets may be missing here: this clone has not fetched them from %q yet%s; 'jaira fetch' gets them",
		refs.Repo.RemoteName(), reason)
}

// newFetchCmd is the read half of ticket refs: one round trip, no branch, no
// checkout, no merge.
func newFetchCmd() *cobra.Command {
	var quiet bool
	var wait time.Duration
	cmd := &cobra.Command{
		Use:   "fetch",
		Short: "Fetch the tickets and milestones travelling on their own git refs",
		Long: `Fetches refs/jaira/* from the board's remote — the tickets under
refs/jaira/tickets/* and the milestones under refs/jaira/milestones/* — and
reports what they say. A milestone whose file is new or newer is written to
.jaira/milestones/, so the groups a teammate planned arrive with the tickets.
A milestone's ref is named after its ID and carries the file under its current
name, so a rename arrives as the same ref with another file name: the file this
disk has under the old name — and any other file with that ID — is removed, the
one thing a fetch deletes. A file with another ID is another milestone, and is
never touched.

Milestone files and refs from before IDs are moved to ID names once; the ID is
computed from the old name, so every clone agrees. The automatic background
fetch usually does it silently; only this command run in the foreground, or a
milestone command that writes ('jaira milestone ls' moves nothing), tells it
(--json: milestones_migrated). The old name refs stay on the remote, and what an
older build writes to one later, or to an old <name>.md, is merged into the ID
milestone: tickets added or removed and any field only it changed are taken; a
field changed on both sides keeps this side and the older value is reported
(--json: milestones_conflicts) and written into the file as a comment.

A milestone somebody filed is reported apart from those: its ref carries
"status: filed", and that line is what keeps a milestone off a board. A file
you already have is marked with it, so the group leaves your board too; a
filed milestone you never had is not written at all. A milestone somebody
renamed is listed as "old → new" (--json: milestones_renamed, old name to new).

This is how a ticket assigned to you arrives without anyone sharing a branch:
the ref carries the whole ticket file, so it is readable with no checkout and
nothing to merge. Refs are outside refs/heads, so the default refspec does not
carry them and a teammate who does not use jaira sees none of this.

It sends before it fetches: a write that found no network, made in any worktree
of this repository, goes out here. And where the remote refused a write because
somebody else had written the ticket first, it takes their version into the
ticket file in this worktree, so that the command repeated afterwards adds to
their change instead of undoing it.

Two milestones that share a name are warned about on stderr, with the rename
that ends it (--json: milestones_twins); nothing is refused for it.

A ticket newly assigned to you also raises a desktop notification, unless
notifications are turned off in ~/.jaira/settings.json ("notify-off": true).`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStoreAsIs()
			if err != nil {
				return err
			}
			if err := refs.Usable(); err != nil {
				return fail(ExitError, "no_remote",
					"this board does not carry tickets on refs: %v", err)
			}
			if background {
				// Whoever started this one looked already; two that looked in
				// the same instant are told apart here.
				release, ok := refs.HoldFetch(wait)
				if !ok {
					// An error, because 'jaira web' reads the exit code and
					// must not show a fetch that did not happen as one.
					return errFetchRunning
				}
				defer release()
			}
			// Sent before read, for every worktree of this clone: a write that
			// found no network is what makes the remote's answer wrong.
			sent, others, err := refs.FlushAll()
			if !background {
				printReports(sent)
				warnOtherTrees(others)
			}
			if err != nil {
				return err
			}
			var taken []*refsync.Pulled
			if !background {
				tellLostRaces(true)
				// Only here, where somebody asked for it: it replaces what
				// the refused command wrote into the file.
				var terr error
				if taken, terr = refs.TakeRefused(); terr != nil {
					warnRef(map[string]any{"error": terr.Error()},
						"jaira: warning: a refused ticket file could not take the version on its ref: %v", terr)
				}
			}
			for _, p := range taken {
				if p.RefGone {
					warnRef(map[string]any{"ticket": p.ID, "outcome": "ref-gone"},
						"jaira: %s", refGoneLine(p.ID))
					continue
				}
				warnRef(map[string]any{"ticket": p.ID, "outcome": "taken", "was": p.Was, "now": p.Now, "kept": p.Kept},
					"jaira: %s holds the version on its ref now (was: %s; now: %s)\n  repeat every command since your last write that was sent; your version is kept in %s",
					ticket.Handle(p.ID), p.Was, p.Now, p.Kept)
			}
			arrivals, err := refs.Incoming()
			if refs.NeverFetched() {
				sayNotFetched(nil) // an unreachable remote is no error to Incoming
			}
			if err != nil {
				return err
			}
			if refs.Usable() == nil {
				bgrun.Note(refs.RepoState(), settings.EveryFetch)
			}
			// Every command starts a fetch in the background, so this is where
			// a name chosen on this computer reaches each board it is used on.
			// Not getting there costs nothing: the next fetch tries again.
			_, _ = linkName(s.Root)
			// The same goes for a mailbox that waits for a fetch that can create it.
			// In the background nobody would read that it was done.
			if box := refs.Mail(); !background && box != nil && box.Wanted() {
				publishedKey(refs.PublishKey())
			}
			// Newly assigned first, then everything else: the reason to run
			// this command is the ticket somebody just handed you.
			sort.SliceStable(arrivals, func(i, j int) bool {
				a, b := arrivals[i], arrivals[j]
				if (a.Mine && a.Changed) != (b.Mine && b.Changed) {
					return a.Mine && a.Changed
				}
				return a.ID < b.ID
			})
			if !quiet {
				announceArrivals(arrivals)
			}
			// Milestones ride the same fetch and are written straight to
			// disk: a milestone has no lane and no editor here, the file IS
			// the interface, so a group that stayed on a ref would be a group
			// nobody can open.
			ms, err := fetchMilestones(s)
			if err != nil {
				return err
			}
			reportConflicts(ms.Conflicts)
			departed := departedHere(cmd.ErrOrStderr())
			stranded := strandedHere()
			var twins []milestone.Twin
			if all, err := milestone.LoadAll(s.Root); err == nil {
				twins = milestone.Twins(all)
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{
					"arrivals": arrivals, "departed": departed, "stranded": stranded,
					"milestones":           strOrEmpty(ms.Wrote),
					"milestones_filed":     strOrEmpty(ms.Filed),
					"milestones_renamed":   ms.Renamed,
					"milestones_migrated":  strOrEmpty(ms.Moved),
					"milestones_published": strOrEmpty(ms.Published),
					"milestones_conflicts": conflictsOrEmpty(ms.Conflicts),
					"milestones_twins":     twinsJSON(twins),
				})
			}
			printMilestones(cmd.OutOrStdout(), ms.Wrote)
			printFiledMilestones(cmd.OutOrStdout(), ms.Filed)
			printRenamedMilestones(cmd.OutOrStdout(), ms.Renamed)
			printMigratedMilestones(cmd.OutOrStdout(), ms.Moved)
			printPublishedMilestones(cmd.OutOrStdout(), ms.Published)
			printMilestoneConflicts(cmd.OutOrStdout(), ms.Conflicts)
			printTwins(twins)
			printArrivals(cmd.OutOrStdout(), arrivals)
			printDeparted(cmd.OutOrStdout(), departed)
			printStranded(cmd.OutOrStdout(), stranded)
			return nil
		},
	}
	cmd.Flags().BoolVar(&quiet, "quiet", false, "do not raise a desktop notification")
	cmd.Flags().BoolVar(&background, "background", false, "started by jaira itself: keep what a person has to read for the next command")
	// The default is for a look at the lock, which holds it for a moment.
	cmd.Flags().DurationVar(&wait, "wait", 200*time.Millisecond, "with --background: how long to wait for another one to end")
	_ = cmd.Flags().MarkHidden("background")
	_ = cmd.Flags().MarkHidden("wait")
	return cmd
}

// fetchMilestones writes the milestone files this fetch brought, under the
// same lock every other milestone writer takes. Fetch is the only read path
// that is also a writer — Incoming() reports arriving tickets and writes no
// ticket file, milestones are the one thing a fetch puts on disk — and it is
// not an operator in a second terminal: maybeFetch spawns a detached 'jaira
// fetch --json' after every command, so this runs beside whatever is typed
// next. Unlocked it overwrites the Load→mutate→Save of a concurrent 'jaira
// milestone add', or lands a filed file between that add's Load and its Save,
// and the add silently un-files a milestone somebody else closed.
//
// Only this call is inside the lock: refs.Incoming() has already made the
// network round trip by the time we get here, and holding a store lock across
// one would block every milestone write for the length of a fetch.
func fetchMilestones(s *ticket.Store) (refsync.MilestonesFetched, error) {
	res, err := refs.FetchMilestones(s)
	return res, warnIfRecordOnly(err)
}

// conflictsOrEmpty keeps the JSON key an array when there is nothing to tell.
func conflictsOrEmpty(c []milestone.Conflict) []milestone.Conflict {
	if c == nil {
		return []milestone.Conflict{}
	}
	return c
}

// printMilestoneConflicts says which edits an older build made that clashed
// with this side's and were not taken. The value is in the milestone file too.
func printMilestoneConflicts(w io.Writer, conflicts []milestone.Conflict) {
	if len(conflicts) == 0 {
		return
	}
	fmt.Fprintf(w, "\nEdits an older build made to a milestone that clash with yours (yours kept, theirs written into the file as a comment):\n")
	for _, c := range conflicts {
		fmt.Fprintf(w, "  %s\n", c)
	}
}

// printMigratedMilestones says that old milestone files were moved to their ID
// names: the move is a write nobody asked for by name, so it is told.
func printMigratedMilestones(w io.Writer, moved []string) {
	if len(moved) == 0 {
		return
	}
	fmt.Fprintf(w, "\nMoved %d milestone file(s) to ID names: %s\n", len(moved), strings.Join(moved, ", "))
}

// printPublishedMilestones says which milestones were on this disk only and
// now go to their ref: until this fetch nobody else could see them.
func printPublishedMilestones(w io.Writer, names []string) {
	if len(names) == 0 {
		return
	}
	fmt.Fprintf(w, "\nMilestones that were on this disk only, now queued for the remote: %s\n", strings.Join(names, ", "))
}

// printMilestones says which milestone files this fetch put on disk. Named
// rather than counted: the reason to care is that a round of work you are in
// has changed, and that is a name, not a number.
func printMilestones(w io.Writer, names []string) {
	if len(names) == 0 {
		return
	}
	fmt.Fprintf(w, "\nMilestones updated from the remote:\n")
	for _, n := range names {
		fmt.Fprintf(w, "  %s\n", n)
	}
}

// printFiledMilestones says which milestones somebody else has filed. Kept
// apart from the updated ones: a group that changed is work you look at, a
// group that was filed is work that has left the board, and reading the second
// under the first heading would send you looking for a milestone 'jaira
// milestone ls' no longer names.
func printFiledMilestones(w io.Writer, names []string) {
	if len(names) == 0 {
		return
	}
	fmt.Fprintf(w, "\nMilestones filed elsewhere, now off this board:\n")
	for _, n := range names {
		fmt.Fprintf(w, "  %s\n", n)
	}
	fmt.Fprintf(w, "Whoever filed one brings it back with 'jaira restore <file>' (the file name in the logbook).\n")
}

// announceArrivals raises one notification per ticket this fetch put in the
// inbox as assigned to this user. Only what this fetch recorded: a ticket that
// was already waiting is not news, and announcing it on every fetch would teach
// the user to ignore the notification.
func announceArrivals(arrivals []refsync.Arrival) {
	if !settings.Load().NotifyEnabled() {
		return
	}
	for _, a := range arrivals {
		if !a.Recorded {
			continue
		}
		title := a.Title
		if title == "" {
			title = ticket.Handle(a.ID)
		}
		body := fmt.Sprintf("%s — %s", ticket.Handle(a.ID), title)
		if a.Status != "" {
			body += " (" + a.Status + ")"
		}
		notify.Send("jaira: a ticket is yours", body)
	}
}

// departedHere is refs.Departed for a command that reports it beside other
// things: a failure to list the refs is said on errw and leaves the report
// empty. It never stands in for "nothing departed" silently, and it never
// fails the command, whose other reports are still right.
func departedHere(errw io.Writer) []refsync.Departure {
	departed, err := refs.Departed()
	if err != nil {
		fmt.Fprintf(errw, "jaira: warning: could not check for tickets taken off the board elsewhere: %v\n", err)
		return nil
	}
	return departed
}

// strandedHere lists tickets finished on this machine that have not arrived in
// any landing branch. Resolved the same way the snapshot run resolves it, so
// the report and the reaping can never disagree about what counts as landed.
func strandedHere() []refsync.Stranded {
	set := settings.Load()
	return refs.Stranded(set.Landing(refs.Repo.Remote, refs.Repo.RemoteHead), set.LandingGraceInterval())
}

// printStranded names finished tickets whose branch never arrived. This is the
// price of keeping a ref alive until the ticket lands, and it has to be
// visible: otherwise an abandoned branch keeps its ref for ever and the board
// carries a finished ticket nobody can account for.
func printStranded(w io.Writer, stranded []refsync.Stranded) {
	if len(stranded) == 0 {
		return
	}
	fmt.Fprintln(w)
	for _, s := range stranded {
		fmt.Fprintf(w, "%-8s finished %d day(s) ago and has not arrived in a landing branch: %s\n",
			ticket.Handle(s.ID), s.Days, s.Title)
		fmt.Fprintf(w, "         push the branch that holds it, or give up on it with 'jaira snapshot --drop %s'\n",
			ticket.Handle(s.ID))
	}
}

// printDeparted names the tickets somebody else has taken off the board while
// a file for them is still here. It says what to run and moves nothing: which
// copy is right is the person's call, and guessing would sometimes reopen
// finished work.
func printDeparted(w io.Writer, departed []refsync.Departure) {
	if len(departed) == 0 {
		return
	}
	fmt.Fprintln(w)
	for _, d := range departed {
		if h := ticket.Handle(d.ID); d.Unsent {
			fmt.Fprintf(w, "%-8s was taken off the remote, but a change that was never sent is still here: %s\n", h, d.Title)
			fmt.Fprintf(w, "         put the ticket back with 'jaira pull %s' (with its file here, with the next write), or throw the change away with 'jaira snapshot --drop %s'\n", h, h)
			continue
		}
		fmt.Fprintf(w, "%-8s left the board elsewhere, but is still here: %s\n", ticket.Handle(d.ID), d.Title)
		fmt.Fprintf(w, "         file it too with 'jaira logbook %s', or 'jaira archive %s' — or put it back with 'jaira pull %s'\n",
			ticket.Handle(d.ID), ticket.Handle(d.ID), ticket.Handle(d.ID))
	}
}

func printArrivals(w io.Writer, arrivals []refsync.Arrival) {
	if len(arrivals) == 0 {
		fmt.Fprintln(w, "no tickets on refs yet")
		return
	}
	for _, a := range arrivals {
		marks := ""
		if a.Mine {
			marks += " @you"
		}
		if a.Changed {
			marks += " new"
		}
		if !a.Local {
			// The property worth naming: this ticket is in no branch you have.
			marks += " ref-only"
		}
		fmt.Fprintf(w, "%-8s %-12s %s%s\n", ticket.Handle(a.ID), a.Status, a.Title, marks)
	}
}

// printRenamedMilestones says which milestones somebody renamed: the old name
// is off this board, and the milestone is on it under the new one.
func printRenamedMilestones(w io.Writer, renamed map[string]string) {
	if len(renamed) == 0 {
		return
	}
	fmt.Fprintf(w, "\nMilestones renamed elsewhere:\n")
	for _, old := range slices.Sorted(maps.Keys(renamed)) {
		fmt.Fprintf(w, "  %s → %s\n", old, renamed[old])
	}
}
