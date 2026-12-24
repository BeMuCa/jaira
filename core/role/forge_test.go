package role

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// sshStub is an ssh that reads cfg instead of ~/.ssh/config; without a real
// ssh on the machine it fails, as a missing one does.
func sshStub(cfg string) string {
	real, err := exec.LookPath("ssh")
	if err != nil {
		return "#!/usr/bin/env bash\nexit 127\n"
	}
	return "#!/usr/bin/env bash\nexec '" + real + "' -F '" + cfg + "' \"$@\"\n"
}

func needSSH(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("ssh"); err != nil {
		t.Skipf("no ssh on this machine: %v", err)
	}
}

// ZK21KT: origin through a Host of ~/.ssh/config, as a deploy key needs it.
// gh cannot reach the alias, so it is asked for the real address.
func TestReapLooksUpAnSSHAlias(t *testing.T) {
	t.Parallel()
	needSSH(t)
	r := newReapRig(t)
	r.git(t, r.repo, "remote", "set-url", "origin", "github-jaira:someone/jaira.git")
	if out := r.run(t, r.repo, "reap.sh"); !strings.Contains(out, "kept AB12CD: cannot tell the forge from origin") {
		t.Errorf("an alias of no config, want today's line, got:\n%s", out)
	}
	r.write(t, r.sshcfg, "Host github-jaira\n  HostName ssh.github.com\n  Port 443\n")
	gh := filepath.Join(filepath.Dir(r.closed), "bin", "gh")
	b, err := os.ReadFile(gh)
	if err != nil {
		t.Fatal(err)
	}
	r.write(t, gh, strings.Replace(string(b), "repo view git@github.com:someone/jaira.git ", "repo view https://github.com/someone/jaira ", 1))
	r.mergedAt(t, r.git(t, r.wt, "rev-parse", "HEAD"))
	if out := r.run(t, r.repo, "reap.sh", "--dry-run"); !strings.Contains(out, "would remove "+r.wt) {
		t.Errorf("behind the alias, want the merged ticket reaped, got:\n%s", out)
	}
	r.git(t, r.repo, "config", "jaira.forge", "gitlab")
	if out := r.run(t, r.repo, "reap.sh", "--dry-run"); !strings.Contains(out, "asking gitlab about") {
		t.Errorf("jaira.forge says gitlab, want it asked, got:\n%s", out)
	}
}

// glab works the project out from the remotes, and an alias is no host it
// knows: it is told host and project.
func TestReapTellsGlabTheProjectBehindAnSSHAlias(t *testing.T) {
	t.Parallel()
	needSSH(t)
	r := newReposRig(t)
	r.write(t, r.sshcfg, "Host work\n  HostName gitlab.example.com\n")
	r.git(t, r.sub, "remote", "set-url", "origin", "work:group/team/sub.git")
	r.run(t, r.repo, "reap.sh", "--dry-run")
	b, err := os.ReadFile(filepath.Join(r.tmp, "asked"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "sub api graphql --hostname gitlab.example.com -F p=group/team/sub -f query="; !strings.Contains(string(b), want) {
		t.Errorf("want %q, got:\n%s", want, b)
	}
	// Alone, the board's repository is asked per branch.
	r.git(t, r.repo, "remote", "set-url", "origin", "work:group/jaira.git")
	if err := os.Remove(filepath.Join(r.repo, ".jaira", "repos")); err != nil {
		t.Fatal(err)
	}
	glab := filepath.Join(r.tmp, "bin", "glab")
	r.write(t, glab, "#!/usr/bin/env bash\necho \"$*\" >> '"+r.tmp+"/listed'\n[ \"$1\" = repo ] && exec cat '"+r.tmp+"/forked'\necho '[]'\n")
	r.write(t, filepath.Join(r.tmp, "forked"), `{"forked_from_project":{"path_with_namespace":"team/app"}}`)
	r.run(t, r.repo, "reap.sh", "--dry-run")
	if b, _ = os.ReadFile(filepath.Join(r.tmp, "listed")); !strings.Contains(string(b), "--merged -R https://gitlab.example.com/team/app -F json") {
		t.Errorf("a fork: want glab told the parent, got:\n%s", b)
	}
	if err := os.Remove(filepath.Join(r.tmp, "forked")); err != nil {
		t.Fatal(err)
	}
	r.run(t, r.repo, "reap.sh", "--dry-run")
	if b, _ = os.ReadFile(filepath.Join(r.tmp, "listed")); !strings.Contains(string(b), "--merged -R https://gitlab.example.com/group/jaira -F json") {
		t.Errorf("want glab told the project, got:\n%s", b)
	}
}

// The role reads the forge off 'jaira roles forge' and never off the raw
// remote, which may be an ssh alias gh and glab cannot reach.
func TestPRRoleAsksJairaForTheForge(t *testing.T) {
	b, err := File("jaira-role-pr", "SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\njaira roles forge --json", "\ngh repo view <repo> --json", "\nglab repo view <repo> -F json"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("SKILL.md lacks %q", want)
		}
	}
	if strings.Contains(string(b), "git remote get-url origin") {
		t.Error("SKILL.md reads the raw remote of origin again")
	}
}

// land.sh names no host in its gh calls, so a GitHub Enterprise origin is
// refused before gh asks github.com for a repository of the same name.
func TestLandRefusesGitHubEnterprise(t *testing.T) {
	r := newLandRig(t, "agent", false)
	wt := r.clone(t, r.ticket(t, "done"))
	r.git(t, wt, "config", "jaira.forge", "github")
	r.git(t, wt, "remote", "set-url", "origin", "https://ghe.example.com/team/app.git")
	if out, code := r.land(t, wt); code != 2 || !strings.Contains(out, "not on github.com") {
		t.Errorf("exit %d, want 2 before gh is asked:\n%s", code, out)
	}
}
