package cli

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
)

// atKeyboard makes the test a person at a terminal: no agent's session around it.
func atKeyboard(t *testing.T) {
	t.Helper()
	for _, k := range []string{"JAIRA_USER", "JAIRA_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDECODE"} {
		t.Setenv(k, "")
	}
	was := atATerminal
	atATerminal = func() bool { return true }
	t.Cleanup(func() { atATerminal = was })
}

// typed runs jaira with what the person types.
func typed(t *testing.T, dir, input string, args ...string) string {
	t.Helper()
	root := newRoot("test")
	var out strings.Builder
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(input))
	root.SetArgs(append([]string{"-C", dir}, args...))
	if err := root.Execute(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out.String())
	}
	return out.String()
}

const nameAsked = "What should jaira call you?"

func peopleOn(t *testing.T, dir string) string {
	t.Helper()
	return gitOut(t, dir, "show", gitref.PeopleRef+":"+gitref.PeopleFile)
}

// onComputer puts the test at a computer of its own: another ~/.jaira.
func onComputer(t *testing.T, home string) {
	t.Helper()
	t.Setenv("JAIRA_HOME", home)
}

func wantCurrent(t *testing.T, dir, want string) {
	t.Helper()
	if got := coreidentity.Current(dir); got != want {
		t.Fatalf("acting as %q, want %q; people list:\n%s", got, want, peopleOn(t, dir))
	}
}

// The name a person types at 'jaira init' is the one jaira people and the chat
// show, and holds in the next repository without a second question, whose
// people list gets it with the next fetch.
func TestTheNameIsAskedOncePerComputerAndHoldsEverywhere(t *testing.T) {
	ada, grace := twoBoards(t)
	atKeyboard(t)

	out := typed(t, ada, "a:b\nAda Lovelace\n", "init")
	if !strings.Contains(out, nameAsked) || !strings.Contains(out, "Your name [ada]:") || !strings.Contains(out, "not a usable name") {
		t.Fatalf("init did not ask, or took a name the list cannot hold:\n%s", out)
	}
	line := "Ada Lovelace: ada, id=" + coreidentity.UserID() + "\n"
	if got := peopleOn(t, ada); !strings.Contains(got, line) {
		t.Fatalf("people list:\n%s", got)
	}
	if out := typed(t, ada, "Zed\n", "init"); strings.Contains(out, nameAsked) {
		t.Fatalf("asked twice:\n%s", out)
	}
	for _, args := range [][]string{{"people"}, {"people", "--json"}, {"whoami"}, {"whoami", "--json"}} {
		out := typed(t, ada, "", args...)
		if !strings.Contains(out, "Ada Lovelace") || strings.Contains(out, coreidentity.UserID()) {
			t.Fatalf("%v misses the name or shows the id:\n%s", args, out)
		}
	}

	// The chat: what she writes comes from that name.
	home, hers := os.Getenv("JAIRA_HOME"), t.TempDir()
	onComputer(t, hers)
	typed(t, grace, "", "people", "alias", "grace", "gh")
	typed(t, grace, "", "inbox") // puts her key on the list
	onComputer(t, home)
	typed(t, ada, "", "fetch")
	if out, err := runAndSend(t, ada, "msg", "grace", "hello"); err != nil {
		t.Fatalf("msg: %v\n%s", err, out)
	}
	onComputer(t, hers)
	if out := typed(t, grace, "", "inbox", "--json"); !strings.Contains(out, `"from": "Ada Lovelace"`) || !strings.Contains(out, "hello") {
		t.Fatalf("inbox:\n%s", out)
	}
	onComputer(t, home)

	// Another repository on the same computer.
	other := filepath.Join(t.TempDir(), "other")
	bare := filepath.Join(t.TempDir(), "other.git")
	gitRun(t, ada, "init", "--bare", "--quiet", bare)
	gitRun(t, ada, "clone", "--quiet", bare, other)
	gitRun(t, other, "config", "user.name", "ada-work")
	gitRun(t, other, "config", "user.email", "work@example.test")
	atATerminal = func() bool { return false }
	typed(t, other, "", "init")
	if got := coreidentity.Current(other); got != "Ada Lovelace" {
		t.Fatalf("acting as %q in the second repository", got)
	}
	typed(t, other, "", "fetch")
	if got := peopleOn(t, other); !strings.Contains(got, "Ada Lovelace: ada-work, id="+coreidentity.UserID()) {
		t.Fatalf("people list of the second repository:\n%s", got)
	}
}

