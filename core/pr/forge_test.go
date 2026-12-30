package pr

import (
	"errors"
	"testing"
)

// Every way origin and jaira.forge settle the forge. ssh is what 'ssh -G'
// prints as hostname; empty: it must not be asked, "!": it fails.
func TestForgeOf(t *testing.T) {
	for _, c := range []struct {
		name, origin, set, ssh, fallback string
		want                             Forge
	}{
		{"alias of ssh.github.com", "github-jaira:me/jaira.git", "", "ssh.github.com", "", Forge{"github", "https://github.com/me/jaira", ""}},
		{"alias of github.com, ssh scheme", "ssh://git@work/me/jaira.git", "", "github.com", "", Forge{"github", "https://github.com/me/jaira", ""}},
		{"alias that looks like the host", "git@github.com-work:me/jaira.git", "", "github.com", "", Forge{"github", "https://github.com/me/jaira", ""}},
		{"alias named after the other forge", "gitlab-mirror:me/jaira.git", "", "github.com", "", Forge{"github", "https://github.com/me/jaira", ""}},
		{"alias of altssh.gitlab.com", "gl:g/s/p.git", "", "altssh.gitlab.com", "", Forge{"gitlab", "https://gitlab.com/g/s/p", "gitlab.com"}},
		{"alias of a GitLab of its own", "work:g/s/p.git", "", "GitLab.example.com", "", Forge{"gitlab", "https://gitlab.example.com/g/s/p", "gitlab.example.com"}},
		{"alias, jaira.forge the same", "github-jaira:me/jaira.git", "GitHub", "ssh.github.com", "", Forge{"github", "https://github.com/me/jaira", ""}},
		{"alias, jaira.forge the other", "work:me/jaira.git", "gitlab", "github.com", "", Forge{"gitlab", "work:me/jaira.git", ""}},
		{"a GitLab whose ssh goes elsewhere keeps its name", "git@gitlab.example.com:g/p.git", "", "gitlab-ssh.internal", "", Forge{"gitlab", "git@gitlab.example.com:g/p.git", ""}},
		{"GitHub Enterprise", "alice@ghe.example.com:team/app.git", "github", "10.0.0.5", "", Forge{"github", "ghe.example.com/team/app", "ghe.example.com"}},
		{"a GitLab's own name with a suffix", "git@gitlab.example.com-work:g/p.git", "", "gitlab.example.com", "", Forge{"gitlab", "https://gitlab.example.com/g/p", "gitlab.example.com"}},
		{"a dotted name in front of a GitLab: forge known, address kept", "git@code.work:g/p.git", "", "gitlab.example.com", "", Forge{"gitlab", "git@code.work:g/p.git", ""}},
		{"a host set to gitlab whose ssh goes elsewhere keeps its name", "git@code.example.com:g/p.git", "gitlab", "gitlab-ssh.example.com", "", Forge{"gitlab", "git@code.example.com:g/p.git", ""}},
		{"alias of a GitHub Enterprise", "ghe-work:team/app.git", "github", "ghe.example.com", "", Forge{"github", "ghe.example.com/team/app", "ghe.example.com"}},
		{"suffixed alias of a GitHub Enterprise", "git@ghe.example.com-work:team/app.git", "github", "ghe.example.com", "", Forge{"github", "ghe.example.com/team/app", "ghe.example.com"}},
		{"alias of a host only jaira.forge names", "code:g/p.git", "gitlab", "code.example.com", "", Forge{"gitlab", "https://code.example.com/g/p", "code.example.com"}},
		{"own name, short HostName", "git@gitlab.example.com:g/p.git", "", "gitlab", "", Forge{"gitlab", "git@gitlab.example.com:g/p.git", ""}},
		{"own GitHub Enterprise name, short HostName", "git@ghe.example.com:t/a.git", "github", "ghe", "", Forge{"github", "ghe.example.com/t/a", "ghe.example.com"}},
		{"own name the fallback settles", "git@code.example.com:g/p.git", "", "gitlab-ssh.internal", "gitlab", Forge{"gitlab", "git@code.example.com:g/p.git", ""}},
		{"what ssh names beats the fallback", "git@code.example.com:g/p.git", "", "gitlab.example.com", "github", Forge{"gitlab", "git@code.example.com:g/p.git", ""}},
		{"a fallback that is no forge changes nothing", "git@code.example.com:g/p.git", "", "gitlab.example.com", "gitea", Forge{"gitlab", "git@code.example.com:g/p.git", ""}},
		{"alias of a one-label GitLab", "work:g/p.git", "", "gitlab", "", Forge{"gitlab", "https://gitlab/g/p", "gitlab"}},
		{"alias of a one-label host, jaira.forge", "work:g/p.git", "gitlab", "code", "", Forge{"gitlab", "https://code/g/p", "code"}},
		{"alias of an address", "code:g/p.git", "gitlab", "10.0.0.5", "", Forge{"gitlab", "code:g/p.git", ""}},
		{"fallback in any case", "git@code.example.com:g/p.git", "", "code.example.com", "GitLab", Forge{"gitlab", "git@code.example.com:g/p.git", ""}},
		{"a fallback that is no forge is not needed", "git@github.com:me/jaira.git", "", "", "gitea", Forge{"github", "git@github.com:me/jaira.git", ""}},
		{"github.com asks no ssh", "git@github.com:me/jaira.git", "", "", "", Forge{"github", "git@github.com:me/jaira.git", ""}},
		{"https asks no ssh", "https://gitlab.example.com/g/p.git", "", "", "", Forge{"gitlab", "https://gitlab.example.com/g/p.git", ""}},
		{"unknown host, fallback", "git@code.example.com:g/p.git", "", "code.example.com", "gitlab", Forge{"gitlab", "git@code.example.com:g/p.git", ""}},
		{"alias wins over fallback", "hub:me/jaira.git", "", "github.com", "gitlab", Forge{"github", "https://github.com/me/jaira", ""}},
		{"github.com in the path of a GitLab", "https://gitlab.com/mirror/github.com-tools.git", "", "", "", Forge{"gitlab", "https://gitlab.com/mirror/github.com-tools.git", ""}},
		{"gitlab in the user name", "https://gitlab-bot:x@bitbucket.org/o/r.git", "", "", "", Forge{}},
		{"gitlab in the path, scp form", "git@code.example.com:gitlab/p.git", "", "code.example.com", "", Forge{}},
		{"gitlab only in a local path", "/srv/gitlab/o/r.git", "", "", "", Forge{}},
		{"no ssh", "hub:me/jaira.git", "", "!", "", Forge{}},
		{"unknown host", "git@code.example.com:g/p.git", "", "code.example.com", "", Forge{}},
		{"a host that would be an option", "-oProxyCommand=x:me/jaira.git", "", "", "", Forge{}},
		{"jaira.forge no forge", "git@github.com:me/jaira.git", "gitea", "", "", Forge{}},
		{"no origin", "", "", "", "", Forge{}},
		{"no origin, jaira.forge", "", "github", "", "", Forge{"github", "", ""}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &fake{rules: []rule{{key: ghOrigin, out: c.origin + "\n"}, {key: "git config jaira.forge", out: c.set + "\n"}}}
			if c.origin == "" {
				f.rules[0].err = exitErr{2, "No such remote"}
			}
			switch c.ssh {
			case "":
			case "!":
				f.rules = append(f.rules, rule{key: "ssh -G", err: errors.New("not found")})
			default:
				f.rules = append(f.rules, rule{key: "ssh -G -- ", out: "host x\nuser git\nhostname " + c.ssh + "\nport 443\n"})
			}
			got, err := ForgeOf(f.run, "", c.fallback)
			if got != c.want {
				t.Errorf("got %+v, %v; want %+v", got, err, c.want)
			}
			if (c.want == Forge{}) != errors.Is(err, ErrNoForge) {
				t.Errorf("err = %v", err)
			}
			if c.ssh == "" {
				for _, call := range f.calls {
					if len(call) > 3 && call[:4] == "ssh " {
						t.Errorf("asked %q", call)
					}
				}
			}
		})
	}
}

