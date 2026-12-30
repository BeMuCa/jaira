// Package settings holds the few choices that belong to a person rather than
// to a board.
//
// It exists because two of them arrived with the ticket refs: which remote the
// refs go to, and whether an assignment pops up a desktop notification. Neither
// belongs in the repository — one teammate wanting to be notified says nothing
// about another, and a remote name is a property of a clone, not of the project.
//
// That last point is why the remote here is only a default. This file is read
// by every board opened on the machine, so "remote": "upstream" — right for the
// one checkout that has a fork as its origin — reached every other board too
// and took down every ref command on repositories that have no upstream at all.
// The name of a remote is a property of one clone, so that is where the answer
// for one board lives: git config jaira.remote <name>, in the clone's own
// config. Not a file in .jaira/, which would be committed and therefore wrong
// for the next person, whose clone may know the same repository by another
// name; and not a path-keyed section here, which git worktrees would split into
// several entries for one clone.
//
// RemoteFor is the only way to ask: it resolves the two against each other.
// See its comment for the order and for why a per-board name never falls back.
// RemoteSourceFor is the same ladder when the caller also has to say which step
// answered.
//
// The file is ~/.jaira/settings.json, beside projects.json, and every field has
// a working default: a missing file, an unreadable one and an empty one all mean
// "the defaults", because settings a user never opened must never be the reason
// a board does not start.
package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/board"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/snapshot"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Settings is the whole file.
type Settings struct {
	// Remote is where ticket refs are pushed and fetched. Empty means origin.
	Remote string `json:"remote,omitempty"`

	// Notify turns the desktop notification for an assignment off. It is
	// phrased as the negative so that the zero value — a file that does not
	// mention it, or no file at all — leaves notifications on: the feature was
	// asked for, and a default that silently withholds it would answer the
	// request with nothing.
	NotifyOff bool `json:"notify-off,omitempty"`

	// Hook is a script called when a ticket moves or is claimed, for immediate
	// delivery through whatever the user already uses (a Slack webhook,
	// ntfy.sh, Telegram). jaira only calls it and brings no dependency of its
	// own; an empty value calls nothing.
	Hook string `json:"hook,omitempty"`

	// LandingBranches are the branches whose contents mean a ticket has
	// arrived: filed away in one of them, it is finished for everybody and its
	// ref has done its job.
	//
	// A list with globs rather than one "main branch", because there is no
	// answer to what the important branch is called — main, master, develop, a
	// release line — and a list turns a guess into a setting. Empty falls back
	// to the remote's own HEAD, and if that cannot be resolved either, nothing
	// is ever removed.
	LandingBranches []string `json:"landing-branches,omitempty"`

	// SnapshotBranch holds the board as files, as a backup for whoever clones
	// for the first time and has no refs yet. Empty means jaira/board.
	SnapshotBranch string `json:"snapshot-branch,omitempty"`

	// SnapshotEvery is how old the backup may get, as a duration ("72h").
	// Empty means three days: every participant's clone holds the refs, so the
	// board survives any one machine, and this is for the slow cases only.
	SnapshotEvery string `json:"snapshot-every,omitempty"`

	// FetchEvery is how often the ticket refs are brought up to date in the
	// background, as a duration ("10m"). Empty means ten minutes.
	//
	// One setting for the CLI and the board alike. They used to disagree — the
	// board had its own hard-wired minute — and somebody who changed this would
	// have found the board carrying on at its own pace.
	FetchEvery string `json:"fetch-every,omitempty"`

	// Every is how often jaira repeats the other things it does by itself, as durations
	// by the names in Recurrings. Read it through Interval, write it through SetInterval.
	Every Intervals `json:"every,omitempty"`

	// LandingGrace is how long a finished ticket may go without arriving in a
	// landing branch before jaira mentions it, as a duration ("72h"). Empty
	// means three days.
	LandingGrace string `json:"landing-grace,omitempty"`

	// LogbookDays is how many days back the board shows what went into the
	// logbook, under the terminal lane, and how far 'jaira logbook' lists
	// without --since. A pointer because 0 is a real answer — "show none" —
	// and has to be told apart from a file that never mentions it, which
	// means DefaultLogbookDays. Read it through LogbookWindow.
	LogbookDays *int `json:"logbook-days,omitempty"`

	// NotificationsSeenDays is how many days a notification stays after it was looked
	// at, and NotificationsDays how many after it arrived, whichever is over first.
	// Pointers because 0 is a real answer, "for ever". Read them through
	// NotificationDays.
	NotificationsSeenDays *int `json:"notifications-seen-days,omitempty"`
	NotificationsDays     *int `json:"notifications-days,omitempty"`

	// Dispatch picks how a ticket is carried through its lanes when an agent
	// is handed the whole of it: "worker", one agent through every lane with
	// only a lane marked context: fresh handed to a new one, through
	// jaira-worker, or "lanes", one new agent per lane through
	// jaira-dispatcher. Empty or anything else means "worker"; only an
	// explicit "lanes" keeps the dispatcher. Read it through DispatchMode.
	Dispatch string `json:"dispatch,omitempty"`

	// ChatModel is the model the cockpit's chats start on — the explain and
	// discuss tabs, which write a few lines for a person and need no more than
	// a cheaper model. It is handed to 'claude --model' as it stands, so an
	// alias (sonnet) and a full id both work. Empty means no --model at all:
	// the account's own default, as before there was a setting. No lane
	// reads it; their model comes from the lane's tier.
	//
	// This is only the machine's fallback: a board that names its own in
	// .jaira/chat-model wins, because what a chat about the board's tickets
	// costs is the team's choice. Read it through ChatModelFor.
	ChatModel string `json:"chat-model,omitempty"`

	// Language is the language the cockpit shows a ticket's review notes in,
	// in the Verdict and Give back panes: a cheap model rewrites them short
	// and plain in it, for this person only. The ticket keeps its own words.
	// A language name as a person writes it (Русский, Deutsch, English); it
	// goes to the model as it stands. Empty means the notes as the ticket has
	// them, and no model is asked. It lives here and never on the board,
	// because two people on one board read different languages. A value that
	// is no string is read as none rather than failing the whole file: a
	// typo here must not cost the remote and the hook beside it.
	Language Language `json:"language,omitempty"`

	// Python is the command a role runs its Python scripts with — the
	// acceptance page, the logbook summary. A command, not a path, so
	// "uv run python" works as well as "py -3": on Windows python3 is often
	// missing or the Store's stub, which prints "Python" and exits 49
	// (issue #79). Empty means python3. JAIRA_PYTHON in the environment wins
	// over it. Read it through PythonCommand.
	Python string `json:"python,omitempty"`

	// Server allows a teamlead to start workers on another machine: which
	// one, for which projects, and how many at once. It lives here and not on
	// the board, because it is one person's machine and one person's
	// permission. Kept as it stands in the file: an entry that does not parse
	// allows nothing, costs none of the settings beside it, and is still there
	// after a settings screen wrote the file. Read it through ServerFor.
	Server json.RawMessage `json:"server,omitempty"`

	// Models says which model, and at what effort, each kind of agent starts
	// on. Only this machine's fallback, like ChatModel: a board that names its
	// own in .jaira/models wins. Kept as it stands in the file, like Server.
	// Read it through ModelFor, write it through SetMachineModel.
	Models json.RawMessage `json:"models,omitempty"`

	// Editor is the command E opens a ticket with, arguments included ("nvim",
	// "code --wait"). Split with strings.Fields, as VISUAL and EDITOR are. Empty
	// means VISUAL, then EDITOR, then git's core.editor, as before there was a
	// setting.
	Editor string `json:"editor,omitempty"`

	// IDE is the program o opens a file from the diff with, as a template:
	// {file} and {line} are filled in inside each whitespace-separated field, so
	// a path with spaces stays one argument and no shell reads it. Empty means
	// DefaultIDE. Read it through IDETemplate.
	IDE string `json:"ide,omitempty"`

	// FoldEmptyLanes draws neighbouring lanes without tickets as one strip on
	// the board, with their number on top. Off unless asked for: a strip per
	// lane is the easier one to read (8PCTY6), folding is for whoever needs the
	// width more.
	FoldEmptyLanes bool `json:"fold-empty-lanes,omitempty"`
}

