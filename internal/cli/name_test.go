package cli

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/ticket"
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

const question = "What should jaira call you?"

func peopleOn(t *testing.T, dir string) string {
	t.Helper()
	return gitOut(t, dir, "show", gitref.PeopleRef+":"+gitref.PeopleFile)
}

// The name a person types at 'jaira init' is the one jaira people and the chat
// show, holds in the next repository without a second question, and gets into
// that one's people list when its board opens.
func TestTheNameIsAskedOncePerComputerAndHoldsEverywhere(t *testing.T) {
	ada, grace := twoBoards(t)
	atKeyboard(t)

	out := typed(t, ada, "a:b\nAda Lovelace\n", "init")
	if !strings.Contains(out, question) || !strings.Contains(out, "Your name [ada]:") || !strings.Contains(out, "not a usable name") {
		t.Fatalf("init did not ask, or took a name the list cannot hold:\n%s", out)
	}
	if got := peopleOn(t, ada); !strings.Contains(got, "Ada Lovelace: ada\n") {
		t.Fatalf("people list:\n%s", got)
	}
	if out := typed(t, ada, "Zed\n", "init"); strings.Contains(out, question) {
		t.Fatalf("asked twice:\n%s", out)
	}
	if out := typed(t, ada, "", "people"); !strings.Contains(out, "Ada Lovelace — also ada") {
		t.Fatalf("people:\n%s", out)
	}

	// The chat: what she writes comes from that name.
	typed(t, grace, "", "people", "alias", "grace", "gh")
	typed(t, ada, "", "fetch")
	if out, err := runAndSend(t, ada, "msg", "grace", "hello"); err != nil {
		t.Fatalf("msg: %v\n%s", err, out)
	}
	t.Setenv("JAIRA_USER", "grace")
	if out := typed(t, grace, "", "inbox"); !strings.Contains(out, "Ada Lovelace") {
		t.Fatalf("inbox:\n%s", out)
	}
	t.Setenv("JAIRA_USER", "")

	// Another repository on the same computer.
	other := filepath.Join(t.TempDir(), "other")
	bare := filepath.Join(t.TempDir(), "other.git")
	gitRun(t, ada, "init", "--bare", "--quiet", bare)
	gitRun(t, ada, "clone", "--quiet", bare, other)
	gitRun(t, other, "config", "user.name", "ada-work")
	gitRun(t, other, "config", "user.email", "work@example.test")
	if out := typed(t, other, "Zed\n", "init"); strings.Contains(out, question) {
		t.Fatalf("the second repository asked again:\n%s", out)
	}
	if got := coreidentity.Current(other); got != "Ada Lovelace" {
		t.Fatalf("acting as %q in the second repository", got)
	}
	publishName(other)
	if got := peopleOn(t, other); !strings.Contains(got, "Ada Lovelace: ada-work\n") {
		t.Fatalf("people list of the second repository:\n%s", got)
	}
}

func TestANoIsRemembered(t *testing.T) {
	for what, input := range map[string]string{"dash": "-\n", "end of input": "", "CRLF": "-\r\n"} {
		t.Run(what, func(t *testing.T) {
			ada, _ := twoBoards(t)
			atKeyboard(t)
			if out := typed(t, ada, input, "init"); !strings.Contains(out, question) {
				t.Fatalf("not asked:\n%s", out)
			}
			if out := typed(t, ada, "Zed\n", "init"); strings.Contains(out, question) {
				t.Fatalf("asked again after a no:\n%s", out)
			}
			if got := coreidentity.Current(ada); got != "ada" {
				t.Fatalf("acting as %q", got)
			}
		})
	}
}

func TestEnterTakesTheGitName(t *testing.T) {
	ada, _ := twoBoards(t)
	atKeyboard(t)
	typed(t, ada, "\n", "init")
	if got := peopleOn(t, ada); !strings.Contains(got, "ada:\n") || coreidentity.MachineName() != "ada" {
		t.Fatalf("name %q, people list:\n%s", coreidentity.MachineName(), got)
	}
}

