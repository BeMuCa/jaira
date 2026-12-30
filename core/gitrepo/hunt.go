package gitrepo

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/people"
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
	// Open: the newest hunt found a blocker that no later hunt, no decision
	// and, with stop-after-fix, no committed correction settled; or the limit
	// of readings holds.
	Open bool `json:"-"`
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
	// A closing line's own count of blockers, and the line a second hunter
	// for secrets ends with.
	huntNoBlocker = regexp.MustCompile(`\b0 (of them (a )?blockers?|findings|change)\b`)
	secretsDone   = regexp.MustCompile(`^secrets hunt: done\b`)
	// A decision about the hunts settles a blocker; 'hunt:' keeps a decision
	// about anything else from doing it. It lets the hunts go on past
	// MaxHuntReads only when the teamlead or a person signed it: the limit is
	// there so that somebody else than an agent on the ticket looks.
	decision = regexp.MustCompile(`(?i)^decision\s*\(([^)]+)\)\s*:\s*hunt:`)
)

// IsHuntNote reports a note the hunts are read from: a finding, a closing line,
// the secrets hunter's last line or a decision about the hunts.
func IsHuntNote(text string) bool {
	text = strings.TrimSpace(text)
	return strings.HasPrefix(text, "bughunt:") || secretsDone.MatchString(text) || decision.MatchString(text)
}

// ClosingLineReads reports whether the hunt a closing line ends read the code
// of t: every commit of t is one the line's commit descends from, and every
// file they touch that is there at that commit is listed. Any other note reads
// true. A ticket without code here was read by nobody.
func (r *Repo) ClosingLineReads(text string, t *ticket.Ticket) (bool, error) {
	text = strings.TrimSpace(text)
	done := huntDone.FindStringSubmatch(text)
	if done == nil {
		return true, nil
	}
	at := strings.LastIndex(text, "files: ")
	if at < 0 {
		return false, nil
	}
	listed := splitHuntFiles(text[at+len("files: "):])
	commits, err := r.CommitsForTicket(t.Path, t.ID)
	if err != nil {
		return false, err
	}
	code, err := r.codeOf(commits)
	if err != nil || len(code) == 0 {
		return false, err
	}
	for _, c := range commits {
		if _, err := r.run("merge-base", "--is-ancestor", c, done[1]); err != nil {
			return false, nil
		}
	}
	there, err := r.run(append([]string{"-c", "core.quotePath=false", "ls-tree", "-r", "--name-only", "--full-tree", "-z", done[1], "--"}, code...)...)
	if err != nil {
		return false, err
	}
	for _, f := range strings.Split(there, "\x00") {
		if f != "" && !slices.Contains(listed, f) {
			return false, nil
		}
	}
	return true, nil
}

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
	overdue bool     // open, or not decided by the teamlead or a person
	closed  bool     // the closing hunt ran
}

// readHunts reads the hunts off the notes. persons names whose decision lifts
// the limit beside the teamlead's; it is asked only when such a note is there,
// because it asks git.
func readHunts(t *ticket.Ticket, persons func() []string) huntLog {
	var l huntLog
	// blocker notes since the last closing line; secrets: a second hunter's
	// last line stands behind them.
	blocker, secrets := false, false
	for _, n := range ticket.Notes(t.Body) {
		text := strings.TrimSpace(n.Text)
		switch {
		case huntBlocker.MatchString(text):
			blocker = true
		case secretsDone.MatchString(text):
			secrets = secrets || blocker && !huntNoBlocker.MatchString(text)
		case huntDone.MatchString(text):
			l.reads++
			l.at = huntDone.FindStringSubmatch(text)[1]
			l.files = nil
			counts := text
			if at := strings.LastIndex(text, "files: "); at >= 0 {
				counts = text[:at]
				l.files = splitHuntFiles(text[at+len("files: "):])
			}
			l.closed = l.closed || huntClosing.MatchString(text)
			// A hunter that died between its blocker note and its closing
			// line must not count against the next one, which found none.
			found := secrets || blocker && !huntNoBlocker.MatchString(counts)
			l.open, l.overdue, l.found = found, found, l.found || found
			blocker, secrets = false, false
		case decision.MatchString(text):
			l.open = false
			if liftsLimit(decision.FindStringSubmatch(text)[1], persons) {
				l.overdue = false
			}
		}
	}
	// No closing line followed: the hunter may have died, and the blocker is
	// still owed its closing hunt.
	l.found = l.found || blocker
	return l
}

// liftsLimit reports a signature that begins with "teamlead" or with a name of
// a person: "Alex via jaira-8b, 2026-12-28" is Alex's.
func liftsLimit(signed string, persons func() []string) bool {
	signed = strings.ToLower(strings.TrimSpace(signed))
	begins := func(name string) bool {
		name = strings.ToLower(strings.TrimSpace(name))
		rest, ok := strings.CutPrefix(signed, name)
		next, _ := utf8.DecodeRuneInString(rest)
		return ok && name != "" && (rest == "" || !unicode.IsLetter(next) && !unicode.IsDigit(next) && next != '-' && next != '_')
	}
	return begins("teamlead") || slices.ContainsFunc(persons(), begins)
}

