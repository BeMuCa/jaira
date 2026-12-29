package role

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// The roles this binary ships. Named rather than counted, because the
// point of the list is that every one of them arrives, not that a number of
// something did.
var wantRoles = []string{
	"jaira-dispatcher",
	"jaira-role-acceptance",
	"jaira-role-brainstorm",
	"jaira-role-bughunt",
	"jaira-role-lane",
	"jaira-role-logbook-summary",
	"jaira-role-pr",
	"jaira-role-research",
	"jaira-role-signoff",
	"jaira-role-tester",
	"jaira-teamlead",
	"jaira-worker",
}

func TestBuiltinsAreTheShippedRoles(t *testing.T) {
	roles, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != len(wantRoles) {
		t.Fatalf("got %d roles, want %d", len(roles), len(wantRoles))
	}
	for i, r := range roles {
		if r.ID != wantRoles[i] {
			t.Errorf("role %d: got id %q, want %q", i, r.ID, wantRoles[i])
		}
		// The directory name is what the harness invokes, but Claude Code
		// refuses to load a skill whose frontmatter name disagrees with it.
		// Nothing in the package reads the field back, so this is the only
		// thing keeping the two in step in the embedded files.
		b, err := File(r.ID, skillFile)
		if err != nil {
			t.Fatalf("%s: %v", r.ID, err)
		}
		if want := "\nname: " + r.ID + "\n"; !strings.Contains(string(b), want) {
			t.Errorf("%s: %s frontmatter does not carry %q", r.ID, skillFile, strings.TrimSpace(want))
		}
		if r.Description == "" {
			t.Errorf("%s: no description", r.ID)
		}
		if len(r.Files) == 0 || r.Files[0] != skillFile {
			t.Errorf("%s: files %v, want %s first", r.ID, r.Files, skillFile)
		}
	}
}

// A role's supporting files travel with it: a prompt that calls a script or
// reads a template by a path relative to its own folder is a broken instruction
// when the file stays behind.
var roleFiles = map[string][]string{
	// run-lane.sh is what the dispatcher starts in the background to wait out
	// a lane.
	"jaira-dispatcher": {"scripts/spawn.sh", "scripts/run-lane.sh", "scripts/server.sh", "scripts/person-lane.sh"},
	// pr-round.sh answers one round of review comments when the board lets an
	// agent open the pull request (JG3REW); pre-push-scan.sh looks for what
	// must not leave the machine before every push (AX8K02).
	"jaira-role-pr": {"scripts/pr-round.sh", "scripts/pre-push-scan.sh"},
	// build.py writes the page from template.html and the record from
	// report.html.
	"jaira-role-acceptance": {"build.py", "template.html", "report.html"},
	// collect.py gathers the facts, build.py checks the text and writes the
	// page from template.html; summary.example.md is what the prompt points a
	// person at to shape the summary.
	"jaira-role-logbook-summary": {"collect.py", "build.py", "template.html", "summary.example.md"},
}

func TestRolesShipTheirFiles(t *testing.T) {
	roles, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Role{}
	for _, r := range roles {
		byID[r.ID] = r
	}
	for id, want := range roleFiles {
		r, ok := byID[id]
		if !ok {
			t.Errorf("no %s role", id)
			continue
		}
		for _, w := range want {
			if !slices.Contains(r.Files, w) {
				t.Errorf("%s: files %v, want %s among them", id, r.Files, w)
			}
		}
	}
}

// The prefix is not cosmetic: a cross-reference left on the unprefixed name
// calls a command that does not exist on a teammate's machine.
func TestCrossReferencesCarryThePrefix(t *testing.T) {
	roles, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range roles {
		for _, rel := range r.Files {
			b, err := File(r.ID, rel)
			if err != nil {
				t.Fatal(err)
			}
			for _, other := range wantRoles {
				bare := "/" + strings.TrimPrefix(other, "jaira-")
				for _, line := range strings.Split(string(b), "\n") {
					// Every occurrence, not just the first: the first hit is
					// often the tail of an already-prefixed name, and stopping
					// there hides a bare reference later in the same line.
					for at := 0; ; {
						idx := strings.Index(line[at:], bare)
						if idx < 0 {
							break
						}
						idx += at
						at = idx + len(bare)
						if idx >= 6 && strings.HasSuffix(line[:idx], "/jaira") {
							continue // already prefixed
						}
						t.Errorf("%s/%s references %s without the jaira- prefix: %s", r.ID, rel, bare, line)
					}
				}
			}
		}
	}
}

