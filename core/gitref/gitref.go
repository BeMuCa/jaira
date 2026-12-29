// Package gitref carries a ticket on a git ref of its own, outside
// refs/heads.
//
// The problem it solves: a ticket file lives in the branch of whoever wrote it.
// If that branch is unpushed, stale or force-pushed, the person the ticket was
// assigned to sees nothing — not the title, not even the id. Scanning every
// branch for ticket files is expensive and still wrong.
//
// A ref under refs/jaira/tickets/<id> belongs to no branch. The default
// refspec does not fetch it, so a clone by someone who does not use jaira is
// unaffected, and the push onto it is a compare-and-swap that uses the ref lock
// the hosting provider already implements. No server, no daemon: the remote
// that is already there is the channel.
//
// The ref's tree carries the ticket file itself rather than only its id, so a
// colleague reads the whole ticket without a branch and without a checkout:
//
//	git show refs/jaira/tickets/<id>:<id>.md
//
// The ticket file also stays in the code commit, and the two answer different
// questions: the file in the commit says what this change was and why, the ref
// says where the ticket stands right now and with whom. Same bytes, one of them
// on a channel that is visible without the branch.
package gitref

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Prefix is the ref namespace. It is outside refs/heads deliberately: the
// default refspec does not fetch it, so these refs are invisible to anyone who
// does not ask for them, and they never show up as branches or in a hosting
// provider's web UI.
const Prefix = Root + "tickets/"

// Root is the namespace every kind of ref lives under. There are several kinds
// because different things travel this way: a ticket, keyed by its id, and
// a milestone or an epic, keyed by its name. They are kept apart by a path segment rather
// than sharing one flat space — a milestone called "0YGWXQ" and a ticket whose
// handle is 0YGWXQ would otherwise be one ref, and whichever was written last
// would silently be the other one's content.
const Root = "refs/jaira/"

// MilestonePrefix is where a milestone file travels. Same reasoning as a
// ticket's ref, for the same reason: the group a round of work is planned in
// has to reach everybody without waiting for a branch to be merged, or the one
// file everybody is supposed to read is the one file nobody has.
const MilestonePrefix = Root + "milestones/"

// MilestoneRefName is the ref a milestone travels on.
func MilestoneRefName(name string) string { return MilestonePrefix + name }

// EpicPrefix is where an epic travels — and, unlike a milestone, the only
// place it lives: an epic has no working file on disk. The member list is
// written by whoever sorts a ticket into it, often while an agent works that
// ticket, so it must never share a file with anything a branch carries.
const EpicPrefix = Root + "epics/"

// EpicRefName is the ref an epic travels on.
func EpicRefName(name string) string { return EpicPrefix + name }

// RoadPrefix is where a road travels. Like an epic it lives only on its ref:
// a road is a group of milestones with a title, and nothing in a branch needs
// to carry it. Its member list is written by whoever places a milestone in it.
const RoadPrefix = Root + "roads/"

// RoadRefName is the ref a road travels on.
func RoadRefName(name string) string { return RoadPrefix + name }

// PeopleRef is where the board's people travel: one file, PeopleFile, naming
// each person once with every other name that means them. One ref for all of
// them rather than one per person, because a rename turns one person into
// another and must land as one write, never as two that can half-arrive.
const PeopleRef = Root + "people"

// PeopleFile is the one file PeopleRef carries.
const PeopleFile = "people"

// DefaultRemote is where refs go when nothing is configured.
const DefaultRemote = "origin"

var (
	// ErrRaceLost means someone else wrote the ref after we read it. The
	// caller has stale bytes and must re-read; it is not a transport failure
	// and retrying the same push would only lose again.
	ErrRaceLost = errors.New("gitref: the ticket moved since it was read")

	// ErrRefused means the server said no to a push for a reason of its own, a
	// hook or a protected ref, and nobody else had written.
	ErrRefused = errors.New("the remote refused it")

	// ErrOffline means the remote could not be reached at all. The write is
	// not lost and not refused — it is unsent, which is what the outbox is
	// for.
	ErrOffline = errors.New("gitref: the remote is unreachable")

	// ErrDenied means the remote answered a push with no: this person may read
	// it and not write. Only a push says so. Where a fetch is denied nothing
	// works, and that stays ErrOffline.
	ErrDenied = errors.New("gitref: the remote does not let you write")

	// ErrNoRef means the ticket has no ref yet.
	ErrNoRef = errors.New("gitref: no ref for this ticket")

	// ErrNoRepo means this board is not in a git repository, or the remote it
	// was told to use does not exist. It is not a failure to report at every
	// write: a board without a repository is a supported way to use jaira, it
	// simply does not carry tickets on refs.
	ErrNoRepo = errors.New("gitref: no repository or no such remote")

	// ErrNoGitRepo is the first of those two cases on its own: there is no git
	// repository here at all, so no remote is missing and none can be
	// configured.
	//
	// It wraps ErrNoRepo rather than replacing it so that every existing
	// errors.Is(err, ErrNoRepo) keeps answering yes. The distinction exists for
	// the one caller that has to say something: advice about a missing remote
	// and about 'git config jaira.remote' is wrong where there is no
	// repository, and pointing at a command that pushes a ref is worse than
	// saying nothing.
	ErrNoGitRepo = fmt.Errorf("%w: this board is not in a git repository", ErrNoRepo)

	// ErrNoGit means the git binary is unavailable.
	ErrNoGit = errors.New("gitref: git is not available on PATH")
)

// Repo is a working tree together with the remote its ticket refs live on.
type Repo struct {
	Dir    string
	Remote string

	// Author names the identity written onto the ref commit. It is separate
	// from git config on purpose: these commits are made in the background of
	// somebody else's command, and a machine with no user.name configured (CI,
	// a fresh container) must still be able to write a ticket rather than fail
	// with git's "please tell me who you are".
	AuthorName  string
	AuthorEmail string

	// Fetched, when set, runs after every fetch that worked and before the
	// caller goes on. A snapshot fetches a ref and may delete it in the same
	// run, so whoever has to see what arrived cannot wait for the command.
	Fetched func()

	// Env is added to the environment of every git this Repo runs.
	Env []string
}

// Usable reports whether this working tree can carry tickets on refs at all:
// git present, inside a repository, and the remote actually configured.
//
// Asked once by the caller rather than inferred from a failed write, because
// the two are different answers to different questions — "this board does not
// use refs" is a permanent property of the checkout, while a refused push is
// about one ticket at one moment.
func (r *Repo) Usable() error {
	out, _, err := r.run("", "rev-parse", "--is-inside-work-tree")
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return err
		}
		return ErrNoGitRepo
	}
	if strings.TrimSpace(out) != "true" {
		return ErrNoGitRepo
	}
	if _, _, err := r.run("", "remote", "get-url", r.remote()); err != nil {
		if errors.Is(err, ErrNoGit) {
			return err
		}
		return fmt.Errorf("%w: %s", ErrNoRepo, r.NoRemoteHint())
	}
	return nil
}

// URL is where the board's remote points.
func (r *Repo) URL() (string, error) {
	out, _, err := r.run("", "remote", "get-url", r.remote())
	return strings.TrimSpace(out), err
}

