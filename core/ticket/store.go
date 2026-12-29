package ticket

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/BeMuCa/jaira/core/gitwt"
)

const (
	// DirName is the per-repo directory holding all jaira state.
	DirName = ".jaira"
	// TicketsSubdir holds one markdown file per ticket.
	TicketsSubdir = "tickets"
	// ArchiveSubdir holds tickets taken off the board. They are moved rather
	// than deleted: the whole point of the board is that you can still answer
	// what a task was for months later, and a deleted file on a private board
	// is not in git history to recover from.
	ArchiveSubdir = "archive"
	// SharedSubdir holds lanes deliberately published to teammates. Unlike
	// LanesSubdir it is committed: publishing a lane is an opt-in act through
	// the lane settings screen, not a side effect of sharing the board.
	SharedSubdir = "shared"
	// LogbookSubdir holds tickets whose work is finished and whose commit list
	// is final, grouped into dated folders by who took them off the board. A
	// folder under here is a readable record of one person's sweep — unlike
	// ArchiveSubdir, every ticket that lands here has already had its commits
	// stamped, because leaving the board is the point at which every commit
	// is finally known.
	LogbookSubdir = "logbook"
	// MilestonesSubdir holds one file per milestone, and names the folder a
	// filed milestone gets inside a logbook folder. It is spelled here rather
	// than taken from core/milestone because that package reads this one; the
	// constant there is defined from this one, so there is still one spelling.
	MilestonesSubdir = "milestones"
	// legacyLogbookSubdir is what the logbook was called before it was one.
	// Nothing writes here any more; Restore still reads it so a folder written
	// by an earlier build stays restorable.
	legacyLogbookSubdir = "sync"
	// SessionsSubdir and locksSubdir live under the user's home directory rather
	// than inside the repository, and stay out of it entirely. On a shared board
	// .jaira/ is committed, lanes/ included; only milestones/ is not (see
	// core/board.MilestonesIgnoreLine).
	SessionsSubdir = "sessions"
	locksSubdir    = "locks"

	// frontmatterProbe caps how much of a file is read when only the
	// frontmatter is needed. Listing the board reads every ticket, so reading
	// whole files would make startup scale with total prose rather than with
	// ticket count.
	frontmatterProbe = 16 << 10

	// A waiter gives up after lockTimeout without a sign of life at the lock, a
	// new holder or a renewal by the one there is, and after lockMaxWait in any
	// case. Forty writers on a busy Windows need over 10s, and one of them can
	// spend 5s in a single write (TJS93Y).
	lockTimeout = 5 * time.Second
	lockStale   = 30 * time.Second

	// lockGrace is how long a waiter watches a lock that looks dead before it
	// breaks it. After the laptop slept or the clock jumped, a living holder's
	// lock looks dead too, until its next renewal. lockLook is the most one look
	// counts: a waiter that slept beside the holder has not watched meanwhile.
	lockGrace = 3 * lockBeat
	lockLook  = lockBeat / 4

	// A holder renews its lock file every lockBeat, so that neither a waiter nor
	// breakStale takes one that is slow, or waits for a second lock inside this
	// one, for dead. After lockHold it stops: one that hangs loses the lock.
	lockBeat = time.Second
	lockHold = 5 * time.Minute

	// lockYield is how long a waiter waits before newcomers stand back for it,
	// and how long one stands back. lockMark is how long its mark counts, and
	// lockPoll caps the pause between two looks at the lock.
	lockYield = 100 * time.Millisecond
	lockMark  = time.Second
	lockPoll  = 64 * time.Millisecond
)

// lockMaxWait is a variable only for the test that freezes a waiter for longer.
var lockMaxWait = 60 * time.Second

var (
	// ErrNotFound means no ticket matched.
	ErrNotFound = errors.New("ticket: not found")
	// ErrNotLocked means RestoreFrom found the file and could not lock its ticket.
	ErrNotLocked = errors.New("ticket: not restored")
	// ErrAmbiguous means an ID prefix matched more than one ticket.
	ErrAmbiguous = errors.New("ticket: ambiguous id prefix")
	// ErrNoStore means no .jaira directory was found.
	ErrNoStore = errors.New("ticket: no .jaira directory found; run 'jaira init'")
)

// Store is the ticket directory for one repository.
type Store struct {
	// Root is the directory containing .jaira.
	Root string

	// tree is Root's place in the linked worktree a command runs in when that
	// worktree uses the main checkout's board (see Discover); empty otherwise. Git questions
	// about HEAD, the branch and the diff go to WorkTree, not Root.
	tree string

	// branch answers branchRoot once per store: it asks git, and logbook
	// readers call it many times per command. Nil where tree is empty.
	branch func() string

	// Actor is who this process writes as, recorded on every mutation as
	// updated-by. It is a field rather than a package-level value because a
	// process can hold two stores at once — the board switcher does — and it is
	// set by the caller that already knows the identity, so core/ticket does
	// not have to depend on core/identity. Empty records nothing.
	Actor string

	// Recorder is told about every ticket write, so a ticket can also travel
	// on a git ref of its own and reach someone who does not have the writer's
	// branch. It is an interface set by the caller for the same reason Actor
	// is a field: core/ticket must not know about git, refs or queues, and the
	// package that does (core/refsync) needs to read tickets. Nil records
	// nothing, which is the case for every board without a remote.
	Recorder WriteRecorder

	// Source supplies tickets this board can see but has no file for — a
	// ticket that is still travelling on its own git ref and has not been
	// pulled into work here.
	//
	// It is the mirror of Recorder, and it exists for the same reason: every
	// reader in this program goes through List and Load, and a reader that had
	// to remember to ask a second place would be a reader that silently shows
	// half the board. core/ticket stays unaware of git; the package that knows
	// (core/refsync) fills this in.
	Source TicketSource

	// cache, when EnableCache was called, remembers each ticket file's decoded
	// header between listings. A pointer, so a copied Store does not copy a mutex.
	cache *headerCache

	// rejected holds what the last List left out because it carries a
	// rejection. A pointer, so a copied Store does not copy a mutex.
	rejected *rejectedSet
}

type rejectedSet struct {
	mu sync.Mutex
	ts []*Ticket
}

// TicketSource hands over tickets that exist for this board without a file
// here.
type TicketSource interface {
	// Extra returns those tickets, skipping any id in have. The store marks
	// what it gets as RefOnly: a write to one goes onto its ref.
	Extra(have map[string]bool) ([]*Ticket, error)
}

// AheadSource is what a TicketSource implements when it can tell that a file
// here is older than the ticket's ref.
type AheadSource interface {
	// Ahead returns, keyed by id, the ticket the ref carries for each of files
	// whose ref was written after the file.
	Ahead(files []*Ticket) map[string]*Ticket
}

// WriteRecorder is told what a ticket now says, after the file has been written.
type WriteRecorder interface {
	// Record is handed the ticket's id and its complete bytes. It is called
	// after the local write has succeeded, so it must never be understood as
	// a veto: by the time it runs, the ticket on disk has already changed.
	Record(id string, content []byte) error

	// RecordFiled says the ticket has been filed away here — logged or
	// archived — and hands over its final bytes.
	//
	// Filing is deliberately not a deletion. The ticket file is at that moment
	// only in the filer's own branch, and until that branch is merged nobody
	// else can see the ticket at all: taking it off the shared channel too
	// would open a window, as long as a review takes, in which somebody
	// notices the same problem and writes it down a second time. So the final
	// state goes onto the channel and stays there until the ticket has
	// arrived somewhere everybody can see.
	RecordFiled(id string, content []byte) error

	// RecordDelete says the ticket is gone for good. Only 'jaira delete' does
	// this: deleting is an intention, not a stage of finishing.
	RecordDelete(id string) error
}

// ErrNotRecorded means the local write went through but the recorder did not
// take it — the ticket is correct on this machine and has not left it.
//
// It is a separate sentinel rather than a plain error because the two halves
// need opposite handling by the caller: the mutation must be reported as done
// (it is), while the failure to hand it on is worth a line to the user. A
// recorder that returns nothing but this is still a working board.
var ErrNotRecorded = errors.New("ticket: the write was not recorded for the remote")

func (s *Store) recordDelete(id string) error {
	if s.Recorder == nil {
		return nil
	}
	if err := s.Recorder.RecordDelete(id); err != nil {
		return fmt.Errorf("%w: %w", ErrNotRecorded, err)
	}
	return nil
}

// recordFiled reports a ticket filed away, with the bytes it ended up with.
func (s *Store) recordFiled(id, path string) error {
	if s.Recorder == nil {
		return nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNotRecorded, err)
	}
	if err := s.Recorder.RecordFiled(id, content); err != nil {
		return fmt.Errorf("%w: %w", ErrNotRecorded, err)
	}
	return nil
}

// ErrStale means a write here would go over something nobody has seen yet: a
// ticket deleted or taken off its ref, or a write waiting here that the ref has
// moved on without. An old ticket file alone is no reason: the write is made on
// the ref's state.
var ErrStale = errors.New("ticket: the state here is not the one to write on")

// ErrRejected means the ticket carries a rejection on its ref and is off every
// board, so a change to it would be one nobody sees.
var ErrRejected = errors.New("ticket: rejected, and off the board")

// ErrMoved means somebody wrote the ticket's ref between reading and writing it.
var ErrMoved = errors.New("ticket: somebody else wrote the ticket at the same moment")

// ErrLeftBehind means the ticket file on this board is a copy left behind
// beside the ticket's filed copy: the board does not show it, so a write to it
// would land where nobody looks and bring the card back. Removing the file is
// the way to clean it up; restoring the filed copy brings the ticket back.
var ErrLeftBehind = errors.New("ticket: this file is a copy left behind; the ticket is filed away")

// ErrChanged means the ticket is not in the state any more that a decision was
// made on. Nothing is written then.
var ErrChanged = errors.New("ticket: changed since it was read; look at it again")

// Unchanged asks whether a ticket still is what seen was, byte for byte. A
// decision made on seen asks it of the state under the lock: inside the change it
// gives Mutate, or handed to Delete.
func Unchanged(seen *Ticket) func(*Ticket) error {
	was := seen.doc.Bytes()
	return func(t *Ticket) error {
		if !bytes.Equal(t.doc.Bytes(), was) {
			return fmt.Errorf("%s: %w", Handle(t.ID), ErrChanged)
		}
		return nil
	}
}

// StillIn is Unchanged for a decision that only the ticket's lane was asked for.
func StillIn(lane string) func(*Ticket) error {
	return func(t *Ticket) error {
		if t.Status != lane {
			return fmt.Errorf("%s: %w (it is in %s now, not in %s)", Handle(t.ID), ErrChanged, t.Status, lane)
		}
		return nil
	}
}

// ask puts every check to t.
func ask(t *Ticket, still []func(*Ticket) error) error {
	for _, check := range still {
		if err := check(t); err != nil {
			return err
		}
	}
	return nil
}

// RefStore is what a Recorder implements when tickets live on refs. The ref is
// then what a write is made on, and a file here only a copy of it.
type RefStore interface {
	// Base is the ref's state of a ticket, which a write is made on. It is nil
	// when the file is: it holds something newer the ref never had, or the
	// board has no refs. file is nil where there is none. An error refuses the
	// write.
	Base(id string, file *Ticket) (*Ticket, error)
	// RecordRef is Record for a write made on the ref's state, whether or not
	// there is a file. ErrMoved when the ref is not where Base found it; nothing
	// is written then.
	RecordRef(id string, content []byte) error
	// Replacing is told that file gives way to the ref's state, and keeps what
	// only the file has. own is whether it had anything of its own; without, it
	// is a copy of a state the ref has or had.
	Replacing(file *Ticket) (own bool, err error)
}