func TestInstallWritesEveryFile(t *testing.T) {
	dir := t.TempDir()
	results, err := install(dir, false, true, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, res := range results {
		if res.Action != Written {
			t.Errorf("%s: got %s, want %s on a first install", res.Path, res.Action, Written)
		}
	}
	for _, id := range wantRoles {
		p := filepath.Join(dir, id, skillFile)
		if _, err := os.Stat(p); err != nil {
			t.Errorf("after install: %v", err)
		}
	}
	// The cockpit mod goes beside the roles, where Claude Code loads a
	// plugin folder by itself.
	for _, rel := range []string{".claude-plugin/plugin.json", "hooks/register.tsx"} {
		if _, err := os.Stat(filepath.Join(dir, "jaira-cockpit", filepath.FromSlash(rel))); err != nil {
			t.Errorf("mod after install: %v", err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "jaira-cockpit", "tests")); !os.IsNotExist(err) {
		t.Errorf("the mod's tests were installed: %v", err)
	}
	// A shipped script must arrive executable, or the prompt that calls it is
	// a broken instruction. Windows has no POSIX execute bit — os.Chmod there
	// only toggles the read-only flag — so the claim is not one this platform
	// can make either way.
	if runtime.GOOS != "windows" {
		for _, rel := range roleFiles["jaira-dispatcher"] {
			fi, err := os.Stat(filepath.Join(dir, "jaira-dispatcher", filepath.FromSlash(rel)))
			if err != nil {
				t.Fatal(err)
			}
			if fi.Mode().Perm()&0o111 == 0 {
				t.Errorf("%s installed as %v, want the execute bit", rel, fi.Mode().Perm())
			}
		}
	}
}

func TestSecondRunChangesNothing(t *testing.T) {
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	results, err := install(dir, false, true, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, res := range results {
		if res.Action != Unchanged {
			t.Errorf("%s: got %s on a second run, want %s", res.Path, res.Action, Unchanged)
		}
	}
	if SkippedAny(results) {
		t.Error("a second run reported a skip; an already-installed file is not an edited one")
	}
}

func TestEditedFileIsLeftAloneAndReported(t *testing.T) {
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(dir, "jaira-role-lane", skillFile)
	const edited = "---\nname: jaira-role-lane\n---\n\nmy own version\n"
	if err := os.WriteFile(mine, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	results, err := install(dir, false, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !SkippedAny(results) {
		t.Fatal("an edited file was not reported as skipped")
	}
	if got := actionFor(results, mine); got != Skipped {
		t.Errorf("got %s for the edited file, want %s", got, Skipped)
	}
	if b, _ := os.ReadFile(mine); string(b) != edited {
		t.Error("the edited file was overwritten without --force")
	}

	results, err = install(dir, true, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := actionFor(results, mine); got != Overwritten {
		t.Errorf("with --force got %s, want %s", got, Overwritten)
	}
	want, _ := File("jaira-role-lane", skillFile)
	if b, _ := os.ReadFile(mine); string(b) != string(want) {
		t.Error("--force did not restore the embedded version")
	}
}

// A spawn.sh that arrived without its execute bit — copied by hand, unzipped,
// checked out on a filesystem that drops the bit — must come back executable.
// os.WriteFile hands the mode to O_CREATE only, so an existing file keeps the
// permissions it had and the repair has to be stated separately.
func TestInstallRestoresTheExecuteBit(t *testing.T) {
	// Windows carries no POSIX permission bits: os.Chmod there only flips the
	// read-only flag, so neither the damage this repairs nor the repair itself
	// can be staged on that platform.
	if runtime.GOOS == "windows" {
		t.Skip("no POSIX execute bit on windows")
	}
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")

	// Same bytes, no execute bit: a plain re-run repairs it.
	if err := os.Chmod(script, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(script); err != nil {
		t.Fatal(err)
	} else if fi.Mode().Perm() != 0o755 {
		t.Errorf("after a re-run the script is %v, want 0755", fi.Mode().Perm())
	}

	// Edited bytes and no execute bit: --force restores both.
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := install(dir, true, true, false); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(script)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o755 {
		t.Errorf("after --force the script is %v, want 0755", fi.Mode().Perm())
	}
	want, _ := File("jaira-dispatcher", "scripts/spawn.sh")
	if b, _ := os.ReadFile(script); string(b) != string(want) {
		t.Error("--force did not restore the embedded script")
	}
}

// A shipped script is only ever run by a worker, in a pane nobody is watching
// at the moment it breaks. Parse every one of them here instead, and prove the
// dispatcher's own help path does not need Herdr to answer — a caller asking
// what the flags are has no pane yet.
func TestEmbeddedScriptsParse(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}

	roles, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	scripts := 0
	for _, r := range roles {
		for _, rel := range r.Files {
			if filepath.Ext(rel) != ".sh" {
				continue
			}
			scripts++
			p := filepath.Join(dir, r.ID, filepath.FromSlash(rel))
			if out, err := exec.Command(bash, "-n", p).CombinedOutput(); err != nil {
				t.Errorf("%s/%s does not parse: %v\n%s", r.ID, rel, err, out)
			}
		}
	}
	// Guards the loop itself: a change that stops reporting supporting files
	// would leave every assertion above unrun and the test still green.
	if scripts == 0 {
		t.Fatal("no embedded .sh file was checked")
	}

	// HERDR_ENV unset on purpose: --help is answered before the pane check, so
	// somebody can read the flags on a machine that has no Herdr at all.
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")
	cmd := exec.Command(bash, spawn, "--help")
	cmd.Env = append(os.Environ(), "HERDR_ENV=")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("spawn.sh --help: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "--no-worktree") {
		t.Errorf("spawn.sh --help does not mention --no-worktree:\n%s", out)
	}
}

func actionFor(results []Result, path string) Action {
	for _, r := range results {
		if r.Path == path {
			return r.Action
		}
	}
	return ""
}

func TestProjectTargetIsTheClaudeSkillsDirectory(t *testing.T) {
	root := t.TempDir()
	a, ok := AgentNamed(DefaultAgent)
	if !ok {
		t.Fatalf("no agent named %q", DefaultAgent)
	}
	got, also := a.ProjectTarget(root)
	if want := filepath.Join(root, ".claude", "skills"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if len(also) != 0 {
		t.Errorf("claude reads only .claude/skills, got also %v", also)
	}
}

// The worker uses the dispatcher's scripts rather than carrying copies that
// drift: both roles are installed side by side, so the paths it names are
// beside it. A rename of either file has to fail here, not in a pane.
func TestWorkerNamesScriptsThatShip(t *testing.T) {
	b, err := File("jaira-worker", skillFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"scripts/spawn.sh", "scripts/run-lane.sh"} {
		if !strings.Contains(string(b), "jaira-dispatcher/"+rel) {
			t.Errorf("jaira-worker does not name jaira-dispatcher/%s", rel)
		}
		if _, err := File("jaira-dispatcher", rel); err != nil {
			t.Errorf("jaira-dispatcher/%s does not ship: %v", rel, err)
		}
	}
}

// A ticket on another board runs through that board's lanes only if the
// roles that carry it say where its board comes from: the teamlead reads
// jaira boards before it creates one, and the dispatcher and the worker list
// with the ticket's --board, since next and list show today's board.
func TestRolesWorkTheTicketsBoard(t *testing.T) {
	for role, want := range map[string][]string{
		"jaira-teamlead":   {"jaira boards", "--board <name>", "do not guess"},
		"jaira-dispatcher": {"jaira next --per-lane --board <board> --json", "`board` in `jaira show <id>\n--json`"},
		"jaira-worker":     {"`board` in that payload", "`--board <board>`"},
	} {
		b, err := File(role, skillFile)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !strings.Contains(string(b), w) {
				t.Errorf("%s does not say %q", role, w)
			}
		}
	}
}

// The Discuss chat brings its decision back: a note, a move back that jaira
// takes for a ticket that already has its outcome, and a line to the session
// that opened it. A move line carrying --what/--why/--resolves is refused for
// such a ticket (outcome_not_yours), even with --force.
func TestSpawnDiscussReturnsItsDecision(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	// --back names the lane the work is done in on the ticket's board (a
	// video board has no in-progress); without it the move goes to in-progress.
	for _, c := range []struct {
		flags []string
		lane  string
	}{{nil, "in-progress"}, {[]string{"--back", "script"}, "script"}} {
		typed := filepath.Join(t.TempDir(), "typed")
		stub := filepath.Join(t.TempDir(), "herdr")
		script := `#!/usr/bin/env bash
case "$1 $2" in
  "tab create") echo '{"result":{"root_pane":{"pane_id":"p1"}}}' ;;
  "pane get")   echo '{"result":{"pane":{"agent":"claude","agent_status":"idle","tab_id":"t1"}}}' ;;
  "pane send-text") printf '%s\n' "$4" >> "` + typed + `" ;;
esac
`
		if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")
		sock := fakeSocket(t)
		args := append([]string{spawn, "--no-worktree", "--parent", "uds:" + sock}, c.flags...)
		cmd := exec.Command(bash, append(args, "ab12cd", "AB12CD", "discuss")...)
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "HERDR_ENV=1", "HERDR_BIN_PATH="+stub, "HERDR_WORKSPACE_ID=", "PATH="+jairaPath(t))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("spawn.sh discuss: %v\n%s", err, out)
		}
		got, err := os.ReadFile(typed)
		if err != nil {
			t.Fatal(err)
		}
		line := chatRequest(t, string(got))
		for _, want := range []string{
			`jaira note AB12CD "decision: `,
			"jaira set AB12CD question=",
			"jaira move AB12CD --to " + c.lane + " (",
			"SendMessage an uds:" + sock,
		} {
			if !strings.Contains(line, want) {
				t.Errorf("discuss prompt lacks %q:\n%s", want, line)
			}
		}
		at := strings.Index(line, "jaira move ")
		if at < 0 {
			t.Fatalf("discuss prompt has no move back:\n%s", line)
		}
		if move, _, _ := strings.Cut(line[at:], "("); strings.Contains(move, "--what") || strings.Contains(move, "--force") {
			t.Errorf("the move back must be a bare move, jaira refuses outcome flags on a ticket with an outcome: %q", move)
		}
	}
}

// TestSpawnChatRemovesTheCopyItWasHanded: the cockpit pulled the ticket into
// the main checkout for this chat (DF46B9) and only the chat knows when it
// wrote its last line, so --copy makes removing it the chat's last step,
// quoted for the shell; without --copy no chat is told to remove anything.
func TestSpawnChatRemovesTheCopyItWasHanded(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")
	const copy = "/repo/.jaira/tickets/01AB12CD it's.md"
	for _, lane := range []string{"explain", "discuss"} {
		for _, with := range []bool{true, false} {
			typed := filepath.Join(t.TempDir(), "typed")
			stub := filepath.Join(t.TempDir(), "herdr")
			script := `#!/usr/bin/env bash
case "$1 $2" in
  "tab create") echo '{"result":{"root_pane":{"pane_id":"p1"}}}' ;;
  "pane get")   echo '{"result":{"pane":{"agent":"claude","agent_status":"idle","tab_id":"t1"}}}' ;;
  "pane send-text") printf '%s\n' "$4" >> "` + typed + `" ;;
esac
`
			if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			args := []string{spawn, "--no-worktree"}
			if with {
				args = append(args, "--copy", copy)
			}
			cmd := exec.Command(bash, append(args, "ab12cd", "AB12CD", lane)...)
			cmd.Dir = t.TempDir()
			cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "HERDR_ENV=1", "HERDR_BIN_PATH="+stub, "HERDR_WORKSPACE_ID=", "PATH="+jairaPath(t))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("spawn.sh %s: %v\n%s", lane, err, out)
			}
			got, err := os.ReadFile(typed)
			if err != nil {
				t.Fatal(err)
			}
			line := chatRequest(t, string(got))
			want := `git clean -fqx -- /repo/.jaira/tickets/01AB12CD\ it\'s.md - `
			if with && !strings.Contains(line, "Als allerletzten Schritt") {
				t.Errorf("%s with --copy: no last step that removes the copy:\n%s", lane, line)
			}
			if with && !strings.Contains(line, want) {
				t.Errorf("%s with --copy: lacks %q:\n%s", lane, want, line)
			}
			if !with && strings.Contains(line, "git clean") {
				t.Errorf("%s without --copy: told to remove a copy:\n%s", lane, line)
			}
		}
	}
}

// fakeSocket stands in for a session's messaging socket. spawn.sh asks only
// that the address exists, so a plain file does.
func fakeSocket(t *testing.T) string {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "77.sock")
	if err := os.WriteFile(sock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return sock
}

// sessionRegistry writes a Claude Code config directory whose session
// registry holds one running session by that name, and returns the directory
// and the session's socket.
func sessionRegistry(t *testing.T, name string) (config, sock string) {
	t.Helper()
	config = t.TempDir()
	sock = fakeSocket(t)
	if err := os.MkdirAll(filepath.Join(config, "sessions"), 0o755); err != nil {
		t.Fatal(err)
	}
	entry := `{"pid":77,"name":"` + name + `","messagingSocketPath":"` + filepath.ToSlash(sock) + `"}`
	if err := os.WriteFile(filepath.Join(config, "sessions", "77.json"), []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}
	return config, filepath.ToSlash(sock)
}

// A worker reports to the session that started it, and finds it by itself:
// without --parent, spawn.sh passes on the caller's own messaging socket. A
// --parent that names no running session — a name from before the
// teamlead restarted — stops the spawn before a tab exists, instead of a
// worker that later reports to nobody (7V1XPB).
func TestSpawnParentIsTheCallerAndAnUnknownOneStops(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	calls := filepath.Join(t.TempDir(), "calls")
	stub := filepath.Join(t.TempDir(), "herdr")
	script := `#!/usr/bin/env bash
echo "$1 $2" >> "` + calls + `"
case "$1 $2" in
  "tab create") echo '{"result":{"root_pane":{"pane_id":"p1"}}}' ;;
  "pane get")   echo '{"result":{"pane":{"agent":"claude","agent_status":"idle","tab_id":"t1"}}}' ;;
  "pane send-text") printf '%s\n' "$4" >> "` + calls + `" ;;
esac
`
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")
	config, _ := sessionRegistry(t, "lead")
	own := filepath.ToSlash(fakeSocket(t))
	run := func(args ...string) (string, error) {
		_ = os.Remove(calls)
		cmd := exec.Command(bash, append([]string{spawn, "--no-worktree"}, args...)...)
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "HERDR_ENV=1", "HERDR_BIN_PATH="+stub, "HERDR_WORKSPACE_ID=", "PATH="+path,
			"CLAUDE_CONFIG_DIR="+config, "CLAUDE_CODE_MESSAGING_SOCKET="+own)
		out, err := cmd.CombinedOutput()
		got, _ := os.ReadFile(calls)
		return string(out) + string(got), err
	}

	for _, lane := range []string{"worker", "dispatch"} {
		out, err := run("ab12cd", "ab12cd", lane)
		if err != nil {
			t.Fatalf("spawn.sh %s without --parent: %v\n%s", lane, err, out)
		}
		if !strings.Contains(out, " ab12cd --parent uds:"+own+" - every question goes to uds:"+own+" by SendMessage, never by AskUserQuestion\n") {
			t.Errorf("spawn.sh %s without --parent did not pass the caller's socket:\n%s", lane, out)
		}
	}
	// A lane that takes no parent gets none, and --no-parent — what the
	// cockpit passes when its session has no socket, so the worker asks in
	// its own tab — none either.
	if out, err := run("ab12cd", "ab12cd", "review"); err != nil || strings.Contains(out, "--parent") {
		t.Errorf("spawn.sh review: %v\n%s", err, out)
	}
	// The pr lane takes a parent only when it is given one: the cockpit
	// passes its own session after Accept, and the role reports there.
	if out, err := run("ab12cd", "ab12cd", "pr"); err != nil || !strings.Contains(out, "/jaira-role-pr ab12cd --by-person\n") {
		t.Errorf("spawn.sh pr without --parent: %v\n%s", err, out)
	}
	if out, err := run("--parent", "uds:"+own, "ab12cd", "ab12cd", "pr"); err != nil || !strings.Contains(out, "/jaira-role-pr ab12cd --by-person --parent uds:"+own+"\n") {
		t.Errorf("spawn.sh --parent pr: %v\n%s", err, out)
	}
	if out, err := run("--no-parent", "ab12cd", "ab12cd", "worker"); err != nil || !strings.Contains(out, "/jaira-worker ab12cd\n") {
		t.Errorf("spawn.sh --no-parent worker: %v\n%s", err, out)
	}

	for _, parent := range []string{"lead-9f", "uds:" + filepath.ToSlash(filepath.Join(t.TempDir(), "gone.sock"))} {
		out, err := run("--parent", parent, "ab12cd", "ab12cd", "worker")
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 2 {
			t.Errorf("--parent %s: want exit 2, got %v\n%s", parent, err, out)
		}
		if strings.Contains(out, "tab create") {
			t.Errorf("--parent %s: a tab was made before the parent was refused:\n%s", parent, out)
		}
		if !strings.Contains(out, "--parent "+parent+": no ") {
			t.Errorf("--parent %s: the refusal does not name it:\n%s", parent, out)
		}
	}
}

// spawn.sh types the role into the tab it opened; "worker" must start
// /jaira-worker and "dispatch" /jaira-dispatcher, --parent carried along.
// Herdr is replaced by a stub that answers the three calls the script reads
// and records what was typed — no tab is opened anywhere.
func TestSpawnTypesTheRoleForItsLaneName(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	typed := filepath.Join(t.TempDir(), "typed")
	stub := filepath.Join(t.TempDir(), "herdr")
	script := `#!/usr/bin/env bash
case "$1 $2" in
  "tab create") echo '{"result":{"root_pane":{"pane_id":"p1"}}}' ;;
  "pane get")   echo '{"result":{"pane":{"agent":"claude","agent_status":"idle","tab_id":"t1"}}}' ;;
  "pane send-text") printf '%s\n' "$4" >> "` + typed + `" ;;
esac
`
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")
	// "lead" is a name, and the worker gets the address it stands for.
	config, sock := sessionRegistry(t, "lead")
	for lane, want := range map[string]string{
		"worker":   "/jaira-worker ab12cd --parent uds:" + sock + " - every question goes to uds:" + sock + " by SendMessage, never by AskUserQuestion",
		"dispatch": "/jaira-dispatcher ab12cd --parent uds:" + sock + " - every question goes to uds:" + sock + " by SendMessage, never by AskUserQuestion",
		"review":   "/jaira-role-lane ab12cd review",
		// A person's chats, which the cockpit mod opens: a plain request,
		// never a role, so the tab answers and never works the ticket.
		"explain": "Erklaere mir in einfachen Worten das Review zu Ticket ab12cd …",
		"discuss": "Ticket ab12cd wartet auf eine Entscheidung von mir …",
		// The cockpit's Accept, a person's press: the flag is what lets
		// jaira-role-pr open the pull request instead of handing it back;
		// the parent is where its stops and report go.
		"pr": "/jaira-role-pr ab12cd --by-person --parent uds:" + sock,
	} {
		_ = os.Remove(typed)
		cmd := exec.Command(bash, spawn, "--no-worktree", "--parent", "lead", "ab12cd", "ab12cd", lane)
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "HERDR_ENV=1", "HERDR_BIN_PATH="+stub, "HERDR_WORKSPACE_ID=", "PATH="+path, "CLAUDE_CONFIG_DIR="+config)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("spawn.sh %s: %v\n%s", lane, err, out)
		}
		got, err := os.ReadFile(typed)
		if err != nil {
			t.Fatal(err)
		}
		line := strings.TrimSpace(string(got))
		if prefix, ok := strings.CutSuffix(want, " …"); ok {
			line = chatRequest(t, line)
			if !strings.HasPrefix(line, prefix) || strings.HasPrefix(line, "/") {
				t.Errorf("lane %s typed %q, want a plain request starting %q", lane, line, prefix)
			}
		} else if line != want {
			t.Errorf("lane %s typed %q, want %q", lane, line, want)
		}
	}
}

// A pull request shows each ticket's file as the branch last committed it,
// and the lanes after the last code commit commit nothing: jaira-role-pr files
// the finished tickets away before it pushes, by handle, and describes every
// ticket the branch's commits name (GPFA7B, after PRs #62 and #63 showed
// their tickets in critique).
func TestPRFilesTheTicketsAwayBeforeThePush(t *testing.T) {
	body, err := File("jaira-role-pr", "SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.Contains(text, "jaira fetch\njaira logbook <ID>") || strings.Contains(text, "jaira pull <ID>") {
		t.Error("jaira-role-pr must run jaira fetch right before jaira logbook <ID>, and no jaira pull: the logbook writes the file from the ref (CFN1YW), and the last move may be from another machine")
	}
	file := strings.Index(text, "jaira logbook <ID>")
	commit := strings.Index(text, `chore(<ID>): file the ticket away`)
	push := strings.Index(text, "## Push the branch")
	if file < 0 || commit < 0 || push < 0 || file > push || commit > push {
		t.Errorf("jaira-role-pr must run jaira logbook <ID> and commit chore(<ID>): file the ticket away before ## Push the branch (at %d, %d, %d)", file, commit, push)
	}
	_, before, _ := strings.Cut(text, "## Before you push anything")
	before, _, _ = strings.Cut(before, "\n## ")
	if strings.Contains(text, "leave that file alone") || !strings.Contains(strings.Join(strings.Fields(before), " "), "**File the finished tickets away** below commits the final state") {
		t.Error("jaira-role-pr's 'Before you push anything' must point at the logbook step for the ticket's final state")
	}
	if strings.Contains(text, "git add .jaira/") || !strings.Contains(text, `git add -A -- ':(glob).jaira/**/*<ID>-*.md'`) {
		t.Error("jaira-role-pr must stage the filed ticket by its own path, never .jaira/ whole")
	}
	if !strings.Contains(text, "git log --format=%s <that remote>/<its default branch>..HEAD") || strings.Index(text, "## Which repository it goes to") > file || !strings.Contains(text, "**Every ticket on the branch**") {
		t.Error("jaira-role-pr must read every ticket the branch's commits name, against the target's default branch settled before it, and describe each of them")
	}
}