// Nobody but a person at a terminal is asked, and a person the list knows is
// not either, although this clone has not fetched the list.
func TestWhoIsNotAsked(t *testing.T) {
	for what, set := range map[string]func(t *testing.T, ada, grace string) []string{
		"--json":            func(*testing.T, string, string) []string { return []string{"--json"} },
		"no terminal":       func(*testing.T, string, string) []string { atATerminal = func() bool { return false }; return nil },
		"JAIRA_SESSION_ID":  func(t *testing.T, _, _ string) []string { t.Setenv("JAIRA_SESSION_ID", "s"); return nil },
		"CLAUDE_SESSION_ID": func(t *testing.T, _, _ string) []string { t.Setenv("CLAUDE_SESSION_ID", "s"); return nil },
		"CLAUDECODE":        func(t *testing.T, _, _ string) []string { t.Setenv("CLAUDECODE", "1"); return nil },
		"JAIRA_USER":        func(t *testing.T, _, _ string) []string { t.Setenv("JAIRA_USER", "bot"); return nil },
		"listed": func(t *testing.T, _, grace string) []string {
			typed(t, grace, "", "people", "alias", "Ada", "ada@example.test")
			return nil
		},
	} {
		t.Run(what, func(t *testing.T) {
			ada, grace := twoBoards(t)
			atKeyboard(t)
			args := append([]string{"init"}, set(t, ada, grace)...)
			if out := typed(t, ada, "Zed\n", args...); strings.Contains(out, question) {
				t.Fatalf("asked:\n%s", out)
			}
			if _, err := os.Stat(coreidentity.NamePath()); !os.IsNotExist(err) {
				t.Fatalf("recorded as asked: %v", err)
			}
		})
	}
}

// A name somebody on the board has is taken only on a yes.
func TestANameOfSomebodyElseNeedsAYes(t *testing.T) {
	ada, grace := twoBoards(t)
	atKeyboard(t)
	typed(t, grace, "", "people", "alias", "Grace", "gh")

	if _, err := runCLI(t, ada, "whoami", "--set", "grace"); exitCode(err) != ExitValidation {
		t.Fatalf("whoami --set took somebody else's name: %v", err)
	}
	if coreidentity.MachineName() != "" {
		t.Fatal("a refused name was kept")
	}
	out := typed(t, ada, "Grace\nn\nAda\n", "init")
	if !strings.Contains(out, "Is that you?") {
		t.Fatalf("not asked back:\n%s", out)
	}
	if got := peopleOn(t, ada); !strings.Contains(got, "Ada:\n") || !strings.Contains(got, "Grace: gh\n") {
		t.Fatalf("people list:\n%s", got)
	}

	if err := os.Remove(coreidentity.NamePath()); err != nil {
		t.Fatal(err)
	}
	gitRun(t, ada, "config", "user.name", "second-computer")
	gitRun(t, ada, "config", "user.email", "second@example.test")
	typed(t, ada, "Grace\ny\n", "init")
	if got := coreidentity.People(ada).Canonical("second-computer"); got != "Grace" {
		t.Fatalf("second-computer is %q", got)
	}
}

