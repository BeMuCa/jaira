package identity

import (
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// RecentAuthors is who committed to the repository at dir in the last 30 days,
// one entry per commit: the authors Active is asked with. It reads the git
// history, so a caller that must not wait runs it beside its work.
func RecentAuthors(dir string) []gitrepo.Author {
	repo := gitrepo.Repo{Dir: dir}
	return repo.RecentAuthors("30.days")
}

// Active names who a board is working with now, as the people list gives them:
// whoever is assigned to or created one of the tickets, and the given authors.
// Bots are nobody. A name the list does not know is kept as it is, unless it is
// an author's whose email says who they are: the list knows the email, or other
// commits with it carry the name of exactly one listed person (a merge pressed on
// GitHub is written under the name of the profile there).
func Active(tickets []*ticket.Ticket, authors []gitrepo.Author, l *people.List) []string {
	seen := map[string]bool{}
	var names []string
	add := func(name string) {
		name = l.Canonical(name)
		key := strings.ToLower(name)
		if name == "" || seen[key] || isBot(name) {
			return
		}
		seen[key] = true
		names = append(names, name)
	}
	for _, t := range tickets {
		add(t.Assignee)
		add(t.Creator)
	}
	// owner is the listed person who commits with an email, "" for two of them.
	owner := map[string]string{}
	for _, a := range authors {
		if p := l.Find(a.Name); p != nil && a.Email != "" {
			email := strings.ToLower(a.Email)
			if have, ok := owner[email]; ok && have != p.Name {
				owner[email] = ""
			} else {
				owner[email] = p.Name
			}
		}
	}
	for _, a := range authors {
		if isBot(a.Email) {
			continue
		}
		byEmail := l.Find(a.Email)
		if byEmail != nil {
			add(byEmail.Name)
		}
		if l.Find(a.Name) != nil || byEmail == nil && owner[strings.ToLower(a.Email)] == "" {
			add(a.Name)
		}
	}
	sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
	return names
}

// isBot tells a program from a person by a git name or email: GitHub marks its
// apps with [bot] in one of them, and github-actions is the name workflows
// commit under with an email of their own choosing.
func isBot(who string) bool {
	who = strings.ToLower(who)
	return strings.Contains(who, "[bot]") || who == "github-actions"
}