// NoRemoteHint explains a missing remote the way somebody can act on it.
//
// It is exported for the same reason RemoteName is: a command that has to tell
// a person why this board carries no refs must be able to ask for the sentence
// instead of reconstructing it — or, worse, cutting it back out of the error
// text and so depending on how Usable happened to concatenate it.
//
// "no remote \"upstream\"" was true and useless: it named the thing that is
// absent and nothing else, so the reader still had to find out what this
// checkout does have and where the name even came from — and the name usually
// came from a machine-wide setting made for a different repository. So the
// message carries all three: the name that was asked for, the remotes that are
// really here, and the one command that settles it for this clone.
func (r *Repo) NoRemoteHint() string {
	have := "this repository has no remotes"
	if names := Remotes(r.Dir); len(names) > 0 {
		have = "this repository has " + strings.Join(names, ", ")
	}
	return fmt.Sprintf("no remote %q — %s\n  set the one this board uses: git -C %s config jaira.remote <name>",
		r.remote(), have, r.Dir)
}

// RefName is the ref a ticket travels on.
func RefName(id string) string { return Prefix + id }

// RemoteName is the remote this repo actually talks to, with the default
// filled in. Exported because a command that has to explain which remote was
// looked for must not have to re-derive it and risk naming a different one than
// the code that failed.
func (r *Repo) RemoteName() string { return r.remote() }

func (r *Repo) remote() string {
	if strings.TrimSpace(r.Remote) == "" {
		return DefaultRemote
	}
	return r.Remote
}

func (r *Repo) author() (string, string) {
	name, email := r.AuthorName, r.AuthorEmail
	if strings.TrimSpace(name) == "" {
		name = "jaira"
	}
	if strings.TrimSpace(email) == "" {
		email = "jaira@localhost"
	}
	return name, email
}

// run executes git and keeps stdout and stderr apart, because the classification
// of a failed push lives in stderr and must not be mixed into the value a
// successful call returns.
func (r *Repo) run(stdin string, args ...string) (string, string, error) {
	return r.runCtx(context.Background(), stdin, args...)
}

// killWait is how long a git past its deadline has to clean up its lock files.
const killWait = 2 * time.Second

// runCtx is run, and git with everything it started is gone once ctx ends.
func (r *Repo) runCtx(ctx context.Context, stdin string, args ...string) (string, string, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return "", "", ErrNoGit
	}
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", r.Dir}, args...)...)
	// Only with a deadline: a group of its own also takes git out of the reach
	// of Ctrl-C and of a password prompt at the terminal.
	stop := func() {}
	if ctx.Done() != nil {
		stop = ownTree(cmd)
		cmd.WaitDelay = killWait
	}
	name, email := r.author()
	cmd.Env = append(cmd.Environ(),
		"GIT_AUTHOR_NAME="+name, "GIT_AUTHOR_EMAIL="+email,
		"GIT_COMMITTER_NAME="+name, "GIT_COMMITTER_EMAIL="+email,
		// A push that waits for a credential prompt would hang a command the
		// user ran for another reason entirely. Failing is the correct answer:
		// an unsent write goes to the outbox.
		"GIT_TERMINAL_PROMPT=0",
		// classify and Fetch read git's messages, which are translated otherwise.
		"LC_ALL=C",
	)
	cmd.Env = append(cmd.Env, r.Env...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ctx.Err() != nil {
		stop()
		err = fmt.Errorf("git %s: %w", args[0], ctx.Err())
		errb.Reset()
	}
	return out.String(), errb.String(), err
}

// value runs git for its stdout and reports a failure as an error naming the
// command, matching gitrepo's shape for everything that is not a push.
func (r *Repo) value(args ...string) (string, error) {
	out, errb, err := r.run("", args...)
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return "", err
		}
		msg := strings.TrimSpace(errb)
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return strings.TrimSpace(out), nil
}

// SHA returns the commit the ticket's local ref points at, or ErrNoRef. This
// SHA is the lease: every write is a compare-and-swap against the value the
// writer last read.
func (r *Repo) SHA(id string) (string, error) { return r.refSHA(RefName(id)) }

// MilestoneSHA is the lease for a milestone's ref, exactly as SHA is for a
// ticket's.
func (r *Repo) MilestoneSHA(name string) (string, error) { return r.refSHA(MilestoneRefName(name)) }

// EpicSHA is the lease for an epic's ref.
func (r *Repo) EpicSHA(name string) (string, error) { return r.refSHA(EpicRefName(name)) }

// RoadSHA is the lease for a road's ref.
func (r *Repo) RoadSHA(name string) (string, error) { return r.refSHA(RoadRefName(name)) }

// refSHA is what both of those are: one ref, one compare-and-swap value. The
// kind of thing on the ref changes nothing about how it is read, which is why
// the second namespace costs a path segment rather than a second mechanism.
func (r *Repo) refSHA(ref string) (string, error) {
	out, _, err := r.run("", "rev-parse", "--verify", "--quiet", ref)
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return "", err
		}
		return "", ErrNoRef
	}
	if sha := strings.TrimSpace(out); sha != "" {
		return sha, nil
	}
	return "", ErrNoRef
}

// NoBase is the lease of a ticket write whose ref existed while nothing says
// which of its states the write was made from. It matches no ref, and unlike
// the empty lease it does not mean "no ref yet": the write is refused without a
// push, so it neither replaces the ref nor brings a removed one back.
const NoBase = "no-base"

var errNoBase = fmt.Errorf("%w: the state this write was made from is unknown", ErrRaceLost)

// Read returns the ticket file carried by the local ref.
func (r *Repo) Read(id string) ([]byte, string, error) {
	content, sha, err := r.refRead(RefName(id), id+".md")
	return content, sha, err
}

// ReadAt returns the ticket file as it was at the ref commit sha. A commit the
// ref has moved past stays in the object database, so the state a clone last
// saw can still be compared with the current one.
func (r *Repo) ReadAt(id, sha string) ([]byte, error) {
	return r.readEntry(RefName(id), sha, id+".md")
}

// ReadMilestone returns the file name the local ref carries its milestone
// under, the file, and the SHA that is the lease for writing it back. The name
// is read from the tree rather than derived from the key, because a milestone's
// ref is keyed by something that is not its file name. It is what somebody
// pushed: milestone.SafeFile makes the name on disk of it.
func (r *Repo) ReadMilestone(key string) (file string, content []byte, sha string, err error) {
	ref := MilestoneRefName(key)
	sha, err = r.refSHA(ref)
	if err != nil {
		return "", nil, "", err
	}
	out, errb, runErr := r.run("", "ls-tree", "--full-tree", "-z", sha)
	if runErr != nil {
		if errors.Is(runErr, ErrNoGit) {
			return "", nil, "", runErr
		}
		return "", nil, "", fmt.Errorf("gitref: ref %s: %s", ref, strings.TrimSpace(errb))
	}
	file, blob, ok := soleMarkdown(out)
	if !ok {
		return "", nil, "", fmt.Errorf("gitref: ref %s does not carry exactly one .md file", ref)
	}
	content, err = r.readBlob(blob)
	if err != nil {
		return "", nil, "", err
	}
	return file, content, sha, nil
}

// MilestoneOnRef is a milestone as its ref carries it: see ReadMilestone.
type MilestoneOnRef struct {
	Key, File, SHA string
	Content        []byte
}