// No answer never blocks and is no refusal: the next start asks again.
func TestNoAnswerIsAskedAgain(t *testing.T) {
	ada, _ := twoBoards(t)
	atKeyboard(t)
	gitRun(t, ada, "config", "user.name", "Doe, Jane") // nothing to suggest
	for what, input := range map[string]string{"empty": "\n", "CRLF": "\r\n", "end of input": "", "cut off": "Ja"} {
		if out := typed(t, ada, input, "init"); !strings.Contains(out, nameAsked) || !strings.Contains(out, "Your name: ") {
			t.Fatalf("%s: not asked:\n%s", what, out)
		}
		if got := coreidentity.MachineName(); got != "" {
			t.Fatalf("%s: a name was made up: %q", what, got)
		}
	}
	gitRun(t, ada, "config", "user.name", "ada")
	typed(t, ada, "", "init")
	if got := coreidentity.MachineName(); got != "" {
		t.Fatalf("the end of the input took the suggestion: %q", got)
	}
	typed(t, ada, "\n", "init")
	if got := coreidentity.MachineName(); got != "ada" {
		t.Fatalf("Enter did not take the suggestion: %q", got)
	}
}

// Nobody but a person at a terminal is asked. An agent gets one line on stderr
// instead, whatever it reads on stdout.
func TestWhoIsNotAsked(t *testing.T) {
	for what, set := range map[string]func(t *testing.T) []string{
		"--json":            func(*testing.T) []string { return []string{"--json"} },
		"no terminal":       func(*testing.T) []string { atATerminal = func() bool { return false }; return nil },
		"JAIRA_SESSION_ID":  func(t *testing.T) []string { t.Setenv("JAIRA_SESSION_ID", "s"); return nil },
		"CLAUDE_SESSION_ID": func(t *testing.T) []string { t.Setenv("CLAUDE_SESSION_ID", "s"); return nil },
		"CLAUDECODE":        func(t *testing.T) []string { t.Setenv("CLAUDECODE", "1"); return nil },
		"JAIRA_USER":        func(t *testing.T) []string { t.Setenv("JAIRA_USER", "bot"); return nil },
	} {
		t.Run(what, func(t *testing.T) {
			ada, _ := twoBoards(t)
			atKeyboard(t)
			args := append([]string{"init"}, set(t)...)
			if out := typed(t, ada, "Zed\n", args...); strings.Contains(out, nameAsked) || coreidentity.MachineName() != "" {
				t.Fatalf("asked:\n%s", out)
			}
			if what == "JAIRA_USER" || what == "--json" {
				return
			}
			if out := typed(t, ada, "Zed\n", "whoami", "--ask"); !strings.Contains(out, "jaira whoami --set <name>") || coreidentity.MachineName() != "" {
				t.Fatalf("--ask asked, or did not say how to set the name:\n%s", out)
			}
		})
	}
}

