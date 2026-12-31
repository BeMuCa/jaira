package ticket

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Frontmatter field names. These are the API — they appear in every ticket file
// and in git diffs, so they are stable and referenced by name everywhere rather
// than being spelled inline.
const (
	FieldID        = "id"
	FieldTitle     = "title"
	FieldStatus    = "status"
	FieldReady     = "ready"
	FieldCreator   = "creator"
	FieldAssignee  = "assignee"
	FieldGoal      = "goal"
	FieldContext   = "context"
	FieldDoD       = "definition-of-done"
	FieldBlockedBy = "blocked-by"
	// FieldShipsWith names the shipment a ticket goes out with: tickets that
	// are tested, accepted and merged together carry the same name (core/ship).
	FieldShipsWith = "ships-with"
	FieldCommits   = "commits"
	FieldModelTier = "model-tier"
	// FieldModel names the model, and optionally the effort, this ticket's
	// worker starts on: "sonnet" or "sonnet high". It goes before the
	// project's and the machine's choice. Empty: they decide.
	FieldModel      = "model"
	FieldExecutedBy = "executed-by"
	FieldCreatedAt  = "created-at"
	FieldUpdatedAt  = "updated-at"
	// FieldUpdatedBy is who wrote the most recent change, beside when it
	// happened. Several people and several agent sessions write the same store,
	// and updated-at alone says a ticket moved under you without saying who
	// moved it — which is the thing you actually need before touching it.
	FieldUpdatedBy = "updated-by"
	FieldQuestion  = "question"
	FieldClaimedBy = "claimed-by"

	// FieldAssignedBy is who set the current assignee. It is stamped by the
	// write path when the assignee changes to a name, so a handed-over ticket
	// reads "alex -> berkc" and the receiver knows who to ask.
	FieldAssignedBy = "assigned-by"
	// FieldHandoverBranch and FieldHandoverCommit name the branch and commit
	// a handover left behind, so the receiver can pull the work where it was
	// left.
	FieldHandoverBranch = "handover-branch"
	FieldHandoverCommit = "handover-commit"
	// FieldHandoverMessage is the note the person who handed the ticket over
	// wrote for the receiver. One line; absent when the handover had none.
	FieldHandoverMessage = "handover-message"

	// FieldMode says how this ticket is to be worked, not what it contains.
	// Empty is the default: lanes run autonomously. "conversational" says a
	// person asked to read along — the worker shows its diff after each
	// definition-of-done item and still commits itself at the end of the lane.
	// An answered design question does not set it.
	//
	// It sits on the ticket rather than in the line that starts the worker so
	// that it survives a killed session: a fresh worker reads the mode off
	// disk, where a typed argument would be gone and the run would silently be
	// autonomous again.
	//
	// Nothing clears it automatically. The mode is a statement about the
	// ticket ("decisions were open here"), not about one lane, so it holds
	// through critique and testing too; a person clears it with
	// 'jaira set <id> mode='.
	FieldMode      = "mode"
	FieldClaimedAt = "claimed-at"

	// FieldBoard names the board whose lanes this ticket runs through: a
	// directory under .jaira/boards/ (see core/lane.LoadBoard). Absent or
	// empty is the board the repository has always had, .jaira/lanes/ — which
	// is why a board from before there were several needs no migration.
	// Changing boards is this one line rather than a rename, so it never
	// meets a concurrent edit as a rename/modify conflict.
	FieldBoard = "board"

	// The outcome is three flat keys rather than a nested mapping. Nesting would
	// force the writer to rewrite an indented block to change one field, and the
	// merge driver resolves per top-level key — flat keys keep both operations
	// single-line, which is the whole point of the format.
	FieldOutcomeWhat     = "outcome-what"
	FieldOutcomeWhy      = "outcome-why"
	FieldOutcomeResolves = "outcome-resolves"

	// FieldExternal is where a plugin records what a ticket mirrors in another
	// system, as '<id>:<key>' (docs/PLUGINS.md). jaira never interprets it.
	FieldExternal = "external"

	// FieldFollows links a follow-up ticket back to the one whose review produced
	// it, so the trail from "this was not finished" to "this is the rest" is not
	// lost the moment the first ticket closes.
	FieldFollows = "follows"

	// FieldBlockedReason is why a ticket is parked in the blocked lane. blocked-by
	// covers the case where the blocker is another ticket; this covers everything
	// else — a vendor, a decision, an environment — which is the majority and
	// which the board otherwise records nowhere. A blocked ticket whose reason is
	// unrecorded is the one a board loses: it looks the same on day one and on
	// day ninety.
	FieldBlockedReason = "blocked-reason"

	// FieldParkedFrom is the lane a ticket was in when it was parked. Parking
	// returns work to the lane it left, and a gate judging the move out of the
	// parking lane needs to know which lane that was: without it a ticket could
	// walk around a lane's receipt by going through blocked.
	FieldParkedFrom = "parked-from"

	// FieldReviewVerdict is the reviewer's conclusion, kept separate from
	// outcome-resolves. The implementer writes what it believes it achieved and
	// the reviewer judges the diff; storing both in one field destroys the pair
	// the sign-off view exists to show.
	FieldReviewVerdict = "review-verdict"

	// FieldReviewSummary is what the change actually does, read off the diff.
	// The verdict alone is a judgement with no account of what was judged; a
	// later reader needs the summary to know what shipped without re-reading
	// the diff themselves.
	FieldReviewSummary = "review-summary"

	// FieldReviewGaps is what the reviewer found missing or unconvincing. It
	// must be filled even when there is nothing to report — "none" is a valid
	// answer, an empty field is not — because an empty field must always mean
	// "nobody looked", never "nothing found".
	FieldReviewGaps = "review-gaps"

	// FieldReviewCheck is how to check the change by hand: run this, then that,
	// then look at this. Every other review field is an account of what
	// happened; this one is the only thing the reader can act on, and without it
	// signing off means either trusting the account or reconstructing the steps
	// from the diff. Written for someone who knows none of what the reviewer
	// knows — see the writing register the create and note helps carry.
	FieldReviewCheck = "review-check"

	// FieldRound counts the ticket's rounds: 1 until work is first sent back
	// to an earlier lane, one more with every send-back after (core/move). A
	// review field is only as current as the round it was written in, and the
	// loop lanes rewrite review-gaps every round while review-verdict waits for
	// the review: without a count nobody can tell whether the two belong
	// together. Absent means 1, so a ticket from before the field is round 1.
	FieldRound = "round"

	// FieldReviewRound is the round review-verdict was written in, stamped by
	// the write itself. Absent means unknown — a verdict from before the field
	// — and a reader treats the verdict as it always did.
	FieldReviewRound = "review-round"

	// FieldReviewVerdictGaps is review-gaps as it stood beside the verdict,
	// copied by the write of either in the verdict's own round. From the next
	// round on the loop lanes rewrite review-gaps (optimize lists what it
	// removed), so without the copy a verdict left standing has lost its
	// findings. Absent: a verdict from before the field.
	FieldReviewVerdictGaps = "review-verdict-gaps"

	// FieldBlockerRule is the one sentence that says what on this ticket is a
	// blocker — what alone sends work back — set by pre-process or a person.
	// Without one every edge a later lane finds reads as a reason for another
	// round, and every fix is new code the next hunt goes after. Empty means
	// DefaultBlockerRule.
	FieldBlockerRule = "blocker-rule"

	// FieldStopAfterFix, "true", says a round after a fix runs the tests only
	// and starts no new bug hunt. Off by default: the hunt over the diff since
	// the last one finds defects in the fix itself; a ticket opts out on
	// purpose, a text-only one for instance.
	FieldStopAfterFix = "stop-after-fix"

	// FieldSuggest, "true", marks a ticket to be suggested next: 'jaira next'
	// and 'jaira list' put it ahead of the tickets equally far along. jaira set
	// refuses to mark more than a few open tickets at once.
	FieldSuggest = "suggest"

	// FieldShortPath, ShortPathBugfix, puts a small ticket on the short path:
	// the lanes whose files say bugfix-skips leave it out. FieldShortPathWhy is
	// the one sentence that says why the risk is acceptable; without it the
	// ticket is on the full path, whatever FieldShortPath says. The move takes
	// both off again when the change outgrows the path (core/move).
	FieldShortPath    = "short-path"
	FieldShortPathWhy = "short-path-why"

	// FieldRedTest names the test that fails without the change, owed on the
	// short path before anybody reviews the work: it is what stands in for the
	// lanes that were left out.
	FieldRedTest = "red-test"

	// FieldBackFrom, FieldBackBy and FieldBackCount record the last send-back,
	// written by the move itself: the lane it came from, whether a person or a
	// lane sent it (BackByPerson, BackByLane), and how many returns in a row
	// came from that same lane. round alone counts every way back, a person's
	// included, so a lane counting its own returns off it stops a ticket the
	// person sent back with a wish. Absent means no return was recorded.
	FieldBackFrom  = "back-from"
	FieldBackBy    = "back-by"
	FieldBackCount = "back-count"

	// FieldGivenBack is how many "Given back from <lane>" notes for a person's
	// lane the ticket carried when it came into that lane, and the round it
	// was in ("2 before round 5"), written by the move itself. One more by the
	// time a person takes it back means that return is on record already.
	// Absent, or of another round: an older jaira moved it in, unknown.
	FieldGivenBack = "given-back"

	// FieldWorkerOn is the computer of a person that works the ticket, and since when:
	// "<fingerprint of its message key> <RFC 3339>". Written on the ref by
	// compare-and-swap before a worker starts, so of two computers one starts it. Only
	// a person with more than one confirmed computer gets it. Absent: not known.
	FieldWorkerOn = "worker-on"

	// FieldParent is the ticket this one is a part of — the child names the
	// parent, never the other way round. A parent field on the child is the
	// only direction that can always be written: the parent may be in the
	// logbook, in the archive, or on a ref with no file here at all, and a
	// children list would mean editing a file that does not exist. It also
	// keeps one writer per file, which is what stops two sessions adding two
	// children from colliding on one line.
	//
	// Children and the whole tree below them are derived by reading, not
	// stored. Nesting is free that way, and there is no second copy of the
	// relation to drift.
	//
	// parent is deliberately not a gate: an unfinished child does not hold its
	// parent back. A dependency that must hold is blocked-by.
	FieldParent = "parent"

	// FieldRelated is a list of tickets this one merely has to do with —
	// neither blocking it nor containing it. It is stored on whichever side
	// somebody happened to edit and shown from both, because a relation that
	// had to be written twice would be half-written most of the time.
	FieldRelated = "related"

	// FieldTags is a plain list of topic labels — "ui", "backend" — so a
	// backlog can be read one subject at a time instead of one lane at a time.
	// A list rather than a comma-joined scalar because that is what every other
	// multi-valued field here is, which is what makes 'jaira set tags=a,b' and
	// the merge driver's union-instead-of-pick behaviour come for free.
	//
	// Colours are deliberately not here: they live once per board in .jaira/tags
	// (core/tag), because a colour is a fact about the tag rather than about the
	// ticket wearing it.
	FieldTags = "tags"

	// FieldApproved lists the approvals a person gave this ticket, one entry
	// per lane in the form "<lane> by <person>" (see ApprovalEntry). It is
	// written by 'jaira move' alone, when a ticket leaves a lane only a person
	// may leave, and read by the gate of a lane that declares
	// requires-approval. Not settable by 'jaira set': an approval an agent
	// could type would be no approval. A send-back to the approved lane, or
	// before it, takes its entry off again.
	FieldApproved = "approved"

	// FieldAcceptedAway is when the teamlead accepted this ticket for a person who
	// was away and had given it the mandate (core/away). 'jaira move' alone writes
	// it, and a send-back takes it off.
	FieldAcceptedAway = "accepted-while-away"

	// The rejection is flat keys for the same reason the outcome is: one
	// field, one line, one key for the merge driver. They are written once,
	// by 'jaira reject', just before the ticket is archived, and are what
	// tells a rejected ticket apart from one merely tidied away — months
	// later, the archive has to say whether it was a duplicate, not worth
	// doing, or overtaken. 'jaira restore' takes them off again.
	FieldRejectedKind = "rejected-kind"
	FieldRejectedWhy  = "rejected-why"
	FieldRejectedBy   = "rejected-by"
	FieldRejectedAt   = "rejected-at"
	// FieldRejectedDuplicateOf names the original of a duplicate. The link
	// itself lives in related, where both tickets see it.
	FieldRejectedDuplicateOf = "rejected-duplicate-of"
	// FieldRejectedLinked is "true" when the rejection put the original into
	// related itself. Only then does restore take the link off again: one
	// somebody set before the rejection is theirs, not the rejection's.
	FieldRejectedLinked = "rejected-linked"
)

