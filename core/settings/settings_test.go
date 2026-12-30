package settings_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/settings"
)

// Settings nobody has ever opened must not change how anything behaves: the
// remote is origin and the notification the ticket asked for is on.
func TestDefaultsWithNoFile(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())

	s := settings.Load()
	if got := s.RemoteFor(t.TempDir()); got != "origin" {
		t.Errorf("remote defaults to %q", got)
	}
	if !s.NotifyEnabled() {
		t.Error("notifications are off by default; the feature was asked for")
	}
	if s.Hook != "" {
		t.Errorf("a hook appeared out of nowhere: %q", s.Hook)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)

	want := settings.Settings{Remote: "board", NotifyOff: true, Hook: "/usr/local/bin/tell-me"}
	if err := settings.Save(want); err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "settings.json")); err != nil {
		t.Fatalf("settings file: %v", err)
	}
	got := settings.Load()
	if got.Remote != want.Remote || got.NotifyOff != want.NotifyOff || got.Hook != want.Hook {
		t.Errorf("round trip changed the settings: %+v", got)
	}
	if name := got.RemoteFor(t.TempDir()); name != "board" {
		t.Errorf("remote is %q", name)
	}
	if got.NotifyEnabled() {
		t.Error("notify-off was not honoured")
	}
}

// A broken settings file is one person's preferences, not a reason to refuse to
// open a board.
func TestAMalformedFileFallsBackToDefaults(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	s := settings.Load()
	if s.RemoteFor(t.TempDir()) != "origin" || !s.NotifyEnabled() {
		t.Errorf("a malformed file changed behaviour: %+v", s)
	}
}

func TestBlankRemoteIsStillOrigin(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	if err := settings.Save(settings.Settings{Remote: "   "}); err != nil {
		t.Fatal(err)
	}
	if got := settings.Load().RemoteFor(t.TempDir()); got != "origin" {
		t.Errorf("whitespace remote resolved to %q", got)
	}
}

// The landing branches decide when a ref may be removed, so what happens when
// nobody configured them is the important case: nothing is removable.
func TestLandingFallsBackToTheRemoteHeadAndThenToNothing(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())

	s := settings.Load()
	if got := s.Landing("origin", func() string { return "origin/master" }); len(got) != 1 || got[0] != "origin/master" {
		t.Errorf("with no config, want the remote head, got %v", got)
	}
	if got := s.Landing("origin", func() string { return "" }); len(got) != 0 {
		t.Errorf("with nothing resolvable, want no branches at all, got %v", got)
	}
	if got := s.Landing("origin", nil); len(got) != 0 {
		t.Errorf("want no branches when there is nobody to ask, got %v", got)
	}
}

// A configured list wins over the remote's head: the host's default branch is
// not necessarily the one a team cares about.
func TestConfiguredLandingBranchesWinAndAreRemotePrefixed(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	if err := settings.Save(settings.Settings{LandingBranches: []string{"main", " develop ", "", "origin/release/1.x"}}); err != nil {
		t.Fatal(err)
	}
	got := settings.Load().Landing("origin", func() string { return "origin/master" })
	want := []string{"origin/main", "origin/develop", "origin/release/1.x"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestIntervalDefaults(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	s := settings.Load()
	if s.SnapshotBranchName() != "jaira/board" {
		t.Errorf("snapshot branch defaults to %q", s.SnapshotBranchName())
	}
	if s.SnapshotInterval() != 72*time.Hour {
		t.Errorf("snapshot interval defaults to %v", s.SnapshotInterval())
	}
	if s.FetchInterval() != 10*time.Minute {
		t.Errorf("fetch interval defaults to %v", s.FetchInterval())
	}
	if s.LandingGraceInterval() != 3*24*time.Hour {
		t.Errorf("landing grace defaults to %v", s.LandingGraceInterval())
	}
}

// The intervals are durations, so the same field says "ninety seconds" for a
// screen recording and "three days" for a backup without a second field per
// unit.
func TestIntervalsAreDurations(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	if err := settings.Save(settings.Settings{
		FetchEvery: "90s", SnapshotEvery: "90m", LandingGrace: "48h",
	}); err != nil {
		t.Fatal(err)
	}
	s := settings.Load()
	if s.FetchInterval() != 90*time.Second {
		t.Errorf("fetch interval is %v", s.FetchInterval())
	}
	if s.SnapshotInterval() != 90*time.Minute {
		t.Errorf("snapshot interval is %v", s.SnapshotInterval())
	}
	if s.LandingGraceInterval() != 48*time.Hour {
		t.Errorf("landing grace is %v", s.LandingGraceInterval())
	}
}

// A value nobody can parse is one person's typo, not a reason to refuse to
// open a board: the background job keeps its usual pace and says nothing.
func TestAnUnreadableIntervalFallsBackToTheDefault(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	if err := settings.Save(settings.Settings{
		FetchEvery: "ten minutes", SnapshotEvery: "0s", LandingGrace: "-5h",
	}); err != nil {
		t.Fatal(err)
	}
	s := settings.Load()
	if s.FetchInterval() != 10*time.Minute {
		t.Errorf("nonsense fetch interval became %v", s.FetchInterval())
	}
	if s.SnapshotInterval() != 72*time.Hour {
		t.Errorf("a zero snapshot interval became %v", s.SnapshotInterval())
	}
	if s.LandingGraceInterval() != 3*24*time.Hour {
		t.Errorf("a negative grace became %v", s.LandingGraceInterval())
	}
}

// logbook-days has three answers that must stay apart: missing means four
// weeks, 0 means none, and a number means that many days — and 0 survives a
// save, which an int with omitempty would have dropped back to the default.
func TestLogbookWindow(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)

	if got := settings.Load().LogbookWindow(); got != settings.DefaultLogbookDays {
		t.Errorf("no file: window = %d, want %d", got, settings.DefaultLogbookDays)
	}
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{`{}`, settings.DefaultLogbookDays},
		{`{"logbook-days": 0}`, 0},
		{`{"logbook-days": 7}`, 7},
		{`{"logbook-days": -3}`, settings.DefaultLogbookDays},
	} {
		if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(tc.raw), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := settings.Load().LogbookWindow(); got != tc.want {
			t.Errorf("%s: window = %d, want %d", tc.raw, got, tc.want)
		}
	}

	zero := 0
	if err := settings.Save(settings.Settings{LogbookDays: &zero}); err != nil {
		t.Fatal(err)
	}
	if got := settings.Load().LogbookWindow(); got != 0 {
		t.Errorf("a saved 0 came back as %d", got)
	}
}

