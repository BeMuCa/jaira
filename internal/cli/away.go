package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/away"
	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// awayShown is how many lines of a kind a return names: it is read in one glance.
const awayShown = 5

func newAwayCmd() *cobra.Command {
	var isAll bool
	var until string
	cmd := &cobra.Command{
		Use:   "away [phone]",
		Short: "Say that you are not at the computer, so that the teamlead stops answering nobody",
		Long: `Says for this project that you are away, or with 'phone' that you are on the
phone; --all says it for every project on this computer:

  jaira away                      away from this project
  jaira away --all --until 7:30   away for the night, back by itself at 7:30
  jaira away phone                on the phone
  jaira back                      at the computer again
  jaira away --json               only read it; changes nothing

  away   no reports: the teamlead goes on working, collects its questions, and
         has a short summary ready when you are back
  phone  answers of one or two lines, no tables, questions only as a choice

It ends with 'jaira back', at --until, or when you write in a session of that
project where the cockpit runs - in that project alone, also after --all. Writing
does not end 'phone'. jaira never sets it by itself.

Being away is no consent: what needs your yes waits for it.

The state is yours, for this computer: it lies in ~/.jaira/away.json, in no
repository and on no ref. All worktrees of a repository are one project.

--until takes 90m, 8h, 3d, 18:30 (tomorrow, when that has passed today),
2026-12-29 or "2026-12-29 18:30".`,
		Args: maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			state := away.Away
			if len(args) == 1 {
				if args[0] != string(away.Phone) {
					return fail(ExitUsage, "usage", "away: %q is no state: use 'jaira away', 'jaira away phone' or 'jaira back'", args[0])
				}
				state = away.Phone
			}
			root := awayProject()
			isRead := g.jsonOut && len(args) == 0 && !isAll && !cmd.Flags().Changed("until")
			if !isRead {
				var end time.Time
				if cmd.Flags().Changed("until") {
					var err error
					if end, err = parseUntil(until, time.Now()); err != nil {
						return err
					}
				}
				target := root
				if isAll {
					target = ""
				}
				if err := away.Set(settings.Home(), target, state, end); err != nil {
					return err
				}
			}
			s, err := away.Of(settings.Home(), root)
			if err != nil {
				return err
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), awayJSON{Project: root, Stand: s})
			}
			fmt.Fprintln(cmd.OutOrStdout(), standLine(s, web.ProjectNames([]string{root})[0]))
			return nil
		},
	}
	cmd.Flags().BoolVar(&isAll, "all", false, "for every project on this computer")
	cmd.Flags().StringVar(&until, "until", "", "when it ends by itself: 90m, 8h, 3d, 18:30, \"2026-12-29 18:30\"")
	return cmd
}

type awayJSON struct {
	Project string `json:"project"`
	away.Stand
}