// The values FieldRejectedKind takes. Duplicate is never chosen directly: it
// is what naming the original sets, so a duplicate always says of what.
const (
	RejectWontfix   = "wontfix"
	RejectDuplicate = "duplicate"
	RejectObsolete  = "obsolete"
)

// RejectedFields are the keys a rejection writes, in the order it writes them.
var RejectedFields = []string{FieldRejectedKind, FieldRejectedWhy, FieldRejectedBy, FieldRejectedAt, FieldRejectedDuplicateOf, FieldRejectedLinked}

// ModeConversational is the one non-empty value FieldMode takes. A worker
// compares against exactly this word, which is why 'jaira set' refuses
// anything else: "mode=chat" would be stored happily and do nothing, and a
// person believing they are in the mode while the agent commits is the failure
// this mode exists to prevent.
const ModeConversational = "conversational"

// CanonicalMode reports whether v is a value FieldMode accepts — empty,
// meaning the default autonomous run, or ModeConversational — and returns the
// form to store. Every write path goes through here rather than comparing
// against the constant itself, so the CLI and the TUI cannot come to disagree
// about what a mode is. It returns the trimmed value rather than only judging
// it, because a path that accepts " conversational " and then stores it
// unchanged is the same silent failure as accepting "chat": the worker
// compares against exactly one word and would run on as if no mode were set.
func CanonicalMode(v string) (string, bool) {
	v = strings.TrimSpace(v)
	return v, v == "" || v == ModeConversational
}