func TestAnAgentIsToldToAskThePerson(t *testing.T) {
	ada, grace := twoBoards(t)
	atKeyboard(t)
	t.Setenv("JAIRA_SESSION_ID", "agent")
	runNext := func() string {
		return stderrOf(t, func() {
			var v any
			if out := typed(t, ada, "", "next", "--json"); json.Unmarshal([]byte(out), &v) != nil {
				t.Errorf("stdout is no JSON:\n%s", out)
			}
		})
	}
	want := func(parts ...string) {
		t.Helper()
		got := runNext()
		for _, p := range parts {
			if !strings.Contains(got, p) || strings.Count(got, "\n") != 1 {
				t.Fatalf("want one line with %q, got %q", p, got)
			}
		}
	}
	want("ask the person", "jaira whoami --set <name>")

	home := os.Getenv("JAIRA_HOME")
	onComputer(t, t.TempDir())
	typed(t, grace, "", "whoami", "--set", "Berk")
	onComputer(t, home)
	typed(t, ada, "", "fetch")
	if _, err := runCLI(t, ada, "whoami", "--set", "Berk"); exitCode(err) != ExitValidation {
		t.Fatalf("a name somebody has: %v", err)
	}
	if out := typed(t, ada, "", "whoami"); !strings.Contains(out, "not used here: \"Berk\" is on") {
		t.Fatalf("whoami does not say why:\n%s", out)
	}
	want(`"Berk" is already on`, "jaira whoami --join", "jaira whoami --here <name>")
	typed(t, ada, "", "whoami", "--here", "Berk A")
	if got := runNext(); got != "" {
		t.Fatalf("still asking: %q", got)
	}
	wantCurrent(t, ada, "Berk A")

	if err := coreidentity.SetMachineName("Berkan"); err != nil {
		t.Fatal(err)
	}
	want(`"Berk A" on this board and "Berkan" on this computer`, "--set=Berkan ", "--here='Berk A'")
	// A teammate can put anything into the list, and the agent runs the line.
	typed(t, ada, "", "people", "rename", "Berk A", "x$(touch PWNED)`id`'")
	want("--here='x$(touch PWNED)`id`'" + `\''` + "'")
	typed(t, ada, "", "people", "rename", "Berk A", "Berk A")
	typed(t, ada, "", "whoami", "--here", "Berk A")
	if got := runNext(); got != "" {
		t.Fatalf("still asking after a no: %q", got)
	}
}

// The same human at a second computer: git calls them something else there, or
// nothing at all, and a yes is what joins the two.
func TestASecondComputerJoinsOnAYes(t *testing.T) {
	for _, git := range []string{"second", "Doe, Jane", ""} {
		t.Run(git, func(t *testing.T) {
			ada, grace := twoBoards(t)
			atKeyboard(t)
			typed(t, ada, "Jane\n", "init")
			first := coreidentity.UserID()

			onComputer(t, t.TempDir())
			gitRun(t, grace, "config", "user.name", git)
			out := typed(t, grace, "Jane\n\n", "init")
			if !strings.Contains(out, "\"Jane\" is already on this board's people list (also \"ada\"). Is that you?") {
				t.Fatalf("not asked back:\n%s", out)
			}
			if coreidentity.IsMe(grace, "Jane") {
				t.Fatal("no answer made this person Jane")
			}
			if out := typed(t, grace, "y\n", "init"); !strings.Contains(out, "Is that you?") {
				t.Fatalf("no answer was not asked again:\n%s", out)
			}
			wantCurrent(t, grace, "Jane")
			if got := peopleOn(t, grace); !strings.Contains(got, "id="+first) || !strings.Contains(got, "id="+coreidentity.UserID()) || strings.Count(got, "Jane:") != 1 {
				t.Fatalf("people list:\n%s", got)
			}
			if out := typed(t, grace, "n\n", "init"); strings.Contains(out, "?") {
				t.Fatalf("asked again:\n%s", out)
			}
		})
	}
}