// ReadMilestones is ReadMilestone for every milestone ref there is, sorted by
// key, in three git invocations however many there are. A ref that does not
// carry exactly one .md file is left out.
func (r *Repo) ReadMilestones() ([]MilestoneOnRef, error) {
	hashes, err := r.listHashes(MilestonePrefix)
	if err != nil {
		return nil, err
	}
	keys := slices.Sorted(maps.Keys(hashes))
	specs := make([]string, len(keys))
	for i, key := range keys {
		specs[i] = hashes[key] + "^{tree}"
	}
	trees, err := r.catFile(specs)
	if err != nil {
		return nil, err
	}
	var out []MilestoneOnRef
	var blobs []string
	for i, key := range keys {
		if file, blob, ok := soleEntry(trees[i], len(hashes[key])/2); ok {
			out = append(out, MilestoneOnRef{Key: key, File: file, SHA: hashes[key]})
			blobs = append(blobs, blob)
		}
	}
	contents, err := r.catFile(blobs)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Content = contents[i]
	}
	return slices.DeleteFunc(out, func(m MilestoneOnRef) bool { return m.Content == nil }), nil
}

// soleEntry is soleMarkdown for a tree object as cat-file --batch prints it —
// "<mode> <name>\x00<hash>" for each entry, the hash as hashLen raw bytes —
// with the blob the one file is.
func soleEntry(tree []byte, hashLen int) (file, blob string, ok bool) {
	head, hash, found := bytes.Cut(tree, []byte{0})
	_, name, named := bytes.Cut(head, []byte(" "))
	if !found || !named || len(hash) != hashLen || !bytes.HasSuffix(name, []byte(".md")) {
		return "", "", false
	}
	return string(name), hex.EncodeToString(hash), true
}

// soleMarkdown reads the output of 'ls-tree -z' over a milestone commit, one
// "<mode> <type> <hash>\t<name>": the one .md file it carries, and its blob. -z
// because without it git quotes a name with a space or a non-ASCII letter, and
// a name somebody gave a file by hand may have either.
func soleMarkdown(out string) (file, blob string, ok bool) {
	entry, rest, _ := strings.Cut(out, "\x00")
	head, file, _ := strings.Cut(entry, "\t")
	fields := strings.Fields(head)
	if rest != "" || len(fields) != 3 || !strings.HasSuffix(file, ".md") {
		return "", "", false
	}
	return file, fields[2], true
}

// ReadMilestoneFileAt returns the milestone file the commit sha carries, and
// the name it carries it under: the state a write was leased on, which is what
// a refused write is merged from.
func (r *Repo) ReadMilestoneFileAt(sha string) (string, []byte, error) {
	out, errb, err := r.run("", "ls-tree", "--full-tree", "-z", sha)
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return "", nil, err
		}
		return "", nil, fmt.Errorf("gitref: commit %s: %s", sha, strings.TrimSpace(errb))
	}
	file, blob, ok := soleMarkdown(out)
	if !ok {
		return "", nil, fmt.Errorf("gitref: commit %s does not carry exactly one .md file", sha)
	}
	content, err := r.readBlob(blob)
	return file, content, err
}

// readBlob reads a file by its hash: git takes some names for a path of its
// own, and a milestone's name is whatever the ref says.
func (r *Repo) readBlob(blob string) ([]byte, error) {
	out, errb, err := r.run("", "cat-file", "blob", blob)
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return nil, err
		}
		return nil, fmt.Errorf("gitref: blob %s: %s", blob, strings.TrimSpace(errb))
	}
	return []byte(out), nil
}

// ReadEpic returns the epic file carried by the local ref, with its lease.
func (r *Repo) ReadEpic(name string) ([]byte, string, error) {
	return r.refRead(EpicRefName(name), name+".md")
}

// ReadEpicAt returns the epic file as one commit of its ref carried it. A
// lost race is rebased from here: the commit the losing write was leased
// against is the state both sides started from.
func (r *Repo) ReadEpicAt(name, sha string) ([]byte, error) {
	return r.readEntry(EpicRefName(name), sha, name+".md")
}

// ReadRoad returns the road file carried by the local ref, with its lease.
func (r *Repo) ReadRoad(name string) ([]byte, string, error) {
	return r.refRead(RoadRefName(name), name+".md")
}

// ReadRoadAt returns the road file as one commit of its ref carried it, the
// same base a lost race is rebased from as ReadEpicAt.
func (r *Repo) ReadRoadAt(name, sha string) ([]byte, error) {
	return r.readEntry(RoadRefName(name), sha, name+".md")
}

// refRead reads the one file a jaira ref carries, named entry at its root. One
// file per ref rather than a directory, so reading is a single git show and a
// ref can never hold two answers.
func (r *Repo) refRead(ref, entry string) ([]byte, string, error) {
	sha, err := r.refSHA(ref)
	if err != nil {
		return nil, "", err
	}
	content, err := r.readEntry(ref, sha, entry)
	if err != nil {
		return nil, "", err
	}
	return content, sha, nil
}

// readEntry is the file named entry in commit sha, which ref points at.
func (r *Repo) readEntry(ref, sha, entry string) ([]byte, error) {
	out, errb, runErr := r.run("", "show", sha+":"+entry)
	if runErr != nil {
		if errors.Is(runErr, ErrNoGit) {
			return nil, runErr
		}
		return nil, fmt.Errorf("gitref: ref %s carries no %s: %s", ref, entry, strings.TrimSpace(errb))
	}
	return []byte(out), nil
}

// ReadParent returns the ticket file as it was one commit earlier on the ref —
// the state this clone had already seen when it last wrote or fetched.
//
// This is what makes reconciling the local file with the ref a real three-way
// merge rather than a guess about which side is newer: because every ref commit
// takes the leased SHA as its parent, the parent's blob is exactly "the state
// both sides started from". A ref with no parent (the ticket's first write) has
// no such state, and reports ErrNoRef so the caller can fall back to two-way.
func (r *Repo) ReadParent(id string) ([]byte, error) {
	sha, err := r.SHA(id)
	if err != nil {
		return nil, err
	}
	parent, _, err := r.run("", "rev-parse", "--verify", "--quiet", sha+"^")
	if err != nil || strings.TrimSpace(parent) == "" {
		return nil, ErrNoRef
	}
	out, _, runErr := r.run("", "show", strings.TrimSpace(parent)+":"+id+".md")
	if runErr != nil {
		return nil, ErrNoRef
	}
	return []byte(out), nil
}

// Write puts the ticket file on the ref and pushes it, refusing if the remote
// moved since lease was read.
//
// The commit takes the leased SHA as its parent when there is one, so the ref
// keeps the ticket's history (git log on the ref is the ticket's movement) and
// a stale write is a non-fast-forward that git rejects on its own.
// --force-with-lease is still passed: it is the check that holds when a ticket
// is written for the first time by two people at once, where neither commit has
// a parent to compare.
//
// An empty lease means "no ref yet" and requires the remote to have none
// either.
func (r *Repo) Write(id string, content []byte, lease string) (string, error) {
	if lease == NoBase {
		return "", errNoBase
	}
	return r.refWrite(RefName(id), id+".md", content, lease)
}