// DefaultBlockerRule is what a ticket without FieldBlockerRule counts as a
// blocker: the four classes the testing and review lanes have named since
// TW5FE2.
const DefaultBlockerRule = "a wrong result (a failed gate or an unmet definition-of-done item included), data loss, a crash, a security hole"

// BlockerRule is the ticket's own rule, else DefaultBlockerRule.
func BlockerRule(t *Ticket) string {
	if r := strings.TrimSpace(t.BlockerRule); r != "" {
		return r
	}
	return DefaultBlockerRule
}

// Who sent a ticket back, as FieldBackBy records it.
const (
	BackByPerson = "person"
	BackByLane   = "lane"
)

// CanonicalStopAfterFix reports whether v is a value FieldStopAfterFix
// accepts — "true", "false" or empty — and returns the form to store. A typo
// stored silently ("yes", "on") would read as off while the person believes
// the hunt is skipped.
func CanonicalStopAfterFix(v string) (string, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	return v, v == "" || v == "true" || v == "false"
}

// CanonicalSuggest reports whether v is a value FieldSuggest accepts — "true",
// "false" or empty — and returns the form to store: "true", or empty for off.
func CanonicalSuggest(v string) (string, bool) {
	switch v = strings.ToLower(strings.TrimSpace(v)); v {
	case "true":
		return v, true
	case "", "false":
		return "", true
	}
	return v, false
}

// ShortPathBugfix is the one non-empty value FieldShortPath takes.
const ShortPathBugfix = "bugfix"

// CheckShortPath reports what is wrong with a short path and its reason as
// they would be stored together, nil when they may be.
func CheckShortPath(path, why string) error {
	path, why = strings.TrimSpace(path), strings.TrimSpace(why)
	switch {
	case path != "" && path != ShortPathBugfix:
		return fmt.Errorf("%s is %q or empty, got %q", FieldShortPath, ShortPathBugfix, path)
	case path != "" && why == "":
		return fmt.Errorf("%s=%s needs %s: one sentence saying why the risk is acceptable", FieldShortPath, path, FieldShortPathWhy)
	}
	return nil
}

// Bugfix reports a ticket on the short path. A value nobody can read, or one
// without its reason, is the full path: a typo must never be what leaves a
// check out.
func (t *Ticket) Bugfix() bool {
	return strings.TrimSpace(t.ShortPath) != "" && CheckShortPath(t.ShortPath, t.ShortPathWhy) == nil
}

