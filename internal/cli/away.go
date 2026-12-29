package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"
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
project where the cockpit runs - in that project alone, also after --all. The
cockpit asks first whether you are back; after a No, writing does not end it ('jaira
back --answer'). Writing does not end 'phone'. jaira never sets it by itself.

Being away is no consent: what needs your yes waits for it. Only 'jaira mandate on'
lets the teamlead accept and merge meanwhile, and only while you set 'away'
yourself: in a terminal, in the cockpit or on an unlocked device. One an agent
set only keeps it quiet ("by_person": false under --json).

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
				if err := away.Set(settings.Home(), target, state, end, byPerson()); err != nil {
					return err
				}
			}
			s, err := away.Of(settings.Home(), root)
			if err != nil {
				return err
			}
			if g.jsonOut {
				in, isEverywhere, err := awayWhere(root)
				if err != nil {
					return err
				}
				return emit(cmd.OutOrStdout(), awayJSON{Project: root, Stand: s, AwayIn: in, IsAwayEverywhere: isEverywhere})
			}
			fmt.Fprintln(cmd.OutOrStdout(), standLine(s, web.ProjectNames([]string{root})[0]))
			if s.Mandate {
				fmt.Fprintln(cmd.OutOrStdout(), mandateLine(s))
			}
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
	// AwayIn names every known project the person is away in. IsAwayEverywhere says
	// that they are away in all: in each of several, or by --all, which holds in
	// repositories no list names too.
	AwayIn           []string `json:"away_in"`
	IsAwayEverywhere bool     `json:"away_everywhere"`
}

// awayWhere is AwayIn and IsAwayEverywhere of awayJSON, seen from the project at root.
func awayWhere(root string) ([]string, bool, error) {
	all, err := awayIn(projectRoots(root))
	in, isAll := []string{}, false
	for _, p := range all.Projects {
		if p.State == away.Away {
			in, isAll = append(in, p.Name), isAll || p.IsAll
		}
	}
	slices.Sort(in) // the project list goes by last use, and the question would jump about
	return in, (isAll || len(in) > 1) && len(in) == len(all.Projects), err
}

func newBackCmd() *cobra.Command {
	var isAll, isWriting bool
	var answer string
	cmd := &cobra.Command{
		Use:   "back",
		Short: "Say that you are at the computer again, and read what happened meanwhile",
		Long: `Ends 'jaira away' and 'jaira away phone' for this project, with --all for every
project, and prints what happened in this one while you were away: what is
finished, what was decided without you and what waits for you. An absence is told
once per project, also one that ended by itself at --until; the others tell theirs
when you write there or run 'jaira back' in them.

--if-away ends only 'away' and leaves 'phone' as it is. It is what a session runs
when the person writes again; where nobody was away it changes and prints nothing.

--answer says what the person answered to "are you back?", for every project they
are away in; 'phone' stays as it is. 'yes' ends it there. 'no' keeps it on, and
'jaira mandate' as it is, though they go on writing (--if-away then ends nothing),
until 'jaira back', 'yes' or --until. Only a person says 'no', at a terminal, in the
cockpit or on an unlocked device: an agent is refused (exit 3, person_only).`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if isAll && isWriting {
				return fail(ExitUsage, "usage", "back: --if-away is about this project only; leave out --all")
			}
			if cmd.Flags().Changed("answer") {
				switch {
				case isAll || isWriting:
					return fail(ExitUsage, "usage", "back: --answer is about every project you are away in; leave out --all and --if-away")
				case answer != "yes" && answer != "no":
					return fail(ExitUsage, "usage", "back: --answer %q is neither yes nor no", answer)
				case answer == "no" && !byPerson():
					return fail(ExitValidation, "person_only",
						"only the person says that they stay away: 'jaira back --answer no' at a terminal, the cockpit, or an unlocked device in 'jaira web'")
				}
				if err := away.Answer(settings.Home(), answer == "yes"); err != nil {
					return err
				}
				if answer == "no" {
					if g.jsonOut {
						return emit(cmd.OutOrStdout(), returnedNothing(awayProject()))
					}
					fmt.Fprintln(cmd.OutOrStdout(), "Where you are away it goes on, also when you write. 'jaira back' ends it.")
					return nil
				}
				isWriting = true // what follows is about this project, and leaves the phone
			}
			if isAll {
				if err := away.Set(settings.Home(), "", away.Here, time.Time{}, false); err != nil {
					return err
				}
			}
			root := awayProject()
			was, err := away.Back(settings.Home(), root, isWriting)
			if err != nil {
				return err
			}
			out := returnedNothing(root)
			out.Away = append(out.Away, was...)
			if len(was) > 0 {
				out.read()
				out.Text = out.text(time.Now())
			}
			w := cmd.OutOrStdout()
			switch {
			case g.jsonOut:
				err = emit(w, out)
			case out.Text != "":
				_, err = fmt.Fprint(w, out.Text)
			case answer == "yes":
				_, err = fmt.Fprintln(w, "You are back wherever you were away.")
			case !isWriting:
				_, err = fmt.Fprintln(w, "You are at the computer. Nothing to tell: you were not away.")
			}
			if err != nil || len(was) == 0 {
				return err
			}
			return away.Told(settings.Home(), root, was)
		},
	}
	cmd.Flags().BoolVar(&isAll, "all", false, "for every project on this computer")
	cmd.Flags().BoolVar(&isWriting, "if-away", false, "end only 'away', not 'phone': for a session whose person writes again")
	cmd.Flags().StringVar(&answer, "answer", "", "the person's answer to \"are you back?\", for every project they are away in: yes or no")
	return cmd
}

