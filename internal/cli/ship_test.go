package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/worker"
)

func shipsWith(t *testing.T, dir, id string) string {
	t.Helper()
	return jsonOf(t, dir, "show", id)["ships_with"].(string)
}

func TestShipCommandsAndATicketIsInOneShipment(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("JAIRA_USER", "ada")
	mustCLI(t, dir, "init")
	a := createTicket(t, dir, "first")
	b := createTicket(t, dir, "second")
	c := createTicket(t, dir, "third")

	mustCLI(t, dir, "ship", "create", "Batch One", a, b)
	if got := shipsWith(t, dir, a); got != "batch-one" {
		t.Fatalf("ships_with = %q, want batch-one", got)
	}
	for args, want := range map[string]string{
		"create batch-one " + c: "exists",
		"add other " + c:        "no shipment",
		"create other " + a:     "is in the shipment",
		"rm other " + a:         "not in the shipment",
	} {
		out, err := runCLI(t, dir, append([]string{"ship"}, strings.Fields(args)...)...)
		if err == nil || !strings.Contains(err.Error()+out, want) {
			t.Errorf("ship %s: %v %s, want a refusal saying %q", args, err, out, want)
		}
	}
	mustCLI(t, dir, "ship", "add", "batch-one", c)

	got := jsonOf(t, dir, "ship", "show", "batch-one")
	if got["total"].(float64) != 3 || got["done"].(float64) != 0 {
		t.Errorf("show = %v, want 0 of 3", got)
	}
	out, err := runCLI(t, dir, "show", a)
	if err != nil || !strings.Contains(out, "batch-one (0 of 3 done)") {
		t.Errorf("show does not name the shipment: %v\n%s", err, out)
	}
	out, err = runCLI(t, dir, "list")
	if err != nil || !strings.Contains(out, "[ships batch-one 0/3]") {
		t.Errorf("list does not name the shipment: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "ship", "ls"); err != nil || !strings.Contains(out, "batch-one (0 of 3 done)") {
		t.Errorf("ship ls: %v\n%s", err, out)
	}
	row := jsonOf(t, dir, "list")["tickets"].([]any)[0].(map[string]any)
	if sh, _ := row["shipment"].(map[string]any); sh == nil || sh["total"].(float64) != 3 {
		t.Errorf("list --json row has no shipment: %v", row)
	}
}

func TestShipRmTakesOutWhatNeedsTheTicket(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("JAIRA_USER", "ada")
	mustCLI(t, dir, "init")
	a := createTicket(t, dir, "hangs")
	b := createTicket(t, dir, "needs it", "--blocked-by", a)
	c := createTicket(t, dir, "needs that", "--blocked-by", b)
	d := createTicket(t, dir, "free")
	mustCLI(t, dir, "ship", "create", "batch", a, b, c, d)

	got := jsonOf(t, dir, "ship", "rm", "batch", a)
	if n := len(got["removed"].([]any)); n != 3 {
		t.Errorf("removed %v, want the ticket and the two that need it", got["removed"])
	}
	for id, want := range map[string]string{a: "", b: "", c: "", d: "batch"} {
		if got := shipsWith(t, dir, id); got != want {
			t.Errorf("%s ships with %q, want %q", id, got, want)
		}
	}
}

func TestTwoClonesAddingToAShipmentLoseNone(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	t.Setenv("JAIRA_NO_SNAPSHOT", "1")
	one := cloneWithRemotes(t, "")
	mustCLI(t, one, "init")
	first := createTicket(t, one, "first")
	a := createTicket(t, one, "second")
	b := createTicket(t, one, "third")
	send := func(dir string, args ...string) {
		t.Helper()
		if out, err := runAndSend(t, dir, append([]string{"ship"}, args...)...); err != nil {
			t.Fatalf("ship %v: %v\n%s", args, err, out)
		}
	}
	send(one, "create", "batch", first)
	mustCLI(t, one, "share")
	gitRun(t, one, "add", "-A")
	gitRun(t, one, "commit", "--quiet", "--allow-empty", "-m", "board")
	gitRun(t, one, "push", "--quiet", "origin", "HEAD")
	two := cloneOf(t, strings.TrimSpace(gitOut(t, one, "remote", "get-url", "origin")))
	gitRun(t, two, "config", "user.name", "bob")
	gitRun(t, two, "config", "user.email", "bob@example.test")
	mustCLI(t, two, "fetch")

	// Neither has seen what the other writes.
	send(one, "add", "batch", a)
	send(two, "add", "batch", b)
	mustCLI(t, one, "fetch")
	mustCLI(t, two, "fetch")

	for _, dir := range []string{one, two} {
		if got := jsonOf(t, dir, "ship", "show", "batch")["total"].(float64); got != 3 {
			t.Errorf("%s sees %v tickets, want 3", dir, got)
		}
	}
	if _, _, err := (&gitref.Repo{Dir: two}).ReadNewest(a); err != nil {
		t.Errorf("clone two lost %s: %v", a, err)
	}
}

// One bug hunt over a shipment reads every member's change, and what it says is
// on every member, which is what the gate reads.
func TestOneHuntOverAShipmentCountsForEveryMember(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("JAIRA_USER", "ada")
	git := func(args ...string) { gitRun(t, dir, args...) }
	git("init", "-q")
	git("config", "user.name", "ada")
	git("config", "user.email", "ada@example.test")
	git("commit", "-q", "--allow-empty", "-m", "init")
	mustCLI(t, dir, "init")
	a := createTicket(t, dir, "first")
	b := createTicket(t, dir, "second")
	mustCLI(t, dir, "ship", "create", "batch", a, b)
	git("add", "-A")
	git("commit", "-q", "-m", "chore: board")
	ha, hb := a[len(a)-6:], b[len(b)-6:]
	commit := func(file, msg string) {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("package a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", file)
		git("commit", "-q", "-m", msg)
	}
	commit("a.go", "feat("+ha+"): a")
	commit("b.go", "feat("+hb+"): b")

	read := func() (out struct {
		Read        string   `json:"read"`
		Whole       []string `json:"whole"`
		ClosingLine string   `json:"closing_line"`
	}) {
		t.Helper()
		raw, err := runCLI(t, dir, "hunt", ha, "--json")
		if err != nil {
			t.Fatalf("hunt: %v\n%s", err, raw)
		}
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("%v\n%s", err, raw)
		}
		return out
	}
	plan := read()
	if strings.Join(plan.Whole, " ") != "a.go b.go" {
		t.Fatalf("the hunt reads %v, want both members' files", plan.Whole)
	}
	out, err := runCLI(t, dir, "note", ha, plan.ClosingLine)
	if err != nil || !strings.Contains(out, "Noted on "+hb) {
		t.Fatalf("the closing line did not reach %s: %v\n%s", hb, err, out)
	}
	for _, h := range []string{ha, hb} {
		out, err := runCLI(t, dir, "hunt", h)
		if err != nil || !strings.Contains(out, "read: nothing") {
			t.Errorf("hunt %s after the closing line: %v\n%s", h, err, out)
		}
		hunt := jsonOf(t, dir, "show", h, "--brief")["bughunt"].(map[string]any)
		if hunt["state"] != "ok" {
			t.Errorf("the gate of %s reads %v, want ok", h, hunt)
		}
	}
	// An ordinary note stays on the ticket it was written on.
	mustCLI(t, dir, "note", ha, "just a note")
	if out, _ := runCLI(t, dir, "show", hb); strings.Contains(out, "just a note") {
		t.Errorf("an ordinary note reached %s", hb)
	}
}