// AcceptedAwayText says beside such a ticket who accepted it.
const AcceptedAwayText = "accepted by the teamlead, the person was away"

// canonicalOrder is the order in which fields are written into a new ticket.
// Existing files are never reordered; this only shapes files jaira creates.
var canonicalOrder = []string{
	FieldID, FieldTitle, FieldBoard, FieldStatus, FieldReady,
	FieldCreator, FieldAssignee, FieldAssignedBy, FieldHandoverBranch, FieldHandoverCommit, FieldHandoverMessage, FieldExecutedBy,
	FieldGoal, FieldContext, FieldDoD,
	FieldTags, FieldBlockedBy, FieldBlockedReason, FieldShipsWith, FieldParent, FieldRelated, FieldFollows, FieldCommits, FieldModelTier, FieldModel,
	FieldOutcomeWhat, FieldOutcomeWhy, FieldOutcomeResolves,
	FieldQuestion, FieldMode, FieldSuggest, FieldShortPath, FieldShortPathWhy, FieldClaimedBy, FieldClaimedAt,
	FieldCreatedAt, FieldUpdatedAt,
}

// SuppliedFields names the lane input-requires values a ticket already
// carries — or that the tool assembling a lane's bounded input derives
// itself — from the moment of creation, independent of any lane's
// output-produces. "diff" is not a frontmatter scalar (it is assembled from
// git commits at request time), so it is named here rather than with a Field
// constant.
//
// "plan" is deliberately not in this set, even though the Plan heading is
// seeded on every new ticket: an empty Plan checklist does not satisfy a
// lane's input-requires (see flow.go's showForLane), so a lane requiring
// "plan" genuinely depends on an earlier lane — pre-process — having
// produced one. Exempting it here would make it impossible for the
// load-order check below to ever catch a lane misordered relative to its
// own producer, which is the one case this check exists for.
//
// core/lane's load-time contract check compares a lane's input-requires
// against this set plus every earlier lane's output-produces, so this is the
// one place both packages read rather than two lists that could drift apart.
var SuppliedFields = []string{
	FieldTitle, FieldGoal, FieldContext, FieldDoD, FieldAssignee, "diff",
	// notes is the ticket's own Progress journal, written by jaira note —
	// no lane produces it, every ticket carries it.
	"notes",
}

// Ticket is the decoded view of a ticket, used for reads, filtering and
// rendering. Writes never go through this struct — they go through Doc, so that
// unknown fields survive. Anything read into here is a projection, not the
// source of truth.
type Ticket struct {
	ID         string
	Title      string
	Status     string
	Ready      bool
	Creator    string
	Assignee   string
	ExecutedBy string
	Goal       string
	Context    string
	DoD        string
	BlockedBy  []string
	// ShipsWith is FieldShipsWith, empty for a ticket that ships alone.
	ShipsWith string
	Commits   []string
	ModelTier string
	Model     string
	Question  string
	Mode      string
	Board     string
	ClaimedBy string
	ClaimedAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
	// UpdatedBy is who made that most recent change. Empty on a ticket last
	// written by a version that did not record it, which reads as "unknown"
	// rather than as anybody.
	UpdatedBy string
	// AssignedBy is who set the current assignee; empty on a ticket that was
	// never assigned by someone else, or written before it was recorded.
	AssignedBy string
	// HandoverBranch and HandoverCommit are where the last handover left the
	// work. Empty when nobody has handed the ticket over.
	HandoverBranch string
	HandoverCommit string
	// HandoverMessage is what the last handover said to the receiver; empty when
	// it said nothing.
	HandoverMessage string

	// Tags are the ticket's topic labels, normalized to lowercase kebab by the
	// write path. Read here as written: a hand-edited file may carry anything,
	// and a reader that silently rewrote it would hide the fact rather than fix
	// it.
	Tags []string

	// AcceptedAway is FieldAcceptedAway, zero for a ticket a person accepted.
	AcceptedAway time.Time
	// Approved holds the FieldApproved entries, "<lane> by <person>".
	Approved []string

	// Follows is the ticket whose review produced this one.
	Follows string
	// Parent is the ticket this one is a part of. Children are never stored;
	// they are found by asking which tickets name this one here.
	Parent string
	// Related are tickets this one has to do with, in no particular order and
	// with no obligation in either direction.
	Related []string
	// BlockedReason is why the ticket is parked, when the blocker is not another
	// ticket.
	BlockedReason string
	// External is what a plugin mirrors this ticket as, '<id>:<key>'. jaira
	// never interprets it; a value that is not a single scalar reads as "".
	External string

	// RefOnly means there is no file of the ticket here: it lies on its git ref
	// alone. It is read and written like any other ticket.
	RefOnly bool
	// BehindRef means the file here is a copy of the ticket's ref, usually older.
	// What this ticket says is the ref's state, not the file's, and a write is
	// made on it.
	BehindRef bool
	// ReviewVerdict is the reviewer's conclusion, distinct from the
	// implementer's own account in Outcome.
	ReviewVerdict string
	// ReviewSummary is what the change does, in the reviewer's own words.
	ReviewSummary string
	// ReviewGaps is what the reviewer found missing; "none" is a valid value.
	ReviewGaps string
	// ReviewCheck is the steps a person follows to check the change themselves.
	ReviewCheck string
	// Round is the ticket's round as written, 0 when the field is absent;
	// CurrentRound reads it.
	Round int
	// ReviewRound is the round ReviewVerdict was written in, 0 when unknown.
	ReviewRound int
	// ReviewVerdictGaps is the review's own gaps, kept beside its verdict.
	ReviewVerdictGaps string
	// BlockerRule is the ticket's own blocker rule, "" when it has none;
	// BlockerRule() falls back to the default.
	BlockerRule string
	// StopAfterFix: a fix round runs the tests only, no new bug hunt.
	StopAfterFix bool
	// StopAfterFixRaw is stop-after-fix as written, for validate to name a
	// value that reads as off without anybody meaning it ("yes").
	StopAfterFixRaw string
	// Suggest: a person or a teamlead marked the ticket to be suggested next.
	Suggest bool
	// SuggestRaw is suggest as written, for validate, like StopAfterFixRaw.
	SuggestRaw string
	// ShortPath and ShortPathWhy as written; Bugfix reads them together.
	ShortPath, ShortPathWhy string
	// RedTest is the test that fails without the change; see FieldRedTest.
	RedTest string
	// BackFrom, BackBy and BackCount describe the last send-back; empty and 0
	// when none was recorded.
	BackFrom  string
	BackBy    string
	BackCount int

	Outcome Outcome

	// Rejected is why nobody will do this ticket; its Kind is empty on a
	// ticket that was never rejected.
	Rejected Rejection

	// DoDItems are the checkboxes under a "Definition of Done" heading in the
	// body. A checklist is how people actually write acceptance criteria, and
	// keeping it in the body means it stays readable and editable prose rather
	// than being flattened into a single frontmatter string.
	DoDItems []DoDItem

	// PlanItems are the checkboxes under a "Plan" heading: the method being
	// followed rather than the criteria for acceptance. They carry the
	// in-progress marker, which is what makes "designed but not yet built"
	// visible instead of collapsing into a single in-progress lane.
	PlanItems []DoDItem

	// Options are the checkboxes under an "Options" heading, each naming a step
	// this ticket does or does not need. A lane can require one, which is how a
	// ticket skips planning or review without those lanes being removed.
	Options []DoDItem

	// AfterDoneItems are the checkboxes under an "After done" heading: what is
	// still owed once the work is accepted. They leave the terminal lane open
	// and keep the ticket out of the logbook until each is done or superseded.
	AfterDoneItems []DoDItem

	// Body is the markdown following the frontmatter.
	Body string
	// Path is where this ticket was loaded from.
	Path string
	// doc retains the original bytes so a mutation can be spliced back in.
	doc *Doc
}

