// Package lane resolves the board's columns.
//
// A board is its lane directory: the lane files under <root>/.jaira/lanes/
// are the board, in the order of the order file beside them, and nothing is
// added underneath. The shipped lanes are compiled into the binary as the
// catalogue's standing offer, together with the files under ~/.jaira/lanes;
// a board opened for the first time gets its files written from the default
// board's selection or from the shipped lanes, and from then on 'jaira lanes
// add' and 'remove' are what change it. Both kinds of file go through this
// same parser: a shipped lane is not a special case, it is a lane that
// happens to ship inside the executable.
//
// A board's file that shares a shipped lane's id is that lane — the user
// owns the pipeline and nothing about it is off limits. The loader's one
// reservation is a protection the shipped lane carried and the file drops;
// that is reported, because it is exactly what the protection guards against.
// See Load.
package lane

import (
	"embed"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

//go:embed builtin/*.md
var builtinFS embed.FS

// Lane is one column of the board.
type Lane struct {
	ID          string
	Name        string
	Description string

	// After anchors ordering to another lane's ID. Anchoring is used instead of
	// a numeric position because two independently written lane files would
	// otherwise both claim the same slot.
	After string

	// Precedence orders lanes by how far along the work is, and is what a merge
	// consults so concurrent edits never revert forward progress. It is
	// deliberately separate from display order: Blocked appears last on the
	// board but must not outrank active work in a merge.
	Precedence int

	// Agentic marks a lane whose work is performed by a subagent.
	Agentic   bool
	Terminal  bool
	ModelTier string

	// Context says whether the agent working this lane may be the one that
	// worked the lanes before it. "fresh" means it may not: the lane is handed
	// to a new agent that has seen nothing of the ticket's work, because a
	// judge who wrote what it judges is not a judge. "shared" says the
	// opposite out loud, and empty means the file does not say. A single
	// agent carries a ticket through every other agentic lane itself.
	//
	// Load resolves the empty case for the whole board: when no lane declares
	// a context at all, the last agentic lane before the first lane a person
	// owns — before the terminal lane, where no person owns one — is fresh,
	// with ContextImplied set, so a board written before the field existed
	// keeps a fresh review without a migration. See impliedFresh.
	Context        string
	ContextImplied bool
	// ContextInvalid holds a context: value that is neither fresh nor shared —
	// a typo like "Fresh". Such a lane still loads and runs fresh, but it does
	// not count as having declared a context: the board's default still
	// applies when no lane carries a valid value, so a typo can add a fresh
	// lane and never take one away. Load warns about it and 'jaira validate'
	// fails on it.
	ContextInvalid string

	// Holds caps how many tickets the lane keeps. After a move lands a ticket
	// here, the oldest beyond the newest Holds leave for the logbook — reported,
	// never silent. 0 or absent means unlimited. Declared in the lane file so the
	// one rule that moves files can be read, changed or switched off there.
	Holds int

	// LogbookOnEntry files a ticket straight into the logbook the moment a
	// move lands it here — commits stamped first, reported, never silent. The
	// lane is a doorway, not a shelf: the logbook is the record of finished
	// work, so it gets everything immediately. Terminal lanes only.
	LogbookOnEntry bool

	// InputRequires names the ticket fields assembled into a subagent's bounded
	// input. OutputProduces names the fields it must return.
	InputRequires  []string
	OutputProduces []string

	RequiresQuestion       bool
	RequiresOutcome        bool
	RequiresNonModelSignal bool

	// RequiresBlockedReason means a ticket may not be parked here without saying
	// what it is waiting on. Parking is cheap and forgetting is silent, so this
	// is the one place the board charges for it.
	RequiresBlockedReason bool

	// RequiresCommits means a ticket cannot enter this lane without naming the
	// commits that carry its change. It sits on the done lane rather than on
	// the implementing lane's output contract, so work can move through review
	// uncommitted — but nothing is accepted that cannot be checked.
	RequiresCommits bool

	// RequiresHumanExit means no agent may move a ticket on out of this lane —
	// back to an earlier lane is allowed, since that accepts nothing. It is
	// the difference between a review step that is conventionally respected and
	// one that actually stops: an agent that decides its own work passed review
	// would make the step decorative.
	RequiresHumanExit bool

	// RequiresOption names an entry in a ticket's Options checklist. When set,
	// this lane is only part of a ticket's path if that option is ticked — which
	// is how one ticket is planned and reviewed while another goes straight to
	// implementation, without either lane being uninstalled.
	RequiresOption string

	// BugfixSkips is what this lane leaves out for a ticket on the short path
	// (ticket.Bugfix): BugfixSkipsLane for the whole lane, else the outputs it
	// does not owe there. A lane that accepts or independently judges the work
	// cannot be left out; see protectShortPath.
	BugfixSkips []string

	// RequiresApproval names a lane a person must have let the ticket out of
	// before it may enter this one: the ticket's approved list holds an entry
	// for it (ticket.FieldApproved). 'jaira move' writes that entry when a
	// ticket leaves a requires-human-exit lane forward, so the person's one
	// press both moves the ticket and sets what this gate reads - nobody
	// edits a file by hand, and an agent cannot type an approval.
	RequiresApproval string

	// RejectsTo names the lanes a ticket goes back to when this lane finds the
	// work wanting: the loop's back edges, written down. Moving backwards has
	// always been allowed — the gate only checks a move that advances (see
	// core/gate) — but nothing declared where back was, so the route lived in
	// the prompt's prose and an agent reading the board could not see it.
	//
	// More than one is allowed because a rejection is not one kind of thing: a
	// critique that found a flaw sends the work back to be implemented, while a
	// critique that found a decision to make hands it to a person instead. Both
	// are the same lane's back edge and a reader has to be able to see both.
	//
	// It is documentation the tool validates, not a rail: nothing forces a
	// rejection to go here, exactly as nothing forces a lane's prompt to be
	// followed.
	RejectsTo []string

	// MaxRounds is how many times in a row this lane may send a ticket back
	// before a person decides instead: the (MaxRounds+1)-th send-back from it
	// is refused by the gate and names the lane a person answers in. 0 means
	// no limit. It counts back-count — returns in a row from this lane —
	// so a person's send-back, or one from another lane, starts it again.
	MaxRounds int

	// Agents is how many agents run this lane's prompt, from agents: N. 1 when
	// the key is absent. jaira starts no agents; the role skills read the
	// number: on a lane that changes code they run one after another, each on
	// the previous one's result, on a lane that only reads in parallel. jaira
	// cannot tell the two apart, so it allows the key on every lane.
	Agents int

	// VerdictAccept and VerdictSendBack are the words review-verdict starts
	// with on this lane: one lets the ticket go on, the other sends it back.
	// The gate reads only the send-back word and refuses every move past the
	// lane while it stands — a reviewer that wrote "send-back" cannot have its
	// ticket land in sign-off. Any other verdict passes, free text included.
	// Both empty means the lane declares no words and nothing reads the
	// verdict, as before.
	VerdictAccept   []string
	VerdictSendBack []string

	// RequiresSpecified marks the first lane, in precedence order, that sets
	// this: the boundary between thinking about a ticket and working on it.
	// Everything before it is a place a half-formed ticket may sit; nothing at
	// or after it may hold a ticket that is missing its promotion fields.
	RequiresSpecified bool

	// Prompt is the markdown body: the instruction given to the subagent. With a
	// Skill it is only the extra instruction beside the skill, so a lane can be
	// nothing but a skill name.
	Prompt string

	// Skill names a skill the agent working this lane starts. jaira does not run
	// it: --for-lane reports where the SKILL.md is (role.FindSkill), and the
	// agent reads and follows it.
	Skill string

	// Script names a repository script, relative to the repository root, that the
	// agent runs for this lane. jaira never runs it either: --for-lane hands the
	// agent the command, with an idempotency key, and the receipt says whether
	// this round already ran it.
	Script string

	// ReceiptRequired means a ticket cannot leave this lane until it carries a
	// receipt for the current round (core/gate). That is what keeps a side effect
	// such as a sent message from happening twice in one round.
	ReceiptRequired bool

	// Creator names who wrote this lane, for provenance once a lane has been
	// adopted or copied between machines. A built-in with no creator: field
	// defaults to "jaira" rather than having the field written into all nine
	// shipped files; a custom lane with no creator: field is left empty, since
	// "shipped by the tool" and "author unknown" are different facts.
	Creator string

	// Builtin distinguishes shipped lanes from user-installed ones: it says
	// the lane travels inside the binary, nothing more.
	Builtin bool
	// Default says the lane belongs to a fresh board's selection. It is the
	// second half of what Builtin used to carry alone: a shipped lane that is
	// installable without the network but must not be forced on every board —
	// critique, optimize, testing — ships with "default-board: false" and is
	// built-in without being default.
	Default bool
	// Source is the path a custom lane came from, for error messages.
	Source string
	// Overrides names the built-in this lane displaced, empty if it does not
	// override anything. Set by Load, not by parse: overriding is a fact about
	// resolution, not about the file itself.
	Overrides string
	// Unknown marks a synthetic passthrough lane created for a ticket whose
	// status names a lane this installation does not have.
	Unknown bool
}

// The two values a lane's context: field takes. See Lane.Context.
const (
	ContextFresh  = "fresh"
	ContextShared = "shared"
)

// Set is the resolved, ordered collection of lanes.
type Set struct {
	Lanes []*Lane
	byID  map[string]*Lane
	// Warnings records non-fatal problems (a custom lane anchored to a lane that
	// is not installed, for instance) so the caller can surface them without
	// failing to draw a board.
	Warnings []string
	// newTickets is the board's rule for new tickets, lane id to the fields it
	// needs; nil when the board has written none. See TakesNew.
	newTickets map[string][]string
}

// Get returns a lane by ID.
func (s *Set) Get(id string) (*Lane, bool) {
	l, ok := s.byID[id]
	return l, ok
}

// IDs lists lane IDs in display order.
func (s *Set) IDs() []string {
	out := make([]string, 0, len(s.Lanes))
	for _, l := range s.Lanes {
		out = append(out, l.ID)
	}
	return out
}

// Index reports a lane's display position, or -1.
func (s *Set) Index(id string) int {
	for i, l := range s.Lanes {
		if l.ID == id {
			return i
		}
	}
	return -1
}

// Precedence returns a lane's merge precedence. An unknown lane sorts below
// everything known, so a merge never promotes a ticket into a lane this
// installation cannot reason about.
func (s *Set) Precedence(id string) int {
	if l, ok := s.byID[id]; ok {
		return l.Precedence
	}
	return -1
}

// Options lists the distinct RequiresOption values declared by the installed
// lanes, in display order. A ticket's Options checklist is derived from what
// is actually installed rather than a fixed list, so a user-written optional
// lane shows up in it too, without the loader needing to know its name.
func (s *Set) Options() []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range s.Lanes {
		if l.RequiresOption == "" || seen[l.RequiresOption] {
			continue
		}
		seen[l.RequiresOption] = true
		out = append(out, l.RequiresOption)
	}
	return out
}

