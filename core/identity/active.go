package identity

import (
	"slices"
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

// Known is the people list with what this repository's commits add to it, for
// working out who is who and never written back: me are the names of the person
// at this computer (Aliases), nil to leave them out. A git name the list does not
// know belongs to the one listed person who commits with the same email (a merge
// pressed on GitHub is written under the name of the profile there), and an email
// belongs to the one person whose commits carry it. Where two people share a name
// or an email, it says nothing about either.
func Known(l *people.List, me []string, authors []gitrepo.Author) *people.List {
	known := &people.List{}
	if l != nil {
		for _, p := range l.People {
			p.Aliases = slices.Clone(p.Aliases)
			known.People = append(known.People, p)
		}
	}
	// give makes a name nobody has yet one of the person called owner.
	give := func(owner, name string) {
		if strings.TrimSpace(name) == "" || known.Find(name) != nil {
			return
		}
		p := known.Find(owner)
		if p == nil {
			known.People = append(known.People, people.Person{Name: owner})
			p = &known.People[len(known.People)-1]
		}
		if !Same(p.Name, name) {
			p.Aliases = append(p.Aliases, name)
		}
	}
	for _, name := range me {
		give(me[0], name)
	}

	namesOf, emailsOf := map[string][]string{}, map[string][]string{}
	var names, emails []string
	for _, a := range authors {
		name, email := strings.TrimSpace(a.Name), strings.ToLower(strings.TrimSpace(a.Email))
		if name == "" || email == "" || isBot(name) || isBot(email) {
			continue
		}
		if namesOf[email] == nil {
			emails = append(emails, email)
		}
		key := strings.ToLower(name)
		if emailsOf[key] == nil {
			names = append(names, name)
		}
		if !slices.Contains(emailsOf[key], email) {
			namesOf[email] = append(namesOf[email], name)
			emailsOf[key] = append(emailsOf[key], email)
		}
	}
	// Every name is judged against the list as it was, so their order is no matter.
	owners := map[string]string{}
	for _, name := range names {
		var persons []string
		for _, email := range emailsOf[strings.ToLower(name)] {
			if p := known.Find(email); p != nil {
				persons = append(persons, p.Name)
				continue
			}
			var here []string
			for _, n := range namesOf[email] {
				if p := known.Find(n); p != nil {
					here = append(here, p.Name)
				}
			}
			if owner := only(here); owner != "" {
				persons = append(persons, owner)
			}
		}
		owners[name] = only(persons)
	}
	for _, name := range names {
		if owners[name] != "" {
			give(owners[name], name)
		}
	}
	for _, email := range emails {
		var persons []string
		for _, n := range namesOf[email] {
			persons = append(persons, known.Canonical(n))
		}
		if owner := only(persons); owner != "" {
			give(owner, email)
		}
	}
	return known
}

// only is the one name in names, whatever its case, or "" for none or several.
func only(names []string) string {
	for _, n := range names {
		if !Same(n, names[0]) {
			return ""
		}
	}
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

// Active names who a board is working with now: whoever is assigned to or
// created one of the tickets, and the authors of the recent commits. known is
// the people list with these authors (Known). Bots are nobody, and a name that
// means nobody known is kept as it is.
func Active(tickets []*ticket.Ticket, authors []gitrepo.Author, known *people.List) []string {
	seen := map[string]bool{}
	var names []string
	add := func(name string) {
		name = known.Canonical(name)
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
	for _, a := range authors {
		if isBot(a.Email) {
			continue
		}
		byEmail := known.Find(a.Email)
		if byEmail != nil {
			add(byEmail.Name)
		}
		if byEmail == nil || known.Find(a.Name) != nil {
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
