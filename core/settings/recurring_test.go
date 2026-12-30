package settings_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/selfupdate"
	"github.com/BeMuCa/jaira/core/settings"
)

func TestEveryRecurringTaskSaysWhatAPersonNeeds(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range settings.Recurrings {
		if seen[r.ID] || r.ID == "" || r.Name == "" || r.In == "" || !strings.HasSuffix(r.Does, ".") {
			t.Errorf("%q: twice, or without a name, a place or its sentence", r.ID)
		}
		seen[r.ID] = true
		if r.Fixed == "" && (r.Min <= 0 || r.Default < r.Min || r.Why == "") {
			t.Errorf("%s can be changed and has no floor with a reason: %+v", r.ID, r)
		}
		if r.Max != 0 && (r.Max < r.Default || r.Till == "") {
			t.Errorf("%s has a ceiling below its default, or without a reason", r.ID)
		}
		if r.Fixed != "" && r.Min+r.Max != 0 {
			t.Errorf("%s cannot be changed and has bounds", r.ID)
		}
	}
	if d := settings.RecurringByID(settings.EveryReleaseCheck).Default; d != selfupdate.MaxAge {
		t.Errorf("the look for a new jaira is listed with %v, and is done every %v", d, selfupdate.MaxAge)
	}
}

func TestAnIntervalIsWhatSettingsSayAboveItsFloor(t *testing.T) {
	for _, r := range settings.Recurrings {
		t.Run(r.ID, func(t *testing.T) {
			t.Setenv("JAIRA_HOME", t.TempDir())
			is := func(want time.Duration) {
				t.Helper()
				if got := settings.Load().Interval(r.ID); got != want {
					t.Errorf("%v, want %v", got, want)
				}
			}
			is(r.Default)
			if r.Fixed != "" {
				if _, err := settings.SetInterval(r.ID, "1h"); err == nil {
					t.Error("it was changed")
				}
				return
			}
			longer := 2 * r.Default
			if r.Max > 0 {
				longer = r.Max
				if _, err := settings.SetInterval(r.ID, (r.Max + time.Millisecond).String()); err == nil {
					t.Error("above its ceiling was taken")
				}
			}
			if _, err := settings.SetInterval(r.ID, longer.String()); err != nil {
				t.Fatal(err)
			}
			is(longer)
			for _, bad := range []string{"soon", "0s", "-5m", "10", (r.Min - time.Millisecond).String(), "100000h"} {
				if _, err := settings.SetInterval(r.ID, bad); err == nil {
					t.Errorf("%q was taken", bad)
				}
			}
			is(longer)
			if _, err := settings.SetInterval(r.ID, " "); err != nil {
				t.Fatal(err)
			}
			is(r.Default)
			// By hand nobody is asked: the floor counts, and the page says so.
			file := `{"every":{"` + r.ID + `":"1ms","other":7},"fetch-every":"1ms","snapshot-every":"1ms","hook":"x"}`
			if err := os.WriteFile(filepath.Join(settings.Home(), "settings.json"), []byte(file), 0o644); err != nil {
				t.Fatal(err)
			}
			is(r.Min)
			if s := settings.Load(); r.Max > 0 {
				s.Every = []byte(`{"` + r.ID + `":"2000h"}`)
				if got := s.Interval(r.ID); got != r.Max || !strings.Contains(s.IntervalProblem(r.ID), "at most") {
					t.Errorf("2000h by hand is %v, %q", got, s.IntervalProblem(r.ID))
				}
			}
			if s := settings.Load(); s.Hook != "x" || !strings.Contains(s.IntervalProblem(r.ID), "at least") {
				t.Errorf("hook %q, problem %q", s.Hook, s.IntervalProblem(r.ID))
			}
		})
	}
}