// Whatever ssh says, a forge that jaira.forge, else origin's own words named
// before aliases were looked up is still the answer; only a real host that
// names the other forge outweighs the words, never jaira.forge.
func TestForgeOfNeverLosesAForge(t *testing.T) {
	hosts := []string{"github-jaira", "gitlab", "gitlab-work", "work", "gitlab.work", "github.com-work", "git@gitlab.example.com", "code.example.com"}
	reals := []string{"", "github.com", "ssh.github.com", "gitlab.com", "altssh.gitlab.com", "gitlab.example.com", "code.example.com", "gitserver", "gitlab", "10.0.0.5"}
	for _, host := range hosts {
		for _, real := range reals {
			for _, set := range []string{"", "github", "gitlab"} {
				for _, fallback := range []string{"", "github", "gitlab"} {
					origin := host + ":g/p.git"
					f := &fake{rules: []rule{{key: ghOrigin, out: origin}, {key: "git config jaira.forge", out: set}, {key: "ssh -G", out: "hostname " + real + "\n"}}}
					if real == "" {
						f.rules[2].err = errors.New("no ssh")
					}
					want := set
					r, _ := parseRemote(origin)
					for _, w := range []string{namedBy(real), namedBy(r.Host), fallback} {
						if want == "" {
							want = w
						}
					}
					if got, err := ForgeOf(f.run, "", fallback); got.Forge != want || (want == "") != (err != nil) {
						t.Errorf("%s -> %q, jaira.forge %q, fallback %q: %+v, %v; want %q", origin, real, set, fallback, got, err, want)
					}
				}
			}
		}
	}
}

// ssh matches Host lines by case, so the alias goes as the URL spells it.
func TestForgeOfKeepsTheAliasCase(t *testing.T) {
	f := &fake{rules: []rule{{key: ghOrigin, out: "git@Work-GH:me/jaira.git"}, {key: "ssh -G -- Work-GH", out: "hostname github.com\n"}}}
	if got, err := ForgeOf(f.run, "", ""); err != nil || got.Forge != "github" {
		t.Fatalf("%+v, %v", got, err)
	}
}

// Behind an alias to a GitLab of its own glab api is told the host: it reads
// none off the remotes and would ask gitlab.com.
func TestStateBehindAnAliasOnGitLab(t *testing.T) {
	f := &fake{rules: []rule{
		{key: ghOrigin, out: "work:g/p.git"},
		{key: "ssh -G", out: "hostname gitlab.example.com\n"},
		{key: "glab repo view https://gitlab.example.com/g/p ", out: `{"id":1,"path_with_namespace":"g/p"}`},
		{key: "glab api --hostname gitlab.example.com projects/g%2Fp/merge_requests/7", out: `{"state":"merged"}`},
	}}
	if st, err := State(f.run, found, "", 7); err != nil || st != "merged" {
		t.Fatalf("State = %q, %v\n%q", st, err, f.calls)
	}
}