// State is how far one checklist item has got.
type State int

const (
	// StateTodo is an item not started, or one whose marker is not recognised.
	// An unknown marker is read as unfinished rather than skipped: dropping it
	// would shorten the list and make the checklist easier to complete than the
	// author wrote it.
	StateTodo State = iota
	// StateDoing is the item currently being worked on, written as "[~]". It is
	// progress, not a completion claim, so it does not satisfy the criterion.
	StateDoing
	// StateDone is a finished item, written as "[x]".
	StateDone
	// StateSuperseded is an item that did not happen and will not, written as
	// "[-]". It is not a quieter [x]: the work was never done, so nothing may
	// report it as achieved. It exists because the only way to retire a
	// criterion used to be ticking it with the proof "obsolete, replaced by item
	// 6" — which leaves ticked items that were never met, and a tick that can
	// mean "never happened" means nothing anywhere on the board.
	StateSuperseded
)

func (s State) String() string {
	switch s {
	case StateDoing:
		return "doing"
	case StateDone:
		return "done"
	case StateSuperseded:
		return "superseded"
	default:
		return "todo"
	}
}

// Marker is the character this state is written with inside the brackets.
func (s State) Marker() string {
	switch s {
	case StateDoing:
		return "~"
	case StateDone:
		return "x"
	case StateSuperseded:
		return "-"
	default:
		return " "
	}
}

// DoDItem is one checkbox of a checklist, in either the Plan or the definition
// of done.
type DoDItem struct {
	Text  string
	State State
	// Proof is the evidence recorded for this item, written by SetItemProof and
	// read back off the plain indented line directly beneath the item's own —
	// never its own checkbox, since a checkbox there would be misread as
	// another criterion to satisfy rather than support for this one.
	Proof string
}

// Checked reports whether this item is finished. Only StateDone counts: an item
// in progress is outstanding work, and a superseded one was never done at all.
func (i DoDItem) Checked() bool { return i.State == StateDone }

// Settled reports whether this item is off the outstanding list — done, or
// retired as superseded. This is the question completion asks; Checked is the
// question "was this achieved", and the two are deliberately different for a
// superseded item.
func (i DoDItem) Settled() bool { return i.State == StateDone || i.State == StateSuperseded }

// HeadingTitle returns the first level-one heading of a markdown body.
func HeadingTitle(body string) string {
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	return ""
}

// dodHeadingRE matches a "Definition of Done" heading in either language, since
// the section is what carries the meaning rather than its exact wording.
var dodHeadings = []string{"definition of done", "definition-of-done", "done when", "akzeptanzkriterien"}

// optionHeadings matches the section that turns steps on and off for one
// ticket. Not every ticket needs planning or review, and forcing every ticket
// through every step is how a pipeline becomes ceremony.
var optionHeadings = []string{"options", "steps needed", "optionen"}

// planHeadings matches the section holding the method — the steps taken to get
// there — as opposed to the criteria that decide whether it worked.
var planHeadings = []string{"plan", "steps", "vorgehen"}

// afterDoneHeadings matches the section holding what is owed after
// acceptance. HeadingIn gives such a heading to this section alone: "After
// done steps" also holds the plan's "steps", and counted twice an open step
// would read as an open plan.
var afterDoneHeadings = []string{"after done", "after acceptance", "nach der abnahme", "nach abnahme"}

