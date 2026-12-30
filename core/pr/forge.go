package pr

import (
	"fmt"
	"net"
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
	set, _ := run(dir, "git", "config", "jaira.forge")
	forge := strings.ToLower(strings.TrimSpace(string(set)))
	url, aliased, real := origin, "", ""
	r, ok := parseRemote(origin)
	if ok && overSSH(origin) {
		real = realHost(run, dir, r)
		if named := namedBy(real); forge != "" && named != "" && named != forge {
			real = "" // jaira.forge says otherwise, and it wins
		}
		if isAlias(r.Host, real) {
			url, aliased = "https://"+real+"/"+r.Repo, real
		}
	}
	// An alias called gitlab still says so where the host behind it does not.
	for _, named := range []string{namedBy(real), namedBy(r.Host), strings.ToLower(strings.TrimSpace(fallback))} {
		if forge == "" {
			forge = named
		}
	}
	if forge != "github" && forge != "gitlab" {
		if noOrigin != nil {
			return Forge{}, errNoOrigin
		}
		// Without what stands before the @: a token in the URL must not reach a
		// screen, a CI log or an agent's transcript.
		return Forge{}, fmt.Errorf("%w: origin %s is neither GitHub nor GitLab — set git config jaira.forge github|gitlab", ErrNoForge, origin[strings.LastIndexByte(origin, '@')+1:])
	}
	if forge == "github" {
		repo, host := ghRepo(url)
		return Forge{Forge: forge, Repo: repo, Host: host}, nil
	}
	return Forge{Forge: forge, Repo: url, Host: aliased}, nil
}

// namedBy is the forge a host name names, or nothing. Only the host counts: a
// path or a user that says github.com or gitlab is somebody else's text.
func namedBy(host string) string {
	switch lower := strings.ToLower(host); {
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

// isAlias reports whether host, sent to real by ssh, is an alias that gh and
// glab have to be told the real host for. ssh may be sent to another machine
// for a real name too, and the tools are signed in to the name:
// gitlab.example.com stays although its HostName is gitlab-ssh.internal. So a
// host with a dot counts as a name of its own, unless github.com or gitlab.com
// is behind it or it is the real host with something added
// (ghe.example.com-work). An address is never what a tool is signed in to.
func isAlias(host, real string) bool {
	switch {
	case real == "" || real == host || net.ParseIP(real) != nil:
		return false
	case real == "github.com" || real == "gitlab.com" || !strings.Contains(host, "."):
		return true
	}
	return strings.Contains(real, ".") && strings.HasPrefix(host, real)
}

// realHost is where ssh goes for this remote's host, or nothing where that is
// known without asking or there is no ssh. 'ssh -G' prints what the config
// makes of a name without connecting. The hosts for ssh over port 443 are named
// as the forge itself: neither tool has a login for them.
func realHost(run Run, dir string, r remote) string {
	// A leading dash would be an option to ssh; git refuses such a host too.
	if isGitHub(r.Host) || r.Host == "gitlab.com" || strings.HasPrefix(r.Host, "-") {
		return ""
	}
	out, err := run(dir, "ssh", "-G", "--", r.written)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if v, ok := strings.CutPrefix(line, "hostname "); ok {
			host := strings.ToLower(strings.TrimSpace(v))
			switch {
			case isGitHub(host):
				return "github.com"
			case host == "altssh.gitlab.com":
				return "gitlab.com"
			}
			return host
		}
	}
	return ""
}

// isGitHub: every *.github.com is github.com to gh - ssh.github.com is its SSH
// over port 443.
func isGitHub(host string) bool {
	return host == "github.com" || strings.HasSuffix(host, ".github.com")
}