// writeBase is the ref's state a write of the ticket has to be made on, nil when
// that is the file itself.
func (s *Store) writeBase(id string, file *Ticket) (*Ticket, error) {
	refs, ok := s.Recorder.(RefStore)
	if !ok {
		return nil, nil
	}
	t, err := refs.Base(id, file)
	if err != nil || t == nil {
		return nil, err
	}
	if file != nil {
		t.Path = file.Path
	}
	if r := t.Rejected; r.Kind != "" {
		return t, fmt.Errorf("%s: %w (%s by %s: %s)", Handle(id), ErrRejected, r.Kind, r.By, r.Why)
	}
	return t, nil
}

// hold locks a ticket and reads the state a write of it is made on: what the ref
// says, with no file here (RefOnly) or one that is a copy of it, as old as it may
// be (BehindRef), and else the file itself. file is the file here as it is, nil
// without one.
//
// Whatever changes a ticket or takes it off the board reads it here. Read before
// the lock, it could be a state somebody has written past, and what they wrote
// would be gone.
func (s *Store) hold(idOrPrefix string) (t, file *Ticket, unlock func(), err error) {
	var id string
	path, err := s.resolve(idOrPrefix)
	if err == nil {
		id = s.lockID(path)
	} else if x, ok := s.fromSource(idOrPrefix); ok && errors.Is(err, ErrNotFound) {
		id = x.ID
	} else {
		return nil, nil, nil, err
	}
	// The id the file declares. The one in a hand-given name can be a fragment
	// that matches another ticket.
	declared := id
	if path != "" {
		if d, err := s.idOf(path); err == nil && d != "" {
			declared = d
		}
	}
	release, err := s.LockTicket(id)
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() {
		if err != nil {
			release()
		}
	}()
	if path != "" {
		file, err = LoadFile(path)
	}
	if path == "" || errors.Is(err, fs.ErrNotExist) {
		// Pulled, filed or renamed here while this waited for the lock.
		ids, _, ierr := s.idIndex()
		if err = ierr; err != nil {
			return nil, nil, nil, err
		}
		if path = ids[declared]; path != "" {
			file, err = LoadFile(path)
		} else if _, ok := s.fromSource(declared); !ok {
			err = fmt.Errorf("%s: %w", Handle(declared), ErrNotFound)
		}
	}
	if err != nil {
		return nil, nil, nil, err
	}
	id = declared
	if file != nil {
		if err = s.LeftBehind(file); err != nil {
			return nil, nil, nil, err
		}
		id = file.ID
	}
	if t, err = s.writeBase(id, file); err != nil {
		return nil, nil, nil, err
	}
	switch {
	case t != nil:
		t.RefOnly, t.BehindRef = file == nil, file != nil
	case file != nil:
		t = file
	default:
		err = fmt.Errorf("%w: %s", ErrNotFound, idOrPrefix)
		return nil, nil, nil, err
	}
	return t, file, release, nil
}

// Writable is the state a write of the ticket would be made on now, or why there
// can be none. A caller that judges a ticket before it writes judges this.
func (s *Store) Writable(idOrPrefix string) (*Ticket, error) {
	t, _, unlock, err := s.hold(idOrPrefix)
	if err != nil {
		return nil, err
	}
	unlock()
	return t, nil
}

// LaneRecorder is what a Recorder implements when it wants to hear that a
// ticket changed lanes: t as it is now on disk, and the lane it came from. It
// is told after the write and cannot veto it.
type LaneRecorder interface {
	RecordLane(t *Ticket, from string)
}

func (s *Store) record(id string, content []byte) error {
	if s.Recorder == nil {
		return nil
	}
	if err := s.Recorder.Record(id, content); err != nil {
		return fmt.Errorf("%w: %w", ErrNotRecorded, err)
	}
	return nil
}

// Discover walks up from dir looking for an existing .jaira directory.
//
// A linked git worktree with no board of its own on the way up - its branch
// was cut before 'jaira share' put .jaira into git, or the board was never
// shared - uses the board of the repository's main checkout: the worktree is a
// second copy of that repository, and its tickets are on the main checkout's
// board. A worktree that has a board keeps its own. One whose .jaira came
// without its tickets directory, which git leaves out when it is empty, counts
// as having none: the main checkout holds the tickets.
//
// In a clone the same directory without tickets is the board itself. The
// missing directory is not made here, where it would turn a worktree into a
// board of its own by reading it: Paths does without, and a write makes it.
func Discover(dir string) (*Store, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	own, found := boardAbove(abs)
	if found && hasTickets(own) {
		return &Store{Root: own}, nil
	}
	if main := gitwt.MainCheckout(abs); main != "" {
		// Only a board inside the main checkout: one above the repository is
		// not this repository's board, and the worktree has no copy of its
		// place to ask git from.
		root, ok := boardAbove(main)
		inside, err := filepath.Rel(gitwt.Top(main), root)
		if ok && err == nil && inside != ".." && !strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
			// The worktree's own copy of root, not the directory the command
			// ran in: git reads paths relative to it, and board data counts as
			// board data only from where the board sits.
			rel, err := filepath.Rel(main, root)
			if err != nil {
				return nil, err
			}
			st := &Store{Root: root, tree: filepath.Join(abs, rel)}
			st.branch = sync.OnceValue(st.findBranchRoot)
			return st, nil
		}
	}
	if found {
		return &Store{Root: own}, nil
	}
	return nil, ErrNoStore
}

// MergeDriverName is the git merge driver identifier. It appears in both
// .gitattributes (committed, travels with a clone) and .git/config (local, does
// not), which is why registration has to happen on the machine.
const MergeDriverName = "jaira"

// Shared reports whether root holds the .jaira/.gitattributes that 'jaira
// share' writes and a clone brings along.
func Shared(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, DirName, ".gitattributes"))
	return err == nil && strings.Contains(string(b), "merge="+MergeDriverName)
}

// HasBoard reports whether dir itself holds a board: a tickets directory, or
// the mark of a shared board cloned without one. A directory merely named
// .jaira is not enough: the user's global config lives at ~/.jaira, lanes
// included, and matching on the name alone would make the home directory look
// like a board to anything run underneath it.
func HasBoard(dir string) bool {
	return hasTickets(dir) || Shared(dir)
}

func hasTickets(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, DirName, TicketsSubdir))
	return err == nil && fi.IsDir()
}

// WorkTree is the working tree git is asked about - its HEAD, its branch, its
// diff: the worktree a command runs in when Discover fell back to the main
// checkout's board, Root otherwise. Questions about the board itself - is
// .jaira tracked, ignored, where its files live - stay on Root.
func (s *Store) WorkTree() string {
	if s.tree != "" {
		return s.tree
	}
	return s.Root
}

// boardAbove is the nearest directory at or above abs that holds a board.
func boardAbove(abs string) (string, bool) {
	for {
		if HasBoard(abs) {
			return abs, true
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return "", false
		}
		abs = parent
	}
}

// At returns a store rooted at dir without requiring it to exist yet.
func At(dir string) (*Store, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	return &Store{Root: abs}, nil
}

func (s *Store) dir() string        { return filepath.Join(s.Root, DirName) }
func (s *Store) TicketsDir() string { return filepath.Join(s.dir(), TicketsSubdir) }

// ArchiveDir is where archived tickets live.
func (s *Store) ArchiveDir() string { return filepath.Join(s.dir(), ArchiveSubdir) }

// InArchive reports whether path is a file in a board's archive.
func InArchive(path string) bool {
	dir := filepath.Dir(path)
	return filepath.Base(dir) == ArchiveSubdir && filepath.Base(filepath.Dir(dir)) == DirName
}

// InLogbook reports whether path is a file in a day's folder of a board's
// logbook.
func InLogbook(path string) bool {
	dir := filepath.Dir(filepath.Dir(path))
	return filepath.Base(dir) == LogbookSubdir && filepath.Base(filepath.Dir(dir)) == DirName
}

// SharedDir is where lanes published to teammates live. Nothing creates this
// directory at init: an empty shared/ folder committed to every board that
// never publishes a lane would be its own kind of confusion.
func (s *Store) SharedDir() string { return filepath.Join(s.dir(), SharedSubdir) }

// LogbookDir is where tickets taken off the board with their commits stamped
// live, grouped into dated per-person folders.
func (s *Store) LogbookDir() string { return filepath.Join(s.branchRoot(), DirName, LogbookSubdir) }

// branchRoot is where board files that ride with a branch are written: the
// worktree a command runs in when that worktree carries .jaira in git, Root
// otherwise.
//
// A shared board's tickets travel on their refs, so its tickets directory is
// often empty and git leaves it out of a worktree; Discover then falls back to
// the main checkout's board, which keeps the tickets and the milestones. A
// logbook file is committed, though, and belongs on the branch the command runs
// on - written to the main checkout, the ticket's branch never carries it. A
// private board is excluded from git and leaves no .jaira in a worktree: there
// the logbook stays on Root, where it outlives the worktree. So does a board
// git ignores although a worktree still carries its .jaira - one made private
// with 'share --undo' and not yet removed from the index: a file written there
// never reaches the branch, and 'git worktree remove' deletes it.
func (s *Store) branchRoot() string {
	if s.branch == nil {
		return s.Root
	}
	return s.branch()
}

// InTree is the board whose files ride with the branch checked out where the
// command runs: s, or the copy of a shared board in a linked worktree that has no
// ticket file yet, where Discover answers with the main checkout's. A ticket file
// for a commit is written there. The caller attaches the refs.
func (s *Store) InTree() *Store {
	root := s.branchRoot()
	if root == s.Root {
		return s
	}
	return &Store{Root: root, Actor: s.Actor}
}

// IgnoreProbe names a file that need not exist, to ask git whether it ignores what
// is in a folder. Asked for the folder, with a slash at the end, git says yes for
// every blank line of a .gitignore that ends in CRLF, as Windows checks it out.
const IgnoreProbe = "jaira-ignore-probe"

func (s *Store) findBranchRoot() string {
	if fi, err := os.Stat(filepath.Join(s.tree, DirName)); err != nil || !fi.IsDir() {
		return s.Root
	}
	// check-ignore exits 1 when nothing ignores the path; 0 (ignored) and
	// every failure keep the file on Root, which outlives the worktree.
	// --no-index: a board still in the index is otherwise never reported,
	// although every new file written into it is ignored.
	// Asked for a file in the folder and not for the folder itself: see IgnoreProbe.
	err := exec.Command("git", "-C", s.tree, "check-ignore", "-q", "--no-index", DirName+"/"+LogbookSubdir+"/"+IgnoreProbe).Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return s.tree
	}
	return s.Root
}

// MilestonesDir is where the board's milestone files live.
func (s *Store) MilestonesDir() string { return filepath.Join(s.dir(), MilestonesSubdir) }

// Archive moves a ticket out of the board, returning its new path.
//
// The file is moved, never removed. Restoring is moving it back, which is why
// this returns the destination rather than swallowing it.
func (s *Store) Archive(id string) (string, error) {
	t, file, unlock, err := s.hold(id)
	if err != nil {
		return "", err
	}
	defer unlock()
	return s.archive(t, file)
}

// archive is Archive for a caller that holds the ticket's lock; t and file are
// as hold gives them.
func (s *Store) archive(t, file *Ticket) (string, error) {
	if err := os.MkdirAll(s.ArchiveDir(), 0o755); err != nil {
		return "", err
	}
	src, dst, err := s.archiveTarget(t)
	if err != nil {
		return "", err
	}
	return dst, s.fileAway(t, file, src, dst)
}