// A member that joins after the hunt brings files no reading listed.
func TestAHuntReadsWhatAJoinedMemberCommittedBefore(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("JAIRA_USER", "ada")
	git := func(args ...string) { gitRun(t, dir, args...) }
	git("init", "-q")
	git("config", "user.name", "ada")
	git("config", "user.email", "ada@example.test")
	git("commit", "-q", "--allow-empty", "-m", "init")
	mustCLI(t, dir, "init")
	a := createTicket(t, dir, "first")
	b := createTicket(t, dir, "second")
	git("add", "-A")
	git("commit", "-q", "-m", "chore: board")
	ha, hb := a[len(a)-6:], b[len(b)-6:]
	for file, h := range map[string]string{"b.go": hb, "a.go": ha} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("package a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", file)
		git("commit", "-q", "-m", "feat("+h+"): x")
	}
	mustCLI(t, dir, "ship", "create", "batch", a)
	raw := jsonOf(t, dir, "hunt", ha)
	mustCLI(t, dir, "note", ha, raw["closing_line"].(string))
	mustCLI(t, dir, "ship", "add", "batch", b)
	got := jsonOf(t, dir, "hunt", ha)
	if got["read"] != "fix" || len(got["whole"].([]any)) != 1 || got["whole"].([]any)[0] != "b.go" {
		t.Errorf("hunt after b joined = %v, want b.go read whole", got)
	}
}

// One review over the common diff: the reviewer moves each ticket of the
// group with its own outputs, and each passes its gate on the shared commit.
func TestOneReviewOverAGroupPassesTheGateOfEveryTicket(t *testing.T) {
	dir, _, commit := prGateFixture(t)
	var hs []string
	for _, title := range []string{"first", "second"} {
		h := fmt.Sprint(jsonCLI(t, dir, "create", title, "--goal", "g", "--context", "c", "--dod", "d")["handle"])
		mustCLI(t, dir, "dod", h, "1", "--done", "--proof", "p")
		mustCLI(t, dir, "set", h, "outcome-what=w", "outcome-why=y", "outcome-resolves=r")
		mustCLI(t, dir, "move", h, "--to", "review", "--force")
		hs = append(hs, h)
	}
	mustCLI(t, dir, "ship", "create", "batch", hs[0], hs[1])
	commit("feat(" + hs[0] + ", " + hs[1] + "): the common work")
	for _, h := range hs {
		mustCLI(t, dir, "set", h, "review-summary=read the common diff", "review-gaps=note: none", "review-verdict=accept", "review-check=nothing to try")
		mustCLI(t, dir, "move", h, "--to", "signoff")
		if got := jsonCLI(t, dir, "show", h)["status"]; got != "signoff" {
			t.Errorf("%s is in %v, want signoff", h, got)
		}
	}
}

