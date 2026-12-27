package identity

import (
	"slices"
	"testing"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

func TestActiveNamesEachPersonOnce(t *testing.T) {
	const list = "Sascha: alexander, sascha@example.test\nBerk: BeMuCa\n"
	for _, c := range []struct {
		name    string
		tickets []*ticket.Ticket
		authors []gitrepo.Author
		want    []string
	}{
		{"nobody", nil, nil, nil},
		{"tickets, under the listed name", []*ticket.Ticket{{Assignee: "alexander", Creator: "zoe"}, {Creator: " ZOE "}, {}}, nil, []string{"Sascha", "zoe"}},
		{"a listed email under an unknown name", nil, []gitrepo.Author{{Name: "Al", Email: "Sascha@example.test"}}, []string{"Sascha"}},
		{"an unknown name with the email of a listed name", nil, []gitrepo.Author{{Name: "Berk C", Email: "1+b@example.test"}, {Name: "bemuca", Email: "1+B@example.test"}}, []string{"Berk"}},
		{"an email two listed people share says nothing", nil, []gitrepo.Author{{Name: "BeMuCa", Email: "dev@example.test"}, {Name: "alexander", Email: "dev@example.test"}, {Name: "BeMuCa", Email: "dev@example.test"}, {Name: "guest", Email: "dev@example.test"}}, []string{"Berk", "guest", "Sascha"}},
		{"unknown names without an email", nil, []gitrepo.Author{{Name: "BeMuCa"}, {Name: "guest"}}, []string{"Berk", "guest"}},
		{"a ticket under a name only the email explains", []*ticket.Ticket{{Creator: "Berk C", Assignee: "1+b@example.test"}}, []gitrepo.Author{{Name: "Berk C", Email: "1+b@example.test"}, {Name: "BeMuCa", Email: "1+b@example.test"}}, []string{"Berk"}},
		{"a ticket assigned to the email of an unlisted author", []*ticket.Ticket{{Assignee: "G@example.test"}}, []gitrepo.Author{{Name: "guest", Email: "g@example.test"}, {Name: "Guest", Email: "g@example.test"}}, []string{"guest"}},
		{"a name two people commit under is neither", []*ticket.Ticket{{Creator: "vscode"}}, []gitrepo.Author{{Name: "vscode", Email: "b@example.test"}, {Name: "BeMuCa", Email: "b@example.test"}, {Name: "vscode", Email: "sascha@example.test"}}, []string{"Berk", "Sascha", "vscode"}},
		{"unlisted names sharing an email stay apart", nil, []gitrepo.Author{{Name: "x", Email: "root@localhost"}, {Name: "y", Email: "root@localhost"}}, []string{"x", "y"}},
		{"bots", []*ticket.Ticket{{Creator: "github-actions"}}, []gitrepo.Author{{Name: "dependabot[bot]", Email: "d@example.test"}, {Name: "Some App", Email: "7+some[bot]@users.noreply.github.com"}, {Name: "GitHub-Actions", Email: "ci@example.test"}}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Active(c.tickets, c.authors, Known(people.Parse([]byte(list)), nil, c.authors)); !slices.Equal(got, c.want) {
				t.Errorf("active %q, want %q", got, c.want)
			}
		})
	}
	one := []gitrepo.Author{{Name: "ada", Email: "ada@example.test"}}
	if got := Active(nil, one, Known(nil, nil, one)); !slices.Equal(got, []string{"ada"}) {
		t.Errorf("without a list: %q, want ada", got)
	}
}

// What the commits say about the person at the computer counts for them, listed
// or not, and the list itself is not changed.
func TestKnownKnowsThePersonHere(t *testing.T) {
	list := people.Parse([]byte("Sascha: alexander\n"))
	known := Known(list, []string{"ada", "ada@example.test"}, []gitrepo.Author{{Name: "Ada L", Email: "ada@example.test"}, {Name: "AL", Email: "s@example.test"}, {Name: "alexander", Email: "s@example.test"}})
	for name, want := range map[string]string{"Ada L": "ada", "ADA@example.test": "ada", "AL": "Sascha", "s@example.test": "Sascha"} {
		if got := known.Canonical(name); got != want {
			t.Errorf("%s is %s, want %s", name, got, want)
		}
	}
	if len(list.People) != 1 || len(list.People[0].Aliases) != 1 {
		t.Errorf("the list was changed: %+v", list.People)
	}
}
