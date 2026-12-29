package gitrepo

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Hunt is the newest finished bug hunt: the commit it ran at, and what it
// says about the code now. A chat handed four notes cannot work that out: the
// hunt's note has scrolled out of them by the time a ticket waits for a
// person, and a merge from master moves HEAD past the hunt's commit without
// changing anything it read. The newest line may be a first hunt, the check of
// a correction or a closing hunt: each lists every file of the change, so a hunt
// and the checked corrections after it stand together. A file committed since
// that no hunt listed does not change State; HuntPlan names it. State is one of:
//
//   - ok: nothing the ticket committed since touched the files it read
//   - fail: a commit of the ticket since then did, or this checkout does not
//     contain the hunt's commit
//   - unknown: no such commit, but a file it read is changed and not
//     committed — git cannot tell whether the hunt saw that change; also
//     when git cannot answer at all. Never drawn red: no clock is read
//   - skipped: the ticket sets stop-after-fix, so a fix round runs its tests
//     and no hunt, or it is on a short path that runs none — a hunt that no
//     longer covers the code, or none at all,
//     is the choice the ticket made, not a fault
type Hunt struct {
	At    string `json:"at"`
	State string `json:"state"`
	// ClosingDue: a hunt found a blocker, and the whole change was not read
	// once more since (HuntPlan).
	ClosingDue bool `json:"closing_due"`
}

// The states a Hunt reports.
const (
	HuntOK      = "ok"
	HuntFail    = "fail"
	HuntUnsure  = "unknown"
	HuntSkipped = "skipped"
)

// huntDone is the closing line a bug hunt writes: "bughunt: done at <commit>
// ...; files: <path> <path>". The file list is the hunt's own account of what
// it read; without one the hunt is taken to have read all code.
var huntDone = regexp.MustCompile(`^bughunt: done at ([0-9a-f]{7,40})\b`)

var (
	huntClosing = regexp.MustCompile(`^bughunt: done at [0-9a-f]{7,40} - closing hunt\b`)
	huntBlocker = regexp.MustCompile(`^bughunt: change: blocker:`)
	// A decision about the hunts settles a blocker; 'hunt:' keeps a decision
	// about anything else from doing it. It also lets the hunts go on past
	// MaxHuntReads, unless the agent that carries the ticket signed it: the
	// limit is there so that somebody else looks.
	decision        = regexp.MustCompile(`(?i)^decision\s*\(([^)]+)\)\s*:\s*hunt:`)
	decisionByAgent = regexp.MustCompile(`(?i)^\s*(jaira[-_ ])?(role[-_ ])?(worker|dispatcher|agent|bughunt)`)
)

// MaxHuntReads is how often agents read a ticket's change before a blocker in
// it goes to the teamlead instead of into another correction.
const MaxHuntReads = 4

// huntLog is what the notes say about the hunts so far.
type huntLog struct {
	reads   int      // closing lines
	at      string   // the commit of the newest
	files   []string // what it lists; empty means all code
	found   bool     // some hunt found a blocker
	open    bool     // the newest did, and no decision was written since
	overdue bool     // open, or decided only by the agent carrying the ticket
	closed  bool     // the closing hunt ran
}

func readHunts(t *ticket.Ticket) huntLog {
	var l huntLog
	blocker := false
	for _, n := range ticket.Notes(t.Body) {
		text := strings.TrimSpace(n.Text)
		switch {
		case huntBlocker.MatchString(text):
			blocker, l.found = true, true
		case huntDone.MatchString(text):
			l.reads++
			l.at = huntDone.FindStringSubmatch(text)[1]
			l.files = nil
			if at := strings.LastIndex(text, "files: "); at >= 0 {
				l.files = strings.Fields(text[at+len("files: "):])
			}
			l.closed = l.closed || huntClosing.MatchString(text)
			l.open, l.overdue, blocker = blocker, blocker, false
		case decision.MatchString(text):
			l.open = false
			if !decisionByAgent.MatchString(decision.FindStringSubmatch(text)[1]) {
				l.overdue = false
			}
		}
	}
	return l
}