// The cockpit's chats start on the chat-model setting and get the part of the
// ticket they need typed in, instead of reading the whole of it; every other
// lane starts plain claude as before. jaira and Herdr are stubs: jaira answers
// the two calls spawn.sh makes and hands 'json get' to the real one, Herdr
// records what it is asked to run and type. What goes into the brief is
// TestTicketBriefCarriesTheNewestNotes in internal/cli.
func TestSpawnChatsStartOnTheChatModelWithTheirBrief(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	ran := filepath.Join(t.TempDir(), "ran")
	typed := filepath.Join(t.TempDir(), "typed")
	model := filepath.Join(t.TempDir(), "model")
	herdr := `#!/usr/bin/env bash
case "$1 $2" in
  "tab create") echo '{"result":{"root_pane":{"pane_id":"p1"}}}' ;;
  "pane get")   echo '{"result":{"pane":{"agent":"claude","agent_status":"idle","tab_id":"t1"}}}' ;;
  "pane run")   printf '%s\n' "$4" > "` + ran + `" ;;
  "pane send-text") printf '%s\n' "$4" > "` + typed + `" ;;
esac
`
	long := "explain: " + strings.Repeat("a finding that goes on ", 200) + "END"
	brief := `{"id":"AB12CD","title":"T","goal":"G","question":"Q?","review":{"verdict":"V","gaps":"a gap"},` +
		`"notes_last":["- **2026-10-02 10:00 · A** — second note\n  goes on","- **2026-10-05 10:00 · A** — fifth note","` + long + `"],"notes_total":5}`
	real := strings.SplitN(path, string(os.PathListSeparator), 2)[0]
	jaira := `#!/usr/bin/env bash
case "$*" in
  "json "*) exec "` + filepath.Join(real, "jaira") + `" "$@" ;;
  "-C "*" roles list --json") printf '{"chat_model": "%s"}\n' "$(cat "` + model + `")" ;;
  *" show AB12CD --brief --json") cat <<'JSON'
` + brief + `
JSON
  ;;
  *) exit 1 ;;
esac
`
	for name, script := range map[string]string{"herdr": herdr, "jaira": jaira} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")
	run := func(lane, chatModel string) (start, prompt string) {
		t.Helper()
		if err := os.WriteFile(model, []byte(chatModel), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := spawnOn(bash, "Linux", spawn, "--no-worktree", "ab12cd", "AB12CD", lane)
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "HERDR_ENV=1", "HERDR_BIN_PATH="+filepath.Join(bin, "herdr"),
			"HERDR_WORKSPACE_ID=", "PATH="+bin+string(os.PathListSeparator)+path)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("spawn.sh %s: %v\n%s", lane, err, out)
		}
		r, _ := os.ReadFile(ran)
		p, _ := os.ReadFile(typed)
		return strings.TrimSpace(string(r)), strings.TrimSpace(string(p))
	}

	for _, lane := range []string{"explain", "discuss"} {
		start, typedLine := run(lane, "sonnet")
		prompt := chatRequest(t, typedLine)
		// As spawn.sh spells it, slashes kept: filepath.Dir would turn them
		// on Windows, where Git Bash prints /tmp/... too.
		file := strings.TrimSuffix(strings.TrimPrefix(typedLine, chatLead), chatTail)
		dir := file[:max(strings.LastIndex(file, "/"), 0)]
		// A Read rule on the folder, never --add-dir: since Claude Code 2.1
		// an added directory stops the tab at a trust dialog.
		//wintrap:ok a permission rule on a shell line, slashes as spawn.sh writes it
		if !strings.HasSuffix(start, "&& claude --model 'sonnet' '--allowedTools=Read(/"+dir+"/**)'") {
			t.Errorf("%s started %q, want claude --model 'sonnet' '--allowedTools=Read(/%s/**)'", lane, start, dir)
		}
		// Typed, a long request loses its middle (42C3RZ): the brief's
		// longest note alone runs past 4000 characters, and all of it
		// reaches the file while the tab gets one short line: the lead, the
		// path and the tail. The path is the temp folder's, which on macOS
		// alone runs past 130 characters (/private/var/folders/...).
		if len(typedLine) > len(chatLead)+len(file)+len(chatTail) || len(typedLine)-len(file) > 120 {
			t.Errorf("%s typed %d characters into the tab, want one short line: %q", lane, len(typedLine), typedLine)
		}
		if !strings.Contains(prompt, long) || len(prompt) < 4000 {
			t.Errorf("%s request in the file lost part of the brief (%d characters)", lane, len(prompt))
		}
		for _, want := range []string{`"verdict":"V"`, `"gaps":"a gap"`, `"question":"Q?"`,
			"second note\n  goes on", "fifth note", `"notes_total":5`} {
			if !strings.Contains(prompt, strings.ReplaceAll(want, "\n", `\n`)) {
				t.Errorf("%s prompt lacks %q:\n%s", lane, want, prompt)
			}
		}
		for _, not := range []string{"(jaira show"} {
			if strings.Contains(prompt, not) {
				t.Errorf("%s prompt carries %q, which it does not need:\n%s", lane, not, prompt)
			}
		}
		if strings.Contains(typedLine, "\n") {
			t.Errorf("%s typed line spans lines; a newline typed into the tab sends it early:\n%s", lane, typedLine)
		}
	}
	if start, _ := run("explain", ""); !strings.Contains(start, "&& claude '--allowedTools=Read(") {
		t.Errorf("no chat-model: started %q, want plain claude, the account default", start)
	}
	if start, _ := run("explain", "x'; rm -rf ~; '"); !strings.Contains(start, "&& claude '--allowedTools=Read(") {
		t.Errorf("a chat-model that is no model name reached the command line: %q", start)
	}
	if start, prompt := run("review", "sonnet"); !strings.HasSuffix(start, "&& claude") || prompt != "/jaira-role-lane AB12CD review" {
		t.Errorf("a lane must keep plain claude and its role: started %q, typed %q", start, prompt)
	}
}

// Herdr App sets no HERDR_ENV and has no herdr binary: inside it, spawn.sh
// goes through herdr-hc.sh to hc. The worker's terminal has to open as a tab
// of the caller's space (its herdr.space label), outlive the caller and leave
// the caller's prompt alone, and the lane is typed once, Enter included.
func TestSpawnOpensItsTabThroughHerdrApp(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	calls := filepath.Join(t.TempDir(), "calls")
	hc := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "` + calls + `"
case "$1" in
  run) echo '{"address":"t9","state":"live"}' ;;
  get) echo '{"address":"'"$2"'","labels":{"herdr.space":"sp1","herdr.tab":"tb1"},"status":{"app":"claude-code","state":"idle"}}' ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "hc"), []byte(hc), 0o755); err != nil {
		t.Fatal(err)
	}
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")
	cmd := spawnOn(bash, "Linux", spawn, "--no-worktree", "--no-parent", "ab12cd", "AB12CD", "review")
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "HERDR_ENV=", "HERDR_BIN_PATH=", "HERDR_WORKSPACE_ID=",
		"HC_TERMINAL_ID=t1", "HC_BIN=", "JAIRA_HC_TIMEOUT=60", "PATH="+bin+string(os.PathListSeparator)+path)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("spawn.sh in Herdr App: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "t9" {
		t.Errorf("spawn.sh printed %q, want the terminal t9", got)
	}
	b, _ := os.ReadFile(calls)
	log := string(b)
	for _, want := range []string{"--outlive-parent", "--no-notify", "--label jaira.tab=AB12CD/review",
		"--label herdr.space=sp1", "send t9 /jaira-role-lane AB12CD review\n"} {
		if !strings.Contains(log, want) {
			t.Errorf("hc was not called with %q:\n%s", want, log)
		}
	}
	if strings.Contains(log, "keys t9") {
		t.Errorf("hc send presses Enter itself, a second one was sent:\n%s", log)
	}

	// WSLENV exports HERDR_ENV, empty, into every WSL shell: a script that
	// assigns it hands the old Herdr's path to every script it starts, and
	// run-lane.sh's spawn.sh then called a herdr that is not there (WRMREF).
	assign := regexp.MustCompile(`(?m)^[^#]*\bHERDR_ENV=`)
	for _, name := range []string{"spawn.sh", "run-lane.sh", "reap.sh"} {
		b, err := os.ReadFile(filepath.Join(dir, "jaira-dispatcher", "scripts", name))
		if err != nil {
			t.Fatal(err)
		}
		if m := assign.Find(b); m != nil {
			t.Errorf("%s assigns HERDR_ENV: %q", name, m)
		}
	}
}

// Herdr App's agent list shows a terminal by its hc name alone: without one
// every tab reads 'Claude Code' (MHCEN8). herdr-hc.sh names it <role>-<id>
// from the label, in what hc accepts (1-32 of a-z 0-9 - _); a name a live
// terminal holds gets -2, -3 ... and at the end no name, never no tab.
func TestHerdrHcNamesTheTabAfterItsLabel(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "jaira-dispatcher", "scripts", "herdr-hc.sh")
	long := strings.Repeat("x", 40)
	for _, c := range []struct {
		name, label, taken string
		want               []string // the --name of every hc run, in order; "" for none
		fail               bool
	}{
		{"worker", "8TT890/worker", "", []string{"worker-8tt890"}, false},
		{"pr", "WATJDQ/pr", "", []string{"pr-watjdq"}, false},
		{"review", "AB12CD/review", "", []string{"review-ab12cd"}, false},
		// tr works on bytes: the two of ü are two dashes.
		{"odd characters", "AB12CD/Crit ique.ü", "", []string{"crit-ique----ab12cd"}, false},
		{"no slash", "Explain", "", []string{"explain"}, false},
		{"too long", "AB12CD/" + long, "", []string{long[:32]}, false},
		{"no label", "", "", []string{""}, false},
		{"taken once", "AB12CD/worker", "worker-ab12cd", []string{"worker-ab12cd", "worker-ab12cd-2"}, false},
		{"taken twice", "AB12CD/worker", "worker-ab12cd worker-ab12cd-2", []string{"worker-ab12cd", "worker-ab12cd-2", "worker-ab12cd-3"}, false},
		{"long and taken", "AB12CD/" + long, long[:32], []string{long[:32], long[:30] + "-2"}, false},
		{"all taken", "AB12CD/worker", "*", []string{"worker-ab12cd", "worker-ab12cd-2", "worker-ab12cd-3", "worker-ab12cd-4",
			"worker-ab12cd-5", "worker-ab12cd-6", "worker-ab12cd-7", "worker-ab12cd-8", "worker-ab12cd-9", ""}, false},
		{"other refusal", "AB12CD/worker", "!", []string{"worker-ab12cd"}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := t.TempDir()
			calls := filepath.Join(t.TempDir(), "calls")
			// taken: names a live terminal holds; * every name; ! a refusal
			// that is not about the name. Like hc, refusals go to stderr.
			hc := `#!/usr/bin/env bash
taken='` + c.taken + `'
if [ "$1" = run ]; then
  n=""; while [ $# -gt 0 ]; do [ "$1" = --name ] && n="$2"; shift; done
  printf '%s\n' "$n" >> "` + calls + `"
  if [ "$taken" = '!' ]; then echo '{"error":{"kind":"bad_cwd"}}' >&2; exit 1; fi
  if [ -n "$n" ] && { [ "$taken" = '*' ] || [[ " $taken " == *" $n "* ]]; }; then
    echo '{"error":{"kind":"name_taken"}}' >&2; exit 1
  fi
  echo '{"address":"t9","state":"live"}'
fi
`
			if err := os.WriteFile(filepath.Join(bin, "hc"), []byte(hc), 0o755); err != nil {
				t.Fatal(err)
			}
			args := []string{script, "tab", "create", "--cwd", t.TempDir()}
			if c.label != "" {
				args = append(args, "--label", c.label)
			}
			// 60: this hc always answers, and ten calls of it took a slow Windows runner
			// past the 5 s of the default (4DRBA8).
			cmd := exec.Command(bash, args...)
			cmd.Env = append(os.Environ(), "HC_TERMINAL_ID=", "HC_BIN=", "JAIRA_HC_TIMEOUT=60", "PATH="+bin+string(os.PathListSeparator)+path)
			out, err := cmd.Output()
			if c.fail != (err != nil) {
				t.Fatalf("herdr-hc.sh tab create: err %v, want failure %v\n%s", err, c.fail, out)
			}
			if !c.fail && !strings.Contains(string(out), `"pane_id":"t9"`) {
				t.Errorf("no tab came back: %s", out)
			}
			b, _ := os.ReadFile(calls)
			got := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
			if !slices.Equal(got, c.want) {
				t.Errorf("hc run --name: got %q, want %q", got, c.want)
			}
		})
	}
}