// fileAway puts t, as hold gave it, into dst and takes src off the board: the
// file itself where it is the ticket's newest state, the ref's state otherwise.
func (s *Store) fileAway(t, file *Ticket, src, dst string) error {
	if !t.RefOnly && !t.BehindRef {
		if err := os.Rename(src, dst); err != nil {
			return err
		}
		return s.recordFiled(t.ID, dst)
	}
	if t.BehindRef {
		if _, err := s.Recorder.(RefStore).Replacing(file); err != nil {
			return err
		}
	}
	if err := WriteAtomic(dst, t.doc.Bytes()); err != nil {
		return err
	}
	if t.BehindRef {
		if err := os.Remove(src); err != nil {
			return err
		}
	}
	return s.recordFiled(t.ID, dst)
}

// fileOf is the file t lies in and the name it is filed under. A link is
// followed: moving the link would orphan the file it points at. A ticket
// without a file gets the name its file would have.
func fileOf(t *Ticket) (src, name string) {
	if t.RefOnly {
		return "", Filename(t.ID, t.Title)
	}
	src, err := filepath.EvalSymlinks(t.Path)
	if err != nil {
		src = t.Path
	}
	return src, filepath.Base(src)
}

// archiveTarget is where Archive moves t, refusing a name the archive already
// holds.
func (s *Store) archiveTarget(t *Ticket) (src, dst string, err error) {
	src, name := fileOf(t)
	dst = filepath.Join(s.ArchiveDir(), name)
	if _, err := os.Stat(dst); err == nil {
		return "", "", fmt.Errorf("%s already exists in the archive", name)
	}
	return src, dst, nil
}

// Reject writes why nobody will do a ticket onto it and archives it, returning
// its new path. duplicateOf, when set, is the original's full id, resolved by
// the caller before anything is written; it makes the kind RejectDuplicate,
// names the original in FieldRejectedDuplicateOf and relates the ticket to it,
// marking FieldRejectedLinked when that link is new, so restore takes off only
// what the rejection put there.
//
// It archives through archive rather than a second move of its own: a rejected
// ticket lies where an archived one lies, and 'jaira restore' brings both back
// the same way. Whether the caller may reject at all is decided above this
// line, as it is for delete.
func (s *Store) Reject(id, kind, why, duplicateOf string, now time.Time) (path string, err error) {
	for range writeTries {
		if path, err = s.reject(id, kind, why, duplicateOf, now); !errors.Is(err, ErrMoved) {
			break
		}
	}
	return path, err
}

func (s *Store) reject(id, kind, why, duplicateOf string, now time.Time) (string, error) {
	// One lock over the write and the move: between two, a timeout or an
	// archive would leave a rejected ticket in tickets/, which no board lists.
	t, file, unlock, err := s.hold(id)
	if err != nil {
		return "", err
	}
	defer unlock()
	// archive refuses a name the archive already holds, and by then the
	// rejection would be written onto a ticket still on the board. Asked
	// first, the refusal leaves the ticket as it was.
	if _, _, err := s.archiveTarget(t); err != nil {
		return "", err
	}
	t, err = s.write(t, file, func(t *Ticket) error {
		return StampRejection(t, kind, why, s.Actor, duplicateOf, now)
	})
	if err != nil && !errors.Is(err, ErrNotRecorded) {
		return "", err
	}
	return s.archive(t, file)
}

// StampRejection writes the rejection fields onto t's document: kind, the
// one-line reason, who and when, and for a duplicate the original, which it
// also relates t to — marking FieldRejectedLinked when that link is new, so
// restore takes off only what the rejection put there.
//
// It is the one place a rejection is written, whether the ticket is a file
// here (Store.Reject) or lives only on its ref (refsync.Syncer.Reject): the two
// must leave the same fields, or 'jaira show' tells two stories about one no.
func StampRejection(t *Ticket, kind, why, by, duplicateOf string, now time.Time) error {
	// One line, however it was typed: the archive listing prints the reason
	// indented under its file, and a second line would read as an entry of
	// its own.
	//
	// The home directory is hidden here and not only in Mutate: a rejection on
	// the ref never passes the store.
	why = HideHomeIn(strings.Join(strings.Fields(why), " "))
	if duplicateOf != "" {
		kind = RejectDuplicate
	}
	if duplicateOf == t.ID {
		return fmt.Errorf("%s cannot be a duplicate of itself", Handle(t.ID))
	}
	d := t.Doc()
	for _, kv := range [][2]string{
		{FieldRejectedKind, kind},
		{FieldRejectedWhy, why},
		{FieldRejectedBy, by},
		{FieldRejectedAt, now.UTC().Format(time.RFC3339)},
	} {
		if err := d.SetScalar(kv[0], kv[1]); err != nil {
			return err
		}
	}
	if duplicateOf == "" {
		return nil
	}
	if err := d.SetScalar(FieldRejectedDuplicateOf, duplicateOf); err != nil {
		return err
	}
	if slices.Contains(t.Related, duplicateOf) {
		return nil
	}
	if err := d.SetScalar(FieldRejectedLinked, "true"); err != nil {
		return err
	}
	return d.SetList(FieldRelated, append(slices.Clone(t.Related), duplicateOf))
}

// Delete removes a ticket's file and returns the path it was at, "" for a
// ticket that had none here.
//
// The only irreversible operation in the store, and it exists because archiving
// is the wrong answer for a ticket that should never have been written: a
// mistyped create or a throwaway probe leaves a file that otherwise only 'rm'
// removes, and 'rm' means the caller has to know the file layout. Whether the
// caller is sure is decided above this line — the CLI asks for the handle typed
// back, and the board asks for it again.
//
// Symlinks are resolved for the same reason Archive resolves them: deleting the
// link alone would leave the ticket on disk but off the board. Both go, since a
// half-deleted ticket is worse than either outcome.
//
// still is asked about the ticket under its lock, and an error leaves it alone.
func (s *Store) Delete(id string, still ...func(*Ticket) error) (string, error) {
	t, file, unlock, err := s.hold(id)
	if err != nil {
		return "", err
	}
	defer unlock()
	if err := ask(t, still); err != nil {
		return "", err
	}
	if t.RefOnly {
		return "", s.recordDelete(t.ID)
	}
	if t.BehindRef { // still judged the ref's state; what only the file has is kept
		if _, err := s.Recorder.(RefStore).Replacing(file); err != nil {
			return "", err
		}
	}
	if err := RemoveFile(t.Path); err != nil {
		return "", err
	}
	return t.Path, s.recordDelete(t.ID)
}

// RemoveFile removes a ticket file: a symlink and what it points at.
func RemoveFile(path string) error {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		real = path
	}
	if err := os.Remove(real); err != nil {
		return err
	}
	if real != path {
		os.Remove(path)
	}
	return nil
}

// ReferencesTo lists the tickets that point at id, as "HANDLE (field)".
//
// Deleting something another ticket is blocked by leaves a dependency that can
// never clear, which 'jaira validate' reports as an error — so the CLI and the
// board refuse it rather than quietly breaking what they just cleaned up. 'follows'
// is reported the same way: it is not a validation error, but the chain it
// records is the answer to "why does this ticket exist", and that is the whole
// point of the board.
func (s *Store) ReferencesTo(id string) ([]string, error) {
	all, err := s.List()
	if err != nil {
		// A board with one unreadable ticket can still answer this question for
		// the rest, and refusing to delete because something unrelated is
		// damaged would be its own trap.
		if _, ok := err.(*PartialError); !ok {
			return nil, err
		}
	}
	// A rejected ticket that points at id still points at it.
	all = append(all, s.RejectedOffBoard()...)
	// A file is hand-editable, so a link may be the handle rather than the id.
	names := func(ref string) bool {
		tail := NormalizeIDPrefix(ref)
		return tail != "" && strings.HasSuffix(id, tail)
	}
	var out []string
	for _, o := range all {
		if o.ID == id {
			continue
		}
		if slices.ContainsFunc(o.BlockedBy, names) {
			out = append(out, Handle(o.ID)+" (blocked-by)")
		}
		if names(o.Follows) {
			out = append(out, Handle(o.ID)+" (follows)")
		}
	}
	return out, nil
}

// AfterDoneOpenError refuses filing a ticket whose after-done checklist still
// has open items: what was promised after acceptance is not yet kept.
type AfterDoneOpenError struct {
	Handle string
	Open   []string
}

func (e *AfterDoneOpenError) Error() string {
	return fmt.Sprintf("%s still owes %d after-done step(s): %s — tick each with 'jaira dod %s <n> --after-done --done', or hand it off with --superseded --proof \"<who has it now>\"",
		e.Handle, len(e.Open), strings.Join(e.Open, "; "), e.Handle)
}

// Logbook moves a ticket out of the board and into a dated logbook folder,
// returning its new path. Like Archive, the file is moved rather than deleted,
// and a name collision inside the destination folder is refused by name rather
// than silently overwritten — this only happens if the same ticket is logged
// into the same folder twice, which a caller should treat as a bug to look
// into, not a state to paper over. still is as for Delete.
func (s *Store) Logbook(id, folder string, still ...func(*Ticket) error) (string, error) {
	t, file, unlock, err := s.hold(id)
	if err != nil {
		return "", err
	}
	defer unlock()
	if err := ask(t, still); err != nil {
		return "", err
	}
	// Checked here, where every way off the board passes — logbook <id>,
	// logbook --all, a doorway lane, a lane cap — so none of them can file
	// away a ticket that still owes something after acceptance.
	if owes := t.AfterDoneRefusal(); owes != nil {
		return "", owes
	}
	dir := filepath.Join(s.LogbookDir(), filepath.Base(folder))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	src, name := fileOf(t)
	dst := filepath.Join(dir, name)
	if _, err := os.Stat(dst); err == nil {
		return "", fmt.Errorf("%s already exists in %s", name, filepath.Join(LogbookSubdir, filepath.Base(folder)))
	}
	return dst, s.fileAway(t, file, src, dst)
}

