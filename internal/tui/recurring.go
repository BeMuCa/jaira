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

// maxTick is how long the board sleeps at most before it asks again whether a fetch is
// due: a longer interval that is made shorter on the page must not be slept out first.
const maxTick = 10 * time.Second

// boardRuns is when this process did each recurring task of the board last, for each of
// the boards it had open.
var boardRuns sync.Map // boardRun -> time.Time

// boardRun is a task on the board at root, "" for one that is of no board.
type boardRun struct{ root, id string }

func noteRun(root, id string) { boardRuns.Store(boardRun{root, id}, time.Now()) }

// fullRead marks that every ticket is read anew now.
func (m *Model) fullRead() {
	m.fullAt = time.Now()
	noteRun(m.store.Root, settings.EveryBoardReparse)
}

func ranAt(root, id string) time.Time {
	if at, ok := boardRuns.Load(boardRun{root, id}); ok {
		return at.(time.Time)
	}
	return time.Time{}
}

// lastRun is when a task ran last on this computer, zero where nobody noted it. A task
// that runs in more than one place counts where it ran last.
func lastRun(id, root, stateDir string) time.Time {
	stamp := func(name string) time.Time {
		return bgrun.Task{Stamp: filepath.Join(stateDir, name)}.Read().RanAt
	}
	at := []time.Time{ranAt(root, id), ranAt("", id), bgrun.Noted(stateDir, id), cockpitRan(id)}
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
	root     string
	stateDir string
	cur      settings.Settings
	idx      int
}

func openRecurring(root string) (*recurringScreen, error) {
	s, err := ticket.At(root)
	if err != nil {
		return nil, err
	}
	return &recurringScreen{root: root, stateDir: s.RepoStateDir(), cur: settings.Load()}, nil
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
		sb.WriteString(truncate(lead+name+"  "+value+styMeta.Render(" · "+ranText(lastRun(t.ID, r.root, r.stateDir), now)), w))
		say := func(text string) { sb.WriteString("\n" + styMeta.Render("      "+wrap(text, max(10, w-6), 6))) }
		say(t.Does + " Runs: " + t.In + ".")
		if t.Also != "" {
			say("Also: " + t.Also + ".")
		}
		if t.Fixed != "" {
			say("Cannot be changed: " + t.Fixed + ".")
		} else {
			say("Can be changed: " + t.Bounds() + ".")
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
	// In the place of the rule, so that the page is as high with it as without.
	rule := styBar.Render(strings.Repeat("─", w))
	if bad := r.cur.EveryProblem(); bad != "" {
		rule = styErr.Render(truncate(bad, w))
	}
	head := styLaneTitle.Render("What jaira repeats by itself") + "\n" + rule + "\n"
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