// herdr-hc.sh asks every terminal hc ls names for its label. One that does not
// answer 'hc get' may be a live worker's: left out of a list that exits 0, its
// tab reads as closed, and Give back starts a second worker beside it (8NWE4P).
// The list then still comes out, but with exit 3 and the mute terminal on
// stderr, which every caller already reads as a failed list. A terminal hc
// reports not_found was removed since hc ls: closed, left out, exit 0.
func TestHerdrHcTabListSaysWhichTerminalDidNotAnswer(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "jaira-dispatcher", "scripts", "herdr-hc.sh")
	for _, c := range []struct {
		name, live, mute, gone, hang string
		lsHangs                      bool
		listed                       []string // tab ids on stdout, in order
	}{
		{"all answer", "t1 t2", "", "", "", false, []string{"t1", "t2"}},
		{"none live", "", "", "", "", false, nil},
		{"one mute", "t1 t2 t3", "t2", "", "", false, []string{"t1", "t3"}},
		{"first mute", "t1 t2", "t1", "", "", false, []string{"t2"}},
		{"all mute", "t1 t2", "t1 t2", "", "", false, nil},
		{"removed since ls", "t1 t2", "", "t2", "", false, []string{"t1"}},
		{"removed and mute", "t1 t2 t3", "t3", "t1", "", false, []string{"t2"}},
		// QNB5S4: an hc get that never returns counts as mute once
		// JAIRA_HC_TIMEOUT runs out; it hung the list and every caller before.
		// What the budget leaves after a hang decides whether the terminals
		// after it are still asked: each one either lands in the list or is
		// named as mute. Every caller drops a list that exits 3 anyway.
		{"one hangs", "t1 t2 t3", "", "", "t2", false, []string{"t1", "t3"}},
		{"all hang", "t1 t2", "", "", "t1 t2", false, nil},
		{"hangs and mute", "t1 t2 t3", "t1", "", "t3", false, []string{"t2"}},
		// The budget is the whole list's: five mute terminals at a deadline
		// each took the cockpit's 15 s again.
		{"five hang", "t1 t2 t3 t4 t5 t6", "", "", "t1 t2 t3 t4 t5", false, []string{"t6"}},
		{"ls hangs", "t1", "", "", "", true, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := t.TempDir()
			hc := `#!/usr/bin/env bash
live='` + c.live + `'; mute='` + c.mute + `'; gone='` + c.gone + `'; hang='` + c.hang + `'
# sleep without exec: what hc leaves behind must not hold the caller's pipes.
if [ "$1" = ls ]; then
  ` + map[bool]string{true: "sleep 20", false: ":"}[c.lsHangs] + `
  sep=""; printf '['; for a in $live; do printf '%s{"address":"%s"}' "$sep" "$a"; sep=","; done; printf ']\n'
elif [ "$1" = get ]; then
  if [[ " $mute " == *" $2 "* ]]; then echo '{"error":{"kind":"timeout"}}' >&2; exit 1; fi
  if [[ " $gone " == *" $2 "* ]]; then echo '{"error":{"kind":"not_found"}}' >&2; exit 3; fi
  if [[ " $hang " == *" $2 "* ]]; then sleep 20; fi
  printf '{"address":"%s","labels":{"jaira.tab":"AB12CD/worker"},"status":{"state":"idle"}}\n' "$2"
fi
`
			if err := os.WriteFile(filepath.Join(bin, "hc"), []byte(hc), 0o755); err != nil {
				t.Fatal(err)
			}
			// Only a hang has to run into the budget. Where every hc answers,
			// 2 s were too few for a slow Windows runner's process starts, and
			// a terminal that would have answered was no longer asked.
			hangs := c.lsHangs || c.hang != ""
			timeout := "60"
			if hangs {
				timeout = "3" // hc ls still has to answer in it
			}
			cmd := exec.Command(bash, script, "tab", "list")
			cmd.Env = append(os.Environ(), "HC_TERMINAL_ID=", "HC_BIN=", "JAIRA_HC_TIMEOUT="+timeout, "PATH="+bin+string(os.PathListSeparator)+path)
			if c.lsHangs {
				// QM2BFC: on a full machine the script ended its watchdog between
				// the KILL and the message, and failed with 137 and not a word.
				// The pause makes that moment long; bash reads BASH_ENV first.
				env := filepath.Join(bin, "slow-kill.sh")
				slow := `kill() { builtin kill "$@" || return; [ "$1" != -KILL ] || sleep 1; }`
				if err := os.WriteFile(env, []byte(slow+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				cmd.Env = append(cmd.Env, "BASH_ENV="+env)
			}
			var stderr strings.Builder
			cmd.Stderr = &stderr
			start := time.Now()
			out, err := cmd.Output()
			if took := time.Since(start); hangs && took > 12*time.Second { // a deadline each: 15 s for five
				t.Errorf("tab list took %s of a 3 s budget: a hung hc was not cut off", took)
			}
			code := 0
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if c.lsHangs {
				if code == 0 || !strings.Contains(stderr.String(), "hc ls gave no answer") {
					t.Fatalf("a hung hc ls: exit %d, stderr %q", code, stderr.String())
				}
				return
			}
			mute := strings.Fields(c.mute + " " + c.hang)
			if want := map[bool]int{false: 0, true: 3}[len(mute) > 0]; code != want {
				t.Fatalf("exit %d, want %d\nstdout %s\nstderr %s", code, want, out, stderr.String())
			}
			var got struct {
				Result struct {
					Tabs []struct {
						TabID string `json:"tab_id"`
						Label string `json:"label"`
					} `json:"tabs"`
				} `json:"result"`
			}
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatalf("stdout is not the tab list: %v\n%s", err, out)
			}
			var ids []string
			for _, tab := range got.Result.Tabs {
				ids = append(ids, tab.TabID)
				if tab.Label != "AB12CD/worker" {
					t.Errorf("tab %s: label %q", tab.TabID, tab.Label)
				}
			}
			if c.hang == "" && !slices.Equal(ids, c.listed) {
				t.Errorf("listed %q, want %q", ids, c.listed)
			}
			if c.hang != "" {
				for _, id := range ids {
					if !slices.Contains(c.listed, id) {
						t.Errorf("listed %s, which never answers: %q", id, ids)
					}
				}
				for _, want := range c.listed {
					if !slices.Contains(ids, want) && !strings.Contains(stderr.String(), " "+want) {
						t.Errorf("%s is neither listed nor named as mute: %q, stderr %q", want, ids, stderr.String())
					}
				}
			}
			for _, m := range mute {
				if !strings.Contains(stderr.String(), " "+m) {
					t.Errorf("stderr does not name %s: %q", m, stderr.String())
				}
			}
			if len(mute) == 0 && stderr.Len() > 0 {
				t.Errorf("stderr on a complete list: %q", stderr.String())
			}
		})
	}
}

// Every herdr-hc.sh call ends within JAIRA_HC_TIMEOUT when hc does not answer:
// pane get, tab get, tab close, send and keys called hc without a limit, and
// reap.sh and close-tab.sh hung with them (1YAR2C). An hc cut off may have done
// its work already, so the one that types or opens a tab is asked once only.
func TestHerdrHcCutsOffAnHcThatDoesNotAnswer(t *testing.T) {
	t.Parallel()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "jaira-dispatcher", "scripts", "herdr-hc.sh")
	for _, c := range []struct {
		name, hang string // hang: the hc commands that never return
		args       []string
		said       string
		once       bool // the hanging command changes something
		ok         bool // the call works all the same
	}{
		{name: "tab create", hang: "run", args: []string{"tab", "create", "--label", "AB12CD/worker"}, said: "hc run gave no answer", once: true},
		// The refusal is out, then hc hangs: still no second run.
		{name: "tab create, name taken", hang: "run-taken", args: []string{"tab", "create", "--label", "AB12CD/worker"}, said: "hc run gave no answer", once: true},
		// The caller's own terminal is mute: the tab opens, without the space.
		{name: "tab create, label", hang: "get", args: []string{"tab", "create", "--label", "AB12CD/worker"}, said: "hc get gave no answer", ok: true},
		{name: "tab get", hang: "get", args: []string{"tab", "get", "t1"}, said: "hc get gave no answer"},
		{name: "tab close, kill and rm", hang: "kill rm", args: []string{"tab", "close", "t1"}, said: "herdr-hc.sh: hc rm "},
		{name: "tab close, rm", hang: "rm", args: []string{"tab", "close", "t1"}, said: "hc rm gave no answer"},
		{name: "pane get", hang: "get", args: []string{"pane", "get", "t1"}, said: "hc get gave no answer"},
		{name: "pane read", hang: "read", args: []string{"pane", "read", "t1", "--lines", "5"}, said: "hc read gave no answer"},
		{name: "pane run", hang: "send", args: []string{"pane", "run", "t1", "x"}, said: "hc send gave no answer", once: true},
		{name: "pane send-text", hang: "send", args: []string{"pane", "send-text", "t1", "x"}, said: "hc send gave no answer", once: true},
		{name: "pane send-keys", hang: "keys", args: []string{"pane", "send-keys", "t1", "esc"}, said: "hc keys gave no answer", once: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			bin := t.TempDir()
			calls := filepath.Join(bin, "calls")
			hc := `#!/usr/bin/env bash
printf '%s\n' "$1" >> '` + calls + `'
hang=' ` + c.hang + ` '
if [ "$1" = run ] && [[ "$hang" == *" run-taken "* ]]; then echo '{"error":{"kind":"name_taken"}}' >&2; sleep 24; fi
if [[ "$hang" == *" $1 "* ]]; then sleep 24; fi
echo '{"address":"t9","labels":{},"status":{"state":"idle"}}'
`
			if err := os.WriteFile(filepath.Join(bin, "hc"), []byte(hc), 0o755); err != nil {
				t.Fatal(err)
			}
			const timeout = 8
			// Without the limit the script waits for hc's 24 s and works.
			cmd := exec.Command(bash, append([]string{script}, c.args...)...)
			cmd.Env = append(os.Environ(), "HC_TERMINAL_ID=t1", "JAIRA_HERDR_SPACE=", "HC_BIN=", "JAIRA_HC_TIMEOUT="+strconv.Itoa(timeout), "PATH="+bin+string(os.PathListSeparator)+path)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			start := time.Now()
			out, err := cmd.Output()
			// secs+1 is the promise; the rest is for a full machine's process starts.
			if took := time.Since(start); took > (timeout+8)*time.Second {
				t.Errorf("took %s of a %d s budget", took, timeout)
			}
			if c.ok != (err == nil) {
				t.Errorf("err %v, want success %v\nstdout %s\nstderr %s", err, c.ok, out, stderr.String())
			}
			if !strings.Contains(stderr.String(), c.said) {
				t.Errorf("stderr %q does not say %q", stderr.String(), c.said)
			}
			if strings.Contains(stderr.String(), "Killed") {
				t.Errorf("bash's own word on the killed hc is on stderr: %q", stderr.String())
			}
			if c.once {
				b, _ := os.ReadFile(calls)
				if want := strings.TrimSuffix(c.hang, "-taken"); strings.Count(string(b), want+"\n") != 1 {
					t.Errorf("hc %s was not asked exactly once:\n%s", want, b)
				}
				if !strings.Contains(stderr.String(), "may have worked all the same") {
					t.Errorf("stderr does not say that it may have worked: %q", stderr.String())
				}
			}
		})
	}
}

// What hc says last reaches the caller: worker.go reads not_found from 'tab
// close' as a closed tab, and lost it reads as a failure. Two things lost it on
// a full machine. An EXIT trap set around an hc call: the watchdog, ended early,
// ran it too and removed the file the word was in. No delay makes that moment
// longer, so the trap itself is looked for, through BASH_ENV. And a pause
// between two tries that ate the budget. An hc that fails without a word, as with a full TMPDIR, is named (1YAR2C).
func TestHerdrHcPassesOnWhatHcSaidLast(t *testing.T) {
	t.Parallel()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	script := filepath.Join("builtin", "jaira-dispatcher", "scripts", "herdr-hc.sh")
	refuse := `echo '{"error":{"kind":"not_found"}}' >&2; exit 3`
	for _, c := range []struct {
		name, hc, slow, said string
		args                 []string
	}{
		{"watchdog ended early", refuse, `kill() { [ -z "$(trap -p EXIT)" ] || echo set >"$BASH_ENV.trap"; builtin kill "$@"; }`, `"not_found"`, []string{"tab", "close", "t1"}},
		// The clock is set forward by the whole limit; nobody waits for it.
		{"long pause", `echo '{"error":{"kind":"running"}}' >&2; exit 3`, `sleep() { if [ "$1" = 1 ]; then SECONDS=$((SECONDS + 60)); else command sleep "$@"; fi; }`, `"running"`, []string{"tab", "close", "t1"}},
		// Mute from its second rm on: not_found is the answer, nobody asks again.
		{"mute after not_found", `[ "$1" = rm ] || exit 0; [ ! -e "$0.asked" ] || exec sleep 9; : >"$0.asked"; ` + refuse, "", `"not_found"`, []string{"tab", "close", "t1"}},
		{"silent pane get", "exit 1", "", "hc get failed without a word", []string{"pane", "get", "t1"}},
		{"silent tab close", "exit 1", `sleep() { [ "$1" = 1 ] || command sleep "$@"; }`, "hc rm failed without a word", []string{"tab", "close", "t1"}},
		{"silent tab create", "exit 1", "", "hc run failed without a word", []string{"tab", "create"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			bin := t.TempDir()
			env := filepath.Join(bin, "slow.sh")
			for f, text := range map[string]string{filepath.Join(bin, "hc"): "#!/bin/sh\n" + c.hc + "\n", env: c.slow + "\n"} {
				if err := os.WriteFile(f, []byte(text), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(bash, append([]string{script}, c.args...)...)
			cmd.Env = append(os.Environ(), "HC_TERMINAL_ID=", "HC_BIN=", "JAIRA_HC_TIMEOUT=60", "BASH_ENV="+env, "PATH="+bin+string(os.PathListSeparator)+path)
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), c.said) || strings.Contains(string(out), "not asked") {
				t.Errorf("err %v, output %q; want a failure that says %q", err, out, c.said)
			}
			if _, err := os.Stat(env + ".trap"); err == nil {
				t.Error("an EXIT trap was set while hc was called")
			}
		})
	}
}