// LogbookMilestone moves a milestone's file off the board and into a dated
// logbook folder, returning its new path. The counterpart of Logbook, minus
// the refs: a milestone's ref deliberately stays up carrying its status, so
// nothing is recorded here.
//
// It lands in a milestones/ subfolder rather than beside the tickets because a
// milestone's name is chosen freely and could be spelled like a ticket file.
// Restore has to know from where it found a file where the file belongs, and a
// folder says that without guessing at names.
func (s *Store) LogbookMilestone(file, folder string) (string, error) {
	src := filepath.Join(s.MilestonesDir(), filepath.Base(file))
	if _, err := os.Stat(src); err != nil {
		return "", err
	}
	dir := filepath.Join(s.LogbookDir(), filepath.Base(folder), MilestonesSubdir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(src); err == nil {
		src = real
	}
	dst := filepath.Join(dir, filepath.Base(src))
	if _, err := os.Stat(dst); err == nil {
		return "", fmt.Errorf("%s already exists in %s", filepath.Base(dst),
			filepath.Join(LogbookSubdir, filepath.Base(folder), MilestonesSubdir))
	}
	if err := os.Rename(src, dst); err != nil {
		return "", err
	}
	return dst, nil
}

// logbookFolders lists the per-person dated folders of the logbook as full
// paths, in deterministic order — those under LogbookDir and, after them,
// those under the name the logbook used to have, so a folder written by an
// earlier build is still found.
func (s *Store) logbookFolders() ([]string, error) {
	var out []string
	for _, sub := range []string{LogbookSubdir, legacyLogbookSubdir} {
		root := filepath.Join(s.branchRoot(), DirName, sub)
		entries, err := os.ReadDir(root)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		var names []string
		for _, e := range entries {
			if e.IsDir() {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			out = append(out, filepath.Join(root, n))
		}
	}
	return out, nil
}

// FiledMilestone reports whether a milestone lies filed in the logbook, and
// where, as a path relative to the repository root, and under which file name
// — the one 'jaira restore' takes. match is asked the base
// name of every file there, without .md, because what a file is called is the
// caller's to read: this package does not know that a milestone file may carry
// an ID.
//
// It looks in every folder Restore looks in — including the one the logbook
// was called before it was one — because a milestone Restore can still bring
// back is one the commands that need it on the board should point at restore
// for. A hand-rolled walk over LogbookDir alone misses that older folder and
// answers "no such milestone" for it.
func (s *Store) FiledMilestone(match func(base string) bool) (where, file string, ok bool) {
	folders, err := s.logbookFolders()
	if err != nil {
		return "", "", false
	}
	for _, folder := range folders {
		dir := filepath.Join(folder, MilestonesSubdir)
		file := milestoneFileIn(dir, match)
		if file == "" {
			continue
		}
		if rel, err := filepath.Rel(s.branchRoot(), dir); err == nil {
			return rel, file, true
		}
		return dir, file, true
	}
	return "", "", false
}

// milestoneFileIn is the first file in dir whose base name match accepts, or "".
func milestoneFileIn(dir string, match func(base string) bool) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if base, ok := strings.CutSuffix(e.Name(), ".md"); ok && !e.IsDir() && match(base) {
			return e.Name()
		}
	}
	return ""
}

// LogbookFolderDay reads the day a logbook folder was filed on off its name,
// <initials>-<yyyymmdd>, and reports false for a name that does not end in one.
func LogbookFolderDay(name string, loc *time.Location) (time.Time, bool) {
	i := strings.LastIndex(name, "-")
	if i < 0 {
		return time.Time{}, false
	}
	day, err := time.ParseInLocation("20060102", name[i+1:], loc)
	if err != nil {
		return time.Time{}, false
	}
	return day, true
}

// LogbookWindowStart is the first day a logbook window of days days reaches
// back to: midnight, days days before now. A folder dated that day or later is
// inside the window. Whole days, because a folder carries a day and nothing
// finer; time.Date rather than Add, because across a DST change a day is not
// 24 hours. 'jaira logbook' and the board cut at the same place through this.
func LogbookWindowStart(now time.Time, days int) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day()-days, 0, 0, 0, 0, now.Location())
}

// Logged is a ticket lying in the logbook, with the day its folder was filed.
type Logged struct {
	Ticket *Ticket
	Day    time.Time
}

// LoggedSince reads the tickets filed into the logbook within the last days
// days, newest first: by the folder's day, then by the ticket's own
// updated_at, then by id so the order never flickers between reloads. Zero
// days reads nothing.
//
// Only folders whose name ends in a date are read. The listing in
// 'jaira logbook' keeps an undated folder because it is the one place that
// names every file; the board shows what recently left it, and a folder with
// no day has no "recently". Filed milestones, one level deeper, are not
// tickets and are not read. A file that does not parse is skipped rather than
// reported — the board's warnings are about the board, and this is history.
//
// A ticket is listed once however many files hold it: the web board keys its
// cards by id and draws nothing on a repeat. The file shown is the one
// FiledAwayIDs picks, so card and ticket panel agree — unless that one lies
// outside the window or does not parse: an older copy beats a lost ticket.
func (s *Store) LoggedSince(now time.Time, days int) []Logged {
	if days <= 0 {
		return nil
	}
	folders, err := s.logbookFolders()
	if err != nil {
		return nil
	}
	start := LogbookWindowStart(now, days)
	var out []Logged
	at := map[string]int{} // ticket id to its index in out
	for _, folder := range folders {
		day, ok := LogbookFolderDay(filepath.Base(folder), now.Location())
		if !ok || day.Before(start) {
			continue
		}
		entries, err := os.ReadDir(folder)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			t, err := s.loadHeader(filepath.Join(folder, e.Name()))
			if err != nil {
				continue
			}
			// Same order as FiledAwayIDs: the later file wins, except that one
			// named otherwise never replaces one named for the id.
			if i, ok := at[t.ID]; !ok {
				at[t.ID] = len(out)
				out = append(out, Logged{Ticket: t, Day: day})
			} else if IDFromFilename(e.Name()) == t.ID || IDFromFilename(filepath.Base(out[i].Ticket.Path)) != t.ID {
				out[i] = Logged{Ticket: t, Day: day}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if !a.Day.Equal(b.Day) {
			return a.Day.After(b.Day)
		}
		if !a.Ticket.UpdatedAt.Equal(b.Ticket.UpdatedAt) {
			return a.Ticket.UpdatedAt.After(b.Ticket.UpdatedAt)
		}
		return a.Ticket.ID < b.Ticket.ID
	})
	return out
}

// LoggedPerDay counts the logbook's tickets by the day of their folder, for
// the days days ending today: out[days-1] is today, out[0] the oldest. The
// folder name carries the date — <initials>-<yyyymmdd> — so no ticket is
// read, and a folder whose name does not end in a date is skipped. A folder
// under the logbook's old name counts too, the same way Restore finds it.
func (s *Store) LoggedPerDay(now time.Time, days int) []int {
	out := make([]int, days)
	folders, err := s.logbookFolders()
	if err != nil {
		return out
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for _, folder := range folders {
		day, ok := LogbookFolderDay(filepath.Base(folder), now.Location())
		if !ok {
			continue
		}
		// Rounded, not truncated: across a DST change two midnights are 23 or
		// 25 hours apart, and truncation would put that day off by one.
		ago := int(math.Round(today.Sub(day).Hours() / 24))
		if ago < 0 || ago >= days {
			continue
		}
		entries, err := os.ReadDir(folder)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				out[days-1-ago]++
			}
		}
	}
	return out
}

// Restore moves an archived or logged ticket back onto the board, resolving
// name from the bare filename in either case — never from a caller-supplied
// path, so a name built to escape the store (e.g. "../../etc/passwd") cannot
// walk it anywhere but back into TicketsDir.
func (s *Store) Restore(name string) (string, error) {
	_, dst, err := s.RestoreFrom(name)
	return dst, err
}

// RestoreFrom is Restore that also says where the file came from, so a caller
// whose next step fails can put it back there.
func (s *Store) RestoreFrom(name string) (src, dst string, err error) {
	base := filepath.Base(name)
	home := s.TicketsDir()

	if _, err := os.Stat(filepath.Join(s.ArchiveDir(), base)); err == nil {
		src = filepath.Join(s.ArchiveDir(), base)
	}

	folders, err := s.logbookFolders()
	if err != nil {
		return "", "", err
	}
	// A file is looked for in the folder itself and in its milestones/
	// subfolder, and where it was found is where it goes back to: a milestone
	// belongs in .jaira/milestones/, never among the tickets.
	var logMatches, logDirs []string
	for _, folder := range folders {
		for _, dir := range []string{folder, filepath.Join(folder, MilestonesSubdir)} {
			if _, err := os.Stat(filepath.Join(dir, base)); err == nil {
				logMatches = append(logMatches, folder)
				logDirs = append(logDirs, dir)
			}
		}
	}
	names := make([]string, 0, len(logMatches))
	for _, m := range logMatches {
		names = append(names, filepath.Base(m))
	}

	switch {
	case src != "" && len(logMatches) > 0:
		return "", "", fmt.Errorf("%s is in both the archive and %s — remove one before restoring", base, strings.Join(names, ", "))
	case len(logMatches) > 1:
		return "", "", fmt.Errorf("%s is in more than one logbook folder (%s) — remove one before restoring", base, strings.Join(names, ", "))
	case len(logMatches) == 1:
		src = logDirs[0]
		if filepath.Base(src) == MilestonesSubdir {
			home = s.MilestonesDir()
		}
		src = filepath.Join(src, base)
	case src == "":
		return "", "", fmt.Errorf("%s is not in the archive or in .jaira/logbook/", base)
	}

	// A milestone is under a lock of its own, which the caller holds.
	id := ""
	if home == s.TicketsDir() {
		id = s.lockID(src)
		unlock, err := s.LockTicket(id)
		if err != nil {
			return "", "", fmt.Errorf("%w: %w", ErrNotLocked, err)
		}
		defer unlock()
	}

	if err := os.MkdirAll(home, 0o755); err != nil {
		return "", "", err
	}
	dst = filepath.Join(home, base)
	if _, err := os.Stat(dst); err == nil {
		return "", "", fmt.Errorf("%s is already on the board", base)
	}
	unrejected, err := unreject(src)
	if err != nil {
		return "", "", err
	}
	if err := os.Rename(src, dst); err != nil {
		return "", "", err
	}
	if unrejected && id != "" {
		// The ticket is back either way: a write that fails here is made up for by
		// the next one, which starts from this file.
		_ = s.unrejectRef(id)
	}
	return src, dst, nil
}

// unrejectRef takes the rejection off the ticket's ref, which else goes on saying
// that nobody will do it. It is done on what the ref says now: somebody may have
// taken the ticket up again and written on since. The caller holds the ticket's lock.
func (s *Store) unrejectRef(id string) error {
	refs, ok := s.Recorder.(RefStore)
	if !ok {
		return nil
	}
	t, err := s.writeBase(id, nil)
	if !errors.Is(err, ErrRejected) {
		return err
	}
	if changed, err := Unreject(t.doc); err != nil || !changed {
		return err
	}
	return refs.RecordRef(id, t.doc.Bytes())
}

// RestoresMilestone reports whether RestoreFrom would bring name back as a
// milestone: it lies in a logbook folder's milestones/ subfolder. The restore
// command asks before the move, so a milestone it must refuse never leaves the
// logbook.
func (s *Store) RestoresMilestone(name string) bool {
	folders, err := s.logbookFolders()
	if err != nil {
		return false
	}
	for _, folder := range folders {
		if _, err := os.Stat(filepath.Join(folder, MilestonesSubdir, filepath.Base(name))); err == nil {
			return true
		}
	}
	return false
}

// unreject takes a rejection off a file about to go back on the board: a
// ticket somebody restored is a ticket somebody wants after all, and a
// rejection left on it would say the opposite. The link a duplicate rejection
// added to related goes with it; one that was there before the rejection
// stays. A file that carries none is left byte for byte as it is, and changed is
// false.
func unreject(path string) (changed bool, err error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	d, err := ParseDoc(raw)
	if err != nil {
		// Not a ticket this code can rewrite; restoring it as it is beats
		// refusing to restore it at all.
		return false, nil
	}
	changed, err = Unreject(d)
	if err != nil || !changed {
		return false, err
	}
	return true, WriteAtomic(path, d.Bytes())
}

// Unreject takes the rejection off a ticket document — every rejected-* field,
// and the related link a duplicate rejection added — and reports whether there
// was one. Restore uses it on a file, and a pull of a ticket rejected on its
// ref uses it on the ref's bytes, so the two take off exactly the same thing.
func Unreject(d *Doc) (bool, error) {
	changed := false
	orig, _, _ := d.Scalar(FieldRejectedDuplicateOf)
	if linked, _, _ := d.Scalar(FieldRejectedLinked); orig != "" && linked == "true" {
		related, err := d.List(FieldRelated)
		if err != nil {
			return false, err
		}
		if i := slices.Index(related, orig); i >= 0 {
			if err := d.SetList(FieldRelated, slices.Delete(related, i, i+1)); err != nil {
				return false, err
			}
			changed = true
		}
	}
	for _, key := range RejectedFields {
		if d.Has(key) {
			if err := d.Remove(key); err != nil {
				return false, err
			}
			changed = true
		}
	}
	return changed, nil
}