// awayProject is the project a command run here is about, under the root 'jaira web'
// lists it by. It needs no board: a teamlead can sit in any repository.
func awayProject() string {
	if s, err := ticket.Discover(g.dir); err == nil {
		return project.Board(s.Root)
	}
	dir := project.Canonical(g.dir)
	top := cmp.Or(gitwt.Top(dir), dir)
	return project.Board(cmp.Or(gitwt.MainCheckout(top), top))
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

// returned is what happened in a project while the person was away.
type returned struct {
	Project string `json:"project"`
	// Away are the absences this tells about, oldest first.
	Away []away.Absence `json:"away"`
	// Accepted are the tickets the teamlead accepted for the person, all of them.
	Accepted []string `json:"accepted"`
	Done     []string `json:"done"`
	Decided  []string `json:"decided"`
	Stuck    []string `json:"stuck"`
	Waiting  []string `json:"waiting"`
	// Problems are what could not be read, a line each.
	Problems []string `json:"problems"`
	Text     string   `json:"text"`
}

// returnedNothing has its lists as [] and not null under --json.
func returnedNothing(root string) returned {
	return returned{Project: root, Away: []away.Absence{}, Accepted: []string{}, Done: []string{}, Decided: []string{}, Stuck: []string{}, Waiting: []string{}, Problems: []string{}}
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
		all, err := j.Since(r.Away[0].From)
		missing(err)
		inAbsence := func(at time.Time) bool {
			return slices.ContainsFunc(r.Away, func(a away.Absence) bool { return !at.Before(a.From) && !at.After(a.To) })
		}
		for _, e := range all { // off the whole journal: eventsOf is cut
			if e.Kind == journal.Accepted && inAbsence(e.At) {
				r.Accepted = append(r.Accepted, eventLine(e, time.Now()))
			}
		}
		kinds, _ := src.laneKinds()
		events, _ := eventsOf(all, kinds)
		slices.Reverse(events) // oldest first, as it happened
		now := time.Now()
		for _, e := range events {
			// What came between or after them was done or decided with the person there.
			if e.Kind == journal.Accepted || !inAbsence(e.At) {
				continue
			}
			line := eventLine(e.Entry, now)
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

// clock is at as a time of day, with its date unless that is today.
func clock(at, now time.Time) string {
	at, now = at.Local(), now.Local()
	if at.Format(time.DateOnly) == now.Format(time.DateOnly) {
		return at.Format("15:04")
	}
	return at.Format("2006-01-02 15:04")
}

// eventLine is e with its time and without its kind, which the heading says.
func eventLine(e journal.Entry, now time.Time) string {
	line := strings.TrimSpace(strings.TrimPrefix(e.Line(), string(e.Kind)))
	return clock(e.At, now) + " " + line
}

func (r *returned) text(now time.Time) string {
	var b strings.Builder
	spans := make([]string, len(r.Away))
	for i, a := range r.Away {
		spans[i] = fmt.Sprintf("from %s to %s", clock(a.From, now), clock(a.To, now))
	}
	fmt.Fprintf(&b, "You were away %s.\n", strings.Join(spans, " and "))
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
	if len(r.Accepted) > 0 {
		printSection(&b, "Accepted for you by the teamlead", r.Accepted)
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
	fmt.Fprintf(&b, "All of it: jaira journal --since %s\n", r.Away[0].From.Format(time.RFC3339))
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
	end, ok := typedTime(v, now, 1)
	switch {
	case !ok:
		return time.Time{}, fail(ExitUsage, "usage", "--until %q is no time: use 90m, 8h, 3d, 18:30, 2026-12-29 or \"2026-12-29 18:30\"", v)
	case !end.After(now):
		return time.Time{}, fail(ExitUsage, "usage", "--until %q is over already", v)
	}
	return end, nil
}