// A closing line counts only for a ticket whose code it lists: a member the
// hunter did not read stays unread.
func TestAClosingLineIsNotCopiedToUnreadCode(t *testing.T) {
	dir, _, commit := prGateFixture(t)
	var hs []string
	for _, title := range []string{"first", "second"} {
		hs = append(hs, fmt.Sprint(jsonCLI(t, dir, "create", title, "--goal", "g", "--context", "c", "--dod", "d")["handle"]))
	}
	mustCLI(t, dir, "ship", "create", "batch", hs[0], hs[1])
	commit("feat(" + hs[0] + "): a")
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "--short", "HEAD"))
	line := "bughunt: done at " + head + " - 0 findings; files: nothing.go"
	for _, when := range []string{"before it has code", "with code the line does not list"} {
		out, err := runCLI(t, dir, "note", hs[0], line)
		if err != nil || !strings.Contains(out, "Not on "+hs[1]) {
			t.Fatalf("%s: %v\n%s", when, err, out)
		}
		commit("feat(" + hs[1] + "): b")
	}
	if out, _ := runCLI(t, dir, "show", hs[1]); strings.Contains(out, "bughunt:") {
		t.Errorf("an unread member got the closing line:\n%s", out)
	}
}

// A new group does not join the shipment its first ticket left behind.
func TestANewGroupNeverTakesAnExistingName(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("JAIRA_USER", "ada")
	gitRun(t, dir, "init", "-q")
	mustCLI(t, dir, "init")
	a, b, c := createTicket(t, dir, "a"), createTicket(t, dir, "b"), createTicket(t, dir, "c")
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	was := g.dir
	g.dir = dir
	defer func() { g.dir = was }()
	first, err := groupTickets(s, []string{a, b})
	if err != nil {
		t.Fatal(err)
	}
	mustCLI(t, dir, "ship", "rm", first, a[len(a)-6:])
	g.dir = dir
	second, err := groupTickets(s, []string{a, c})
	if err != nil || second == first {
		t.Fatalf("the new group is %q, the old one %q: %v", second, first, err)
	}
}

// A worker of several tickets is not restarted for one of them: the refusal
// names all of them, the folder's ticket first, and the start that takes them.
func TestNoRestartOfAWorkerOfSeveralTickets(t *testing.T) {
	ctx := context.Background()
	if err := noRestartOfAGroup(ctx, worker.Record{Ticket: "AB12CD"}); err != nil {
		t.Errorf("a worker of one ticket: %v", err)
	}
	for name, rec := range map[string]worker.Record{
		"asked for the first":  {Ticket: "AB12CD", Also: "EF34GH", Worktree: t.TempDir()},
		"asked for the second": {Ticket: "EF34GH", Also: "ab12cd", Started: "ab12cd", Worktree: t.TempDir()},
	} {
		err := noRestartOfAGroup(ctx, rec)
		if err == nil || !strings.Contains(err.Error(), "jaira worker start AB12CD EF34GH --branch") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// The closing line is judged against the work tree the hunt read, which on a
// board not shared is not where the board is.
func TestAClosingLineFromALinkedWorktreeReachesTheMembers(t *testing.T) {
	dir, _, _ := prGateFixture(t)
	var hs []string
	for _, title := range []string{"first", "second"} {
		hs = append(hs, fmt.Sprint(jsonCLI(t, dir, "create", title, "--goal", "g", "--context", "c", "--dod", "d")["handle"]))
	}
	mustCLI(t, dir, "ship", "create", "batch", hs[0], hs[1])
	wt := filepath.Join(t.TempDir(), "wt")
	gitRun(t, dir, "worktree", "add", "-q", "-b", "work", wt)
	for i, h := range hs {
		file := []string{"a.go", "b.go"}[i]
		if err := os.WriteFile(filepath.Join(wt, file), []byte("package a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitRun(t, wt, "add", file)
		gitRun(t, wt, "commit", "-q", "-m", "feat("+h+"): "+file)
	}
	head := strings.TrimSpace(gitOut(t, wt, "rev-parse", "--short", "HEAD"))
	out, err := runCLI(t, wt, "note", hs[0], "bughunt: done at "+head+" - 0 findings; files: a.go b.go")
	if err != nil || !strings.Contains(out, "Noted on "+hs[1]) {
		t.Fatalf("%v\n%s", err, out)
	}
}
