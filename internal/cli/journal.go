package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/bgrun"
	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/pr"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

func newJournalCmd() *cobra.Command {
	var since string
	cmd := &cobra.Command{
		Use:   "journal",
		Short: "What happened in this project: finished, decided, stuck, now and next",
		Long: `Shows the journal of this project, oldest line first: the last 24 hours, or
everything since --since, which takes how long ago ("90m", "8h", "3d"), a time
today ("14:30"), a date ("2026-12-26") or both ("2026-12-26 14:30").

Two write it. jaira records by itself, without a model: every lane change,
every merged pull request, every release. A teamlead session adds what no
command can know, with 'jaira journal add': done, decided, stuck, now, next.
Lines are only ever added. 'jaira journal summary' shows the short text beside
it that says where things stand.

It lies on this machine only, under ~/.jaira/repo/<project>/journal, one for
all worktrees of a repository. It is in no commit and on no ref, because a
board can be public and the journal is private. Delete the folder to start
over.

Lane changes made on other machines are here too: a ticket's ref keeps every
state it was sent in, with its time. They arrive with 'jaira fetch', which runs
in the background every ten minutes beside any command. Merged pull requests
and releases are asked for at the same pace, through gh or glab;
'jaira journal sync' asks for both now. The journal starts with its first
read: what happened before is not in it. Lane changes a ticket made while the
remote could not be reached arrive as one, from the first lane to the last. A
ticket that was finished elsewhere and taken off the remote before this clone
fetched it stands there as gone "off the board".`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			from, err := parseTimeSince(since, time.Now())
			if err != nil {
				return err
			}
			j, err := openJournal()
			if err != nil {
				return err
			}
			entries, err := j.Since(from)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, map[string]any{"since": from.UTC(), "entries": entriesOrEmpty(entries), "forge": j.Forge()})
			}
			if len(entries) == 0 {
				fmt.Fprintf(w, "Nothing since %s.\n", from.Local().Format("2006-01-02 15:04"))
			}
			printEntries(w, entries)
			printForge(w, j.Forge())
			return nil
		},
	}
	cmd.Flags().StringVar(&since, "since", "24h", "from when on: 90m, 8h, 3d, 14:30, 2026-12-26, \"2026-12-26 14:30\"")
	cmd.AddCommand(newJournalAddCmd(), newJournalSummaryCmd(), newJournalSyncCmd())
	return cmd
}

func newJournalAddCmd() *cobra.Command {
	var tickets []string
	cmd := &cobra.Command{
		Use:   "add <done|decided|stuck|now|next> <text>",
		Short: "Add one line to the journal",
		Long: `Adds one line with the time, the kind and the tickets it is about:

  jaira journal add done --ticket A3K9QP "The export works for large files"
  jaira journal add next "Start the invoice page"

  done     something is finished, as its result for the person
  decided  a decision, and who took it
  stuck    what does not go on, and why
  now      what is being worked on
  next     what comes after it

Lane changes, merged pull requests and releases are written by jaira itself.`,
		Args: minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind := journal.Kind(args[0])
			if !slices.Contains(journal.Written, kind) {
				return fail(ExitUsage, "usage", "journal add: %q is no kind of line — use done, decided, stuck, now or next", args[0])
			}
			text := journal.OneLine(strings.Join(args[1:], " "))
			if text == "" {
				return fail(ExitUsage, "usage", "journal add: a line with no text records nothing")
			}
			s, err := openStore()
			if err != nil {
				return err
			}
			e := journal.Entry{At: time.Now().UTC().Truncate(time.Second), Kind: kind, Tickets: []string{}, Text: text, By: s.Actor}
			for _, id := range tickets {
				t, _, err := s.LoadAnywhere(id)
				if err != nil {
					return err
				}
				e.Tickets = append(e.Tickets, ticket.Handle(t.ID))
			}
			j, err := journal.Of(s)
			if err != nil {
				return err
			}
			if err := j.Add(e); err != nil {
				return err
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), e)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", e.At.Local().Format("15:04"), e.Line())
			return nil
		},
	}
	cmd.Flags().StringSliceVar(&tickets, "ticket", nil, "the ticket it is about; repeat it for several")
	return cmd
}

func newJournalSummaryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "summary",
		Short: "Where things stand, in at most 120 words, and what happened since",
		Long: `Shows the summary a teamlead session wrote last, then the journal lines written
since - all a session has to read to bring it up to date. The lane changes of
one ticket are shown as one line there. When nothing is new it says so, and the
summary stays as it is.

The last line names the command that replaces it, with a mark of what this read
covered. Hand it on as --seen: a line that arrives while the summary is being
written is then new to the next reader, and a summary somebody else wrote
meanwhile is not overwritten.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			j, err := openJournal()
			if err != nil {
				return err
			}
			sum, news, seen, err := j.Unread()
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			text := ""
			if sum != nil {
				text = sum.Text(string(settings.Load().Language))
			}
			if g.jsonOut {
				return emit(w, map[string]any{"summary": sum, "text": text, "new": entriesOrEmpty(news), "seen": seen.String(), "forge": j.Forge()})
			}
			if sum == nil {
				fmt.Fprintln(w, "No summary yet.")
			} else {
				fmt.Fprintf(w, "%s\n(written %s)\n", text, sum.WrittenAt.Local().Format("2006-01-02 15:04"))
			}
			if len(news) == 0 {
				fmt.Fprintln(w, "\nNothing new since.")
			} else {
				fmt.Fprintln(w, "\nNew since:")
				printEntries(w, news)
			}
			printForge(w, j.Forge())
			// Without news too: a refused writer is sent here for the mark.
			fmt.Fprintf(w, "\nReplace it: jaira journal summary write --seen %s ...\n", seen)
			return nil
		},
	}
	cmd.AddCommand(newJournalSummaryWriteCmd())
	return cmd
}

func newJournalSummaryWriteCmd() *cobra.Command {
	var s journal.Summary
	var seen string
	cmd := &cobra.Command{
		Use:   "write --seen <n> --state <working|waiting|stuck> --line <sentence> --next <text>",
		Short: "Replace the summary; the journal itself stays as it is",
		Long: `Writes the summary from its parts, always in the same form: the state in a word
and one sentence, what is done, what is needed from the person, what comes next.

  jaira journal summary write --seen 57.3 --state waiting \
    --line "The export is ready and waits for your look." \
    --done "11:45 Large files can be exported" \
    --needed "Try the export with your own file" \
    --next "The export goes out" \
    --if-yes "it is released today" --if-no "I fix what you found first"

It is refused (exit 3), and nothing is written, when it has more than 120 words
with the headings, more than 5 results, a result without its time, a wait
without what is waited for, something needed without --if-yes and --if-no, or
when somebody wrote a newer summary since --seen. Write it for somebody who
knows none of the technical words. The headings follow "language" in
~/.jaira/settings.json.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("seen") {
				return fail(ExitUsage, "usage", "summary write needs --seen <n>, what 'jaira journal summary' prints")
			}
			read, err := journal.ParseMark(seen)
			if err != nil {
				return fail(ExitUsage, "usage", "summary write: --seen %v", err)
			}
			st, err := openStore()
			if err != nil {
				return err
			}
			j, err := journal.Of(st)
			if err != nil {
				return err
			}
			language := string(settings.Load().Language)
			err = j.WriteSummary(s, read, language, time.Now())
			var bad *journal.BadSummary
			switch {
			case errors.As(err, &bad):
				return fail(ExitValidation, "bad_summary", "%v", err)
			case errors.Is(err, journal.ErrOldRead):
				return fail(ExitValidation, "newer_summary", "%v", err)
			case err != nil:
				return err
			}
			now, err := j.Summary()
			if err != nil {
				return err
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"summary": now, "text": now.Text(language)})
			}
			fmt.Fprint(cmd.OutOrStdout(), now.Text(language))
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&seen, "seen", "", "what you had read, as 'jaira journal summary' printed it")
	f.StringVar(&s.State, "state", "", "working, waiting (for the person) or stuck")
	f.StringVar(&s.Line, "line", "", "one sentence on where it stands")
	f.StringArrayVar(&s.Done, "done", nil, "a result with its time, \"14:30 ...\"; at most 5 times")
	f.StringArrayVar(&s.Needed, "needed", nil, "what is needed from the person; may be repeated")
	f.StringVar(&s.Next, "next", "", "what comes next")
	f.StringVar(&s.IfYes, "if-yes", "", "what happens when the person says yes")
	f.StringVar(&s.IfNo, "if-no", "", "what happens when the person says no")
	return cmd
}