var dashAsSpace = strings.NewReplacer("-", " ", "_", " ")

// HeadingIn reports whether a lower-cased heading names the section whose
// headings are given. A dash or an underscore reads as a space, so
// "After-done" — the name jaira prints for the section — is that section too;
// and a heading that names the after-done section belongs to no other.
func HeadingIn(heading string, headings []string) bool {
	h := dashAsSpace.Replace(heading)
	in := func(names []string) bool {
		for _, n := range names {
			if strings.Contains(h, dashAsSpace.Replace(n)) {
				return true
			}
		}
		return false
	}
	return in(headings) && (slices.Equal(headings, afterDoneHeadings) || !in(afterDoneHeadings))
}

// ParseDoDItems extracts the checkboxes under a Definition of Done heading.
//
// Only that section is read: checkboxes elsewhere in a ticket (an open-questions
// list, say) are not acceptance criteria and must not be mistaken for them.
func ParseDoDItems(body string) []DoDItem { return checklistUnder(body, SectionDoD) }

// ParsePlanItems extracts the checkboxes under a Plan heading.
//
// The Plan is how the work is being done — write the spec, design it, implement
// it — and carries the in-progress marker. It deliberately does not gate the
// terminal lane: following a method is not the same as having met the criteria.
func ParsePlanItems(body string) []DoDItem { return checklistUnder(body, SectionPlan) }

// ParseOptions extracts the checkboxes under an Options heading.
func ParseOptions(body string) []DoDItem { return checklistUnder(body, SectionOptions) }

// ParseAfterDoneItems extracts the checkboxes under an "After done" heading.
func ParseAfterDoneItems(body string) []DoDItem { return checklistUnder(body, SectionAfterDone) }

// AfterDoneRefusal is why this ticket may not go into the logbook yet: its
// after-done items neither done nor superseded, or nil when there are none.
func (t *Ticket) AfterDoneRefusal() *AfterDoneOpenError {
	var open []string
	for _, it := range t.AfterDoneItems {
		if !it.Settled() {
			open = append(open, it.Text)
		}
	}
	if len(open) == 0 {
		return nil
	}
	return &AfterDoneOpenError{Handle: Handle(t.ID), Open: open}
}

func checklistUnder(body string, sec Section) []DoDItem {
	lines := strings.Split(body, "\n")
	return checklistIn(lines, scanSections(lines), sec)
}

// checklistIn is checklistUnder for a body already walked.
func checklistIn(lines []string, walk []sectionLine, sec Section) []DoDItem {
	var out []DoDItem
	for _, n := range itemLines(lines, walk, sec) {
		item, _ := parseCheckbox(strings.TrimSpace(lines[n]))
		// Only the line right below the item is its proof, which is where
		// SetItemProof writes it. One further down belongs to something else, a
		// remark for example, and must not replace the evidence.
		if n+1 < len(lines) {
			if next := strings.TrimSpace(lines[n+1]); isProofLine(next) {
				item.Proof = proofText(next)
			}
		}
		out = append(out, item)
	}
	return out
}

// parseCheckbox reads one list item. Any bracketed single character is a
// checkbox: " " and "x" have their usual meanings, "~" marks the item being
// worked on, and anything else is treated as unstarted rather than discarded.
func parseCheckbox(line string) (DoDItem, bool) {
	for _, bullet := range []string{"- ", "* ", "+ "} {
		if !strings.HasPrefix(line, bullet) {
			continue
		}
		rest := strings.TrimPrefix(line, bullet)
		if len(rest) < 4 || rest[0] != '[' || rest[2] != ']' || rest[3] != ' ' {
			continue
		}
		var st State
		switch rest[1] {
		case ' ':
			st = StateTodo
		case '~':
			st = StateDoing
		case 'x', 'X':
			st = StateDone
		case '-':
			st = StateSuperseded
		default:
			st = StateTodo
		}
		return DoDItem{Text: strings.TrimSpace(rest[4:]), State: st}, true
	}
	return DoDItem{}, false
}

// HasDoD reports whether a ticket declares a definition of done at all, in either
// supported form.
func (t *Ticket) HasDoD() bool {
	return len(t.DoDItems) > 0 || strings.TrimSpace(t.DoD) != ""
}

// DoDComplete reports whether every checklist item is finished.
//
// An item in progress counts as remaining. It is a statement that work is under
// way, which is the opposite of the criterion being met, so treating it as
// anything else would let a ticket close with its own checklist saying otherwise.
func (t *Ticket) DoDComplete() (complete bool, remaining []string) {
	if len(t.DoDItems) == 0 {
		return false, nil
	}
	for _, it := range t.DoDItems {
		if !it.Settled() {
			remaining = append(remaining, it.Text)
		}
	}
	return len(remaining) == 0, remaining
}

// OptionSet reports whether a named option is ticked on this ticket.
//
// Matching is on the text, case-insensitively and ignoring surrounding space, so
// "- [x] planning" and "- [x] Planning " both select the planning step. An
// option that is absent is not selected: a step is opt-in, so a ticket that says
// nothing about planning does not get planned.
func (t *Ticket) OptionSet(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, o := range t.Options {
		if strings.ToLower(strings.TrimSpace(o.Text)) == name {
			return o.Checked()
		}
	}
	return false
}

// PlanComplete reports whether every step of the method has been carried out.
//
// A ticket with no plan is vacuously complete: the plan is optional, and its
// absence is not evidence of unfinished work.
func (t *Ticket) PlanComplete() (complete bool, remaining []string) {
	for _, it := range t.PlanItems {
		if !it.Settled() {
			remaining = append(remaining, it.Text)
		}
	}
	return len(remaining) == 0, remaining
}