// The limit is for an hc that does not answer; one that does is not waited for
// any longer. server.sh's undo ignores TERM, HUP and INT, and herdr-hc.sh
// inherits that: its watchdog then slept through the whole limit after every
// answer, and the tab of a failed start stayed open (1YAR2C).
func TestHerdrHcIsQuickWhereSignalsAreIgnored(t *testing.T) {
	t.Parallel()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "hc"), []byte("#!/bin/sh\necho '{}'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join("builtin", "jaira-dispatcher", "scripts", "herdr-hc.sh")
	const timeout = 60
	cmd := exec.Command(bash, "-c", `trap '' TERM INT HUP; exec "$BASH" "$@"`, "undo", script, "tab", "close", "t1")
	cmd.Env = append(os.Environ(), "HC_TERMINAL_ID=", "HC_BIN=", "JAIRA_HC_TIMEOUT="+strconv.Itoa(timeout), "PATH="+bin+string(os.PathListSeparator)+path)
	start := time.Now()
	out, err := cmd.CombinedOutput()
	if err != nil || len(out) > 0 {
		t.Errorf("tab close: %v, said %q", err, out)
	}
	if took := time.Since(start); took > timeout*time.Second/2 {
		t.Errorf("took %s although hc answered at once", took)
	}
}

// The limit is the whole call's, however often it asks hc: no hc may be given
// time past it: the second it starts in plus the time it is given. The clock is the
// test's own and only the pause between two tries moves it. On the real one a slow
// machine let a second pass between the script's sum and what is noted here (4DRBA8).
func TestHerdrHcGivesNoHcTimePastTheLimit(t *testing.T) {
	t.Parallel()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	bin := t.TempDir()
	env, given := filepath.Join(bin, "log.sh"), filepath.Join(bin, "given")
	for f, text := range map[string]string{
		// Answers only once its time is noted: the watchdog ends with the answer.
		filepath.Join(bin, "hc"): "#!/bin/sh\nuntil [ -e \"$0.noted\" ]; do sleep 0.05; done; rm \"$0.noted\"\necho '{\"error\":{\"kind\":\"running\"}}' >&2; exit 3\n",
		// Once unset, SECONDS is a variable like any other. Only the watchdog sleeps
		// in a subshell, and here longer than any answer takes; the pause does not.
		env: `unset SECONDS; SECONDS=0
sleep() {
  if [ "$BASH_SUBSHELL" = 0 ]; then SECONDS=$((SECONDS + $1)); return; fi
  echo "$SECONDS $1" >>'` + given + `'; : >'` + filepath.Join(bin, "hc.noted") + `'; command sleep 60
}
`,
	} {
		if err := os.WriteFile(f, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	const timeout = 5
	cmd := exec.Command(bash, filepath.Join("builtin", "jaira-dispatcher", "scripts", "herdr-hc.sh"), "tab", "close", "t1")
	cmd.Env = append(os.Environ(), "HC_TERMINAL_ID=", "HC_BIN=", "JAIRA_HC_TIMEOUT="+strconv.Itoa(timeout), "BASH_ENV="+env, "PATH="+bin+string(os.PathListSeparator)+path)
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("a refused tab close passed: %s", out)
	}
	b, _ := os.ReadFile(given)
	past := 0
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		at, left, _ := strings.Cut(line, " ")
		a, err1 := strconv.Atoi(at)
		l, err2 := strconv.Atoi(left)
		if err1 != nil || err2 != nil {
			t.Fatalf("no hc call was seen: %q", b)
		}
		if a+l > timeout {
			past++
		}
	}
	if past > 0 {
		t.Errorf("%d hc calls were given time past %d s (second, time given):\n%s", past, timeout, b)
	}
}

// An hc killed by somebody else (out of memory, kill -9) exits 137 as one the
// watchdog cut off does. The call then sat out the whole limit (RNZ0DZ).
func TestHerdrHcDoesNotWaitForAnHcSomebodyElseKilled(t *testing.T) {
	t.Parallel()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "hc"), []byte("#!/usr/bin/env bash\nkill -KILL $$\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	const timeout = 60
	cmd := exec.Command(bash, filepath.Join("builtin", "jaira-dispatcher", "scripts", "herdr-hc.sh"), "tab", "get", "t1")
	cmd.Env = append(os.Environ(), "HC_TERMINAL_ID=", "HC_BIN=", "JAIRA_HC_TIMEOUT="+strconv.Itoa(timeout), "PATH="+bin+string(os.PathListSeparator)+path)
	start := time.Now()
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Errorf("tab get worked although hc was killed: %q", out)
	}
	if took := time.Since(start); took > timeout*time.Second/2 {
		t.Errorf("took %s although hc ended at once", took)
	}
}

// bash starts a background command with Ctrl-C ignored, and what hc run starts
// would inherit that: a worker's tab in which Ctrl-C ends nothing (1YAR2C).
func TestHerdrHcLeavesCtrlCToWhatItStarts(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	bin := t.TempDir()
	ignored := filepath.Join(bin, "ignored")
	hc := "#!/usr/bin/env bash\nkill -INT $$; echo yes >'" + ignored + "'\necho '{\"address\":\"t9\"}'\n"
	if err := os.WriteFile(filepath.Join(bin, "hc"), []byte(hc), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash, filepath.Join("builtin", "jaira-dispatcher", "scripts", "herdr-hc.sh"), "tab", "create")
	cmd.Env = append(os.Environ(), "HC_TERMINAL_ID=", "HC_BIN=", "JAIRA_HC_TIMEOUT=60", "PATH="+bin+string(os.PathListSeparator)+path)
	out, _ := cmd.CombinedOutput() // this hc ends itself, unless it cannot
	if _, err := os.Stat(ignored); err == nil {
		t.Errorf("hc was started with Ctrl-C ignored: %s", out)
	}
}

// A JAIRA_HC_TIMEOUT sleep refuses killed every hc at once: tab list read every
// terminal as mute and tab create lost the herdr.space label without a word.
// It is refused up front instead, the way reap.sh refuses a bad
// JAIRA_TEARDOWN_TIMEOUT, and hc is never asked.
func TestHerdrHcRefusesATimeoutThatIsNoSeconds(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "jaira-dispatcher", "scripts", "herdr-hc.sh")
	bin := t.TempDir()
	asked := filepath.Join(bin, "asked")
	hc := "#!/usr/bin/env bash\necho \"$@\" >>'" + asked + "'\necho '[]'\n"
	if err := os.WriteFile(filepath.Join(bin, "hc"), []byte(hc), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"abc", "0", "00", "-1", "1.5", " 3"} {
		t.Run(v, func(t *testing.T) {
			cmd := exec.Command(bash, script, "tab", "list")
			cmd.Env = append(os.Environ(), "HC_TERMINAL_ID=", "HC_BIN=", "JAIRA_HC_TIMEOUT="+v, "PATH="+bin+string(os.PathListSeparator)+path)
			out, err := cmd.CombinedOutput()
			ee, ok := err.(*exec.ExitError)
			if !ok || ee.ExitCode() != 2 || !strings.Contains(string(out), "JAIRA_HC_TIMEOUT must be seconds") {
				t.Fatalf("JAIRA_HC_TIMEOUT=%q: err %v, output %q", v, err, out)
			}
			if b, _ := os.ReadFile(asked); len(b) > 0 {
				t.Fatalf("hc was asked: %q", b)
			}
		})
	}
}

// A herdr.exe is the Herdr of WSL and of native Windows alike, so spawn.sh
// tells the two apart by the machine it runs on (issue #79): in WSL the tab
// crosses back with wsl.exe --cd; in Git Bash it starts claude where it is,
// in the worktree as Windows spells it. uname and cygpath are stubbed, so both
// cases run on any machine, Windows included.
func TestSpawnStartsClaudeWhereItsShellRuns(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")
	for _, c := range []struct {
		name, uname, distro, lane, wantCwd, wantStart string
	}{
		{"wsl", "Linux", "Ubuntu", "review", "<wt>", "wsl.exe --cd '<wt>' -- bash -lic \"claude\""},
		// cmd and PowerShell 5.1 know no &&: --cwd puts the tab in place.
		{"git bash", "MINGW64_NT-10.0-22631", "", "review", `C:\work\repo`, `claude`},
		// A chat's request file is outside the worktree: claude gets a Read
		// rule on its folder, in the POSIX form Windows claude matches rules
		// against, in the double quotes cmd and PowerShell both read.
		{"git bash chat", "MINGW64_NT-10.0-22631", "", "explain", `C:\work\repo`, `claude "--allowedTools=Read(//c/work/repo/**)"`},
	} {
		bin := t.TempDir()
		ran := filepath.Join(bin, "ran")
		created := filepath.Join(bin, "created")
		herdr := `#!/usr/bin/env bash
case "$1 $2" in
  "tab create") printf '%s\n' "$@" > "` + created + `"; echo '{"result":{"root_pane":{"pane_id":"p1"}}}' ;;
  "pane get")   echo '{"result":{"pane":{"agent":"claude","agent_status":"idle","tab_id":"t1"}}}' ;;
  "pane run")   printf '%s\n' "$4" > "` + ran + `" ;;
esac
`
		if err := os.WriteFile(filepath.Join(bin, "herdr.exe"), []byte(herdr), 0o755); err != nil {
			t.Fatal(err)
		}
		wt := t.TempDir()
		cmd := spawnOn(bash, c.uname, spawn, "--no-worktree", "ab12cd", "AB12CD", c.lane, wt)
		cmd.Dir = wt
		cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "HERDR_ENV=1", "HERDR_BIN_PATH="+filepath.Join(bin, "herdr.exe"),
			"HERDR_WORKSPACE_ID=", "WSL_DISTRO_NAME="+c.distro, "PATH="+bin+string(os.PathListSeparator)+path)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: spawn.sh: %v\n%s", c.name, err, out)
		}
		// spawn.sh takes the root in its shell's spelling: /tmp/... under the
		// Git Bash this case runs in on Windows, as it is in a real WSL.
		wt = shellDir(t, bash, wt)
		r, _ := os.ReadFile(ran)
		if got, want := strings.TrimSpace(string(r)), strings.ReplaceAll(c.wantStart, "<wt>", wt); got != want {
			t.Errorf("%s: the tab ran %q, want %q", c.name, got, want)
		}
		args, _ := os.ReadFile(created)
		if want := "--cwd\n" + strings.ReplaceAll(c.wantCwd, "<wt>", wt) + "\n"; !strings.Contains(string(args), want) {
			t.Errorf("%s: tab create got %q, want --cwd %s", c.name, args, c.wantCwd)
		}
	}
}

