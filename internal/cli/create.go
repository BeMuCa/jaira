package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// newTicket is what a ticket is created from. Only Title is needed here; what
// else a caller insists on is its own rule.
type newTicket struct {
	Title, Goal, Context, Assignee string
	// Mine assigns it to whoever creates it where Assignee and the board's
	// template name nobody.
	Mine        bool
	Lane, Board string
	// BoardGiven says Board was chosen, "" included: the template's then does
	// not count.
	BoardGiven bool
	Tier, Body string
	// Model is the ticket's own model and effort, see ticket.FieldModel.
	Model string
	// ShortPath is ticket.ShortPathBugfix or "", ShortPathWhy its reason.
	ShortPath, ShortPathWhy string
	// Follows is a ticket, followsNone for none, or "" for the one the
	// checked-out branch is named after.
	Follows, Parent               string
	DoD, BlockedBy, Related, Tags []string
}

// madeTicket is a ticket makeTicket wrote, with what a caller says of it.
type madeTicket struct {
	Ticket                *ticket.Ticket
	Lanes                 *lane.Set
	Target, Board         string
	FollowsID, FromBranch string // FromBranch: the branch that gave FollowsID
	TagNotes, TagsNew     []string
}

// makeTicket is the one way a ticket is made from fields: 'jaira create' and
// the form of 'jaira web' both call it, so the two write the same file. It
// reads nothing the process keeps for its own command, because the page serves
// several boards at once.
//
// A madeTicket beside an error means the ticket's file is there and a later
// step failed.
func makeTicket(s *ticket.Store, who *people.List, n newTicket, now time.Time) (*madeTicket, error) {
	board, body, assignee := n.Board, n.Body, n.Assignee
	own, err := settings.ParseModel(n.Model)
	if err != nil {
		return nil, fail(ExitUsage, "bad_model", "%v", err)
	}
	tplBody, tplFields, tplLists, hasTemplate := templateBody(s, n.Title)
	// A template may name the board. Taken here rather than with its
	// other fields, because the board decides which lanes there are.
	if !n.BoardGiven && body == "" {
		board = tplFields[ticket.FieldBoard]
	}
	delete(tplFields, ticket.FieldBoard)
	lanes, err := boardLanes(s, board)
	if err != nil {
		return nil, err
	}
	board, _ = lane.NormalizeBoard(board)
	target := n.Lane
	if target == "" {
		target = lanes.NewTicketLane()
	}
	if _, ok := lanes.Get(target); !ok {
		return nil, fail(ExitUsage, "no_such_lane", "no lane %q is installed; available: %s", target, strings.Join(lanes.IDs(), ", "))
	}

	// A follows: link is only worth writing if it resolves: a dead
	// reference is worse than none, because it looks like a trail exists.
	// Load accepts an unambiguous prefix, so a handle works here, and it
	// is normalised to the full id so the link matches on both sides.
	followsID, fromBranch := "", ""
	switch strings.TrimSpace(n.Follows) {
	case followsNone:
	case "":
		followsID, fromBranch = gitrepo.BranchTicket(s)
	default:
		src, err := s.Load(n.Follows)
		if err != nil {
			return nil, err
		}
		followsID = src.ID
	}
	// Same rule for parent and related: a link is worth writing only
	// once it resolves, and it is stored as the full id so both sides
	// match however it was typed.
	// Resolved through the same path 'jaira set' uses, which reaches
	// past the board: a finished epic is in the logbook, and being
	// unable to file a child under it there would make the parent
	// link useless exactly when the work grows.
	parentID := ""
	if strings.TrimSpace(n.Parent) != "" {
		full, err := resolveRef(s, n.Parent)
		if err != nil {
			return nil, err
		}
		parentID = full
	}
	// blocked-by is resolved like every other link: a handle stored
	// as typed matched nothing and blocked forever.
	blockerIDs := make([]string, 0, len(n.BlockedBy))
	for _, ref := range n.BlockedBy {
		if strings.TrimSpace(ref) == "" {
			continue
		}
		full, err := resolveBlocker(s, ref)
		if err != nil {
			return nil, err
		}
		blockerIDs = append(blockerIDs, full)
	}
	relatedIDs := make([]string, 0, len(n.Related))
	for _, ref := range n.Related {
		if strings.TrimSpace(ref) == "" {
			continue
		}
		full, err := resolveRef(s, ref)
		if err != nil {
			return nil, err
		}
		relatedIDs = append(relatedIDs, full)
	}

	me := s.Actor
	// A captured ticket belongs to nobody: capturing and claiming are two
	// acts, and the claim happens when someone pulls the ticket into work
	// (the move assigns the mover, see the move command). A board template
	// naming an assignee is an explicit choice and still wins here, as
	// does an explicit --assignee.
	if assignee == "" {
		if v, ok := tplFields[ticket.FieldAssignee]; ok && strings.TrimSpace(v) != "" {
			assignee = v
		}
	}
	// --mine is the opt-in, and it stays an opt-in: it says "I am taking
	// this one", which is a claim, and a claim is exactly what capture is
	// not. An explicit --assignee still wins, since naming someone is
	// more specific than naming yourself.
	if assignee == "" && n.Mine {
		assignee = me
	}
	// A person is stored under their jaira name, whichever of their
	// names the caller typed, so the file says what the board shows.
	assignee = who.Canonical(assignee)

	// The frontmatter field is one string and the body checklist is the
	// list: core/gate reads DoDItems when there are any and only falls
	// back to the scalar when there are none (core/gate/gate.go,
	// fieldFilled). So the first criterion goes in the field to keep a
	// one-line summary where every reader of the frontmatter looks, and
	// every criterion goes in the checklist, which is what the gate
	// actually counts. No new field, no list frontmatter.
	dod := ""
	if len(n.DoD) > 0 {
		dod = n.DoD[0]
	}
	fields := map[string]string{
		ticket.FieldID:        ticket.NewID(now),
		ticket.FieldTitle:     n.Title,
		ticket.FieldStatus:    target,
		ticket.FieldCreator:   me,
		ticket.FieldAssignee:  assignee,
		ticket.FieldGoal:      n.Goal,
		ticket.FieldContext:   n.Context,
		ticket.FieldDoD:       dod,
		ticket.FieldFollows:   followsID,
		ticket.FieldParent:    parentID,
		ticket.FieldModelTier: n.Tier,
		ticket.FieldModel:     strings.TrimSpace(own.Model + " " + own.Effort),

		ticket.FieldShortPath:    strings.TrimSpace(n.ShortPath),
		ticket.FieldShortPathWhy: strings.TrimSpace(n.ShortPathWhy),

		ticket.FieldCreatedAt: ticket.FormatTime(now),
		ticket.FieldUpdatedAt: ticket.FormatTime(now),
	}
	// Today's board writes no board: line, so a ticket created on it
	// is the same file it always was.
	if board != "" {
		fields[ticket.FieldBoard] = board
	}
	// Tags are normalized before they are written, so the board never
	// carries "UI" and "ui" as two subjects, and registered before the
	// ticket exists — a name typed here is a name the vocabulary now has,
	// exactly as if 'jaira tag' had been used.
	tagNames, tagNotes, err := normalizeTags(n.Tags)
	if err != nil {
		return nil, err
	}
	lists := map[string][]string{
		ticket.FieldBlockedBy: blockerIDs,
		ticket.FieldTags:      tagNames,
		ticket.FieldRelated:   relatedIDs,
		ticket.FieldCommits:   nil,
	}
	// `ready` is a derived convenience recording whether the promotion
	// gate is satisfied, so the board can render without re-deriving. It
	// is written up front to keep field order canonical; the gate itself
	// remains the authority on every move.
	// Readiness is recomputed from the written file below; this initial
	// value only avoids an extra write for the common fully-specified case.
	fields[ticket.FieldReady] = fmt.Sprintf("%t",
		n.Goal != "" && dod != "" && n.Context != "" && assignee != "")

	// A new ticket is born with the section headings a human will fill in.
	// The definition of done is a checklist rather than a sentence because
	// that is how acceptance criteria are actually written — and because a
	// ticked box is a human act, which is what lets the terminal lane
	// require evidence a model cannot manufacture.
	if body == "" {
		if hasTemplate {
			// The template's body has its own checklist. What this ticket has to
			// fulfil goes behind it, or it would be said nowhere.
			body = tplBody
			for _, item := range n.DoD {
				if strings.TrimSpace(item) == "" {
					continue
				}
				if body, err = ticket.AddItem(body, ticket.SectionDoD, item); err != nil {
					return nil, err
				}
			}
			for k, v := range tplFields {
				// An explicit flag always beats a template default.
				if cur, set := fields[k]; !set || strings.TrimSpace(cur) == "" {
					fields[k] = v
				}
			}
			for k, v := range tplLists {
				if _, set := lists[k]; !set {
					lists[k] = v
				}
			}
		} else {
			db, _ := lane.LoadDefaultBoard()
			body = ticket.NewBody(n.Title, n.DoD, lane.ResolveOptions(lanes, db))
		}
	}
	// After the template, which may preset both.
	if err := checkShortPath(lanes, fields[ticket.FieldShortPath], fields[ticket.FieldShortPathWhy]); err != nil {
		return nil, err
	}
	t, err := gate.Create(s, lanes, fields, lists, body)
	if t == nil {
		return nil, createRefused(err)
	}
	c := &madeTicket{Ticket: t, Lanes: lanes, Target: target, Board: board, FollowsID: followsID, FromBranch: fromBranch, TagNotes: tagNotes}
	if err != nil {
		return c, createRefused(err)
	}
	c.TagsNew, _, err = registerTags(s, tagNames, -1)
	return c, err
}
