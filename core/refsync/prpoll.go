package refsync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/pr"
	"github.com/BeMuCa/jaira/core/ticket"
)

// PRPoll says how a fetch asks the forge about this user's open pull requests.
// Run and Look are how core/pr reaches git, gh and glab. Without gh or glab, or
// without a sign-in, a poll records nothing and reports nothing.
type PRPoll struct {
	Run  pr.Run
	Look func(string) (string, error)
	// Every is the least time between two asks, read at each; nil is PRInterval.
	Every func() time.Duration
}

// PRInterval is the least time between two asks of the forge where nobody says another.
const PRInterval = 15 * time.Minute

// prPollFile is the poll record in the repository's state directory.
const prPollFile = "pr-poll.json"

// PRAskedAt is when the forge was asked last from this repository, zero for never.
func PRAskedAt(stateDir string) time.Time { return readPRPoll(filepath.Join(stateDir, prPollFile)).At }

// prPoll is what the last ask left: when it was made, and the pull requests of
// this board that were open then, by number. Open is nil until a poll has read
// the forge; that first answer is the baseline and reports nothing.
type prPoll struct {
	At    time.Time         `json:"at"`
	Open  map[string]prOpen `json:"open"`
	Roles map[string]prRole `json:"roles"`
	// Closed holds the pull requests that left the open list as merged or closed,
	// so PRKnown still knows their tickets.
	Closed map[string]prOpen `json:"closed,omitempty"`
}

type prOpen struct {
	Tickets       []string `json:"tickets"`
	LastForeignAt string   `json:"last_foreign_at,omitempty"`
}

// prRole is the viewer's part in one open pull request at a poll: assignee, or
// a review requested from the viewer. Roles is nil until a poll has read the
// forge; that first answer is the baseline and reports nothing.
type prRole struct {
	Assignee  bool `json:"assignee"`
	Requested bool `json:"requested"`
	// AssigneeGained and RequestedGained count how often each role was newly
	// gained on this pull request. The count is part of the key of the entry a
	// gain records, so the same gain read twice is one key, and a gain made again
	// after a loss is a new one.
	AssigneeGained  int `json:"assignee_gained,omitempty"`
	RequestedGained int `json:"requested_gained,omitempty"`
}