// The worker mode is the default: nothing written, or anything but "lanes",
// starts one agent through every lane. Only an explicit "lanes" keeps the
// one-agent-per-lane dispatcher.
func TestDispatchDefaultsToWorker(t *testing.T) {
	for in, want := range map[string]string{
		"": settings.DispatchWorker, "workr": settings.DispatchWorker,
		"worker": settings.DispatchWorker, " worker ": settings.DispatchWorker,
		"lanes": settings.DispatchLanes, " lanes ": settings.DispatchLanes,
	} {
		s := settings.Settings{Dispatch: in}
		if got := s.DispatchMode(); got != want {
			t.Errorf("dispatch %q: mode %q, want %q", in, got, want)
		}
	}
	if r := (settings.Settings{}).DispatchRole(); r != "jaira-worker" {
		t.Errorf("default role %q, want jaira-worker", r)
	}
	if r := (settings.Settings{Dispatch: "lanes"}).DispatchRole(); r != "jaira-dispatcher" {
		t.Errorf("lanes role %q, want jaira-dispatcher", r)
	}
	if r := (settings.Settings{Dispatch: "worker"}).DispatchRole(); r != "jaira-worker" {
		t.Errorf("worker role %q, want jaira-worker", r)
	}
}

// The chat model goes into a command line, so only a model name passes; no
// setting means no --model, the account default.
func TestChatModelName(t *testing.T) {
	for in, want := range map[string]string{
		"": "", "  ": "", "sonnet": "sonnet", " haiku ": "haiku",
		"claude-sonnet-5-5": "claude-sonnet-5-5", "opus[1m]": "opus[1m]",
		"sonnet; rm -rf ~": "", "it's": "", "$(id)": "", "a b": "",
	} {
		if got, _ := (settings.Settings{ChatModel: in}).ChatModelFor(""); got != want {
			t.Errorf("chat-model %q: %q, want %q", in, got, want)
		}
	}
}