// persons are the names the board knows people by, and t's own two. A list
// that cannot be read leaves those two: the teamlead still decides.
func (r *Repo) persons(t *ticket.Ticket) []string {
	names := []string{t.Assignee, t.Creator}
	if l, err := people.Load(&gitref.Repo{Dir: r.Dir}); err == nil {
		for _, p := range l.People {
			names = append(append(names, p.Name), p.Aliases...)
		}
	}
	return names
}

// JoinHuntFiles writes the file list of a closing line. The line is pasted into
// a shell command inside quotes, so whatever a shell could read in a name —
// and whatever would break the line or the list — is written as %XX; a space is
// escaped. The list splits back into the same names.
func JoinHuntFiles(files []string) string {
	escaped := make([]string, len(files))
	for i, f := range files {
		var b strings.Builder
		for len(f) > 0 {
			r, n := utf8.DecodeRuneInString(f)
			switch {
			case r == ' ':
				b.WriteString(`\ `)
			case strings.ContainsRune("$`\"'\\!%", r), r == utf8.RuneError && n == 1, !unicode.IsPrint(r):
				for _, c := range []byte(f[:n]) {
					fmt.Fprintf(&b, "%%%02X", c)
				}
			default:
				b.WriteString(f[:n])
			}
			f = f[n:]
		}
		escaped[i] = b.String()
	}
	return strings.Join(escaped, " ")
}

var huntEscape = regexp.MustCompile(`%[0-9A-F]{2}`)

func splitHuntFiles(list string) []string {
	const space = "\x00"
	files := strings.Fields(strings.ReplaceAll(list, `\ `, space))
	for i := range files {
		files[i] = huntEscape.ReplaceAllStringFunc(strings.ReplaceAll(files[i], space, " "), func(e string) string {
			c, _ := strconv.ParseUint(e[1:], 16, 8)
			return string([]byte{byte(c)})
		})
	}
	return files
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
func (r *Repo) HuntPlan(t *ticket.Ticket, mates ...*ticket.Ticket) (Plan, error) {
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
	// One hunt reads the change of a whole shipment.
	for _, m := range mates {
		more, err := r.CommitsForTicket(m.Path, m.ID)
		if err != nil {
			return p, err
		}
		for _, c := range more {
			if !slices.Contains(commits, c) {
				commits = append(commits, c)
			}
		}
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

	log := readHunts(t, func() []string { return r.persons(t) })
	p.Reads = log.reads
	var since []string
	reached := false
	if log.reads > 0 {
		since, reached, err = r.codeSince(log.at, commits)
		if err != nil {
			return p, err
		}
	}
	due := log.found && !log.closed
	// A member that joined after the last reading brings files no reading
	// listed, committed before it: they are read whole.
	if len(mates) > 0 && log.reads > 0 && len(log.files) > 0 {
		for _, f := range p.Files {
			if !slices.Contains(log.files, f) && !slices.Contains(since, f) {
				since = append(since, f)
			}
		}
	}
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

// codeSince lists the files those of commits changed that came after the
// commit a hunt ran at. reached is false where HEAD does not contain it
// (rebased, amended): nothing can be said then about what came after. A merge
// of the ticket counts: codeOf lists of it only what differs from every
// parent, so what its resolution wrote.
func (r *Repo) codeSince(at string, commits []string) (files []string, reached bool, err error) {
	if _, err := r.run("merge-base", "--is-ancestor", at, "HEAD"); err != nil {
		return nil, false, nil
	}
	later, err := r.run("rev-list", at+"..HEAD")
	if err != nil {
		return nil, true, err
	}
	newer := strings.Fields(later)
	files, err = r.codeOf(slices.DeleteFunc(slices.Clone(commits), func(sha string) bool { return !slices.Contains(newer, sha) }))
	return files, true, err
}

// blockerOpen reports a blocker of the newest hunt that nothing settled. A
// ticket with stop-after-fix runs no hunt over its correction, so there a
// commit of its code settles it; the limit of readings only a decision lifts.
func (r *Repo) blockerOpen(t *ticket.Ticket, log huntLog) bool {
	switch {
	case log.overdue && log.reads >= MaxHuntReads:
		return true
	case !log.open || !t.StopAfterFix:
		return log.open
	}
	commits, err := r.CommitsForTicket(t.Path, t.ID)
	if err != nil {
		return true
	}
	since, _, err := r.codeSince(log.at, commits)
	return err != nil || len(since) == 0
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
	log := readHunts(t, func() []string { return r.persons(t) })
	if log.reads == 0 {
		return nil
	}
	h := &Hunt{At: log.at, State: HuntOK, ClosingDue: log.found && !log.closed,
		Open: r.blockerOpen(t, log)}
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
	Open        bool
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
		rep.State, rep.At, rep.ClosingDue, rep.Open = h.State, h.At, h.ClosingDue, h.Open
	}
	return rep
}