// Offline, or with no remote or no board at all, the name still holds here; it
// reaches the list once the remote is back. Old tickets stay the person's.
func TestSettingTheNameNeedsNoRemote(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "")
	remote := strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
	gitRun(t, ada, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))
	out, err := runCLI(t, ada, "whoami", "--set", "Ada Lovelace", "--json")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var got struct {
		Identity, Pending string
		Published         bool
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got.Identity != "Ada Lovelace" || got.Published || got.Pending == "" {
		t.Fatalf("%+v", got)
	}
	if !coreidentity.IsMe(ada, "ada") {
		t.Fatal("tickets under the git name are no longer hers")
	}
	gitRun(t, ada, "remote", "set-url", "origin", remote)
	publishName(ada)
	if got := peopleOn(t, ada); !strings.Contains(got, "Ada Lovelace: ada\n") {
		t.Fatalf("people list:\n%s", got)
	}

	// A second choice renames the person; the first name stays theirs.
	if out, err := runCLI(t, ada, "whoami", "--set", "Ada"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := peopleOn(t, ada); !strings.Contains(got, "Ada: Ada Lovelace\n") && !strings.Contains(got, "Ada: ada, Ada Lovelace\n") {
		t.Fatalf("people list:\n%s", got)
	}
	if out, err := runCLI(t, t.TempDir(), "whoami", "--set", "Elsewhere"); err != nil || coreidentity.MachineName() != "Elsewhere" {
		t.Fatalf("outside a board: %v\n%s", err, out)
	}
	if _, err := runCLI(t, ada, "whoami", "--set", ""); exitCode(err) != ExitUsage {
		t.Fatalf("an empty name: %v", err)
	}
}

func TestTheWebPageAsksOnce(t *testing.T) {
	ada, grace := twoBoards(t)
	atKeyboard(t)
	typed(t, grace, "", "people", "alias", "Grace", "gh")
	s, err := ticket.At(ada)
	if err != nil {
		t.Fatal(err)
	}
	hd, err := openWebProject(s.Root, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	h := hd.Server.Handler()
	var q struct {
		Ask       bool
		Suggested string
	}
	webGet(t, h, "/api/name", &q)
	if !q.Ask || q.Suggested != "ada" {
		t.Fatalf("%+v", q)
	}
	for body, want := range map[string]int{
		`{}`:               http.StatusBadRequest,
		`{"name":"a:b"}`:   http.StatusBadRequest,
		`{"name":"gRace"}`: http.StatusConflict,
	} {
		if w := webDo(t, h, "POST", "/api/name", body); w.Code != want {
			t.Errorf("%s: %d, want %d: %s", body, w.Code, want, w.Body)
		}
	}
	if w := webDo(t, h, "POST", "/api/name", `{"name":"Ada"}`); w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	webGet(t, h, "/api/name", &q)
	if q.Ask {
		t.Fatal("asked again")
	}
	if got := peopleOn(t, ada); !strings.Contains(got, "Ada:\n") {
		t.Fatalf("people list:\n%s", got)
	}
}

// Where the list could not be asked when the name was chosen, the name must not
// make its owner somebody else, and must not claim to hold where it cannot.
func TestANameChosenWithoutTheListNeverTakesAPersonOver(t *testing.T) {
	ada, grace := twoBoards(t)
	t.Setenv("JAIRA_USER", "")
	typed(t, grace, "", "people", "alias", "Alex", "asmith")
	typed(t, grace, "", "people", "alias", "Ada", "ada")
	typed(t, grace, "", "people", "alias", "Ada", "countess")
	typed(t, grace, "", "fetch")
	typed(t, ada, "", "fetch")

	typed(t, t.TempDir(), "", "whoami", "--set", "asmith")
	if got := coreidentity.Current(ada); got != "Ada" || coreidentity.IsMe(ada, "Alex") {
		t.Fatalf("acting as %q, is Alex: %v", got, coreidentity.IsMe(ada, "Alex"))
	}
	gitRun(t, ada, "config", "user.name", "newcomer")
	gitRun(t, ada, "config", "user.email", "new@example.test")
	if got := coreidentity.Current(ada); got != "newcomer" || coreidentity.IsMe(ada, "Alex") {
		t.Fatalf("unlisted: acting as %q, is Alex: %v", got, coreidentity.IsMe(ada, "Alex"))
	}
	if out := typed(t, ada, "", "whoami"); !strings.Contains(out, `not used: a name of Alex here; if that is you: jaira people alias "Alex" "newcomer"`) {
		t.Fatalf("whoami does not say why:\n%s", out)
	}
	gitRun(t, ada, "config", "user.name", "ada")

	gitRun(t, ada, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))
	before := coreidentity.MachineName()
	for name, code := range map[string]int{"Alex": ExitValidation, "ASMITH": ExitValidation, "countess": ExitError, "-": ExitUsage} {
		if out, err := runCLI(t, ada, "whoami", "--set", name); exitCode(err) != code {
			t.Errorf("--set %s offline: exit %d, want %d (%v)\n%s", name, exitCode(err), code, err, out)
		}
	}
	if got := coreidentity.MachineName(); got != before {
		t.Fatalf("a refused name was kept: %q", got)
	}
}

// Whatever git calls the person, the name they chose holds here and can be
// changed. One git names in no way the list can hold stays off the list: an
// entry nothing ties to them would read as somebody else's.
func TestTheChosenNameHoldsUnderAnyGitName(t *testing.T) {
	for _, git := range []string{"jane", "Doe, Jane", "team: jane", "#jane", ""} {
		t.Run(git, func(t *testing.T) {
			ada, _ := twoBoards(t)
			t.Setenv("JAIRA_USER", "")
			for _, k := range []string{"USER", "USERNAME", "LOGNAME"} {
				t.Setenv(k, "")
			}
			gitRun(t, ada, "config", "user.name", git)
			for _, name := range []string{"Jane", "Janet"} {
				out := typed(t, ada, "", "whoami", "--set", name)
				publishName(ada)
				listed := coreidentity.People(ada).Find(name) != nil
				if listed != (git == "jane") || listed == strings.Contains(out, "Only this computer knows it") {
					t.Fatalf("%s listed: %v\n%s", name, listed, out)
				}
				if got := coreidentity.Current(ada); got != name {
					t.Fatalf("acting as %q after choosing %s:\n%s", got, name, out)
				}
			}
		})
	}
}