// The readings HuntPlan asks for.
const (
	ReadFirst   = "first"   // the whole change, never read before
	ReadFix     = "fix"     // what changed since the last reading
	ReadClosing = "closing" // the whole change once more, after a blocker
	ReadNothing = "nothing" // the change is read
	ReadCommit  = "commit"  // a file of the change is edited and not committed
	ReadMissing = "missing" // no code of the ticket is in this checkout
	ReadBlocked = "blocker" // read, and its blocker is not corrected yet
	ReadLimit   = "limit"   // the teamlead or a person decides first
)

// Plan is what a bug hunter reads next: files, commits and the kind of
// reading, and nothing of what the ticket says.
type Plan struct {
	Read  string   `json:"read"`
	Reads int      `json:"reads"` // how many are done
	Max   int      `json:"max"`
	Head  string   `json:"head"`
	Since string   `json:"since,omitempty"` // Diff is read from here
	Whole []string `json:"whole"`
	Diff  []string `json:"diff"`
	Files []string `json:"files"` // every file of the change, for the closing line
	// Deleted names, for a reading of the whole change, what is no longer
	// there to read: a check that went away is on no other list.
	Deleted []string `json:"deleted"`
	Commits []string `json:"commits"`
	// Uncommitted is every changed or new file no commit has yet, whoever it
	// belongs to. No reading covers it.
	Uncommitted []string `json:"uncommitted"`
}

// HuntPlan works out which reading of the change is due (ESGK5H). A change is
// read whole once; a correction is read by itself, and a file no hunt has
// listed is read whole. If any hunt found a blocker, the whole change is read
// once more after the last correction came back clean, because later readings
// see only the corrections. Every correction is read, so the number of readings
// is not capped; what is capped is how many blockers are corrected before
// somebody other than the agent carrying the ticket decides.
//
// The change is the commits HuntCheck goes by, so a hunt the gate demands is
// never one that is not due here. Only commits are read: a closing line names
// a commit, and nothing would tell whether a hunter saw an edit made beside it.
func (r *Repo) HuntPlan(t *ticket.Ticket) (Plan, error) {
	p := Plan{Max: MaxHuntReads, Whole: []string{}, Diff: []string{}, Files: []string{}, Deleted: []string{}, Commits: []string{}, Uncommitted: []string{}}
	head, err := r.HeadSHA()
	if err != nil {
		return p, err
	}
	p.Head = head
	commits, err := r.CommitsForTicket(t.Path, t.ID)
	if err != nil {
		return p, err
	}
	p.Commits = append(p.Commits, commits...)
	all, err := r.codeOf(commits)
	if err != nil {
		return p, err
	}
	root, err := r.Root()
	if err != nil {
		return p, err
	}
	onDisk := func(f string) bool {
		_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(f)))
		return err == nil
	}
	var gone []string
	for _, f := range all {
		if onDisk(f) {
			p.Files = append(p.Files, f)
		} else {
			gone = append(gone, f)
		}
	}
	uncommitted, err := r.uncommittedCode()
	if err != nil {
		return p, err
	}
	p.Uncommitted = append(p.Uncommitted, uncommitted...)
	edited := slices.ContainsFunc(all, func(f string) bool { return slices.Contains(uncommitted, f) })

	log := readHunts(t)
	p.Reads = log.reads
	var since []string
	reached := false
	if log.reads > 0 {
		_, err := r.run("merge-base", "--is-ancestor", log.at, "HEAD")
		if reached = err == nil; reached {
			// A merge is left out, as in HuntCoverage: it brings in what
			// other tickets changed.
			later, err := r.run("rev-list", "--no-merges", log.at+"..HEAD")
			if err != nil {
				return p, err
			}
			newer := strings.Fields(later)
			since, err = r.codeOf(slices.DeleteFunc(slices.Clone(commits), func(sha string) bool { return !slices.Contains(newer, sha) }))
			if err != nil {
				return p, err
			}
		}
	}
	due := log.found && !log.closed
	switch {
	case len(all) == 0:
		p.Read = ReadMissing // never "nothing": the code may be elsewhere
	case log.overdue && log.reads >= MaxHuntReads:
		p.Read = ReadLimit
	case edited:
		p.Read = ReadCommit
	case log.reads == 0:
		p.Read = ReadFirst
	case !reached && due:
		p.Read = ReadClosing
	case !reached:
		p.Read = ReadFirst // rebased: a diff would list other people's work
	case len(since) > 0 && !(due && t.StopAfterFix): // that closing hunt reads the correction too
		p.Read = ReadFix
	case log.open && len(since) == 0:
		p.Read = ReadBlocked
	case due:
		p.Read = ReadClosing
	default:
		p.Read = ReadNothing
	}
	switch p.Read {
	case ReadFirst, ReadClosing:
		p.Whole = p.Files
		p.Deleted = append(p.Deleted, gone...)
	case ReadFix:
		p.Since = log.at
		for _, f := range since {
			if known := len(log.files) == 0 || slices.Contains(log.files, f); known || !onDisk(f) {
				p.Diff = append(p.Diff, f)
			} else {
				p.Whole = append(p.Whole, f)
			}
		}
	}
	return p, nil
}

