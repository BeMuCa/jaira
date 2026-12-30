package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/BeMuCa/jaira/core/bgrun"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/selfupdate"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/snapshot"
	"github.com/BeMuCa/jaira/core/ticket"
)

// interval is how often a recurring task of the board runs. It is read off the settings
// each time, so what is changed on the page counts from the next round on.
func interval(id string) time.Duration { return settings.Load().Interval(id) }

// maxTick is how long the board sleeps at most: a longer interval that is made shorter on
// the page must not be slept out first.
const maxTick = 10 * time.Second

// tickEvery is how long the board sleeps between two looks at what is due.
func tickEvery() time.Duration {
	if every := interval(settings.EveryBoardFiles); every < maxTick {
		return every
	}
	return maxTick
}

// areFilesDue says whether this tick looks at the ticket files; each does, unless they
// are looked at less often than the board wakes.
func areFilesDue() bool {
	every := interval(settings.EveryBoardFiles)
	return every <= maxTick || time.Since(ranAt(settings.EveryBoardFiles)) >= every
}

// boardRuns is when the board of this process did each of its recurring tasks last.
var boardRuns sync.Map // id -> time.Time

func noteRun(id string) { boardRuns.Store(id, time.Now()) }

func ranAt(id string) time.Time {
	if at, ok := boardRuns.Load(id); ok {
		return at.(time.Time)
	}
	return time.Time{}
}

// lastRun is when a task ran last on this computer, zero where nobody noted it. A task
// that runs in more than one place counts where it ran last.
func lastRun(id, stateDir string) time.Time {
	stamp := func(name string) time.Time {
		return bgrun.Task{Stamp: filepath.Join(stateDir, name)}.Read().RanAt
	}
	at := []time.Time{ranAt(id), bgrun.Noted(stateDir, id), cockpitRan(id)}
	switch id {
	case settings.EveryFetch:
		at = append(at, stamp("fetch.json"))
	case "journal":
		at = append(at, stamp("journal-sync.json"))
	case "unsent":
		at = append(at, stamp("resend.json"))
	case settings.EveryPullRequests:
		at = append(at, refsync.PRAskedAt(stateDir))
	case settings.EverySnapshot:
		at = append(at, snapshot.ReadStamp(stateDir).RanAt)
	case settings.EveryReleaseCheck:
		if c, ok := selfupdate.Read(); ok {
			at = append(at, c.CheckedAt)
		}
	}
	return slices.MaxFunc(at, time.Time.Compare)
}

// cockpitRuns is the file the cockpits write once a minute, with the time of each of
// their tasks: hooks/intervals.ts.
const cockpitRuns = "cockpit-runs.json"

func cockpitRan(id string) time.Time {
	raw, err := os.ReadFile(filepath.Join(settings.Home(), cockpitRuns))
	if err != nil {
		return time.Time{}
	}
	var runs map[string]time.Time
	if json.Unmarshal(raw, &runs) != nil {
		return time.Time{}
	}
	return runs[id]
}

// recurringScreen lists what jaira repeats by itself, with the interval of each, and
// changes it. It hangs off the settings menu; the value being typed is the menu's.
type recurringScreen struct {
	stateDir string
	cur      settings.Settings
	idx      int
}

func openRecurring(root string) (*recurringScreen, error) {
	s, err := ticket.At(root)
	if err != nil {
		return nil, err
	}
	return &recurringScreen{stateDir: s.RepoStateDir(), cur: settings.Load()}, nil
}

func (r *recurringScreen) at() settings.Recurring { return settings.Recurrings[r.idx] }

// recurringKey is a key on the page while no value is open.
func (s *settingsScreen) recurringKey(k string) string {
	r := s.recurring
	s.err = ""
	switch k {
	case "esc", "q":
		s.recurring = nil
	case "j", "down":
		r.idx = min(r.idx+1, len(settings.Recurrings)-1)
	case "k", "up":
		r.idx = max(r.idx-1, 0)
	case "enter":
		if r.at().Fixed == "" {
			s.open, s.buf = settingsActionInterval, settings.ShortDuration(r.cur.Interval(r.at().ID))
		}
	}
	return settingsActionNone
}

// saveInterval writes the value typed. One that does not count stays open, with the
// reason below it.
func (s *settingsScreen) saveInterval() string {
	now, err := settings.SetInterval(s.recurring.at().ID, s.buf)
	if err != nil {
		s.err = err.Error()
		return settingsActionNone
	}
	s.recurring.cur = now
	s.open, s.buf, s.err = "", "", ""
	return settingsActionNone
}

func (s *settingsScreen) renderRecurring(w, height int) string {
	r := s.recurring
	hints := []string{"↑↓ choose", "enter change", "esc back"}
	if r.at().Fixed != "" {
		hints = []string{"↑↓ choose", "esc back"}
	}
	if s.open == settingsActionInterval {
		hints = []string{"a time like 90s, 10m, 72h", "enter save", "empty: the default", "esc cancel"}
	}
	foot := wrapHints(hints, max(1, w))
	now := time.Now()
	rows := make([]string, 0, len(settings.Recurrings))
	for i, t := range settings.Recurrings {
		lead, name := "  ", t.Name
		if i == r.idx {
			lead, name = stySelected.Render("▌ "), stySelected.Render(name)
		}
		value := styMeta.Render(r.value(t))
		if i == r.idx && s.open == settingsActionInterval {
			value = stySelected.Render("[" + s.buf + "_]")
		}
		var sb strings.Builder
		sb.WriteString(truncate(lead+name+"  "+value+styMeta.Render(" · "+ranText(lastRun(t.ID, r.stateDir), now)), w))
		say := func(text string) { sb.WriteString("\n" + styMeta.Render("      "+wrap(text, max(10, w-6), 6))) }
		say(t.Does + " Runs: " + t.In + ".")
		if t.Also != "" {
			say("Also: " + t.Also + ".")
		}
		if t.Fixed != "" {
			say("Cannot be changed: " + t.Fixed + ".")
		} else {
			say("At least " + settings.ShortDuration(t.Min) + ": " + t.Why + ".")
		}
		bad := r.cur.IntervalProblem(t.ID)
		if i == r.idx && s.err != "" {
			bad = s.err
		}
		if bad != "" {
			sb.WriteString("\n" + styErr.Render("      "+wrap(bad, max(10, w-6), 6)))
		}
		rows = append(rows, sb.String())
	}
	head := styLaneTitle.Render("What jaira repeats by itself") + "\n" + styBar.Render(strings.Repeat("─", w)) + "\n"
	return head + strings.Join(keepInView(rows, r.idx, height-3-len(foot)), "\n") + "\n\n" + styMeta.Render(strings.Join(foot, "\n"))
}

func (r *recurringScreen) value(t settings.Recurring) string {
	switch d := r.cur.Interval(t.ID); {
	case d == 0:
		return "with the fetch"
	case t.Fixed == "" && d != t.Default:
		return fmt.Sprintf("every %s (default %s)", settings.ShortDuration(d), settings.ShortDuration(t.Default))
	default:
		return "every " + settings.ShortDuration(d)
	}
}

// ranText says how long ago at was.
func ranText(at, now time.Time) string {
	switch d := now.Sub(at); {
	case at.IsZero():
		return "last run not noted"
	case d < 2*time.Second:
		return "just now"
	case d < time.Minute:
		return fmt.Sprintf("last %ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("last %d min ago", int(d.Minutes()))
	default:
		return "last " + at.Local().Format("2006-01-02 15:04")
	}
}
