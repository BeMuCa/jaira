package pr

import (
	"fmt"
	"strings"
)

// Forge is where a repository's pull requests are asked for, and how gh or
// glab is told the repository of its origin.
type Forge struct {
	// Forge is github or gitlab.
	Forge string `json:"forge"`
	// Repo is origin as the tool takes it: its URL, host/owner/repo on GitHub
	// Enterprise, https://<real host>/<path> where the URL names an ssh alias.
	// Empty without an origin.
	Repo string `json:"repo"`
	// Host is set where the tool has to be told the host as well, with
	// --hostname on every api call: on GitHub Enterprise, or gh asks
	// github.com, and behind an ssh alias on GitLab, which glab cannot read
	// off the remotes.
	Host string `json:"host"`
}

var errNoOrigin = fmt.Errorf("%w: this repository has no remote origin", ErrNoForge)

// ForgeOf is the one place that settles the forge of the repository in dir;
// reap.sh, land.sh, the cockpit and jaira-role-pr ask it through 'jaira roles
// forge'. git config jaira.forge wins, then the host of origin - the real one
// where origin names an alias of ~/.ssh/config - then fallback.
func ForgeOf(run Run, dir, fallback string) (Forge, error) {
	out, noOrigin := run(dir, "git", "remote", "get-url", "origin")
	origin := ""
	if noOrigin == nil {
		origin = strings.TrimSpace(string(out))
	}
	url, aliased := origin, ""
	if r, ok := parseRemote(origin); ok && overSSH(origin) {
		if aliased = realHost(run, dir, r); aliased != "" {
			url = "https://" + aliased + "/" + r.Repo
		}
	}
	set, _ := run(dir, "git", "config", "jaira.forge")
	forge := strings.ToLower(strings.TrimSpace(string(set)))
	if forge == "" {
		forge = namedBy(url)
	}
	if forge == "" {
		forge = fallback
	}
	if forge != "github" && forge != "gitlab" {
		if noOrigin != nil {
			return Forge{}, errNoOrigin
		}
		return Forge{}, fmt.Errorf("%w: origin %s is neither GitHub nor GitLab — set git config jaira.forge github|gitlab", ErrNoForge, origin)
	}
	if aliased != "" && namedBy(url) != forge {
		url, aliased = origin, "" // jaira.forge says otherwise, and it wins
	}
	if forge == "github" {
		repo, host := ghRepo(url)
		return Forge{Forge: forge, Repo: repo, Host: host}, nil
	}
	return Forge{Forge: forge, Repo: url, Host: aliased}, nil
}

// namedBy is the forge a remote URL names, or nothing.
func namedBy(url string) string {
	switch lower := strings.ToLower(url); {
	case strings.Contains(lower, "github.com"):
		return "github"
	case strings.Contains(lower, "gitlab"):
		return "gitlab"
	}
	return ""
}

// overSSH reports whether git reaches this remote through ssh, and so through
// ~/.ssh/config: an ssh scheme, or the scp form, which has none.
func overSSH(url string) bool {
	scheme, _, ok := strings.Cut(url, "://")
	return !ok || strings.Contains(strings.ToLower(scheme), "ssh")
}

// realHost is the GitHub or GitLab host an ssh alias stands for, or nothing
// where the host is no alias, stands for another host, or there is no ssh.
// 'ssh -G' prints what the config makes of a name without connecting. The
// hosts for ssh over port 443 are named as the forge itself: neither tool has
// a login for them.
func realHost(run Run, dir string, r remote) string {
	// A leading dash would be an option to ssh; git refuses such a host too.
	if isGitHub(r.Host) || r.Host == "gitlab.com" || strings.HasPrefix(r.Host, "-") {
		return ""
	}
	out, err := run(dir, "ssh", "-G", "--", r.written)
	if err != nil {
		return ""
	}
	host := ""
	for _, line := range strings.Split(string(out), "\n") {
		if v, ok := strings.CutPrefix(line, "hostname "); ok {
			host = strings.ToLower(strings.TrimSpace(v))
			break
		}
	}
	switch {
	case isGitHub(host):
		return "github.com"
	case host == "gitlab.com" || host == "altssh.gitlab.com":
		return "gitlab.com"
	case strings.Contains(host, "gitlab") && !(strings.Contains(r.Host, "gitlab") && strings.Contains(r.Host, ".")):
		return host
	}
	// A GitLab's own name (gitlab.example.com) stays, whatever machine ssh
	// is sent to for it: the name is the one glab is signed in to.
	return ""
}

// isGitHub: every *.github.com is github.com to gh - ssh.github.com is its SSH
// over port 443.
func isGitHub(host string) bool {
	return host == "github.com" || strings.HasSuffix(host, ".github.com")
}