// WorkerLimit returns how many tickets may have an agent open on this machine
// at once, over all repositories: "max-workers" in the settings file, 0 for no
// limit. It reads the file itself rather than through Load, whose defaults for
// a file that does not parse would be "no limit" here. why says what is wrong
// with an entry nobody can read, and whoever starts workers stops there. A file
// that does not parse and does not name the setting, or names only that of
// "server", is no limit, as ever.
func WorkerLimit() (max int, why string) {
	b, err := os.ReadFile(Path())
	if os.IsNotExist(err) || Path() == "" {
		return 0, ""
	}
	if err != nil {
		return 0, fmt.Sprintf(`"max-workers" cannot be read: %v`, err)
	}
	// Raw, and nothing beside it: another setting of the wrong type is no
	// reason to lose this one.
	var file struct {
		Max json.RawMessage `json:"max-workers"`
	}
	if err := json.Unmarshal(b, &file); err != nil {
		if !mayNameLimit(string(b)) {
			return 0, ""
		}
		return 0, fmt.Sprintf(`"max-workers" cannot be read, %s does not parse: %v`, Path(), err)
	}
	v := file.Max
	if len(v) == 0 || string(v) == "null" {
		return 0, ""
	}
	if err := json.Unmarshal(v, &max); err != nil || max < 1 {
		return 0, fmt.Sprintf(`"max-workers" in %s has to be a whole number of 1 or more, not %s`, Path(), v)
	}
	return max, ""
}

// mayNameLimit says whether a file that does not parse may set "max-workers" at
// its top level. It says no only when every mention is certain to be inside
// another entry: with a bracket or a quote missing, nobody can tell where one
// ends. The name counts without its quotes, which may be what is broken, and
// in UTF-16, as PowerShell writes a file.
func mayNameLimit(file string) bool {
	const name = "max-workers"
	file = strings.ToLower(strings.ReplaceAll(file, "\x00", ""))
	depth, nested := 0, 0
	for i := 0; i < len(file); i++ {
		switch file[i] {
		case '{', '[':
			depth++
		case '}', ']':
			depth--
		case '"':
			if depth > 1 && strings.HasPrefix(file[i+1:], name+`"`) {
				nested++
			}
			for i++; i < len(file) && file[i] != '"' && file[i] != '\n'; i++ {
				if file[i] == '\\' {
					i++
				}
			}
			if i >= len(file) || file[i] == '\n' {
				depth = -1 << 30 // a string that never ends
			}
		}
	}
	return strings.Contains(file, name) && (depth != 0 || nested < strings.Count(file, name))
}

// WorkersDir is where spawn.sh writes down who holds one of those places.
func WorkersDir() string { return beside("workers") }

// QueueDir holds the line 'jaira queue run' waits in, one for the machine.
func QueueDir() string { return beside("queue") }

func beside(name string) string {
	path := Path()
	if path == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(path), name)
}

