package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/settings"
)

func writeWorkflow(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, ".github", "workflows", "ci.yml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("on: pull_request\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// 'jaira roles tests' sets the mode, the lane payload carries it, and in a
// repository without a CI for pull requests it says that affected applies.
func TestRolesTestsSetsTheMode(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	dir := lanesTestProject(t)
	h := fmt.Sprint(jsonCLI(t, dir, "create", "Export", "--goal", "g", "--context", "c", "--dod", "d")["handle"])

	origin := func(url string) {
		t.Helper()
		if out, err := exec.Command("git", "-C", dir, "remote", "add", "origin", url).CombinedOutput(); err != nil {
			t.Fatalf("git remote add: %v\n%s", err, out)
		}
	}
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	origin("https://github.com/o/r.git")
	p := jsonCLI(t, dir, "roles", "tests", "ci")
	if p["tests"] != settings.TestsAffected || p["tests_set"] != settings.TestsCI || !strings.Contains(fmt.Sprint(p["tests_source"]), "no CI for pull requests") {
		t.Errorf("ci without a CI: %v", p)
	}
	if out, err := runCLI(t, dir, "--json", "validate"); err != nil || !strings.Contains(out, "no CI for pull requests") {
		t.Errorf("validate does not say it: %v\n%s", err, out)
	}

	writeWorkflow(t, dir)
	if p = jsonCLI(t, dir, "roles", "tests", "ci", "--limit", "10m"); p["tests"] != settings.TestsCI || !strings.Contains(fmt.Sprint(p["tests_rule"]), "limit of 10m") {
		t.Errorf("ci with a CI: %v", p)
	}
	for _, args := range [][]string{{"show", h, "--for-lane", "review"}, {"roles", "list"}} {
		if got := jsonCLI(t, dir, args...); got["tests"] != settings.TestsCI || got["tests_rule"] != p["tests_rule"] {
			t.Errorf("%v: tests=%v rule=%v", args, got["tests"], got["tests_rule"])
		}
	}
	for _, args := range [][]string{{"some"}, {"ci", "--limit", "soon"}, {"affected", "--limit", "5m"}, {"--limit", "5m"}} {
		if _, err := runCLI(t, dir, append([]string{"roles", "tests"}, args...)...); exitCode(err) != ExitUsage {
			t.Errorf("%v: exit %d, want %d", args, exitCode(err), ExitUsage)
		}
	}
	if set, limit := settings.BoardTests(dir); set != settings.TestsCI || limit != "10m" {
		t.Errorf("a refused value changed the file: %q %q", set, limit)
	}
	if p = jsonCLI(t, dir, "roles", "tests", "all"); p["tests"] != settings.TestsAll {
		t.Errorf("all: %v", p)
	}
}

// Under .jaira/tests ci the CI of the pull request is the only run of the whole
// suite, so nothing merges until it is green for the commit that would merge.
func TestPRGateMergeWaitsForTheCIUnderTestsCI(t *testing.T) {
	dir, ticketIn, commit := prGateFixture(t)
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("remote", "add", "origin", "https://github.com/me/jaira.git")
	onBase(t, dir, settings.BoardLandPath(dir), "agent")
	onBase(t, dir, settings.BoardTestsPath(dir), "ci")
	git("rebase", "-q", "master")
	commit("feat(" + ticketIn("done") + "): the work")

	state, sha, open := "", "", true
	forgeURL := "https://github.com/me/jaira.git"
	oldRun, oldLook := prRun, prLook
	t.Cleanup(func() { prRun, prLook = oldRun, oldLook })
	prLook = func(string) (string, error) { return "/usr/bin/gh", nil }
	asked := false
	prRun = func(d, name string, args ...string) ([]byte, error) {
		line := name + " " + strings.Join(args, " ")
		switch {
		case line == "git remote get-url origin":
			return []byte(forgeURL + "\n"), nil
		case strings.HasPrefix(line, "git config"):
			return nil, prExit{1, ""}
		case name == "git":
			return oldRun(d, name, args...)
		case strings.HasPrefix(line, "gh repo view"):
			return []byte(`{"nameWithOwner":"me/jaira"}`), nil
		case strings.HasPrefix(line, "gh api graphql"):
			asked = true
			if !open {
				return []byte(listAnswer()), nil
			}
			return []byte(listAnswer(fmt.Sprintf(`{"number":7,"url":"https://x/7","state":"OPEN","headRepository":{"nameWithOwner":"me/jaira"},"head":{"nodes":[{"commit":{"oid":%q,"statusCheckRollup":%s}}]}}`, sha, state))), nil
		case strings.Contains(line, "/check-runs"):
			return []byte(`{"check_runs":[{"id":5,"name":"unit","conclusion":"failure"}]}`), nil
		case strings.Contains(line, "/jobs/5/logs"):
			return []byte("--- FAIL: TestExport (0.01s)\n"), nil
		}
		return nil, errors.New("unexpected: " + line)
	}
	gate := func() error {
		_, err := runCLI(t, dir, "roles", "pr-gate", "--merge", "master")
		return err
	}

	// Not held without a CI file, on a forge nobody named either.
	forgeURL = "https://git.example.com/o/r.git"
	if err := gate(); err != nil || asked {
		t.Fatalf("no CI, unknown forge: asked=%v, %v", asked, err)
	}
	forgeURL = "https://github.com/me/jaira.git"

	// No workflow on the base: nothing could ever turn green, affected applies.
	if err := gate(); err != nil || asked {
		t.Fatalf("no CI on the base: asked=%v, %v", asked, err)
	}
	git("checkout", "-q", "master")
	writeWorkflow(t, dir)
	if err := os.WriteFile(filepath.Join(dir, ".github", "workflows", "ci.yml"), []byte("on:\n  pull_request:\n    branches: [master]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", ".github")
	git("commit", "-qm", "chore: ci")
	git("update-ref", "refs/remotes/origin/master", "HEAD")
	git("checkout", "-q", "feat/x")
	git("rebase", "-q", "master")
	// A forge nobody named: the CI file holds the merge, and the address of
	// origin is not repeated with the credentials in it.
	forgeURL = "https://bot:SECRET@git.example.com/o/r.git"
	if err := gate(); !strings.Contains(fmt.Sprint(err), "git.example.com") || strings.Contains(fmt.Sprint(err), "SECRET") {
		t.Errorf("unknown forge: %v", err)
	}
	forgeURL = "https://github.com/me/jaira.git"

	// The base says all, the board here ci: the lanes went by ci.
	git("checkout", "-q", "master")
	git("rm", "-q", ".jaira/tests")
	git("commit", "-qm", "chore: all")
	git("checkout", "-q", "feat/x")
	open = false
	if _, reason := classify(gate()); reason != "ci_no_pull_request" {
		t.Errorf("ci on this board only: reason %q, want ci_no_pull_request", reason)
	}
	git("checkout", "-q", "master")
	git("reset", "-q", "--hard", "HEAD~1")
	git("checkout", "-q", "feat/x")

	// The branch cannot take the workflow or the mode away.
	git("rm", "-q", "-r", ".github", ".jaira/tests")
	commit("fix(" + ticketIn("done") + "): no more CI")
	head := git("rev-parse", "HEAD")

	// However the base is written, the CI is asked.
	open = false
	for _, base := range []string{"master", "origin/master", "refs/heads/master", "refs/remotes/origin/master", git("rev-parse", "master")} {
		_, err := runCLI(t, dir, "roles", "pr-gate", "--merge", base)
		if _, reason := classify(err); reason != "ci_no_pull_request" {
			t.Errorf("base %s: reason %q, want ci_no_pull_request", base, reason)
		}
	}

	for _, c := range []struct {
		state, sha   string
		open         bool
		reason, want string
	}{
		{`{"state":"SUCCESS"}`, head, true, "", ""},
		{`{"state":"FAILURE"}`, head, true, "ci_red", "unit: TestExport"},
		{`{"state":"PENDING"}`, head, true, "ci_running", "has not ended"},
		{`null`, head, true, "ci_none", "nothing ran"},
		{`{"state":"SUCCESS"}`, "0123456789012345678901234567890123456789", true, "ci_other_commit", "wait for its CI"},
		{`null`, head, false, "ci_no_pull_request", "no open pull request"},
	} {
		state, sha, open = c.state, c.sha, c.open
		err := gate()
		if c.reason == "" {
			if err != nil {
				t.Errorf("green: %v", err)
			}
			continue
		}
		code, reason := classify(err)
		if code != ExitValidation || reason != c.reason || !strings.Contains(fmt.Sprint(err), c.want) {
			t.Errorf("%s: exit %d %s: %v", c.reason, code, reason, err)
		}
	}
}