// prEntries asks the forge at most every PRInterval and returns what changed:
// on this user's pull requests a comment by someone else, a merge or a close,
// and on any open pull request an assignment to this user or a review requested
// from them. owned holds the handle of each ticket of this user; a pull request
// is this user's when one of its tickets is. titles holds each ticket's title by id.
//
// The new poll record is not saved here: commit saves it, and the caller runs
// commit only once the entries are recorded. A fetch that records nothing then
// leaves the record as it was, so the next fetch reports the same change again.
func (y *Syncer) prEntries(ids []string, owned map[string]bool, titles map[string]string, batch string) (out []inbox.Entry, commit func()) {
	none := func() {}
	if y.PR == nil || y.PR.Run == nil || y.Store == nil {
		return nil, none
	}
	path := filepath.Join(y.RepoState(), prPollFile)
	st := readPRPoll(path)
	now, every := time.Now(), PRInterval
	if y.PR.Every != nil {
		every = y.PR.Every()
	}
	if d := now.Sub(st.At); d >= 0 && d < every {
		return nil, none
	}
	idOf := map[string]string{}
	for _, id := range ids {
		idOf[ticket.Handle(id)] = id
	}
	ticketOf := func(tickets []string) string {
		for _, h := range tickets {
			if owned[h] {
				return idOf[h]
			}
		}
		return ""
	}
	entry := func(kind inbox.Kind, key string, tickets []string, from, text string, at time.Time) inbox.Entry {
		id := ticketOf(tickets)
		return inbox.Entry{Key: key, Kind: kind, ID: id, Title: titles[id], From: y.name(from), At: at, Batch: batch, Text: text}
	}
	status, err := pr.Read(y.PR.Run, y.PR.Look, pr.Query{
		Dir:   y.Store.Root,
		Known: func(h string) bool { _, ok := idOf[h]; return ok },
	})
	if err != nil || status == nil {
		// No gh or glab, no sign-in, no forge, or a failed read: silent. The time
		// is kept, so a missing tool is not asked for again on every fetch.
		st.At = now
		return nil, func() { savePRPoll(path, st) }
	}
	baseline := st.Open == nil
	roleBaseline := st.Roles == nil
	next := map[string]prOpen{}
	roles := map[string]prRole{}
	listed := map[string]bool{}
	closed := map[string]prOpen{}
	for n, c := range st.Closed {
		closed[n] = c
	}
	for _, p := range status.PRs {
		n := strconv.Itoa(p.Number)
		role := prRole{
			Assignee:  slices.Contains(p.Assignees, status.Viewer),
			Requested: slices.Contains(p.ReviewRequested, status.Viewer),
		}
		prev := st.Roles[n]
		role.AssigneeGained, role.RequestedGained = prev.AssigneeGained, prev.RequestedGained
		if !roleBaseline {
			// Every open pull request counts here, not only those naming a ticket of this user.
			if role.Assignee && !prev.Assignee {
				role.AssigneeGained++
				out = append(out, entry(inbox.PRAssigned, "pr_assigned:"+n+":"+strconv.Itoa(role.AssigneeGained), p.Tickets, "", p.Title, now))
			}
			if role.Requested && !prev.Requested {
				role.RequestedGained++
				out = append(out, entry(inbox.PRReview, "pr_review_requested:"+n+":"+strconv.Itoa(role.RequestedGained), p.Tickets, "", p.Title, now))
			}
		}
		roles[n] = role
		if ticketOf(p.Tickets) == "" {
			continue
		}
		listed[n] = true
		cur := st.Open[n]
		cur.Tickets = p.Tickets
		if f := p.LastForeign; f != nil && after(f.At, cur.LastForeignAt) {
			cur.LastForeignAt = f.At
			if !baseline {
				out = append(out, entry(inbox.PRComment, "pr_comment:"+n+":"+f.At, p.Tickets, f.Author, f.Author+": "+f.Kind, parseAt(f.At, now)))
			}
		}
		next[n] = cur
	}
	// A pull request remembered as open that the list no longer shows was merged
	// or closed, or the forge cannot say yet: only a state it names is reported.
	for n, prev := range st.Open {
		if listed[n] {
			continue
		}
		num, err := strconv.Atoi(n)
		if err != nil {
			continue
		}
		state, err := pr.State(y.PR.Run, y.PR.Look, y.Store.Root, num)
		switch {
		case err != nil || state == "open":
			next[n] = prev
		case state == "merged":
			out = append(out, entry(inbox.PRMerged, "pr_merged:"+n, prev.Tickets, "", "", now))
			closed[n] = prev
		case state == "closed":
			out = append(out, entry(inbox.PRClosed, "pr_closed:"+n, prev.Tickets, "", "", now))
			closed[n] = prev
		}
	}
	return out, func() { savePRPoll(path, prPoll{At: now, Open: next, Roles: roles, Closed: closed}) }
}

// PRKnown answers for the tickets the poll record knows a pull request for: open,
// merged or closed. It reads the record once, when it is called; without a
// record it knows none.
func PRKnown(stateDir string) func(id string) bool {
	st := readPRPoll(filepath.Join(stateDir, prPollFile))
	handles := map[string]bool{}
	for _, open := range []map[string]prOpen{st.Open, st.Closed} {
		for _, p := range open {
			for _, h := range p.Tickets {
				handles[h] = true
			}
		}
	}
	return func(id string) bool { return handles[ticket.Handle(id)] }
}

// readPRPoll reads the poll record. A missing or unreadable one is an empty
// record: the next ask is made and its answer is the baseline.
func readPRPoll(path string) prPoll {
	b, err := ticket.ReadAtomic(path)
	if err != nil {
		return prPoll{}
	}
	var st prPoll
	if json.Unmarshal(b, &st) != nil {
		return prPoll{}
	}
	return st
}

// savePRPoll is the locked write of the poll record: it reads the record again
// under the lock and keeps it when a later poll has already written a newer one.
// A failure, the lock included, is silent, as saveSeen is: the next fetch then
// asks again, which is the worst case.
func savePRPoll(path string, st prPoll) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return
	}
	defer unlock()
	if cur := readPRPoll(path); cur.At.After(st.At) {
		return
	}
	b, err := json.Marshal(st)
	if err != nil {
		return
	}
	_ = ticket.WriteAtomic(path, append(b, '\n'))
}

// after reports whether RFC 3339 time a is later than b. An unreadable or empty
// b counts as earlier than anything; an unreadable a is never later.
func after(a, b string) bool {
	ta, err := time.Parse(time.RFC3339, a)
	if err != nil {
		return false
	}
	tb, err := time.Parse(time.RFC3339, b)
	return err != nil || ta.After(tb)
}

// parseAt reads a forge time, or falls back to now when it is unreadable.
func parseAt(s string, now time.Time) time.Time {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return now
}