// Server is the "server" entry, read.
type Server struct {
	// Machine is the name Herdr has for it ('hc machine ls').
	Machine string `json:"machine"`
	// MaxWorkers is how many worker tabs may be open there at once, over all
	// projects.
	MaxWorkers int `json:"max-workers"`
	// Projects maps the folder name of a project's main checkout here to the
	// path of its clone on the machine, absolute or starting with ~/.
	Projects map[string]string `json:"projects"`
}

// ServerFor returns the machine, the clone there and the limit for the project
// whose main checkout is the folder main, or why no worker of it may be
// started on a server. An entry that is not whole allows nothing: a limit
// nobody wrote down is not "no limit".
func (s Settings) ServerFor(main string) (machine, clone string, max int, why string) {
	refuse := func(format string, a ...any) (string, string, int, string) {
		return "", "", 0, fmt.Sprintf(format, a...)
	}
	if len(s.Server) == 0 || string(s.Server) == "null" {
		return refuse(`no "server" entry in %s`, Path())
	}
	var v Server
	if err := json.Unmarshal(s.Server, &v); err != nil {
		return refuse(`the "server" entry in %s does not parse: %v`, Path(), err)
	}
	if v.Machine == "" || word(v.Machine, "._-") != v.Machine || strings.HasPrefix(v.Machine, "-") {
		return refuse(`"server" in %s names no machine: "machine" is a name from 'hc machine ls'`, Path())
	}
	if v.MaxWorkers < 1 {
		return refuse(`"server" in %s allows no workers: set "max-workers" to 1 or more`, Path())
	}
	if main == "" {
		return refuse("not in a board, so in no project the \"server\" entry of %s could name", Path())
	}
	name := filepath.Base(main)
	clone = strings.TrimSpace(v.Projects[name])
	if clone == "" {
		return refuse(`project %q is not under "projects" in the "server" entry of %s`, name, Path())
	}
	// Paths on the machine, which is a Unix one: never filepath.
	if !strings.HasPrefix(clone, "/") && !strings.HasPrefix(clone, "~/") || strings.ContainsAny(clone, "\n\r") {
		return refuse(`the clone of %q in the "server" entry of %s has to be an absolute path or start with ~/, not %q`, name, Path(), clone)
	}
	return v.Machine, clone, v.MaxWorkers, ""
}

// DefaultIDE is the template o uses when settings.json names none: VS Code at
// the line.
const DefaultIDE = "code -g {file}:{line}"

// IDETemplate is the template o opens a file with: settings.json's, else
// DefaultIDE.
func (s Settings) IDETemplate() string {
	if v := strings.TrimSpace(s.IDE); v != "" {
		return v
	}
	return DefaultIDE
}

// PythonEnv overrides the python setting for one shell or one machine.
const PythonEnv = "JAIRA_PYTHON"

// PythonCommand returns the command roles run Python with, and where it came
// from in words a person can read: JAIRA_PYTHON, then settings.json, else
// python3.
func (s Settings) PythonCommand() (cmd, source string) {
	if v := strings.TrimSpace(os.Getenv(PythonEnv)); v != "" {
		return v, "from " + PythonEnv
	}
	if v := strings.TrimSpace(s.Python); v != "" {
		return v, "from settings.json on this machine"
	}
	return "python3", "the default"
}

// ChatModelChoices are the values the settings screen steps through, the
// empty account default first. Anything else is written by hand.
var ChatModelChoices = []string{"", "sonnet", "haiku", "opus"}

// Language is the language setting: a string, and anything else read as "".
type Language string

// UnmarshalJSON takes a JSON string and reads every other value as none.
func (l *Language) UnmarshalJSON(b []byte) error {
	var v string
	if json.Unmarshal(b, &v) != nil {
		v = ""
	}
	*l = Language(strings.TrimSpace(v))
	return nil
}

// Intervals are durations by the name of what is repeated. A value that is no string is
// left out rather than failing the whole file, as with Language.
type Intervals map[string]string

// UnmarshalJSON takes the entries that are strings.
func (i *Intervals) UnmarshalJSON(b []byte) error {
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(b, &raw)
	*i = Intervals{}
	for k, v := range raw {
		var s string
		if json.Unmarshal(v, &s) == nil {
			(*i)[k] = s
		}
	}
	return nil
}

// LanguageChoices are the values the settings screen steps through, none
// first. Anything else is written by hand.
var LanguageChoices = []string{"", "Deutsch", "English", "Русский"}

// chatModelFile is the board's own chat model under .jaira: one line, the
// model, shared with everybody who works the board. Its own file, like
// lanes/order and tags, because a line is the smallest thing git merges.
const chatModelFile = "chat-model"

// BoardChatModelPath is where the board at root names its chat model.
func BoardChatModelPath(root string) string {
	return filepath.Join(root, ticket.DirName, chatModelFile)
}

// chatModelHeader is written above the model, for whoever opens the file.
const chatModelHeader = `# The model jaira's cockpit starts its explain and discuss chats on, for
# everybody working this board: one line, as 'claude --model' takes it
# (sonnet, haiku, opus, or a full model id). Without this file each machine's
# "chat-model" in ~/.jaira/settings.json applies, and without that the account
# default.
`

// BoardChatModel returns the model the board at root names, or "" when it
// names none, or names something that is not a model name.
func BoardChatModel(root string) string {
	return modelName(boardLine(BoardChatModelPath(root)))
}

// boardLine returns the first line of a one-line board file that is neither
// blank nor a # comment, trimmed, or "" when there is none or no file.
func boardLine(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return firstLine(string(b))
}