func newJournalSyncCmd() *cobra.Command {
	var background bool
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Bring the journal up to date now, instead of in the background",
		Long: `Fetches the ticket refs and writes the lane changes of every machine into the
journal, then asks gh or glab for merged pull requests and releases. The same
happens by itself every ten minutes beside any command; run it when no command
ran for hours. What cannot be reached is said on stderr and is no error.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			j, err := journal.Of(s)
			if err != nil {
				return err
			}
			problem := ""
			// The background fetch has the refs; this one is for the forge.
			if !background && refs.Usable() == nil && !refs.FetchRefs() {
				problem = "the remote could not be reached: lane changes from other machines may be missing"
			}
			if err := refs.ReadJournal(); err != nil {
				return err
			}
			known := handlesOf(s)
			err = j.ReadForge(func() (*pr.History, error) { return pr.ReadHistory(prRun, prLook, g.dir, known) }, time.Now())
			f := j.Forge()
			if err != nil && f.Problem == "" {
				return err
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"refs_problem": problem, "forge": f})
			}
			if problem != "" {
				fmt.Fprintf(os.Stderr, "jaira: warning: %s\n", problem)
			}
			if f.Problem != "" {
				fmt.Fprintf(os.Stderr, "jaira: warning: merged pull requests and releases not read: %s\n", f.Problem)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Journal up to date.")
			return nil
		},
	}
	cmd.Flags().BoolVar(&background, "background", false, "started by jaira itself: leave the refs to the background fetch")
	_ = cmd.Flags().MarkHidden("background")
	return cmd
}

// spawnJournalSync asks the forge in a detached process, at the pace of the
// background fetch and switched off with it.
func spawnJournalSync(repoState, root string, every time.Duration) {
	bgrun.Task{
		Stamp:      filepath.Join(repoState, "journal-sync.json"),
		DisableEnv: refsync.FetchDisableEnv,
		Args:       []string{"journal", "sync", "--background"},
		Dir:        root,
		Every:      every,
	}.Spawn()
}

// openJournal opens this repository's journal with every lane change the refs
// here carry. It asks no network.
func openJournal() (*journal.Journal, error) {
	s, err := openStore()
	if err != nil {
		return nil, err
	}
	j, err := journal.Of(s)
	if err != nil {
		return nil, err
	}
	return j, refs.ReadJournal()
}

// parseTimeSince reads a point in time the way a person types it.
func parseTimeSince(v string, now time.Time) (time.Time, error) {
	if t, ok := typedTime(v, now, -1); ok {
		return t, nil
	}
	return time.Time{}, fail(ExitUsage, "usage", "--since %q is no time: use 90m, 8h, 3d, 14:30, 2026-12-26 or \"2026-12-26 14:30\"", v)
}

// typedTime reads a point in time as a person types it. A span (90m, 3d) counts from
// now, back with toward -1 and ahead with 1; ahead, a time of day that has passed is
// tomorrow's.
func typedTime(v string, now time.Time, toward int) (time.Time, bool) {
	v = strings.TrimSpace(v)
	if days, ok := strings.CutSuffix(v, "d"); ok {
		if n, err := strconv.Atoi(days); err == nil && n >= 0 {
			return now.AddDate(0, 0, toward*n), true
		}
	}
	if d, err := time.ParseDuration(v); err == nil && d >= 0 {
		return now.Add(time.Duration(toward) * d), true
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, true
	}
	if t, err := time.ParseInLocation("15:04", v, time.Local); err == nil {
		local := now.Local()
		at := time.Date(local.Year(), local.Month(), local.Day(), t.Hour(), t.Minute(), 0, 0, time.Local)
		if toward > 0 && !at.After(now) {
			at = at.AddDate(0, 0, 1)
		}
		return at, true
	}
	for _, layout := range []string{"2006-01-02", "2006-01-02 15:04", "2006-01-02T15:04"} {
		if t, err := time.ParseInLocation(layout, v, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func printEntries(w io.Writer, entries []journal.Entry) {
	day := ""
	for _, e := range entries {
		at := e.At.Local()
		if d := at.Format("2006-01-02"); d != day {
			day = d
			fmt.Fprintln(w, d)
		}
		fmt.Fprintf(w, "  %s  %s\n", at.Format("15:04"), e.Line())
	}
}

// printForge says how old the merges and releases above are: a list without
// them must not read as "nothing was merged".
func printForge(w io.Writer, f journal.Forge) {
	switch {
	case f.Problem != "":
		fmt.Fprintf(w, "(merged pull requests and releases not read: %s)\n", f.Problem)
	case f.ReadAt.IsZero():
		fmt.Fprintln(w, "(merged pull requests and releases not read yet: jaira journal sync)")
	default:
		fmt.Fprintf(w, "(merged pull requests and releases as of %s)\n", f.ReadAt.Local().Format("2006-01-02 15:04"))
	}
}

func entriesOrEmpty(es []journal.Entry) []journal.Entry {
	if es == nil {
		return []journal.Entry{}
	}
	return es
}