// SessionsDir is where this working tree's session state lives, outside the repo.
func (s *Store) SessionsDir() string { return filepath.Join(s.stateDir(), SessionsSubdir) }
func (s *Store) locksDir() string    { return filepath.Join(s.stateDir(), locksSubdir) }

// StateDir is the per-working-tree directory this store's session and lock
// state lives under, exported so callers outside the package (the version
// stamp, in particular) can address it too.
func (s *Store) StateDir() string { return s.stateDir() }

// stateDir is a per-working-tree directory under the user's home.
//
// Keyed by working tree rather than by repository: two clones of the same project
// are two separate sets of in-flight work, and a session focused on one has
// nothing to say about the other. The key is the resolved path: under two
// spellings one tree had two outboxes, and a write refused in the one went out
// from the other, over the write that had won.
func (s *Store) stateDir() string {
	home, ok := s.stateHome()
	if !ok {
		return home
	}
	return filepath.Join(home, "state", stateKey(s.RealRoot()))
}

// RealRoot is Root with its symlinks resolved: the one name a working tree has
// however it was entered. A tree that cannot be resolved, because it has been
// removed, keeps the name it is known by.
func (s *Store) RealRoot() string {
	if real, err := filepath.EvalSymlinks(s.Root); err == nil {
		return real
	}
	return s.Root
}

// OldStateDir is where an older build kept this tree's state when it was entered
// through a symlink: that build keyed the directory by the path as spelled. It is
// "" when Root is spelled without one. outbox.Adopt takes over what lies there.
func (s *Store) OldStateDir() string {
	home, ok := s.stateHome()
	if !ok || s.RealRoot() == s.Root {
		return ""
	}
	return filepath.Join(home, "state", stateKey(s.Root))
}

// RepoStateDir is the state directory every working tree of one clone shares,
// for state that belongs to the repository rather than to one checkout.
//
// The background jobs' stamps live here and the per-tree state does not. When
// a snapshot last ran is a fact about the board, not about the checkout that
// happened to trigger it: keyed per tree, every new git worktree started its
// own clock at zero and took a full snapshot on its first command, which is how
// a three-day backup turned into a commit every twenty minutes.
//
// Falls back to the per-tree directory when git cannot answer — a board outside
// a repository has one working tree anyway, so there the two are the same
// directory.
func (s *Store) RepoStateDir() string {
	home, ok := s.stateHome()
	if !ok {
		return home
	}
	common := s.CommonGitDir()
	if common == "" {
		return s.stateDir()
	}
	return filepath.Join(home, "repo", stateKey(common))
}

// CommonGitDir is CommonGitDir for this store's root, asked of git until it
// has answered once when EnableCache was called.
func (s *Store) CommonGitDir() string {
	if s.cache == nil {
		return CommonGitDir(s.Root)
	}
	s.cache.mu.Lock()
	defer s.cache.mu.Unlock()
	if s.cache.common == "" {
		s.cache.common = CommonGitDir(s.Root)
	}
	return s.cache.common
}

// CommonGitDir is the .git directory every working tree of one clone shares, as
// an absolute path, or "" when this is not a repository or git is missing.
//
// Asked of git rather than read off the disk: a worktree's .git is a file
// pointing into the main checkout, a submodule's is somewhere else again, and
// reimplementing that resolution here would be a second, quietly divergent
// answer to a question git already answers in one call.
//
// Shelled out from this package rather than through core/gitrepo, which
// already imports this one.
func CommonGitDir(root string) string {
	if _, err := exec.LookPath("git"); err != nil {
		return ""
	}
	out, err := exec.Command("git", "-C", root, "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	if err != nil {
		return ""
	}
	// git before 2.31 prints an unknown --path-format back instead of the
	// directory; only an absolute path is an answer.
	dir := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	if dir == "" || !filepath.IsAbs(filepath.FromSlash(dir)) {
		return ""
	}
	return filepath.Clean(dir)
}

// stateHome is the directory both the per-tree and the per-repository state
// live under. ok is false when there is no home directory to write to, and home
// is then the in-repo fallback to use as it stands.
func (s *Store) stateHome() (home string, ok bool) {
	if h := os.Getenv("JAIRA_HOME"); h != "" {
		return h, true
	}
	h, err := os.UserHomeDir()
	if err != nil {
		// No home directory to write to; fall back inside the repo so the
		// tool still works, accepting the untracked directory.
		return filepath.Join(s.dir(), "state"), false
	}
	return filepath.Join(h, DirName), true
}

// UserDir is jaira's per-user directory, $JAIRA_HOME or ~/.jaira. ok is false
// without a home directory; what must stay on this machine has no place then.
func (s *Store) UserDir() (dir string, ok bool) {
	dir, ok = s.stateHome()
	if !ok {
		return "", false
	}
	return dir, true
}

// stateKey names a directory after a path: readable enough to recognise, hashed
// enough that two paths never collide.
//
// The name comes from the path's last segment, except when that segment is
// ".git" — a repository's common dir ends there, and a directory whose name
// starts with a dot is one 'ls' hides from whoever goes looking for it. The
// checkout's own name is both visible and the one a person would recognise.
func stateKey(path string) string {
	sum := sha256.Sum256([]byte(path))
	name := filepath.Base(path)
	if name == ".git" {
		if parent := filepath.Base(filepath.Dir(path)); parent != "" && parent != "." && parent != string(filepath.Separator) {
			name = parent
		}
	}
	return name + "-" + hex.EncodeToString(sum[:4])
}

// Init creates the store layout. Safe to run repeatedly.
func (s *Store) Init() (created bool, err error) {
	if _, err := os.Stat(s.dir()); err == nil {
		created = false
	} else {
		created = true
	}
	for _, d := range []string{s.TicketsDir(), s.SessionsDir(), s.locksDir()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return created, err
		}
	}

	return created, nil
}

// Paths lists ticket files in deterministic order. ULID filenames sort
// lexicographically by creation time, so this is chronological for free. A
// shared board without a tickets directory has none (see HasBoard).
func (s *Store) Paths() ([]string, error) {
	entries, err := os.ReadDir(s.TicketsDir())
	if err != nil {
		if os.IsNotExist(err) {
			if Shared(s.Root) {
				return nil, nil
			}
			return nil, ErrNoStore
		}
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		out = append(out, filepath.Join(s.TicketsDir(), e.Name()))
	}
	sort.Strings(out)
	return out, nil
}

// List loads every ticket, reading only as much of each file as the frontmatter
// requires.
func (s *Store) List() ([]*Ticket, error) { return s.ListFrom(s.Source) }

// ListFrom is List with src in place of Source: the board lists from a state of
// the refs it has read already, while a write in the same process still asks
// Source for the newest one.
func (s *Store) ListFrom(src TicketSource) ([]*Ticket, error) {
	paths, err := s.Paths()
	if err != nil {
		return nil, err
	}
	out := make([]*Ticket, 0, len(paths))
	var problems []string
	for _, p := range paths {
		t, err := s.loadHeader(p)
		if err != nil {
			// One malformed ticket must not blank the whole board. Collect and
			// report, but keep rendering everything else.
			problems = append(problems, fmt.Sprintf("%s: %v", filepath.Base(p), err))
			continue
		}
		out = append(out, t)
	}
	// Duplicate ids are found by the id index, so build it here to surface them
	// alongside unreadable files.
	if _, dupes, err := s.idIndex(); err == nil {
		problems = append(problems, dupes...)
	}
	dupes, leftovers := s.offBoardDuplicates(out)
	problems = append(problems, dupes...)
	out = slices.DeleteFunc(out, func(t *Ticket) bool { return leftovers[t.Path] })
	newest(src, out)
	// And then whatever the board can see without having a file for it. Added
	// here rather than by each caller: list, next, the board and the task
	// mirror all read through this one function, and a caller that forgot would
	// show half the board.
	have := make(map[string]bool, len(out))
	for _, t := range out {
		have[t.ID] = true
	}
	out = append(out, extra(src, have)...)
	// A rejected ticket is off every board, wherever its bytes are. One
	// rejected while it lived only on its ref stays there, rejection and all:
	// no branch carries its file to an archive. A file here that carries a
	// rejection — pulled in before the ticket was rejected on its ref, or
	// brought up to that ref since — is a leftover, not a card to work on.
	// Load and show still find both.
	var rejected []*Ticket
	out = slices.DeleteFunc(out, func(t *Ticket) bool {
		if t.Rejected.Kind == "" {
			return false
		}
		rejected = append(rejected, t)
		return true
	})
	if s.rejected == nil {
		s.rejected = &rejectedSet{}
	}
	s.rejected.mu.Lock()
	s.rejected.ts = rejected
	s.rejected.mu.Unlock()
	if len(problems) > 0 {
		return out, &PartialError{Problems: problems}
	}
	return out, nil
}

// offBoardDuplicates reports a ticket that is on the board here and also filed
// away — in the logbook or the archive — at the same time.
//
// It happens without anybody doing anything wrong: one clone logs a finished
// ticket while another still has it under tickets/, and the merge of those two
// branches is a rename on one side and a modification on the other, which git
// resolves by keeping both paths. The ticket then lives twice, closed and open.
//
// The existing duplicate check cannot see this, because it compares ids only
// within tickets/. Nothing here moves a file: which of the two copies is right
// is a question for the person, and a tool that guessed would sometimes reopen
// finished work.
//
// One case needs no person: a board copy no newer than the filed one is a copy
// left behind — pulled into this checkout before the ticket was filed
// elsewhere, then the filing arrived with a merge (8PSE04). Those come back as
// leftovers, keyed by path and unreported, for the caller to leave off the
// board; only a board copy written after the filing is a question. Each board
// file is judged by itself: one behind any filing of its ticket is left
// behind, whatever other copies there are.
func (s *Store) offBoardDuplicates(onBoard []*Ticket) (problems []string, leftovers map[string]bool) {
	if len(onBoard) == 0 {
		return nil, nil
	}
	filed := s.filedCopies()
	for _, t := range onBoard {
		if t.RefOnly || len(filed[t.ID]) == 0 {
			continue // no file here, or nothing filed: there is nothing to be a duplicate of
		}
		if slices.ContainsFunc(filed[t.ID], func(f string) bool { return leftBehind(t, f) }) {
			if leftovers == nil {
				leftovers = map[string]bool{}
			}
			leftovers[t.Path] = true
			continue
		}
		for _, f := range filed[t.ID] {
			problems = append(problems, fmt.Sprintf(
				"%s is on the board as %s and also filed away in %s — one of the two has to go, and only you can say which",
				Handle(t.ID), filepath.Base(t.Path), filedPlace(f)))
		}
	}
	sort.Strings(problems)
	return problems, leftovers
}

// filedPlace names a filed ticket file by its last three path elements —
// logbook/<folder>/<file> or .jaira/archive/<file> — as the warnings say it.
func filedPlace(f string) string {
	return filepath.Join(filepath.Base(filepath.Dir(filepath.Dir(f))), filepath.Base(filepath.Dir(f)), filepath.Base(f))
}