// Outcome is the three-part close-out: what changed, why it was needed, and the
// causal link back to the Definition of Done. The third field exists because
// "what changed" alone does not let a reviewer judge whether the work is done.
type Outcome struct {
	What     string
	Why      string
	Resolves string
}

// Filled reports whether the outcome has enough substance to close a ticket.
func (o Outcome) Filled() bool {
	return strings.TrimSpace(o.What) != "" &&
		strings.TrimSpace(o.Why) != "" &&
		strings.TrimSpace(o.Resolves) != ""
}

// Rejection is what 'jaira reject' wrote: which kind of no, why, who said it
// and when.
type Rejection struct {
	Kind string
	Why  string
	By   string
	At   time.Time
	// DuplicateOf is the original's id when Kind is RejectDuplicate.
	DuplicateOf string
}

// Doc exposes the underlying document for mutation.
func (t *Ticket) Doc() *Doc { return t.doc }

// Clone returns a copy that shares nothing mutable with t: every slice and the
// document are copied, so a caller that edits the copy cannot reach the
// original. The header cache hands out clones for that reason.
func (t *Ticket) Clone() *Ticket {
	c := *t
	c.BlockedBy = slices.Clone(t.BlockedBy)
	c.Commits = slices.Clone(t.Commits)
	c.Tags = slices.Clone(t.Tags)
	c.Approved = slices.Clone(t.Approved)
	c.Related = slices.Clone(t.Related)
	c.DoDItems = slices.Clone(t.DoDItems)
	c.PlanItems = slices.Clone(t.PlanItems)
	c.Options = slices.Clone(t.Options)
	c.AfterDoneItems = slices.Clone(t.AfterDoneItems)
	if t.doc != nil {
		d := *t.doc
		c.doc = &d
	}
	return &c
}

// Decode projects a parsed document into a Ticket.
func Decode(d *Doc, path string) (*Ticket, error) {
	f, err := d.ticketFields()
	if err != nil {
		return nil, err
	}
	return decodeFields(d, f, path)
}

// Counts reports how many tickets decodeFields has built and how many ticket
// frontmatters have been parsed, since the process started. Tests read the
// difference across an operation to prove it did no work.
func Counts() (decodes, headerParses int64) {
	return decodeCount.Load(), headerParseCount.Load()
}

var decodeCount, headerParseCount atomic.Int64

// ticketFields is Fields for a ticket's frontmatter, counted. Lane files and
// other YAML go through Fields directly and are not counted.
func (d *Doc) ticketFields() (*Fields, error) {
	headerParseCount.Add(1)
	return d.Fields()
}

func decodeFields(d *Doc, f *Fields, path string) (*Ticket, error) {
	decodeCount.Add(1)
	if err := f.validate(); err != nil {
		return nil, err
	}
	t := &Ticket{Path: path, doc: d, Body: d.Body()}

	str := func(key string) string {
		v, _, err := f.Scalar(key)
		if err != nil {
			return ""
		}
		return v
	}
	list := func(key string) []string {
		v, err := f.List(key)
		if err != nil {
			return nil
		}
		return v
	}

	t.ID = str(FieldID)
	t.Title = str(FieldTitle)
	if t.Title == "" {
		// A hand-written ticket puts its title in the body's first heading rather
		// than in frontmatter. Reading it from there means such a file shows a
		// title on the board instead of a blank card.
		t.Title = HeadingTitle(t.Body)
	}
	t.Status = str(FieldStatus)
	t.Ready = str(FieldReady) == "true"
	t.Creator = str(FieldCreator)
	t.Assignee = str(FieldAssignee)
	t.AssignedBy = str(FieldAssignedBy)
	t.HandoverBranch = str(FieldHandoverBranch)
	t.HandoverCommit = str(FieldHandoverCommit)
	t.HandoverMessage = str(FieldHandoverMessage)
	t.ExecutedBy = str(FieldExecutedBy)
	t.Goal = str(FieldGoal)
	t.Context = str(FieldContext)
	t.DoD = str(FieldDoD)
	t.Follows = str(FieldFollows)
	t.Parent = str(FieldParent)
	t.BlockedReason = str(FieldBlockedReason)
	t.External = str(FieldExternal)
	t.ReviewVerdict = str(FieldReviewVerdict)
	t.ReviewSummary = str(FieldReviewSummary)
	t.ReviewGaps = str(FieldReviewGaps)
	t.ReviewCheck = str(FieldReviewCheck)
	t.Round = count(str(FieldRound))
	t.ReviewRound = count(str(FieldReviewRound))
	t.ReviewVerdictGaps = str(FieldReviewVerdictGaps)
	t.BlockerRule = str(FieldBlockerRule)
	t.SuggestRaw = str(FieldSuggest)
	suggest, _ := CanonicalSuggest(t.SuggestRaw)
	t.Suggest = suggest == "true"
	t.StopAfterFixRaw = str(FieldStopAfterFix)
	stopAfterFix, _ := CanonicalStopAfterFix(t.StopAfterFixRaw)
	t.StopAfterFix = stopAfterFix == "true"
	t.ShortPath = str(FieldShortPath)
	t.ShortPathWhy = str(FieldShortPathWhy)
	t.RedTest = str(FieldRedTest)
	t.BackFrom = str(FieldBackFrom)
	t.BackBy = str(FieldBackBy)
	t.BackCount = count(str(FieldBackCount))
	// Walked once for all four: every ticket of the board passes here.
	lines := strings.Split(t.Body, "\n")
	walk := scanSections(lines)
	t.DoDItems = checklistIn(lines, walk, SectionDoD)
	t.PlanItems = checklistIn(lines, walk, SectionPlan)
	t.Options = checklistIn(lines, walk, SectionOptions)
	t.AfterDoneItems = checklistIn(lines, walk, SectionAfterDone)
	t.ModelTier = str(FieldModelTier)
	t.Model = str(FieldModel)
	t.Question = str(FieldQuestion)
	t.Mode = str(FieldMode)
	t.Board = str(FieldBoard)
	t.ClaimedBy = str(FieldClaimedBy)
	t.BlockedBy = list(FieldBlockedBy)
	t.ShipsWith = str(FieldShipsWith)
	t.Tags = list(FieldTags)
	t.AcceptedAway, _ = time.Parse(time.RFC3339, str(FieldAcceptedAway))
	t.Approved = list(FieldApproved)
	t.Related = list(FieldRelated)
	t.Commits = list(FieldCommits)
	t.Outcome = Outcome{
		What:     str(FieldOutcomeWhat),
		Why:      str(FieldOutcomeWhy),
		Resolves: str(FieldOutcomeResolves),
	}
	t.Rejected = Rejection{
		Kind:        str(FieldRejectedKind),
		Why:         str(FieldRejectedWhy),
		By:          str(FieldRejectedBy),
		At:          parseTime(str(FieldRejectedAt)),
		DuplicateOf: str(FieldRejectedDuplicateOf),
	}
	t.CreatedAt = parseTime(str(FieldCreatedAt))
	t.UpdatedAt = parseTime(str(FieldUpdatedAt))
	t.UpdatedBy = str(FieldUpdatedBy)
	t.ClaimedAt = parseTime(str(FieldClaimedAt))

	if t.ID == "" {
		return nil, fmt.Errorf("ticket %s: missing required field %q", path, FieldID)
	}
	if t.Status == "" {
		return nil, fmt.Errorf("ticket %s: missing required field %q", path, FieldStatus)
	}
	return t, nil
}