// A repository with an executable .jaira/worktree-setup sets up its own
// worktrees: spawn.sh calls it with the worktree, the slug, the port offset and
// the root, and writes no .env of its own. Without one, spawn.sh makes the
// worktree and nothing else — no .env, no offset — and says so where the root
// has a .env it used to copy. A setup that fails or cannot run stops the
// spawn before a tab opens, and leaves no worktree that would skip the setup on
// the next try.
func TestSpawnLetsTheRepositorySetUpItsWorktree(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")

	// setup is the repository's script, "" for none; mode its permission bits.
	// dotenv puts a .env into the root.
	run := func(t *testing.T, setup string, mode os.FileMode, dotenv bool) (root, wt, args, created, out string, err error) {
		t.Helper()
		base := t.TempDir()
		root = filepath.Join(base, "repo")
		wt = filepath.Join(base, ".worktrees", "repo-ab12cd")
		bin := t.TempDir()
		args = filepath.Join(bin, "args")
		created = filepath.Join(bin, "created")
		herdr := `#!/usr/bin/env bash
case "$1 $2" in
  "tab create") touch "` + created + `"; echo '{"result":{"root_pane":{"pane_id":"p1"}}}' ;;
  "pane get")   echo '{"result":{"pane":{"agent":"claude","agent_status":"idle","tab_id":"t1"}}}' ;;
esac
`
		if err := os.WriteFile(filepath.Join(bin, "herdr"), []byte(herdr), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
			t.Fatal(err)
		}
		if dotenv {
			if err := os.WriteFile(filepath.Join(root, ".env"), []byte("APP=1\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if setup != "" {
			script := strings.ReplaceAll(setup, "<args>", args)
			if err := os.WriteFile(filepath.Join(root, ".jaira", "worktree-setup"), []byte(script), mode); err != nil {
				t.Fatal(err)
			}
		}
		for _, git := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x"}} {
			if b, err := exec.Command("git", append([]string{"-C", root}, git...)...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", git, err, b)
			}
		}
		cmd := exec.Command(bash, spawn, "ab12cd", "AB12CD", "review", root)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "HERDR_ENV=1", "HERDR_BIN_PATH="+filepath.Join(bin, "herdr"),
			"HERDR_WORKSPACE_ID=", "JAIRA_NO_WORKTREE=", "PATH="+bin+string(os.PathListSeparator)+path)
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err = cmd.Run()
		return root, wt, args, created, stdout.String() + stderr.String(), err
	}
	branchGone := func(t *testing.T, root string) {
		t.Helper()
		if b, _ := exec.Command("git", "-C", root, "branch", "--list", "feat/ab12cd").Output(); len(b) > 0 {
			t.Errorf("branch feat/ab12cd is still there")
		}
	}

	gitDir := func(t *testing.T, wt string) string {
		t.Helper()
		gd, err := exec.Command("git", "-C", wt, "rev-parse", "--absolute-git-dir").Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(gd))
	}

	// Without a setup: the worktree and nothing in it — no .env, no offset, no
	// offset lock. A root with a .env, which spawn.sh used to copy, hears why
	// and how to get it back; a root without one has nothing to hear.
	for _, dotenv := range []bool{true, false} {
		root, wt, _, created, out, err := run(t, "", 0, dotenv)
		if err != nil {
			t.Fatalf("spawn.sh without a setup (.env %v): %v\n%s", dotenv, err, out)
		}
		if _, err := os.Stat(created); err != nil {
			t.Errorf(".env %v: no tab opened without a setup", dotenv)
		}
		for _, f := range []string{filepath.Join(wt, ".env"), filepath.Join(gitDir(t, wt), "jaira-offset"), filepath.Join(root, ".git", "jaira-offset.lock")} {
			if _, err := os.Stat(f); err == nil {
				t.Errorf(".env %v: without a setup spawn.sh made %s", dotenv, f)
			}
		}
		said := strings.Contains(out, "no longer copies .env") && strings.Contains(out, "worktree-setup.example") && strings.Contains(out, "worktrees made from then on")
		// No command that destroys anything: the worker this spawn starts may
		// commit before a person reads the line.
		for _, bad := range []string{"worktree remove", "branch -D", "branch -d"} {
			if strings.Contains(out, bad) {
				t.Errorf(".env %v: the hint tells to run %q:\n%s", dotenv, bad, out)
			}
		}
		if said != dotenv {
			t.Errorf(".env %v: spawn.sh said why the .env is missing: %v, want %v:\n%s", dotenv, said, dotenv, out)
		}
	}

	t.Run("setup", func(t *testing.T) {
		root, wt, args, _, out, err := run(t, "#!/usr/bin/env bash\nprintf '%s\\n' \"$@\" > '<args>'\necho 'FROM_SETUP=1' > \"$1/.env\"\necho chatter\n", 0o755, true)
		if err != nil {
			t.Fatalf("spawn.sh: %v\n%s", err, out)
		}
		// The only worktree of the repository: the slug's hash says which.
		ck, err := exec.Command(bash, "-c", "printf '%s' ab12cd | cksum | cut -d' ' -f1").Output()
		if err != nil {
			t.Fatal(err)
		}
		n, err := strconv.Atoi(strings.TrimSpace(string(ck)))
		if err != nil {
			t.Fatal(err)
		}
		off := strconv.Itoa(n%40 + 1)
		got, _ := os.ReadFile(args)
		// Both paths in the shell's own spelling, never the two mixed.
		if want := strings.Join([]string{shellDir(t, bash, wt), "ab12cd", off, shellDir(t, bash, root)}, "\n") + "\n"; string(got) != want {
			t.Errorf("the setup got\n%s\nwant worktree, slug, offset %s and root:\n%s", got, off, want)
		}
		// The same four, written down for reap.sh to hand the teardown.
		rec, _ := os.ReadFile(filepath.Join(gitDir(t, wt), "jaira-setup"))
		if want := "worktree=" + shellDir(t, bash, wt) + "\nslug=ab12cd\noffset=" + off + "\nroot=" + shellDir(t, bash, root) + "\n"; string(rec) != want {
			t.Errorf("spawn.sh recorded\n%s\nwant\n%s", rec, want)
		}
		if env, _ := os.ReadFile(filepath.Join(wt, ".env")); string(env) != "FROM_SETUP=1\n" {
			t.Errorf("spawn.sh wrote into the .env the setup made:\n%s", env)
		}
		if !strings.HasPrefix(out, "p1\n") {
			t.Errorf("stdout must carry the pane id and nothing else, the setup's output goes to stderr:\n%s", out)
		}
	})

	t.Run("failing setup", func(t *testing.T) {
		root, wt, _, created, out, err := run(t, "#!/usr/bin/env bash\necho 'no docker here' >&2\nexit 3\n", 0o755, true)
		if err == nil {
			t.Fatalf("spawn.sh went on past a failed setup:\n%s", out)
		}
		if _, err := os.Stat(created); err == nil {
			t.Error("a tab was opened for a worker whose setup failed")
		}
		if _, err := os.Stat(wt); err == nil {
			t.Error("the worktree of a failed setup is still there; the next spawn would skip the setup")
		}
		branchGone(t, root)
		for _, want := range []string{"no docker here", "failed (exit 3)"} {
			if !strings.Contains(out, want) {
				t.Errorf("spawn.sh does not say %q:\n%s", want, out)
			}
		}
	})

	// Windows has no execute bit for bash to read: every file passes -x.
	if runtime.GOOS != "windows" {
		t.Run("setup not executable", func(t *testing.T) {
			root, wt, args, created, out, err := run(t, "#!/usr/bin/env bash\ntouch '<args>'\n", 0o644, true)
			if err == nil {
				t.Fatalf("spawn.sh went on with a setup it cannot run:\n%s", out)
			}
			if !strings.Contains(out, "chmod +x") {
				t.Errorf("spawn.sh does not say what to do:\n%s", out)
			}
			for _, f := range []string{created, wt, args} {
				if _, err := os.Stat(f); err == nil {
					t.Errorf("%s exists after a refused spawn", f)
				}
			}
			branchGone(t, root)
		})
	}
}