// Somebody else has the name here: this board gets another one, the computer
// keeps the first, and nobody asks again. Shared git names tie nobody together.
func TestANameOfSomebodyElseGivesAnotherOneHere(t *testing.T) {
	ada, grace := twoBoards(t)
	atKeyboard(t)
	gitRun(t, ada, "config", "user.name", "vscode")
	gitRun(t, grace, "config", "user.name", "vscode")
	typed(t, ada, "Alex\n", "init")

	onComputer(t, t.TempDir())
	out := typed(t, grace, "Alex\nn\nAlex\nn\nAlex G\n", "init")
	if strings.Count(out, "Is that you?") != 2 {
		t.Fatalf("a taken name was not asked about again:\n%s", out)
	}
	wantCurrent(t, grace, "Alex G")
	if held := coreidentity.Held(grace); !slices.Contains(held, "Alex G") {
		t.Fatalf("the name of this board is not held: %v", held)
	}
	if held := coreidentity.Held(ada); slices.Contains(held, "Alex G") {
		t.Fatalf("held on another board too: %v", held)
	}
	if coreidentity.MachineName() != "Alex" || coreidentity.IsMe(grace, "Alex") || coreidentity.IsMe(grace, "vscode") {
		t.Fatalf("computer: %q, aliases %v", coreidentity.MachineName(), coreidentity.Aliases(grace))
	}
	if out := typed(t, grace, "y\n", "init"); strings.Contains(out, "?") {
		t.Fatalf("asked again:\n%s", out)
	}
	typed(t, ada, "", "fetch")
	if got := peopleOn(t, ada); !strings.Contains(got, "Alex: vscode, id=") {
		t.Fatalf("Alex was touched:\n%s", got)
	}

	// They were wrong, and say so: what they wrote until then stays theirs.
	typed(t, grace, "", "whoami", "--join")
	wantCurrent(t, grace, "Alex")
	if !coreidentity.IsMe(grace, "Alex G") || strings.Contains(peopleOn(t, grace), "Alex G:") {
		t.Fatalf("the name they had here is lost:\n%s", peopleOn(t, grace))
	}
}

// An entry from before there were ids is the person's by git's name, as it was
// then: it gets the id without a question, and a rename only on a yes.
func TestAnEntryWithoutAnIDIsAdopted(t *testing.T) {
	for answer, want := range map[string]string{"y": "Berkan", "n": "Berk"} {
		t.Run(answer, func(t *testing.T) {
			ada, grace := twoBoards(t)
			atKeyboard(t)
			typed(t, grace, "", "people", "alias", "Berk", "ada")
			out := typed(t, ada, "Berkan\n", "init")
			if !strings.Contains(out, "Your name [Berk]:") || !strings.Contains(out, "On this board you are \"Berk\". Rename to Berkan?") {
				t.Fatalf("init:\n%s", out)
			}
			if got := peopleOn(t, ada); !strings.Contains(got, "Berk: ada, id="+coreidentity.UserID()) {
				t.Fatalf("people list:\n%s", got)
			}
			if out := typed(t, ada, answer+"\n", "init"); !strings.Contains(out, "Rename to Berkan?") {
				t.Fatalf("no answer was not asked again:\n%s", out)
			}
			wantCurrent(t, ada, want)
			if out := typed(t, ada, "y\n", "init"); strings.Contains(out, "?") {
				t.Fatalf("asked again:\n%s", out)
			}
			if !coreidentity.IsMe(ada, "Berk") || !coreidentity.IsMe(ada, "ada") {
				t.Fatalf("old tickets are no longer theirs: %v", coreidentity.Aliases(ada))
			}
		})
	}
}

// Whatever git calls the person, the chosen name is on the list, holds, and
// can be changed; the id is what finds them.
func TestTheChosenNameHoldsUnderAnyGitName(t *testing.T) {
	for _, git := range []string{"jane", "Doe, Jane", "team: jane", "#jane", ""} {
		t.Run(git, func(t *testing.T) {
			ada, _ := twoBoards(t)
			atKeyboard(t)
			gitRun(t, ada, "config", "user.name", git)
			for _, name := range []string{"Jane", "Janet"} {
				typed(t, ada, "", "whoami", "--set", name)
				wantCurrent(t, ada, name)
				if coreidentity.People(ada).Find(name) == nil {
					t.Fatalf("%s is not on the list:\n%s", name, peopleOn(t, ada))
				}
			}
			gitRun(t, ada, "config", "user.name", "renamed-git")
			wantCurrent(t, ada, "Janet")
			if !coreidentity.IsMe(ada, "Jane") {
				t.Fatal("tickets under the first name are no longer theirs")
			}
		})
	}
}