// What this build cannot read is left as it is, and said.
func TestSettingAnIntervalKeepsTheOtherEntries(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	path := filepath.Join(settings.Home(), "settings.json")
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	has := func(want string) {
		t.Helper()
		raw, err := os.ReadFile(path)
		if got := strings.Join(strings.Fields(string(raw)), ""); err != nil || !strings.Contains(got, want) {
			t.Errorf("%s, %v, want %s in it", got, err, want)
		}
	}
	write(`{"every":{"pull-requests":30,"newer":{"a":1}}}`)
	if s := settings.Load(); s.Interval(settings.EveryPullRequests) != 15*time.Minute || !strings.Contains(s.IntervalProblem(settings.EveryPullRequests), "30") {
		t.Errorf("%v, %q", s.Interval(settings.EveryPullRequests), s.IntervalProblem(settings.EveryPullRequests))
	}
	if _, err := settings.Update(func(s *settings.Settings) { s.FoldEmptyLanes = true }); err != nil {
		t.Fatal(err)
	}
	has(`"pull-requests":30`)
	if _, err := settings.SetInterval(settings.EveryBoardRefs, "1m"); err != nil {
		t.Fatal(err)
	}
	has(`"newer":{"a":1}`)
	has(`"board-refs":"1m"`)
	for _, none := range []string{`{}`, `{"every":null}`, `{"every":{}}`} {
		write(none)
		if p := settings.Load().EveryProblem(); p != "" {
			t.Errorf("%s: %q", none, p)
		}
		if _, err := settings.SetInterval(settings.EveryBoardRefs, "1m"); err != nil {
			t.Errorf("%s: %v", none, err)
		}
		has(`"every":{"board-refs":"1m"}`)
	}
	for _, bad := range []string{`"often"`, `["x"]`, `5`, `true`} {
		write(`{"every":` + bad + `,"hook":"x"}`)
		if s := settings.Load(); s.Hook != "x" || s.Interval(settings.EveryBoardRefs) != 30*time.Second || !strings.Contains(s.EveryProblem(), "the defaults count") {
			t.Errorf("%s: hook %q, %v, %q", bad, s.Hook, s.Interval(settings.EveryBoardRefs), s.EveryProblem())
		}
		if _, err := settings.SetInterval(settings.EveryBoardRefs, "1m"); err == nil {
			t.Errorf("%s was written over", bad)
		}
		has(`"every":` + bad)
	}
}

// timers are the files with something that waits or repeats in them, and how often. The
// ones that repeat a task by themselves name it as Recurrings does; the others say what
// they are instead.
var timers = map[string]struct {
	n    int
	what string
}{
	"core/refsync/schedule.go":       {3, "fetch unsent"},
	"core/snapshot/schedule.go":      {3, "snapshot"},
	"core/selfupdate/cache.go":       {1, "release-check"},
	"internal/cli/journal.go":        {1, "journal"},
	"core/boardwatch/watch.go":       {2, "board-watch"},
	"core/web/web.go":                {1, "web-fetch"},
	"core/web/events.go":             {2, "web-page"},
	"internal/cli/workers_remote.go": {2, "other-computers remote-overview"},
	"internal/cli/pr.go":             {1, "pr-watch"},
	"internal/tui/model.go":          {1, "board-files board-refs board-reparse board-version pull-requests"},
	"internal/tui/refs.go":           {1, "fetch"},

	"core/web/ui/src/app/App.svelte":                        {1, "web-page"},
	"core/web/ui/src/features/set-away/ui/AwayPanel.svelte": {1, "web-page"},
	"core/web/ui/src/pages/messages/ui/MessagesPage.svelte": {1, "web-page"},
	"core/web/ui/src/pages/waiting/ui/WaitingPage.svelte":   {3, "web-page"},
	"core/mod/builtin/jaira-cockpit/hooks/register.tsx": {10,
		"cockpit-minute cockpit-messages cockpit-phone cockpit-phone-asks cockpit-pull-requests cockpit-cleanup cockpit-new-pr cockpit-workers"},

	"core/bgrun/bgrun.go":               {1, "-: the record of a run"},
	"core/bgrun/lock.go":                {2, "-: waits for a lock"},
	"core/bgrun/testdata/probe/main.go": {2, "-: a test's program"},
	"core/gitref/gitref.go":             {1, "-: tries a push again"},
	"core/hook/hook.go":                 {1, "-: the time limit of a hook"},
	"core/notify/notify.go":             {1, "-: a time limit"},
	"core/queue/limit_linux.go":         {1, "-: measures a command that runs"},
	"core/queue/load.go":                {1, "-: measures a command that runs"},
	"core/queue/queue.go":               {1, "-: a command waits for its turn"},
	"core/queue/run_unix.go":            {3, "-: measures a command that runs"},
	"core/queue/run_windows.go":         {2, "-: measures a command that runs"},
	"core/ticket/store.go":              {7, "-: waits for a lock, and keeps one"},
	"core/web/hub.go":                   {1, "-: a time limit"},
	"core/worker/worker.go":             {1, "-: a pause while typing"},
	"internal/cli/name.go":              {1, "-: a time limit"},
	"internal/cli/workers_continue.go":  {1, "-: a command waits for the other computer's answer"},
	"internal/tui/snake.go":             {1, "-: a moving picture"},
	"internal/tui/recurring.go":         {1, "-: reads the record of a run"},
}

var (
	goTimer = regexp.MustCompile(`time\.(?:NewTicker|NewTimer|Tick|AfterFunc|After)\(|time\.Sleep\b|tea\.(?:Tick|Every)\(|bgrun\.Task\b|\bTask\{|MaxAge = `)
	jsTimer = regexp.MustCompile(`setInterval\(|clock\.every\(|\brepeat\(\$|clock\.after\((?:[^0]|0[^,])`)
	comment = regexp.MustCompile(`(?m)^\s*//.*$`)
)