// firstLine is the first line of a board file's content that is neither
// blank nor a comment, trimmed, a byte order mark in front of it dropped —
// the same reading every one-line board file gets as .jaira/pr does.
func firstLine(content string) string { return board.PRWordIn(content) }

// SetBoardChatModel writes the board's chat model; "" removes the file, so
// the machine's fallback applies again.
func SetBoardChatModel(root, model string) error {
	path := BoardChatModelPath(root)
	if model == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return ticket.WriteAtomic(path, []byte(chatModelHeader+model+"\n"))
}

// ChatModelFor returns the model the chats on the board at root start on,
// and where it came from in words a person can read: the board's file first,
// then this machine's settings.json, else "" — no --model, the account's
// own default. root may be "" outside any board.
func (s Settings) ChatModelFor(root string) (name, source string) {
	if root != "" {
		if m := BoardChatModel(root); m != "" {
			return m, "from .jaira/chat-model, shared with the board"
		}
	}
	if m := modelName(s.ChatModel); m != "" {
		return m, "from settings.json on this machine"
	}
	return "", "nothing configured"
}

// modelName returns v trimmed, or "" when it is not a model name. spawn.sh
// puts it into the command line a tab runs, so a value with anything but
// letters, digits and . _ - [ ] is treated as unset rather than carried into
// a shell. Nor does a name start with a dash, which would read as a flag.
func modelName(v string) string {
	if v = word(v, "._-[]"); strings.HasPrefix(v, "-") {
		return ""
	}
	return v
}

// word returns v trimmed when it holds nothing but ASCII letters, digits and
// the runes in extra, and "" otherwise — for a board value that ends up on a
// command line.
func word(v, extra string) string {
	v = strings.TrimSpace(v)
	for _, r := range v {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			strings.ContainsRune(extra, r)
		if !ok {
			return ""
		}
	}
	return v
}

// The two values of the board's release file.
const (
	ReleaseWorker   = "worker"
	ReleaseTeamlead = "teamlead"
)

// releaseFile is the board's answer to who touches the repository's version
// and changelog: "teamlead" when they are set once, at release, by whoever
// cuts it; "worker" when every ticket brings its own. A board file and not a
// field in settings.json, because it is a property of the repository — one
// machine's answer would reach every other repository on it, which is how
// "remote" once broke boards that had no upstream.
const releaseFile = "release"

// BoardReleasePath is where the board at root says who owns the release.
func BoardReleasePath(root string) string {
	return filepath.Join(root, ticket.DirName, releaseFile)
}

// ReleaseFor returns ReleaseTeamlead when the board at root names it, and
// ReleaseWorker otherwise, with where it came from in words a person can read.
// Worker is the default because it is what ran before there was a choice:
// every ticket may bump the version and write the changelog itself, as the
// repository's own instructions say. A typo falls back to it too, like
// DispatchMode, rather than stopping a worker from starting.
func ReleaseFor(root string) (owner, source string) {
	if root != "" && boardLine(BoardReleasePath(root)) == ReleaseTeamlead {
		return ReleaseTeamlead, "from .jaira/release, shared with the board"
	}
	return ReleaseWorker, "the default"
}

// The three values of the board's tests file.
const (
	TestsAll      = "all"
	TestsAffected = "affected"
	TestsCI       = "ci"
)

// TestsChoices are the values the settings screen steps through.
var TestsChoices = []string{TestsAll, TestsAffected, TestsCI}

// TestsLimitDefault is how long one package's tests may take on the machine of
// whoever works a ticket under TestsCI, where the file names no other time.
const TestsLimitDefault = "5m"

// testsHeader is written above the value, for whoever opens the file.
const testsHeader = `# Which tests the lanes of this board run, for everybody working it: one line.
#   all       the whole suite in the first round of the testing lane (the default)
#   affected  only the tests of what a ticket changes; the whole suite runs once,
#             before a person accepts the last ticket and before the pull
#             request. .jaira/tests-always names quick checks over the whole
#             repository that every ticket runs too, one command per line
#   ci        like affected, but the whole suite runs only in the CI of the pull
#             request, and a package that alone takes longer than 5m is left to
#             it too; "ci 10m" sets another time. Without a CI for pull requests
#             affected applies
`

// BoardTestsPath is where the board at root says which tests its lanes run:
// a board file like releaseFile, because how a project tests is the project's.
func BoardTestsPath(root string) string {
	return filepath.Join(root, ticket.DirName, "tests")
}

// TestsIn reads the content of a .jaira/tests file: the mode, and under TestsCI
// the time limit written behind it, else TestsLimitDefault. ok is false for
// anything but a known mode, and mode is then TestsAll: a typo must never be
// what leaves tests out.
func TestsIn(content string) (mode, limit string, ok bool) {
	switch f := strings.Fields(firstLine(content)); {
	case len(f) == 1 && (f[0] == TestsAll || f[0] == TestsAffected):
		return f[0], "", true
	case len(f) == 1 && f[0] == TestsCI:
		return TestsCI, TestsLimitDefault, true
	case len(f) == 2 && f[0] == TestsCI:
		if d, err := time.ParseDuration(f[1]); err == nil && d > 0 {
			return TestsCI, f[1], true
		}
	}
	return TestsAll, "", false
}

// BoardTests is what the board's file asks for, and TestsFor what applies:
// they differ under TestsCI in a repository without a CI for pull requests.
func BoardTests(root string) (mode, limit string) {
	b, _ := os.ReadFile(BoardTestsPath(root))
	mode, limit, _ = TestsIn(string(b))
	return mode, limit
}