// Offline, or with no board at all, the name still holds here; it reaches the
// list with a fetch once the remote is back.
func TestSettingTheNameNeedsNoRemote(t *testing.T) {
	ada, _ := twoBoards(t)
	atKeyboard(t)
	remote := strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
	gitRun(t, ada, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))
	var got struct {
		Identity, Pending string
		Published         bool
	}
	if out := typed(t, ada, "", "whoami", "--set", "Ada Lovelace", "--json"); json.Unmarshal([]byte(out), &got) != nil {
		t.Fatal(out)
	}
	if got.Identity != "Ada Lovelace" || got.Published || got.Pending == "" {
		t.Fatalf("%+v", got)
	}
	if out := typed(t, ada, "", "init"); strings.Contains(out, "?") {
		t.Fatalf("asked offline:\n%s", out)
	}
	if !coreidentity.IsMe(ada, "ada") {
		t.Fatal("tickets under the git name are no longer hers")
	}
	gitRun(t, ada, "remote", "set-url", "origin", remote)
	typed(t, ada, "", "fetch")
	if got := peopleOn(t, ada); !strings.Contains(got, "Ada Lovelace: ada, id=") {
		t.Fatalf("people list:\n%s", got)
	}

	typed(t, t.TempDir(), "", "whoami", "--set", "Elsewhere")
	if coreidentity.MachineName() != "Elsewhere" {
		t.Fatal("outside a board the name was not kept")
	}
	for _, c := range []struct {
		dir  string
		args []string
		code int
	}{
		{ada, []string{"--set", ""}, ExitUsage},
		{ada, []string{"--set", "a:b"}, ExitUsage},
		{ada, []string{"--here", "a,b"}, ExitUsage},
		{t.TempDir(), []string{"--here", "Zed"}, ExitValidation},
		{t.TempDir(), []string{"--join"}, ExitValidation},
	} {
		if out, err := runCLI(t, c.dir, append([]string{"whoami"}, c.args...)...); exitCode(err) != c.code {
			t.Errorf("%v: exit %d, want %d\n%s", c.args, exitCode(err), c.code, out)
		}
	}
	if coreidentity.MachineName() != "Elsewhere" {
		t.Fatal("a refused name was kept")
	}
}

func TestTheInstallerAsksWithTheNameInBrackets(t *testing.T) {
	ada, _ := twoBoards(t)
	atKeyboard(t)
	if out := typed(t, ada, "Ada\n", "whoami", "--ask"); !strings.Contains(out, "Your name [ada]:") {
		t.Fatal(out)
	}
	if out := typed(t, ada, "\n", "whoami", "--ask"); !strings.Contains(out, "Your name [Ada]:") || coreidentity.MachineName() != "Ada" {
		t.Fatalf("%q\n%s", coreidentity.MachineName(), out)
	}
	if out := typed(t, ada, "", "whoami", "--ask"); coreidentity.MachineName() != "Ada" {
		t.Fatal(out)
	}
}

