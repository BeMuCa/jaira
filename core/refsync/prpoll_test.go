package refsync_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// forge answers the gh calls core/pr makes for a GitHub repository: open lists
// the open pull requests, state answers a state question, and calls counts the
// list asks.
type forge struct {
	open  []string
	state string
	calls int
}

func (f *forge) run(_ string, name string, args ...string) ([]byte, error) {
	line := name + " " + strings.Join(args, " ")
	switch {
	case strings.HasPrefix(line, "git remote get-url origin"):
		return []byte("git@github.com:me/jaira.git\n"), nil
	case strings.HasPrefix(line, "git config jaira.forge"):
		return nil, errors.New("not set")
	case strings.HasPrefix(line, "gh repo view"):
		return []byte(`{"nameWithOwner":"me/jaira","parent":{"name":"jaira","owner":{"login":"up"}}}`), nil
	case strings.Contains(line, "-F number="):
		return []byte(f.state), nil
	case strings.HasPrefix(line, "gh api graphql"):
		f.calls++
		return []byte(`{"data":{"viewer":{"login":"me"},"repository":{"pullRequests":{"nodes":[` + strings.Join(f.open, ",") + `]}}}}`), nil
	}
	return nil, fmt.Errorf("unexpected call: %s", line)
}

// prNode is one open pull request whose subject names handle, with the comments
// it has.
func prNode(n int, handle string, comments ...string) string {
	return fmt.Sprintf(`{"number":%d,"title":"t","url":"u","state":"OPEN","isDraft":false,"headRefName":"feat/%d",`+
		`"subjects":{"nodes":[{"commit":{"messageHeadline":"fix(%s): x"}}]},`+
		`"head":{"nodes":[{"commit":{"statusCheckRollup":null}}]},`+
		`"comments":{"nodes":[%s]}}`, n, n, handle, strings.Join(comments, ","))
}

func comment(at, who string) string {
	return fmt.Sprintf(`{"createdAt":%q,"author":{"login":%q}}`, at, who)
}

const (
	firstComment  = "2026-12-01T10:00:00Z"
	secondComment = "2026-12-01T11:00:00Z"
)

// poll makes grace's fetch consult the forge, with f answering the calls.
func poll(t *testing.T, s side, f *forge) {
	t.Helper()
	s.syncer.PR = &refsync.PRPoll{Run: f.run, Look: func(string) (string, error) { return "/usr/bin/gh", nil }}
	if _, err := s.syncer.Incoming(); err != nil {
		t.Fatalf("incoming: %v", err)
	}
}