// TestsFor returns the mode the board at root names, and TestsAll otherwise,
// with where it came from. All is the default because it is what ran before
// there was a choice. TestsCI without a CI for pull requests is TestsAffected:
// nobody would run the whole suite otherwise. invalid is set when the file is
// there but cannot be read, names no mode or asks for a CI that is not there;
// source then says so.
func TestsFor(root string) (mode, source string, invalid bool) {
	if root == "" {
		return TestsAll, "the default", false
	}
	b, err := os.ReadFile(BoardTestsPath(root))
	if os.IsNotExist(err) {
		return TestsAll, "the default", false
	}
	if err != nil {
		return TestsAll, fmt.Sprintf("the default — .jaira/tests cannot be read: %v", err), true
	}
	mode, limit, ok := TestsIn(string(b))
	if !ok {
		w := firstLine(string(b))
		if w == "" {
			return TestsAll, "the default — .jaira/tests is there but says nothing", true
		}
		return TestsAll, fmt.Sprintf("the default — .jaira/tests says %q, which is neither all, affected, ci nor ci with a time such as 10m", w), true
	}
	source = "from .jaira/tests, shared with the board"
	if mode == TestsCI {
		why := ""
		if board.PRModeFor(root) == PRNone {
			why = ".jaira/pr says none: without pull requests no CI runs before the work lands"
		} else {
			why = noPullRequestCI(root)
		}
		if why == "" {
			source += "; at most " + limit + " per package here"
		} else {
			mode, invalid = TestsAffected, true
			source = ".jaira/tests says ci, but " + why + ", so affected applies"
		}
	}
	if _, err := TestsAlways(root); err != nil && mode != TestsAll {
		return mode, fmt.Sprintf("%s; .jaira/tests-always cannot be read: %v", source, err), true
	}
	return mode, source, invalid
}

// TestsHere is TestsFor with the rule that mode asks for on the board at root.
func TestsHere(root string) (mode, source, rule string) {
	mode, source, _ = TestsFor(root)
	always, _ := TestsAlways(root) // an error is in source
	_, limit := BoardTests(root)
	return mode, source, TestsRule(mode, always, limit)
}

// BoardTestsAlwaysPath is where the board at root names the quick checks over
// the whole repository that run in every ticket under TestsAffected and
// TestsCI: one command per line, blank lines and # comments left out.
func BoardTestsAlwaysPath(root string) string {
	return filepath.Join(root, ticket.DirName, "tests-always")
}

// TestsAlways returns the commands BoardTestsAlwaysPath names, none without
// the file.
func TestsAlways(root string) ([]string, error) {
	b, err := os.ReadFile(BoardTestsAlwaysPath(root))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cmds []string
	for _, line := range strings.Split(strings.TrimPrefix(string(b), "\uFEFF"), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			cmds = append(cmds, line)
		}
	}
	return cmds, nil
}