func TestTheWebPageAsksWhatIsOpen(t *testing.T) {
	ada, grace := twoBoards(t)
	atKeyboard(t)
	home := os.Getenv("JAIRA_HOME")
	onComputer(t, t.TempDir())
	typed(t, grace, "", "whoami", "--set", "Grace")
	onComputer(t, home)
	typed(t, ada, "", "fetch")
	hd, err := openWebProject(ada, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	h := hd.Server.Handler()
	var q nameQuestion
	webGet(t, h, "/api/name", &q)
	if q.Ask != askForName || q.Suggested != "ada" {
		t.Fatalf("%+v", q)
	}
	for _, step := range []struct {
		body string
		code int
		ask  string
	}{
		{`{}`, http.StatusBadRequest, askForName},
		{`{"do":"dance"}`, http.StatusBadRequest, askForName},
		{`{"do":"set","name":"a:b"}`, http.StatusBadRequest, askForName},
		{`{"do":"set","name":"gRace"}`, http.StatusOK, askIfYou},
		{`{"do":"here","name":"Grace"}`, http.StatusConflict, askIfYou},
		{`{"do":"here","name":"Ada"}`, http.StatusOK, ""},
	} {
		if w := webDo(t, h, "POST", "/api/name", step.body); w.Code != step.code {
			t.Fatalf("%s: %d, want %d: %s", step.body, w.Code, step.code, w.Body)
		}
		if webGet(t, h, "/api/name", &q); q.Ask != step.ask {
			t.Fatalf("after %s: %+v", step.body, q)
		}
	}
	wantCurrent(t, ada, "Ada")
	if err := coreidentity.SetMachineName("Ada L"); err != nil {
		t.Fatal(err)
	}
	if webGet(t, h, "/api/name", &q); q.Ask != askForRename || q.Here != "Ada" {
		t.Fatalf("%+v", q)
	}
	if w := webDo(t, h, "POST", "/api/name", `{"do":"rename"}`); w.Code != http.StatusOK {
		t.Fatal(w.Body)
	}
	wantCurrent(t, ada, "Ada L")
}

// Every fetch passes the journal, also one made only for the people list: a
// ticket ref it moves unseen would be missing there for good.
func TestAFetchForTheNameReachesTheJournal(t *testing.T) {
	ada, _ := twoBoards(t)
	if _, r := nameBoard(ada); r == nil || r.Fetched == nil {
		t.Fatal("the fetch for the people list passes the journal by")
	}
}

// A list from before may hold a name jaira refuses today; the no it offers for
// that name has to work, or the same question comes back for ever.
func TestAnOldNameCanBeKept(t *testing.T) {
	const odd = "A\u200bda"
	for _, how := range []string{"found by id", "found by git name"} {
		t.Run(how, func(t *testing.T) {
			ada, _ := twoBoards(t)
			atKeyboard(t)
			if err := coreidentity.SetMachineName("Ada"); err != nil {
				t.Fatal(err)
			}
			list := odd + ": ada"
			if how == "found by id" {
				id, err := coreidentity.EnsureUserID()
				if err != nil {
					t.Fatal(err)
				}
				list += ", id=" + id
			}
			file := filepath.Join(t.TempDir(), "people")
			if err := os.WriteFile(file, []byte(list+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			blob := strings.TrimSpace(gitOut(t, ada, "hash-object", "-w", "--no-filters", file))
			gitRun(t, ada, "read-tree", "--empty")
			gitRun(t, ada, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+gitref.PeopleFile)
			tree := strings.TrimSpace(gitOut(t, ada, "write-tree"))
			gitRun(t, ada, "update-ref", gitref.PeopleRef, strings.TrimSpace(gitOut(t, ada, "commit-tree", tree, "-m", "people")))
			gitRun(t, ada, "push", "--quiet", "origin", gitref.PeopleRef)
			if q := openQuestion(ada); q.Ask != askForRename || q.Here != odd {
				t.Fatalf("%+v", q)
			}
			typed(t, ada, "", "whoami", "--here", odd)
			if q := openQuestion(ada); q.Ask != "" {
				t.Fatalf("asked again: %+v", q)
			}
			if coreidentity.People(ada).ByID(coreidentity.UserID()) == nil {
				t.Fatalf("the entry does not carry the id:\n%s", peopleOn(t, ada))
			}
		})
	}
}

// No to "is that you?", then the name git's entry already has: that is an
// answer too, and ties the entry to this computer.
func TestTheNameOneHasHereIsAnAnswer(t *testing.T) {
	ada, grace := twoBoards(t)
	atKeyboard(t)
	home := os.Getenv("JAIRA_HOME")
	onComputer(t, t.TempDir())
	typed(t, grace, "", "whoami", "--set", "Berk")
	typed(t, grace, "", "people", "alias", "Ada L", "ada")
	onComputer(t, home)
	if out := typed(t, ada, "Berk\nn\nAda L\n", "init"); strings.Count(out, "Is that you?") != 1 {
		t.Fatalf("asked again:\n%s", out)
	}
	wantCurrent(t, ada, "Ada L")
	if got := peopleOn(t, ada); !strings.Contains(got, "Ada L: ada, id="+coreidentity.UserID()) {
		t.Fatalf("people list:\n%s", got)
	}
}
