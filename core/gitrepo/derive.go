package gitrepo

import (
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// CommitsForTicket works out which commits carry a ticket, so a person never
// has to type a sha by hand for the tool to know it. The result is the union
// of two independent sources, because neither alone finds every commit that
// belongs to a ticket: a commit can touch the ticket file without naming the
// ticket in its message (a rename, a bulk edit), and a commit can name the
// ticket without touching its file (the source change the ticket describes).
// The returned shas are oldest-first, since the recorded list is read as the
// history of the ticket and every caller records it the same way.
func (r *Repo) CommitsForTicket(ticketPath, ticketID string) ([]string, error) {
	if !Available() {
		return nil, ErrNoGit
	}
	// An id this tool would not have written is not searched for. Both forms go
	// into an extended regular expression below, and nothing escapes them —
	// a hand-edited "id: .*" would match every commit in the repository and
	// stamp the lot onto the ticket, silently, since archive derives
	// best-effort and discards its error. Load does not reject a malformed id
	// (only 'jaira validate' reports one, as an error), so the file format
	// being hand-editable makes this reachable rather than theoretical.
	//
	// Deriving nothing is the right answer here, not deriving something: an id
	// that is not a ULID is damage, and this list is what somebody reads months
	// later to recover why a change was made.
	if !ticket.ValidID(ticketID) {
		return nil, nil
	}

	found := map[string]bool{}

	// First source: every commit that touched the ticket file, followed
	// through renames so a `git mv`d ticket does not lose its history. An
	// empty path skips it: a second repository holding the ticket's code has
	// no ticket file, and only the commit messages there name the ticket.
	if ticketPath != "" {
		shas, _ := r.ticketLog(ticketID, append(append([]string{"--follow"}, r.Revs...), "--", ticketPath)...)
		for _, sha := range shas {
			found[sha] = true
		}
	}

	// Second source: commits that name the ticket in their message without
	// necessarily touching its file. Both forms of the id are searched as
	// alternatives in one pattern, because the handle — not the 26-character
	// ULID — is the only form of the id this tool ever shows a person: every
	// gate refusal, every card, every line the CLI prints uses it. A human or
	// an agent writing a commit message writes the handle, not the ULID, so
	// searching the ULID alone would leave this half of the union finding
	// almost nothing and quietly reduce two sources to one.
	//
	// Six random characters are a real false-positive risk, so the handle
	// (and the ULID, for symmetry) is matched as a reference bounded by a
	// non-alphanumeric character or the edge of the line, never as a bare
	// substring — the list this produces is what somebody reads months later
	// to recover why a change was made, and a stranger's commit sitting in it
	// is worse than a missing one. Matching is case-insensitive because a
	// ULID is uppercase Crockford base32 and nobody types it that way, the
	// same reason ticket.NormalizeIDPrefix exists.
	args := []string{"--extended-regexp", "--regexp-ignore-case", "--grep=" + namesTicket(ticketID)}
	shas, _ := r.ticketLog(ticketID, append(args, r.Revs...)...)
	for _, sha := range shas {
		found[sha] = true
	}

	if len(found) == 0 {
		return nil, nil
	}
	shas = make([]string, 0, len(found))
	for sha := range found {
		shas = append(shas, sha)
	}
	if len(shas) == 1 {
		return shas, nil
	}

	// rev-list --no-walk=sorted returns the given shas ordered by commit date,
	// newest first; reversed here rather than asked for in the other
	// direction, so the flag stays the boring, well-known one and the
	// ordering choice stays visible in one place rather than hidden in a git
	// flag.
	out, err := r.run(append([]string{"rev-list", "--no-walk=sorted"}, shas...)...)
	if err != nil {
		// The union was already found by two log queries that succeeded; a
		// failure here is not a reason to report nothing, only to report it
		// unsorted.
		return shas, nil
	}
	sorted := make([]string, 0, len(shas))
	for _, line := range strings.Split(out, "\n") {
		if sha := strings.TrimSpace(line); sha != "" {
			sorted = append(sorted, sha)
		}
	}
	if len(sorted) != len(shas) {
		// Should not happen, but a length mismatch means the sort is not
		// trustworthy; fall back to a stable order rather than a partial one.
		sort.Strings(shas)
		return shas, nil
	}
	// sorted is newest-first; reverse in place for oldest-first.
	for i, j := 0, len(sorted)-1; i < j; i, j = i+1, j-1 {
		sorted[i], sorted[j] = sorted[j], sorted[i]
	}
	return sorted, nil
}

// snapshotMessage is a whole message as core/snapshot writes it. It lists full
// ticket ids, on a branch whose name every machine sets for itself.
var snapshotMessage = regexp.MustCompile(`^board: \d+ ticket\(s\)(, \+\d+)?(, -\d+)?\n*((added |removed) +\S+\n*)*$`)

// ticketLog is the shas 'git log args' lists. With Revs set two kinds of commit
// are left out: the board's snapshots, and a subject scoped to other tickets
// only — remote branches carry everybody's unmerged work, and
// "fix(OTHER1): follow-up of <id>" is not this ticket's.
func (r *Repo) ticketLog(ticketID string, args ...string) ([]string, error) {
	out, err := r.run(append([]string{"log", "--format=%H%x00%s%x00%B%x00"}, args...)...)
	if err != nil {
		return nil, err
	}
	var shas []string
	for fields := strings.Split(out, "\x00"); len(fields) >= 3; fields = fields[3:] {
		sha, subject, message := strings.TrimSpace(fields[0]), fields[1], fields[2]
		if len(r.Revs) > 0 && (snapshotMessage.MatchString(message) || scopedElsewhere(subject, ticket.Handle(ticketID))) {
			continue
		}
		shas = append(shas, sha)
	}
	return shas, nil
}

// scopedElsewhere says the subject's scope names tickets and handle is none of
// them.
func scopedElsewhere(subject, handle string) bool {
	m := subjectScope.FindStringSubmatch(subject)
	return m != nil && len(HandlesInSubjects(subject)) > 0 && !strings.Contains(strings.ToUpper(m[1]), handle)
}

// PatchIDs maps each sha to the id of its patch, so a rebased or cherry-picked
// copy has the key of its original. A commit without a patch (empty, a merge),
// and every commit when git cannot say, keeps its sha as key.
//
// --verbatim keeps whitespace, which in some languages is other code. A git
// before 2.39 does not know it, and then every commit keeps its sha: that asks
// for more hunts, never for fewer.
func (r *Repo) PatchIDs(shas []string) map[string]string {
	keys := map[string]string{}
	for _, sha := range shas {
		keys[sha] = sha
	}
	if len(shas) == 0 { // git show without a commit shows HEAD
		return keys
	}
	// --full-index: two binary changes differ in nothing else.
	patches, err := r.run(append([]string{"show", "--pretty=medium", "--no-color", "--no-ext-diff", "--no-textconv", "--no-show-signature", "--full-index", "--diff-merges=off"}, shas...)...)
	if err != nil {
		return keys
	}
	cmd := exec.Command("git", "-C", r.Dir, "patch-id", "--verbatim")
	cmd.Stdin = strings.NewReader(patches)
	out, err := cmd.Output()
	if err != nil {
		return keys
	}
	for _, line := range strings.Split(string(out), "\n") {
		if f := strings.Fields(line); len(f) == 2 {
			keys[f[1]] = f[0]
		}
	}
	return keys
}

// NoMerges is shas without the merge commits, which HuntCoverage leaves out of
// a ticket's work too. Git failing keeps them all.
func (r *Repo) NoMerges(shas []string) []string {
	if len(shas) == 0 { // rev-list without a commit fails
		return nil
	}
	out, err := r.run(append([]string{"rev-list", "--no-walk", "--no-merges"}, shas...)...)
	if err != nil {
		return shas
	}
	return strings.Fields(out)
}

// namesTicket is the --extended-regexp pattern for a commit message that
// names the ticket: its ULID or its handle, bounded as a reference. The id
// must be a ValidID — nothing in it is escaped.
func namesTicket(ticketID string) string {
	return fmt.Sprintf(`(^|[^0-9A-Za-z])(%s|%s)([^0-9A-Za-z]|$)`, ticketID, ticket.Handle(ticketID))
}

// BranchesNamingTicket names the local branches that hold a commit naming the
// ticket which HEAD does not reach, sorted. It is what a refusal for "git has
// none for <id>" points at: the work was committed, only on another branch —
// a follow-up worked on the branch of the ticket it followed, a worktree the
// move was not run from. Commits HEAD reaches are already in
// CommitsForTicket's answer and name no branch here. Nothing found, or no
// git, is an empty answer: the refusal then stands as it always read.
func (r *Repo) BranchesNamingTicket(ticketID string) ([]string, error) {
	if !Available() {
		return nil, ErrNoGit
	}
	if !ticket.ValidID(ticketID) {
		return nil, nil
	}
	out, err := r.run("log", "--branches", "--not", "HEAD", "--format=%H", "--extended-regexp", "--regexp-ignore-case", "--grep="+namesTicket(ticketID))
	if err != nil {
		return nil, err
	}
	// Newest first; the first 64 are plenty to name the branches and keep the
	// one git branch call below its argument limit on any platform.
	args := []string{"branch", "--format=%(refname:short)"}
	for _, line := range strings.Split(out, "\n") {
		if sha := strings.TrimSpace(line); sha != "" && len(args) < 2+2*64 {
			args = append(args, "--contains", sha)
		}
	}
	if len(args) == 2 {
		return nil, nil
	}
	// Several --contains list every branch holding any of them, in one call.
	listed, err := r.run(args...)
	if err != nil {
		return nil, err
	}
	var branches []string
	for _, line := range strings.Split(listed, "\n") {
		if b := strings.TrimSpace(line); b != "" && !strings.HasPrefix(b, "(") {
			branches = append(branches, b)
		}
	}
	sort.Strings(branches)
	return branches, nil
}