func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05Z", "2006-01-02"} {
		if tv, err := time.Parse(layout, s); err == nil {
			return tv
		}
	}
	return time.Time{}
}

// FormatTime renders a timestamp the way tickets store it.
func FormatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// NewDoc builds a fresh ticket document with fields in canonical order. Only
// non-empty fields are written, so a new ticket file stays readable rather than
// being padded with empty keys.
func NewDoc(fields map[string]string, lists map[string][]string, body string) *Doc {
	var b strings.Builder
	b.WriteString("---\n")

	written := map[string]bool{}
	emit := func(k string) {
		if written[k] {
			return
		}
		if v, ok := lists[k]; ok {
			b.WriteString(renderList(k, v, "") + "\n")
			written[k] = true
			return
		}
		if v, ok := fields[k]; ok && v != "" {
			v = toLF(v)
			switch {
			case rawLiteralFields[k]:
				b.WriteString(k + ": " + v + "\n")
			case blockable(v):
				b.WriteString(renderBlock(k, v, "", "") + "\n")
			default:
				b.WriteString(k + ": " + encodeScalar(v) + "\n")
			}
			written[k] = true
		}
	}
	for _, k := range canonicalOrder {
		emit(k)
	}
	// Any caller-supplied field not in the canonical list still gets written,
	// in sorted order for determinism.
	var extra []string
	for k := range fields {
		if !written[k] {
			extra = append(extra, k)
		}
	}
	for k := range lists {
		if !written[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	for _, k := range extra {
		emit(k)
	}

	b.WriteString("---\n")
	body = toLF(body)
	if body != "" {
		if !strings.HasPrefix(body, "\n") {
			b.WriteString("\n")
		}
		b.WriteString(body)
		if !strings.HasSuffix(body, "\n") {
			b.WriteString("\n")
		}
	}
	d, err := ParseDoc([]byte(b.String()))
	if err != nil {
		// Constructed above from known-safe pieces; a failure here is a bug.
		panic("ticket: NewDoc produced an unparseable document: " + err.Error())
	}
	return d
}

// Touch stamps updated-at. Every mutation path calls this so recency-based
// conflict resolution has something to work with.
func Touch(d *Doc, now time.Time) error {
	return d.SetRaw(FieldUpdatedAt, FormatTime(now))
}

// TouchBy records who made a change, beside when Touch records that it
// happened. An empty actor writes nothing: a caller that does not know who it
// is must not claim the change was nobody's.
func TouchBy(d *Doc, actor string) error {
	if strings.TrimSpace(actor) == "" {
		return nil
	}
	return d.SetScalar(FieldUpdatedBy, actor)
}

// SetReady records whether the promotion gate is currently satisfied. It is a
// derived convenience for rendering, never the authority: the gate is always
// recomputed before a move.
func SetReady(d *Doc, ready bool) error {
	return d.SetRaw(FieldReady, fmt.Sprintf("%t", ready))
}

// rawLiteralFields are written unquoted because their values are unambiguous
// YAML by construction.
var rawLiteralFields = map[string]bool{
	FieldReady: true, FieldCreatedAt: true, FieldUpdatedAt: true, FieldClaimedAt: true,
}

// count reads a hand-editable count: a positive whole number, 0 for anything
// else, so a typo reads as "not recorded" rather than failing the board.
func count(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 1 {
		return 0
	}
	return n
}

// CurrentRound is the ticket's round: 1 until a send-back first counted one.
func CurrentRound(t *Ticket) int {
	return max(t.Round, 1)
}