// backdate moves the poll record back past the throttle, so the next fetch
// asks the forge again.
func backdate(t *testing.T, s side) {
	t.Helper()
	path := filepath.Join(s.store.RepoStateDir(), "pr-poll.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rec map[string]any
	if err := json.Unmarshal(b, &rec); err != nil {
		t.Fatal(err)
	}
	rec["at"] = time.Now().Add(-16 * time.Minute).UTC().Format(time.RFC3339Nano)
	out, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

// prSetup has ada hand a ticket to grace and grace fetch it, so the ticket is
// grace's and the first poll is the baseline. It returns the ticket's id and handle.
func prSetup(t *testing.T) (ada, grace side, id, handle string) {
	t.Helper()
	ada, grace, _ = twoSides(t)
	grace.syncer.IsMine = me("grace")
	id = createSent(t, ada, "my pull request")
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	return ada, grace, id, ticket.Handle(id)
}

// A new comment by someone else on a pull request of mine is reported; the
// first poll before it was the baseline.
func TestAForeignCommentOnMyPullRequestRecordsAnEntry(t *testing.T) {
	_, grace, id, h := prSetup(t)
	f := &forge{open: []string{prNode(7, h, comment(firstComment, "bob"))}}
	poll(t, grace, f)
	if got := entriesOf(t, grace); len(got) != 0 {
		t.Fatalf("baseline poll recorded %+v, want nothing", got)
	}
	backdate(t, grace)
	f.open = []string{prNode(7, h, comment(secondComment, "carol"))}
	poll(t, grace, f)
	e := onlyOf(t, entriesOf(t, grace), inbox.PRComment)
	if e.Key != "pr_comment:7:"+secondComment || e.ID != id || e.From != "carol" || e.Text != "carol: comment" {
		t.Errorf("comment entry %+v, want carol's comment on %s", e, id)
	}
}

// A pull request of mine that the forge no longer lists as open, and that its
// state names merged, is reported as merged.
func TestAMergedPullRequestRecordsAnEntry(t *testing.T) {
	_, grace, id, h := prSetup(t)
	f := &forge{open: []string{prNode(7, h)}}
	poll(t, grace, f)
	backdate(t, grace)
	f.open = nil
	f.state = `{"data":{"repository":{"pullRequest":{"state":"MERGED"}}}}`
	poll(t, grace, f)
	e := onlyOf(t, entriesOf(t, grace), inbox.PRMerged)
	if e.Key != "pr_merged:7" || e.ID != id || e.Title != "my pull request" {
		t.Errorf("merged entry %+v, want pr_merged:7 on %s titled as the ticket", e, id)
	}
}

// A pull request of mine that its state names closed is reported as closed.
func TestAClosedPullRequestRecordsAnEntry(t *testing.T) {
	_, grace, id, h := prSetup(t)
	f := &forge{open: []string{prNode(7, h)}}
	poll(t, grace, f)
	backdate(t, grace)
	f.open = nil
	f.state = `{"data":{"repository":{"pullRequest":{"state":"CLOSED"}}}}`
	poll(t, grace, f)
	e := onlyOf(t, entriesOf(t, grace), inbox.PRClosed)
	if e.Key != "pr_closed:7" || e.ID != id {
		t.Errorf("closed entry %+v, want pr_closed:7 on %s", e, id)
	}
}

// A second fetch within the throttle does not ask the forge again; one after it does.
func TestThePollWaitsFifteenMinutes(t *testing.T) {
	_, grace, _, h := prSetup(t)
	f := &forge{open: []string{prNode(7, h)}}
	poll(t, grace, f)
	poll(t, grace, f)
	if f.calls != 1 {
		t.Fatalf("forge asked %d times within 15 minutes, want 1", f.calls)
	}
	backdate(t, grace)
	poll(t, grace, f)
	if f.calls != 2 {
		t.Errorf("forge asked %d times after 15 minutes, want 2", f.calls)
	}
}

// Without gh there is no entry and no error, and the attempt is not repeated
// on the next fetch.
func TestWithoutGhThePollRecordsNothing(t *testing.T) {
	_, grace, _, _ := prSetup(t)
	f := &forge{}
	looks := 0
	grace.syncer.PR = &refsync.PRPoll{Run: f.run, Look: func(string) (string, error) {
		looks++
		return "", errors.New("not found")
	}}
	for i := 0; i < 2; i++ {
		if _, err := grace.syncer.Incoming(); err != nil {
			t.Fatalf("incoming without gh: %v", err)
		}
	}
	if got := entriesOf(t, grace); len(got) != 0 {
		t.Errorf("without gh recorded %+v, want nothing", got)
	}
	if looks != 1 || f.calls != 0 {
		t.Errorf("gh looked up %d times and asked %d times, want one look and no ask", looks, f.calls)
	}
}

// roleNode is an open pull request that names no ticket of this user, with the
// given assignees and requested reviewers; the viewer is "me".
func roleNode(n int, title string, assignees, requested []string) string {
	var as, rs []string
	for _, a := range assignees {
		as = append(as, fmt.Sprintf(`{"login":%q}`, a))
	}
	for _, r := range requested {
		rs = append(rs, fmt.Sprintf(`{"requestedReviewer":{"login":%q}}`, r))
	}
	return fmt.Sprintf(`{"number":%d,"title":%q,"url":"u","state":"OPEN","isDraft":false,"headRefName":"feat/%d",`+
		`"subjects":{"nodes":[{"commit":{"messageHeadline":"chore: x"}}]},`+
		`"head":{"nodes":[{"commit":{"statusCheckRollup":null}}]},`+
		`"assignees":{"nodes":[%s]},"reviewRequests":{"nodes":[%s]}}`,
		n, title, n, strings.Join(as, ","), strings.Join(rs, ","))
}

// Becoming an assignee of an open pull request is reported, though the pull
// request names no ticket of this user; the first poll before it was the baseline.
func TestAPullRequestAssignedToMeRecordsAnEntry(t *testing.T) {
	_, grace, _, _ := prSetup(t)
	f := &forge{open: []string{roleNode(8, "Add login rate limit", []string{"ada"}, nil)}}
	poll(t, grace, f)
	if got := entriesOf(t, grace); len(got) != 0 {
		t.Fatalf("baseline poll recorded %+v, want nothing", got)
	}
	backdate(t, grace)
	f.open = []string{roleNode(8, "Add login rate limit", []string{"ada", "me"}, nil)}
	poll(t, grace, f)
	e := onlyOf(t, entriesOf(t, grace), inbox.PRAssigned)
	if e.Key != "pr_assigned:8:1" || e.ID != "" || e.Text != "Add login rate limit" || e.From != "" {
		t.Errorf("assigned entry %+v, want pr_assigned:8:1 with the pull request title and no ticket", e)
	}
}

// Two fetches that read the same old poll record both see the review request
// as new, and name it by the same key, so the inbox keeps one entry.
func TestTwoPollsFromTheSameOldRecordGiveOneKey(t *testing.T) {
	_, grace, _, _ := prSetup(t)
	f := &forge{open: []string{roleNode(9, "Fix retry backoff", nil, nil)}}
	poll(t, grace, f)
	backdate(t, grace)
	old := readPollRecord(t, grace)
	f.open = []string{roleNode(9, "Fix retry backoff", nil, []string{"me"})}
	poll(t, grace, f)
	writePollRecord(t, grace, old)
	poll(t, grace, f)
	got := entriesOfKind(entriesOf(t, grace), inbox.PRReview)
	if len(got) != 1 || got[0].Key != "pr_review_requested:9:1" {
		t.Errorf("review entries %+v, want one with key pr_review_requested:9:1", got)
	}
}

// An assignment taken away and given again is a new assignment: it is reported
// again, under its own key, and the first one stays in the inbox.
func TestAReassignmentIsReportedAgain(t *testing.T) {
	_, grace, _, _ := prSetup(t)
	assigned := func(who ...string) string {
		return roleNode(8, "Add login rate limit", who, nil)
	}
	f := &forge{open: []string{assigned("ada")}}
	poll(t, grace, f)
	for _, step := range []string{assigned("ada", "me"), assigned("ada"), assigned("ada", "me")} {
		backdate(t, grace)
		f.open = []string{step}
		poll(t, grace, f)
	}
	var keys []string
	for _, e := range entriesOfKind(entriesOf(t, grace), inbox.PRAssigned) {
		keys = append(keys, e.Key)
	}
	slices.Sort(keys)
	if want := []string{"pr_assigned:8:1", "pr_assigned:8:2"}; !slices.Equal(keys, want) {
		t.Errorf("assignment keys %v, want %v", keys, want)
	}
}

// A fetch whose entries cannot be recorded leaves the poll record as it was, so
// the next fetch asks again and reports the same change. The inbox lock is held
// by a directory, so the record fails after the lock timeout.
func TestAFailedRecordLeavesThePollRecordUnchanged(t *testing.T) {
	_, grace, _, _ := prSetup(t)
	stateDir := grace.store.RepoStateDir()
	f := &forge{open: []string{roleNode(8, "Add login rate limit", []string{"ada"}, nil)}}
	poll(t, grace, f)
	backdate(t, grace)
	before := readPollRecord(t, grace)
	f.open = []string{roleNode(8, "Add login rate limit", []string{"ada", "me"}, nil)}
	if err := os.Mkdir(filepath.Join(stateDir, "inbox.lock"), 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(filepath.Join(stateDir, "inbox.lock"))
	grace.syncer.PR = &refsync.PRPoll{Run: f.run, Look: func(string) (string, error) { return "/usr/bin/gh", nil }}
	if _, err := grace.syncer.Incoming(); err == nil {
		t.Fatal("incoming with a locked inbox succeeded, so the record failure was not exercised")
	}
	if after := readPollRecord(t, grace); !bytes.Equal(after, before) {
		t.Errorf("poll record changed by a fetch that recorded nothing:\n%s\nwant\n%s", after, before)
	}
}

// A ticket whose pull request the poll has seen stays known after the pull
// request is merged or closed, so the ticket does not wait for one.
func TestAPullRequestStaysKnownAfterItIsMergedOrClosed(t *testing.T) {
	_, grace, id, handle := prSetup(t)
	stateDir := grace.store.RepoStateDir()
	if refsync.PRKnown(stateDir)(id) {
		t.Fatal("a ticket is known to have a pull request before any poll")
	}
	f := &forge{open: []string{prNode(5, handle)}}
	poll(t, grace, f)
	if !refsync.PRKnown(stateDir)(id) {
		t.Fatal("an open pull request is not known")
	}
	backdate(t, grace)
	f.open = nil
	f.state = `{"data":{"repository":{"pullRequest":{"state":"MERGED"}}}}`
	poll(t, grace, f)
	onlyOf(t, entriesOf(t, grace), inbox.PRMerged)
	if !refsync.PRKnown(stateDir)(id) {
		t.Errorf("a merged pull request is no longer known")
	}
	backdate(t, grace)
	f.open = []string{prNode(6, handle)}
	poll(t, grace, f)
	backdate(t, grace)
	f.open = nil
	f.state = `{"data":{"repository":{"pullRequest":{"state":"CLOSED"}}}}`
	poll(t, grace, f)
	onlyOf(t, entriesOf(t, grace), inbox.PRClosed)
	if !refsync.PRKnown(stateDir)(id) {
		t.Errorf("a closed pull request is no longer known")
	}
}

// readPollRecord is the poll record as it is on disk.
func readPollRecord(t *testing.T, s side) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.store.RepoStateDir(), "pr-poll.json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// writePollRecord puts a poll record back, as a fetch that read it earlier would see it.
func writePollRecord(t *testing.T, s side, b []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(s.store.RepoStateDir(), "pr-poll.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// A review requested from me is reported; once it is cleared and requested
// again, the new request is reported as well.
func TestAReviewRequestedFromMeRecordsAnEntry(t *testing.T) {
	_, grace, _, _ := prSetup(t)
	f := &forge{open: []string{roleNode(9, "Fix retry backoff", nil, nil)}}
	poll(t, grace, f)
	backdate(t, grace)
	f.open = []string{roleNode(9, "Fix retry backoff", nil, []string{"me"})}
	poll(t, grace, f)
	e := onlyOf(t, entriesOf(t, grace), inbox.PRReview)
	if !strings.HasPrefix(e.Key, "pr_review_requested:9:") || e.Text != "Fix retry backoff" {
		t.Fatalf("review entry %+v, want pr_review_requested:9 with the pull request title", e)
	}
	backdate(t, grace)
	f.open = []string{roleNode(9, "Fix retry backoff", nil, nil)}
	poll(t, grace, f)
	backdate(t, grace)
	f.open = []string{roleNode(9, "Fix retry backoff", nil, []string{"me"})}
	poll(t, grace, f)
	if n := len(entriesOfKind(entriesOf(t, grace), inbox.PRReview)); n != 2 {
		t.Errorf("review entries = %d after requesting, clearing and requesting again, want 2", n)
	}
}

// The first poll records what the viewer already holds as the baseline and
// fires neither kind.
func TestTheFirstPollFiresNoRoleEntries(t *testing.T) {
	_, grace, _, _ := prSetup(t)
	f := &forge{open: []string{roleNode(8, "Add login rate limit", []string{"me"}, []string{"me"})}}
	poll(t, grace, f)
	if got := entriesOf(t, grace); len(got) != 0 {
		t.Errorf("first poll recorded %+v, want nothing", got)
	}
}

// Still being assigned at the next poll fires nothing again.
func TestBeingStillAssignedFiresNothingAgain(t *testing.T) {
	_, grace, _, _ := prSetup(t)
	f := &forge{open: []string{roleNode(8, "Add login rate limit", []string{"ada"}, nil)}}
	poll(t, grace, f)
	backdate(t, grace)
	f.open = []string{roleNode(8, "Add login rate limit", []string{"ada", "me"}, nil)}
	poll(t, grace, f)
	backdate(t, grace)
	poll(t, grace, f)
	onlyOf(t, entriesOf(t, grace), inbox.PRAssigned)
}

// entriesOfKind keeps the entries of one kind.
func entriesOfKind(got []inbox.Entry, kind inbox.Kind) []inbox.Entry {
	var out []inbox.Entry
	for _, e := range got {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}
