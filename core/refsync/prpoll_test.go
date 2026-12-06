package refsync_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	id = sent(t, ada, "my pull request")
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
	if e.Key != "pr_assigned:8" || e.ID != "" || e.Text != "Add login rate limit" || e.From != "" {
		t.Errorf("assigned entry %+v, want pr_assigned:8 with the pull request title and no ticket", e)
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