// Whoever adds something that repeats is told here to put it onto the page.
func TestEveryTimerIsOnThePageOrSaysWhyNot(t *testing.T) {
	root := filepath.Join("..", "..")
	found := map[string]int{}
	for _, dir := range []string{"core", "internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			name := d.Name()
			if d.IsDir() {
				if name == "node_modules" || name == "dist" || name == "shipped" || name == "tests" {
					return filepath.SkipDir
				}
				return nil
			}
			find := jsTimer
			switch filepath.Ext(name) {
			case ".go":
				find = goTimer
			case ".ts", ".tsx", ".svelte":
			default:
				return nil
			}
			if strings.HasSuffix(name, "_test.go") || strings.Contains(name, ".test.") {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			if n := len(find.FindAll(comment.ReplaceAll(raw, nil), -1)); n > 0 {
				found[filepath.ToSlash(rel)] = n
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	const say = "a task that repeats by itself belongs into core/settings/recurring.go, so that it is on the settings page; then enter it in this test, or say here why it is none"
	for path, n := range found {
		if timers[path].n != n {
			t.Errorf("%s has %d timers, known are %d: %s", path, n, timers[path].n, say)
		}
	}
	listed := map[string]bool{}
	for path, at := range timers {
		if found[path] == 0 {
			t.Errorf("%s has no timer any more: take it out here", path)
		}
		if strings.HasPrefix(at.what, "-: ") {
			continue
		}
		for _, id := range strings.Fields(at.what) {
			listed[id] = true
			if settings.RecurringByID(id).ID == "" {
				t.Errorf("%s names %q, which is not on the page", path, id)
			}
		}
	}
	for _, r := range settings.Recurrings {
		if !listed[r.ID] {
			t.Errorf("%s is on the page, and no timer here belongs to it", r.ID)
		}
	}
}

// The cockpit reads the same settings.json and brings its own copy of the table.
func TestTheCockpitHasTheSameIntervals(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "mod", "builtin", "jaira-cockpit", "hooks", "intervals.ts"))
	if err != nil {
		t.Fatal(err)
	}
	theirs := map[string][3]time.Duration{}
	ms := func(s string) time.Duration {
		n, err := strconv.Atoi(strings.ReplaceAll(s, "_", ""))
		if err != nil {
			t.Fatal(err)
		}
		return time.Duration(n) * time.Millisecond
	}
	for _, m := range regexp.MustCompile(`'([\w-]+)': \{ ms: ([\d_]+), min: ([\d_]+)(?:, max: ([\d_]+))? \}`).FindAllStringSubmatch(string(raw), -1) {
		theirs[m[1]] = [3]time.Duration{ms(m[2]), ms(m[3])}
		if m[4] != "" {
			theirs[m[1]] = [3]time.Duration{ms(m[2]), ms(m[3]), ms(m[4])}
		}
	}
	n := 0
	for _, r := range settings.Recurrings {
		if r.In != settings.InCockpit || r.Fixed != "" {
			continue
		}
		n++
		if got := theirs[r.ID]; got != [3]time.Duration{r.Default, r.Min, r.Max} {
			t.Errorf("%s: the cockpit has %v, the page %v from %v to %v", r.ID, got, r.Default, r.Min, r.Max)
		}
	}
	if n != len(theirs) {
		t.Errorf("the cockpit has %d intervals, the page %d", len(theirs), n)
	}
}

// What fetches besides the interval is named on the page: every command whose file asks
// the remote for the refs.
func TestThePageNamesTheCommandsThatFetch(t *testing.T) {
	also := settings.RecurringByID(settings.EveryFetch).Also
	named := map[string]string{
		"pull.go": "pull", "msg.go": "msg", "handover.go": "handover", "reject.go": "reject", "inbox.go": "inbox", "people.go": "people",
		"mailbox.go": "mailbox", "name.go": "whoami", "answering.go": "answering on", "steer.go": "steer", "fetch.go": "jaira fetch",
		"workers.go": "jaira worker", "workers_continue.go": "continue", "workers_remote.go": "watch and listen", "workers_overview.go": "--on",
	}
	files, err := filepath.Glob(filepath.Join("..", "..", "internal", "cli", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	fetches := regexp.MustCompile(`\.Repo\.Fetch\(\)|\br\.Fetch\(\)|refs\.Incoming\(\)`)
	for _, f := range files {
		name := filepath.Base(f)
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(name, "_test.go") || !fetches.Match(comment.ReplaceAll(raw, nil)) {
			continue
		}
		if word := named[name]; word == "" || !strings.Contains(also, word) {
			t.Errorf("%s fetches, and the page does not say so (%q)", name, word)
		}
	}
	for _, want := range []string{"start of the board", "pull", "msg", "handover", "reject"} {
		if !strings.Contains(also, want) {
			t.Errorf("the page does not name %q", want)
		}
	}
}
