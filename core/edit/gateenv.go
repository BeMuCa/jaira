package edit

import (
	"errors"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/shortpath"
	"github.com/BeMuCa/jaira/core/ticket"
)

// GateEnv assembles what the gates read, against board's lanes ("" is today's):
// the CLI, the terminal board and the web page judge a move on this one
// environment. people and pr are the caller's, so nothing here reads a process
// global — the page serves several repositories from one process.
//
// The tickets returned are every board's: a blocker or a parent may sit on
// another board. Warnings are what the caller may print and nothing stops for:
// unreadable ticket files and lane files that did not load.
func GateEnv(s *ticket.Store, board string, ppl *people.List, pr func(int) gate.PRWait) (env gate.Env, all []*ticket.Ticket, warnings []string, err error) {
	lanes, err := BoardLanes(s, board)
	if err != nil {
		return gate.Env{}, nil, nil, err
	}
	all, err = s.List()
	if err != nil {
		var pe *ticket.PartialError
		if !errors.As(err, &pe) {
			return gate.Env{}, nil, nil, err
		}
		// Unreadable tickets are surfaced but must not stop the command.
		warnings = append(warnings, pe.Error())
	}
	warnings = append(warnings, lanes.Warnings...)
	repo := &gitrepo.Repo{Dir: s.WorkTree()}
	// The index knows the logbook and the archive as well as the board, which
	// is what keeps a blocker from blocking forever once it is finished and
	// filed.
	ix := link.Build(s, lanes, all)
	return gate.Env{
		People:    ppl,
		Lanes:     lanes,
		All:       all,
		Satisfied: ix.Satisfied,
		// Reaches git only when the gate actually needs it: CheckAdvance calls
		// this closure only for a ticket recording no commits of its own, at
		// the requires-commits lane, never merely to render the board.
		DeriveCommits: DeriveCommits(s),
		// Asked only once DeriveCommits found nothing, at the same lane.
		CommitsElsewhere: func(t *ticket.Ticket) []string {
			branches, _ := repo.BranchesNamingTicket(t.ID)
			return branches
		},
		// Asks the forge only for a ticket whose blocked-by names a pull
		// request; the caller decides how, and how often.
		PR: pr,
		// Asks git only for a move into a lane a person releases.
		Hunt: func(t *ticket.Ticket) gate.HuntReport {
			return gate.HuntReport(repo.HuntCheck(t))
		},
		// Asks git only for a ticket on the short path that is moved on.
		Outgrown: func(t *ticket.Ticket) (string, error) {
			return shortpath.Outgrown(s.Root, s.WorkTree(), t, true)
		},
	}, all, warnings, nil
}
