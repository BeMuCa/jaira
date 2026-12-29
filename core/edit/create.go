package edit

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Spec is what a new ticket is made from. Everything but Title is optional:
// capture should be cheap. Follows names a ticket (a handle, a prefix or an id)
// and is resolved here; the caller decides whether there is one.
type Spec struct {
	Title, Goal, Context, Assignee, Creator string
	// Fallback is the assignee when neither Assignee nor the board's template
	// names one: --mine is the opt-in, since capturing and claiming are two acts.
	Fallback                                 string
	Lane, Board, Tier, Body, Follows, Parent string
	DoD, BlockedBy, Related, Tags            []string
	// Question, Mode and BlockedReason are written with the ticket, so a
	// caller that has them needs no second write that could fail on its own.
	Question, Mode, BlockedReason string
	// ShortPath is ticket.ShortPathBugfix or "", ShortPathWhy its reason.
	ShortPath, ShortPathWhy string
}

// Created is a ticket that was made, with what the caller says about it.
type Created struct {
	Ticket   *ticket.Ticket
	Lanes    *lane.Set
	Target   string
	FollowID string
	TagNotes []string
	TagNew   []string
}

// Create makes a ticket in the lane new ones go to or in Spec.Lane, on
// Spec.Board; "" leaves the board to the template, or to today's. A link is
// worth writing only once it resolves, a person is stored under their jaira
// name, tags are normalised and registered, and a board template, if the board
// has one, supplies the body and the defaults no flag gave.
//
// *gate.NotCreated is the board's rule for new tickets saying no: nothing was
// written, and the caller words what is missing.
//
// An error always means this was not a success. A Created beside it means the
// ticket's file exists all the same, and a later step failed.
func Create(s *ticket.Store, who *people.List, sp Spec, now time.Time) (*Created, error) {
	var err error
	clean := func(what string, text *string) {
		if err == nil {
			*text, err = CleanText(what, *text)
		}
	}
	line := func(what string, text *string) {
		if err == nil {
			*text, err = CleanLine(what, *text)
		}
	}
	line("the title", &sp.Title)
	clean("the goal", &sp.Goal)
	clean("the context", &sp.Context)
	clean("the body", &sp.Body)
	line("the assignee", &sp.Assignee)
	line("the tier", &sp.Tier)
	clean("the short path's reason", &sp.ShortPathWhy)
	clean("the question", &sp.Question)
	clean("the waiting-on reason", &sp.BlockedReason)
	if err == nil {
		sp.Mode, err = CheckMode(sp.Mode)
	}
	sp.DoD = append([]string(nil), sp.DoD...)
	for i := range sp.DoD {
		line("the definition of done", &sp.DoD[i])
	}
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(sp.Title) == "" {
		return nil, refuse(Usage, "usage", "a ticket needs a title")
	}
	title, goal, contextV, body, dods := sp.Title, sp.Goal, sp.Context, sp.Body, sp.DoD

	tplBody, tplFields, tplLists, hasTemplate := templateBody(s, title)
	// A template may name the board. Taken here rather than with its other
	// fields, because the board decides which lanes there are.
	if sp.Board == "" && body == "" {
		sp.Board = tplFields[ticket.FieldBoard]
	}
	delete(tplFields, ticket.FieldBoard)
	lanes, err := BoardLanes(s, sp.Board)
	if err != nil {
		return nil, err
	}
	board, _ := lane.NormalizeBoard(sp.Board)
	target := sp.Lane
	if target == "" {
		target = lanes.NewTicketLane()
	}
	if _, ok := lanes.Get(target); !ok {
		return nil, refuse(Usage, "no_such_lane", "no lane %q is installed; available: %s", target, strings.Join(lanes.IDs(), ", "))
	}

	followsID := ""
	if strings.TrimSpace(sp.Follows) != "" {
		// Through ResolveRef like Parent: the ticket a follow-up comes from is
		// often already filed away in the logbook.
		if followsID, err = ResolveRef(s, sp.Follows); err != nil {
			return nil, err
		}
	}
	// Resolved through the same path 'jaira set' uses, which reaches past the
	// board: a finished epic is in the logbook, and being unable to file a child
	// under it there would make the parent link useless exactly when the work
	// grows.
	parentID := ""
	if strings.TrimSpace(sp.Parent) != "" {
		if parentID, err = ResolveRef(s, sp.Parent); err != nil {
			return nil, err
		}
	}
	blockerIDs := make([]string, 0, len(sp.BlockedBy))
	for _, ref := range sp.BlockedBy {
		if strings.TrimSpace(ref) == "" {
			continue
		}
		full, err := ResolveBlocker(s, ref)
		if err != nil {
			return nil, err
		}
		blockerIDs = append(blockerIDs, full)
	}
	relatedIDs := make([]string, 0, len(sp.Related))
	for _, ref := range sp.Related {
		if strings.TrimSpace(ref) == "" {
			continue
		}
		full, err := ResolveRef(s, ref)
		if err != nil {
			return nil, err
		}
		relatedIDs = append(relatedIDs, full)
	}

	// A captured ticket belongs to nobody unless the board's template or the
	// caller says otherwise.
	assignee := sp.Assignee
	if assignee == "" {
		if v, ok := tplFields[ticket.FieldAssignee]; ok && strings.TrimSpace(v) != "" {
			assignee = v
		}
	}
	if assignee == "" {
		assignee = sp.Fallback
	}
	assignee = who.Canonical(assignee)

	// The frontmatter field is one string and the body checklist is the list:
	// core/gate reads DoDItems when there are any and only falls back to the
	// scalar when there are none. So the first criterion goes in the field to
	// keep a one-line summary where every reader of the frontmatter looks, and
	// every criterion goes in the checklist, which is what the gate counts.
	dod := ""
	if len(dods) > 0 {
		dod = dods[0]
	}
	fields := map[string]string{
		ticket.FieldID:            ticket.NewID(now),
		ticket.FieldTitle:         title,
		ticket.FieldStatus:        target,
		ticket.FieldCreator:       sp.Creator,
		ticket.FieldAssignee:      assignee,
		ticket.FieldGoal:          goal,
		ticket.FieldContext:       contextV,
		ticket.FieldDoD:           dod,
		ticket.FieldFollows:       followsID,
		ticket.FieldParent:        parentID,
		ticket.FieldModelTier:     sp.Tier,
		ticket.FieldQuestion:      sp.Question,
		ticket.FieldMode:          sp.Mode,
		ticket.FieldBlockedReason: sp.BlockedReason,
		ticket.FieldShortPath:     strings.TrimSpace(sp.ShortPath),
		ticket.FieldShortPathWhy:  strings.TrimSpace(sp.ShortPathWhy),
		ticket.FieldCreatedAt:     ticket.FormatTime(now),
		ticket.FieldUpdatedAt:     ticket.FormatTime(now),
	}
	// Today's board writes no board: line, so a ticket created on it is the
	// same file it always was.
	if board != "" {
		fields[ticket.FieldBoard] = board
	}
	// Tags are normalised before they are written, so the board never carries
	// "UI" and "ui" as two subjects, and registered once the ticket exists — a
	// name typed here is a name the vocabulary now has.
	tagNames, tagNotes, err := NormalizeTags(sp.Tags)
	if err != nil {
		return nil, err
	}
	lists := map[string][]string{
		ticket.FieldBlockedBy: blockerIDs,
		ticket.FieldTags:      tagNames,
		ticket.FieldRelated:   relatedIDs,
		ticket.FieldCommits:   nil,
	}
	// `ready` is a derived convenience, written up front to keep field order
	// canonical and recomputed from the gate once the ticket exists.
	fields[ticket.FieldReady] = "false"

	// A new ticket is born with the section headings a human will fill in. The
	// definition of done is a checklist because that is how acceptance criteria
	// are actually written — and because a ticked box is a human act, which is
	// what lets the terminal lane require evidence a model cannot manufacture.
	if body == "" {
		if hasTemplate {
			// The template's body has its own checklist. What this ticket has to
			// fulfil goes behind it, or it would be said nowhere.
			body = tplBody
			for _, item := range dods {
				if strings.TrimSpace(item) == "" {
					continue
				}
				if body, err = ticket.AddItem(body, ticket.SectionDoD, item); err != nil {
					return nil, err
				}
			}
			for k, v := range tplFields {
				// An explicit value always beats a template default.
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
			body = ticket.NewBody(title, dods, lane.ResolveOptions(lanes, db))
		}
	}
	// After the template, which may preset both.
	if err := checkShortPath(lanes, fields[ticket.FieldShortPath], fields[ticket.FieldShortPathWhy]); err != nil {
		return nil, err
	}
	t, err := gate.Create(s, lanes, fields, lists, body)
	if t == nil {
		return nil, err
	}
	made := &Created{Ticket: t, Lanes: lanes, Target: target, FollowID: followsID, TagNotes: tagNotes}
	if err != nil {
		return made, err
	}
	ready, err := refreshReady(s, t.ID)
	if ready != nil {
		made.Ticket = ready
	}
	if err != nil {
		return made, err
	}
	made.TagNew, _, err = tag.Register(s, tagNames, -1)
	return made, err
}

// templateBody returns the board's own ticket template if it has one.
//
// A board that already has a house style for tickets — a Jira export, a team
// convention, a different language — should keep it. jaira only requires the
// frontmatter it manages and a recognisable definition-of-done heading, so the
// rest of the shape is the board's business, not the tool's.
//
// The title placeholder is the first level-one heading, which is also what jaira
// falls back to when a ticket has no title field.
func templateBody(s *ticket.Store, title string) (string, map[string]string, map[string][]string, bool) {
	for _, name := range []string{"template.md", "TEMPLATE.md"} {
		raw, err := os.ReadFile(filepath.Join(s.Root, ticket.DirName, name))
		if err != nil {
			continue
		}
		body := string(raw)
		// A template's frontmatter is the board's defaults — a Jira export's
		// type, labels and epic link, say. Keys jaira manages itself are ignored;
		// everything else is copied onto the new ticket, which is the only reason
		// a template with frontmatter is worth having.
		defaults := map[string]string{}
		listDefaults := map[string][]string{}
		if d, err := ticket.ParseDoc(raw); err == nil {
			body = d.Body()
			for _, k := range d.Keys() {
				if managedField(k) {
					continue
				}
				if v, ok, err := d.Scalar(k); err == nil && ok && strings.TrimSpace(v) != "" {
					defaults[k] = v
					continue
				}
				// Labels and similar collections are as much a board default as
				// a scalar is, and dropping them would lose exactly the fields a
				// Jira export exists to carry.
				if items, err := d.List(k); err == nil && len(items) > 0 {
					listDefaults[k] = items
				}
			}
		}
		out := make([]string, 0, 32)
		replaced := false
		for _, line := range strings.Split(body, "\n") {
			if !replaced && strings.HasPrefix(line, "# ") {
				out = append(out, "# "+title)
				replaced = true
				continue
			}
			out = append(out, line)
		}
		if !replaced {
			out = append([]string{"# " + title, ""}, out...)
		}
		return strings.TrimLeft(strings.Join(out, "\n"), "\n"), defaults, listDefaults, true
	}
	return "", nil, nil, false
}

// managedField reports whether jaira writes this key itself, in which case a
// template must not be able to preset it — an id or a status from a template
// would be wrong on every ticket made from it.
func managedField(k string) bool {
	switch k {
	case ticket.FieldID, ticket.FieldStatus, ticket.FieldReady,
		ticket.FieldCreatedAt, ticket.FieldUpdatedAt, ticket.FieldTitle,
		ticket.FieldCreator, ticket.FieldClaimedBy, ticket.FieldClaimedAt,
		// An approval preset by a template would let every new ticket
		// through a requires-approval gate no person opened.
		ticket.FieldApproved:
		return true
	}
	return false
}
