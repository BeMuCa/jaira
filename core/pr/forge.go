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
	url, aliased := origin, ""
	if r, ok := parseRemote(origin); ok && overSSH(origin) {
		if host := aliasOf(run, dir, r, forge, fallback != ""); host != "" {
			url, aliased = "https://"+host+"/"+r.Repo, host
		}
	}
	if forge == "" {
		forge = namedBy(url)
	}
	if forge == "" {
		forge = strings.ToLower(strings.TrimSpace(fallback))
	}
	if forge != "github" && forge != "gitlab" {
		if noOrigin != nil {
			return Forge{}, errNoOrigin
		}
		return Forge{}, fmt.Errorf("%w: origin %s is neither GitHub nor GitLab — set git config jaira.forge github|gitlab", ErrNoForge, origin)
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

// aliasOf is the host an ssh alias stands for, or nothing where the remote's
// host is a name of its own. set is jaira.forge.
//
// ssh may be sent to another machine for a real name too, and gh and glab are
// signed in to the name: gitlab.example.com stays although its HostName is
// gitlab-ssh.internal. So only what cannot be such a name is an alias:
//   - it stands for github.com or gitlab.com,
//   - it has no dot (work), or carries the real host in front (ghe.example.com-work),
//   - it names no forge, the real host does, and nobody has named one: neither
//     jaira.forge nor the caller's fallback (told).
//
// A HostName without a dot, or an address, is a machine and never a forge's name.
//
// An alias with a dot that names a GitLab (gitlab.work) looks like a real name
// and stays as well; one without a dot (gitlab) is always taken for an alias.
func aliasOf(run Run, dir string, r remote, set string, told bool) string {
	host := realHost(run, dir, r)
	named := namedBy(host)
	switch {
	case !strings.Contains(host, ".") || host == r.Host || net.ParseIP(host) != nil:
		return ""
	case set != "" && named != "" && named != set:
		return "" // jaira.forge says otherwise, and it wins
	case host == "github.com" || host == "gitlab.com",
		!strings.Contains(r.Host, "."), strings.HasPrefix(r.Host, host),
		set == "" && !told && named != "" && namedBy(r.Host) == "":
		return host
	}
	return ""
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