// filedCopies maps each ticket id filed away here to every file holding it —
// a ticket can be filed more than once, and each filing counts.
func (s *Store) filedCopies() map[string][]string {
	out := map[string][]string{}
	for _, dir := range s.filedAwayDirs() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			if id := IDFromFilename(e.Name()); id != "" {
				out[id] = append(out[id], filepath.Join(dir, e.Name()))
			}
		}
	}
	return out
}

// LeftBehind refuses t, read from the board with Load, when its file is a copy
// left behind beside its filed copy (ErrLeftBehind), and is nil otherwise.
// Every write meets it; a command that judges a ticket's
// lane before it writes asks it first, or it judges a copy the board does not
// show.
func (s *Store) LeftBehind(t *Ticket) error {
	filed, ok := s.leftBehindAt(t)
	if !ok {
		return nil
	}
	// Removing the copy is a plain rm, not 'jaira delete': that also takes
	// the ticket's ref down, which a filed ticket keeps until it lands.
	return fmt.Errorf("%s: %w in %s — remove %s by hand; to work on the ticket again, then 'jaira restore %s'",
		Handle(t.ID), ErrLeftBehind, filepath.Dir(filedPlace(filed)), t.Path, filepath.Base(filed))
}

// leftBehindAt reports the filed copy t's board file is left behind, if it is
// one: List leaves such a file off the board, show reads the filed copy, and
// a write to it is refused.
func (s *Store) leftBehindAt(t *Ticket) (string, bool) {
	if t == nil || t.RefOnly || t.BehindRef || t.Path == "" {
		return "", false
	}
	for _, f := range s.filedCopies()[t.ID] {
		if leftBehind(t, f) {
			return f, true
		}
	}
	return "", false
}

// leftBehind reports whether the board file board was read from is a stale
// copy of the ticket filed away at filed: its updated-at is earlier, or the
// same with the same bytes (line endings aside) or with bytes the filed file held earlier in
// git — a commit can change a filed ticket without restamping it, as PWAF22's
// did. A missing stamp on either side proves nothing, and nothing is decided
// then.
func leftBehind(board *Ticket, filed string) bool {
	f, err := LoadHeader(filed)
	if err != nil {
		return false
	}
	if board.UpdatedAt.IsZero() || f.UpdatedAt.IsZero() {
		return false
	}
	if !board.UpdatedAt.Equal(f.UpdatedAt) {
		return board.UpdatedAt.Before(f.UpdatedAt)
	}
	braw, err := os.ReadFile(board.Path)
	if err != nil {
		return false
	}
	fraw, err := os.ReadFile(filed)
	if err != nil {
		return false
	}
	lf := bytes.ReplaceAll(braw, []byte("\r\n"), []byte("\n"))
	if bytes.Equal(lf, bytes.ReplaceAll(fraw, []byte("\r\n"), []byte("\n"))) {
		return true
	}
	b32, f32 := sha256.Sum256(braw), sha256.Sum256(fraw)
	key := filed + "\x00" + string(b32[:]) + string(f32[:])
	if v, ok := heldCache.Load(key); ok {
		return v.(bool)
	}
	v := heldBefore(filed, lf) || (len(lf) != len(braw) && heldBefore(filed, braw))
	heldCache.Store(key, v)
	return v
}

// heldCache remembers heldBefore's answer per filed path and pair of contents:
// List runs on the board's two-second refresh, and asking git twice per tied
// copy on every refresh is a cost nobody sees the reason for.
var heldCache sync.Map

// heldBefore reports whether content is a state the committed file at path
// has held, following it across the rename that filed it. False when git
// cannot answer.
func heldBefore(path string, content []byte) bool {
	dir := filepath.Dir(path)
	hash := exec.Command("git", "-C", dir, "hash-object", "--stdin")
	hash.Stdin = bytes.NewReader(content)
	out, err := hash.Output()
	want := strings.TrimSpace(string(out))
	if err != nil || want == "" {
		return false
	}
	out, err = exec.Command("git", "-C", dir, "log", "--follow", "--format=", "--raw", "--no-abbrev", "--", filepath.Base(path)).Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		if slices.Contains(strings.Fields(line), want) {
			return true
		}
	}
	return false
}

// RejectedOffBoard returns the rejected tickets the last List left off the
// board — rejected on their ref, or a file here that carries a rejection.
//
// Off the board is not out of existence. A ticket blocked by one of them, or
// pointing at it, still names a ticket that is there: whoever asks "does this
// id exist" — the link index, a delete's reference check — reads these beside
// the board, as it reads the filed-away ones.
func (s *Store) RejectedOffBoard() []*Ticket {
	if s.rejected == nil {
		return nil
	}
	s.rejected.mu.Lock()
	defer s.rejected.mu.Unlock()
	return slices.Clone(s.rejected.ts)
}

// FiledAwayIDs maps the ids of tickets filed away here — logged or archived —
// to the file that holds them.
//
// Exported because two questions need it and neither belongs in this package:
// whether a ticket is on the board and filed away at once, and whether a
// finished ticket has arrived anywhere everybody can see it.
func (s *Store) FiledAwayIDs() map[string]string {
	out := map[string]string{}
	for id, paths := range s.filedCopies() {
		out[id] = paths[len(paths)-1]
	}
	return out
}

// filedAwayDirs are the directories a ticket lands in when it leaves the board.
func (s *Store) filedAwayDirs() []string {
	dirs := []string{s.ArchiveDir()}
	if folders, err := s.logbookFolders(); err == nil {
		dirs = append(dirs, folders...)
	}
	return dirs
}

// PartialError reports tickets that could not be read while others succeeded.
// What says what happened to them where that is not reading — a sweep into
// the logbook leaves tickets on the board for reasons of its own; empty means
// "could not be read".
type PartialError struct {
	Problems []string
	What     string
}

func (e *PartialError) Error() string {
	what := e.What
	if what == "" {
		what = "could not be read"
	}
	return fmt.Sprintf("%d ticket(s) %s: %s", len(e.Problems), what, strings.Join(e.Problems, "; "))
}

// readHeader parses a ticket's frontmatter, reading only as much of the file as
// necessary.
//
// Every path that needs frontmatter goes through here. When two paths each did
// their own bounded read, they disagreed about tickets whose frontmatter exceeded
// the probe: one fell back to a full read and listed the ticket, the other gave up
// and could not resolve it — so the ticket was visible on the board yet impossible
// to open or modify.
func (s *Store) readHeader(path string) (*Doc, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	buf := make([]byte, frontmatterProbe)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, err
	}
	buf = buf[:n]

	if !hasClosingDelim(buf) {
		// Frontmatter longer than the probe: read the whole file rather than
		// failing. Rare, so the cost is acceptable.
		all, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		buf = all
	}
	return ParseDoc(buf)
}

// loadHeader reads a ticket for listing.
//
// It reads the whole file rather than probing the frontmatter. Half of what a
// ticket says lives in the body — the description and both checklists — and the
// board now renders checklist progress and searches body text, so a truncated
// read produced cards that quietly disagreed with the gate: a ticket past the
// probe showed no checklist at all while the gate saw two outstanding items.
//
// The probe remains where it is still correct: idOf only needs the id.
func (s *Store) loadHeader(path string) (*Ticket, error) {
	if s.cache != nil {
		e, err := s.cached(path)
		if err != nil {
			return nil, err
		}
		if e.err != nil {
			return nil, e.err
		}
		return e.t.Clone(), nil
	}
	return LoadFile(path)
}

func hasClosingDelim(b []byte) bool {
	s := string(b)
	if !strings.HasPrefix(s, "---\n") && !strings.HasPrefix(s, "\ufeff---\n") {
		return false
	}
	i := strings.Index(s, "\n---")
	return i >= 0
}

// extra asks the source for tickets with no file here, skipping the ids given.
func extra(src TicketSource, have map[string]bool) []*Ticket {
	if src == nil {
		return nil
	}
	out, err := src.Extra(have)
	if err != nil {
		return nil
	}
	for _, t := range out {
		t.RefOnly = true
	}
	return out
}

// newest replaces, in place, each ticket whose file is older than its ref with
// what the ref says, marked BehindRef. A change made in another worktree or by a
// teammate then shows here at once; the file stays as it is until a write here
// brings it up.
func newest(src TicketSource, ts []*Ticket) {
	a, ok := src.(AheadSource)
	if !ok {
		return
	}
	ahead := a.Ahead(ts)
	for i, t := range ts {
		if r, ok := ahead[t.ID]; ok {
			r.Path, r.BehindRef = t.Path, true
			ts[i] = r
		}
	}
}

// Load reads one ticket in full, resolving an exact ID or unambiguous prefix. It
// is the ticket's newest state, as List shows it: a file here that is older than
// its ref does not hide what the ref says. Whatever a command judges before it
// writes is then judged by the state the write is made on.
func (s *Store) Load(idOrPrefix string) (*Ticket, error) {
	t, err := s.LoadFile(idOrPrefix)
	if errors.Is(err, ErrNotFound) {
		// Not here as a file, but the board may still know it.
		if t, ok := s.fromSource(idOrPrefix); ok {
			return t, nil
		}
	}
	if err != nil {
		return nil, err
	}
	ts := []*Ticket{t}
	newest(s.Source, ts)
	// A copy left behind beside its filed copy stays one, whatever the ref says.
	if ts[0].BehindRef && s.LeftBehind(t) != nil {
		return t, nil
	}
	return ts[0], nil
}

// LoadFile is Load for the ticket file here as it is, however old.
func (s *Store) LoadFile(idOrPrefix string) (*Ticket, error) {
	path, err := s.resolve(idOrPrefix)
	if err != nil {
		return nil, err
	}
	return LoadFile(path)
}

// LoadFile reads one ticket file in full, wherever it lies.
func LoadFile(path string) (*Ticket, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d, err := ParseDoc(raw)
	if err != nil {
		return nil, err
	}
	return Decode(d, path)
}

// LoadHeader reads one ticket file's frontmatter and nothing more.
//
// The board already reads itself this way — a ticket's body has no upper
// bound, and a reader that wanted only the fields would otherwise scale with
// total prose. Anything that has to sweep a whole directory of tickets it
// does not intend to display belongs here rather than on os.ReadFile: the
// logbook grows without end, and it is swept to answer questions as small as
// "who names this ticket as their parent".
//
// The body is not populated. Everything in the frontmatter is.
func LoadHeader(path string) (*Ticket, error) {
	s := &Store{}
	d, err := s.readHeader(path)
	if err != nil {
		return nil, err
	}
	return Decode(d, path)
}

// LoadAnywhere reads one ticket from wherever it still exists: the board
// first, then the logbook and the archive.
//
// Load deliberately sees only the board, because every write path goes
// through it and a filed ticket must not be writable by accident. Reading is
// the opposite case: a ticket the board points at — a blocker, a parent, a
// follow-up — keeps being asked about long after it was filed, and answering
// "not found" for a file sitting in plain sight under .jaira/logbook/ is what
// made every link rot the moment the work behind it finished.
//
// The second result is the file it was read from, so a caller can say where
// it lives rather than implying it is still on the board.
func (s *Store) LoadAnywhere(idOrPrefix string) (*Ticket, string, error) {
	t, err := s.Load(idOrPrefix)
	var path string
	switch {
	case err == nil:
		// A board file left behind beside its filed copy is not the ticket:
		// List leaves it off the board, and the filed one is what is shown.
		filed, ok := s.leftBehindAt(t)
		if !ok {
			return t, t.Path, nil
		}
		path = filed
	case !errors.Is(err, ErrNotFound):
		return nil, "", err
	default:
		var ok bool
		if path, ok = s.filedPath(idOrPrefix); !ok {
			return nil, "", err
		}
	}
	filed, err := LoadFile(path)
	if err != nil {
		return nil, "", err
	}
	return filed, path, nil
}

