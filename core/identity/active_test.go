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
		{"an unknown name of a listed GitHub account", nil, []gitrepo.Author{{Name: "Berk C", Email: "1+b@users.noreply.github.com"}, {Name: "bemuca", Email: "1+B@users.noreply.github.com"}}, []string{"Berk"}},
		{"that name on a ticket, too", []*ticket.Ticket{{Creator: "Berk C"}}, []gitrepo.Author{{Name: "Berk C", Email: "1+b@users.noreply.github.com"}, {Name: "BeMuCa", Email: "1+b@users.noreply.github.com"}}, []string{"Berk", "Berk C"}},
		{"an email others may share says nothing", nil, []gitrepo.Author{{Name: "BeMuCa", Email: "dev@example.test"}, {Name: "guest", Email: "dev@example.test"}}, []string{"Berk", "guest"}},
		{"unknown names without an email", nil, []gitrepo.Author{{Name: "BeMuCa"}, {Name: "guest"}}, []string{"Berk", "guest"}},
		{"bots", []*ticket.Ticket{{Creator: "github-actions"}}, []gitrepo.Author{{Name: "dependabot[bot]", Email: "d@example.test"}, {Name: "Some App", Email: "7+some[bot]@users.noreply.github.com"}, {Name: "GitHub-Actions", Email: "ci@example.test"}}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Active(c.tickets, c.authors, people.Parse([]byte(list))); !slices.Equal(got, c.want) {
				t.Errorf("active %q, want %q", got, c.want)
			}
		})
	}
	if got := Active(nil, []gitrepo.Author{{Name: "ada", Email: "ada@example.test"}}, nil); !slices.Equal(got, []string{"ada"}) {
		t.Errorf("without a list: %q, want ada", got)
	}
}