// WriteMilestone puts a milestone file on its ref and pushes it, under the same
// compare-and-swap as a ticket. A milestone is edited by hand as often as by
// jaira, so losing a race here means the same thing it means for a ticket: the
// caller's bytes are stale and must be re-read, never force-pushed over.
func (r *Repo) WriteMilestone(key, file string, content []byte, lease string) (string, error) {
	return r.refWrite(MilestoneRefName(key), file, content, lease)
}

// WriteEpic puts an epic file on its ref and pushes it, under the same
// compare-and-swap as a milestone.
func (r *Repo) WriteEpic(name string, content []byte, lease string) (string, error) {
	return r.refWrite(EpicRefName(name), name+".md", content, lease)
}

// WriteRoad puts a road file on its ref and pushes it, under the same
// compare-and-swap as an epic.
func (r *Repo) WriteRoad(name string, content []byte, lease string) (string, error) {
	return r.refWrite(RoadRefName(name), name+".md", content, lease)
}

// PeopleBlob is the blob of the people file the local ref carries, or "" when
// there is none.
func (r *Repo) PeopleBlob() string {
	return r.Rev(PeopleRef + ":" + PeopleFile)
}

// ReadPeople returns the people file the local ref carries, with its lease.
// A board nobody has named a person on yet wraps ErrNoRef.
func (r *Repo) ReadPeople() ([]byte, string, error) {
	return r.refRead(PeopleRef, PeopleFile)
}

// WritePeople puts the people file on its ref and pushes it, under the same
// compare-and-swap as an epic.
func (r *Repo) WritePeople(content []byte, lease string) (string, error) {
	return r.refWrite(PeopleRef, PeopleFile, content, lease)
}

// InboxPrefix is where inboxes travel: one ref per sender and recipient pair,
// refs/jaira/inbox/<recipient>/<sender>, both named by the slug of their name.
// A message is a write to the pair's ref only, so two senders writing to one
// recipient never contend with each other.
const InboxPrefix = Root + "inbox/"

// InboxFile is the one file an inbox ref carries: one sealed message per line
// (core/inbox).
const InboxFile = "messages"

// InboxRefName is the ref that carries what the sender with slug from wrote to
// the recipient with slug to.
func InboxRefName(to, from string) string { return InboxPrefix + to + "/" + from }

// ReadInbox returns the messages file of the pair's inbox, with its lease. An
// inbox nobody has written to wraps ErrNoRef.
func (r *Repo) ReadInbox(to, from string) ([]byte, string, error) {
	return r.refRead(InboxRefName(to, from), InboxFile)
}

// WriteInbox puts the messages file on the pair's inbox ref and pushes it, under
// the same compare-and-swap as the people file. The commit has no parent: what a
// write leaves out is gone from the ref, not one commit further back. Empty
// content removes the ref here and on the remote.
func (r *Repo) WriteInbox(to, from string, content []byte, lease string) (string, error) {
	return r.writeAlone(InboxRefName(to, from), InboxFile, content, lease)
}

// writeAlone makes content all that ref carries, history included, and removes the
// ref when there is none.
func (r *Repo) writeAlone(ref, file string, content []byte, lease string) (string, error) {
	if len(content) == 0 {
		return "", r.deleteRef(ref, lease)
	}
	commit, err := r.commitFile(file, content, "", "jaira: "+file)
	if err != nil {
		return "", err
	}
	return r.publish(ref, commit, lease)
}

// ControlPrefix is where two computers of one person talk: one ref per direction,
// refs/jaira/control/<recipient>/<sender>, both named by the id of the computer's
// key (core/remote). Only the sender writes it.
const ControlPrefix = Root + "control/"

// ControlFile is the one file a control ref carries: one sealed line per command or
// event.
const ControlFile = "lines"

// ControlRefName is the ref that carries what computer from wrote to computer to.
func ControlRefName(to, from string) string { return ControlPrefix + to + "/" + from }

// ReadControl returns the lines from wrote to to, with their lease; ErrNoRef when
// there are none.
func (r *Repo) ReadControl(to, from string) ([]byte, string, error) {
	return r.refRead(ControlRefName(to, from), ControlFile)
}

// WriteControl replaces those lines, as WriteInbox does a pair's messages.
func (r *Repo) WriteControl(to, from string, content []byte, lease string) (string, error) {
	return r.writeAlone(ControlRefName(to, from), ControlFile, content, lease)
}

// ListControl returns who has written to computer to, as far as this clone knows.
func (r *Repo) ListControl(to string) ([]string, error) {
	return r.listNames(ControlPrefix + to + "/")
}

// ControlTips asks the remote where the refs to computer to stand, and fetches
// nothing. Two equal answers mean nothing was written in between.
func (r *Repo) ControlTips(to string) (string, error) {
	return r.lsRemote(ControlPrefix + to + "/*")
}

// RemoteBranch asks the remote called remote for the tip of a branch, "" when it has
// none.
func (r *Repo) RemoteBranch(remote, branch string) (string, error) {
	other := *r
	other.Remote = remote
	out, err := other.lsRemote("refs/heads/" + branch)
	sha, _, _ := strings.Cut(out, "\t")
	return sha, err
}

func (r *Repo) lsRemote(pattern string) (string, error) {
	out, errb, err := r.run("", "ls-remote", r.remote(), pattern)
	if errors.Is(err, ErrNoGit) {
		return "", err
	}
	if err != nil {
		return "", classify(errb, err)
	}
	return strings.TrimSpace(out), nil
}

// HasRefs says whether this clone has any jaira ref: a board whose tickets,
// milestones or people already travel on refs.
func (r *Repo) HasRefs() bool {
	out, err := r.value("for-each-ref", "--count=1", "--format=%(refname)", Root)
	return err == nil && out != ""
}

// Board names the repository behind the remote the same way for every clone of
// it: host and path, without the scheme, a user or password, and ".git".
func (r *Repo) Board() string {
	url, err := r.value("remote", "get-url", r.remote())
	if err != nil {
		return ""
	}
	return boardName(url)
}

