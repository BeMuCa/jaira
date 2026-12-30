package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
)

// handOverSetup is a board with a branch in ada's clone, one commit on it, and
// a ticket ada has pulled, so the ticket's work is on that branch.
func handOverSetup(t *testing.T) (ada, grace, h, branch string) {
	t.Helper()
	ada, grace = twoBoards(t)
	branch = "feat/handed"
	gitRun(t, ada, "checkout", "-q", "-b", branch)
	gitRun(t, ada, "commit", "--allow-empty", "-q", "-m", "work on the ticket")
	if out, err := runAndSend(t, ada, "create", "the handed work"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	h = handleFromList(t, ada, "the handed work")
	// A fetch first, so ada's clone has seen state for her own pull to update.
	if out, err := runCLI(t, ada, "fetch"); err != nil {
		t.Fatalf("baseline fetch: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	return ada, grace, h, branch
}

func TestHandoverWhoseBranchDoesNotReachTheRemoteChangesNothing(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _, h, _ := handOverSetup(t)
	// The remote refuses every push, so the branch cannot arrive.
	bare := gitOut(t, ada, "remote", "get-url", "origin")
	hook := filepath.Join(strings.TrimSpace(bare), "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho refused >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	out, err := runAndSend(t, ada, "handover", h, "grace")
	if err == nil || exitCode(err) != ExitError {
		t.Fatalf("handover with a refused push: err %v, want exit %d\n%s", err, ExitError, out)
	}
	got := jsonCLI(t, ada, "show", h)
	if got["assignee"] != "ada" {
		t.Errorf("assignee %v after a refused push, want it still ada", got["assignee"])
	}
	if got["handover-branch"] != nil && got["handover-branch"] != "" {
		t.Errorf("handover-branch %v written after a refused push", got["handover-branch"])
	}
}

func TestHandoverGivesTheReceiverTheBranchAndTheCommit(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace, h, branch := handOverSetup(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("baseline fetch: %v\n%s", err, out)
	}
	// Uncommitted work to tracked files goes into a wip commit, and that commit
	// is what the receiver is handed.
	if err := os.WriteFile(filepath.Join(ada, "notes.txt"), []byte("half done\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, ada, "add", "notes.txt")
	if out, err := runAndSend(t, ada, "handover", h, "grace"); err != nil {
		t.Fatalf("handover: %v\n%s", err, out)
	}
	head := strings.TrimSpace(gitOut(t, ada, "rev-parse", "HEAD"))
	if subject := strings.TrimSpace(gitOut(t, ada, "log", "-1", "--format=%s")); subject != "wip("+h+"): hand over to grace" {
		t.Errorf("commit subject %q, want the wip commit for the handover", subject)
	}

	out, err := runCLI(t, grace, "inbox", "--json")
	if err != nil {
		t.Fatalf("inbox --json: %v\n%s", err, out)
	}
	var got struct {
		Entries []struct {
			Kind    string `json:"kind"`
			Tickets []struct {
				Branch string `json:"branch"`
				Commit string `json:"commit"`
			} `json:"tickets"`
		} `json:"entries"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, r := range got.Entries {
		if r.Kind != "assigned" || len(r.Tickets) != 1 {
			continue
		}
		if r.Tickets[0].Branch != branch || r.Tickets[0].Commit != head {
			t.Errorf("handover entry carries %+v, want branch %s at %s", r.Tickets[0], branch, head)
		}
		return
	}
	t.Fatalf("no assigned entry for the handover in %s", out)
}

func TestHandoverLeavesUntrackedFilesOutOfTheWipCommit(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _, h, _ := handOverSetup(t)
	if err := os.WriteFile(filepath.Join(ada, "tracked.txt"), []byte("v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, ada, "add", "tracked.txt")
	gitRun(t, ada, "commit", "-q", "-m", "add tracked")
	// A tracked change goes into the wip commit; an untracked file must stay
	// out of it and out of the push.
	if err := os.WriteFile(filepath.Join(ada, "tracked.txt"), []byte("v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ada, "scratch-credentials.txt"), []byte("SECRET=x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runAndSend(t, ada, "handover", h, "grace")
	if err != nil {
		t.Fatalf("handover: %v\n%s", err, out)
	}
	if !strings.Contains(out, "not handed over:") || !strings.Contains(out, "scratch-credentials.txt") {
		t.Errorf("output does not list the untracked file as not handed over:\n%s", out)
	}
	files := gitOut(t, ada, "show", "--name-only", "--format=", "HEAD")
	if !strings.Contains(files, "tracked.txt") {
		t.Errorf("wip commit files %q, want the tracked change", files)
	}
	if strings.Contains(files, "scratch-credentials.txt") {
		t.Errorf("wip commit files %q carry the untracked file", files)
	}
}

func TestTakeTellsThePreviousHolderAfterTheirFetch(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace, h, _ := handOverSetup(t)
	if out, err := runAndSend(t, grace, "take", h); err != nil {
		t.Fatalf("take: %v\n%s", err, out)
	}
	if out, err := runCLI(t, ada, "fetch"); err != nil {
		t.Fatalf("ada fetch: %v\n%s", err, out)
	}
	out, err := runCLI(t, ada, "inbox", "--json")
	if err != nil {
		t.Fatalf("inbox --json: %v\n%s", err, out)
	}
	var got struct {
		Entries []struct {
			Kind string `json:"kind"`
		} `json:"entries"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, e := range got.Entries {
		if e.Kind == "taken" {
			return
		}
	}
	t.Errorf("ada's inbox after the take %s, want a taken entry", out)
}

func TestTakeOnAStaleFileChecksTheRefNotTheFile(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace, h, _ := handOverSetup(t)
	if out, err := runAndSend(t, grace, "take", h); err != nil {
		t.Fatalf("grace take: %v\n%s", err, out)
	}
	// ada's file still says she holds it; the ref says grace does.
	out, err := runAndSend(t, ada, "take", h)
	if err != nil {
		t.Fatalf("ada take: %v\n%s", err, out)
	}
	if strings.Contains(out, "already yours") {
		t.Errorf("ada's take said already yours while the ref names grace: %s", out)
	}
	if !strings.Contains(out, "taken over from") {
		t.Errorf("ada's take did not take the ticket from grace: %s", out)
	}
}

func TestPullChecksOutTheHandedBranchBesideTheClone(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace, h, branch := handOverSetup(t)
	if out, err := runAndSend(t, ada, "handover", h, "grace"); err != nil {
		t.Fatalf("handover: %v\n%s", err, out)
	}
	out, err := runAndSend(t, grace, "pull", h)
	if err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	wt := filepath.Join(filepath.Dir(grace), filepath.Base(grace)+"-"+h)
	if _, err := os.Stat(wt); err != nil {
		t.Fatalf("no worktree at %s: %v\n%s", wt, err, out)
	}
	if list := gitOut(t, grace, "worktree", "list", "--porcelain"); !strings.Contains(list, "branch refs/heads/"+branch) {
		t.Errorf("worktree list %q, want %s checked out", list, branch)
	}
	if !strings.Contains(out, branch+" is checked out in "+resolved(t, wt)) {
		t.Errorf("pull output %q does not say where the branch went", out)
	}
}

// A plain pull trusts only the handover-branch a ticket carries. A remote branch
// that merely carries the handle in its name is not guessed at by pull.
func TestPlainPullMakesNoWorktreeFromAHandleNamedBranch(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace := twoBoards(t)
	if out, err := runAndSend(t, ada, "create", "guessed branch"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	h := handleFromList(t, ada, "guessed branch")
	gitRun(t, ada, "commit", "--allow-empty", "-q", "-m", "work on the guessed branch")
	gitRun(t, ada, "push", "-q", "origin", "HEAD:refs/heads/feat/"+strings.ToLower(h))
	// Grace has the branch as a remote-tracking ref, so only the pull's rule decides.
	gitRun(t, grace, "fetch", "-q", "origin")

	out, err := runAndSend(t, grace, "pull", h)
	if err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	wt := filepath.Join(filepath.Dir(grace), filepath.Base(grace)+"-"+h)
	if _, err := os.Stat(wt); err == nil {
		t.Errorf("worktree %s made by a plain pull with no handover-branch; want none\n%s", wt, out)
	}
}

// 'jaira take' is where the handle-named branch guess lives: it makes the
// worktree a plain pull would not.
func TestTakeMakesTheWorktreeFromAHandleNamedBranch(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace := twoBoards(t)
	if out, err := runAndSend(t, ada, "create", "guessed take"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	h := handleFromList(t, ada, "guessed take")
	gitRun(t, ada, "commit", "--allow-empty", "-q", "-m", "work on the guessed take")
	gitRun(t, ada, "push", "-q", "origin", "HEAD:refs/heads/feat/"+strings.ToLower(h))
	gitRun(t, grace, "fetch", "-q", "origin")

	out, err := runAndSend(t, grace, "take", h)
	if err != nil {
		t.Fatalf("take: %v\n%s", err, out)
	}
	wt := filepath.Join(filepath.Dir(grace), filepath.Base(grace)+"-"+h)
	if _, err := os.Stat(wt); err != nil {
		t.Fatalf("no worktree at %s after take: %v\n%s", wt, err, out)
	}
	if !strings.Contains(out, "checked out in "+resolved(t, wt)) {
		t.Errorf("take output %q does not say where the branch went", out)
	}
}

func TestHandoverWithNoRemoteWritesNothing(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(t.TempDir(), "no-lanes"))
	dir := t.TempDir()
	gitRun(t, dir, "init", "--quiet")
	gitRun(t, dir, "config", "user.name", "ada")
	gitRun(t, dir, "config", "user.email", "ada@example.test")
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "create", "solo work"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	h := handleFromList(t, dir, "solo work")
	before := gitOut(t, dir, "status", "--porcelain")

	out, err := runCLI(t, dir, "handover", h, "grace")
	if err == nil || exitCode(err) != ExitError {
		t.Fatalf("handover with no remote: err %v, want exit %d\n%s", err, ExitError, out)
	}
	if after := gitOut(t, dir, "status", "--porcelain"); after != before {
		t.Errorf("status changed from %q to %q; a refused handover must write nothing", before, after)
	}
	if got := jsonCLI(t, dir, "show", h); got["assignee"] != nil && got["assignee"] != "" {
		t.Errorf("assignee %v after a refused handover, want none", got["assignee"])
	}
}

// ticketLine returns the first line starting with prefix in any ticket file of
// the board in dir, or "" when no ticket file has one.
func ticketLine(t *testing.T, dir, prefix string) string {
	t.Helper()
	repo := &gitref.Repo{Dir: dir}
	ids, err := repo.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		b, _, err := repo.ReadNewest(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, prefix) {
				return line
			}
		}
	}
	return ""
}

// assignedRow is the inbox row whose ticket carries commit, read from
// inbox --json as it stands.
func assignedRow(t *testing.T, dir, commit string) map[string]any {
	t.Helper()
	out, err := runCLI(t, dir, "inbox", "--json")
	if err != nil {
		t.Fatalf("inbox --json: %v\n%s", err, out)
	}
	var got struct {
		Entries []map[string]any `json:"entries"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, r := range got.Entries {
		tickets, _ := r["tickets"].([]any)
		for _, tk := range tickets {
			if m, ok := tk.(map[string]any); ok && m["commit"] == commit {
				return r
			}
		}
	}
	t.Fatalf("no inbox row for commit %s in %s", commit, out)
	return nil
}

// assignedEntry fetches in dir and returns the ticket of the inbox entry that
// carries commit: the handover's branch, commit and message as the receiver sees
// them in jaira inbox --json.
func assignedEntry(t *testing.T, dir, commit string) map[string]any {
	t.Helper()
	if out, err := runCLI(t, dir, "fetch"); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}
	out, err := runCLI(t, dir, "inbox", "--json")
	if err != nil {
		t.Fatalf("inbox --json: %v\n%s", err, out)
	}
	var got struct {
		Entries []struct {
			Tickets []map[string]any `json:"tickets"`
		} `json:"entries"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, r := range got.Entries {
		for _, tk := range r.Tickets {
			if tk["commit"] == commit {
				return tk
			}
		}
	}
	t.Fatalf("no inbox entry carries commit %s in %s", commit, out)
	return nil
}

func TestHandoverMessageReachesTheReceiverAndANewHandoverClearsIt(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace, h, branch := handOverSetup(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("baseline fetch: %v\n%s", err, out)
	}
	// The message is stored with its whitespace collapsed, as one line.
	if out, err := runAndSend(t, ada, "handover", h, "grace", "--message", "please   review\nthe branch"); err != nil {
		t.Fatalf("handover with a message: %v\n%s", err, out)
	}
	head := strings.TrimSpace(gitOut(t, ada, "rev-parse", "HEAD"))
	const want = "please review the branch"
	if line := ticketLine(t, ada, "handover-message:"); line != "handover-message: "+want {
		t.Errorf("ticket line %q, want the collapsed message", line)
	}
	got := assignedEntry(t, grace, head)
	if got["text"] != want || got["branch"] != branch || got["commit"] != head {
		t.Errorf("receiver's entry carries text %v, branch %v, commit %v; want %q, %s, %s", got["text"], got["branch"], got["commit"], want, branch, head)
	}
	if row := assignedRow(t, grace, head); row["written_by"] != "human" || row["note"] != messageNote {
		t.Errorf("row of a handover with a message carries written_by %v, note %v; want it marked as written by a person", row["written_by"], row["note"])
	}
	if out, err := runCLI(t, grace, "inbox"); err != nil || !strings.Contains(out, want) {
		t.Errorf("jaira inbox text output %q (err %v), want it to show the message", out, err)
	}

	// A handover without --message clears the message, so an old one never rides
	// on a new handover.
	gitRun(t, ada, "commit", "--allow-empty", "-q", "-m", "more work")
	if out, err := runAndSend(t, ada, "handover", h, "grace"); err != nil {
		t.Fatalf("second handover: %v\n%s", err, out)
	}
	head2 := strings.TrimSpace(gitOut(t, ada, "rev-parse", "HEAD"))
	if line := ticketLine(t, ada, "handover-message:"); line != "" {
		t.Errorf("ticket file still has %q after a handover without a message", line)
	}
	if row := assignedRow(t, grace, head2); row["written_by"] != nil {
		t.Errorf("row of a handover without a message carries written_by %v, want none", row["written_by"])
	}
	if got := assignedEntry(t, grace, head2); got["text"] != nil && got["text"] != "" {
		t.Errorf("second handover's entry carries text %v, want none", got["text"])
	}
}

// resolved is path as git names it: the worktree path in the output is built
// from git's toplevel, which is the long form on Windows (not RUNNER~1) and
// /private/var on macOS, while t.TempDir hands back the other spelling.
func resolved(t *testing.T, path string) string {
	t.Helper()
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("resolve %s: %v", path, err)
	}
	return p
}

// inboxText is the text of dir's one inbox entry of this kind after a fetch.
func inboxText(t *testing.T, dir, kind string) string {
	t.Helper()
	if out, err := runCLI(t, dir, "fetch"); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}
	for _, r := range jsonOf(t, dir, "inbox")["entries"].([]any) {
		if row := r.(map[string]any); row["kind"] == kind {
			text, _ := row["tickets"].([]any)[0].(map[string]any)["text"].(string)
			return text
		}
	}
	t.Fatalf("no %s entry in the inbox", kind)
	return ""
}

// A ticket goes over alone from any branch, the default one included, with its message and no
// branch, also not the one of an earlier handover.
func TestHandoverWithoutABranch(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace, h, _ := handOverSetup(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "handover", h, "grace", "--message", "first"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	head := gitOut(t, ada, "rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(ada, "tracked.txt"), []byte("not to be committed"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runAndSend(t, ada, "handover", h, "grace", "--no-branch", "--message", "nothing   done yet"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if now := gitOut(t, ada, "rev-parse", "HEAD"); now != head {
		t.Error("--no-branch committed something")
	}
	if line := ticketLine(t, ada, "handover-branch:"); line != "" {
		t.Errorf("the ticket still names %q", line)
	}
	if got := inboxText(t, grace, "assigned"); got != "nothing done yet" {
		t.Errorf("grace reads %q", got)
	}
	if out, err := runCLI(t, grace, "show", h); err != nil || !strings.Contains(out, "ada: nothing done yet") {
		t.Errorf("the ticket does not show the message: %v\n%s", err, out)
	}
}

// Both ways to take a ticket tell the holder why, in their inbox and on the ticket.
func TestTakingATicketTellsTheHolderWhy(t *testing.T) {
	for _, args := range [][]string{{"take"}, {"pull", "--steal"}} {
		t.Run(args[0], func(t *testing.T) {
			t.Setenv("JAIRA_USER", "")
			ada, grace, h, _ := handOverSetup(t)
			if out, err := runAndSend(t, grace, append(args, h, "--message", "you are\naway")...); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if got := inboxText(t, ada, "taken"); got != "you are away" {
				t.Errorf("ada reads %q", got)
			}
			if out, err := runCLI(t, ada, "inbox"); err != nil || !strings.Contains(out, "you are away") {
				t.Errorf("the list does not show it: %v\n%s", err, out)
			}
			out, err := runCLI(t, ada, "show", h)
			if err != nil || !strings.Contains(out, "took it over: you are away") || !strings.Contains(out, "over from ada: you are away") {
				t.Errorf("the ticket does not show it: %v\n%s", err, out)
			}
		})
	}
}

// A clone that has the ticket as a file takes it over all the same.
func TestStealTakesATicketWhoseFileIsHere(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace, h, _ := handOverSetup(t)
	if out, err := runAndSend(t, grace, "take", h); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runCLI(t, grace, "inbox", "--all"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "pull", "--steal", h, "--message", "- I need it"); err != nil || !strings.Contains(out, "taken over from grace") {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := inboxText(t, grace, "taken"); got != "- I need it" {
		t.Errorf("grace reads %q", got)
	}
}

// The holder is who the remote says, not an unsent write of this clone that knows nothing of it.
func TestTakingBesideAnUnsentWriteIsRefused(t *testing.T) {
	for _, args := range [][]string{{"take"}, {"pull", "--steal"}} {
		t.Run(args[0], func(t *testing.T) {
			t.Setenv("JAIRA_USER", "")
			ada, grace, h, _ := handOverSetup(t)
			if out, err := runCLI(t, grace, "fetch"); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if out, err := runAndSend(t, grace, "take", h); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if out, err := runCLI(t, ada, "set", h, "goal=not sent"); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			args = append(args, h, "--message", "need it")
			if out, err := runCLI(t, ada, args...); err == nil {
				t.Errorf("it says it went through:\n%s", out)
			}
			if out, err := runAndSend(t, ada, "fetch"); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if out, err := runAndSend(t, ada, args...); err != nil {
				t.Fatalf("after the fetch: %v\n%s", err, out)
			}
			if got := jsonOf(t, ada, "show", h)["assignee"]; got != "ada" {
				t.Errorf("it belongs to %v", got)
			}
			if got := inboxText(t, grace, "taken"); got != "need it" {
				t.Errorf("grace reads %q", got)
			}
		})
	}
}

// A ticket rejected on its ref is not taken with its file here, and the way back is said.
func TestStealOfARejectedTicketSaysHowItComesBack(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace, h, _ := handOverSetup(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, grace, "reject", h, "--why", "not needed", "--force"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "pull", "--steal", h); err != nil || !strings.Contains(out, "delete this file and pull again") {
		t.Errorf("%v\n%s", err, out)
	}
}

func TestHandingOverToNobodyIsRefused(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _, h, _ := handOverSetup(t)
	if out, err := runCLI(t, ada, "handover", h, " ", "--no-branch"); err == nil {
		t.Errorf("it went through:\n%s", out)
	}
}

func TestAMessageOfAPlainPullIsRefused(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	_, grace, h, _ := handOverSetup(t)
	if out, err := runCLI(t, grace, "pull", h, "--message", "x"); err == nil {
		t.Errorf("it went through:\n%s", out)
	}
}

// The one a ticket is taken from by handing it on is not shown what was written to the receiver.
func TestAMessageForTheReceiverIsNotShownAsAReasonForTheTakeover(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace, h, _ := handOverSetup(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, grace, "handover", h, "bob", "--no-branch", "--message", "for bob"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := inboxText(t, ada, "taken"); got != "" {
		t.Errorf("ada reads %q", got)
	}
}