// codeOf lists the files these commits changed, without board data. Of a merge
// it lists what differs from every parent.
func (r *Repo) codeOf(shas []string) ([]string, error) {
	if len(shas) == 0 { // git show without a commit shows HEAD
		return nil, nil
	}
	out, err := r.run(append([]string{"-c", "core.quotePath=false", "-c", "diff.relative=false", "show", "--no-renames", "--format=", "--name-only", "-z"}, shas...)...)
	if err != nil {
		return nil, err
	}
	files := r.codeIn(out)
	slices.Sort(files)
	return slices.Compact(files), nil
}

// uncommittedCode lists the files changed and not committed, new ones
// included, without board data and jaira's own block in an agent file.
func (r *Repo) uncommittedCode() ([]string, error) {
	changed, err := r.run("-c", "core.quotePath=false", "-c", "diff.relative=false", "diff", "--no-renames", "--name-only", "-z", "HEAD", "--", ":/")
	if err != nil {
		return nil, err
	}
	others, err := r.run("-c", "core.quotePath=false", "ls-files", "--others", "--exclude-standard", "--full-name", "-z", "--", ":/")
	if err != nil {
		return nil, err
	}
	return append(r.codeIn(r.withoutOwnBlocks(changed)), r.codeIn(others)...), nil
}

// LastHunt reads the newest hunt off the notes, nil when none finished and
// the ticket may not go without one: it does not set stop-after-fix, and
// leftOut, the board's word that its short path runs no hunt
// (lane.Set.HuntLeftOut), is false.
func (r *Repo) LastHunt(t *ticket.Ticket, leftOut bool) *Hunt {
	h := r.newestHunt(t)
	if (t.StopAfterFix || leftOut) && (h == nil || h.State == HuntFail) {
		if h == nil {
			h = &Hunt{}
		}
		h.State = HuntSkipped
	}
	return h
}

func (r *Repo) newestHunt(t *ticket.Ticket) *Hunt {
	log := readHunts(t)
	if log.reads == 0 {
		return nil
	}
	h := &Hunt{At: log.at, State: HuntOK, ClosingDue: log.found && !log.closed}
	switch state, err := r.HuntCoverage(log.at, t.ID, log.files); {
	case err != nil || state == HuntUnknown:
		h.State = HuntUnsure
	case state == HuntStale:
		h.State = HuntFail
	}
	return h
}

// HuntReport has the fields of gate.HuntReport, so a caller converts one to
// the other. gitrepo cannot import gate: core/board's tests import gitrepo,
// and gate reaches core/board through lane.
type HuntReport struct {
	CodeChanged bool
	State       string
	At          string
	Head        string
	ClosingDue  bool
}

// HuntCheck is what the gate asks before a ticket reaches the lane a person
// releases (gate.Env.Hunt): whether its commits changed a path that is not
// board data (isBoardData) — a ticket whose commits carry only its own file,
// tags or milestones has nothing to hunt — its newest hunt and HEAD. Git
// failing to list the commits reads as no code changed: the gate refuses on
// what git shows, never on what it could not read.
func (r *Repo) HuntCheck(t *ticket.Ticket) HuntReport {
	shas, err := r.CommitsForTicket(t.Path, t.ID)
	if err != nil {
		return HuntReport{}
	}
	if files, err := r.codeOf(shas); err != nil || len(files) == 0 {
		return HuntReport{}
	}
	rep := HuntReport{CodeChanged: true}
	rep.Head, _ = r.HeadSHA()
	if h := r.LastHunt(t, false); h != nil {
		rep.State, rep.At, rep.ClosingDue = h.State, h.At, h.ClosingDue
	}
	return rep
}