// The board's own chat model wins over the machine's, and removing it lets the
// machine's apply again; a board file holding no model name counts as none.
func TestChatModelForPrefersTheBoard(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	s := settings.Settings{ChatModel: "haiku"}
	if got, src := s.ChatModelFor(root); got != "haiku" || !strings.Contains(src, "settings.json") {
		t.Errorf("no board file: %q (%s), want haiku from settings.json", got, src)
	}
	if err := settings.SetBoardChatModel(root, "sonnet"); err != nil {
		t.Fatal(err)
	}
	if got, src := s.ChatModelFor(root); got != "sonnet" || !strings.Contains(src, ".jaira/chat-model") {
		t.Errorf("board file: %q (%s), want sonnet from .jaira/chat-model", got, src)
	}
	if got, _ := (settings.Settings{}).ChatModelFor(root); got != "sonnet" {
		t.Errorf("board file, no machine setting: %q, want sonnet", got)
	}
	if err := os.WriteFile(settings.BoardChatModelPath(root), []byte("# comment\n\n  opus  \n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := settings.BoardChatModel(root); got != "opus" {
		t.Errorf("hand-written file: %q, want opus", got)
	}
	if err := os.WriteFile(settings.BoardChatModelPath(root), []byte("$(id)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.ChatModelFor(root); got != "haiku" {
		t.Errorf("a board file with no model name: %q, want the machine's haiku", got)
	}
	if err := settings.SetBoardChatModel(root, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(settings.BoardChatModelPath(root)); !os.IsNotExist(err) {
		t.Errorf("setting the board's model to empty must remove the file: %v", err)
	}
	if got, src := (settings.Settings{}).ChatModelFor(root); got != "" || src != "nothing configured" {
		t.Errorf("nothing set: %q (%s), want the account default", got, src)
	}
}

// Who touches the version and the changelog is the board's: .jaira/release.
// Without it, or with anything but teamlead in it, a worker does what it did
// before there was a choice.
func TestReleaseDefaultsToTheWorker(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, src := settings.ReleaseFor(root); got != settings.ReleaseWorker || src != "the default" {
		t.Errorf("no file: %q (%s), want worker, the default", got, src)
	}
	if got, _ := settings.ReleaseFor(""); got != settings.ReleaseWorker {
		t.Errorf("outside a board: %q, want worker", got)
	}
	for in, want := range map[string]string{
		"teamlead\n":                   settings.ReleaseTeamlead,
		"# who bumps\n\n  teamlead \n": settings.ReleaseTeamlead,
		"worker\n":                     settings.ReleaseWorker,
		"team-lead\n":                  settings.ReleaseWorker,
		"worker\nteamlead\n":           settings.ReleaseWorker,
	} {
		if err := os.WriteFile(settings.BoardReleasePath(root), []byte(in), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, _ := settings.ReleaseFor(root); got != want {
			t.Errorf(".jaira/release %q: %q, want %q", in, got, want)
		}
	}
	if err := os.WriteFile(settings.BoardReleasePath(root), []byte("worker\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, src := settings.ReleaseFor(root); src != "the default" {
		t.Errorf("a file naming worker: source %q, want the default", src)
	}
}

// Who opens a pull request is the board's: .jaira/pr. Without it, or with
// anything but agent in it, an agent pushes and hands the create line back —
// a typo must never be what lets an agent open one (JG3REW).
func TestPRDefaultsToThePerson(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, src := settings.PRFor(root); got != settings.PRPerson || src != "the default" {
		t.Errorf("no file: %q (%s), want person, the default", got, src)
	}
	if got, _ := settings.PRFor(""); got != settings.PRPerson {
		t.Errorf("outside a board: %q, want person", got)
	}
	for in, want := range map[string]string{
		"":                            settings.PRPerson,
		"agent\n":                     settings.PRAgent,
		"agent\r\n":                   settings.PRAgent,
		"# agents open\n\n  agent \n": settings.PRAgent,
		"person\n":                    settings.PRPerson,
		"Agent\n":                     settings.PRPerson,
		"agents\n":                    settings.PRPerson,
		"person\nagent\n":             settings.PRPerson,
		"agent; rm -rf /\n":           settings.PRPerson,
		"none\n":                      settings.PRNone,
		"none\r\n":                    settings.PRNone,
		"# no PRs\n\n\t none  \n":     settings.PRNone,
		"None\n":                      settings.PRPerson,
		"nnone\n":                     settings.PRPerson,
		"none agent\n":                settings.PRPerson,
		"person\nnone\n":              settings.PRPerson,
	} {
		if err := os.WriteFile(settings.BoardPRPath(root), []byte(in), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, _ := settings.PRFor(root); got != want {
			t.Errorf(".jaira/pr %q: %q, want %q", in, got, want)
		}
		// The gate reads the same content out of the base commit.
		if got := settings.PRIn(in); got != want {
			t.Errorf("PRIn(%q): %q, want %q", in, got, want)
		}
	}
	if err := os.WriteFile(settings.BoardPRPath(root), []byte("agent\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, src := settings.PRFor(root); src != "from .jaira/pr, shared with the board" {
		t.Errorf("a file naming agent: source %q", src)
	}
}

// pr-when opens a pull request before acceptance only when the board says
// exactly signoff; anything else — no file, a typo, a second line — keeps the
// order this repository runs: done, then the pull request (JG3REW).
func TestPRWhenDefaultsToDone(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, src := settings.PRWhenFor(root); got != settings.PRWhenDone || src != "the default" {
		t.Errorf("no file: %q (%s), want done, the default", got, src)
	}
	if got, _ := settings.PRWhenFor(""); got != settings.PRWhenDone {
		t.Errorf("outside a board: %q, want done", got)
	}
	for in, want := range map[string]string{
		"":                                  settings.PRWhenDone,
		"signoff\n":                         settings.PRWhenSignoff,
		"signoff\r\n":                       settings.PRWhenSignoff,
		"# review on the PR\n\n signoff \n": settings.PRWhenSignoff,
		"done\n":                            settings.PRWhenDone,
		"Signoff\n":                         settings.PRWhenDone,
		"sign-off\n":                        settings.PRWhenDone,
		"done\nsignoff\n":                   settings.PRWhenDone,
		"signoff; rm -rf /\n":               settings.PRWhenDone,
		"\xef\xbb\xbfsignoff\r\n":           settings.PRWhenSignoff,
	} {
		if err := os.WriteFile(settings.BoardPRWhenPath(root), []byte(in), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, _ := settings.PRWhenFor(root); got != want {
			t.Errorf(".jaira/pr-when %q: %q, want %q", in, got, want)
		}
		if got := settings.PRWhenIn(in); got != want {
			t.Errorf("PRWhenIn(%q): %q, want %q", in, got, want)
		}
	}
}

// The reviewer goes onto a gh or glab command line, so only a login survives.
func TestPRReviewerIsALoginOrNothing(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := settings.PRReviewerFor(root); got != "" {
		t.Errorf("no file: %q, want empty", got)
	}
	if got := settings.PRReviewerFor(""); got != "" {
		t.Errorf("outside a board: %q, want empty", got)
	}
	for in, want := range map[string]string{
		"":                       "",
		"copilot\n":              "copilot",
		"copilot\r\n":            "copilot",
		"# who reviews\ncopilot": "copilot",
		"monalisa\n":             "monalisa",
		"myorg/team-name\n":      "myorg/team-name",
		"@copilot\n":             "@copilot",
		"copilot $(id)\n":        "",
		"copilot;rm\n":           "",
		"a b\n":                  "",
		"\"copilot\"\n":          "",
		"кто-то\n":               "",
	} {
		if err := os.WriteFile(settings.BoardPRReviewerPath(root), []byte(in), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := settings.PRReviewerFor(root); got != want {
			t.Errorf(".jaira/pr-reviewer %q: %q, want %q", in, got, want)
		}
	}
}

// A .jaira/pr that is there but reads as person says so in its source, so a
// typo or a stray word is visible in 'jaira roles list' instead of looking
// like no file at all.
func TestPRSourceSaysWhenTheFileDidNotTake(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"nnone\n":              `the default — .jaira/pr says "nnone", which is neither agent nor none`,
		"# only a comment\n":   "the default — .jaira/pr is there but says nothing",
		"person\n":             "from .jaira/pr, shared with the board",
		"\xef\xbb\xbfnone\r\n": "from .jaira/pr, shared with the board",
	} {
		if err := os.WriteFile(settings.BoardPRPath(root), []byte(in), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, src := settings.PRFor(root); src != want {
			t.Errorf(".jaira/pr %q: source %q, want %q", in, src, want)
		}
	}
}

// TestUpdateNeverWipesTheFile: a screen's write goes through Update. Over a
// file that does not parse it writes nothing and says where the file is; keys
// this build does not know stay; a field emptied by the change leaves the file;
// a "language" that is no string reads as none and costs nothing beside it.
func TestUpdateNeverWipesTheFile(t *testing.T) {
	cases := []struct {
		name, file string
		wantErr    bool
		want       map[string]any
	}{
		{"trailing comma", `{"remote":"upstream","hook":"/bin/notify",}`, true, nil},
		{"not json", "remote = upstream", true, nil},
		{"a non-string language", `{"remote":"upstream","hook":"/bin/notify","language":5}`, false,
			map[string]any{"remote": "upstream", "hook": "/bin/notify", "language": "Deutsch"}},
		{"an unknown key", `{"remote":"upstream","future-key":{"a":[1,2]}}`, false,
			map[string]any{"remote": "upstream", "future-key": map[string]any{"a": []any{1.0, 2.0}}, "language": "Deutsch"}},
		{"empty file", "", false, map[string]any{"language": "Deutsch"}},
		{"no file", "-", false, map[string]any{"language": "Deutsch"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("JAIRA_HOME", home)
			path := filepath.Join(home, "settings.json")
			if c.file != "-" {
				if err := os.WriteFile(path, []byte(c.file), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, err := settings.Update(func(s *settings.Settings) { s.Language = "Deutsch" })
			b, _ := os.ReadFile(path)
			if c.wantErr {
				if err == nil || !strings.Contains(err.Error(), path) {
					t.Fatalf("want an error naming %s, got %v", path, err)
				}
				if string(b) != c.file {
					t.Fatalf("the file was written over: %q", b)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("file %v, want %v", got, c.want)
			}
		})
	}

	// A field the change empties leaves the file; the rest stays.
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(`{"language":"Русский","dispatch":"worker","x":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := settings.Update(func(s *settings.Settings) { s.Language = "" }); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(home, "settings.json"))
	var got map[string]any
	_ = json.Unmarshal(b, &got)
	if want := map[string]any{"dispatch": "worker", "x": 1.0}; !reflect.DeepEqual(got, want) {
		t.Fatalf("after emptying the language: %v, want %v", got, want)
	}
	// And Load reads a non-string language as none without losing the rest.
	if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(`{"remote":"upstream","language":["x"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := settings.Load(); s.Remote != "upstream" || s.Language != "" {
		t.Fatalf("Load: %+v, want remote upstream and no language", s)
	}
}

// TestUpdateTwoWritersAtOnce: two settings screens writing at the same
// moment take turns. Every write lands, and nothing beside them is lost.
//
// The two meet anew for every round. Left to loop on their own, the one that
// just wrote takes the lock again while the other sleeps between two looks at
// it; where a write takes 200 ms, as on a busy disk, that one ran into the
// lock's 5 s limit although the lock was freed every time. Now nobody waits
// for more than one write, and a lock that is not freed still fails.
func TestUpdateTwoWritersAtOnce(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	path := filepath.Join(home, "settings.json")
	if err := os.WriteFile(path, []byte(`{"remote":"upstream","hook":"/h","zz-unknown":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for n := range 20 {
		language, python := fmt.Sprint("L", n), fmt.Sprint("py", n)
		var wg sync.WaitGroup
		for _, change := range []func(*settings.Settings){
			func(s *settings.Settings) { s.Language = settings.Language(language) },
			func(s *settings.Settings) { s.Python = python },
		} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := settings.Update(change); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		b, _ := os.ReadFile(path)
		var got map[string]any
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("round %d: settings.json does not parse after two writers: %v\n%s", n, err, b)
		}
		want := map[string]any{"remote": "upstream", "hook": "/h", "zz-unknown": 1.0, "language": language, "python": python}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round %d, after two writers: %v, want %v", n, got, want)
		}
	}
}

// TestUpdateDropsAKnownKeyInAnyCase: encoding/json reads "Language" as the
// language, so emptying the language takes that key out too.
func TestUpdateDropsAKnownKeyInAnyCase(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	path := filepath.Join(home, "settings.json")
	if err := os.WriteFile(path, []byte(`{"Language":"Deutsch","REMOTE":"upstream"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := settings.Update(func(s *settings.Settings) { s.Language = "" }); err != nil {
		t.Fatal(err)
	}
	if s := settings.Load(); s.Language != "" || s.Remote != "upstream" {
		t.Fatalf("after emptying: %+v, want no language and remote upstream", s)
	}
}

// The server entry allows a machine for the projects it names and nothing
// else; one that is not whole allows nothing and says why. Whatever it holds,
// the settings beside it are read, and a settings screen leaves it as it was.
func TestServerForAllowsOnlyWhatTheEntryNames(t *testing.T) {
	for name, c := range map[string]struct{ entry, main, clone, why string }{
		"allowed":            {`{"machine":"build","max-workers":2,"projects":{"my.shop":"~/a b/shop"}}`, "/src/my.shop", "~/a b/shop", ""},
		"no entry":           {`null`, "/src/shop", "", `no "server" entry`},
		"other project":      {`{"machine":"build","max-workers":2,"projects":{"a":"~/a"}}`, "/src/shop", "", `project "shop" is not under`},
		"no project":         {`{"machine":"build","max-workers":2,"projects":{"":"~/a",".":"~/a"}}`, "", "", "not in a board"},
		"no limit":           {`{"machine":"build","projects":{"shop":"~/a"}}`, "/src/shop", "", "allows no workers"},
		"no machine":         {`{"max-workers":2,"projects":{"shop":"~/a"}}`, "/src/shop", "", "names no machine"},
		"machine is a flag":  {`{"machine":"--on","max-workers":2,"projects":{"shop":"~/a"}}`, "/src/shop", "", "names no machine"},
		"machine with space": {`{"machine":"a b","max-workers":2,"projects":{"shop":"~/a"}}`, "/src/shop", "", "names no machine"},
		"relative clone":     {`{"machine":"build","max-workers":2,"projects":{"shop":"a"}}`, "/src/shop", "", "absolute path"},
		"wrong type":         {`"build"`, "/src/shop", "", "does not parse"},
		"limit is a word":    {`{"machine":"build","max-workers":"two","projects":{"shop":"~/a"}}`, "/src/shop", "", "does not parse"},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("JAIRA_HOME", home)
			path := filepath.Join(home, "settings.json")
			if err := os.WriteFile(path, []byte(`{"remote":"upstream","server":`+c.entry+`}`), 0o644); err != nil {
				t.Fatal(err)
			}
			s := settings.Load()
			if s.Remote != "upstream" {
				t.Fatalf("the entry cost the remote: %q", s.Remote)
			}
			machine, clone, max, why := s.ServerFor(c.main)
			if clone != c.clone || c.why == "" && (machine != "build" || max != 2 || why != "") ||
				c.why != "" && (machine != "" || max != 0 || !strings.Contains(why, c.why)) {
				t.Errorf("got %q %q %d %q", machine, clone, max, why)
			}
			if _, err := settings.Update(func(s *settings.Settings) { s.Dispatch = settings.DispatchWorker }); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var now map[string]json.RawMessage
			var got, want any
			if err := json.Unmarshal(b, &now); err != nil {
				t.Fatal(err)
			}
			_ = json.Unmarshal(now["server"], &got)
			_ = json.Unmarshal([]byte(c.entry), &want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("after Update the entry is %s, was %s", now["server"], c.entry)
			}
		})
	}
}

// utf16 is ASCII text in the encoding '>' has in Windows PowerShell 5.1.
func utf16(s string) string {
	return strings.Join(strings.Split(s, ""), "\x00") + "\x00"
}

func TestWorkerLimit(t *testing.T) {
	for file, want := range map[string]struct {
		max  int
		says string
	}{
		"":                               {0, ""},
		`{}`:                             {0, ""},
		`{"max-workers":null}`:           {0, ""},
		`{"max-workers":3}`:              {3, ""},
		`{"Max-Workers":3}`:              {3, ""},
		`{"max-workers":3,"dispatch":5}`: {3, ""},
		`{"server":{"max-workers":2}}`:   {0, ""},
		`{"max-workers":"3"}`:            {0, "whole number"},
		`{"max-workers":0}`:              {0, "whole number"},
		`{"Max-Workers":3,}`:             {0, "does not parse"},
		`{"dispatch":"worker",}`:         {0, ""},
		// Broken, and only another machine's limit in it.
		`{"server":{"max-workers":2},}`:                    {0, ""},
		`{"server":{"max-workers":2,}}`:                    {0, ""},
		`{"dispatch" "worker","server":{"Max-Workers":2}}`: {0, ""},
		// Broken in the name itself.
		`{'max-workers': 1}`:                    {0, "does not parse"},
		`{max-workers: 1}`:                      {0, "does not parse"},
		`{“max-workers”: 1}`:                    {0, "does not parse"},
		`{"max-workers: 1}`:                     {0, "does not parse"},
		"\xff\xfe" + utf16(`{"max-workers":1}`): {0, "does not parse"},
		// Broken, and both, or nobody can tell which.
		`{"server":{"max-workers":2,},"max-workers":3}`:    {0, "does not parse"},
		`{"server":{"projects":{"a":"b"},"max-workers":3}`: {0, "does not parse"},
		`{"dispatch":"worker, "max-workers":3}`:            {0, "does not parse"},
		"{\"dispatch\":\"worker,\n\"max-workers\":3}":      {0, "does not parse"},
		`{"a":"x, "max-workers":3, "b":y"}`:                {0, "does not parse"},
	} {
		home := t.TempDir()
		t.Setenv("JAIRA_HOME", home)
		if file != "" {
			if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(file), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		max, why := settings.WorkerLimit()
		if max != want.max || (why == "") != (want.says == "") || !strings.Contains(why, want.says) {
			t.Errorf("%s: %d, %q; want %d, %q", file, max, why, want.max, want.says)
		}
	}
}

// Which tests the lanes run is the board's: .jaira/tests. Anything but one of
// the two words runs everything, as before there was a choice, and is named.
func TestTestsForReadsTheBoardAndNamesAWrongValue(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, r := range []string{"", root} {
		if got, src, invalid := settings.TestsFor(r); got != settings.TestsAll || src != "the default" || invalid {
			t.Errorf("no file, root %q: %q (%s) invalid=%v, want all, the default", r, got, src, invalid)
		}
	}
	for _, c := range []struct {
		in, want, source string
		invalid          bool
	}{
		{"all\n", settings.TestsAll, "from .jaira/tests", false},
		{"affected", settings.TestsAffected, "from .jaira/tests", false},
		{"\uFEFF# how\r\n\r\n  affected \r\n", settings.TestsAffected, "from .jaira/tests", false},
		{"affected tests\n", settings.TestsAll, `says "affected tests"`, true},
		{"Affected\n", settings.TestsAll, `says "Affected"`, true},
		{"# only a comment\n", settings.TestsAll, "says nothing", true},
		{"", settings.TestsAll, "says nothing", true},
		{"ci soon\n", settings.TestsAll, `says "ci soon"`, true},
		{"ci -5m\n", settings.TestsAll, `says "ci -5m"`, true},
		{"ci\n", settings.TestsAffected, "cannot be asked", true},
	} {
		if err := os.WriteFile(settings.BoardTestsPath(root), []byte(c.in), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, src, invalid := settings.TestsFor(root); got != c.want || !strings.Contains(src, c.source) || invalid != c.invalid {
			t.Errorf(".jaira/tests %q: %q (%s) invalid=%v, want %q (%s) %v", c.in, got, src, invalid, c.want, c.source, c.invalid)
		}
	}
	if err := settings.SetBoardTests(root, settings.TestsAffected, ""); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := settings.TestsFor(root); got != settings.TestsAffected {
		t.Errorf("after SetBoardTests affected: %q", got)
	}
	if err := settings.SetBoardTests(root, settings.TestsAll, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(settings.BoardTestsPath(root)); !os.IsNotExist(err) {
		t.Errorf("all must remove the file: %v", err)
	}
	// There, but not readable as a file: said, never taken for "no file".
	if err := os.Mkdir(settings.BoardTestsPath(root), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, src, invalid := settings.TestsFor(root); got != settings.TestsAll || !invalid || !strings.Contains(src, "cannot be read") {
		t.Errorf("unreadable: %q (%s) invalid=%v", got, src, invalid)
	}
}

// Under affected somebody has to run what the lanes leave out: the rule says
// who, when and over what, and what stays open until then.
func TestTestsRuleSaysWhoRunsTheWholeSuite(t *testing.T) {
	rule := settings.TestsRule(settings.TestsAffected, nil, "")
	for _, want := range []string{"never the whole suite", "once, over the last state of the branch", "top branch",
		"before a person accepts the last ticket", "before the pull request", "jaira-role-pr", "CI run", "nobody reports the work as finished", "stays open"} {
		if !strings.Contains(rule, want) {
			t.Errorf("the affected rule does not say %q: %s", want, rule)
		}
	}
	if all := settings.TestsRule(settings.TestsAll, nil, ""); !strings.Contains(all, "whole suite in the first round") {
		t.Errorf("the all rule: %s", all)
	}
}

// ci applies only where a CI tests pull requests; elsewhere affected does, and
// the source says why, because nobody would run the whole suite otherwise.
func TestTestsCINeedsACIForPullRequests(t *testing.T) {
	const always = "on:\n  pull_request:\n    paths-ignore: [docs/**]\n  push:\n"
	for _, c := range []struct {
		name, file, body, pr string
		want                 bool
		origin               string
	}{
		{"map", ".github/workflows/ci.yaml", always, "", true, ""},
		{"string", ".github/workflows/my ci.yml", "on: pull_request\n", "", true, ""},
		{"list", ".github/workflows/ci.yml", "on: [push, pull_request]\n", "", true, ""},
		{"types with synchronize", ".github/workflows/ci.yml", "on:\n  pull_request:\n    types: [opened, synchronize]\n", "", true, ""},
		{"gitlab", ".gitlab-ci.yml", "test:\n  script: make test\n", "", true, ""},
		{"only on closed", ".github/workflows/tag.yml", "on:\n  pull_request:\n    types: [closed]\n", "", false, ""},
		{"only on push", ".github/workflows/ci.yml", "on: push\njobs: {pull_request: {}}\n", "", false, ""},
		{"target alone runs the base", ".github/workflows/label.yml", "on: pull_request_target\n", "", false, ""},
		{"only some paths", ".github/workflows/ci.yml", "on:\n  pull_request:\n    paths: [docs/**]\n", "", false, ""},
		{"not a workflow", ".github/workflows/README.md", "on: pull_request\n", "", false, ""},
		{"broken", ".github/workflows/ci.yml", "on: [pull_request\n", "", false, ""},
		{"no pull requests on this board", ".github/workflows/ci.yml", always, "none\n", false, ""},
		{"a forge jaira cannot ask", ".github/workflows/ci.yml", always, "", false, "https://bot:SECRET@bitbucket.org/o/r.git"},
	} {
		t.Run(c.name, func(t *testing.T) {
			// The board in a subfolder: the CI is the repository's.
			top := t.TempDir()
			root := filepath.Join(top, "app")
			write := func(path, body string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			origin := "https://github.com/o/r.git"
			if c.file == ".gitlab-ci.yml" {
				origin = "https://gitlab.com/o/r.git"
			}
			if c.origin != "" {
				origin = c.origin
			}
			for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", origin}} {
				if out, err := exec.Command("git", append([]string{"-C", top}, args...)...).CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
			}
			write(filepath.Join(top, filepath.FromSlash(c.file)), c.body)
			write(settings.BoardTestsPath(root), "ci 10m\n")
			if c.pr != "" {
				write(settings.BoardPRPath(root), c.pr)
			}
			mode, source, invalid := settings.TestsFor(root)
			if c.want && (mode != settings.TestsCI || invalid || !strings.Contains(source, "10m")) {
				t.Errorf("%q (%s) invalid=%v, want ci with 10m", mode, source, invalid)
			}
			if !c.want && (mode != settings.TestsAffected || !invalid || !strings.Contains(source, "says ci, but")) {
				t.Errorf("%q (%s) invalid=%v, want affected and why", mode, source, invalid)
			}
			if strings.Contains(source, "SECRET") {
				t.Errorf("the source repeats origin's credentials: %s", source)
			}
			if set, limit := settings.BoardTests(root); set != settings.TestsCI || limit != "10m" {
				t.Errorf("BoardTests = %q %q", set, limit)
			}
		})
	}
}

// Which forge the pull requests are on and which branch they go to decide
// whether a CI file tests them.
func TestPullRequestCIAsksForTheForgeAndTheBranch(t *testing.T) {
	gh := func(filter string) map[string]string {
		return map[string]string{".github/workflows/ci.yml": "on:\n  pull_request:\n    " + filter + "\n"}
	}
	gl := map[string]string{".gitlab-ci.yml": "test: {script: make}\n"}
	for _, c := range []struct {
		forge, branch string
		files         map[string]string
		want          bool
	}{
		{"gitlab", "main", gl, true},
		{"github", "main", gl, false},
		{"gitlab", "main", gh("branches: [main]"), false},
		{"github", "main", gh("branches: [main]"), true},
		{"github", "main", gh("branches: main"), true},
		{"github", "main", gh("branches: [release]"), false},
		{"github", "release/v1/x", gh("branches: ['release/**']"), true},
		{"github", "release/v1/x", gh("branches: ['release/*']"), false},
		{"github", "main", gh("branches: ['**', '!main']"), false},
		{"github", "main", gh("branches-ignore: [main]"), false},
		{"github", "main", gh("branches-ignore: [old]"), true},
		{"github", "", gh("branches: [main]"), true},
		{"github", "main", gh("branches: ['[lm]ain']"), true},
		{"github", "main", gh("branches: ['mai+n']"), true},
		{"github", "main", gh("branches: ['maix?n']"), true},
		{"github", "main", gh("branches-ignore: ['[lm]ain']"), false},
		{"github", "main", gh("branches-ignore: ['[ain']"), false},
		{"github", "v1.0", gh("branches: ['v1x0']"), false},
	} {
		got := settings.PullRequestCI(c.forge, c.branch, func(dir string) []string {
			var names []string
			for f := range c.files {
				if name, ok := strings.CutPrefix(f, dir+"/"); ok { //wintrap:ok a repository path, slashes on every platform
					names = append(names, name)
				}
			}
			return names
		}, func(f string) string { return c.files[f] })
		if got != c.want {
			t.Errorf("%s, to %q, %v: %v, want %v", c.forge, c.branch, c.files, got, c.want)
		}
	}
}

// Under ci nobody runs the whole suite here: the rule says so, names the time
// a package may take, and how an item that asks for the suite is closed.
func TestTestsRuleLeavesTheWholeSuiteToTheCI(t *testing.T) {
	rule := settings.TestsRule(settings.TestsCI, []string{"make scan"}, "10m")
	for _, want := range []string{"never the whole suite", "`make scan`", "time limit of 10m", "only in the CI of the pull request",
		"nobody waits for it before signoff", "\"whole suite: runs in CI\"", "green for the last commit"} {
		if !strings.Contains(rule, want) {
			t.Errorf("the ci rule does not say %q: %s", want, rule)
		}
	}
}

// The quick checks over the whole repository a board names run in every
// ticket under affected: .jaira/tests-always, one command per line.
func TestTestsAlwaysAreInTheAffectedRule(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := settings.SetBoardTests(root, settings.TestsAffected, ""); err != nil {
		t.Fatal(err)
	}
	if cmds, err := settings.TestsAlways(root); err != nil || len(cmds) != 0 {
		t.Errorf("no file: %q, %v, want none", cmds, err)
	}
	path := settings.BoardTestsAlwaysPath(root)
	if err := os.WriteFile(path, []byte("\uFEFF# quick\r\n\r\n go vet ./... \r\nmake scan # all\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmds, err := settings.TestsAlways(root)
	if err != nil || len(cmds) != 2 || cmds[0] != "go vet ./..." || cmds[1] != "make scan # all" {
		t.Fatalf("commands: %q, %v", cmds, err)
	}
	if rule := settings.TestsRule(settings.TestsAffected, cmds, ""); !strings.Contains(rule, "every round, whatever the ticket changes: `go vet ./...`; `make scan # all`.") {
		t.Errorf("the rule does not name them: %s", rule)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, src, invalid := settings.TestsFor(root); got != settings.TestsAffected || !invalid || !strings.Contains(src, "tests-always cannot be read") {
		t.Errorf("unreadable: %q (%s) invalid=%v", got, src, invalid)
	}
}

func TestIDETemplateIsTheDefaultWhenUnset(t *testing.T) {
	if got := (settings.Settings{}).IDETemplate(); got != settings.DefaultIDE {
		t.Errorf("unset IDE = %q, want %q", got, settings.DefaultIDE)
	}
	if got := (settings.Settings{IDE: "   "}).IDETemplate(); got != settings.DefaultIDE {
		t.Errorf("blank IDE = %q, want %q", got, settings.DefaultIDE)
	}
	if got := (settings.Settings{IDE: " idea --line {line} {file} "}).IDETemplate(); got != "idea --line {line} {file}" {
		t.Errorf("configured IDE = %q", got)
	}
}

func TestEditorAndIDESaveUnderTheirKeys(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	if _, err := settings.Update(func(cur *settings.Settings) { cur.Editor, cur.IDE = "nvim", "idea {file}" }); err != nil {
		t.Fatal(err)
	}
	got := settings.Load()
	if got.Editor != "nvim" || got.IDE != "idea {file}" {
		t.Errorf("Load() = editor %q, ide %q", got.Editor, got.IDE)
	}
}

// How long notifications stay. An entry that is over does not come back, so while
// the file cannot be read nothing is over: it may say never.
func TestNotificationLimits(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	day := 24 * time.Hour
	standard, never := inbox.Limits{Seen: 3 * day, Arrived: 30 * day}, inbox.Limits{}
	if got := settings.NotificationLimits(); got != standard {
		t.Errorf("no file: %+v, want %+v", got, standard)
	}
	for body, want := range map[string]inbox.Limits{
		`{}`: standard,
		`{"notifications-seen-days": 1, "notifications-days": 7}`:  {Seen: day, Arrived: 7 * day},
		`{"notifications-seen-days": 0}`:                           {Arrived: 30 * day},
		`{"notifications-seen-days": -1, "notifications-days": 0}`: never,
		`{"notifications-days": 999999999}`:                        {Seen: 3 * day},
		"":                                                         never, " \n": never, `{"notifications-days": 0,}`: never, `{"fold-empty-lanes": "on"}`: never, `{"notifications-days": "7"}`: never,
	} {
		if err := os.WriteFile(settings.Path(), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := settings.NotificationLimits(); got != want {
			t.Errorf("%q: %+v, want %+v", body, got, want)
		}
	}
	if err := os.Remove(settings.Path()); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "away"), settings.Path()); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if got := settings.NotificationLimits(); got != never {
		t.Errorf("a link to a file that is away: %+v, want nothing over", got)
	}
}