// filedPath finds a filed-away ticket by exact id or unambiguous prefix or
// suffix, matching how resolve treats a reference on the board — a reference
// that works for a ticket must not stop working when it is filed.
func (s *Store) filedPath(idOrPrefix string) (string, bool) {
	want := NormalizeIDPrefix(idOrPrefix)
	if want == "" {
		return "", false
	}
	filed := s.FiledAwayIDs()
	if p, ok := filed[want]; ok {
		return p, true
	}
	var match string
	for id, p := range filed {
		if strings.HasPrefix(id, want) || strings.HasSuffix(id, want) {
			if match != "" {
				return "", false // ambiguous: no guessing
			}
			match = p
		}
	}
	return match, match != ""
}

// fromSource looks up a ticket the board can see but has no file for, by exact
// id or unambiguous prefix, the same way resolve does for files.
func (s *Store) fromSource(idOrPrefix string) (*Ticket, bool) {
	want := NormalizeIDPrefix(idOrPrefix)
	if want == "" {
		return nil, false
	}
	var match *Ticket
	for _, t := range extra(s.Source, nil) {
		switch {
		case t.ID == want:
			return t, true
		case strings.HasPrefix(t.ID, want), strings.HasSuffix(t.ID, want):
			if match != nil {
				return nil, false // ambiguous: let the caller report not found
			}
			match = t
		}
	}
	return match, match != nil
}

// resolve maps a reference to exactly one ticket path.
//
// Identity comes from the frontmatter `id`, never from the filename. The filename
// is a human convenience that may be renamed or hand-written, and when the two
// disagreed an earlier version of this code made the ticket unreachable by any
// reference at all — invisible to every command while sitting in plain sight on
// disk. The file content is the only thing that can be trusted to say what a
// ticket is.
//
// An exact id wins outright. Otherwise a unique prefix or a unique suffix is
// accepted. Suffix matching is not an afterthought: a ULID's first ten characters
// encode only its millisecond timestamp, so tickets created in the same burst —
// the normal case when an agent decomposes one task — share a long common prefix
// and differ only in their random tail.
func (s *Store) resolve(ref string) (string, error) {
	want := NormalizeIDPrefix(ref)
	if want == "" {
		return "", ErrNotFound
	}
	ids, _, err := s.idIndex()
	if err != nil {
		return "", err
	}
	var matches []string
	for id, p := range ids {
		if id == want {
			return p, nil // exact match always wins
		}
		if strings.HasPrefix(id, want) || strings.HasSuffix(id, want) {
			matches = append(matches, p)
		}
	}
	sort.Strings(matches)
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("%w: %s", ErrNotFound, ref)
	case 1:
		return matches[0], nil
	default:
		handles := make([]string, 0, len(matches))
		for _, m := range matches {
			if id, err := s.idOf(m); err == nil {
				handles = append(handles, Handle(id))
			}
		}
		sort.Strings(handles)
		return "", fmt.Errorf("%w: %q matches %s", ErrAmbiguous, ref, strings.Join(handles, ", "))
	}
}

// idIndex maps each ticket's declared id to its path. Built by reading only the
// frontmatter of each file, so it stays cheap as ticket bodies grow. dupes names
// each id two files declare: an ambiguity a person has to settle, so it is
// surfaced rather than resolved by read order. It is returned and not kept on the
// store, which 'jaira web' reads from several goroutines at once.
func (s *Store) idIndex() (out map[string]string, dupes []string, err error) {
	paths, err := s.Paths()
	if err != nil {
		return nil, nil, err
	}
	out = make(map[string]string, len(paths))
	for _, p := range paths {
		id, err := s.idOf(p)
		if err != nil || id == "" {
			continue // unreadable or unidentified files are reported by List
		}
		// Two files declaring the same id is a genuine ambiguity, not something to
		// resolve by whichever happened to be read last: keep the first and let
		// the duplicate be reported rather than silently shadowed.
		if prev, dup := out[id]; dup {
			out[id] = prev // first wins, deterministically
			dupes = append(dupes, fmt.Sprintf("%s is declared by both %s and %s",
				Handle(id), filepath.Base(prev), filepath.Base(p)))
			continue
		}
		out[id] = p
	}
	return out, dupes, nil
}

// idOf reads just the id from a ticket file.
func (s *Store) idOf(path string) (string, error) {
	if s.cache != nil {
		e, err := s.cached(path)
		if err != nil {
			return "", err
		}
		return e.id, e.idErr
	}
	d, err := s.readHeader(path)
	if err != nil {
		return "", err
	}
	v, _, err := d.Scalar(FieldID)
	return NormalizeIDPrefix(v), err
}

// Create writes a new ticket file and returns it. A returned ticket means the
// file is written, also beside an error from recording it.
func (s *Store) Create(fields map[string]string, lists map[string][]string, body string) (*Ticket, error) {
	if err := os.MkdirAll(s.TicketsDir(), 0o755); err != nil {
		return nil, err
	}
	id := fields[FieldID]
	if id == "" {
		return nil, errors.New("ticket: cannot create without an id")
	}
	// The title names the file, so the home directory leaves it here as well.
	path := filepath.Join(s.TicketsDir(), Filename(id, HideHomeIn(fields[FieldTitle])))
	if _, err := os.Stat(path); err == nil {
		return nil, fmt.Errorf("ticket: %s already exists", filepath.Base(path))
	}
	// Handing a new ticket to someone else is an assignment by its creator.
	if a := fields[FieldAssignee]; a != "" && a != fields[FieldCreator] && fields[FieldCreator] != "" {
		fields[FieldAssignedBy] = fields[FieldCreator]
	}
	d := NewDoc(fields, lists, body)
	if err := hideHome(nil, d); err != nil {
		return nil, err
	}
	// Read back before writing, so no file is left that cannot be read.
	t, err := Decode(d, path)
	if err != nil {
		return nil, err
	}
	if err := WriteAtomic(path, d.Bytes()); err != nil {
		return nil, err
	}
	return t, s.record(id, d.Bytes())
}

// Mutate applies fn to a ticket under an exclusive lock, then writes it back
// atomically. Read-modify-write is done inside the lock so two concurrent
// invocations cannot each read the same original and overwrite one another —
// having a single write path prevents schema drift but does nothing about
// interleaving, which is a distinct failure mode (STORE-07).
//
// fn gets the ticket's newest state. The change goes onto the ref; no file is made
// for it, and one that is a copy of the ref stays as it is. A fetch can move the
// ref in between without the lock, and then fn runs again on the state that is
// there now.
func (s *Store) Mutate(idOrPrefix string, fn func(*Ticket) error) (t *Ticket, err error) {
	for range writeTries {
		if t, err = s.mutate(idOrPrefix, fn); !errors.Is(err, ErrMoved) {
			break
		}
	}
	return t, err
}

// writeTries is how often a write is made again after ErrMoved.
const writeTries = 5

func (s *Store) mutate(idOrPrefix string, fn func(*Ticket) error) (*Ticket, error) {
	t, file, unlock, err := s.hold(idOrPrefix)
	if err != nil {
		return nil, err
	}
	defer unlock()
	return s.write(t, file, fn)
}

// write applies fn to the ticket hold returned and writes it back. The caller
// holds the lock.
func (s *Store) write(t, file *Ticket, fn func(*Ticket) error) (*Ticket, error) {
	id, path, behind := t.ID, t.Path, t.BehindRef
	from := t.Status
	if err := Amend(t, s.Actor, fn); err != nil {
		return nil, err
	}
	out, err := Decode(t.doc, path)
	if err != nil {
		return nil, err
	}
	onRef, inFile := file == nil || behind, file != nil
	var unsent error
	if onRef {
		refs := s.Recorder.(RefStore)
		if behind {
			// A copy stays as it is: the next commit that carries the ticket
			// writes it anew, and until then git has nothing to report. A file
			// somebody changed is no copy, and is brought up.
			if inFile, err = refs.Replacing(file); err != nil {
				return nil, err
			}
		}
		out.RefOnly, out.BehindRef = file == nil, behind && !inFile
		unsent = refs.RecordRef(id, t.doc.Bytes())
		if unsent != nil && !errors.Is(unsent, ErrNotRecorded) {
			return nil, unsent
		}
	}
	if inFile {
		if err := WriteAtomic(path, t.doc.Bytes()); err != nil {
			return nil, err
		}
	}
	// A write made on the file is recorded inside the lock, and only after the file
	// is on disk: the queued bytes are then exactly the bytes a reader of this
	// repository sees, and no second mutation can slip between the write and the
	// record and queue an older state on top of a newer one.
	if r, ok := s.Recorder.(LaneRecorder); ok && out.Status != from {
		r.RecordLane(out, from)
	}
	if onRef {
		return out, unsent
	}
	return out, s.record(id, t.doc.Bytes())
}

// Amend runs fn on t's document and keeps what every write of a ticket keeps,
// whether it lands in a file or on a ref (refsync.Syncer.Rewrite): a new
// assignee ends the last handover and records actor as who set it, the home
// directory is hidden, and updated-at and updated-by are stamped. It writes
// nothing.
func Amend(t *Ticket, actor string, fn func(*Ticket) error) error {
	// Bytes is the document's own buffer until the first edit rebuilds it.
	raw := bytes.Clone(t.doc.Bytes())
	before, _, _ := t.doc.Scalar(FieldAssignee)
	if err := fn(t); err != nil {
		return err
	}
	// A change of assignee that wrote no handover fields ends the ones the last
	// handover left: the note was for the previous assignee, and the branch and
	// commit are where that assignee left the work. A fn that writes one keeps
	// it: 'jaira take' (internal/cli/handover.go) writes branch and commit back,
	// because the taker continues the work where it was left.
	after, _, _ := t.doc.Scalar(FieldAssignee)
	if after != before {
		for _, f := range []string{FieldHandoverMessage, FieldHandoverBranch, FieldHandoverCommit} {
			if t.doc.Written(f) {
				continue
			}
			if err := t.doc.Remove(f); err != nil {
				return err
			}
		}
	}
	// A name newly put in the assignee is recorded with who put it there, so
	// the receiver reads "from -> to" and not just "to".
	if after != before && after != "" && actor != "" {
		if err := t.doc.SetScalar(FieldAssignedBy, actor); err != nil {
			return err
		}
	}
	if err := hideHome(raw, t.doc); err != nil {
		return err
	}
	if err := Touch(t.doc, time.Now()); err != nil {
		return err
	}
	return TouchBy(t.doc, actor)
}

// lock takes an advisory per-ticket lock. A lock file is used rather than flock
// so the same code works on Windows without cgo. Stale locks (from a process
// that died) are broken automatically so the store can never wedge permanently.
func (s *Store) lock(id string) (func(), error) {
	if err := os.MkdirAll(s.locksDir(), 0o755); err != nil {
		return nil, err
	}
	unlock, err := lockFile(filepath.Join(s.locksDir(), id+".lock"))
	if err == errLockTimeout {
		return nil, fmt.Errorf("ticket: timed out waiting for lock on %s", id)
	}
	return unlock, err
}

// lockID is the id the ticket file at path is locked under: the one it declares,
// which is what a tree without the file locks. The file may be named otherwise.
// One that declares no usable id is locked under its name.
func (s *Store) lockID(path string) string {
	if id, err := s.idOf(path); err == nil && ValidID(id) {
		return id
	}
	return IDFromFilename(filepath.Base(path))
}