func boardName(url string) string {
	scheme, rest, ok := strings.Cut(url, "://")
	if !ok {
		rest = url
		// git@host:path is ssh's short form; C:\path and /path are files.
		if host, path, short := strings.Cut(url, ":"); short && len(host) > 1 && !strings.ContainsAny(host, `/\`) {
			rest = host + "/" + strings.TrimPrefix(path, "/")
		}
	}
	if scheme != "file" {
		host, path, _ := strings.Cut(rest, "/")
		host = host[strings.LastIndex(host, "@")+1:]
		rest = strings.ToLower(host)
		if path != "" {
			rest += "/" + path
		}
	}
	return strings.TrimSuffix(strings.TrimRight(rest, "/"), ".git")
}

// ListInboxPairs returns every inbox ref the clone has, as "<recipient>/<sender>"
// slugs, in ref order.
func (r *Repo) ListInboxPairs() ([]string, error) {
	return r.listNames(InboxPrefix)
}

// MigratedFromTrailer is the message trailer of the commit that moved a
// milestone to its ID ref: the tip of the old name ref it came from, or "none".
const MigratedFromTrailer = "Jaira-Migrated-From"

// WriteMigration is the first write of a milestone's ID ref when an older
// milestone file moved to it: a commit of its own holding only the migrated
// content, and in its message the old name ref it came from (from, a SHA or
// "none"). An edit made since goes on top of it as a second commit in the same
// push, so the migration stays readable from the ref (ReadMigration).
func (r *Repo) WriteMigration(key, file string, migrated []byte, from, editFile string, edit []byte) (string, error) {
	commit, err := r.commitFile(file, migrated, "", "jaira: "+strings.TrimSuffix(file, ".md")+"\n\n"+MigratedFromTrailer+": "+from)
	if err != nil {
		return "", err
	}
	if editFile != file || !bytes.Equal(edit, migrated) {
		if commit, err = r.commitFile(editFile, edit, commit, "jaira: "+strings.TrimSuffix(editFile, ".md")); err != nil {
			return "", err
		}
	}
	return r.publish(MilestoneRefName(key), commit, "")
}

// ReadMigration is the migration commit on the ID ref: the first-parent
// commit that carries the trailer. It returns the content that commit holds
// and the old name ref's tip it came from ("" when there was none), and
// ErrNoRef when the ref has no such commit, which is a milestone created with
// its ID.
func (r *Repo) ReadMigration(key string) (content []byte, from string, err error) {
	sha, err := r.refSHA(MilestoneRefName(key))
	if err != nil {
		return nil, "", err
	}
	out, _, runErr := r.run("", "log", "--first-parent", "--format=%H %(trailers:key="+MigratedFromTrailer+",valueonly,separator=%x2c)", sha)
	if runErr != nil {
		if errors.Is(runErr, ErrNoGit) {
			return nil, "", runErr
		}
		return nil, "", ErrNoRef
	}
	var found, via string
	for _, line := range strings.Split(out, "\n") {
		if c, v, ok := strings.Cut(strings.TrimSpace(line), " "); ok && strings.TrimSpace(v) != "" {
			found, via = c, strings.TrimSpace(v)
		}
	}
	if found == "" {
		return nil, "", ErrNoRef
	}
	_, content, err = r.ReadMilestoneFileAt(found)
	if err != nil {
		return nil, "", err
	}
	if via == "none" {
		via = ""
	}
	return content, via, nil
}

// refWrite commits one file, named entry, as the whole tree of the ref.
func (r *Repo) refWrite(ref, entry string, content []byte, lease string) (string, error) {
	commit, err := r.commitFile(entry, content, lease, "jaira: "+strings.TrimSuffix(entry, ".md"))
	if err != nil {
		return "", err
	}
	return r.publish(ref, commit, lease)
}

// commitFile makes a commit whose whole tree is the one file entry.
func (r *Repo) commitFile(entry string, content []byte, parent, message string) (string, error) {
	blob, err := r.hashObject(content)
	if err != nil {
		return "", err
	}
	tree, err := r.mktree(entry, blob)
	if err != nil {
		return "", err
	}
	args := []string{"commit-tree", tree, "-m", message}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	return r.value(args...)
}

func (r *Repo) publish(ref, commit, lease string) (string, error) {
	if err := r.pushRefspec(ref, commit+":"+ref, lease); err != nil {
		return "", err
	}
	// Only now is the local ref moved: it records what the remote accepted, so
	// the next lease is a SHA the remote has really seen.
	//
	// It waits up to a second for a ref lock another git process holds — a
	// fetch running beside this command — where git gives up after 100 ms. A
	// local ref left behind the remote is the lease of the next write, and that
	// write would lose against this one. A ref that stays unwritable is still
	// an error: swallowing it would make every later write lose with no cause
	// shown.
	if _, err := r.value("-c", "core.filesRefLockTimeout=1000", "update-ref", ref, commit); err != nil {
		return commit, err
	}
	return commit, nil
}

// Delete removes the ticket's ref, locally and on the remote. A logged or
// archived ticket is off the board, and leaving its ref behind would keep it on
// everybody else's.
func (r *Repo) Delete(id, lease string) error {
	if lease == NoBase {
		return errNoBase
	}
	return r.deleteRef(RefName(id), lease)
}

func (r *Repo) deleteRef(ref, lease string) error {
	if err := r.pushRefspec(ref, ":"+ref, lease); err != nil {
		return err
	}
	_, _, _ = r.run("", "update-ref", "-d", ref)
	return nil
}

// ReadMany returns the ticket files carried by many refs, each as the commit
// hashes names for it holds it (ListHashes), in one git invocation. A ref whose
// commit carries no such file is missing from the answer.
//
// Measured on this project: reading a hundred tickets one at a time costs
// about a quarter of a second, almost all of it process startup, while one
// cat-file --batch pass is not measurable. The board reads every ticket on
// every refresh, so the per-ticket shape would grow into the one thing this
// tool must never be — slow to open.
func (r *Repo) ReadMany(ids []string, hashes map[string]string) (map[string][]byte, error) {
	specs := make([]string, len(ids))
	for i, id := range ids {
		specs[i] = hashes[id] + ":" + id + ".md"
	}
	contents, err := r.catFile(specs)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(ids))
	for i, id := range ids {
		if contents[i] != nil {
			out[id] = contents[i]
		}
	}
	return out, nil
}

// State is one commit of a ticket's ref and the file it carries.
type State struct {
	SHA     string
	Content []byte
}

// History returns the ticket file of every state behind commit sha, itself
// included, oldest first.
func (r *Repo) History(id, sha string) ([]State, error) {
	list, _, err := r.run("", "rev-list", "--reverse", sha)
	if err != nil {
		return nil, fmt.Errorf("gitref: rev-list: %w", err)
	}
	shas := strings.Fields(list)
	specs := make([]string, len(shas))
	for i, c := range shas {
		specs[i] = c + ":" + id + ".md"
	}
	blobs, err := r.catFile(specs)
	if err != nil {
		return nil, err
	}
	var out []State
	for i, b := range blobs {
		if b != nil {
			out = append(out, State{SHA: shas[i], Content: b})
		}
	}
	return out, nil
}

// catFile reads many objects in one git invocation, in the order of specs. One
// that is missing or ambiguous is nil, an empty one is not.
func (r *Repo) catFile(specs []string) ([][]byte, error) {
	out := make([][]byte, len(specs))
	if len(specs) == 0 {
		return out, nil
	}
	stdout, _, err := r.run(strings.Join(specs, "\n")+"\n", "cat-file", "--batch")
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return nil, err
		}
		return nil, fmt.Errorf("gitref: cat-file --batch: %w", err)
	}
	// Each answer is "<sha> <type> <size>\n<size bytes>\n", or a line ending in
	// "missing" for a ref that has gone. Parsing by the declared size rather
	// than by scanning for the next header is what makes a ticket containing
	// the word "blob" harmless.
	rest := stdout
	for i := range specs {
		nl := strings.IndexByte(rest, '\n')
		if nl < 0 {
			break
		}
		header := rest[:nl]
		rest = rest[nl+1:]
		fields := strings.Fields(header)
		if len(fields) < 3 {
			continue // missing, ambiguous: not an error, just nothing to show
		}
		var size int
		if _, err := fmt.Sscanf(fields[2], "%d", &size); err != nil || size > len(rest) {
			break
		}
		out[i] = []byte(rest[:size])
		rest = rest[size:]
		rest = strings.TrimPrefix(rest, "\n")
	}
	return out, nil
}

// ListHashes is List with the commit each ref points at, in one git invocation.
// A ref's commit hash is its content's address, so a caller that remembers the
// hash it last decoded knows without reading anything whether the ticket changed.
func (r *Repo) ListHashes() (map[string]string, error) { return r.listHashes(Prefix) }

// MilestoneHashes is ListHashes for the milestone refs: name to commit.
func (r *Repo) MilestoneHashes() (map[string]string, error) { return r.listHashes(MilestonePrefix) }

// EpicHashes is ListHashes for the epics: epic name to the commit its ref points at.
func (r *Repo) EpicHashes() (map[string]string, error) { return r.listHashes(EpicPrefix) }

func (r *Repo) listHashes(prefix string) (map[string]string, error) {
	refs, err := r.refs(prefix)
	if err != nil {
		return nil, err
	}
	hashes := map[string]string{}
	for _, ref := range refs {
		hashes[strings.TrimPrefix(ref[1], prefix)] = ref[0]
	}
	return hashes, nil
}

// Chains returns, for every ticket whose ref moved from the commit in since,
// the states its ref carried: the one at that commit first, then each newer
// one, oldest first. A ticket since does not name starts at its first state,
// and one whose old commit is gone starts at the first state still there. Two
// git invocations, however many refs moved.
func (r *Repo) Chains(tips, since map[string]string) (map[string][][]byte, error) {
	var revs strings.Builder
	moved := map[string]bool{}
	for id, tip := range tips {
		if since[id] == tip {
			continue
		}
		moved[id] = true
		revs.WriteString(tip + "\n")
		if old := since[id]; old != "" {
			revs.WriteString("^" + old + "\n")
		}
	}
	if len(moved) == 0 {
		return nil, nil
	}
	out, errb, err := r.run(revs.String(), "rev-list", "--parents", "--ignore-missing", "--stdin")
	if err != nil {
		return nil, fmt.Errorf("gitref: rev-list: %s: %w", strings.TrimSpace(errb), err)
	}
	parent := map[string]string{}
	for line := range strings.Lines(out) {
		if f := strings.Fields(line); len(f) > 1 {
			parent[f[0]] = f[1]
		} else if len(f) == 1 {
			parent[f[0]] = ""
		}
	}
	var ids, specs []string
	for _, id := range slices.Sorted(maps.Keys(moved)) {
		var chain []string
		for c := tips[id]; c != ""; {
			chain = append(chain, c)
			next, listed := parent[c]
			if !listed {
				break // the commit since names, or a missing one
			}
			c = next
		}
		slices.Reverse(chain)
		for _, c := range chain {
			ids = append(ids, id)
			specs = append(specs, c+":"+id+".md")
		}
	}
	contents, err := r.catFile(specs)
	if err != nil {
		return nil, err
	}
	chains := map[string][][]byte{}
	for i, id := range ids {
		if contents[i] != nil {
			chains[id] = append(chains[id], contents[i])
		}
	}
	return chains, nil
}

// BlobsOf resolves the blob each ticket ref carries, in one git invocation.
//
// A snapshot reuses these blobs rather than hashing the content again: the
// objects are already in the repository, put there by the ref writes, so a
// snapshot adds a tree and a commit and nothing else.
func (r *Repo) BlobsOf(ids []string) (map[string]string, error) {
	out := make(map[string]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var in strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&in, "%s:%s.md\n", RefName(id), id)
	}
	stdout, _, err := r.run(in.String(), "cat-file", "--batch-check")
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return nil, err
		}
		return nil, fmt.Errorf("gitref: cat-file --batch-check: %w", err)
	}
	lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
	for i, id := range ids {
		if i >= len(lines) {
			break
		}
		fields := strings.Fields(lines[i])
		if len(fields) < 2 || fields[1] != "blob" {
			continue // missing or not a file: nothing to put in the snapshot
		}
		out[id] = fields[0]
	}
	return out, nil
}

// Tree writes a tree object holding the given entries, and returns its hash.
// The entries are name to blob, all regular files.
func (r *Repo) Tree(entries map[string]string) (string, error) {
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	var in strings.Builder
	for _, name := range names {
		fmt.Fprintf(&in, "100644 blob %s\t%s\n", entries[name], name)
	}
	out, errb, err := r.run(in.String(), "mktree")
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return "", err
		}
		return "", fmt.Errorf("gitref: mktree: %s", strings.TrimSpace(errb))
	}
	return strings.TrimSpace(out), nil
}

// Nest wraps a tree under a single directory name and returns the outer tree.
// files are blobs to put beside the directory, name to blob.
func (r *Repo) Nest(dir, tree string, files map[string]string) (string, error) {
	in := fmt.Sprintf("040000 tree %s\t%s\n", tree, dir)
	for name, blob := range files {
		in += fmt.Sprintf("100644 blob %s\t%s\n", blob, name)
	}
	out, errb, err := r.run(in, "mktree")
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return "", err
		}
		return "", fmt.Errorf("gitref: mktree: %s", strings.TrimSpace(errb))
	}
	return strings.TrimSpace(out), nil
}

// Commit writes a commit object for a tree, optionally with a parent.
func (r *Repo) Commit(tree, parent, message string) (string, error) {
	args := []string{"commit-tree", tree, "-m", message}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	return r.value(args...)
}

// TreeOf returns the tree a commit points at, or "" when the commit is unknown.
func (r *Repo) TreeOf(rev string) string {
	out, _, err := r.run("", "rev-parse", "--verify", "--quiet", rev+"^{tree}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// Rev resolves a revision to a SHA, or "" when it does not exist.
func (r *Repo) Rev(rev string) string {
	out, _, err := r.run("", "rev-parse", "--verify", "--quiet", rev)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// PushBranch moves a branch on the remote to commit, refusing if the remote
// moved since lease was read. Used for the snapshot branch, where two people
// snapshotting at once must not overwrite one another.
func (r *Repo) PushBranch(branch, commit, lease string) error {
	local := "refs/heads/" + branch
	args := []string{"push", "--force-with-lease=" + local + ":" + lease, r.remote(), commit + ":" + local}
	_, errb, err := r.run("", args...)
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return err
		}
		return classify(errb, err)
	}
	_, _, _ = r.run("", "update-ref", local, commit)
	return nil
}

// FetchBranch brings one branch from the remote into a local ref of the same
// name, so a snapshot can be appended to what the remote already has.
func (r *Repo) FetchBranch(branch string) error {
	_, errb, err := r.run("", "fetch", "--quiet", r.remote(),
		"+refs/heads/"+branch+":refs/heads/"+branch)
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return err
		}
		return classify(errb, err)
	}
	return nil
}

// RemoteHead returns the remote's default branch as a revision (origin/master
// and the like), or "" if the clone does not know it.
//
// A clone of a repository that has commits knows this without asking anybody;
// a clone of an empty one does not, and cannot be told until the remote has a
// branch at all. So this answers from what is already local, and SetRemoteHead
// is the separate, network-touching way to fill it in later.
func (r *Repo) RemoteHead() string {
	out, _, err := r.run("", "symbolic-ref", "--quiet", "refs/remotes/"+r.remote()+"/HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(out), "refs/remotes/")
}

// SetRemoteHead asks the remote which branch it points HEAD at and records it,
// so RemoteHead can answer locally from then on. One round trip, ever.
func (r *Repo) SetRemoteHead() error {
	_, errb, err := r.run("", "remote", "set-head", r.remote(), "-a")
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return err
		}
		return classify(errb, err)
	}
	return nil
}

// LsTree lists the file names directly under dir in a revision. --full-tree, here
// and above: without it git run in a subfolder looks for that subfolder in the tree.
func (r *Repo) LsTree(rev, dir string) ([]string, error) {
	out, err := r.value("ls-tree", "--full-tree", "--name-only", rev+":"+dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			names = append(names, line)
		}
	}
	return names, nil
}

// Landed reports the commit in which a ticket was filed away on one of the
// given branches, or "" if it has not arrived there.
//
// Only the filed-away paths count. A ticket still sitting under tickets/ on
// that branch has not landed in this sense: it is on the board there, which is
// the opposite of finished.
func (r *Repo) Landed(id string, branches []string) string {
	for _, b := range branches {
		rev := r.Rev(b)
		if rev == "" {
			continue
		}
		out, _, err := r.run("", "rev-list", "-1", rev, "--",
			".jaira/logbook/*/"+id+"*", ".jaira/archive/"+id+"*")
		if err != nil {
			continue
		}
		if sha := strings.TrimSpace(out); sha != "" {
			return sha
		}
	}
	return ""
}

// TakenOff says how git's history shows that a ticket without a ref once left the
// board, "" when it does not: filed away on any branch, in a snapshot of the board,
// which holds nothing but tickets that had a ref, or its file removed by a commit.
func (r *Repo) TakenOff(id string) (string, error) {
	log := func(args ...string) ([]string, error) {
		out, err := r.value(append([]string{"log", "--format=%H", "--no-renames", "--branches", "--remotes"}, args...)...)
		return strings.Fields(out), err
	}
	filed, err := log("-1", "--", ".jaira/logbook/*/"+id+"*", ".jaira/archive/"+id+"*")
	if err != nil {
		return "", err
	}
	if len(filed) > 0 {
		return "filed away in commit " + filed[0][:10], nil
	}
	snap, err := log("-1", "--", ":(top)board/"+id+".md") // snapshot.Dir
	if err != nil {
		return "", err
	}
	if len(snap) > 0 {
		return "it had a ref, as the board's snapshot shows, and has none now", nil
	}
	removed, err := log("--diff-filter=D", "--", ".jaira/tickets/"+id+"*")
	if err != nil {
		return "", err
	}
	for _, c := range removed {
		// A new title gives the file a new name in the same commit.
		out, err := r.value("ls-tree", "-r", "--name-only", c, "--", ".jaira/tickets/")
		if err != nil {
			return "", err
		}
		if !strings.Contains(out, id) {
			return "its file was removed in commit " + c[:10], nil
		}
	}
	return "", nil
}

// AtHead is the file at path, seen from Dir, in the commit checked out here, nil when
// it has none.
func (r *Repo) AtHead(path string) []byte {
	out, _, err := r.run("", "cat-file", "blob", "HEAD:./"+path)
	if err != nil {
		return nil
	}
	return []byte(out)
}

// fetchTries bounds how often a fetch that met another one is redone.
const fetchTries = 5

// metAnother says whether a fetch failed on what another one in the same clone was
// writing.
func metAnother(stderr string) bool {
	for line := range strings.Lines(stderr) {
		if strings.Contains(line, "cannot lock ref") ||
			strings.Contains(line, "unable to write file") && strings.Contains(line, "Permission denied") {
			return true
		}
	}
	return false
}

// Fetch brings every ticket ref up to date in one roundtrip. The refspec is
// explicit because the default one does not carry these refs — which is the
// property that keeps them invisible to people who do not use jaira.
//
// --prune is part of the contract, not a tidy-up: a ticket that was logged or
// archived deletes its ref, and without pruning that ticket would sit on
// everyone else's board forever, deleted for its owner and immortal for
// everyone else.
func (r *Repo) Fetch() error {
	// Root, not Prefix: one fetch brings every kind of ref, so a milestone
	// arrives on the same refresh its tickets do. Fetching them separately
	// would mean a board that shows a group nobody here has the file for, or
	// a file naming tickets that have not arrived — either way a half-state
	// somebody has to explain.
	local := r.tidyLocal()
	if err := r.fetch(context.Background(), "--prune", r.remote(), "+"+Root+"*:"+Root+"*"); err != nil {
		return err
	}
	if local {
		r.tidyLocal()
	}
	if r.Fetched != nil {
		r.Fetched()
	}
	return nil
}

// FetchBranches brings the remote-tracking branches of remote up to date and
// writes no other ref: no local branch, no tag, no file. --refmap= keeps a
// configured refspec from adding one. Nothing is pruned: a tracking branch may
// be the last copy of somebody's work. A fetch still running when ctx ends is
// killed, transport and all.
func (r *Repo) FetchBranches(ctx context.Context, remote string) error {
	return r.fetch(ctx, "--no-tags", "--no-prune", "--no-recurse-submodules", "--refmap=", "--", remote, "+refs/heads/*:refs/remotes/"+remote+"/*")
}

// fetch is one 'git fetch', redone while it meets another one.
func (r *Repo) fetch(ctx context.Context, args ...string) error {
	var errb string
	var err error
	// Two fetches in one clone, the board's and a command's, race for the same
	// refs, and git fails the one that finds a ref moved, on Windows also the one
	// that writes an object the other is writing. The next try sees it where it is.
	for try := range fetchTries {
		_, errb, err = r.runCtx(ctx, "", append([]string{"fetch", "--quiet"}, args...)...)
		if err == nil || !metAnother(errb) {
			break
		}
		time.Sleep(time.Duration(try+1) * 50 * time.Millisecond)
	}
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return err
		}
		return classify(errb, err)
	}
	return nil
}

// List returns the ticket ids that have a local ref.
func (r *Repo) List() ([]string, error) { return r.listNames(Prefix) }

// ListMilestones returns the milestone names that have a local ref.
func (r *Repo) ListMilestones() ([]string, error) { return r.listNames(MilestonePrefix) }

// ListEpics returns the epic names that have a local ref.
func (r *Repo) ListEpics() ([]string, error) { return r.listNames(EpicPrefix) }

// CommitAuthor is the author name of one commit: who made the change a ref
// was moved to.
func (r *Repo) CommitAuthor(sha string) (string, error) {
	out, err := r.value("log", "-1", "--format=%an", sha)
	return strings.TrimSpace(out), err
}

// ListRoads returns the road names that have a local ref.
func (r *Repo) ListRoads() ([]string, error) { return r.listNames(RoadPrefix) }

func (r *Repo) listNames(prefix string) ([]string, error) {
	out, err := r.value("for-each-ref", "--format=%(refname)", prefix)
	if err != nil {
		return nil, err
	}
	return namesFrom(out, prefix, func(line string) string { return line }), nil
}

// ListRemote asks the remote which tickets exist, without fetching them. One
// roundtrip is cheap enough to run before a command needs the contents.
func (r *Repo) ListRemote() ([]string, error) {
	out, errb, err := r.run("", "ls-remote", r.remote(), Prefix+"*")
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return nil, err
		}
		return nil, classify(errb, err)
	}
	// ls-remote prints "<sha>\t<ref>"; the ref is what carries the id.
	return namesFrom(out, Prefix, func(line string) string {
		if i := strings.IndexAny(line, " \t"); i >= 0 {
			return strings.TrimSpace(line[i:])
		}
		return line
	}), nil
}

// namesFrom pulls the keys out of a list of refs under one prefix. The prefix
// is a parameter rather than the package constant because there are two
// namespaces now, and a reader of ticket refs that silently accepted milestone
// refs would hand the board a milestone name where it expects a ulid.
func namesFrom(out, prefix string, refOf func(string) string) []string {
	var names []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		ref := refOf(line)
		if name := strings.TrimPrefix(ref, prefix); name != ref && name != "" {
			names = append(names, name)
		}
	}
	return names
}

// MilestoneHad reports whether content is a state the ref of this milestone
// key has carried: its blob is reachable from the ref. False when there is no
// ref, and on any error.
func (r *Repo) MilestoneHad(key string, content []byte) bool {
	return r.had(MilestoneRefName(key), content)
}

// Had reports whether content is a state the ref of this ticket has carried:
// its blob is reachable from the ref. False when there is no ref, and on any
// error.
func (r *Repo) Had(id string, content []byte) bool {
	return r.had(RefName(id), content)
}

func (r *Repo) had(ref string, content []byte) bool {
	want, _, err := r.run(string(content), "hash-object", "--stdin")
	if err != nil {
		return false
	}
	want = strings.TrimSpace(want)
	out, _, err := r.run("", "rev-list", "--objects", ref)
	if err != nil || want == "" {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, want) && (len(line) == len(want) || line[len(want)] == ' ') {
			return true
		}
	}
	return false
}

func (r *Repo) hashObject(content []byte) (string, error) {
	out, errb, err := r.run(string(content), "hash-object", "-w", "--stdin")
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return "", err
		}
		return "", fmt.Errorf("gitref: hash-object: %s", strings.TrimSpace(errb))
	}
	return strings.TrimSpace(out), nil
}

func (r *Repo) mktree(name, blob string) (string, error) {
	entry := fmt.Sprintf("100644 blob %s\t%s\n", blob, name)
	out, errb, err := r.run(entry, "mktree")
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return "", err
		}
		return "", fmt.Errorf("gitref: mktree: %s", strings.TrimSpace(errb))
	}
	return strings.TrimSpace(out), nil
}

func (r *Repo) pushRefspec(ref, refspec, lease string) error {
	args := []string{"push", "--force-with-lease=" + ref + ":" + lease, r.remote(), refspec}
	_, errb, err := r.run("", args...)
	if err != nil {
		if errors.Is(err, ErrNoGit) {
			return err
		}
		if why := denied(errb); why != "" {
			return fmt.Errorf("%w: %s", ErrDenied, why)
		}
		return classify(errb, err)
	}
	return nil
}

// denied is the line in which a host refused the push for want of write access,
// "" when there is none. Git ends such an output with "unable to access" or
// "could not read from remote", the words it has for a dead network too.
func denied(stderr string) string {
	for _, line := range strings.Split(stderr, "\n") {
		line = strings.TrimSpace(line)
		s := strings.ToLower(line)
		// Only where the host or git speaks: a repository's own name may hold
		// any of these words, and git prints that beside a lost race.
		if !strings.HasPrefix(s, "remote:") && !strings.HasPrefix(s, "error:") && !strings.HasPrefix(s, "fatal:") {
			continue
		}
		for _, sign := range []string{"permission to ", "returned error: 403", "not allowed to push", "write access", "marked as read only"} {
			if strings.Contains(s, sign) {
				return strings.TrimSpace(strings.TrimPrefix(line, "remote:"))
			}
		}
	}
	return ""
}

// classify separates losing a race from having no network, because the two need
// opposite handling: a lost race means re-read and tell the user who was
// quicker, an unreachable remote means keep the write and send it later.
// Retrying a lost race would only lose again; discarding an unsent write would
// lose the ticket.
func classify(stderr string, err error) error {
	s := strings.ToLower(stderr)
	switch {
	case strings.Contains(s, "stale info"),
		strings.Contains(s, "non-fast-forward"),
		strings.Contains(s, "fetch first"),
		strings.Contains(s, "rejected"):
		return fmt.Errorf("%w: %s", ErrRaceLost, rejection(stderr))
	case strings.Contains(s, "not a git repository"),
		strings.Contains(s, "does not appear to be a git repository"),
		strings.Contains(s, "no such remote"):
		return fmt.Errorf("%w: %s", ErrNoRepo, firstLine(stderr))
	case strings.Contains(s, "could not resolve host"),
		strings.Contains(s, "could not read from remote"),
		strings.Contains(s, "unable to access"),
		strings.Contains(s, "connection"),
		strings.Contains(s, "network is unreachable"),
		strings.Contains(s, "timed out"),
		strings.Contains(s, "terminal prompts disabled"),
		strings.Contains(s, "authentication failed"):
		return fmt.Errorf("%w: %s", ErrOffline, firstLine(stderr))
	}
	if msg := firstLine(stderr); msg != "" {
		return fmt.Errorf("gitref: %s", msg)
	}
	return fmt.Errorf("gitref: %w", err)
}

// Refused is a push answered with ErrRaceLost on a ref nobody else had written:
// ErrRefused with what the server said.
func Refused(lost error) error {
	return fmt.Errorf("%w: %s", ErrRefused, strings.TrimPrefix(lost.Error(), ErrRaceLost.Error()+": "))
}

// rejection is why a push was refused: git's own line about the ref, then
// everything the server said. Which of a server's lines is the reason and which
// is progress cannot be told from outside, so none is picked. The first line of
// the output is neither, it names the remote ("To <url>").
func rejection(stderr string) string {
	status := ""
	var said []string
	for _, line := range strings.Split(stderr, "\n") {
		line = strings.TrimSpace(line)
		if s, ok := strings.CutPrefix(line, "remote:"); ok {
			if strings.ContainsFunc(s, unicode.IsLetter) {
				said = append(said, strings.TrimSpace(s))
			}
		} else if status == "" && strings.Contains(line, "rejected]") {
			status = strings.TrimSpace(strings.TrimPrefix(line, "!"))
		}
	}
	if status == "" {
		status = firstLine(stderr)
	}
	if len(said) == 0 {
		return status
	}
	return status + ": " + strings.Join(said, "; ")
}

func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
}

// Remotes lists the remote names this repository actually has, in git's own
// order. A directory that is not a repository, or one with no remotes at all,
// answers with nothing — the question "which remotes are there" has an empty
// answer in both cases, and the caller that needs to tell them apart asks
// Usable.
//
// It is a function on a directory rather than a method on Repo because the
// answer is what decides which remote a Repo should be built with in the first
// place.
func Remotes(dir string) []string {
	out, err := (&Repo{Dir: dir}).value("remote")
	if err != nil {
		return nil
	}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			names = append(names, line)
		}
	}
	return names
}

// BoardRemote returns the remote this one clone was told to use for its ticket
// refs, from git config jaira.remote, or "" when nothing was set.
//
// --local on purpose: the value has to belong to this clone and no other. A
// global git config would be the same mistake as the machine-wide setting it
// exists to correct, and worktrees share the clone's config, so every worktree
// of a checkout answers the same without anybody repeating themselves.
func BoardRemote(dir string) string {
	out, err := (&Repo{Dir: dir}).value("config", "--local", "--get", "jaira.remote")
	if err != nil {
		return ""
	}
	return out
}