// Terminal is the lane a signed-off ticket lands in — the first lane declaring
// itself terminal, which is where accepting work moves it to.
func (s *Set) Terminal() *Lane {
	for _, l := range s.Lanes {
		if l.Terminal {
			return l
		}
	}
	return nil
}

// Default is the board's entry lane: where new tickets go unless the board
// says otherwise (see NewTicketLane).
func (s *Set) Default() *Lane {
	if l, ok := s.byID["backlog"]; ok {
		return l
	}
	if len(s.Lanes) > 0 {
		return s.Lanes[0]
	}
	return nil
}

// Parse reads one lane definition from bytes that did not come from a file
// on this machine — a marketplace download, say — naming source in errors.
// It is parse without the built-in flag: nothing arriving this way ships in
// the binary.
func Parse(b []byte, source string) (*Lane, error) {
	return parse(b, source, false)
}

// parse reads one lane definition. The frontmatter carries the contract; the
// markdown body is the prompt.
func parse(src []byte, source string, builtin bool) (*Lane, error) {
	d, err := ticket.ParseDoc(src)
	if err != nil {
		return nil, fmt.Errorf("lane %s: %w", source, err)
	}
	// One parse of the file serves every read below. An unparsable head leaves f
	// nil, which reads as empty, as each Doc read did on its own.
	f, _ := d.Fields()
	str := func(k string) string {
		v, _, err := f.Scalar(k)
		if err != nil {
			return ""
		}
		return v
	}
	list := func(k string) []string {
		v, err := f.List(k)
		if err != nil {
			return nil
		}
		return v
	}
	boolOf := func(k string) bool { return strings.EqualFold(str(k), "true") }
	// Distinguishing "absent" from "explicitly false" matters for the defaults
	// below: a lane that says nothing about evidence must not thereby escape it.
	boolOr := func(k string, def bool) bool {
		if !f.Has(k) {
			return def
		}
		return boolOf(k)
	}

	l := &Lane{
		ID:                str("id"),
		Name:              str("name"),
		Description:       str("description"),
		After:             str("after"),
		Agentic:           boolOf("agentic"),
		ModelTier:         str("model-tier"),
		InputRequires:     list("input-requires"),
		OutputProduces:    list("output-produces"),
		RequiresQuestion:  boolOf("requires-question"),
		RequiresSpecified: boolOf("requires-specified"),
		Prompt:            strings.TrimSpace(d.Body()),
		Creator:           str("creator"),
		Builtin:           builtin,
		Source:            source,
	}
	// A lane that says nothing about it is default exactly when it ships in the
	// binary — which is what Builtin meant before the two facts were split, so
	// the ten shipped files need no new line and a custom lane keeps behaving
	// as it did.
	l.Default = boolOr("default-board", builtin)
	if l.Creator == "" && builtin {
		// The nine shipped lane files carry no creator: line — defaulting it
		// here is the same observable result for none of the file churn, and
		// no collision with lane files quick tasks are editing in parallel.
		l.Creator = "jaira"
	}
	// A terminal lane is where work is declared finished, so by default it
	// demands the same evidence the built-in Done lane does. Without this, anyone
	// — including an agent writing its own lane file — could define a terminal
	// lane with no requirements and use it to mark work complete on nothing but
	// its own assessment. Opting out is possible but must be deliberate.
	l.Terminal = boolOf("terminal")
	l.RequiresOutcome = boolOr("requires-outcome", l.Terminal)
	l.RequiresNonModelSignal = boolOr("requires-nonmodel-signal", l.Terminal)
	l.RequiresHumanExit = boolOf("requires-human-exit")
	l.RequiresBlockedReason = boolOf("requires-blocked-reason")
	l.RequiresCommits = boolOf("requires-commits")
	l.RequiresOption = strings.TrimSpace(str("requires-option"))
	l.BugfixSkips = listOrScalar(f, "bugfix-skips")
	for _, o := range l.BugfixSkips {
		if o != BugfixSkipsLane && !slices.Contains(l.OutputProduces, o) {
			return nil, fmt.Errorf("lane %s: bugfix-skips %q is neither %q nor in output-produces", source, o, BugfixSkipsLane)
		}
	}
	l.Skill = strings.TrimSpace(str("skill"))
	l.Script = strings.TrimSpace(str("script"))
	switch r := strings.TrimSpace(str("receipt")); {
	case r == "":
	case strings.EqualFold(r, "required"):
		l.ReceiptRequired = true
	default:
		return nil, fmt.Errorf("lane %s: receipt %q must be 'required' or left out", source, r)
	}
	l.RequiresApproval = strings.TrimSpace(str("requires-approval"))
	l.RejectsTo = rejectsTo(f)
	l.VerdictAccept = verdictWords(listOrScalar(f, "verdict-accept"))
	l.VerdictSendBack = verdictWords(listOrScalar(f, "verdict-send-back"))
	for _, a := range l.VerdictAccept {
		for _, b := range l.VerdictSendBack {
			// A send-back word reads as soon as a verdict begins with it, so
			// an accept word that begins with one could never accept.
			if beginsWithWord(a, b) {
				return nil, fmt.Errorf("lane %s: verdict-accept %q begins with verdict-send-back %q and would read as sending back — the two lists need words that do not start alike", source, a, b)
			}
		}
	}
	if (len(l.VerdictAccept) == 0) != (len(l.VerdictSendBack) == 0) {
		// One list alone is a lane no verdict can ever pass, or one that
		// sends nothing back: both words or neither.
		return nil, fmt.Errorf("lane %s: verdict-accept and verdict-send-back come together — a lane with only one of them either never lets a ticket on or never sends one back", source)
	}
	if len(l.VerdictAccept)+len(l.VerdictSendBack) > 0 && !slices.Contains(l.OutputProduces, ticket.FieldReviewVerdict) {
		return nil, fmt.Errorf("lane %s: verdict-accept and verdict-send-back need %s in output-produces — they are the words that field takes", source, ticket.FieldReviewVerdict)
	}
	l.Context = strings.TrimSpace(str("context"))
	if l.Context != "" && l.Context != ContextFresh && l.Context != ContextShared {
		// Fresh is the safe reading of a value nobody can read: a typo then
		// costs a new agent, never the independent look the lane was for.
		l.ContextInvalid, l.Context = l.Context, ContextFresh
	}

	if l.ID == "" {
		return nil, fmt.Errorf("lane %s: missing required field \"id\"", source)
	}
	if !validID(l.ID) {
		return nil, fmt.Errorf("lane %s: id %q must be lowercase letters, digits and dashes", source, l.ID)
	}
	if l.Name == "" {
		l.Name = l.ID
	}
	if p := str("precedence"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("lane %s: precedence %q is not a number", source, p)
		}
		l.Precedence = n
	}
	if h := str("holds"); h != "" {
		n, err := strconv.Atoi(h)
		if err != nil {
			return nil, fmt.Errorf("lane %s: holds %q is not a number", source, h)
		}
		if n < 0 {
			return nil, fmt.Errorf("lane %s: holds must not be negative, got %d", source, n)
		}
		if n > 0 && !l.Terminal {
			return nil, fmt.Errorf("lane %s: holds needs terminal: true — the logbook records finished work, and trimming a working lane would file unfinished tickets as done", source)
		}
		l.Holds = n
	}
	if f.Has("max-rounds") {
		// Present but unreadable is refused rather than read as "no limit": a
		// typo would otherwise switch off the one brake the line was written for.
		m := strings.TrimSpace(str("max-rounds"))
		n, err := strconv.Atoi(m)
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("lane %s: max-rounds must be a whole number above 0, got %q", source, m)
		}
		l.MaxRounds = n
	}
	l.Agents = 1
	if f.Has("agents") {
		a := strings.TrimSpace(str("agents"))
		n, err := strconv.Atoi(a)
		if err != nil || n < 1 || n > 9 {
			return nil, fmt.Errorf("lane %s: agents must be a whole number from 1 to 9, got %q", source, a)
		}
		l.Agents = n
	}
	l.LogbookOnEntry = boolOf("logbook-on-entry")
	if l.LogbookOnEntry && !l.Terminal {
		return nil, fmt.Errorf("lane %s: logbook-on-entry needs terminal: true — the logbook records finished work", source)
	}
	if l.Agentic && l.Prompt == "" && l.Skill == "" {
		return nil, fmt.Errorf("lane %s: lane is marked agentic but has no prompt body or skill", source)
	}
	if l.Agentic && l.ModelTier == "" {
		return nil, fmt.Errorf("lane %s: agentic lane must declare a model-tier", source)
	}
	// A skill name is looked up as a directory under the skills roots, so a
	// separator or a dot-dot would send that lookup outside them.
	if strings.ContainsAny(l.Skill, `/\`) || l.Skill == "." || l.Skill == ".." {
		return nil, fmt.Errorf("lane %s: skill %q must be a skill name, not a path", source, l.Skill)
	}
	if l.Script != "" {
		// The script is run by an agent from the repository root, so a path that
		// leaves the repository would run something the repository does not hold.
		// Only an agent runs it, which is why a lane that runs nothing cannot name one.
		if !l.Agentic {
			return nil, fmt.Errorf("lane %s: script needs agentic: true — only an agent runs a script", source)
		}
		if !filepath.IsLocal(l.Script) {
			return nil, fmt.Errorf("lane %s: script %q must be a path inside the repository, relative to its root", source, l.Script)
		}
	}
	return l, nil
}

// rejectsTo reads the rejects-to field in either of its two written forms: the
// scalar every lane file used before a lane could name more than one back edge
// ("rejects-to: in-progress"), and the list ("rejects-to: [in-progress, human]").
// Both are kept because the scalar is what is already committed in every
// catalogue and project lane file, and the file format is the API.
//
// Scalar refuses a sequence and List refuses a scalar, so asking both
// and taking whichever answered is the whole of it.
func rejectsTo(f *ticket.Fields) []string {
	return listOrScalar(f, "rejects-to")
}

// listOrScalar reads key as a list or, failing that, as one scalar, and drops
// empty entries.
func listOrScalar(f *ticket.Fields, key string) []string {
	var out []string
	items, err := f.List(key)
	if err != nil || len(items) == 0 {
		v, _, err := f.Scalar(key)
		if err != nil {
			return nil
		}
		items = []string{v}
	}
	for _, it := range items {
		if t := strings.TrimSpace(it); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func validID(s string) bool {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return s != ""
}

// Builtins returns the seven lanes shipped in the binary.
func Builtins() ([]*Lane, error) {
	entries, err := builtinFS.ReadDir("builtin")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names) // numeric filename prefixes give the canonical order

	var out []*Lane
	for _, n := range names {
		// path.Join, not filepath.Join: an embedded filesystem always uses forward
		// slashes, so joining with the OS separator looks for "builtin\\00-backlog.md"
		// on Windows and finds nothing.
		b, err := builtinFS.ReadFile(path.Join("builtin", n))
		if err != nil {
			return nil, err
		}
		l, err := parse(b, "builtin:"+n, true)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

// UserLanesDir is where custom lane files live. This is the catalogue: every
// lane a user has built or adopted, independent of any one project.
func UserLanesDir() string {
	if v := os.Getenv("JAIRA_LANES_DIR"); v != "" {
		return v
	}
	return inUserHome("lanes")
}

// inUserHome is name inside jaira's per-user directory: $JAIRA_HOME when it is
// set, like the rest of the per-user state, so a test that relocates it never
// reads the person's own lanes or default board; ~/.jaira otherwise. Empty
// when there is no home directory at all.
func inUserHome(name string) string {
	if v := os.Getenv("JAIRA_HOME"); v != "" {
		return filepath.Join(v, name)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".jaira", name)
}

// ProjectLanesDir is where a project scopes itself down to the lanes it
// actually uses. Per D-03 it is authoritative when present and non-empty: it
// replaces the catalogue as this project's second lane source rather than
// adding to it, so a project directory holding only three lane files means a
// three-lane board, not the catalogue plus three overrides.
func ProjectLanesDir(root string) string {
	return filepath.Join(root, ticket.DirName, "lanes")
}

// ProjectLanesActive reports whether root's project lane directory is
// currently authoritative per D-03: present and holding at least one lane
// file. Load and 'jaira lanes path' both need this same test, so it lives
// here once rather than as two copies that could drift apart.
func ProjectLanesActive(root string) bool {
	if root == "" {
		return false
	}
	projDir := ProjectLanesDir(root)
	if fi, err := os.Stat(projDir); err != nil || !fi.IsDir() {
		return false
	}
	matches, _ := laneFilePaths(projDir)
	return len(matches) > 0
}

// Load resolves this board's lanes.
//
// A board is its lane directory. When <root>/.jaira/lanes/ holds lane files,
// those files are the board — all of it, and nothing is added to them. The
// built-ins are compiled into the binary as the catalogue's standing offer
// (Installable lists them beside ~/.jaira/lanes); 'jaira lanes add' copies one
// onto a board, and nothing else does. On a shared board the directory is
// committed, so a clone runs the lanes it was shared with.
//
// A board whose lane directory is empty is set up on first load: the default
// board's selection, or the built-ins when there is none, are written into the
// directory as files with an order file — once, reported in Warnings. This is
// the one place a read writes. It was asked for: a board must never sit
// half-configured, and the next command reads files rather than a fallback.
// Boards from before this rule are brought over by migrateLegacy.
//
// A lane file the board already holds is never rewritten from the built-ins.
// The single exception is a named, once-only, one-field correction of a defect
// a shipped lane carried, applied only to a file still recognisable as that
// shipped lane — see correction. applyCorrections runs those and says so on
// stderr rather than in Warnings, because a correction speaks once and most
// callers here never read Warnings.
//
// An empty root, or a root with no .jaira/ at all, means no board is in hand —
// the launcher spans many, a test has none, 'jaira lanes template' needs the
// shape only — and Load returns the offer: built-ins plus the catalogue.
//
// A file whose id matches a shipped lane is that lane, not an override of
// anything: nothing is on the board to override. It is still compared with the
// shipped lane of that name, for one reason — if it drops a protection the
// shipped lane carried (requires-human-exit, terminal, requires-outcome,
// requires-nonmodel-signal) a warning names which, because those exist to stop
// an agent accepting its own work, and losing one silently is exactly what
// they guard against.
func Load(root string) (*Set, error) {
	builtins, err := Builtins()
	if err != nil {
		return nil, err
	}
	builtinByID := indexByID(builtins)

	var warnings []string
	var lanes []*Lane
	if root == "" || !boardExists(root) {
		// The offer: built-ins, with the catalogue laid over them. A catalogue
		// lane sharing a built-in's id stands in for it here, so what 'jaira
		// lanes add' offers under that id is the file the user wrote.
		lanes = builtins
		var w []string
		lanes, w = readLaneDir(UserLanesDir(), lanes, builtinByID)
		warnings = append(warnings, w...)
	} else {
		if !ProjectLanesActive(root) {
			w, err := setUp(root)
			if err != nil {
				return nil, err
			}
			warnings = append(warnings, w...)
		} else {
			warnings = append(warnings, migrateLegacy(root)...)
		}
		applyCorrections(root)
		var w []string
		lanes, w = readLaneDir(ProjectLanesDir(root), nil, builtinByID)
		warnings = append(warnings, w...)
	}
	orderIDs, _ := LoadOrder(root)
	set := assemble(lanes, orderIDs, warnings)
	if root != "" {
		set.readNewTickets(NewTicketsPath(root, ""))
	}
	return set, nil
}

// assemble orders lanes and applies the board-wide rules every board shares,
// whichever directory its lanes came from: Load's and LoadBoard's common tail.
func assemble(lanes []*Lane, orderIDs []string, warnings []string) *Set {
	ordered, orderWarn := order(lanes)

	// A board's order file decides column order — after: is a hint for where
	// a lane first lands, consulted only for a lane the file does not name.
	// So with an order file, a dangling anchor is not worth a warning: the
	// lane it pointed at was removed, and the order file already says where
	// everything goes. Without one, the anchors are all there is.
	if len(orderIDs) > 0 {
		var applyWarn []string
		ordered, applyWarn = applyOrder(ordered, orderIDs)
		warnings = append(warnings, applyWarn...)
	} else {
		warnings = append(warnings, orderWarn...)
	}

	warnings = append(warnings, checkContracts(ordered)...)
	for _, l := range ordered {
		if l.ContextInvalid != "" {
			warnings = append(warnings, ContextInvalidMessage(l))
		}
	}
	impliedFresh(ordered)
	warnings = append(warnings, protectShortPath(ordered)...)

	if !anyRequiresSpecified(ordered) {
		// A board could take requires-specified out of circulation entirely
		// (there is no built-in fallback for it the way there is for terminal or
		// requires-outcome): without it nothing marks the boundary between a
		// half-formed ticket and one ready to work, and a ticket can never be
		// promoted.
		warnings = append(warnings,
			"no installed lane declares requires-specified; a ticket can never be promoted into work")
	}

	set := &Set{Lanes: ordered, byID: map[string]*Lane{}, Warnings: warnings}
	for _, l := range ordered {
		set.byID[l.ID] = l
	}
	return set
}

// ContextInvalidMessage says what is wrong with a lane whose context: value is
// neither fresh nor shared, and what the board does with it meanwhile.
func ContextInvalidMessage(l *Lane) string {
	return fmt.Sprintf("lane %s: context %q must be %q or %q; it runs %s until the file is fixed",
		l.ID, l.ContextInvalid, ContextFresh, ContextShared, ContextFresh)
}

// impliedFresh applies the board-wide default for context:. Only a board on
// which no lane declares a valid context gets one — a board that wrote fresh
// or shared on any lane has said what it wants, "shared" included, and a
// guess laid over that would contradict it. An invalid value says nothing
// the board can act on, so it does not switch the default off: a typo like
// "Shared" on in-progress makes in-progress fresh and leaves review fresh
// too, rather than costing the board its independent look.
//
// The lane it marks is the last agentic lane before the first lane a person
// owns (requires-human-exit): the model's last look before a person's. A lane
// that only takes a question is not counted as that lane, because work passes
// it by (see Set.Next): on the shipped board HITL sits between testing and
// review, and counting it would make testing the fresh lane instead of
// review. On a board where no person owns a lane, the work ends in the
// terminal lane without anybody else's look, so there the default matters
// most: the last agentic lane before the first terminal one is marked, or the
// board's last agentic lane when nothing is terminal. A board with no agentic
// lane before that point has no fresh lane, and nothing is marked; see
// LacksFreshLane.
func impliedFresh(lanes []*Lane) {
	for _, l := range lanes {
		if l.Context != "" && l.ContextInvalid == "" {
			return
		}
	}
	end := slices.IndexFunc(lanes, func(l *Lane) bool {
		return l.RequiresHumanExit && !l.RequiresQuestion && !l.Agentic
	})
	if end < 0 {
		end = slices.IndexFunc(lanes, func(l *Lane) bool { return l.Terminal })
	}
	if end < 0 {
		end = len(lanes)
	}
	for _, l := range slices.Backward(lanes[:end]) {
		if l.Agentic {
			// A lane whose own typo already runs it fresh keeps its "!"
			// rather than a "*": the file is what needs fixing.
			if l.ContextInvalid == "" {
				l.Context = ContextFresh
				l.ContextImplied = true
			}
			return
		}
	}
}

// NoFreshLaneMessage is what 'jaira lanes' and 'jaira validate' say about a
// board LacksFreshLane is true for.
const NoFreshLaneMessage = "no agentic lane on this board runs in a fresh context, so the agent that wrote a change also judges it; set 'context: fresh' in the file of the lane that should judge it"

// LacksFreshLane reports a board on which agents work and none of their lanes
// is handed to a new one. That may be a choice (context: shared), so it is
// something to say and not an error. Without agentic lanes no agent judges
// anything, and there is nothing to say.
func (s *Set) LacksFreshLane() bool {
	agentic := false
	for _, l := range s.Lanes {
		if l.Agentic && l.Context == ContextFresh {
			return false
		}
		agentic = agentic || l.Agentic
	}
	return agentic
}

// boardExists reports whether root carries a .jaira/ directory at all — the
// difference between "this board has no lanes yet" and "this is not a board".
func boardExists(root string) bool {
	fi, err := os.Stat(filepath.Join(root, ticket.DirName))
	return err == nil && fi.IsDir()
}

// readLaneDir parses every lane file in dir onto lanes, in filename order. A
// file sharing an id with something already in lanes replaces it (that is how
// the catalogue lays over the built-ins in the offer); on a board lanes starts
// empty, so every file simply is a lane. Either way a file named like a shipped
// lane is checked for protections it drops, per Load's doc comment.
func readLaneDir(dir string, lanes []*Lane, builtinByID map[string]*Lane) ([]*Lane, []string) {
	var warnings []string
	if dir == "" {
		return lanes, nil
	}
	matches, _ := laneFilePaths(dir)
	seen := map[string]string{}
	for _, m := range matches {
		b, err := os.ReadFile(m)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("could not read lane %s: %v", m, err))
			continue
		}
		l, err := parse(b, m, false)
		if err != nil {
			warnings = append(warnings, err.Error())
			continue
		}
		if prev, dup := seen[l.ID]; dup {
			warnings = append(warnings, fmt.Sprintf(
				"lane %s: id %q already defined by %s and was ignored", m, l.ID, prev))
			continue
		}
		seen[l.ID] = m

		if base, shipped := builtinByID[l.ID]; shipped && !lanesEquivalent(base, l) {
			// Overrides labels the file in the settings screen as differing
			// from the shipped lane of that name. Only a dropped protection
			// is worth a warning; a lane the user changed on purpose is not.
			l.Overrides = base.ID
			if lost := droppedProtections(base, l); len(lost) > 0 {
				warnings = append(warnings, fmt.Sprintf(
					"lane %s: %q drops %s that the shipped lane of that name carries — an agent could now accept its own work here undetected",
					m, l.ID, strings.Join(lost, ", ")))
			}
		}
		lanes = replaceLane(lanes, l)
	}
	return lanes, warnings
}

// setUp writes a board's first lane directory: the default board's selection
// or, without one, the built-ins — each as a file, plus the order file. The
// returned warning says what was written, because a command that quietly
// creates a dozen files is a command whose output lies by omission.
func setUp(root string) ([]string, error) {
	offer, err := Load("")
	if err != nil {
		return nil, err
	}
	db, err := LoadDefaultBoard()
	if err != nil {
		return nil, err
	}
	ids, source := db.Lanes, "your default board"
	if len(ids) == 0 {
		source = "the built-in lanes"
		for _, l := range offer.Lanes {
			if l.Default {
				ids = append(ids, l.ID)
			}
		}
	}
	written, warnings, err := Materialise(root, offer, ids)
	if err != nil {
		return nil, err
	}
	// The built-ins are a board for code, and saying so is what lets a
	// teamlead tell it from a second board in the same repository. Lanes from
	// a default board could be a board for anything: those get no guess.
	if len(db.Lanes) == 0 {
		if err := writeDefaultDescription(root); err != nil {
			return nil, err
		}
	}
	warnings = append(warnings, fmt.Sprintf(
		"set up %s with %d lane(s) from %s — this board's lanes are its own now; 'jaira lanes' lists them, 'jaira lanes add|remove' changes them",
		ProjectLanesDir(root), len(written), source))
	return warnings, nil
}

// migrateLegacy brings a lane directory from before "a board is its lane
// directory" over to it. Back then Load injected the built-ins under whatever
// files the directory held, so a directory with three files was a
// thirteen-lane board, a "removed" file listed the built-ins to leave out, and
// the order file named lanes that had no file. Two signs mark such a
// directory: a "removed" file, or no order file at all.
//
// For each shipped lane the board used — every id the order file names, or
// every built-in when there is no order file — that has no file and is not in
// "removed", the shipped file is written beside the others, so the board keeps
// looking exactly as it did. Then the order file is written and "removed" is
// deleted, so this runs once. Everything done is reported.
func migrateLegacy(root string) []string {
	dir := ProjectLanesDir(root)
	_, orderErr := os.Stat(orderPath(root))
	_, removedErr := os.Stat(removedPath(root))
	if orderErr == nil && removedErr != nil {
		return nil // set up under the current rule; nothing to do
	}
	builtins, err := Builtins()
	if err != nil {
		return []string{fmt.Sprintf("could not read the built-in lanes to migrate %s: %v", dir, err)}
	}
	builtinByID := indexByID(builtins)
	removed := map[string]bool{}
	if ids, err := readIDList(removedPath(root)); err == nil {
		for _, id := range ids {
			removed[id] = true
		}
	}
	used := map[string]bool{}
	if ids, err := LoadOrder(root); err == nil && len(ids) > 0 {
		for _, id := range ids {
			used[id] = true
		}
	} else {
		for _, l := range builtins {
			// The default lanes, not every shipped one: a legacy directory with
			// no order file implied the board a fresh board got back then, and
			// that never included a lane shipped with "default-board: false".
			// Reading Builtin here would hand an old board three lanes it
			// never had.
			if l.Default {
				used[l.ID] = true
			}
		}
	}

	var wrote []string
	var warnings []string
	for _, l := range builtins {
		if !used[l.ID] || removed[l.ID] {
			continue
		}
		held, err := LaneFile(root, l.ID)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("migrating %s: %v", dir, err))
			continue
		}
		if held != "" {
			continue
		}
		if _, err := Export(l, dir, false); err != nil {
			warnings = append(warnings, fmt.Sprintf("migrating %s: could not write %s: %v", dir, l.ID, err))
			continue
		}
		wrote = append(wrote, l.ID)
	}
	if orderErr != nil {
		// Order it as the old board showed it: shipped lanes in shipped order,
		// custom lanes by their anchors. readLaneDir returns filename order,
		// so the shipped ones are re-sequenced by Builtins() first. These Lane
		// values are for ordering only and are discarded; Load reads the
		// directory afresh.
		parsed, _ := readLaneDir(dir, nil, nil)
		byID := make(map[string]*Lane, len(parsed))
		for _, l := range parsed {
			byID[l.ID] = l
		}
		var lanes []*Lane
		for _, b := range builtins {
			if l, ok := byID[b.ID]; ok {
				l.Builtin = true
				lanes = append(lanes, l)
			}
		}
		for _, l := range parsed {
			if _, shipped := builtinByID[l.ID]; !shipped {
				lanes = append(lanes, l)
			}
		}
		ordered, _ := order(lanes)
		ids := make([]string, 0, len(ordered))
		for _, l := range ordered {
			ids = append(ids, l.ID)
		}
		if err := SaveOrder(root, ids); err != nil {
			warnings = append(warnings, fmt.Sprintf("migrating %s: could not write the order file: %v", dir, err))
		}
	}
	if removedErr == nil {
		if err := os.Remove(removedPath(root)); err != nil {
			warnings = append(warnings, fmt.Sprintf("migrating %s: could not delete the obsolete 'removed' file: %v", dir, err))
		}
	}
	msg := fmt.Sprintf("migrated %s: a board is its lane directory now, nothing is implied", dir)
	if len(wrote) > 0 {
		msg += fmt.Sprintf("; wrote the %d shipped lane(s) this board used without a file: %s", len(wrote), strings.Join(wrote, ", "))
	}
	if orderErr != nil {
		msg += "; wrote the order file"
	}
	if removedErr == nil {
		msg += "; deleted the obsolete 'removed' file"
	}
	return append([]string{msg}, warnings...)
}

// lanesEquivalent reports whether replacement behaves exactly like base, so a
// file that merely re-ships a built-in unchanged is not treated as an
// override.
//
// Every field that can change what the lane actually does is compared: what
// gates it (RequiresQuestion, RequiresOutcome, RequiresNonModelSignal,
// RequiresHumanExit, RequiresOption, RequiresSpecified, Terminal), what it
// takes and gives an agent (InputRequires, OutputProduces, ModelTier,
// Agentic), what it says (Prompt, Name, Description — a person or an agent
// reads these to decide what the lane is for, so a changed description is a
// real change even though it does not touch a gate), and where it sits
// (After, Precedence).
//
// Creator is deliberately excluded: it records who made the file, not what it
// does, and a plain copy — 'jaira lanes use' — never carries the built-in's
// "jaira" default forward, so comparing it would flag every unmodified copy as
// changed. ID, Builtin, Source and Overrides are excluded for a different
// reason: ID is what matched base and replacement to each other in the
// caller, Builtin/Source describe provenance rather than behaviour, and
// Overrides is set by the caller after this comparison returns, so it carries
// no information yet on either side.
func lanesEquivalent(base, replacement *Lane) bool {
	return base.Name == replacement.Name &&
		base.Description == replacement.Description &&
		base.After == replacement.After &&
		base.Precedence == replacement.Precedence &&
		base.Agentic == replacement.Agentic &&
		base.Terminal == replacement.Terminal &&
		base.ModelTier == replacement.ModelTier &&
		base.Context == replacement.Context &&
		base.ContextInvalid == replacement.ContextInvalid &&
		base.RequiresQuestion == replacement.RequiresQuestion &&
		base.RequiresBlockedReason == replacement.RequiresBlockedReason &&
		base.RequiresCommits == replacement.RequiresCommits &&
		base.RequiresOutcome == replacement.RequiresOutcome &&
		base.RequiresNonModelSignal == replacement.RequiresNonModelSignal &&
		base.RequiresHumanExit == replacement.RequiresHumanExit &&
		base.RequiresOption == replacement.RequiresOption &&
		slices.Equal(base.BugfixSkips, replacement.BugfixSkips) &&
		base.RequiresApproval == replacement.RequiresApproval &&
		base.RequiresSpecified == replacement.RequiresSpecified &&
		base.Prompt == replacement.Prompt &&
		base.Skill == replacement.Skill &&
		base.Script == replacement.Script &&
		base.ReceiptRequired == replacement.ReceiptRequired &&
		slices.Equal(base.RejectsTo, replacement.RejectsTo) &&
		base.MaxRounds == replacement.MaxRounds &&
		base.Agents == replacement.Agents &&
		slices.Equal(base.VerdictAccept, replacement.VerdictAccept) &&
		slices.Equal(base.VerdictSendBack, replacement.VerdictSendBack) &&
		slices.Equal(base.InputRequires, replacement.InputRequires) &&
		slices.Equal(base.OutputProduces, replacement.OutputProduces)
}

// droppedProtections reports which of a built-in's protections a replacement
// no longer carries, in a fixed order so the warning is deterministic.
func droppedProtections(base, replacement *Lane) []string {
	var lost []string
	if base.RequiresHumanExit && !replacement.RequiresHumanExit {
		lost = append(lost, "requires-human-exit")
	}
	if base.Terminal && !replacement.Terminal {
		lost = append(lost, "terminal")
	}
	if base.RequiresOutcome && !replacement.RequiresOutcome {
		lost = append(lost, "requires-outcome")
	}
	if base.RequiresNonModelSignal && !replacement.RequiresNonModelSignal {
		lost = append(lost, "requires-nonmodel-signal")
	}
	return lost
}

// replaceLane drops the lane sharing replacement's ID and appends replacement
// in its place. The replacement is not itself marked Builtin, so order() will
// position it by its own "after" like any other custom lane — an override
// does not inherit the shipped slot of the lane it displaced.
func replaceLane(lanes []*Lane, replacement *Lane) []*Lane {
	out := make([]*Lane, 0, len(lanes))
	for _, l := range lanes {
		if l.ID != replacement.ID {
			out = append(out, l)
		}
	}
	return append(out, replacement)
}

func anyRequiresSpecified(lanes []*Lane) bool {
	for _, l := range lanes {
		if l.RequiresSpecified {
			return true
		}
	}
	return false
}

// order places each lane after its anchor, falling back to just before the
// terminal lane when the anchor is not installed — a shared lane file that
// references someone else's custom lane still loads rather than breaking.
func order(lanes []*Lane) ([]*Lane, []string) {
	var warnings []string
	present := map[string]bool{}
	for _, l := range lanes {
		present[l.ID] = true
	}

	// Built-ins keep their shipped order; custom lanes are inserted relative to
	// their anchors.
	var out []*Lane
	for _, l := range lanes {
		if l.Builtin {
			out = append(out, l)
		}
	}

	var pending []*Lane
	for _, l := range lanes {
		if !l.Builtin {
			pending = append(pending, l)
		}
	}

	// Repeatedly place any lane whose anchor is already positioned. This
	// resolves chains of custom lanes anchored to each other.
	for progress := true; progress && len(pending) > 0; {
		progress = false
		var still []*Lane
		for _, l := range pending {
			idx := indexOf(out, l.After)
			// No anchor is a statement, not a broken reference: park before
			// the terminal lane, or at the front when nothing is placed yet.
			// That last case is what a materialised lane directory looks like
			// — every lane is a file, so nothing is Builtin and out starts
			// empty — and it used to fall through into the unresolved-anchor
			// branch below, because terminalIndex of an empty list is 0 and
			// present[""] is false.
			if l.After == "" {
				idx = terminalIndex(out) - 1
			} else if idx < 0 {
				if !present[l.After] {
					warnings = append(warnings, fmt.Sprintf(
						"lane %s: anchor %q is not installed; placed before the terminal lane",
						l.Source, l.After))
					idx = terminalIndex(out) - 1
				} else {
					still = append(still, l) // anchor exists but is not placed yet
					continue
				}
			}
			at := idx + 1
			if at > len(out) {
				at = len(out)
			}
			out = append(out[:at], append([]*Lane{l}, out[at:]...)...)
			progress = true
		}
		pending = still
	}
	for _, l := range pending { // cyclic anchors
		warnings = append(warnings, fmt.Sprintf(
			"lane %s: anchor %q forms a cycle; appended at the end", l.Source, l.After))
		out = append(out, l)
	}
	return out, warnings
}

func indexOf(ls []*Lane, id string) int {
	if id == "" {
		return -1
	}
	for i, l := range ls {
		if l.ID == id {
			return i
		}
	}
	return -1
}

// terminalIndex finds the first terminal lane, or the end of the list.
func terminalIndex(ls []*Lane) int {
	for i, l := range ls {
		if l.Terminal {
			return i
		}
	}
	return len(ls)
}

// checkContracts walks lanes in display order and warns when a lane's
// input-requires names a field that nothing before it — the ticket itself,
// per ticket.SuppliedFields, or an earlier lane's output-produces — supplies.
// A lane ordered before its own producer otherwise fails later and opaquely,
// with "missing: plan" at the moment an agent asks for its input; this is
// the same load-time treatment the cycle check above already gives to a bad
// anchor.
//
// column order still follows after:, unchanged by this check — precedence is
// the merge rank (see Lane.Precedence), not a position, and this function
// does not touch either.
func checkContracts(lanes []*Lane) []string {
	available := make(map[string]bool, len(ticket.SuppliedFields))
	for _, f := range ticket.SuppliedFields {
		available[f] = true
	}
	// A global producer lookup, independent of position, so a violation can
	// name which installed lane produces the field — even when that lane is
	// simply ordered too late to help the one asking for it yet.
	producer := map[string]string{}
	for _, l := range lanes {
		for _, p := range l.OutputProduces {
			if _, exists := producer[p]; !exists {
				producer[p] = l.ID
			}
		}
	}

	installed := make(map[string]bool, len(lanes))
	for _, l := range lanes {
		installed[l.ID] = true
	}

	var warnings []string
	for _, l := range lanes {
		// A back edge is only useful if it points somewhere a ticket can actually
		// go, and a lane that sends work back to itself is not a loop, it is a
		// stall.
		// Each target is judged on its own, so a lane that declares one good
		// back edge and one bad one is told which of them is the bad one.
		for _, target := range l.RejectsTo {
			switch {
			case target == l.ID:
				warnings = append(warnings, fmt.Sprintf(
					"lane %s: rejects-to names itself, which would stall rather than loop", l.ID))
			case !installed[target]:
				warnings = append(warnings, fmt.Sprintf(
					"lane %s: rejects-to %q is not installed, so rejected work has nowhere to go",
					l.ID, target))
			}
		}
		// An approval only a person's exit writes: a lane that names one
		// nobody can give would refuse every ticket for good.
		if a := l.RequiresApproval; a != "" {
			src := indexOf(lanes, a)
			switch {
			case src < 0:
				warnings = append(warnings, fmt.Sprintf(
					"lane %s: requires-approval %q is not installed, so no ticket can enter it", l.ID, a))
			case !lanes[src].RequiresHumanExit:
				warnings = append(warnings, fmt.Sprintf(
					"lane %s: requires-approval %q is not a requires-human-exit lane, so nothing ever approves out of it", l.ID, a))
			case src >= indexOf(lanes, l.ID):
				warnings = append(warnings, fmt.Sprintf(
					"lane %s: requires-approval %q is ordered after it, so no ticket can be approved there first", l.ID, a))
			}
		}
		for _, want := range l.InputRequires {
			if available[want] {
				continue
			}
			if prod, ok := producer[want]; ok {
				warnings = append(warnings, fmt.Sprintf(
					"lane %s: requires %q, but %s (which produces it) is ordered after it",
					l.ID, want, prod))
			} else {
				warnings = append(warnings, fmt.Sprintf(
					"lane %s: requires %q, which no installed lane produces", l.ID, want))
			}
		}
		for _, p := range l.OutputProduces {
			available[p] = true
		}
	}
	return warnings
}

// Passthrough synthesises a read-only column for a status no installed lane
// claims. Hiding such tickets would be a worse failure than showing an inert
// column: the ticket still exists and the user needs to know it does.
func Passthrough(id string) *Lane {
	return &Lane{
		ID:          id,
		Name:        id,
		Description: "Unrecognized lane. Install the lane file to work these tickets.",
		Precedence:  -1,
		Unknown:     true,
	}
}

// Columns returns the lanes to draw for a given set of ticket statuses,
// appending passthrough columns for any status with no matching lane. Unknown
// lanes are sorted alphabetically among themselves so the board is deterministic.
func (s *Set) Columns(statuses []string) []*Lane {
	out := append([]*Lane{}, s.Lanes...)
	var unknown []string
	seen := map[string]bool{}
	for _, st := range statuses {
		if st == "" || seen[st] {
			continue
		}
		seen[st] = true
		if _, ok := s.byID[st]; !ok {
			unknown = append(unknown, st)
		}
	}
	sort.Strings(unknown)
	for _, u := range unknown {
		out = append(out, Passthrough(u))
	}
	return out
}

// indexByID maps each lane's id to the lane.
func indexByID(lanes []*Lane) map[string]*Lane {
	out := make(map[string]*Lane, len(lanes))
	for _, l := range lanes {
		out[l.ID] = l
	}
	return out
}