// A ticket's work can already ride on a branch: feat/<slug> left behind when
// its worktree was removed, or a branch of another name the cockpit's Give
// back found by the commits naming the ticket (QTQW15). spawn.sh checks that
// branch out again instead of refusing it as git worktree add -b does, a
// --branch that is missing or a worktree standing on another branch stops it
// before a tab, and a failed setup never deletes a branch it did not make.
func TestSpawnTakesUpTheBranchTheWorkRidesOn(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")
	git := func(t *testing.T, root string, args ...string) string {
		t.Helper()
		b, err := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	// A repository whose branch holds one commit naming the ticket.
	repo := func(t *testing.T, branch, setup string) (root, wt, bin string) {
		t.Helper()
		base := t.TempDir()
		root = filepath.Join(base, "repo")
		wt = filepath.Join(base, ".worktrees", "repo-ab12cd")
		bin = t.TempDir()
		herdr := "#!/usr/bin/env bash\ncase \"$1 $2\" in\n  \"tab create\") touch \"" + filepath.Join(bin, "created") + "\"; echo tab >> \"" + filepath.Join(bin, "tabs") + "\"; echo '{\"result\":{\"root_pane\":{\"pane_id\":\"p1\"}}}' ;;\n  \"pane get\") echo '{\"result\":{\"pane\":{\"agent\":\"claude\",\"agent_status\":\"idle\",\"tab_id\":\"t1\"}}}' ;;\nesac\n"
		if err := os.WriteFile(filepath.Join(bin, "herdr"), []byte(herdr), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
			t.Fatal(err)
		}
		if setup != "" {
			if err := os.WriteFile(filepath.Join(root, ".jaira", "worktree-setup"), []byte(setup), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		git(t, root, "init", "-q", "-b", "master")
		git(t, root, "commit", "-q", "--allow-empty", "-m", "base")
		git(t, root, "branch", branch)
		git(t, root, "checkout", "-q", branch)
		git(t, root, "commit", "-q", "--allow-empty", "-m", "fix(AB12CD): the work")
		git(t, root, "checkout", "-q", "master")
		return root, wt, bin
	}
	run := func(root, bin string, args ...string) (string, error) {
		cmd := exec.Command(bash, append([]string{spawn}, append(args, "ab12cd", "AB12CD", "review", root)...)...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "HERDR_ENV=1", "HERDR_BIN_PATH="+filepath.Join(bin, "herdr"), "HERDR_WORKSPACE_ID=",
			"JAIRA_NO_WORKTREE=", "JAIRA_SPAWN_PAUSE=0", "PATH="+bin+string(os.PathListSeparator)+path)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	tabMade := func(bin string) bool {
		_, err := os.Stat(filepath.Join(bin, "created"))
		return err == nil
	}

	for _, c := range []struct {
		name, branch string
		args         []string
	}{
		{"feat/<slug> left behind", "feat/ab12cd", nil},
		{"--branch of another name", "fix-login-page", []string{"--branch", "fix-login-page"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, wt, bin := repo(t, c.branch, "")
			if out, err := run(root, bin, c.args...); err != nil {
				t.Fatalf("spawn.sh: %v\n%s", err, out)
			}
			if got := git(t, wt, "symbolic-ref", "--short", "HEAD"); got != c.branch {
				t.Errorf("the worktree stands on %q, want %q", got, c.branch)
			}
			if got := git(t, wt, "log", "-1", "--format=%s"); got != "fix(AB12CD): the work" {
				t.Errorf("the worktree's newest commit is %q, want the ticket's work", got)
			}
		})
	}

	// Two spawns at once on a branch that is there: no -b fails the second,
	// so the directory itself is claimed, and only one tab opens (QTQW15).
	for _, args := range [][]string{nil, {"--branch", "fix-login-page"}} {
		t.Run("two at once "+strings.Join(args, " "), func(t *testing.T) {
			branch := "feat/ab12cd"
			if args != nil {
				branch = "fix-login-page"
			}
			root, _, bin := repo(t, branch, "")
			errs := make(chan error, 2)
			outs := make(chan string, 2)
			for i := 0; i < 2; i++ {
				go func() {
					out, err := run(root, bin, args...)
					outs <- out
					errs <- err
				}()
			}
			failed := 0
			for i := 0; i < 2; i++ {
				if <-errs != nil {
					failed++
				}
			}
			all := <-outs + <-outs
			tabs, _ := os.ReadFile(filepath.Join(bin, "tabs"))
			if n := strings.Count(git(t, root, "worktree", "list"), "repo-ab12cd"); n != 1 {
				t.Errorf("the worktree is registered %d times, want once:\n%s", n, all)
			}
			// The second either lost the claim (exit 1, no tab) or came after
			// the first had made it and reused it, as a respawn does.
			if failed == 1 && !strings.Contains(all, "another spawn.sh is starting AB12CD/review") && !strings.Contains(all, "is being made by another spawn.sh") {
				t.Errorf("the losing spawn does not say why:\n%s", all)
			}
			if got := strings.Count(string(tabs), "tab"); got != 2-failed {
				t.Errorf("%d tabs for %d spawns that went through:\n%s", got, 2-failed, all)
			}
		})
	}

	// The first spawn.sh still runs — its worktree folder stands, its tab is
	// not open yet — when a second one for the same ticket and lane comes:
	// the second stops before a tab, whatever it finds on disk, and once the
	// first is done a later spawn is a respawn again (Alex, QTQW15/CRASZS).
	t.Run("second while the first still runs", func(t *testing.T) {
		root, wt, bin := repo(t, "feat/ab12cd", "")
		gate := filepath.Join(bin, "go")
		// The first spawn's tab create holds until the test opens the gate.
		// The bound is two minutes, not ten seconds: run out early, it lets
		// the first finish and the second through on a slow runner (JCBHBE).
		herdr := "#!/usr/bin/env bash\ncase \"$1 $2\" in\n  \"tab create\") echo tab >> \"" + filepath.Join(bin, "tabs") + "\"; for _ in $(seq 2400); do [ -e \"" + gate + "\" ] && break; sleep 0.05; done; echo '{\"result\":{\"root_pane\":{\"pane_id\":\"p1\"}}}' ;;\n  \"pane get\") echo '{\"result\":{\"pane\":{\"agent\":\"claude\",\"agent_status\":\"idle\",\"tab_id\":\"t1\"}}}' ;;\nesac\n"
		if err := os.WriteFile(filepath.Join(bin, "herdr"), []byte(herdr), 0o755); err != nil {
			t.Fatal(err)
		}
		type result struct {
			out string
			err error
		}
		first := make(chan result, 1)
		go func() {
			out, err := run(root, bin)
			first <- result{out, err}
		}()
		// A t.Fatal before the gate below would leave the first spawn's stub
		// waiting out its whole bound: open the gate on every way out.
		t.Cleanup(func() { _ = os.WriteFile(gate, nil, 0o644) })
		claim := filepath.Join(root, ".git", "jaira", "spawning", "AB12CD-REVIEW")
		deadline := time.Now().Add(10 * time.Second)
		for {
			tabs, _ := os.ReadFile(filepath.Join(bin, "tabs"))
			if len(tabs) > 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("the first spawn.sh never reached its tab")
			}
			time.Sleep(20 * time.Millisecond)
		}
		if _, err := os.Stat(wt); err != nil {
			t.Fatalf("the first spawn's worktree is not there yet: %v", err)
		}
		out, err := run(root, bin)
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(out, "another spawn.sh is starting AB12CD/review right now") {
			t.Errorf("the second spawn went on beside the first: %v\n%s", err, out)
		}
		if err := os.WriteFile(gate, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if r := <-first; r.err != nil {
			t.Fatalf("the first spawn.sh: %v\n%s", r.err, r.out)
		}
		if tabs, _ := os.ReadFile(filepath.Join(bin, "tabs")); strings.Count(string(tabs), "tab") != 1 {
			t.Errorf("%d tabs, want the first spawn's alone", strings.Count(string(tabs), "tab"))
		}
		// The claim is a lock, not the file: the kernel let go of it when the
		// first exited, so a respawn goes through, whatever the file holds —
		// a pid reused after a restart, or nothing at all.
		for _, left := range []string{"1\n", ""} {
			if err := os.WriteFile(claim, []byte(left), 0o644); err != nil {
				t.Fatal(err)
			}
			if out, err := run(root, bin); err != nil {
				t.Errorf("a respawn after the first, past a claim file holding %q: %v\n%s", left, err, out)
			}
		}
	})

	t.Run("--branch that does not exist", func(t *testing.T) {
		root, wt, bin := repo(t, "feat/ab12cd", "")
		out, err := run(root, bin, "--branch", "nowhere")
		if err == nil || !strings.Contains(out, "--branch nowhere: no such branch") {
			t.Errorf("want a refusal naming the branch, got %v:\n%s", err, out)
		}
		if _, err := os.Stat(wt); err == nil || tabMade(bin) {
			t.Error("a worktree or a tab was made for a branch that does not exist")
		}
	})

	t.Run("worktree standing on another branch", func(t *testing.T) {
		root, wt, bin := repo(t, "fix-login-page", "")
		git(t, root, "worktree", "add", "-q", wt, "-b", "feat/ab12cd")
		out, err := run(root, bin, "--branch", "fix-login-page")
		if err == nil || !strings.Contains(out, "already stands on feat/ab12cd") {
			t.Errorf("want a refusal naming the branch the worktree stands on, got %v:\n%s", err, out)
		}
		if tabMade(bin) {
			t.Error("a tab was made beside a worktree on another branch")
		}
	})

	t.Run("failed setup keeps a branch it did not make", func(t *testing.T) {
		root, wt, bin := repo(t, "fix-login-page", "#!/usr/bin/env bash\nexit 3\n")
		out, err := run(root, bin, "--branch", "fix-login-page")
		if err == nil || !strings.Contains(out, "branch fix-login-page kept") {
			t.Errorf("want the failed setup to say the branch is kept, got %v:\n%s", err, out)
		}
		if _, err := os.Stat(wt); err == nil {
			t.Error("the worktree of a failed setup is still there")
		}
		if got := git(t, root, "log", "-1", "--format=%s", "fix-login-page"); got != "fix(AB12CD): the work" {
			t.Errorf("the branch lost its work: newest commit %q", got)
		}
	})
}

// Two worktrees of one repository never get the same port offset. 8r8vts and
// 32ttss hash to the same one (cksum % 40 + 1 = 5); the second takes the next
// free one instead. A worktree made before offsets were written down still
// holds the one its .env names, and a worktree that stands keeps its offset
// when spawn.sh is run for it again.
// offsetRepo is a repository with a .env and worktree-setup.example as its
// .jaira/worktree-setup, so spawn.sh hands its worktrees a port offset and the
// example writes it into their .env as spawn.sh itself did up to 0.6.1; its
// path holds a space. It has a herdr stub that opens tabs. spawnCmd runs spawn.sh for
// a slug; offset reads the offset that slug's worktree got.
type offsetRepo struct {
	base, root string
	git        func(args ...string)
	spawnCmd   func(slug string) *exec.Cmd
	offset     func(slug string) string
}

func newOffsetRepo(t *testing.T) offsetRepo {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	path := jairaPath(t)
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")

	base := filepath.Join(t.TempDir(), "with space")
	root := filepath.Join(base, "repo")
	bin := t.TempDir()
	herdr := `#!/usr/bin/env bash
case "$1 $2" in
  "tab create") echo '{"result":{"root_pane":{"pane_id":"p1"}}}' ;;
  "pane get")   echo '{"result":{"pane":{"agent":"claude","agent_status":"idle","tab_id":"t1"}}}' ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "herdr"), []byte(herdr), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("APP=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	example, err := os.ReadFile(filepath.Join(dir, "jaira-dispatcher", "scripts", "worktree-setup.example"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".jaira", "worktree-setup"), example, 0o755); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		if b, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
	}
	git("init", "-q")
	git("-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x")

	return offsetRepo{
		base: base,
		root: root,
		git:  git,
		spawnCmd: func(slug string) *exec.Cmd {
			cmd := exec.Command(bash, spawn, slug, strings.ToUpper(slug), "review", root)
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "HERDR_ENV=1", "HERDR_BIN_PATH="+filepath.Join(bin, "herdr"),
				"HERDR_WORKSPACE_ID=", "JAIRA_NO_WORKTREE=", "JAIRA_SPAWN_PAUSE=0",
				"PATH="+bin+string(os.PathListSeparator)+path)
			return cmd
		},
		offset: func(slug string) string {
			t.Helper()
			env, err := os.ReadFile(filepath.Join(base, ".worktrees", "repo-"+slug, ".env"))
			if err != nil {
				t.Fatal(err)
			}
			_, off, ok := strings.Cut(string(env), "# worker stack: slug="+slug+" offset=")
			if !ok {
				t.Fatalf("the .env of %s names no offset:\n%s", slug, env)
			}
			off, _, _ = strings.Cut(off, "\n")
			return off
		},
	}
}

func TestSpawnGivesEveryWorktreeItsOwnOffset(t *testing.T) {
	r := newOffsetRepo(t)
	base, root, git, offset := r.base, r.root, r.git, r.offset
	spawnSlug := func(slug string) {
		t.Helper()
		if out, err := r.spawnCmd(slug).CombinedOutput(); err != nil {
			t.Fatalf("spawn.sh %s: %v\n%s", slug, err, out)
		}
	}

	// A worktree from before: made by hand, its offset only in its .env.
	legacy := filepath.Join(base, ".worktrees", "repo-twb0r6")
	git("worktree", "add", "-q", legacy, "-b", "feat/twb0r6")
	if err := os.WriteFile(filepath.Join(legacy, ".env"), []byte("APP=1\n\n# worker stack: slug=twb0r6 offset=5\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	spawnSlug("8r8vts")
	spawnSlug("32ttss")
	if a, b := offset("8r8vts"), offset("32ttss"); a != "6" || b != "7" {
		t.Errorf("8r8vts and 32ttss got offsets %s and %s, want 6 and 7: 5 is held by twb0r6, then each the next free one", a, b)
	}

	// The example writes what spawn.sh itself wrote up to 0.6.1, byte for byte.
	env, err := os.ReadFile(filepath.Join(base, ".worktrees", "repo-8r8vts", ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "APP=1\n\n# worker stack: slug=8r8vts offset=6\nCOMPOSE_PROJECT_NAME=repo_8r8vts\nHTTP_PORT=8086\nDB_PORT_HOST=5512\nDB_PORT_TEST_HOST=5513\n"; string(env) != want {
		t.Errorf("worktree-setup.example wrote\n%s\nwant\n%s", env, want)
	}

	spawnSlug("8r8vts")
	if a := offset("8r8vts"); a != "6" {
		t.Errorf("8r8vts spawned again got offset %s, want the 6 its worktree already has", a)
	}

	// Gone, its offset is free again.
	git("worktree", "remove", "--force", legacy)
	git("branch", "-D", "feat/twb0r6")
	spawnSlug("twb0r6")
	if c := offset("twb0r6"); c != "5" {
		t.Errorf("twb0r6 made again got offset %s, want the free 5", c)
	}

	// Deleted by hand and not pruned, a worktree runs no stack: its 6 is free.
	// e8x8ye hashes to 5 too, which twb0r6 holds.
	if err := os.RemoveAll(filepath.Join(base, ".worktrees", "repo-8r8vts")); err != nil {
		t.Fatal(err)
	}
	spawnSlug("e8x8ye")
	if e := offset("e8x8ye"); e != "6" {
		t.Errorf("e8x8ye got offset %s, want the 6 a deleted worktree no longer holds", e)
	}

	// git 2.48+ with worktree.useRelativePaths writes the worktree's path
	// relative to its own git directory: twb0r6 still holds 5, k2x2yk (hash 5)
	// goes past it and past 6 and 7.
	gd := filepath.Join(root, ".git", "worktrees", "repo-twb0r6")
	if err := os.WriteFile(filepath.Join(gd, "gitdir"), []byte("../../../../.worktrees/repo-twb0r6/.git\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	spawnSlug("k2x2yk")
	if k := offset("k2x2yk"); k != "8" {
		t.Errorf("k2x2yk got offset %s, want 8: a relative gitdir must not hide twb0r6's 5", k)
	}
}

// The offset lock: two spawns at once, a spawn.sh killed while it holds it,
// and a lock that cannot be opened at all.
func TestSpawnOffsetLock(t *testing.T) {
	r := newOffsetRepo(t)
	lock := filepath.Join(r.root, ".git", "jaira-offset.lock")

	// A checkout that takes a second keeps the first spawn inside the lock
	// while the second arrives. 8r8vts and 32ttss hash to the same 5.
	hook := filepath.Join(r.root, ".git", "hooks", "post-checkout")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nsleep 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	outs := make([][]byte, 2)
	errs := make([]error, 2)
	for i, slug := range []string{"8r8vts", "32ttss"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			outs[i], errs[i] = r.spawnCmd(slug).CombinedOutput()
		}()
	}
	wg.Wait()
	for i := range errs {
		if errs[i] != nil {
			t.Fatalf("parallel spawn.sh %d: %v\n%s", i, errs[i], outs[i])
		}
	}
	if a, b := r.offset("8r8vts"), r.offset("32ttss"); a == b {
		t.Errorf("two spawns at once both got offset %s", a)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}

	// A spawn.sh killed inside the lock leaves nothing held: its checkout hook
	// still runs, yet the next spawn does not wait for it. The hook marks that it
	// started and runs until the test releases it, or a minute has passed.
	//
	// The kill waits for that mark, not for the worktree's directory. spawn.sh
	// makes the directory right before it forks for 'git worktree add', and on
	// Windows a child whose parent dies in the middle of a fork waits 300 seconds
	// for it (FORK_WAIT_TIMEOUT in Cygwin's fork.cc, which Git Bash is built on),
	// with the lock's fd 9 still open: the next spawn then waited 5 minutes.
	marks := filepath.ToSlash(t.TempDir())
	started, release, ended := marks+"/started", marks+"/release", marks+"/ended"
	if err := os.WriteFile(hook, []byte(`#!/bin/sh
: > '`+started+`'
i=0
while [ ! -e '`+release+`' ] && [ $i -lt 60 ]; do sleep 1; i=$((i+1)); done
: > '`+ended+`'
`), 0o755); err != nil {
		t.Fatal(err)
	}
	waitFor := func(mark, what string) {
		t.Helper()
		for deadline := time.Now().Add(90 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			if _, err := os.Stat(mark); err == nil {
				return
			}
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
		}
	}
	killed := r.spawnCmd("twb0r6")
	if err := killed.Start(); err != nil {
		t.Fatal(err)
	}
	waitFor(started, "spawn.sh twb0r6 never got as far as its checkout hook")
	if err := killed.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = killed.Wait()
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	out, err := r.spawnCmd("e8x8ye").CombinedOutput()
	_, hookEnded := os.Stat(ended)
	if err := os.WriteFile(release, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err != nil {
		t.Fatalf("spawn.sh after a killed one: %v\n%s", err, out)
	}
	if hookEnded == nil {
		t.Error("spawn.sh waited for the checkout hook of a killed spawn.sh: the lock outlived it")
	}
	// Nothing of the killed spawn may still run when the test's directories go.
	waitFor(ended, "the checkout hook of the killed spawn.sh never ended")

	// A directory sits where the lock file goes: it can never be opened, so
	// spawn.sh stops at once instead of waiting.
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(lock, 0o755); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	out, err = r.spawnCmd("k2x2yk").CombinedOutput()
	if err == nil {
		t.Fatalf("spawn.sh ran although its lock cannot be made:\n%s", out)
	}
	if !strings.Contains(string(out), "cannot open the lock") {
		t.Errorf("spawn.sh does not say the lock cannot be opened:\n%s", out)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("spawn.sh took %v to give up on a lock it cannot open", d)
	}
	if _, err := os.Stat(filepath.Join(r.base, ".worktrees", "repo-k2x2yk")); !os.IsNotExist(err) {
		t.Errorf("spawn.sh made the worktree although it got no lock: %v", err)
	}
}

// shellDir is dir as bash spells it after cd'ing there, the form spawn.sh
// gives its root: unchanged on Unix, /tmp/... for Git Bash's C:\... on Windows.
func shellDir(t *testing.T, bash, dir string) string {
	t.Helper()
	b, err := exec.Command(bash, "-c", `cd "$1" && pwd`, "bash", dir).Output()
	if err != nil {
		t.Fatalf("pwd in %s: %v", dir, err)
	}
	return strings.TrimSpace(string(b))
}

// spawnOn runs spawn.sh in a shell whose uname answers uname and whose cygpath
// answers C:\work\repo. They are exported functions, not stubs on PATH: on
// Windows, Git's bash.exe puts /usr/bin ahead of any PATH it is handed, so a
// stub there is never reached and the script sees the runner's own Git Bash.
func spawnOn(bash, uname, spawn string, args ...string) *exec.Cmd {
	stub := `uname() { echo '` + uname + `'; }; cygpath() { echo 'C:\work\repo'; }; export -f uname cygpath; exec "$BASH" "$@"`
	return exec.Command(bash, append([]string{"-c", stub, "bash", spawn}, args...)...)
}

// What a chat tab is typed: one line pointing at the file its request is in.
// The path is quoted: a %TEMP% with a space in it is one path, not two words.
const chatLead, chatTail = `Lies die Datei "`, `" ganz und tu, was darin steht.`

// chatRequest reads the request a chat tab was pointed at, and fails the test
// when the line typed is not such a pointer.
func chatRequest(t *testing.T, typed string) string {
	t.Helper()
	typed = strings.TrimSpace(typed)
	file, ok := strings.CutPrefix(typed, chatLead)
	file, ok2 := strings.CutSuffix(file, chatTail)
	if !ok || !ok2 {
		t.Fatalf("a chat tab must be typed %q<file>%q, got %q", chatLead, chatTail, typed)
	}
	// On Windows the script runs under Git Bash, whose mktemp prints an MSYS
	// path (/tmp/...) that Go cannot open; Git Bash's cygpath spells it as
	// Windows does.
	if runtime.GOOS == "windows" && strings.HasPrefix(file, "/") {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(bash, "-c", `cygpath -w "$1"`, "bash", file).Output()
		if err != nil {
			t.Fatalf("cygpath -w %s: %v", file, err)
		}
		file = strings.TrimSpace(string(out))
	}
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(body))
}

// No role runs python3 by name: on Windows it is missing or the Store's stub
// (issue #79). The scripts read JSON with 'jaira json get', a role that runs
// a Python script asks jaira which command to run it with, and the scripts
// write UTF-8 themselves, because a Windows console would not.
func TestRolesNeverRunPython3ByName(t *testing.T) {
	roles, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range roles {
		for _, f := range r.Files {
			body, err := File(r.ID, f)
			if err != nil {
				continue
			}
			text := string(body)
			switch {
			case strings.HasSuffix(f, ".sh"):
				if strings.Contains(text, "python3 -c") || strings.Contains(text, "| python") {
					t.Errorf("%s/%s runs python to read JSON; use jaira json get", r.ID, f)
				}
			case strings.HasSuffix(f, ".md"):
				if strings.Contains(text, "python3 <") {
					t.Errorf("%s/%s runs python3 by name; ask $(jaira roles list --json | jaira json get python)", r.ID, f)
				}
			case strings.HasSuffix(f, ".py"):
				if !strings.Contains(text, `sys.stdout.reconfigure(encoding="utf-8")`) {
					t.Errorf("%s/%s does not set its stdout to UTF-8", r.ID, f)
				}
			}
		}
	}
}

// Roles reinstalled, binary not: the jaira on PATH has no 'json get', and
// spawn.sh would die after 'tab create' with an empty tab standing (#79). It
// asks first and stops before Herdr is called at all.
func TestSpawnStopsBeforeATabWhenJairaIsTooOld(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	called := filepath.Join(bin, "called")
	for name, script := range map[string]string{
		"herdr": "#!/usr/bin/env bash\necho \"$*\" >> '" + called + "'\n",
		"jaira": "#!/usr/bin/env bash\necho 'jaira takes no arguments, received 3' >&2\nexit 2\n",
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	spawn := filepath.Join(dir, "jaira-dispatcher", "scripts", "spawn.sh")
	cmd := exec.Command(bash, spawn, "--no-worktree", "ab12cd", "AB12CD", "review")
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "HERDR_ENV=1", "HERDR_BIN_PATH="+filepath.Join(bin, "herdr"),
		"HERDR_WORKSPACE_ID=", "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("spawn.sh went on with a jaira that has no json get:\n%s", out)
	}
	if !strings.Contains(string(out), "install the new jaira first") {
		t.Errorf("spawn.sh does not say what to do:\n%s", out)
	}
	if b, _ := os.ReadFile(called); len(b) > 0 {
		t.Errorf("Herdr was called before the check: %s", b)
	}
}

// Both roles that change code — the worker through every lane, the lane agent
// through one — ask the board who owns the version and the changelog, and
// format only the files they changed: a bump or a whole-tree format in every
// ticket conflicts with every other ticket merged into the same build.
func TestCodeChangingRolesLeaveTheReleaseAndFormatOnlyTheirFiles(t *testing.T) {
	for _, id := range []string{"jaira-worker", "jaira-role-lane"} {
		body, err := File(id, "SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		text := string(body)
		for _, want := range []string{
			"jaira roles list --json | jaira json get release",
			"`teamlead`",
			"git diff --name-only --diff-filter=d HEAD",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q", id, want)
			}
		}
	}
}

// Roles that neither change code nor judge it run on haiku; the ones that
// judge — critique and review through jaira-role-lane, the bug hunt — and the
// ones that write code stay on the model they were started on (Y2CD9X).
// jaira-role-pr stays off the list: its code-fix agent inherits the role's
// model, and a model: haiku there would hand every review fix to haiku.
// Claude Code reads model: out of the SKILL.md header for the turn the skill
// runs, so the header is the whole mechanism.
func TestRoleModels(t *testing.T) {
	haiku := map[string]bool{
		"jaira-role-tester":          true,
		"jaira-role-logbook-summary": true,
	}
	roles, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range roles {
		b, err := File(r.ID, skillFile)
		if err != nil {
			t.Fatalf("%s: %v", r.ID, err)
		}
		d, err := ticket.ParseDoc(b)
		if err != nil {
			t.Fatalf("%s: %v", r.ID, err)
		}
		got, _, _ := d.Scalar("model")
		want := ""
		if haiku[r.ID] {
			want = "haiku"
		}
		if got != want {
			t.Errorf("%s: model %q, want %q", r.ID, got, want)
		}
	}
}

// Worker, dispatcher and bug hunt hand their parent one line — the status
// line, and a needs-you line above it when something waits for a person —
// and write the full report onto the ticket; the teamlead reads the details
// there. A report that grows back into a page fills the teamlead's session,
// which is what TT3Z11 ended.
func TestReportsToTheParentAreOneLine(t *testing.T) {
	t.Parallel()
	read := func(role string) string {
		b, err := os.ReadFile(filepath.Join("builtin", role, "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for role, note := range map[string]string{
		"jaira-worker":       `jaira note <id> "report: `,
		"jaira-dispatcher":   `jaira note <id> "report: `,
		"jaira-role-bughunt": `jaira note <id> "hunt report: `,
	} {
		s := read(role)
		if !strings.Contains(s, "needs you: <what") {
			t.Errorf("%s does not name the needs-you line of its report", role)
		}
		if !strings.Contains(s, note) {
			t.Errorf("%s does not write its full report onto the ticket as %s...", role, note)
		}
		if strings.Contains(s, "three lines and a status line") || strings.Contains(s, "the three lines and the status line go to the parent") {
			t.Errorf("%s still sends its three report lines to the parent", role)
		}
	}
	// The hunt's report note must not read as a finding: the testing lane
	// takes every "bughunt:" note after the last closing line for one.
	if strings.Contains(read("jaira-role-bughunt"), `"bughunt: report:`) {
		t.Error("jaira-role-bughunt writes its report as a bughunt: note, which the testing lane reads as a finding")
	}
	tl := read("jaira-teamlead")
	for _, want := range []string{"What a worker sends you is one line, and the details are on the ticket.", "jaira show <id>"} {
		if !strings.Contains(tl, want) {
			t.Errorf("jaira-teamlead does not say %q", want)
		}
	}
}

// Three send-backs from one lane go to the teamlead before a person: the
// worker, the dispatcher and the lane worker leave the ticket in its lane
// with the question set and send it up; the teamlead decides and notes it, or
// moves it to human itself. Without a parent the worker moves it as before.
func TestThirdSendBackGoesToTheTeamleadFirst(t *testing.T) {
	for role, want := range map[string][]string{
		"jaira-worker": {
			"the teamlead decides first, not the person",
			"do not move it to `human`",
			"leaves the move to `human --question` to you, as without a parent",
		},
		"jaira-dispatcher": {
			"which is the teamlead and decides first",
			"never in `human`",
		},
		"jaira-role-lane": {
			"the dispatcher and the teamlead above it decide",
		},
		"jaira-teamlead": {
			"## Three rounds of one lane: you decide first",
			"decision (teamlead <YYYY-MM-DD>)",
			"jaira set <id> question=",
			"Only this move puts the ticket into a person's lane.",
			"`jaira set <id> back-count=0` beside the decision note",
			"`--force` does not reset the count",
			"started by the person directly — still moves the",
		},
	} {
		b, err := File(role, skillFile)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !strings.Contains(string(b), w) {
				t.Errorf("%s does not say %q", role, w)
			}
		}
	}
}

// The third send-back is decided by whoever carries the ticket, once, and only
// where the product and a person's criteria stay as they are. The worker holds
// the rule; the dispatcher, the teamlead and the in-progress lane name the same
// mark, reset and three reasons to ask, or one of them waits for an answer the
// other no longer gives.
func TestThirdSendBackRuleReadsTheSameEverywhere(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	texts := map[string]string{}
	for _, role := range []string{"jaira-worker", "jaira-dispatcher", "jaira-teamlead"} {
		b, err := File(role, skillFile)
		if err != nil {
			t.Fatal(err)
		}
		texts[role] = flat(string(b))
	}
	for role, s := range texts {
		for _, w := range []string{
			"once per ticket",
			"decision (worker <",
			"back-count=0",
			"standard answer",
			"correction changes what the product does",
			"criterion a person decided would go or get weaker",
		} {
			if !strings.Contains(strings.ToLower(s), w) {
				t.Errorf("%s does not say %q", role, w)
			}
		}
	}
	for _, w := range []string{
		"## The third send-back",
		"Which symlinks stay allowed?",
		"the export keeps the old column names",
		"Never strike or reword such an item yourself",
		"when the ticket does not say where it came from",
	} {
		if !strings.Contains(texts["jaira-worker"], w) {
			t.Errorf("jaira-worker does not say %q", w)
		}
	}
	// The last two: "How you ask" sends questions up, and names the exception
	// both times, or it contradicts the rule further down.
	for _, w := range []string{
		`"The third send-back"`,
		"except a third send-back you may decide yourself",
		"a third send-back you may not decide yourself",
	} {
		if !strings.Contains(texts["jaira-dispatcher"], w) {
			t.Errorf("jaira-dispatcher does not say %q", w)
		}
	}
	lanes, err := lane.Builtins()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lanes {
		if l.ID == "in-progress" && !strings.Contains(flat(l.Prompt), `"The third send-back" in that role`) {
			t.Error("the in-progress lane stops the worker without pointing at its rule")
		}
	}
}

// A worker on another machine has no parent it can reach: its prompt says that
// the ticket stands in for one, and the teamlead's says when to start one
// there and how to answer it.
func TestRolesCarryAWorkerOnAnotherMachine(t *testing.T) {
	for role, want := range map[string][]string{
		"jaira-worker": {
			"**Started with `--parent ticket`**",
			"`jaira set <id> question=",
			"**Push after every commit**",
			"close-tab.sh --parent ticket",
		},
		"jaira-teamlead": {
			"1. The person said where: there.",
			"2. `server.refused` is not empty, or the start says `no room`: here.",
			"3. The ticket needs a screen, Windows, a live cockpit",
			"4. This computer is overloaded, or the work runs through the night",
			"5. Otherwise: here.",
			"Tell the person in one line where and why",
			"server.sh watch",
			"server.sh answer <ticket-id>",
		},
	} {
		b, err := File(role, skillFile)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !strings.Contains(string(b), w) {
				t.Errorf("%s does not say %q", role, w)
			}
		}
	}
}