// SetBoardTests writes the board's choice; TestsAll removes the file, because
// that is what a board without one does. limit is TestsCI's, "" for the default.
func SetBoardTests(root, mode, limit string) error {
	path := BoardTestsPath(root)
	if mode == TestsAll {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return ticket.WriteAtomic(path, []byte(testsHeader+strings.TrimSpace(mode+" "+limit)+"\n"))
}

// TestsCIProof is the proof on a definition-of-done item that asks for the
// whole suite under TestsCI, and what signoff shows in place of a test result.
const TestsCIProof = "whole suite: runs in CI"

// TestsRule is what a mode asks of whoever works a ticket. The one wording:
// 'jaira show --for-lane' and 'jaira roles list' hand it out and the lane and
// role prompts point at it, so a board with a testing lane of its own is told
// the same. always is what TestsAlways names, limit TestsCI's time per package.
func TestsRule(mode string, always []string, limit string) string {
	if mode != TestsAll {
		also := ""
		if len(always) > 0 {
			also = "Run these too in every round, whatever the ticket changes: `" + strings.Join(always, "`; `") + "`. "
		}
		only := "run only the tests that cover what this ticket changes, never the whole suite, in every round. " + also
		if mode == TestsCI {
			return only +
				"Start each package, or test file where the runner goes by file, with a time limit of " + limit + ": one that alone takes longer is the CI's. " +
				"Stop it there, run only its tests of the change by name, and name it in the verdict; stopped is not failed. " +
				"The whole suite runs only in the CI of the pull request: no lane and no role starts it here, and nobody waits for it before signoff or before the pull request. " +
				"A definition-of-done item that asks for the whole suite is ticked with the proof \"" + TestsCIProof + "\"; " +
				"what holds it is the merge, which waits until that CI is green for the last commit."
		}
		return only +
			"The whole suite runs once, over the last state of the branch (of a stack: its top branch), " +
			"before a person accepts the last ticket on it and before the pull request; " +
			"jaira-role-pr runs it, or the teamlead, never the worker of a ticket. " +
			"Until that run or a CI run of the same commit is green, nobody reports the work as finished, " +
			"and a definition-of-done item that asks for the whole suite stays open: name it in the verdict; it is no finding and sends nothing back."
	}
	return "run the whole suite in the first round of testing, and in a round after a fix the tests of what changed."
}

// The three values of the board's pr file. They live in core/board, which
// also writes them into the agent note; these are the same constants.
const (
	PRPerson = board.PRPerson
	PRAgent  = board.PRAgent
	PRNone   = board.PRNone
)

// prFile is the board's answer to who opens a pull request: "person" when an
// agent pushes the branch and hands the create line back, "agent" when an
// agent may open it itself once every ticket on the branch is in done, ask
// for a review and answer one round of comments. A board file like
// releaseFile and for the same reason: whether a project lets agents open
// pull requests is the project's, not one machine's and not one clone's.
const prFile = board.PRFileName

// prReviewerFile names the reviewer an agent asks for when it opens a pull
// request under PRAgent — "copilot", or a login.
const prReviewerFile = "pr-reviewer"

// BoardPRPath is where the board at root says who opens a pull request.
func BoardPRPath(root string) string {
	return filepath.Join(root, ticket.DirName, prFile)
}

// BoardPRReviewerPath is where the board at root names its reviewer.
func BoardPRReviewerPath(root string) string {
	return filepath.Join(root, ticket.DirName, prReviewerFile)
}

// PRFor returns PRAgent or PRNone when the board at root names it, and
// PRPerson otherwise, with where it came from in words a person can read.
// Person is the default because it is what ran before there was a choice, and
// because a typo must never be what lets an agent open a pull request or push
// to the default branch.
func PRFor(root string) (who, source string) {
	if who = board.PRModeFor(root); who != PRPerson {
		return who, "from .jaira/pr, shared with the board"
	}
	// A file that is there but reads as person must not look like no file at
	// all: someone who wrote "none" with a typo has to see why it did not take.
	if root == "" {
		return PRPerson, "the default"
	}
	b, err := os.ReadFile(BoardPRPath(root))
	if err != nil {
		return PRPerson, "the default"
	}
	switch w := board.PRWordIn(string(b)); w {
	case "":
		return PRPerson, "the default — .jaira/pr is there but says nothing"
	case PRPerson:
		return PRPerson, "from .jaira/pr, shared with the board"
	default:
		return PRPerson, fmt.Sprintf("the default — .jaira/pr says %q, which is neither agent nor none", w)
	}
}

// PRIn reads the content of a .jaira/pr file — one taken from a commit
// rather than from disk — the way PRFor reads the file: PRAgent or PRNone
// only when it says exactly that, PRPerson for anything else, missing included.
func PRIn(content string) string { return board.PRModeIn(content) }

// PRReviewerFor returns the reviewer the board at root names, or "" when it
// names none or names something that is not a login. The role passes it to
// gh and glab on a command line, so anything but letters, digits and
// . _ - [ ] / @ is treated as unset rather than carried into a shell.
func PRReviewerFor(root string) string {
	if root == "" {
		return ""
	}
	return word(boardLine(BoardPRReviewerPath(root)), "._-[]/@")
}

// The two values of the board's pr-when file: the lane every ticket on a
// branch must have reached before an agent opens its pull request.
const (
	PRWhenDone    = "done"
	PRWhenSignoff = "signoff"
)

// prWhenFile says when an agent opens a pull request under PRAgent. "done"
// for a project that reviews before it accepts — the person's acceptance is
// the go-ahead, the pull request comes after. "signoff" for a project whose
// review happens on the pull request itself: it opens while the person has
// yet to accept, and done waits until its review round is finished.
const prWhenFile = "pr-when"

// PRReviewerIn reads the content of a .jaira/pr-reviewer file taken from a
// commit the way PRReviewerFor reads the file on disk.
func PRReviewerIn(content string) string {
	return word(firstLine(content), "._-[]/@")
}

// BoardLandPath is where the board at root says whether an agent may merge
// a pull request whose tickets are all in done: the one line "agent" lets
// it, anything else — missing included — leaves merging to a person.
func BoardLandPath(root string) string {
	return filepath.Join(root, ticket.DirName, "land")
}

// LandIn reads the content of a .jaira/land file taken from a commit: true
// only when it says exactly agent, so a typo never lets an agent merge.
func LandIn(content string) bool { return board.PRWordIn(content) == PRAgent }

// BoardPRWhenPath is where the board at root says when a pull request opens.
func BoardPRWhenPath(root string) string {
	return filepath.Join(root, ticket.DirName, prWhenFile)
}

// PRWhenFor returns PRWhenSignoff when the board at root names it, and
// PRWhenDone otherwise, with where it came from. Done is the default because
// it is what ran before there was a choice, and because a typo must never be
// what opens a pull request on work nobody has accepted.
func PRWhenFor(root string) (when, source string) {
	if root != "" && boardLine(BoardPRWhenPath(root)) == PRWhenSignoff {
		return PRWhenSignoff, "from .jaira/pr-when, shared with the board"
	}
	return PRWhenDone, "the default"
}

// PRWhenIn reads the content of a .jaira/pr-when file taken from a commit
// the way PRWhenFor reads the file on disk.
func PRWhenIn(content string) string {
	if firstLine(content) == PRWhenSignoff {
		return PRWhenSignoff
	}
	return PRWhenDone
}

// The two values of Dispatch.
const (
	DispatchLanes  = "lanes"
	DispatchWorker = "worker"
)

// DispatchMode returns DispatchLanes only when the settings ask for it and
// DispatchWorker otherwise — a typo falls back to the default rather than
// stopping a teamlead from starting anything.
func (s Settings) DispatchMode() string {
	if strings.TrimSpace(s.Dispatch) == DispatchLanes {
		return DispatchLanes
	}
	return DispatchWorker
}

// DispatchRole is the role a teamlead starts for one ticket under that mode.
func (s Settings) DispatchRole() string {
	if s.DispatchMode() == DispatchWorker {
		return "jaira-worker"
	}
	return "jaira-dispatcher"
}

// Path is the settings file, honouring JAIRA_HOME so tests and a sandboxed run
// do not touch the real one.
func Path() string {
	if v := os.Getenv("JAIRA_HOME"); v != "" {
		return filepath.Join(v, "settings.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".jaira", "settings.json")
}

// Home is jaira's per-user directory, the one Path lies in, or "" when the home
// directory cannot be determined.
func Home() string {
	if file := Path(); file != "" {
		return filepath.Dir(file)
	}
	return ""
}

// Load returns the settings, or the defaults for anything missing.
//
// An unreadable or malformed file is deliberately not an error: it is one
// person's preferences, and refusing to open a board over it would trade a
// small annoyance for a total one.
func Load() Settings {
	s, _ := load()
	return s
}

// LoadProblem says why Load takes nothing from the file that is there, or only
// the last of several "models" entries; "" when it does neither.
func LoadProblem() string {
	if _, err := load(); err != nil {
		return fmt.Sprintf("cannot be read, so no setting in it applies: %v", err)
	}
	b, _ := os.ReadFile(Path())
	fields, _ := fieldsOf(b)
	models := 0
	for _, f := range fields {
		if strings.EqualFold(f.name, "models") { // as decoding matches it
			models++
		}
	}
	if models > 1 {
		return `"models" is there twice; only the last one counts`
	}
	return ""
}

func load() (Settings, error) {
	path := Path()
	if path == "" {
		return Settings{}, nil
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) || err == nil && strings.TrimSpace(string(b)) == "" {
		return Settings{}, nil
	}
	var s Settings
	if err == nil {
		err = json.Unmarshal(b, &s)
	}
	if err != nil {
		return Settings{}, err
	}
	return s, nil
}

// Update changes the settings file with change and returns what it now holds.
// It is the write path for a person's choice made on a screen: it reads the
// file again right before writing, so nothing set meanwhile is written back
// from an older copy; it refuses to write over a file it cannot read whole —
// Load's defaults written back would wipe the remote, the hook and
// everything else — and says where the file is; and keys this build does not
// know, written by a newer jaira or by hand, stay in the file as they were.
// Two writers - two settings screens open at once - take turns under the lock
// file the ticket store's own locks are made of, and the file is replaced
// whole (ticket.WriteAtomic), so neither ever reads it half written.
func Update(change func(*Settings)) (Settings, error) {
	path := Path()
	if path == "" {
		return Settings{}, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return Settings{}, err
	}
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return Settings{}, err
	}
	defer unlock()
	raw := map[string]json.RawMessage{}
	var s Settings
	b, err := os.ReadFile(path)
	switch {
	case os.IsNotExist(err):
	case err != nil:
		return Settings{}, err
	case strings.TrimSpace(string(b)) != "":
		err := json.Unmarshal(b, &raw)
		if err == nil {
			err = json.Unmarshal(b, &s)
		}
		if err != nil {
			return Settings{}, fmt.Errorf("%s does not parse (%v): fix it by hand, nothing was written", path, err)
		}
	}
	before, err := known(s)
	if err != nil {
		return Settings{}, err
	}
	change(&s)
	after, err := known(s)
	if err != nil {
		return Settings{}, err
	}
	// The fields this build knows are written as the struct now has them —
	// one emptied by change is gone, as omitempty leaves it out; the rest of
	// the file is kept. encoding/json read them whatever their case, so a
	// hand-written "Language" goes with "language".
	for k := range raw {
		for b := range before {
			if strings.EqualFold(k, b) {
				delete(raw, k)
			}
		}
	}
	for k, v := range after {
		raw[k] = v
	}
	out, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return Settings{}, err
	}
	return s, ticket.WriteAtomic(path, append(out, '\n'))
}

// known is s as the keys and values its JSON form carries.
func known(s Settings) (map[string]json.RawMessage, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	m := map[string]json.RawMessage{}
	return m, json.Unmarshal(b, &m)
}

// Save writes the settings whole, creating ~/.jaira if it is not there yet.
// A choice made on a screen goes through Update instead, which keeps what
// this struct does not know and never writes over a file it cannot read.
func Save(s Settings) error {
	path := Path()
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return ticket.WriteAtomic(path, append(b, '\n'))
}

// RemoteFor returns the remote this board's ticket refs travel on.
//
// The order, and why each step is where it is:
//
//  1. git config jaira.remote in the clone. Somebody decided this for this
//     repository, so it is used as given and never falls back. If that remote
//     is gone, the ref command stops and says so — see Repo.Usable. A silent
//     fallback here would be the expensive kind of wrong: in a fork, origin is
//     the fork, and quietly pushing a ticket ref there loses it exactly where
//     nobody looks.
//  2. The machine-wide "remote" in settings.json, if this repository has a
//     remote by that name. It is a default for every board, so it applies here
//     only when it is true here.
//  3. The repository's only remote, when it has exactly one. There is nothing
//     to get wrong: one remote is where anything can go. This is what makes a
//     plain single-remote checkout work without anybody configuring anything,
//     even while settings.json names a remote it has never heard of.
//  4. Otherwise the configured name is returned unchanged, so the failure is
//     loud and names it. Several remotes and none of them the one asked for is
//     ambiguous, and guessing among them is the fork case again.
func (s Settings) RemoteFor(dir string) string {
	name, _ := s.RemoteSourceFor(dir)
	return name
}

// RemoteSourceFor is RemoteFor with the step of the ladder that answered, in
// words a person can read.
//
// The two are one function because a command that explains which remote is used
// must not compute the name a second time: the ladder has four steps, it is
// changed as one thing, and a second copy of it means the command whose only job
// is to tell the truth about the remote is the command that names a different
// one than the code that failed.
func (s Settings) RemoteSourceFor(dir string) (name, source string) {
	if board := strings.TrimSpace(gitref.BoardRemote(dir)); board != "" {
		return board, "from git config jaira.remote, set for this clone"
	}
	want := strings.TrimSpace(s.Remote)
	configured := want != ""
	if !configured {
		want = gitref.DefaultRemote
	}
	have := gitref.Remotes(dir)
	for _, n := range have {
		if n == want {
			if configured {
				return want, "from settings.json on this machine"
			}
			return want, "the default, nothing configured"
		}
	}
	if len(have) == 1 {
		return have[0], "the only remote this repository has"
	}
	if configured {
		return want, "from settings.json on this machine, and not a remote here"
	}
	return want, "the default, nothing configured"
}

// NotifyEnabled reports whether an assignment should raise a desktop
// notification.
func (s Settings) NotifyEnabled() bool { return !s.NotifyOff }

// SnapshotBranchName returns the configured snapshot branch, or the default.
func (s Settings) SnapshotBranchName() string {
	if b := strings.TrimSpace(s.SnapshotBranch); b != "" {
		return b
	}
	return snapshot.DefaultBranch
}

// every parses one of the interval settings, falling back to the default.
//
// A value nobody can parse is not worth refusing to start over: it is one
// person's preference file, the cost of ignoring it is that a background job
// keeps its usual pace, and the cost of failing on it is a board that will not
// open. Zero and negative are treated the same way, since "every 0s" is not an
// interval anybody means.
func every(value string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(value)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

// SnapshotInterval returns how old a snapshot may get.
func (s Settings) SnapshotInterval() time.Duration {
	return s.Interval(EverySnapshot)
}

// FetchInterval returns how often the refs are refreshed in the background,
// for the CLI and the board alike.
func (s Settings) FetchInterval() time.Duration {
	return s.Interval(EveryFetch)
}

// DefaultLandingGrace is how long a finished ticket may take to arrive before
// it is worth mentioning.
//
// Three days, chosen against how long a review actually takes here rather than
// as a round number: a week is long enough that a forgotten branch stops being
// news by the time anybody hears about it.
const DefaultLandingGrace = 3 * 24 * time.Hour

// LandingGraceInterval returns that, or whatever the settings say instead.
func (s Settings) LandingGraceInterval() time.Duration {
	return every(s.LandingGrace, DefaultLandingGrace)
}

// DefaultLogbookDays is the logbook window nobody chose: four weeks, what
// 'jaira logbook' listed before the window became a setting.
const DefaultLogbookDays = 28

// LogbookWindow returns how many days of the logbook the board shows and
// 'jaira logbook' lists: the setting, or DefaultLogbookDays when it is absent
// or negative. Zero means none on the board — and everything in the listing,
// which is what --since 0 already means there.
func (s Settings) LogbookWindow() int {
	if s.LogbookDays == nil || *s.LogbookDays < 0 {
		return DefaultLogbookDays
	}
	return *s.LogbookDays
}

// DefaultNotificationsSeenDays and DefaultNotificationsDays are how long a
// notification stays where nobody chose.
const (
	DefaultNotificationsSeenDays = 3
	DefaultNotificationsDays     = 30
)

// NotificationDays returns how many days a notification stays after it was looked
// at and after it arrived: the settings, or the defaults where they are absent.
// Zero means for ever, and so does a number below it: what is wrong takes nothing
// away.
func (s Settings) NotificationDays() (seen, arrived int) {
	days := func(set *int, def int) int {
		if set == nil {
			return def
		}
		return max(0, *set)
	}
	return days(s.NotificationsSeenDays, DefaultNotificationsSeenDays), days(s.NotificationsDays, DefaultNotificationsDays)
}

// NotificationLimits is NotificationDays of the settings as they are now, for the
// inbox. An entry that is over does not come back, so while the file is there and
// cannot be read, or is empty because an editor is just saving it, nothing is over:
// it may say never.
func NotificationLimits() inbox.Limits {
	raw, err := os.ReadFile(Path())
	var s Settings
	if err == nil {
		err = json.Unmarshal(raw, &s)
	}
	if err != nil {
		if _, lerr := os.Lstat(Path()); !os.IsNotExist(lerr) {
			return inbox.Limits{} // it is there, if only as a link to a file that is away
		}
	}
	// More than a hundred years would not fit a Duration, and is for ever.
	days := func(n int) time.Duration {
		if n > 36500 {
			return 0
		}
		return time.Duration(n) * 24 * time.Hour
	}
	seen, arrived := s.NotificationDays()
	return inbox.Limits{Seen: days(seen), Arrived: days(arrived)}
}

// Landing returns the branches to check for a landed ticket, as revisions on
// the remote.
//
// The configured list wins over the remote's HEAD, and that order matters: the
// HEAD is the hosting provider's default, not necessarily the branch a team
// cares about. Both are prefixed with the remote, since what counts is what
// has arrived where everybody can see it — not what has landed in somebody's
// local copy of a branch.
func (s Settings) Landing(remote string, remoteHead func() string) []string {
	if remote == "" {
		remote = gitref.DefaultRemote
	}
	if len(s.LandingBranches) > 0 {
		out := make([]string, 0, len(s.LandingBranches))
		for _, b := range s.LandingBranches {
			b = strings.TrimSpace(b)
			if b == "" {
				continue
			}
			// A git refname is slash-separated on every platform; it is not
			// a filesystem path.
			//wintrap:ok
			if strings.HasPrefix(b, remote+"/") || strings.HasPrefix(b, "refs/") {
				out = append(out, b)
				continue
			}
			out = append(out, remote+"/"+b)
		}
		return out
	}
	if remoteHead != nil {
		if head := strings.TrimSpace(remoteHead()); head != "" {
			return []string{head}
		}
	}
	// Nothing resolved: no branch, and therefore nothing ever removed.
	return nil
}