// LockTicket takes the lock a ticket is written under: this working tree's, which
// an older jaira knows as well, and then the clone's. A write is checked against
// the ticket's newest state, made, and put on the local ref every tree reads;
// with a lock per tree two of them would both pass the check on the same state.
func (s *Store) LockTicket(id string) (func(), error) {
	unlock, err := s.lock(id)
	if err != nil {
		return nil, err
	}
	dir := s.RepoStateDir()
	if dir == s.stateDir() {
		return unlock, nil
	}
	unlockAll, err := LockIn(dir, id)
	if err != nil {
		unlock()
		return nil, err
	}
	return func() { unlockAll(); unlock() }, nil
}

// LockIn takes a ticket's lock in the state directory dir.
func LockIn(dir, id string) (func(), error) {
	dir = filepath.Join(dir, locksSubdir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return LockFile(filepath.Join(dir, id+".lock"))
}

// errLockTimeout is lockFile's answer when the lock stayed taken; each caller
// names what it was waiting for.
var errLockTimeout = errors.New("ticket: timed out waiting for lock")

// LockFile takes the advisory lock file at path — created with O_EXCL, waited
// for with backoff, broken when its holder died — the one the store's own
// locks are made of, for a file outside any store that two jaira processes
// write: the info/exclude every worktree of a repository shares. Its directory
// must exist. The caller must call the returned function, normally with defer.
func LockFile(path string) (func(), error) {
	unlock, err := lockFile(path)
	if err == errLockTimeout {
		return nil, fmt.Errorf("ticket: timed out waiting for lock %s", path)
	}
	return unlock, err
}

// lockFile does not queue its waiters, but none starves: one that has waited
// lockYield leaves a mark at <path>.wait, and whoever comes while the mark is
// fresh, the last holder included, waits that long before its first try.
// From there every waiter has the same chance at each release. The mark is only
// a request: the lock file alone excludes, so a jaira that does not know the
// mark is still excluded, and a mark whose waiter died costs one lockYield.
//
// A waiter looks with a stat and creates only when there is no lock file. On a
// busy Windows a create takes seconds, the failing one too, and forty waiters
// asking that way held up the holder's own write (5NG4KM).
func lockFile(path string) (func(), error) {
	last := time.Now()
	mark, marked := path+".wait", false
	defer func() {
		if marked {
			os.Remove(mark)
		}
	}()
	if markFresh(mark) {
		time.Sleep(lockYield)
	}
	// quiet is how long this has watched the lock without a sign of life, waited
	// how long it has waited in all. Neither counts the time it was frozen; a look
	// that takes seconds, as on a busy Windows, does count as waiting.
	var quiet, waited time.Duration
	var holder time.Time
	backoff := 2 * time.Millisecond

	for {
		now := time.Now()
		quiet += min(now.Sub(last), lockLook)
		waited += min(now.Sub(last), lockTimeout)
		last = now
		fi, err := os.Lstat(path)
		if err == nil {
			err = os.ErrExist
			if !fi.ModTime().Equal(holder) {
				holder, quiet = fi.ModTime(), 0
			}
		} else {
			var token string
			if token, err = createLock(path); err == nil {
				return holdLock(path, token), nil
			}
		}
		// On Windows a lock file the previous holder has just removed stays
		// "delete pending" until every handle on it is closed, and creating it
		// again in that window fails with Access is denied rather than with
		// "exists". It is the same busy lock, so it is waited for like one; a
		// denial that does not go away still ends in an error at the deadline.
		busy := os.IsExist(err) || (runtime.GOOS == "windows" && os.IsPermission(err))
		if !busy {
			return nil, err
		}
		if quiet > lockGrace && breakStale(path) {
			continue
		}
		if quiet > lockTimeout || waited > lockMaxWait {
			if !os.IsExist(err) {
				return nil, err
			}
			return nil, errLockTimeout
		}
		if waited >= lockYield && !markFresh(mark) {
			marked = setMark(mark) || marked
		}
		// Random, so that no waiter keeps missing the same gap.
		time.Sleep(backoff/2 + rand.N(backoff))
		backoff = min(2*backoff, lockPoll)
	}
}

// createLock makes the lock file at path, which must not exist, and returns what
// it wrote into it. That tells the file from the next holder's: a holder frozen
// for longer than lockStale has lost its lock, and the name is somebody else's.
func createLock(path string) (token string, err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	token = fmt.Sprintf("%d\n%016x\n", os.Getpid(), rand.Uint64())
	_, err = f.WriteString(token)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		// Without its token nobody would remove it.
		os.Remove(path)
		return "", err
	}
	return token, nil
}

// lostLock reports whether the lock file at path is no longer the one token was
// written into. A file that cannot be read right now is not lost.
func lostLock(path, token string) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return os.IsNotExist(err)
	}
	return string(raw) != token
}

// holdLock keeps the lock file at path fresh until the returned function
// removes it, and touches it no more once it is somebody else's.
func holdLock(path, token string) (unlock func()) {
	stop := make(chan struct{})
	var beat sync.WaitGroup
	beat.Go(func() {
		tick := time.NewTicker(lockBeat)
		defer tick.Stop()
		end := time.After(lockHold)
		for {
			select {
			case <-stop:
				return
			case <-end:
				return
			case <-tick.C:
				if lostLock(path, token) {
					return
				}
				now := time.Now()
				os.Chtimes(path, now, now)
			}
		}
	})
	return sync.OnceFunc(func() {
		close(stop)
		beat.Wait() // on Windows a renewal has the file open, and it could not be removed
		removeLock(path, token)
	})
}

// removeLock removes the lock file token was written into. On Windows that fails
// while another process, a virus scanner or a backup, has the file open, and a
// lock left behind keeps everybody out until it is stale. So it is tried again
// for up to lockTimeout.
func removeLock(path, token string) {
	for start := time.Now(); ; time.Sleep(10 * time.Millisecond) {
		if lostLock(path, token) {
			return
		}
		err := os.Remove(path)
		if err == nil || os.IsNotExist(err) || time.Since(start) > lockTimeout {
			return
		}
	}
}

// setMark makes a new file with O_EXCL, like the lock: writing to the name would
// follow a symlink a repository has put there. It reports whether the mark is
// this waiter's; another one may be setting it at the same moment.
func setMark(mark string) bool {
	os.Remove(mark)
	f, err := os.OpenFile(mark, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

// markFresh reports whether a waiter has set the mark within lockMark. One from
// the future, the clock was set back, does not count for longer than that.
func markFresh(mark string) bool {
	fi, err := os.Lstat(mark)
	return err == nil && time.Since(fi.ModTime()).Abs() < lockMark
}

// lockDead reports whether the lock file at path was last renewed more than
// lockStale ago, or as far in the future: the clock was set back since.
func lockDead(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && time.Since(fi.ModTime()).Abs() > lockStale
}

// breakStale removes the lock file at path when its holder has died, as
// lockDead tells, and reports whether it did. A plain stat-then-remove lets two
// waiters both see the dead lock, the first take a fresh one and the second
// remove that fresh one, leaving two holders. So the break is made only under
// <path>.break, taken with O_EXCL like the lock itself, and the lock is looked
// at again under it: a lock somebody took in the meantime is fresh and stays. A
// .break left by a process that died inside the few instructions it holds one
// is broken the plain way once it is stale itself.
func breakStale(path string) bool {
	if !lockDead(path) {
		return false
	}
	guard := path + ".break"
	token, err := createLock(guard)
	if err != nil {
		if lockDead(guard) {
			os.Remove(guard)
		}
		return false
	}
	defer removeLock(guard, token)
	return lockDead(path) && os.Remove(path) == nil
}

// Lock takes the store's advisory lock under a caller-chosen name, for state in
// .jaira that is not one ticket.
//
// The name shares one namespace with the per-ticket locks, which are keyed by
// id, so any name that is not a 26-character ULID is safe — "tags" is not one.
// A name that IS a ULID would silently take that ticket's lock, and nothing here
// checks for it: the callers are in this repository, not a plugin surface.
//
// The caller must call the returned function, normally with defer. Failure to
// acquire within the timeout is an error, not a silent write.
func (s *Store) Lock(name string) (func(), error) { return s.lock(name) }

// WriteAtomic writes via a temporary file in the same directory and renames it
// into place, so a crash or a full disk leaves the previous file intact rather
// than a truncated one (STORE-06).
//
// Exported because the ticket files are not the only thing in .jaira that two
// sessions write at once: the tag registry (core/tag) needs the same guarantee,
// and a second copy of this dance is a second place for it to be subtly wrong.
func WriteAtomic(path string, data []byte) error { return writeAtomic(path, data, 0o644) }

// WriteAtomicPrivate is WriteAtomic for a file only its owner may read: a key,
// or what people wrote to each other. It is never readable by others, not even
// between the write and the rename.
func WriteAtomicPrivate(path string, data []byte) error { return writeAtomic(path, data, 0o600) }

// WriteAtomicExecutable is WriteAtomic for a script.
func WriteAtomicExecutable(path string, data []byte) error { return writeAtomic(path, data, 0o755) }

// KeepOutOfGit makes dir and has git ignore all that is in it, whichever
// repository it lies in.
func KeepOutOfGit(dir string, mode os.FileMode) error {
	if err := os.MkdirAll(dir, mode); err != nil {
		return err
	}
	path := filepath.Join(dir, ".gitignore")
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return WriteAtomic(path, []byte("*\n"))
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	// Follow a symlink to its target before writing. The tmp-file-plus-rename
	// dance is what makes a write atomic, but rename replaces the link itself —
	// so a symlinked ticket would quietly fork into two diverging files, the link
	// holding new content and the target holding stale content.
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".jaira-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		tmp.Close()
		os.Remove(tmpName) // no-op once renamed
	}()

	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		return err
	}
	return renameOver(tmpName, path)
}

// renameOver replaces path with tmp. On Windows a rename onto a file that
// another process has open for reading - a second jaira loading the lanes, an
// editor, a virus scanner - fails with Access is denied until that handle
// closes, which is a matter of milliseconds. It is tried again for over a
// second there; everywhere else, and for any other error, the first answer
// stands.
func renameOver(tmp, path string) error {
	err := os.Rename(tmp, path)
	if runtime.GOOS != "windows" {
		return err
	}
	for wait := 5 * time.Millisecond; err != nil && os.IsPermission(err) && wait <= 640*time.Millisecond; wait *= 2 {
		time.Sleep(wait)
		err = os.Rename(tmp, path)
	}
	return err
}

// ReadAtomic is the read half of WriteAtomic. On Windows an open of a file
// that a rename is replacing at that moment fails - a sharing violation or
// Access is denied - although the old or the new file is a millisecond away.
// It is tried again there with renameOver's backoff, for any error but a
// missing file; everywhere else, and for a missing file, the first answer
// stands.
func ReadAtomic(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if runtime.GOOS != "windows" {
		return b, err
	}
	for wait := 5 * time.Millisecond; err != nil && !errors.Is(err, os.ErrNotExist) && wait <= 640*time.Millisecond; wait *= 2 {
		time.Sleep(wait)
		b, err = os.ReadFile(path)
	}
	return b, err
}

// Save writes a ticket that the caller already mutated, without taking a lock.
// Used by the merge driver, which runs single-threaded under git.
func (s *Store) Save(t *Ticket) error { return WriteAtomic(t.Path, t.doc.Bytes()) }