func newBackCmd() *cobra.Command {
	var isAll, isWriting bool
	cmd := &cobra.Command{
		Use:   "back",
		Short: "Say that you are at the computer again, and read what happened meanwhile",
		Long: `Ends 'jaira away' and 'jaira away phone' for this project, with --all for every
project, and prints what happened in this one while you were away: what is
finished, what was decided without you and what waits for you. An absence is told
once per project, also one that ended by itself at --until; the others tell theirs
when you write there or run 'jaira back' in them.

--if-away ends only 'away' and leaves 'phone' as it is. It is what a session runs
when the person writes again; where nobody was away it changes and prints nothing.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if isAll && isWriting {
				return fail(ExitUsage, "usage", "back: --if-away is about this project only; leave out --all")
			}
			if isAll {
				if err := away.Set(settings.Home(), "", away.Here, time.Time{}); err != nil {
					return err
				}
			}
			root := awayProject()
			was, err := away.Back(settings.Home(), root, isWriting)
			if err != nil {
				return err
			}
			out := returned{Project: root, Absence: was, Done: []string{}, Decided: []string{}, Stuck: []string{}, Waiting: []string{}, Problems: []string{}}
			if !was.From.IsZero() {
				out.read()
				out.Text = out.text()
			}
			w := cmd.OutOrStdout()
			switch {
			case g.jsonOut:
				return emit(w, out)
			case out.Text != "":
				fmt.Fprint(w, out.Text)
			case !isWriting:
				fmt.Fprintln(w, "You are at the computer. Nothing to tell: you were not away.")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&isAll, "all", false, "for every project on this computer")
	cmd.Flags().BoolVar(&isWriting, "if-away", false, "end only 'away', not 'phone': for a session whose person writes again")
	return cmd
}

// awayProject is the project a command run here is about, under the root 'jaira web'
// lists it by. It needs no board: a teamlead can sit in any repository.
func awayProject() string {
	if s, err := ticket.Discover(g.dir); err == nil {
		return project.Board(s.Root)
	}
	dir := project.Canonical(g.dir)
	return project.Board(cmp.Or(gitwt.Top(dir), dir))
}

// standLine is s for a person.
func standLine(s away.Stand, name string) string {
	where := name
	if s.IsAll {
		where = "all projects"
	}
	text := "You are at the computer"
	switch s.State {
	case away.Away:
		text = "You are away"
	case away.Phone:
		text = "You are on the phone"
	}
	text += " (" + where + ")"
	if !s.Until.IsZero() {
		text += " until " + s.Until.Local().Format("2006-01-02 15:04")
	}
	return text + "."
}

// returned is what happened in a project during an absence.
type returned struct {
	Project string `json:"project"`
	away.Absence
	Done    []string `json:"done"`
	Decided []string `json:"decided"`
	Stuck   []string `json:"stuck"`
	Waiting []string `json:"waiting"`
	// Problems are what could not be read, a line each.
	Problems []string `json:"problems"`
	Text     string   `json:"text"`
}

// read fills r from the journal, the open questions and the board, each on its own.
// Outside a board there is none of them, and nothing to tell.
func (r *returned) read() {
	missing := func(err error) {
		if err != nil {
			r.Problems = append(r.Problems, err.Error())
		}
	}
	j, err := openJournal()
	if errors.Is(err, ticket.ErrNoStore) {
		return
	}
	missing(err)
	s, err := openStore()
	if err != nil {
		missing(err)
		return
	}
	src := newWebSource(s, refs)
	if j != nil {
		all, err := j.Since(r.From)
		missing(err)
		kinds, _ := src.laneKinds()
		events, _ := eventsOf(all, kinds)
		slices.Reverse(events) // oldest first, as it happened
		for _, e := range events {
			line := eventLine(e.Entry)
			switch {
			case e.Kind == journal.Decided:
				r.Decided = append(r.Decided, line)
			case e.Kind == journal.Stuck, e.LaneKind == web.LaneParking:
				r.Stuck = append(r.Stuck, line)
			case e.LaneKind != web.LaneHuman: // those wait, below
				r.Done = append(r.Done, line)
			}
		}
	}
	asked, err := src.Questions()
	missing(err)
	isAsked := map[string]bool{}
	for _, q := range asked {
		isAsked[strings.ToUpper(q.Ticket)] = true
		r.Waiting = append(r.Waiting, strings.TrimSpace(q.Ticket+" "+q.Question))
	}
	waiting, found, err := src.waiting()
	missing(err)
	r.Problems = append(r.Problems, waiting.Problems...)
	for _, t := range found {
		if h := ticket.Handle(t.ID); !isAsked[h] {
			r.Waiting = append(r.Waiting, fmt.Sprintf("%s %s (%s)", h, journal.OneLine(t.Title), t.Status))
		}
	}
}

// eventLine is e with its time of day and without its kind, which the heading says.
func eventLine(e journal.Entry) string {
	line := strings.TrimSpace(strings.TrimPrefix(e.Line(), string(e.Kind)))
	return e.At.Local().Format("15:04") + " " + line
}

func (r *returned) text() string {
	var b strings.Builder
	day := "15:04"
	if r.To.Sub(r.From) >= 24*time.Hour {
		day = "2006-01-02 15:04"
	}
	fmt.Fprintf(&b, "You were away from %s to %s.\n", r.From.Local().Format(day), r.To.Local().Format(day))
	section := func(head string, lines []string, isNewestLast bool) {
		more := len(lines) - awayShown
		if more > 0 {
			if isNewestLast {
				lines = lines[more:]
			} else {
				lines = lines[:awayShown]
			}
		}
		printSection(&b, head, lines)
		if more > 0 {
			fmt.Fprintf(&b, "  and %d more\n", more)
		}
	}
	section("Done", r.Done, true)
	section("Decided without you", r.Decided, true)
	if len(r.Stuck) > 0 {
		section("Stuck", r.Stuck, true)
	}
	section("Waiting for you", r.Waiting, false)
	if len(r.Problems) > 0 {
		section("Not everything could be read", r.Problems, false)
	}
	fmt.Fprintf(&b, "All of it: jaira journal --since %s\n", r.From.Format(time.RFC3339))
	return b.String()
}

func printSection(w io.Writer, head string, lines []string) {
	if len(lines) == 0 {
		fmt.Fprintf(w, "%s: nothing\n", head)
		return
	}
	fmt.Fprintf(w, "%s:\n", head)
	for _, l := range lines {
		fmt.Fprintf(w, "  %s\n", l)
	}
}

// parseUntil reads a point in time to come the way a person types it.
func parseUntil(v string, now time.Time) (time.Time, error) {
	v = strings.TrimSpace(v)
	end, isRead := time.Time{}, false
	local := now.Local()
	if days, ok := strings.CutSuffix(v, "d"); ok {
		if n, err := strconv.Atoi(days); err == nil && n > 0 && n <= 366 {
			end, isRead = now.AddDate(0, 0, n), true
		}
	} else if d, err := time.ParseDuration(v); err == nil {
		end, isRead = now.Add(d), true
	} else if t, err := time.Parse(time.RFC3339, v); err == nil {
		end, isRead = t, true
	} else if t, err := time.Parse("15:04", v); err == nil {
		end, isRead = time.Date(local.Year(), local.Month(), local.Day(), t.Hour(), t.Minute(), 0, 0, time.Local), true
		if !end.After(now) {
			end = time.Date(local.Year(), local.Month(), local.Day()+1, t.Hour(), t.Minute(), 0, 0, time.Local)
		}
	} else {
		for _, layout := range []string{"2006-01-02", "2006-01-02 15:04", "2006-01-02T15:04"} {
			if t, err := time.ParseInLocation(layout, v, time.Local); err == nil {
				end, isRead = t, true
			}
		}
	}
	switch {
	case !isRead:
		return time.Time{}, fail(ExitUsage, "usage", "--until %q is no time: use 90m, 8h, 3d, 18:30, 2026-12-29 or \"2026-12-29 18:30\"", v)
	case !end.After(now):
		return time.Time{}, fail(ExitUsage, "usage", "--until %q is over already", v)
	}
	return end, nil
}
