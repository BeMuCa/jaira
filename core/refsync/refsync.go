// Package refsync connects the ticket store to the ref a ticket travels on.
//
// It is the only place that knows all three: core/ticket writes the file,
// core/gitref carries it on refs/jaira/tickets/<id>, core/outbox holds what has
// not been sent. Keeping that knowledge here is what lets core/ticket stay
// unaware of git and core/gitref stay unaware of tickets.
//
// Nothing here pushes on the write path. A ticket write is recorded into the
// outbox and returns immediately, because the write path runs inside the TUI
// and inside the git merge driver as well as in the CLI, and none of those may
// wait for a network round trip. Sending is a separate act (Flush), run where
// waiting is acceptable.
package refsync

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/merge"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Syncer records ticket writes for the remote and sends them.
type Syncer struct {
	Repo *gitref.Repo
	Box  *outbox.Box

	// Actor is who the queued write is from, so a flush can say whose write it
	// is sending and a rejection can name both sides.
	Actor string

	// Store is the working tree's tickets, used only to tell a ticket that
	// arrived on a ref alone from one this clone already has a file for.
	Store *ticket.Store

	// IsMine decides whether an assignee is this user. It is a function rather
	// than a name because "me" includes the aliases a person has recorded, and
	// core/identity already knows how to answer it — this package should not
	// hold a second opinion.
	IsMine func(assignee string) bool

	// Me is every name this user is known by. Incoming reads the inbox ref of
	// each, so a message sent to any of them arrives here.
	Me []string

	// WhoIsMe reads who this user is now and returns IsMine for that answer.
	// A run over every ticket asks it once instead of IsMine for each: that
	// one reads git's config and the people ref every time. nil falls back to
	// IsMine.
	WhoIsMe func() func(assignee string) bool

	// Name is the name a person stored on a ref is reported under: the jaira
	// name the board's people list gives them, so a refusal says "Robert has
	// it" where 'jaira list' shows Robert. nil reports names as stored. A
	// function for the same reason IsMine is one.
	Name func(stored string) string

	// Kept is told where a ticket file went that a write replaced with the ref's
	// newer state although it held something the ref never had. nil says nothing.
	Kept func(id, path string)

	// SeenPath records which ref SHA was last reported for each ticket, so
	// being handed a ticket is announced once instead of on every fetch.
	SeenPath string

	// PR, when set, lets a fetch ask the forge about this user's open pull
	// requests, at most every PRInterval. nil asks nothing.
	PR *PRPoll

	// usable caches whether this checkout can carry refs at all. It is asked
	// once per process rather than per write: the answer is a property of the
	// checkout, and every ticket write would otherwise pay two git invocations
	// to learn the same thing.
	once   sync.Once
	usable error

	// dirty records that this process queued something. It is what lets a read
	// command stay entirely off the network: only a command that actually
	// wrote a ticket has a reason to send, and jaira list must never wait for
	// a remote.
	dirty bool

	// fetched records whether the last fetch reached the remote. Only then
	// does "no ref in this tree" mean "no ref on the remote" — offline, it may
	// only mean this clone has not fetched a teammate's milestone yet. The
	// last fetch, not any: the board fetches on a timer, and one good fetch an
	// hour ago says nothing about the milestones made since.
	fetched atomic.Bool

	// keyRefused stops PublishKey after a refusal that another try will not
	// change.
	keyRefused atomic.Bool

	// extraMu guards extraCache: the decoded ticket of each ref-only ticket,
	// with the commit hash it was decoded from. A hash is a content address, so
	// an equal hash needs no read and no decode, and no safety net behind it.
	extraMu    sync.Mutex
	extraCache map[string]extraEntry

	// hadMu guards hadCache: whether the ref has carried a file's bytes
	// before, keyed by ticket id, a digest of the file and the ref's commit.
	// isStale asks it on every listing of a tied file, and the answer only
	// changes when one of these does, so a steady board runs no git for it.
	hadMu    sync.Mutex
	hadCache map[string]bool

	// judged is the judgement Base made of a ticket when a write asked for it, by
	// id, until Record queues the write with it.
	judged sync.Map

	// filed are the files of the refusals this process met (FiledHere), shared
	// with the syncers of the other trees it sends for.
	filed *sync.Map

	// root is the working tree Box belongs to, kept beside Store because a
	// removed tree has a box and no store.
	root string

	// realRoot is root with its symlinks resolved (ticket.Store.RealRoot), taken
	// while the tree is there: the name its outbox is found under once it is not.
	realRoot string

	// adoptMu guards adoptErr: why the state an older build kept under another
	// spelling of root could not be taken over yet. See adopted.
	adoptMu  sync.Mutex
	adoptErr error

	// repoState is RepoState's answer, asked of git once.
	repoStateOnce sync.Once
	repoState     string
}

// approval is the state Base let a write start from.
type approval struct {
	lease string       // the state of the remote it was built on; "" when it was never there
	refs  gitref.Local // the refs then
	file  []byte       // the file's bytes, or the ref's where the write is made on that
	// newest says the write is made on refs.Newest, and so may go on top of it.
	newest bool
	// noFile says there is no file here.
	noFile bool
}

type extraEntry struct {
	hash string
	t    *ticket.Ticket // nil: the ref held something that is not a ticket
	// content is the ref's bytes, which Ahead compares a file with when the
	// two carry the same updated-at.
	content []byte
}

// Dirty reports whether this process queued a write. A caller uses it to decide
// whether flushing is worth a round trip at all.
func (y *Syncer) Dirty() bool { return y != nil && y.dirty }

// Usable reports whether this board carries tickets on refs. A board with no
// repository or no remote is not an error — it is jaira used the way it also
// works, and the answer is simply no.
func (y *Syncer) Usable() error {
	if y == nil {
		return gitref.ErrNoRepo
	}
	y.once.Do(func() { y.usable = y.Repo.Usable() })
	return y.usable
}

// New builds a syncer for a store, or returns nil when this board has no
// business talking to a remote: no git, no repository, or no remote configured.
// A nil *Syncer is a valid recorder that records nothing, so callers do not
// need to branch.
func New(s *ticket.Store, remote, actor string) *Syncer {
	repo := &gitref.Repo{Dir: s.Root, Remote: remote, AuthorName: actor}
	y := &Syncer{
		Repo:     repo,
		Box:      outbox.At(s),
		Actor:    actor,
		Store:    s,
		root:     s.Root,
		realRoot: s.RealRoot(),
		filed:    &sync.Map{},
		SeenPath: filepath.Join(s.StateDir(), "refs-seen.json"),
	}
	y.Box.Mark = y.waitingMark
	// The journal is a record beside the board: a failure to write it is no
	// failure of the fetch, and 'jaira journal' reads the refs again and says
	// what is wrong.
	repo.Fetched = func() { _ = y.ReadJournal() }
	// Here because every command and the board build a syncer before they read
	// any of that state.
	y.adoptErr = y.adopt(s)
	return y
}

// adopt takes over what an older build kept for this tree under the symlink it
// was entered through.
func (y *Syncer) adopt(s *ticket.Store) error {
	err := outbox.Adopt(s.OldStateDir(), s.StateDir(), y.mergeEpics)
	if err != nil {
		return fmt.Errorf("taking over the unsent writes in %s: %w", s.OldStateDir(), err)
	}
	return nil
}

// adopted is nil once nothing is left to take over, trying again when it failed
// before. Until then nothing is sent or written on: a refusal may still lie on
// the other side.
func (y *Syncer) adopted() error {
	y.adoptMu.Lock()
	defer y.adoptMu.Unlock()
	if y.adoptErr != nil && y.Store != nil {
		y.adoptErr = y.adopt(y.Store)
	}
	return y.adoptErr
}

// Record queues the ticket's current bytes for its ref. It satisfies
// ticket.WriteRecorder.
//
// The state itself goes onto the local ref, where every working tree of the clone
// sees it at once (writeLocal). The queue entry is for this tree: what becomes of
// the write is told here. A write that was not made on the newest state here, or
// that still lists merge conflicts, is in the queue alone: on the local ref it
// would pass for a state built on one its file never held.
//
// The entry's lease is the state of the remote the file Base approved was
// built on, not whatever the ref is by now: a fetch during the write would
// otherwise move the lease onto a state the file never held, and the push would
// put the old fields back over it. The ref of now is taken only when it holds
// exactly that file, or nothing was approved. A ticket with no ref yet leases
// the empty string, meaning "I expect this ref not to exist". On top of a write
// that waits here it is the state that one was made on.
//
// A ref holds LF whatever the file here has: the history is searched by bytes, and
// a state that differs in line endings alone would not be found again.
func (y *Syncer) Record(id string, content []byte) error {
	return y.record(id, content, false)
}

func (y *Syncer) record(id string, content []byte, filed bool) error {
	if y == nil || y.Usable() != nil {
		// A board without a repository or without a remote does not carry
		// tickets on refs. Saying so on every single write would be noise, and
		// queueing a write that can never be sent would be worse: the card
		// would show "unsent" forever.
		return nil
	}
	content = toLF(content)
	j, err := y.judge(id)
	if err != nil {
		return err
	}
	if j.file != nil && !j.newest {
		if l, err := y.Repo.Local(id); err == nil {
			if _, now := y.ticketAt(id, l.Newest()); now != nil && sameText(now, j.file) {
				j.refs, j.lease, j.newest = l, l.Confirmed, true
			}
		}
	}
	// A write still waiting that knew the ticket on the remote has not been told
	// yet that it is gone there.
	old, waits := y.Box.Pending(id)
	if waits && old.Op == outbox.OpDelete && !j.newest && j.refs.Tip != "" {
		// The write takes this tree's deletion back without going on top of it:
		// left there, it would still be sent.
		if err := y.Repo.DropLocal(id, j.refs); err != nil && !errors.Is(err, gitref.ErrMoved) {
			return err
		}
	}
	known := !waits || old.Lease == ""
	// The states this write moves on from, before they are superseded.
	err = y.Box.Remember(id, content, j.file, []byte(old.Content))
	if err == nil {
		err = y.Box.QueueBased(id, content, j.file, j.leaseOf(known), j.refs.Confirmed, y.Actor, filed)
	}
	if err != nil {
		y.keepUnqueued(old, content)
		return err
	}
	if y.Store != nil {
		_ = os.Remove(y.unqueuedPath(id)) // left over, it matches no entry
	}
	y.dirty = true
	if w := (outbox.Entry{Kind: outbox.KindTicket, Op: outbox.OpWrite, Content: string(content)}); !j.newest || len(w.Held()) > 0 {
		return nil
	}
	return y.writeLocal(id, content, j.refs, known)
}

// unqueued is a write of ours that is in the ticket file and could not be
// queued: content is what was written, over the content of the entry that
// waited then.
type unqueued struct{ Over, Content string }

func (y *Syncer) unqueuedPath(id string) string {
	return filepath.Join(y.Store.StateDir(), "unqueued", id+".json")
}

// keepUnqueued records such a write outside the outbox, which may be what
// could not be written. Best effort: without the record the next write is
// refused as before, and nothing is lost.
func (y *Syncer) keepUnqueued(over outbox.Entry, content []byte) {
	if y.Store == nil || over.Op != outbox.OpWrite {
		return
	}
	data, err := json.Marshal(unqueued{over.Content, string(content)})
	path := y.unqueuedPath(over.ID)
	if err == nil && os.MkdirAll(filepath.Dir(path), 0o755) == nil {
		_ = ticket.WriteAtomic(path, data)
	}
}

// wroteUnqueued reports whether the file carries the stamp and author of an
// unqueued write of ours made over e as it still waits.
func (y *Syncer) wroteUnqueued(file *ticket.Ticket, e outbox.Entry) bool {
	if y.Store == nil {
		return false
	}
	data, err := os.ReadFile(y.unqueuedPath(e.ID))
	var u unqueued
	if err != nil || json.Unmarshal(data, &u) != nil || u.Over != e.Content {
		return false
	}
	w, err := parseTicket([]byte(u.Content))
	return err == nil && file.UpdatedAt.Equal(w.UpdatedAt) && file.UpdatedBy == w.UpdatedBy
}

func toLF(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }

// RecordRef is Record for a ticket that has no file here. It satisfies
// ticket.RefStore.
//
// The ref comes first and has to take the write: there is no file that would hold
// it. A process that dies before the queue entry is there loses nothing, a state
// without one is sent as well (sendOrphans).
func (y *Syncer) RecordRef(id string, content []byte) error { return y.recordRef(id, content) }

// recordRef is RecordRef; beside are the states content was made from beside the
// ref's own.
func (y *Syncer) recordRef(id string, content []byte, beside ...string) error {
	content = toLF(content)
	j, err := y.judge(id)
	if err != nil {
		return err
	}
	old, waits := y.Box.Pending(id)
	known := !waits || old.Lease == ""
	if err := y.putLocal(id, content, j.refs, known, beside...); errors.Is(err, gitref.ErrMoved) {
		return ticket.ErrMoved
	} else if err != nil {
		return err
	}
	y.dirty = true
	err = y.Box.Remember(id, content, j.file, []byte(old.Content))
	if err == nil {
		err = y.Box.QueueBased(id, content, j.file, j.leaseOf(known), j.refs.Confirmed, y.Actor, false)
	}
	if err != nil {
		return fmt.Errorf("%w: %w", ticket.ErrNotRecorded, err)
	}
	// Made on the version that won, so nothing is left of the refusal.
	return y.Box.ClearRefused(id)
}

// Replacing keeps a ticket file that gives way to the ref's state when it holds
// something the ref never had - a version that lost a race, a change made by
// hand - and says where (Kept). own is false for a mere copy, a state the ref has
// or had. It satisfies ticket.RefStore.
func (y *Syncer) Replacing(file *ticket.Ticket) (own bool, err error) {
	if y == nil || y.Usable() != nil {
		return false, nil
	}
	have, lost := file.Doc().Bytes(), y.Box.Refused(file.ID)
	if lost != "" {
		// The refusal has told where it is, unless the file has gone on since.
		if told, err := os.ReadFile(lost); err == nil && sameText(told, have) {
			return true, y.Box.ClearRefused(file.ID)
		}
	}
	if own = !y.hadText(file.ID, have); own {
		path, err := y.Box.Keep(file.ID, have)
		if err != nil {
			return false, err
		}
		if y.Kept != nil {
			y.Kept(file.ID, path)
		}
	}
	return own, y.Box.ClearRefused(file.ID)
}

// RecordDelete queues the removal of a ticket's ref, for a ticket that has been
// logged or archived. It goes through the same queue as a write so that taking
// a ticket off the board works offline too — otherwise the last act of a
// finished ticket would be the one act that needs a network.
func (y *Syncer) RecordDelete(id string) error {
	if y == nil || y.Usable() != nil {
		return nil
	}
	j, err := y.judge(id)
	if err != nil {
		return err
	}
	if j.refs.Confirmed == "" {
		// The remote does not have it: what waits in this clone, in whichever
		// working tree, is all there is.
		old, _ := y.Box.Pending(id)
		if err := y.DropUnsent(id); err != nil {
			return err
		}
		if err := y.Repo.DropLocal(id, j.refs); err != nil {
			return err
		}
		lease := cmp.Or(j.refs.Base, old.Lease)
		if lease == gitref.NoBase {
			lease = cmp.Or(old.Seen, lease)
		}
		if lease == "" {
			return nil // it never had it
		}
		// It had it once, and only this entry says so: a file that comes back
		// before the next send does not bring the removed ticket back with it.
		y.dirty = true
		return y.Box.Queue(id, outbox.OpDelete, nil, lease, y.Actor)
	}
	lease := j.leaseOf(false)
	if !j.newest { // what is taken off is the ref the check saw
		lease = j.refs.Confirmed
	}
	_, waits := y.Box.Pending(id)
	if err := y.Box.Queue(id, outbox.OpDelete, nil, lease, y.Actor); err != nil {
		return err
	}
	y.dirty = true
	if !j.newest && (waits || j.refs.Tip != "") {
		return nil // see Record; its send judges it against what the remote has
	}
	return y.writeLocal(id, nil, j.refs, false)
}

// RecordFiled queues a ticket's final state for its ref, for a ticket that has
// been logged or archived here.
//
// Filing does not remove the ref, and that is the point. At this moment the
// ticket file exists only in this clone's branch; until that branch is merged,
// nobody else can see the ticket. Taking the ref down as well would open a
// window as long as a review, in which the ticket is invisible to everybody —
// and somebody who notices the same problem writes it down a second time,
// with the same solution.
//
// The ref goes later, when the ticket has arrived where everybody can see it.
// That is the snapshot run's job (core/snapshot), which removes a ref only
// after writing the ticket into the snapshot branch, so at the moment of
// deletion the ticket exists in two places.
//
// A ticket filed straight from its ref (Rewrite, then Store.Archive) has nothing
// left to say: the ref carries these bytes, and no file here ever held them.
func (y *Syncer) RecordFiled(id string, content []byte) error {
	if y != nil {
		v, _ := y.judged.Load(id)
		if j, _ := v.(approval); j.noFile && j.refs.Tip == "" && bytes.Equal(j.file, content) && !y.Box.Held(id, content) {
			y.judged.Delete(id)
			return nil
		}
	}
	return y.record(id, content, true)
}

// RecordMilestone queues a milestone file's current bytes for its ref, under
// the same rules as a ticket: the whole file, leased against the SHA the
// remote last confirmed, sent later.
//
// A milestone travels on a ref for the reason it exists at all. It is the one
// file everybody plans from, and the whole point of planning in a file is that
// twenty tickets are grouped in one edit — if that edit then waited for a
// branch to be merged, the file everybody is supposed to read would be the
// file nobody has.
func (y *Syncer) RecordMilestone(key, file string, content []byte) error {
	if y == nil || y.Usable() != nil {
		return nil
	}
	lease, err := y.Repo.MilestoneSHA(key)
	if err != nil && !errors.Is(err, gitref.ErrNoRef) {
		return err
	}
	if err := y.Box.QueueMilestone(key, milestone.SafeFile(key, file), outbox.OpWrite, content, lease, y.Actor); err != nil {
		return err
	}
	y.dirty = true
	return nil
}

// readMilestone is Repo.ReadMilestone with the name the file has on disk.
func (y *Syncer) readMilestone(key string) (file string, content []byte, sha string, err error) {
	file, content, sha, err = y.Repo.ReadMilestone(key)
	if err != nil {
		return "", nil, "", err
	}
	return milestone.SafeFile(key, file), content, sha, nil
}

// MilestoneOnRef is the file the ref of the milestone with this ID carries.
func (y *Syncer) MilestoneOnRef(id string) (file string, content []byte, ok bool) {
	if y == nil || y.Usable() != nil {
		return "", nil, false
	}
	file, content, _, err := y.readMilestone(id)
	return file, content, err == nil && milestone.FromBytes(file, content).ID == id
}

// RecordMigration queues a milestone's move to its ID as the commit of its own
// the ref's base is derived from: the migrated content, and from, the old name
// ref's tip it came from.
func (y *Syncer) RecordMigration(key, file string, migrated []byte, from string) error {
	if y == nil || y.Usable() != nil {
		return nil
	}
	if from == "" {
		from = "none"
	}
	if err := y.Box.QueueMigration(key, milestone.SafeFile(key, file), migrated, from, y.Actor); err != nil {
		return err
	}
	y.dirty = true
	return nil
}

// MigrationBase is the base the ID ref's migration commit gives: the migrated
// content and the old ref's tip it came from. A ref without one was created
// with its ID, or moved there by a build of this change from before the
// migration commit existed; milestone.AdoptOld merges an old side of such a
// milestone against an empty base.
func (y *Syncer) MigrationBase(id string) (milestone.Base, bool) {
	if y == nil || y.Usable() != nil {
		return milestone.Base{}, false
	}
	content, from, err := y.Repo.ReadMigration(id)
	if err != nil {
		return milestone.Base{}, false
	}
	return milestone.Base{Content: string(content), OldSHA: from}, true
}

// IncomingMilestones writes to disk every milestone file the refs carry that
// this working tree does not already have in the same state, and reports the
// names it wrote.
//
// It writes rather than merely reporting because a milestone has no local
// editor in jaira the way a ticket has a lane: the file IS the interface, and
// a group somebody planned is of no use as a ref nobody has checked out. The
// ref is the newer state by construction — it is what the remote accepted —
// so a local file that differs is overwritten. The files are never in git, so
// a hand edit that no milestone command has sent yet is gone with it: a known
// limit, kept because telling such an edit from a copy that fell behind needs
// a record per worktree, and every form of it tried in 1MYFKE lost somebody's
// write at another edge. The one exception is a milestone with a write still
// queued in the outbox: that file is newer than the ref and is left alone
// until the write has been sent or rejected.
//
// A milestone's ref is named after its ID and carries the file under its
// current name, so a rename arrives as the same ref with another file name.
// That is the one thing a fetch removes: every other file on this disk with
// the ref's ID is the milestone under its old name — or a copy git merged in
// beside it — and the ref decides which is right, before the file is compared.
// A file with another ID is another milestone, whatever it is called, and is
// never touched. The names removed this way come back as renamed, old name to
// new.
//
// A ref named after an old name — written before IDs existed — is read as the
// ID LegacyID gives that name. It is skipped once a milestone has moved on
// from it (the ID ref is here, or is on this disk); the mark a rename of that
// era left removes the old file this disk may still have and is reported as a
// rename; otherwise it is taken like an old file and migrated by the next
// write.
//
// A ref whose file says it has been filed is written over a file this tree
// already has: the marked line is what keeps a milestone off the board, so
// writing it is how a clone that already has the file learns it was filed at
// all — which is the one thing that ref exists to carry. Skipping it would
// leave that clone showing a round of work everybody else has closed. Those
// names come back separately, because "this group left the board" is
// different news from "this group changed".
//
// A filed milestone this tree does NOT have is not written: there is nothing
// here to correct, and putting the file on disk would leave a second copy
// beside the one in the logbook of the tree that filed it — which is the tree
// 'jaira restore' would then refuse, because the milestone is back on the
// board.
func (y *Syncer) IncomingMilestones(root string) (wrote, filed []string, renamed map[string]string, conflicts []milestone.Conflict, err error) {
	if y == nil || y.Usable() != nil {
		return nil, nil, nil, nil, nil
	}
	// Before anything is removed: below a directory that is a link out of
	// .jaira nothing is this board's.
	if err := ticket.InBoard(root, milestone.Dir(root)); err != nil {
		return nil, nil, nil, nil, err
	}
	onRefs, err := y.Repo.ReadMilestones()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	renamed = map[string]string{}
	// ID keys first: an old name ref's edit is adopted into the ID file in the
	// same fetch that writes it, whatever the name sorts like.
	sort.SliceStable(onRefs, func(i, j int) bool { return milestone.IsID(onRefs[i].Key) && !milestone.IsID(onRefs[j].Key) })
	for _, m := range onRefs {
		key, file, content, sha := m.Key, milestone.SafeFile(m.Key, m.File), m.Content, m.SHA
		ref := milestone.FromBytes(file, content)
		if milestone.IsID(key) {
			if ref.ID != key {
				continue
			}
		} else if to := milestone.RenamedTo(content); to != "" {
			// The mark a rename of the name-keyed era left: the milestone is
			// under its new name now, so the old file goes if this disk still
			// has it, and nothing is written. Picked from what lies here, never
			// made of the ref's words; a file with an ID in its name is its own
			// ref's to rename or remove.
			dir, old := milestone.Dir(root), key+".md"
			for _, d := range milestoneFiles(root) {
				if d.IDNamed || !strings.EqualFold(d.File, old) ||
					d.File != old && !milestone.SameFile(filepath.Join(dir, d.File), filepath.Join(dir, old)) {
					continue
				}
				if err := os.Remove(filepath.Join(dir, d.File)); err == nil {
					renamed[key] = to
				}
			}
			continue
		} else if y.HasMilestoneRef(ref.ID) || diskHasIDFile(root, ref.ID) {
			// The milestone has moved on to its ID, but an older build may
			// still write this ref: what it changed since the move is merged
			// into the ID milestone rather than ignored.
			adopted, cs, err := y.adoptOldRef(root, key, ref.ID, content, sha)
			if err != nil {
				return wrote, filed, renamed, conflicts, err
			}
			if adopted && !slices.Contains(wrote, ref.Name) {
				wrote = append(wrote, ref.Name)
			}
			conflicts = append(conflicts, cs...)
			continue
		}
		// A write of this milestone that has not been sent is newer than the
		// ref. It goes out on the next flush under the lease it was queued
		// with: if nobody wrote the ref since, it lands; if somebody did, the
		// flush is refused and mergeRefused merges the edit into theirs.
		if y.pendingMilestone(key, ref.Name, ref.ID) {
			continue
		}
		// The old name cannot be a file, so SafeFile gave it the one with the
		// ID, and Migrate will not see it: the move to the ID is made here.
		moved := !milestone.IsID(key) && file != key+".md"
		if moved {
			content = milestone.MigrateContent(content)
		}
		path := filepath.Join(milestone.Dir(root), file)
		others, hadFile := otherFilesWithID(root, ref.ID, file)
		// A file of the old format that lies beside the ID: the older build's
		// edits in it are merged into the ID file once the ref is on disk, and
		// only then is it removed — a merge that fails or a fetch that is
		// killed leaves it where the next fetch finds it. Another file with
		// this ID in its name carries nothing but a name, and goes as soon as
		// the ref is on disk.
		type oldSide struct {
			name    string
			content []byte
		}
		var oldSides []oldSide
		for _, other := range others {
			if !other.IDNamed {
				if b, err := os.ReadFile(filepath.Join(milestone.Dir(root), other.File)); err == nil {
					oldSides = append(oldSides, oldSide{strings.TrimSuffix(other.File, ".md"), b})
				}
			}
		}
		removeOthers := func(idNamed bool) error {
			for _, other := range others {
				if other.IDNamed != idNamed {
					continue
				}
				// The ref's file under a name that differs only in case is
				// that same file where case is ignored: not another one, but
				// the spelling on disk is still the old name's.
				if milestone.SameFile(filepath.Join(milestone.Dir(root), other.File), path) {
					if err := milestone.MatchCase(filepath.Join(milestone.Dir(root), other.File), path); err != nil {
						return err
					}
					if other.Name != ref.Name {
						renamed[other.Name] = ref.Name
					}
					continue
				}
				if err := os.Remove(filepath.Join(milestone.Dir(root), other.File)); err != nil && !os.IsNotExist(err) {
					return err
				}
				if other.Name != ref.Name {
					renamed[other.Name] = ref.Name
				}
			}
			return nil
		}
		adoptOld := func() error {
			for _, o := range oldSides {
				if milestone.StaleOld(y, o.name, o.content) {
					continue
				}
				adopted, cs, err := milestone.AdoptOld(root, y, ref.ID, ref.Name, o.content, "")
				if err != nil {
					return err
				}
				if adopted && !slices.Contains(wrote, ref.Name) {
					wrote = append(wrote, ref.Name)
				}
				conflicts = append(conflicts, cs...)
			}
			return removeOthers(false)
		}
		have, haveErr := os.ReadFile(path)
		if haveErr == nil && bytes.Equal(have, content) {
			if err := removeOthers(true); err != nil {
				return wrote, filed, renamed, conflicts, err
			}
			if err := adoptOld(); err != nil {
				return wrote, filed, renamed, conflicts, err
			}
			continue
		}
		isFiled := ref.Filed()
		if isFiled && !hadFile && len(others) == 0 {
			continue
		}
		if err := os.MkdirAll(milestone.Dir(root), 0o755); err != nil {
			return wrote, filed, renamed, conflicts, err
		}
		if err := milestone.WriteFile(root, file, content); err != nil {
			return wrote, filed, renamed, conflicts, err
		}
		if moved {
			_ = milestone.SaveBase(root, ref.ID, milestone.Base{Content: string(content), OldSHA: sha})
			if err := y.RecordMigration(ref.ID, file, content, sha); err != nil {
				return wrote, filed, renamed, conflicts, err
			}
		}
		if err := removeOthers(true); err != nil {
			return wrote, filed, renamed, conflicts, err
		}
		if err := adoptOld(); err != nil {
			return wrote, filed, renamed, conflicts, err
		}
		if isFiled {
			filed = append(filed, ref.Name)
			continue
		}
		if !slices.Contains(wrote, ref.Name) {
			wrote = append(wrote, ref.Name)
		}
	}
	return wrote, filed, renamed, conflicts, nil
}

// CatchUpMilestones brings every milestone file on this disk that is behind
// its ref up to the ref, without a fetch. Every milestone write runs it under
// the milestone lock before it reads the file (milestone.Edit, Rename,
// Create), so a file older than its ref is never the state a write starts
// from. The refs are shared by every worktree of the clone and the files are
// not, which is how one worktree's copy falls behind without that worktree
// ever fetching (KWQCYZ).
//
// Behind means the file holds a state the ref has carried before and has
// moved on from — the same test a ticket's file gets (hadBefore). A file that
// differs from its ref in any other way was edited by hand and is what the
// write is about to send, so it stays; so does one with a write still queued
// here. Known limits, both from telling a hand edit from an old copy by its
// bytes alone: a hand edit made on a copy that had already fallen behind is
// such a file too, and the write puts it over the newer ref ('jaira fetch'
// before editing avoids it); and a hand edit that happens to restore an
// earlier state of the ref — a line just added taken out again — is taken for
// an old copy and brought up to the ref ('jaira milestone rm'/'add' do it
// right). Only files named after their ID are looked at: an old-format file is
// Migrate's, and a ref without a file on this disk is the fetch's to write.
func (y *Syncer) CatchUpMilestones(root string) error {
	if y == nil || y.Usable() != nil {
		return nil
	}
	for _, d := range milestoneFiles(root) {
		if !d.IDNamed || y.pendingMilestone(d.ID) {
			continue
		}
		file, content, _, err := y.readMilestone(d.ID)
		if err != nil || milestone.FromBytes(file, content).ID != d.ID {
			continue // no ref for it yet, or one that is not this milestone's
		}
		path := filepath.Join(milestone.Dir(root), d.File)
		have, err := os.ReadFile(path)
		if err != nil || bytes.Equal(have, content) || !y.Repo.MilestoneHad(d.ID, have) {
			continue
		}
		dst := filepath.Join(milestone.Dir(root), file)
		// Renamed on the ref, and a file under the new name lies here already.
		// One that is the ref, or a state it had, is this milestone too and
		// is brought up like the old one, which then goes; one edited by hand
		// is a twin, and which of the two is the milestone is a person's
		// call: both stay, and the write that runs this refuses on them
		// (milestone.TwinFilesError).
		// A name that differs only in case is the same file where the file
		// system ignores case (Windows, macOS, /mnt/c under WSL): neither a
		// twin nor something to remove.
		renamed := dst != path && !milestone.SameFile(dst, path)
		if renamed {
			if twin, err := os.ReadFile(dst); err == nil && !bytes.Equal(twin, content) && !y.Repo.MilestoneHad(d.ID, twin) {
				continue
			}
		}
		if err := milestone.WriteFile(root, file, content); err != nil {
			return err
		}
		if dst != path && !renamed {
			if err := milestone.MatchCase(path, dst); err != nil {
				return err
			}
		}
		// Renamed on the ref since: the old name is the same milestone.
		if renamed {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

// pendingMilestone reports whether a write of this milestone is queued, under
// its ref key, its ID or its old name.
func (y *Syncer) pendingMilestone(keys ...string) bool {
	for _, k := range keys {
		if _, ok := y.Box.PendingMilestone(k); ok {
			return true
		}
	}
	return false
}

// MilestonesFetched is what one fetch of milestones did on disk.
type MilestonesFetched struct {
	Wrote, Filed, Moved []string
	// Published names the milestones whose file was on this disk with no ref
	// and no write waiting, and which this fetch queued for their ref.
	Published []string
	Renamed   map[string]string
	Conflicts []milestone.Conflict
}

// FetchMilestones writes the milestone files the refs carry, then moves old
// files to their ID names (milestone.Migrate), under the milestone lock every
// other milestone writer takes. It is what 'jaira fetch' and the board's
// background fetch both run: the lock is only held here, never across the
// network round trip the caller made before.
//
// The error of Migrate comes back as it is, a *milestone.RecordError included:
// the caller decides how loud a ref that could not be queued is.
func (y *Syncer) FetchMilestones(s *ticket.Store) (MilestonesFetched, error) {
	unlock, err := s.Lock(milestone.LockName)
	if err != nil {
		return MilestonesFetched{}, err
	}
	defer unlock()
	var out MilestonesFetched
	out.Wrote, out.Filed, out.Renamed, out.Conflicts, err = y.IncomingMilestones(s.Root)
	if out.Renamed == nil {
		out.Renamed = map[string]string{}
	}
	if err != nil {
		return out, err
	}
	// Taken in after the refs, so a name-keyed ref that only now brought an old
	// file is moved to its ID in the same fetch.
	res, err := milestone.Migrate(s.Root, y)
	out.Moved = res.Moved
	out.Conflicts = append(out.Conflicts, res.Conflicts...)
	var re *milestone.RecordError
	if err != nil && !errors.As(err, &re) {
		return out, err
	}
	// After Migrate, so a file it just moved to its ID is looked at under that
	// ID. Whether "no ref here" also means none on the remote is the caller's
	// fetch to say; publishUnsent reads that off the syncer.
	published, perr := y.publishUnsent(s.Root)
	out.Published = published
	if err == nil {
		err = perr
	}
	return out, err
}

// publishUnsent queues every milestone file named after its ID that has no
// ref in this tree and no write waiting for one. Such a file was made where
// nothing could queue it — before the board had a remote, or by hand — and
// Migrate passes it by, because it only moves files without an ID. Without
// this it would stay on one disk however often that clone fetches, which is
// the one thing a milestone ref is there to prevent.
//
// It runs only when the last fetch reached the remote. Offline, a missing ref
// may be a teammate's milestone this clone has not fetched yet, and a write
// queued against no ref would be merged into theirs from an empty base when it
// is finally sent — their removals undone, nobody told.
//
// An ID carried by two files is left alone: which of them is the milestone is
// a person's call, and a ref written from either would decide it for them. A
// file that could not be read or queued does not stop the others; the first
// such failure comes back as a *milestone.RecordError after all of them.
func (y *Syncer) publishUnsent(root string) ([]string, error) {
	if y == nil || y.Usable() != nil || !y.fetched.Load() {
		return nil, nil
	}
	keys, err := y.Repo.ListMilestones()
	if err != nil {
		return nil, err
	}
	files := milestoneFiles(root)
	carriers := map[string]int{}
	for _, m := range files {
		if m.IDNamed {
			carriers[m.ID]++
		}
	}
	var sent []string
	var first error
	for _, m := range files {
		if !m.IDNamed || carriers[m.ID] != 1 || slices.Contains(keys, m.ID) || y.pendingMilestone(m.ID) {
			continue
		}
		content, err := os.ReadFile(filepath.Join(milestone.Dir(root), m.File))
		if err == nil {
			err = y.RecordMilestone(m.ID, m.File, content)
		}
		if err != nil {
			if first == nil {
				first = &milestone.RecordError{Name: m.Name, Err: err}
			}
			continue
		}
		sent = append(sent, m.Name)
	}
	return sent, first
}

// adoptOldRef merges what an older build wrote to an old name ref since the
// base recorded when its milestone moved to its ID into the ID file
// (milestone.AdoptOld). A ref that has not moved since the base is skipped
// without reading it again.
func (y *Syncer) adoptOldRef(root, name, id string, content []byte, sha string) (bool, []milestone.Conflict, error) {
	if base, ok := milestone.BaseFor(root, y, id); ok && sha != "" && sha == base.OldSHA {
		return false, nil, nil
	}
	return milestone.AdoptOld(root, y, id, name, content, sha)
}

// OldRefSHA is the tip of the ref an old milestone name had before IDs, "" when
// this tree has none. Migrate records it with the base.
func (y *Syncer) OldRefSHA(name string) string {
	if y == nil || y.Usable() != nil {
		return ""
	}
	sha, err := y.Repo.MilestoneSHA(name)
	if err != nil {
		return ""
	}
	return sha
}

// OldRefHad reports whether content is a state the ref of an old milestone
// name has carried. Such an old file is a stale copy, not an edit.
func (y *Syncer) OldRefHad(name string, content []byte) bool {
	if y == nil || y.Usable() != nil {
		return false
	}
	return y.Repo.MilestoneHad(name, content)
}

// fetch is Repo.Fetch, remembering whether it reached the remote.
func (y *Syncer) fetch() error {
	err := y.Repo.Fetch()
	if err != nil && !isOffline(err) && !errors.Is(err, gitref.ErrNoRepo) {
		// A send beside this one moved a ref while git was updating it, which
		// git reports as a failed fetch. The second one finds it moved.
		err = y.Repo.Fetch()
	}
	y.fetched.Store(err == nil)
	return err
}

// ReadJournal writes the lane changes the refs here carry into the journal. It
// runs after every fetch, and asks no network itself. On a board without a
// remote there is nothing to read: RecordLane writes those.
func (y *Syncer) ReadJournal() error {
	if y == nil || y.Store == nil || y.Usable() != nil {
		return nil
	}
	j, err := journal.In(y.Store, y.RepoState())
	if err != nil {
		return err
	}
	return j.ReadRefs(y.Repo, func(t *ticket.Ticket) bool {
		lanes, err := lane.LoadBoard(y.Store.Root, t.Board)
		if err != nil {
			return false
		}
		l := lanes.Terminal()
		return l != nil && l.ID == t.Status
	})
}

// RecordLane writes a lane change into the journal on a board without a
// remote. Where tickets travel on refs, the journal reads the change off the
// ref instead (journal.ReadRefs), which knows everybody's; written here too,
// it would stand there twice.
func (y *Syncer) RecordLane(t *ticket.Ticket, from string) {
	if y == nil || y.Store == nil || y.Usable() == nil {
		return
	}
	if j, err := journal.Of(y.Store); err == nil {
		_ = j.Add(journal.LaneChange(t, from))
	}
}

// FetchRefs brings the refs here and reports whether it did. An unreachable
// remote is not an error: whoever asks carries on without it.
func (y *Syncer) FetchRefs() bool {
	if y == nil || y.Usable() != nil {
		return false
	}
	return y.fetch() == nil
}

// HasMilestoneRef reports whether this tree has the ref of the milestone with
// this ID. A syncer that is nil or without a remote has no refs.
func (y *Syncer) HasMilestoneRef(id string) bool {
	if y == nil || y.Usable() != nil {
		return false
	}
	_, err := y.Repo.MilestoneSHA(id)
	return err == nil
}

// diskHasIDFile reports whether a file named <name>-<ID>.md for this ID lies
// on the board: the milestone has moved to its ID on this disk already.
func diskHasIDFile(root, id string) bool {
	for _, m := range milestoneFiles(root) {
		if m.ID == id && m.IDNamed {
			return true
		}
	}
	return false
}

// otherFilesWithID lists the files on the board that carry this ID under a
// file name other than file, and whether file itself is there.
func otherFilesWithID(root, id, file string) (others []diskMilestone, hadFile bool) {
	for _, m := range milestoneFiles(root) {
		switch {
		case m.ID != id:
		case m.File == file:
			hadFile = true
		default:
			others = append(others, m)
		}
	}
	return others, hadFile
}

// diskMilestone is one file under .jaira/milestones read for what its name
// says: the milestone name and ID, and whether the ID is in the file name or
// was computed for an old one.
type diskMilestone struct {
	File, Name, ID string
	IDNamed        bool
}

func milestoneFiles(root string) []diskMilestone {
	entries, err := os.ReadDir(milestone.Dir(root))
	if err != nil {
		return nil
	}
	var out []diskMilestone
	for _, e := range entries {
		base, ok := strings.CutSuffix(e.Name(), ".md")
		if !ok || e.IsDir() {
			continue
		}
		m := diskMilestone{File: e.Name()}
		m.Name, m.ID, m.IDNamed = milestone.FileIdentity(base)
		out = append(out, m)
	}
	return out
}

// Winner describes the state that beat a rejected write, read from the ref
// itself. A rejection that only says "you lost" leaves the user to go and find
// out who and what — which they cannot do without knowing the ref exists.
type Winner struct {
	ID        string `json:"id"`
	Assignee  string `json:"assignee,omitempty"`
	Status    string `json:"status,omitempty"`
	UpdatedBy string `json:"updated-by,omitempty"`
	UpdatedAt string `json:"updated-at,omitempty"`
}

// Describe renders the winner as the one line a command can print.
func (w Winner) Describe() string { return w.describe("wrote it first") }

// Beside is Describe for a write that did not lose to this one.
func (w Winner) Beside() string { return w.describe("wrote it as well") }

func (w Winner) describe(did string) string {
	who := w.UpdatedBy
	if who == "" {
		who = w.Assignee
	}
	if who == "" {
		who = "someone else"
	}
	parts := []string{who + " " + did}
	if w.Status != "" {
		parts = append(parts, "it is now in "+w.Status)
	}
	if w.Assignee != "" && !strings.EqualFold(w.Assignee, who) {
		parts = append(parts, "assigned to "+w.Assignee)
	}
	if w.UpdatedAt != "" {
		parts = append(parts, "at "+w.UpdatedAt)
	}
	return strings.Join(parts, ", ")
}

// Holds renders the same state as a statement of ownership rather than of a
// race. The two refusals are different facts and must not borrow each other's
// wording: "grace wrote it first" is about who won a push, "grace has it" is
// about who the ticket belongs to.
func (w Winner) Holds() string {
	who := w.Assignee
	if who == "" {
		who = w.UpdatedBy
	}
	if who == "" {
		who = "somebody else"
	}
	out := who + " has it"
	if w.Status != "" {
		out += ", it is in " + w.Status
	}
	return out
}

// Report is one queued write's fate, with the other side named when we lost.
type Report struct {
	outbox.Result
	Winner *Winner `json:"winner,omitempty"`
	// Root is the working tree the write was made in, when that is another
	// one than this syncer's (FlushAll).
	Root string `json:"root,omitempty"`
	// Gone is set when that working tree has been removed since.
	Gone bool `json:"gone,omitempty"`
	// Kept is the file a refused ticket write is kept in, as it was before it
	// was merged or left the queue, or a milestone's that left the queue.
	Kept string `json:"kept,omitempty"`
	// Merged is set on a refused milestone write whose edit was merged into
	// the version that won, and queued again; Conflicts are the fields both
	// sides changed, where the winner's value was kept. A ticket write sets
	// Merged too; its conflicted fields are Result.Fields, and nothing is sent
	// while there are any.
	Merged    bool                 `json:"merged,omitempty"`
	Conflicts []milestone.Conflict `json:"conflicts,omitempty"`
	// Notes are the single-value fields of a merged ticket where one side's
	// value was dropped for the other's.
	Notes []string `json:"notes,omitempty"`
	// OffBoard says somebody took the ticket off the board, so the write was
	// dropped from the queue.
	OffBoard bool `json:"off-board,omitempty"`
	// OnFile is set when the report is among the LostRaces, which tell it.
	OnFile bool `json:"-"`
	// Filed is the file name of a held ticket that is filed away here.
	Filed string `json:"filed,omitempty"`
	// Taken is set when the remote did take the write, the last one of a ticket
	// filed away, and has a change of somebody else's that the filed file lacks.
	Taken bool `json:"taken,omitempty"`
}

// listBox reads the outbox. It is a variable only so a test can make one
// listing fail in Flush while the others succeed (see export_test.go).
var listBox = (*outbox.Box).List

// Flush sends what the outbox holds and reports each entry, naming who was
// quicker for every write the remote refused.
//
// The fetch comes first, and deliberately: a queued write leases a SHA this
// clone has seen, so without fetching, the very first push would be refused
// for a race that has in fact already been resolved on the remote. Fetching
// also makes the winner readable, which is the difference between "you lost"
// and "Grace moved it to review".
//
// Every refused write is on file by the time this returns (LostRaces), a
// ticket's before it leaves the queue: a caller may show its reports or not,
// but it need not, and no caller can lose one.
func (y *Syncer) Flush() ([]Report, error) {
	if y == nil || y.Usable() != nil {
		return nil, nil
	}
	if err := y.adopted(); err != nil {
		return nil, err
	}
	entries, err := listBox(y.Box)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		// Emptied by a process that was killed before it could say so.
		y.noteWaiting()
		if locals, err := y.Repo.Locals(); err != nil || len(locals) == 0 {
			return nil, err
		}
	}
	// Before the network as well as after it: a command killed while it waits
	// for a dead connection leaves its write for the others to find.
	y.noteWaiting()
	defer y.noteWaiting()
	if err := y.fetch(); err != nil {
		// An unreachable remote is not an error here: it is the state the
		// outbox exists for. The queue stays as it is, the next command tries
		// again, and every entry says so.
		if isOffline(err) {
			reports := make([]Report, 0, len(entries))
			for _, e := range entries {
				reports = append(reports, Report{Result: outbox.Result{
					ID: e.ID, Kind: e.Kind, Op: e.Op, File: e.File, Outcome: outbox.Unsent, Err: err}})
			}
			return reports, nil
		}
		// A remote that exists but is not a repository is the opposite case:
		// no amount of waiting fixes it, and staying quiet would leave every
		// write queued with nobody told why.
		return nil, fetchError{err}
	}

	if err := y.tidyMilestoneEntries(); err != nil {
		return nil, err
	}
	queued, leases := map[string]outbox.Entry{}, map[string]string{}
	// Again: tidyMilestoneEntries may have rekeyed some. A failed listing is
	// an error, not an empty queue: an empty one would skip the merge of a
	// refused milestone write below, and the next fetch would overwrite it.
	entries, err = listBox(y.Box)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		switch e.Kind {
		case outbox.KindMilestone:
			queued[e.ID] = e
		case outbox.KindTicket, "":
			leases[e.ID] = e.Lease
		}
	}
	// An error can come with results, a refused delete among them that has
	// already left the outbox: they are reported like any other and returned
	// with it, so a caller words the reports before it looks at the error.
	results, flushErr := y.Box.Flush(sender{y.Repo, y})
	reports := make([]Report, 0, len(results))
	for _, r := range results {
		if r.Outcome == outbox.Rejected && r.Kind == outbox.KindEpic {
			r = y.rebaseEpic(r)
		}
		if r.Outcome == outbox.Rejected && r.Kind == outbox.KindRoad {
			r = y.rebaseRoad(r)
		}
		rep := Report{Result: r}
		if r.Outcome == outbox.Rejected && r.Kind == outbox.KindMilestone {
			if e, ok := queued[r.ID]; ok && y.Store == nil {
				// Its working tree is gone, and with it the file to merge into.
				if rep.Kept, err = y.Box.Keep(e.ID, []byte(e.Content)); err != nil {
					return reports, err
				}
				if err := y.fileLost(rep); err != nil {
					return reports, err
				}
				if err := y.Box.Settle(e); err != nil {
					return reports, err
				}
			} else if ok {
				rep.Merged, rep.Conflicts = y.mergeRefused(e)
			}
		}
		if lost := (lostError{}); errors.As(r.Err, &lost) { // a ticket's, on file already
			rep.Winner, rep.Kept, rep.OnFile = lost.Winner, lost.Kept, true
		} else if r.Outcome == outbox.Rejected && r.Kind == outbox.KindTicket {
			// Only a ticket has a winner to name: the lookup parses the ref's
			// content as a ticket, and a milestone or an epic file is not one.
			if w, err := y.beatenBy(r.ID, leases[r.ID]); err == nil {
				rep.Winner = w
			}
			y.mergeRefusedTicket(&rep)
		} else if r.Outcome == outbox.Rejected && rep.Kept == "" {
			// Still queued, so nothing is lost when this fails.
			_ = y.fileLost(rep)
		}
		if rep.Outcome == outbox.Held {
			rep.Filed = y.filedAs(r.ID)
		}
		if r.Outcome == outbox.Rejected && !rep.OnFile && rep.TicketLine() != "" {
			// A merged ticket write is still queued or needs no sending, so
			// nothing is lost when this fails: the caller tells the report.
			rep.OnFile = y.fileLost(rep) == nil
		}
		reports = append(reports, rep)
	}
	if flushErr != nil || unreachable(reports) {
		return reports, flushErr
	}
	orphans, err := y.sendOrphans()
	return append(reports, orphans...), err
}

// mergeRefused keeps the edit of a milestone write the remote refused, because
// a teammate wrote the ref first. Without it the next fetch would replace the
// file with the teammate's version: the edit would be gone. It is merged into
// the version that won — the ref as this clone has just fetched it — from the
// state the write was leased on (for a moving write that has no lease, the base
// recorded when the file moved), and the result is written to the file and
// queued again, leased on the winner. A field both sides changed keeps the
// winner's value and the other is written into the file as a comment; the
// file name is merged like a field (see mergedFile). It reports whether it
// merged.
//
// It runs under the milestone lock every other milestone writer takes, and the
// refused entry stays queued until the merged one replaces it (Flush keeps it);
// a write another session queued since is the newer state and is what gets
// merged. On any failure the file is left as it is and the entry stays queued.
func (y *Syncer) mergeRefused(e outbox.Entry) (bool, []milestone.Conflict) {
	unlock, err := y.Store.Lock(milestone.LockName)
	if err != nil {
		return false, nil
	}
	defer unlock()
	if now, ok := y.Box.PendingMilestone(e.ID); ok {
		e = now
	}
	file, cur, _, err := y.readMilestone(e.ID)
	if err != nil {
		return false, nil
	}
	var base []byte
	baseFile := ""
	if e.Lease != "" {
		if baseFile, base, err = y.Repo.ReadMilestoneFileAt(e.Lease); err != nil {
			base, baseFile = nil, ""
		} else {
			baseFile = milestone.SafeFile(e.ID, baseFile)
		}
	} else if b, ok := milestone.BaseFor(y.Store.Root, y, e.ID); ok {
		base = []byte(b.Content)
	}
	if e.Lease == "" && e.Migration != nil {
		// A moving write has no lease, but it carries the name the file had
		// when it moved: the name a later rename is measured against.
		baseFile = e.Migration.File
	}
	all, err := milestone.LoadAll(y.Store.Root)
	if err != nil {
		return false, nil
	}
	name := milestone.FromBytes(file, cur).Name
	merged, conflicts := milestone.Adopt(name, base, []byte(e.Content), cur, all)
	chosen, clash := mergedFile(baseFile, e.File, file)
	if clash != "" {
		c := milestone.Conflict{Milestone: name, Field: "name", Old: strconv.Quote(clash)}
		merged = milestone.NoteConflict(merged, c)
		conflicts = append(conflicts, c)
	}
	if bytes.Equal(merged, cur) && chosen == file {
		// Nothing of the edit is left to send: the winner already says it.
		_ = y.Box.Settle(e)
		return false, nil
	}
	dir := milestone.Dir(y.Store.Root)
	if err := milestone.WriteFile(y.Store.Root, chosen, merged); err != nil {
		return false, nil
	}
	others, _ := otherFilesWithID(y.Store.Root, e.ID, chosen)
	for _, o := range others {
		if o.IDNamed && !milestone.SameFile(filepath.Join(dir, o.File), filepath.Join(dir, chosen)) {
			_ = os.Remove(filepath.Join(dir, o.File))
		}
	}
	// The merged write replaces the refused one. The box keeps the lease of an
	// entry that is there, so the old one goes first, and comes back if the new
	// one cannot be queued.
	if err := y.Box.DropMilestone(e.ID); err != nil {
		return false, nil
	}
	if err := y.RecordMilestone(e.ID, chosen, merged); err != nil {
		_ = y.Box.QueueMilestone(e.ID, e.File, outbox.OpWrite, []byte(e.Content), e.Lease, e.By)
		return false, nil
	}
	return true, conflicts
}

// mergedFile is the file name a refused write is merged under: the file name
// is a field like the others. base is the name the write was leased on, local
// the name this clone wrote, winner the name on the ref now. A rename made on
// one side only is taken; one made on both sides differently keeps the winner's
// name, and the local name comes back as clash to be reported; when the base
// name is not known the winner's is kept. A moving write's base name is the
// file its migration commit carries.
func mergedFile(base, local, winner string) (file, clash string) {
	name := func(f string) string {
		n, _, _ := milestone.FileIdentity(strings.TrimSuffix(f, ".md"))
		return n
	}
	if local == "" || local == winner || base == "" {
		return winner, ""
	}
	switch {
	case winner == base:
		return local, ""
	case local == base:
		return winner, ""
	}
	return winner, name(local)
}

// tidyMilestoneEntries settles the milestone writes the queue may still hold
// from before IDs, on the refs this flush has just fetched. An entry keyed by a
// name is rekeyed to the ID of the file it names (FileIdentity: the ID in a
// <name>-<ID> key, else the one LegacyID computes) — as the file would be
// moved — unless it is the mark of a rename, which is dropped, or the ID
// already has an entry. And a first write of a milestone (no lease) that
// the fetched ref already carries, file and bytes, is dropped: two clones moved
// the same old file to the same ID, and the second one to push must not be told
// that the remote wins over a write that said the same thing.
func (y *Syncer) tidyMilestoneEntries() error {
	entries, err := listBox(y.Box)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Kind != outbox.KindMilestone {
			continue
		}
		if !milestone.IsID(e.ID) {
			if milestone.RenamedTo([]byte(e.Content)) != "" {
				if err := y.Box.Settle(e); err != nil {
					return err
				}
				continue
			}
			name, id, _ := milestone.FileIdentity(e.ID)
			if err := y.Box.RekeyMilestone(e.ID, id, name+"-"+id+".md", milestone.MigrateContent([]byte(e.Content)), ""); err != nil {
				return err
			}
			continue
		}
		if e.Lease != "" {
			continue
		}
		file, content, _, err := y.readMilestone(e.ID)
		// Only the entry compared goes: this runs outside the milestone lock,
		// and a write queued during the read above is a newer edit.
		if err == nil && file == e.File && string(content) == e.Content {
			if err := y.Box.Settle(e); err != nil {
				return err
			}
		}
	}
	return nil
}

// Pending reports an unsent write for one ticket, for the marker on a board
// card.
func (y *Syncer) Pending(id string) (outbox.Entry, bool) {
	if y == nil {
		return outbox.Entry{}, false
	}
	return y.Box.Pending(id)
}

// PendingAge is how long this ticket's write has been waiting, or zero.
func (y *Syncer) PendingAge(id string) time.Duration {
	e, ok := y.Pending(id)
	if !ok {
		return 0
	}
	return e.Age()
}

// winner reads the state now on the ref.
func (y *Syncer) winner(id string) (*Winner, error) {
	content, _, err := y.Repo.Read(id)
	if err != nil {
		return nil, err
	}
	return y.winnerIn(id, content)
}

// beatenBy is winner with the name and time of whoever wrote beside the state
// ours. The ref's own are not always theirs: a merge takes them from the later
// side, and that can be the write that is told about it. Somebody else goes
// before this user, who may have written in another tree as well.
func (y *Syncer) beatenBy(id, ours string) (*Winner, error) {
	content, sha, err := y.Repo.Read(id)
	if err != nil {
		return nil, err
	}
	w, err := y.winnerIn(id, content)
	if err != nil {
		return nil, err
	}
	for _, c := range y.Repo.WritesBeside(sha, ours) {
		content, err := y.Repo.ReadAt(id, c)
		if err != nil {
			continue // a deletion somebody put back
		}
		t, ok := decodeTicket(id, content)
		if ok && t.UpdatedBy != "" && !y.isMe(t.UpdatedBy) {
			by, err := y.winnerIn(id, content)
			if err != nil {
				return nil, err
			}
			w.UpdatedBy, w.UpdatedAt = by.UpdatedBy, by.UpdatedAt
			break
		}
	}
	return w, nil
}

func (y *Syncer) winnerIn(id string, content []byte) (*Winner, error) {
	d, err := ticket.ParseDoc(content)
	if err != nil {
		return nil, fmt.Errorf("refsync: the ref for %s is not a ticket: %w", id, err)
	}
	w := &Winner{ID: id}
	for _, f := range []struct {
		key string
		dst *string
	}{
		{ticket.FieldAssignee, &w.Assignee},
		{ticket.FieldStatus, &w.Status},
		{ticket.FieldUpdatedBy, &w.UpdatedBy},
		{ticket.FieldUpdatedAt, &w.UpdatedAt},
	} {
		if v, ok, err := d.Scalar(f.key); err == nil && ok {
			*f.dst = v
		}
	}
	w.Assignee, w.UpdatedBy = y.name(w.Assignee), y.name(w.UpdatedBy)
	return w, nil
}

// name is who as Name reports them.
func (y *Syncer) name(who string) string {
	if y.Name == nil || who == "" {
		return who
	}
	return y.Name(who)
}

// Arrival is a ticket as the ref now has it, seen from this clone.
type Arrival struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Assignee string `json:"assignee"`
	SHA      string `json:"sha"`

	// Mine says the ticket is assigned to this user. It is the whole reason
	// this exists: being handed a ticket is the event nobody currently learns
	// about.
	Mine bool `json:"mine"`

	// Changed says the ref moved since this clone last looked. A ticket that
	// has been sitting there assigned to me for a week is not news, and
	// announcing it on every fetch would train the user to ignore the thing.
	Changed bool `json:"changed"`

	// Recorded says this fetch put a new assignment for this user in the inbox:
	// the one moment it is news. A ticket that was already waiting there is not.
	Recorded bool `json:"recorded"`

	// Local says a ticket file for this id exists in the working tree. False
	// means the ticket reached this clone only on its ref — the case a
	// teammate's unmerged branch cannot deliver.
	Local bool `json:"local"`
}

// seenExists says whether this clone has fetched before: the seen-state file
// is written by every fetch, so its absence means the first one.
func (y *Syncer) seenExists() bool {
	if y.SeenPath == "" {
		return false
	}
	_, err := os.Stat(y.SeenPath)
	return err == nil
}

// assignmentEntries says what one ref change hands to me or takes from me.
// Only a change someone else made counts: my own writes, and notes on a ticket
// that is already mine, record nothing. prevSHA is the commit this clone last
// reported, "" when no fetch of any worktree of the clone saw the ticket; the old
// state is read from it. batch is the fetch that brought the change: every entry
// of one fetch carries the same one, which lets the inbox show them as one row.
// A ticket unseen so far is classified against nothing, so an assignment to me
// by someone else is news whenever its ref first arrives, whatever updated-at says.
func (y *Syncer) assignmentEntries(isMine func(string) bool, id, prevSHA string, content []byte, sha, batch string) []inbox.Entry {
	if prevSHA == sha || isMine == nil {
		return nil
	}
	now, ok := decodeTicket(id, content)
	if !ok {
		return nil
	}
	var was ticket.Ticket
	if prevSHA != "" {
		if old, err := y.Repo.ReadAt(id, prevSHA); err == nil {
			if t, ok := decodeTicket(id, old); ok {
				was = *t
			}
		}
	}
	mine := func(who string) bool { return who != "" && isMine(who) }
	entry := func(kind inbox.Kind, from string) inbox.Entry {
		return inbox.Entry{
			Key:    string(kind) + ":" + id + ":" + sha,
			Kind:   kind,
			ID:     id,
			Title:  now.Title,
			From:   y.name(from),
			At:     now.UpdatedAt,
			Batch:  batch,
			Branch: now.HandoverBranch,
			Commit: now.HandoverCommit,
		}
	}
	var out []inbox.Entry
	sender := now.AssignedBy
	if sender == "" {
		sender = now.UpdatedBy
	}
	if !mine(sender) {
		// A handover to me again: the assignee stayed me, but a new commit or a new
		// note reached the ticket from someone else, and nothing else tells me.
		// The note is the ticket's current one: the write drops it on a plain
		// assignment, so only a handover still carries one.
		handover := now.HandoverCommit != was.HandoverCommit || now.HandoverMessage != was.HandoverMessage
		if mine(now.Assignee) && (!mine(was.Assignee) || handover) {
			e := entry(inbox.Assigned, sender)
			e.Text = now.HandoverMessage
			out = append(out, e)
		}
		if mine(was.Assignee) && now.Assignee != "" && !mine(now.Assignee) {
			out = append(out, entry(inbox.Taken, sender))
		}
	}
	// A give-back or a rejection by someone else of a ticket that is mine. The
	// person who moved or rejected it is UpdatedBy or Rejected.By; back-by only
	// says whether a person or a lane sent it.
	if mine(now.Assignee) || (now.Assignee == "" && mine(now.Creator)) {
		if now.BackFrom != "" && now.BackFrom != was.BackFrom && slices.Contains([]string{"signoff", "human", "review"}, was.Status) && !mine(now.UpdatedBy) {
			e := entry(inbox.GaveBack, now.UpdatedBy)
			e.Text = giveBackWhy(now, &was)
			out = append(out, e)
		}
		if now.Rejected.Kind != "" && was.Rejected.Kind == "" && !mine(now.Rejected.By) {
			e := entry(inbox.Rejected, now.Rejected.By)
			e.Text = now.Rejected.Why
			out = append(out, e)
		}
	}
	return out
}

// giveBackWhy is the reason of a give-back: the newest progress note, when this
// change is the one that added it. A move that carried no note has no reason.
func giveBackWhy(now, was *ticket.Ticket) string {
	notes := ticket.Notes(now.Body)
	if len(notes) == 0 {
		return ""
	}
	last := notes[len(notes)-1]
	if old := ticket.Notes(was.Body); len(old) > 0 && old[len(old)-1].Raw == last.Raw {
		return ""
	}
	return last.Text
}

// refsBaselined is the inbox Seen key that says the milestone and epic refs were
// read once. Until it is there, a fetch records their tips and nothing else, so
// an upgraded board does not announce every existing milestone as new.
const refsBaselined = "refs:baselined"

// refEntries reports the milestone and epic refs that arrived since the last
// fetch, and the milestone that got its after: line since then. prev is the
// inbox Seen map; the returned tips replace the milestone and epic keys in it,
// so an unreadable ref keeps what it was.
func (y *Syncer) refEntries(prev map[string]string, batch string) ([]inbox.Entry, map[string]string) {
	base := prev[refsBaselined]
	tips := map[string]string{refsBaselined: base}
	for k, v := range prev {
		if strings.HasPrefix(k, "milestone:") || strings.HasPrefix(k, "epic:") {
			tips[k] = v
		}
	}
	// One for-each-ref per namespace, not a rev-parse per ref: a fetch costs
	// the same number of git processes however many milestones there are.
	milestones, errM := y.Repo.MilestoneHashes()
	epics, errE := y.Repo.EpicHashes()
	if errM != nil || errE != nil {
		return nil, tips
	}
	tips[refsBaselined] = "1"
	var out []inbox.Entry
	for _, name := range slices.Sorted(maps.Keys(milestones)) {
		sha := milestones[name]
		k := "milestone:" + name
		old, known := prev[k]
		tips[k] = sha
		if base == "" || old == sha {
			continue
		}
		kind := inbox.NewMilestone
		if known {
			if !y.placedSince(name, old) {
				continue
			}
			kind = inbox.Roadmap
		}
		if e, ok := y.refEntry(kind, name, sha, batch); ok {
			out = append(out, e)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(epics)) {
		sha := epics[name]
		k := "epic:" + name
		_, known := prev[k]
		tips[k] = sha
		if base == "" || known {
			continue
		}
		if e, ok := y.refEntry(inbox.NewEpic, name, sha, batch); ok {
			out = append(out, e)
		}
	}
	return out, tips
}

// placedSince reports whether milestone name gained its after: line between the
// commit old and its current tip. An unreadable file is not news.
func (y *Syncer) placedSince(name, old string) bool {
	file, was, err := y.Repo.ReadMilestoneFileAt(old)
	if err != nil {
		return false
	}
	nowFile, now, _, err := y.readMilestone(name)
	if err != nil {
		return false
	}
	return !milestone.FromBytes(file, was).Placed && milestone.FromBytes(nowFile, now).Placed
}

// refEntry is one arrival on a milestone or epic ref, sent by the author of the
// commit the ref now points at. Nothing is recorded for a change I made myself,
// or when the author cannot be read.
func (y *Syncer) refEntry(kind inbox.Kind, name, sha, batch string) (inbox.Entry, bool) {
	author, err := y.Repo.CommitAuthor(sha)
	if err != nil || y.isMe(author) {
		return inbox.Entry{}, false
	}
	return inbox.Entry{
		Key:   string(kind) + ":" + name + ":" + sha,
		Kind:  kind,
		Title: name,
		From:  y.name(author),
		At:    time.Now().UTC(),
		Batch: batch,
	}, true
}

// Mail is this user's messages in this clone, or nil when the clone has no store
// or the machine no home directory: a secret key has no place then.
func (y *Syncer) Mail() *inbox.Box {
	if y == nil || y.Repo == nil || y.Store == nil {
		return nil
	}
	home, ok := y.Store.UserDir()
	if !ok {
		return nil
	}
	return &inbox.Box{Repo: y.Repo, Home: home, Dir: y.RepoState(), Me: y.Me, Agent: identity.ByEnv(),
		Held: func() []string { return identity.Held(y.Store.Root) }}
}

// Remote is this computer towards the user's other ones, or nil where Mail is.
func (y *Syncer) Remote() *remote.Node {
	mail := y.Mail()
	if mail == nil {
		return nil
	}
	return &remote.Node{Box: mail, Repo: y.Repo}
}

// PublishKey puts this computer's message key on the people list when it is not
// there, and reports whether it did. It is done unasked, so it never fails
// loudly: offline it is tried again with the next fetch, and after a refusal, a
// missing right to push for one, not again in this process.
func (y *Syncer) PublishKey() bool {
	mail := y.Mail()
	if mail == nil || y.keyRefused.Load() {
		return false
	}
	wrote, err := mail.PublishKey()
	if err != nil && !errors.Is(err, gitref.ErrOffline) && !errors.Is(err, gitref.ErrNoRepo) && !errors.Is(err, people.ErrBusy) {
		y.keyRefused.Store(true)
	}
	return wrote
}

// decodeTicket reads a ticket file that a ref carries.
func decodeTicket(id string, content []byte) (*ticket.Ticket, bool) {
	d, err := ticket.ParseDoc(content)
	if err != nil {
		return nil, false
	}
	t, err := ticket.Decode(d, id+".md")
	return t, err == nil
}

// seen is the per-clone record of which ref SHA was last reported, so an
// arrival is announced once rather than on every fetch.
type seen map[string]string

// Incoming fetches the ticket refs and reports what they now say.
//
// It is the read half of the feature: a fetch of refs/jaira/tickets/* costs one
// round trip and needs no branch, no checkout and no merge, so a clone can be
// told "this is yours now" without anyone having pushed a branch.
func (y *Syncer) Incoming() ([]Arrival, error) {
	if y == nil || y.Usable() != nil {
		return nil, nil
	}
	if err := y.fetch(); err != nil {
		if errors.Is(err, gitref.ErrOffline) || errors.Is(err, gitref.ErrNoGit) {
			return nil, nil
		}
		return nil, err
	}
	hashes, err := y.Repo.ListHashes()
	if err != nil {
		return nil, err
	}
	ids := slices.Sorted(maps.Keys(hashes))
	contents, err := y.Repo.ReadMany(ids, hashes)
	if err != nil {
		return nil, err
	}
	// After the fetch, which may have brought a new people list.
	isMine := y.IsMine
	if y.WhoIsMe != nil {
		isMine = y.WhoIsMe()
	}
	local := y.localIDs()
	// The inbox is shared by every worktree of the clone, so the baseline is
	// decided for the repository, not for this worktree. Its Seen map says what
	// each ticket ref was at when a fetch of any worktree last read it; a nil
	// Seen means no fetch has written one yet. Then this worktree's refs-seen
	// record (a build before the inbox kept only that) gives the previous
	// commits. Only with neither is the clone fetching for the first time:
	// whatever is already assigned to it is not news, so no assignment entry is
	// recorded for it.
	var inboxSeen map[string]string
	if y.Store != nil {
		st, err := inbox.Load(y.RepoState())
		if err != nil {
			return nil, err
		}
		inboxSeen = st.Seen
	}
	known := y.loadSeen()
	prev := inboxSeen
	if prev == nil && y.seenExists() {
		prev = known
	}
	baseline := inboxSeen == nil && !y.seenExists()
	ticketSeen := make(map[string]string, len(ids))
	next := make(seen, len(ids))
	var out []Arrival
	var entries []inbox.Entry
	batch := time.Now().UTC().Format(time.RFC3339)
	mentions := y.mentionsOf(isMine, inboxSeen, batch)
	ticketSeen[mentionsSince] = mentions.since
	owned := map[string]bool{}
	titles := map[string]string{}
	for _, id := range ids {
		content, ok := contents[id]
		if !ok {
			// A ref whose tree is not a ticket is not worth failing a fetch
			// over; it is also not something this tool wrote. It still exists,
			// so what the clone last saw of it stays.
			if p, ok := prev[id]; ok {
				ticketSeen[id] = p
			}
			continue
		}
		sha := hashes[id]
		next[id] = sha
		ticketSeen[id] = sha
		a := Arrival{ID: id, SHA: sha, Changed: known[id] != sha}
		d, err := ticket.ParseDoc(content)
		if err != nil {
			continue
		}
		for _, f := range []struct {
			key string
			dst *string
		}{
			{ticket.FieldTitle, &a.Title},
			{ticket.FieldStatus, &a.Status},
			{ticket.FieldAssignee, &a.Assignee},
		} {
			if v, ok, err := d.Scalar(f.key); err == nil && ok {
				*f.dst = v
			}
		}
		titles[id] = a.Title
		if isMine != nil {
			a.Mine = isMine(a.Assignee)
		}
		if y.PR != nil {
			creator, _, _ := d.Scalar(ticket.FieldCreator)
			if mineTicket(isMine, a.Assignee, creator) {
				owned[ticket.Handle(id)] = true
			}
		}
		a.Assignee = y.name(a.Assignee)
		a.Local = local[id]
		out = append(out, a)
		if !baseline {
			entries = append(entries, y.assignmentEntries(isMine, id, prev[id], content, sha, batch)...)
			if prev[id] != sha {
				entries = append(entries, mentions.in(id, prev[id], content)...)
			}
		}
	}
	// A ref that has vanished while a file for it is still here is unfinished
	// business, not history: it is kept in the seen record so it can still be
	// reported afterwards. Forgetting it here is what made the report silent —
	// the fetch that should have raised it had already overwritten the only
	// evidence.
	for id, sha := range known {
		if _, stillThere := next[id]; !stillThere && local[id] {
			next[id] = sha
		}
	}
	mail := y.Mail()
	var msgs *inbox.Received
	if mail != nil && len(y.Me) > 0 {
		// A damaged key file or list of known keys is about messages only: it is
		// said in the inbox, and the tickets still arrive.
		if msgs, err = mail.Receive(); err != nil {
			msgs = nil
			sum := sha256.Sum256([]byte(err.Error()))
			entries = append(entries, inbox.Entry{Key: fmt.Sprintf("mail:unreadable:%x", sum[:6]), Kind: inbox.Unopened, At: time.Now().UTC(), Text: "messages cannot be read here: " + err.Error()})
		} else {
			entries = append(entries, msgs.Entries...)
		}
	}
	// Where messages cannot be read, neither can this, for the same reason.
	if node := y.Remote(); node != nil && msgs != nil {
		// As with messages: what is wrong here never keeps the tickets back.
		in, err := node.Read()
		if err != nil {
			sum := sha256.Sum256([]byte(err.Error()))
			entries = append(entries, inbox.Entry{Key: fmt.Sprintf("control:failed:%x", sum[:6]), Kind: inbox.RefusedCommand, At: time.Now().UTC(), Text: "what your other computers wrote cannot be read here: " + err.Error()})
		} else {
			entries = append(entries, in.Entries...)
		}
	}
	refs, refTips := y.refEntries(inboxSeen, batch)
	entries = append(entries, refs...)
	for k, v := range refTips {
		ticketSeen[k] = v
	}
	polled, commitPR := y.prEntries(ids, owned, titles, batch)
	entries = append(entries, polled...)
	// Recorded before the seen-state is saved: if the write fails the next
	// fetch reports the same change again, instead of it being forgotten here.
	newly := map[string]bool{}
	if y.Store != nil {
		// Written on every fetch, even with nothing new: its Seen map is the
		// baseline the next fetch of any worktree classifies against.
		added, err := inbox.RecordFetch(y.RepoState(), ticketSeen, entries...)
		if err != nil {
			return nil, err
		}
		// The poll record follows its entries: saved only once they are recorded.
		commitPR()
		if msgs != nil {
			if err := mail.Settle(msgs); err != nil {
				return nil, err
			}
			// Housekeeping on the remote: without the right to push, or with
			// the remote gone, the fetch is still a good one, and the next one
			// tries again.
			_ = mail.Sweep(msgs)
		}
		for _, e := range added {
			if e.Kind == inbox.Assigned {
				newly[e.ID] = true
			}
		}
	}
	for i := range out {
		out[i].Recorded = newly[out[i].ID]
	}
	y.saveSeen(next)
	return out, nil
}

// isMe answers for the caller's own name, falling back to a plain comparison
// when nobody told this syncer how identity works.
func (y *Syncer) isMe(who string) bool {
	if y.IsMine != nil {
		return y.IsMine(who)
	}
	return strings.EqualFold(strings.TrimSpace(who), strings.TrimSpace(y.Actor))
}

// mineTicket is a ticket of this user: assigned to them, or unassigned and
// created by them. isMine is the answer Incoming read once for the whole run.
func mineTicket(isMine func(string) bool, assignee, creator string) bool {
	if isMine == nil {
		return false
	}
	if assignee == "" {
		return creator != "" && isMine(creator)
	}
	return isMine(assignee)
}

// localPath is the file this working tree holds for a ticket, if any.
//
// Asked from the filenames rather than through Store.Load, and that is not a
// detail: Load answers for a ticket on a ref too, with no path, so using it to
// mean "is it here" would report every visible ticket as present.
func (y *Syncer) localPath(id string) (string, bool) {
	if y.Store == nil {
		return "", false
	}
	paths, err := y.Store.Paths()
	if err != nil {
		return "", false
	}
	for _, p := range paths {
		if ticket.IDFromFilename(filepath.Base(p)) == id {
			return p, true
		}
	}
	return "", false
}

// localIDs is the set of ticket ids this working tree holds a file for, read
// from the filenames alone.
func (y *Syncer) localIDs() map[string]bool {
	out := map[string]bool{}
	if y.Store == nil {
		return out
	}
	paths, err := y.Store.Paths()
	if err != nil {
		return out
	}
	for _, p := range paths {
		if id := ticket.IDFromFilename(filepath.Base(p)); id != "" {
			out[id] = true
		}
	}
	return out
}

func (y *Syncer) loadSeen() seen {
	s := seen{}
	if y.SeenPath == "" {
		return s
	}
	b, err := ticket.ReadAtomic(y.SeenPath)
	if err != nil {
		return s
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return seen{}
	}
	return s
}

// noteSeen records the ref as this clone wrote it. Without this a takeover is
// judged against the last fetch, which can predate this clone's own pull: the
// previous holder would then never be told. The shared inbox view takes the
// commit too, but only once an inbox exists, so a pull does not create one, and
// NoteSeen leaves an inbox no fetch has written as it is. A clone with no seen
// record keeps none.
func (y *Syncer) noteSeen(id, sha string) {
	if y.Store != nil && inbox.Exists(y.RepoState()) {
		_ = inbox.NoteSeen(y.RepoState(), id, sha)
	}
	if !y.seenExists() {
		return
	}
	s := y.loadSeen()
	s[id] = sha
	y.saveSeen(s)
}

// saveSeen records what was just reported. A failure here is silent on purpose:
// the worst it costs is one repeated notification, and refusing a fetch over it
// would cost the feature.
func (y *Syncer) saveSeen(s seen) {
	if y.SeenPath == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(y.SeenPath), 0o755); err != nil {
		return
	}
	if b, err := json.MarshalIndent(s, "", "  "); err == nil {
		// Atomic: a background fetch writes this while a foreground one may
		// read it, and a torn read parses as empty — losing the departures
		// this record exists to keep.
		_ = ticket.WriteAtomic(y.SeenPath, append(b, '\n'))
	}
}

// Reconciled is one ticket as the board should show it: the local file and the
// ref brought together, with the two state markers the user needs.
type Reconciled struct {
	ID string `json:"id"`

	// Content is what to show. On a clean merge it is the two sides merged; a
	// ticket that exists on only one side is that side unchanged.
	Content []byte `json:"-"`

	// Conflicts are the prose fields the merge could not settle. They are the
	// existing conflict path, not a new one: the same fields 'jaira resolve'
	// handles after a git merge.
	Conflicts []merge.Conflict `json:"conflicts,omitempty"`

	// RefOnly says the ticket reached this clone on its ref alone — it is in
	// no branch here. This is the case the whole feature exists for.
	RefOnly bool `json:"ref-only"`

	// Unsent says this clone holds a write for the ticket that has not reached
	// the remote yet.
	Unsent bool `json:"unsent"`
}

// Reconcile brings the local ticket file and the ref together for one ticket.
//
// It is deliberately not "show whichever is newer". The two sides are merged
// field by field by core/merge, which is the same resolver the git merge driver
// uses: status by progress along the lane chain (never backwards), lists by
// union, other scalars by updated-at, prose as a real conflict. A newer local
// edit must not drag a ticket back out of review because someone touched it
// after the reviewer did.
//
// The base for that merge is the ref's parent blob — the state both sides
// started from — which is available precisely because a ref commit keeps its
// leased SHA as parent.
func (y *Syncer) Reconcile(id string, lanes *lane.Set) (*Reconciled, error) {
	out := &Reconciled{ID: id}
	if y == nil {
		return out, nil
	}
	_, out.Unsent = y.Pending(id)

	var local []byte
	if path, ok := y.localPath(id); ok {
		if b, err := os.ReadFile(path); err == nil {
			local = b
		}
	}
	if y.Usable() != nil {
		out.Content = local
		return out, nil
	}
	theirs, _, err := y.Repo.Read(id)
	if err != nil {
		// No ref: the local file is the whole story.
		out.Content = local
		return out, nil
	}
	if local == nil {
		out.RefOnly = true
		out.Content = theirs
		return out, nil
	}
	base, err := y.Repo.ReadParent(id)
	if err != nil {
		// The ticket's first write has no earlier state; the two sides are all
		// there is, and core/merge treats an empty base as "both added it".
		base = local
	}
	res, err := merge.Merge(base, local, theirs, lanes)
	if err != nil {
		// A merge that cannot be performed must not blank the card: showing
		// the local file is always defensible, since it is what this clone
		// wrote.
		out.Content = local
		return out, nil
	}
	out.Content = res.Merged
	out.Conflicts = res.Conflicts
	return out, nil
}

// StaleError refuses a write that would go over something nobody here has seen
// yet. An old file is not one of the reasons: the write is made on the ref then.
type StaleError struct {
	ID string
	// Queued is the unsent write that File, the ticket file here, is not a
	// continuation of; the ref does not carry it either.
	File, Queued *ticket.Ticket
	// Deleted is set when another working tree of this clone has deleted the
	// ticket and the remote does not know yet.
	Deleted bool
	// Unsent is set when a write waits here that the ref has moved on without.
	Unsent bool
	// Neither: the last write here was refused because somebody else had taken
	// the ticket off its ref.
}

func (e *StaleError) Error() string {
	h := ticket.Handle(e.ID)
	switch {
	case e.Queued != nil:
		return fmt.Sprintf("%s: the ticket file here is not the one your unsent write was made from; writing it would drop what is queued\n"+
			"  file:   %s\n  queued: %s\n  run 'jaira pull %s' to put the queued write back into the file (what is there now is kept aside), then run this again",
			h, stateOf(e.File), stateOf(e.Queued), h)
	case e.Deleted:
		return fmt.Sprintf("%s: deleted in another worktree of this repository, which has not been sent yet; writing on would put it back\n"+
			"  run 'jaira fetch' with the remote in reach first; the write after that puts it back, if that is what you want", h)
	case e.Unsent:
		return fmt.Sprintf("%s: a write made here has not been sent, and somebody else has written the ticket since; writing on would drop yours\n"+
			"  run 'jaira fetch' with the remote in reach first: it says which version stands, then repeat your command", h)
	}
	return fmt.Sprintf("%s: the last write here was not sent, because somebody else had taken the ticket off its ref; writing on would put it back\n"+
		"  run 'jaira fetch' first; the write after that puts it back, if that is what you want", h)
}

func (e *StaleError) Unwrap() error { return ticket.ErrStale }

// stateOf is one side of a pull that brought a file up: the lane and when it was last written.
func stateOf(t *ticket.Ticket) string {
	return fmt.Sprintf("%s, updated %s", t.Status, t.UpdatedAt.UTC().Format("2006-01-02 15:04 UTC"))
}

// refTicket reads the ticket in its newest state here, sent or not, with its
// bytes and the commit they were read from, or nil when there is no ref or it
// does not hold a ticket. Whatever judges a file against them searches the
// history of that commit: another process may send meanwhile, and the file is
// then in the ref.
func (y *Syncer) refTicket(id string) (*ticket.Ticket, []byte, string) {
	l, _ := y.Repo.Local(id)
	t, content := y.ticketAt(id, l.Newest())
	return t, content, l.Newest()
}

// ticketAt reads the ticket commit sha of its ref carries, with its bytes, or
// nil when sha is "" or it does not hold a ticket.
func (y *Syncer) ticketAt(id, sha string) (*ticket.Ticket, []byte) {
	if sha == "" {
		return nil, nil
	}
	content, err := y.Repo.ReadAt(id, sha)
	if err != nil {
		return nil, nil
	}
	t := ticketOf(id, content)
	if t == nil {
		return nil, nil
	}
	return t, content
}

// ticketOf is the ticket the ref of id carries, nil when its content is none
// or says it is another one. The id in the content goes on to name files, and
// only the one in the ref's name has been through git's rules for names.
func ticketOf(id string, content []byte) *ticket.Ticket {
	t, err := parseTicket(content)
	if err != nil || !strings.EqualFold(t.ID, id) {
		return nil
	}
	return t
}

// isStale is the one definition of "older than its ref": the ref was written
// strictly after the file, or the file's bytes differ from the ref's and are a
// state the ref has carried before. The second half holds whatever the clocks
// say: a teammate's clock may run behind, older builds left several states with
// one stamp, and a ticket has no stamp until its first change. refContent is the
// ref's bytes and sha the commit they are from.
func (y *Syncer) isStale(file, ref *ticket.Ticket, refContent []byte, sha string) bool {
	if ref == nil {
		return false
	}
	// A version the remote refused never became part of the ref, whatever its
	// stamp says: writing on from it would put it over the write that won.
	if file.Doc() != nil && y.Box.Refused(file.ID) != "" {
		return !sameText(file.Doc().Bytes(), refContent)
	}
	stamped := !file.UpdatedAt.IsZero() && !ref.UpdatedAt.IsZero()
	if stamped && ref.UpdatedAt.After(file.UpdatedAt) {
		return true
	}
	if file.Doc() == nil {
		return false
	}
	b := file.Doc().Bytes()
	if !bytes.Equal(toLF(b), toLF(refContent)) && y.Box.Past(file.ID, b) {
		return true
	}
	return y.hadBefore(file.ID, b, refContent, sha)
}

// detached reports whether the file is not a continuation of the queued write
// e: writing from it would inherit that write's lease, and so put a file that
// never held a teammate's text over it. The queued bytes themselves are the
// sure case. Anything else passes only as a hand edit on top of them: not a
// state jaira moved on from, not older, and, where the write carries a
// teammate's text or is held, stamped exactly as it is. A write of ours that
// could not be queued moved the stamp on too; it is no foreign write, and is
// told apart by the record Record kept of it over this very entry.
func (y *Syncer) detached(file *ticket.Ticket, e outbox.Entry) (bool, *ticket.Ticket) {
	q, err := parseTicket([]byte(e.Content))
	if err != nil {
		return true, &ticket.Ticket{}
	}
	if file.Doc() == nil {
		return false, q
	}
	b := file.Doc().Bytes()
	if bytes.Equal(toLF(b), toLF([]byte(e.Content))) {
		return false, q
	}
	if y.Box.Past(file.ID, b) {
		return true, q
	}
	if ref, content, sha := y.refTicket(file.ID); ref != nil &&
		(bytes.Equal(toLF(b), toLF(content)) || y.hadBefore(file.ID, b, content, sha)) {
		return true, q
	}
	if file.UpdatedAt.Before(q.UpdatedAt) {
		return true, q
	}
	return (e.Merged || len(e.Held()) > 0) && !file.UpdatedAt.Equal(q.UpdatedAt) && !y.wroteUnqueued(file, e), q
}

// hadBefore reports whether file is a state the ref carried before it came to
// hold ref. Line endings do not count: a checkout with core.autocrlf holds
// every ticket with CRLF while the ref holds LF, and that is the same ticket.
// Only the history of sha, the commit ref was read from, is searched. The
// answer is cached per file and commit.
func (y *Syncer) hadBefore(id string, file, ref []byte, sha string) bool {
	lf := toLF(file)
	if bytes.Equal(lf, toLF(ref)) {
		return false
	}
	f := sha256.Sum256(file)
	key := id + string(f[:]) + sha
	y.hadMu.Lock()
	v, ok := y.hadCache[key]
	y.hadMu.Unlock()
	if ok {
		return v
	}
	v = y.Repo.HadAt(sha, file) || (len(lf) != len(file) && y.Repo.HadAt(sha, lf))
	y.hadMu.Lock()
	if y.hadCache == nil {
		y.hadCache = map[string]bool{}
	}
	y.hadCache[key] = v
	y.hadMu.Unlock()
	return v
}

// hadText reports whether the ref has or had a file, line endings aside.
func (y *Syncer) hadText(id string, file []byte) bool {
	lf := toLF(file)
	return y.Repo.HadNewest(id, file) || len(lf) != len(file) && y.Repo.HadNewest(id, lf)
}

// sameText reports whether two files differ in nothing but line endings.
func sameText(a, b []byte) bool { return bytes.Equal(toLF(a), toLF(b)) }

// Base is the state a write of a ticket is made on: the one on the ref, or nil for
// the file, when that holds something newer the ref never had - a change made by
// hand, a ticket that has no ref yet. A file that lost to somebody else's write is
// not newer. It satisfies ticket.RefStore, so every write through the store asks it.
//
// The newest state here is the yardstick, not the remote: it is what the write is
// put on top of. Reading local refs also keeps a write off the network.
//
// While a write is queued, the file has to continue it (detached), unless
// another tree has written on from it. A file that does passes whatever the ref
// says, or a held ticket whose ref moves again could be neither resolved nor
// pulled (unsent). One that does not gives way to the ref where that carries the
// queued write; elsewhere the write is refused, or it would drop what is queued.
//
// What the write is made on is remembered for Record. The newest state's bytes
// build on it. Any other file leases the state it was built on (builtOn), or
// gitref.NoBase where that is unknown: its push is refused, and merged or
// reported gone, rather than put over a state it never held.
//
// The comparison trusts clocks: after a teammate whose clock runs ahead, a file
// that is current can carry the earlier stamp. What only it holds is kept then
// (Replacing).
func (y *Syncer) Base(id string, file *ticket.Ticket) (*ticket.Ticket, error) {
	if y == nil || y.Usable() != nil {
		return nil, nil
	}
	if err := y.adopted(); err != nil {
		return nil, err
	}
	// Read before the content, the queue and the mark: whatever moves the ref
	// after this makes the lease too old, never too new.
	l, err := y.Repo.Local(id)
	if err != nil {
		return nil, err
	}
	e, waits := y.Box.Pending(id)
	// This tree's own deletion is known here, another one's is not.
	gone := l.Tip != "" && y.Repo.IsDeletion(l.Tip)
	if own := waits && e.Op == outbox.OpDelete; gone && !own {
		return nil, &StaleError{ID: id, Deleted: true}
	}
	var ref *ticket.Ticket
	var content []byte
	if sha := l.Newest(); sha != "" && !gone {
		if content, err = y.Repo.ReadAt(id, sha); err != nil {
			return nil, err
		}
		if ref = ticketOf(id, content); ref == nil {
			content = nil
		}
	}
	unsent := waits && e.Op == outbox.OpWrite
	queued := unsent && !y.writtenOn(e, l, content)
	refused := y.Box.Refused(id) != "" || file != nil && y.ofLostChain(l, file.Doc().Bytes())
	// Refused with no ref: what won was taking the ticket off. A fetch says so
	// and lifts this, and the write after it puts the ticket back knowingly.
	if refused && (l.Confirmed == "" || ref == nil && !queued) {
		return nil, &StaleError{ID: id}
	}
	onFile := false
	switch {
	case file == nil:
	case queued:
		off, q := y.detached(file, e)
		if off && !y.Repo.HadAt(l.Newest(), []byte(e.Content)) {
			return nil, &StaleError{ID: id, File: file, Queued: q}
		}
		onFile = !off
	default:
		onFile = !refused && !y.isStale(file, ref, content, l.Newest())
	}
	if onFile && ref != nil && sameText(file.Doc().Bytes(), content) {
		onFile = false // a copy of the newest state: the write goes onto the ref all the same
	}
	if onFile {
		ref = nil
	} else if unsent && ref != nil && !y.Repo.HadAt(l.Newest(), []byte(e.Content)) {
		return nil, &StaleError{ID: id, Unsent: true}
	}
	j := approval{refs: l, lease: l.Confirmed, file: content, noFile: file == nil}
	if onFile {
		j.file = file.Doc().Bytes()
	}
	switch {
	case !onFile || l.Newest() == "" && !waits || sameText(j.file, content):
		j.newest = true
	case queued || unsent && y.onTop(e, l, content):
		// It builds on the write that waits, which has the older lease and may be
		// refused, and gone from the queue, before this one is queued.
		j.lease, j.newest = e.Lease, y.onTop(e, l, content)
	default:
		// Searched from the refs as they are by now: a send between the reads
		// above put the state the file was built on there. Its stamp names it,
		// so a later ref cannot match wrongly.
		now, err := y.Repo.Local(id)
		if err != nil {
			return nil, err
		}
		newest := now.Newest()
		if now.Tip != "" && y.Repo.IsDeletion(now.Tip) {
			// This tree's own, see above: the file came back from elsewhere, and
			// takes the deletion back only where it is the state that was deleted.
			newest = y.Repo.Rev(now.Tip + "^")
		}
		switch on := y.builtOn(file, now.Newest()); {
		case on != "" && on == newest && !(waits && e.Merged):
			// Not after a merge: its file keeps the teammate's updated-by and
			// can pass for a later write of theirs.
			j.refs, j.lease, j.newest = now, now.Confirmed, true
		case y.Repo.Contains(now.Confirmed, on):
			j.lease = on
		case l.Confirmed != "" || l.Gone():
			// "" means "no ref yet" to the push, which would bring a removed
			// one back.
			j.lease = gitref.NoBase
		}
	}
	y.judged.Store(id, j)
	return ref, nil
}

// onTop reports whether the newest state here is the write e that waits, or the
// one e was made on, so that a write continuing e may go on top of it. content
// is the newest state's.
func (y *Syncer) onTop(e outbox.Entry, l gitref.Local, content []byte) bool {
	if e.Op == outbox.OpDelete {
		return l.Tip != "" && y.Repo.IsDeletion(l.Tip)
	}
	return content != nil && e.Continues(content) || l.Tip == "" && !e.Contested && e.Lease == l.Confirmed
}

// writtenOn reports whether another working tree has written on from the write e
// that waits here.
func (y *Syncer) writtenOn(e outbox.Entry, l gitref.Local, content []byte) bool {
	return !e.Continues(content) && y.Repo.HadAt(l.Newest(), []byte(e.Content))
}

// builtOn is the state behind sha a file that is not the ref's bytes was built
// on. A hand edit keeps updated-at and updated-by, so these two name it. The
// oldest such state, because jaira 0.6.13 and before left several with one
// stamp. "" for a file without a stamp, no match, or an error.
func (y *Syncer) builtOn(t *ticket.Ticket, sha string) string {
	if t.UpdatedAt.IsZero() {
		return ""
	}
	states, err := y.Repo.History(t.ID, sha)
	if err != nil {
		return ""
	}
	for _, s := range states {
		if r, err := parseTicket(s.Content); err == nil && r.UpdatedAt.Equal(t.UpdatedAt) && r.UpdatedBy == t.UpdatedBy {
			return s.SHA
		}
	}
	return ""
}

// readTicket is the ticket on the ref of id and the lease to write it under. A
// ref that carries another ticket, or none, is refused, so that no write goes
// over it. A missing ref is gitref.ErrNoRef, for the caller to word.
func (y *Syncer) readTicket(id string) (*ticket.Ticket, string, error) {
	content, lease, err := y.Repo.Read(id)
	if err != nil {
		return nil, "", err
	}
	t, err := parseTicket(content)
	if err != nil {
		return nil, "", fmt.Errorf("refsync: the ref for %s does not carry a ticket: %w", id, err)
	}
	if !strings.EqualFold(t.ID, id) {
		return nil, "", fmt.Errorf("refsync: the ref for %s does not carry that ticket", id)
	}
	t.RefOnly = true
	return t, lease, nil
}

func parseTicket(content []byte) (*ticket.Ticket, error) {
	d, err := ticket.ParseDoc(content)
	if err != nil {
		return nil, err
	}
	return ticket.Decode(d, "")
}

// ErrTaken means the ticket on the ref already belongs to somebody else.
//
// It is a separate refusal from a lost race, and both are needed. The
// compare-and-swap only rules out two writes landing in the same instant; it
// cannot say "this ticket is not yours", because a pull re-reads the ref
// immediately before writing and would therefore always hold a current lease.
// Ownership is a fact recorded in the ticket, so it is checked as one.
var ErrTaken = errors.New("refsync: the ticket already belongs to someone else")

// Pulled reports what a pull did.
type Pulled struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Path  string `json:"path,omitempty"`

	// AlreadyHere means the file was already on this machine and nothing
	// needed doing. A pull is safe to repeat, so this is a success.
	AlreadyHere bool `json:"already-here"`

	// Winner is set when the ref refused the take-over: somebody else got
	// there first, and no file was written.
	Winner *Winner `json:"winner,omitempty"`

	// Was is set when the file was already here but older than its ref, and
	// the pull brought it up: the state the file was in, beside Now, the state
	// it carries since. Nothing on the ref changes in that case, so nobody's
	// claim on the ticket does either.
	Was string `json:"was,omitempty"`
	Now string `json:"now,omitempty"`

	// Restored is set when the pull put the unsent write back into the file,
	// which was missing or was not what that write was made from.
	Restored bool `json:"restored,omitempty"`
	// Kept is where the replaced file went: with Restored, and where the remote
	// had refused the version in it, which holds writes the ref does not.
	Kept string `json:"kept,omitempty"`

	// RefGone is set when the refused write lost to somebody taking the ticket
	// off its ref: there is no version to take, and the file is left as it is.
	RefGone bool `json:"ref-gone,omitempty"`

	// TakenFrom names who the ticket was taken from, when it was taken with
	// --steal. A silent steal would leave the other person's board saying the
	// ticket is theirs, with nothing anywhere saying why it stopped being.
	TakenFrom string `json:"taken-from,omitempty"`

	// Unrejected is the rejection the ref carried, taken off by this pull: a
	// ticket rejected on its ref has no archive file for 'jaira restore', and
	// pulling it is saying it is wanted after all — out loud, never silently.
	Unrejected *ticket.Rejection `json:"unrejected,omitempty"`
}

// ErrUnsent means the file here holds a write that has not reached the remote,
// so bringing it up to the ref would throw that write away.
var ErrUnsent = errors.New("refsync: the ticket has a write here that has not been sent")

// refresh is a pull of a ticket whose file is already here: it brings a file
// that is older than the ref up to the ref, and leaves any other file alone.
//
// It overwrites rather than merges. The file is behind by definition — the ref
// was written after it — so the ref already holds everything the file does,
// and a merge could only turn the gap into conflicts. The one thing the file
// can hold that the ref does not is an unsent write, and that is refused.
//
// The fetch is best effort: offline, the local ref is still the newest state
// this clone knows of, and a repeated pull has always worked without a network.
func (y *Syncer) refresh(id, path string) (*Pulled, error) {
	out := &Pulled{ID: id, Path: path, AlreadyHere: true}
	if err := y.fetch(); err != nil && !errors.Is(err, gitref.ErrOffline) && !errors.Is(err, gitref.ErrNoGit) {
		return nil, err
	}
	unlock, err := y.Store.LockTicket(id)
	if err != nil {
		return nil, err
	}
	defer unlock()
	// Looked up again, the file may have been renamed; and by file only, not
	// Store.Load: that falls back to the ref, and a file archived meanwhile
	// would be written back.
	path, here := y.localPath(id)
	if !here {
		return nil, fmt.Errorf("%s: %w", ticket.Handle(id), ticket.ErrNotFound)
	}
	out.Path = path
	file, err := ticket.LoadFile(path)
	if err != nil {
		return nil, err
	}
	out.Title = file.Title
	refs, err := y.Repo.Local(id)
	if err != nil {
		return nil, err
	}
	// Taken off the ref by whoever won: there is no version to take, and the
	// state here may be the one that was refused.
	if out.RefGone = refs.Confirmed == "" && y.Box.Refused(id) != ""; out.RefGone {
		return out, y.Box.ClearRefused(id)
	}
	ref, content, sha := y.refTicket(id)
	lost := y.ofLostChain(refs, file.Doc().Bytes())
	if !y.isStale(file, ref, content, sha) && !(lost && ref != nil) {
		return out, y.Box.ClearRefused(id)
	}
	// Written on by another tree since, the write that waits is part of what the
	// file takes over.
	if e, pending := y.Pending(id); pending && !y.Repo.HadNewest(id, []byte(e.Content)) {
		return out, fmt.Errorf("%w: nothing was overwritten, and the ref has moved on since (%s here, %s on the ref); your next write here sends it, merged with the ref",
			ErrUnsent, stateOf(file), stateOf(ref))
	}
	// A file that lost a race holds what the ref does not: every write since
	// the last one sent, and whatever was added by hand after the refusal.
	refused := lost || y.Box.Refused(id) != ""
	if refused {
		have, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if out.Kept, err = y.Box.Keep(id, have); err != nil {
			return nil, err
		}
	}
	dst := filepath.Join(filepath.Dir(path), ticket.Filename(id, ref.Title))
	if err := ticket.InBoard(y.Store.Root, dst); err != nil {
		return nil, err
	}
	if err := y.Box.Remember(id, content, file.Doc().Bytes()); err != nil {
		return nil, err
	}
	if err := ticket.WriteAtomic(dst, content); err != nil {
		return nil, err
	}
	if err := y.Box.Hold(id, content); err != nil {
		return nil, err
	}
	// A title changed on the ref changes the filename; the old one would be a
	// second file claiming the same id.
	if dst != path {
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	}
	out.AlreadyHere = false
	out.Path, out.Title = dst, ref.Title
	out.Was, out.Now = stateOf(file), stateOf(ref)
	return out, nil
}

// restore puts the queued write back into the ticket file, when the file is
// missing or does not continue it: the queued bytes are the newest state this
// clone has, with any teammate's text merged in, and without them in the file
// neither 'resolve' nor any other write can go on. What the file held is kept
// under the state directory. It returns nil when there is nothing to restore.
func (y *Syncer) restore(id, path string) (*Pulled, error) {
	unlock, err := y.Store.LockTicket(id)
	if err != nil {
		return nil, err
	}
	defer unlock()
	// Read under the lock: a flush may have merged or sent it since.
	e, ok := y.Pending(id)
	if !ok || e.Op != outbox.OpWrite {
		return nil, nil
	}
	q, err := parseTicket([]byte(e.Content))
	if err != nil {
		return nil, fmt.Errorf("refsync: the queued write of %s cannot be read: %w", ticket.Handle(id), err)
	}
	out := &Pulled{ID: id, Title: q.Title, Path: path, Restored: true}
	if path == "" {
		if filed := y.Store.FiledAwayIDs()[id]; filed != "" {
			return nil, fmt.Errorf("%w: the ticket is filed away here; run 'jaira restore %s' first", ErrUnsent, filepath.Base(filed))
		}
		if err := os.MkdirAll(y.Store.TicketsDir(), 0o755); err != nil {
			return nil, err
		}
		out.Path = filepath.Join(y.Store.TicketsDir(), ticket.Filename(id, q.Title))
	} else {
		have, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		file, err := parseTicket(have)
		if err != nil {
			return nil, err
		}
		if off, _ := y.detached(file, e); !off {
			return nil, nil
		}
		if out.Kept, err = y.KeepAside(id, have); err != nil {
			return nil, err
		}
	}
	// It may have a teammate's text merged in.
	if err := ticket.InBoard(y.Store.Root, out.Path); err != nil {
		return nil, err
	}
	if err := ticket.WriteAtomic(out.Path, []byte(e.Content)); err != nil {
		return nil, err
	}
	return out, nil
}

// Pull takes a ticket that lives on its ref and makes it this clone's to work
// on: it claims the ticket on the ref and only then writes the file here.
//
// Two things gate it, and neither is enough alone:
//
//   - The ref's assignee. A ticket somebody else has already pulled is
//     refused with ErrTaken, naming them. This is the check that makes "one
//     clone has the file" true, because a pull re-reads the ref right before
//     writing and so would otherwise always hold a current lease.
//   - The compare-and-swap on the push. That covers the remaining case the
//     first check cannot see: two clones pulling in the same instant, each
//     having read an unassigned ticket.
//
// The order is the other half of the mechanism. The push goes first. Writing
// the file first would leave the loser holding a ticket file that belongs to
// somebody else — the duplicate this design exists to make impossible rather
// than to resolve.
//
// This is also the one write in jaira that is synchronous and does not go
// through the outbox. That is not an exception to the offline rule but a
// consequence of it: with no route to the remote there is no ref to read, so
// there is nothing to take over in the first place.
func (y *Syncer) Pull(id string, steal bool) (*Pulled, error) {
	if y == nil || y.Store == nil {
		return nil, errors.New("refsync: no board here")
	}
	if err := y.Usable(); err != nil {
		return nil, err
	}
	// Already here: a repeated pull is a successful no-op, the same as moving a
	// ticket to the lane it is already in — unless the file is behind its ref.
	// The question is whether there is a FILE, not whether the board can see
	// the ticket — it can see every ref.
	path, here := y.localPath(id)
	// A queued write comes before the ref: it is what this clone has not sent.
	// Where another tree has written on from it, that state holds it.
	if e, pending := y.Pending(id); pending && e.Op == outbox.OpWrite {
		l, err := y.Repo.Local(id)
		if err != nil {
			return nil, err
		}
		// One filed away here that is on the local ref is sent below, like any other.
		filed := !here && y.Repo.HadAt(l.Newest(), []byte(e.Content)) && y.filedAs(id) != ""
		if _, now := y.ticketAt(id, l.Newest()); !filed && !y.writtenOn(e, l, now) {
			if out, err := y.restore(id, path); out != nil || err != nil {
				return out, err
			}
		}
	} else if pending && !here {
		return nil, fmt.Errorf("%w: the ticket is being taken off the board", ErrUnsent)
	}
	if here {
		return y.refresh(id, path)
	}
	if err := y.fetch(); err != nil {
		return nil, err
	}
	if err := y.settleLocal(id); errors.Is(err, ErrGone) {
		// Pulling it is saying it is wanted: it goes back on the remote.
		if err := y.putBack(id); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	t, lease, err := y.readTicket(id)
	if err != nil {
		return nil, err
	}
	d := t.Doc()
	read := d.Bytes()
	// Before the push: a ticket that cannot be written here is not taken.
	title, _, _ := d.Scalar(ticket.FieldTitle)
	path = filepath.Join(y.Store.TicketsDir(), ticket.Filename(id, title))
	if err := ticket.InBoard(y.Store.Root, path); err != nil {
		return nil, err
	}
	holder, _, _ := d.Scalar(ticket.FieldAssignee)
	if strings.TrimSpace(holder) != "" && !y.isMe(holder) && !steal {
		out := &Pulled{ID: id}
		if w, wErr := y.winner(id); wErr == nil {
			out.Winner = w
		}
		return out, fmt.Errorf("%w: %s has it", ErrTaken, holder)
	}
	stolenFrom := ""
	if h := strings.TrimSpace(holder); h != "" && !y.isMe(h) {
		// Taken with --steal. Recorded on the ticket itself, because the ref is
		// the only thing the other person will fetch, and a note there is the
		// only place they can read why the ticket left them.
		stolenFrom = y.name(h)
		if err := ticket.AppendNote(d, fmt.Sprintf("%s took this ticket over from %s", y.Actor, stolenFrom), time.Now(), y.Actor); err != nil {
			return nil, err
		}
	}
	var unrejected *ticket.Rejection
	if was, derr := ticket.Decode(d, ""); derr == nil && was.Rejected.Kind != "" {
		r := was.Rejected
		unrejected = &r
		if _, err := ticket.Unreject(d); err != nil {
			return nil, err
		}
		if err := ticket.AppendNote(d, fmt.Sprintf("%s pulled this ticket back; the rejection by %s (%s: %s) is taken off", y.Actor, r.By, r.Kind, ticket.HideHomeIn(r.Why)), time.Now(), y.Actor); err != nil {
			return nil, err
		}
	}
	if err := d.SetScalar(ticket.FieldAssignee, y.Actor); err != nil {
		return nil, err
	}
	// Who put the name there, as Store.Mutate records it: the receiver of a
	// taken-over ticket reads "from -> to", and the previous holder's 'taken'
	// entry names the taker as its sender. Only when the name changed: a pull by
	// the holder keeps the record of who handed the ticket over.
	if !y.isMe(holder) {
		if err := d.SetScalar(ticket.FieldAssignedBy, y.Actor); err != nil {
			return nil, err
		}
		// The note the holder was handed with was for the holder, not for us.
		if err := d.Remove(ticket.FieldHandoverMessage); err != nil {
			return nil, err
		}
	}
	if err := ticket.Touch(d, time.Now()); err != nil {
		return nil, err
	}
	if err := ticket.TouchBy(d, y.Actor); err != nil {
		return nil, err
	}
	taken := d.Bytes()

	sha, err := y.Repo.Write(id, taken, lease)
	if err != nil {
		if errors.Is(err, gitref.ErrRaceLost) {
			out := &Pulled{ID: id}
			if w, wErr := y.winner(id); wErr == nil {
				out.Winner = w
			}
			return out, err
		}
		return nil, err
	}
	y.recordMentions(id, read)
	y.noteSeen(id, sha)

	if err := os.MkdirAll(y.Store.TicketsDir(), 0o755); err != nil {
		return nil, err
	}
	// Written with the bytes the remote accepted, not with a freshly built
	// document: what is on the board here and what the team sees on the ref are
	// then the same file, byte for byte.
	if err := ticket.WriteAtomic(path, taken); err != nil {
		return nil, err
	}
	if err := y.Box.Hold(id, taken); err != nil {
		return nil, err
	}
	return &Pulled{ID: id, Title: title, Path: path, TakenFrom: stolenFrom, Unrejected: unrejected}, nil
}

// Export writes the ticket's file here as its ref has it, sent or not, for a commit
// to carry, and returns its path. A file that holds something the ref never had is
// kept first (Kept). gitref.ErrNoRef when there is nothing to write.
func (y *Syncer) Export(id string) (string, error) {
	if y == nil || y.Store == nil {
		return "", errors.New("refsync: no board here")
	}
	unlock, err := y.lockTicket(id)
	if err != nil {
		return "", err
	}
	defer unlock()
	if at := y.Store.FiledAwayIDs()[id]; at != "" {
		return "", fmt.Errorf("the ticket is filed away here: %s", at)
	}
	content, _, err := y.Repo.ReadNewest(id)
	if err != nil {
		return "", err
	}
	t := ticketOf(id, content)
	if t == nil {
		return "", fmt.Errorf("refsync: the ref for %s does not carry that ticket", id)
	}
	if t.Rejected.Kind != "" {
		return "", ticket.ErrRejected
	}
	path, ok := y.localPath(id)
	if !ok {
		path = filepath.Join(y.Store.TicketsDir(), ticket.Filename(id, t.Title))
	}
	if err := ticket.InBoard(y.Store.Root, path); err != nil {
		return "", err
	}
	if ok {
		have, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		if sameText(have, content) {
			return path, nil
		}
		if file, err := y.Store.LoadFile(id); err == nil {
			_, err = y.Replacing(file)
			if err != nil {
				return "", err
			}
		} else if kept, err := y.Box.Keep(id, have); err != nil { // no ticket any more
			return "", err
		} else if y.Kept != nil {
			y.Kept(id, kept)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := ticket.WriteAtomic(path, content); err != nil {
		return "", err
	}
	return path, y.Box.Hold(id, content)
}

// Released reports what a release did.
type Released struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Removed string `json:"removed,omitempty"`

	// NotYours is set when the ticket is not this user's to release. Handing
	// somebody else's work back is not a thing one person decides for another.
	NotYours *Winner `json:"not-yours,omitempty"`
}

// Release hands a ticket back: it clears the assignee on the ref and removes
// the file from this clone, in that order.
//
// It is the other half of Pull, and without it an assignment is a reservation
// nobody can give back. The order matters for the same reason: the ref is
// cleared first, so a failure leaves the ticket still yours rather than
// unowned-but-still-on-your-disk.
//
// The local file is removed rather than kept, because keeping it would put a
// second copy of a ticket somebody else may now pull into a branch — the
// duplicate this whole design exists to make impossible. Nothing is lost: the
// ref carries the bytes, and the work already committed stays in the history.
func (y *Syncer) Release(id string, force bool) (*Released, error) {
	if y == nil || y.Store == nil {
		return nil, errors.New("refsync: no board here")
	}
	if err := y.Usable(); err != nil {
		return nil, err
	}
	// Releasing removes the file, and a queued write would be left with none.
	// One on the local ref is sent first; a held one, or one made on an older
	// state, is not there.
	unsent := fmt.Errorf("%w: send it ('jaira fetch') or resolve it first, then release", ErrUnsent)
	if e, pending := y.Pending(id); pending && (e.Op != outbox.OpWrite || !y.Repo.HadNewest(id, []byte(e.Content))) {
		return nil, unsent
	}
	if err := y.fetch(); err != nil {
		return nil, err
	}
	if err := y.settleLocal(id); err != nil {
		return nil, err
	}
	if _, pending := y.Pending(id); pending {
		return nil, unsent
	}
	t, lease, err := y.readTicket(id)
	if err != nil {
		return nil, err
	}
	d := t.Doc()
	holder, _, _ := d.Scalar(ticket.FieldAssignee)
	if strings.TrimSpace(holder) != "" && !y.isMe(holder) && !force {
		out := &Released{ID: id}
		if w, wErr := y.winner(id); wErr == nil {
			out.NotYours = w
		}
		return out, fmt.Errorf("%w: %s has it", ErrTaken, holder)
	}
	if err := d.SetScalar(ticket.FieldAssignee, ""); err != nil {
		return nil, err
	}
	if err := ticket.Touch(d, time.Now()); err != nil {
		return nil, err
	}
	if err := ticket.TouchBy(d, y.Actor); err != nil {
		return nil, err
	}
	if _, err := y.Repo.Write(id, d.Bytes(), lease); err != nil {
		return nil, err
	}

	title, _, _ := d.Scalar(ticket.FieldTitle)
	out := &Released{ID: id, Title: title}
	if path, ok := y.localPath(id); ok {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return out, err
		}
		out.Removed = path
	}
	return out, nil
}

// noFile refuses a ticket with a file here (ErrHasFile): that one is written
// through the store. Asked after a fetch, another process may have pulled it.
func (y *Syncer) noFile(id string) error {
	_, err := y.Store.LoadFile(id)
	if errors.Is(err, ticket.ErrNotFound) {
		// A file named for the ticket that does not read still refuses.
		path, here := y.localPath(id)
		if !here {
			return nil
		}
		_, err = ticket.LoadFile(path)
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("%w: %s", ErrHasFile, ticket.Handle(id))
}

// Rewrite applies change to a ticket that lives only on its ref, as ticket.Store's
// Mutate does, but on the remote's state and at once: Mutate leaves the write
// waiting for the next send. A ticket with a file here is refused (ErrHasFile),
// and so is a write still queued here (ErrUnsent).
//
// Synchronous like Release and Reject, for their reason. Nothing is written
// when change refuses or the push does: gitref.ErrRaceLost says somebody else
// wrote the ref in between, any other error that the remote did not take it.
func (y *Syncer) Rewrite(id string, change func(*ticket.Ticket) error) (*ticket.Ticket, error) {
	if err := y.fetchUnqueued(id); err != nil {
		return nil, err
	}
	if err := y.noFile(id); err != nil {
		return nil, err
	}
	t, lease, err := y.readTicket(id)
	if errors.Is(err, gitref.ErrNoRef) {
		return nil, fmt.Errorf("%s: %w", ticket.Handle(id), ticket.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	d := t.Doc()
	if err := ticket.Amend(t, y.Actor, change); err != nil {
		return nil, err
	}
	if _, err := y.Repo.Write(id, d.Bytes(), lease); err != nil {
		return nil, y.pushRefused(id, lease, err)
	}
	out, err := ticket.Decode(d, "")
	if err != nil {
		return nil, err
	}
	out.RefOnly = true
	return out, nil
}

// fetchUnqueued fetches before a write that has to be made on the remote's state
// of ticket id; one still queued here is refused, and what another working tree
// has not sent goes first.
func (y *Syncer) fetchUnqueued(id string) error {
	if y == nil || y.Store == nil {
		return errors.New("refsync: no board here")
	}
	if err := y.Usable(); err != nil {
		return err
	}
	if _, ok := y.Pending(id); ok {
		return fmt.Errorf("%w: send it first ('jaira fetch' sends what is queued)", ErrUnsent)
	}
	if err := y.fetch(); err != nil {
		return err
	}
	return y.settleLocal(id)
}

// FetchBehind fetches before a write of ticket id, whose file here is older than
// its ref. The ref has to stand after it: the write would put it back.
func (y *Syncer) FetchBehind(id string) error {
	if err := y.fetch(); err != nil {
		return err
	}
	l, err := y.Repo.Local(id)
	if err == nil && l.Newest() == "" {
		err = fmt.Errorf("%s: %w", ticket.Handle(id), ticket.ErrNotFound)
	}
	return err
}

// pushRefused is what a push refused with err means: a server's own refusal
// looks like a lost race until the ref is read again.
func (y *Syncer) pushRefused(id, lease string, err error) error {
	if errors.Is(err, gitref.ErrRaceLost) {
		if _, _, rerr := (sender{y.Repo, y}).refused(id, lease, err); rerr != nil {
			return rerr
		}
	}
	return err
}

// ErrHasFile means a write straight on the ref met a ticket with a file here: it
// is written through the store.
var ErrHasFile = errors.New("refsync: the ticket has a file here")

// ErrAlreadyRejected means the ref already carries a rejection.
var ErrAlreadyRejected = errors.New("refsync: the ticket is already rejected")

// Reject writes a rejection onto a ticket that lives only on its ref, and
// leaves it there: fetch, read, stamp, write back under the lease of what was
// read.
//
// A person who says "not this, because ..." should not have to pick a branch
// for the ticket's archive file first. Pulled into whatever checkout they stand
// in, the file would travel in that branch's pull request, the work of an
// unrelated ticket. On the ref, everybody sees the rejection after their next
// fetch, and Store.List keeps it off every board.
//
// Synchronous like Pull and Release, for their reason: there is nothing to
// reject without a ref to read. It fetches first, so a stale local copy is
// never the state stamped. A push the remote refuses because the ref moved
// since the fetch is gitref.ErrRaceLost, and nothing is written.
//
// The assignee goes with it, and the one it had is returned as heldBy: on a
// ref an assignee does not say whether anybody pulled the ticket — a ticket
// gets one to leave the backlog — so it refuses nothing, but left in place it
// would make the way back, 'jaira pull', refuse everybody else as "taken".
//
// Each check is asked of the ticket as read, and one that refuses writes nothing.
func (y *Syncer) Reject(id, kind, why, duplicateOf string, now time.Time, check ...func(*ticket.Ticket) error) (rejected *ticket.Ticket, heldBy string, err error) {
	if err := y.fetchUnqueued(id); err != nil {
		return nil, "", err
	}
	if err := y.noFile(id); err != nil {
		return nil, "", fmt.Errorf("%w; reject it through the store", err)
	}
	t, lease, err := y.readTicket(id)
	if errors.Is(err, gitref.ErrNoRef) {
		return nil, "", fmt.Errorf("%s: %w", ticket.Handle(id), ticket.ErrNotFound)
	}
	if err != nil {
		return nil, "", err
	}
	d := t.Doc()
	if t.Rejected.Kind != "" {
		return t, "", fmt.Errorf("%s: %w (%s by %s)", ticket.Handle(id), ErrAlreadyRejected, t.Rejected.Kind, y.name(t.Rejected.By))
	}
	for _, c := range check {
		if err := c(t); err != nil {
			return nil, "", err
		}
	}
	heldBy = y.name(strings.TrimSpace(t.Assignee))
	if err := ticket.StampRejection(t, kind, why, y.Actor, duplicateOf, now); err != nil {
		return nil, "", err
	}
	if err := d.SetScalar(ticket.FieldAssignee, ""); err != nil {
		return nil, "", err
	}
	if err := ticket.Touch(d, now); err != nil {
		return nil, "", err
	}
	if err := ticket.TouchBy(d, y.Actor); err != nil {
		return nil, "", err
	}
	if _, err := y.Repo.Write(id, d.Bytes(), lease); err != nil {
		return nil, "", err
	}
	rejected, err = ticket.Decode(d, "")
	return rejected, heldBy, err
}

// HeldByWarning is what a rejection on the ref says about the assignee Reject
// took off: if that person pulled the ticket, a file in their checkout is
// behind the ref now. 'jaira reject' and R on the board say it alike.
func HeldByWarning(handle, heldBy string) string {
	return fmt.Sprintf("%s was assigned to %s. If it was pulled into a checkout, that file is behind the ref now: "+
		"after a fetch there, the card is off that board and the next write is refused",
		handle, heldBy)
}

// Extra hands the store the tickets this board can see but has no file for —
// the ones still travelling on their refs, unpulled. It satisfies
// ticket.TicketSource.
//
// This is what keeps 'jaira list', 'jaira next', the board and the task mirror
// showing the whole board once an unworked ticket lives only on its ref. They
// all read through the store, so none of them has to know that refs exist.
func (y *Syncer) Extra(have map[string]bool) ([]*ticket.Ticket, error) {
	r, err := y.ReadRefs()
	if err != nil {
		return nil, err
	}
	return r.Extra(have)
}

// Extra is Syncer.Extra as of this reading.
func (r *Refs) Extra(have map[string]bool) ([]*ticket.Ticket, error) {
	if r == nil || r.of == nil {
		return nil, nil
	}
	y, hashes := r.y, r.newest()
	// Read from the filenames, never through Store.Load: Load falls back to
	// this very function for a ticket with no file, and asking it here would
	// recurse.
	local := y.localIDs()

	// A ticket filed away here is off this board on purpose. Its ref outlives
	// the filing — it goes when the ticket lands in a landing branch — so
	// without this the logbook would hand every finished ticket straight back
	// as a card, which is the opposite of what filing it meant.
	filed := map[string]bool{}
	if y.Store != nil {
		for id := range y.Store.FiledAwayIDs() {
			filed[id] = true
		}
	}
	y.extraMu.Lock()
	defer y.extraMu.Unlock()
	if y.extraCache == nil {
		y.extraCache = map[string]extraEntry{}
	}
	for id := range y.extraCache {
		if _, listed := hashes[id]; !listed {
			delete(y.extraCache, id)
		}
	}
	var kept, wanted []string
	// By id: the order List gave, which callers have always seen.
	for _, id := range slices.Sorted(maps.Keys(hashes)) {
		if have[id] {
			continue
		}
		if local[id] || filed[id] {
			// Either a file for it exists here — the file is the board's copy,
			// and the ref is not a second ticket — or it has been filed away,
			// which means it left this board deliberately.
			continue
		}
		kept = append(kept, id)
		if e, ok := y.extraCache[id]; ok && e.hash == hashes[id] {
			continue
		}
		wanted = append(wanted, id)
	}
	if err := y.decodeRefs(wanted, hashes); err != nil {
		return nil, err
	}
	var out []*ticket.Ticket
	for _, id := range kept {
		if e, ok := y.extraCache[id]; ok && e.t != nil {
			out = append(out, e.t.Clone())
		}
	}
	return out, nil
}

// Ahead reports, for each of the given ticket files, the ticket its ref
// carries when the ref is ahead of the file — "ahead" exactly as pull and
// Base judge it (isStale). It satisfies ticket.AheadSource.
//
// It costs one 'git for-each-ref' and reads only refs whose hash it has not
// decoded before, sharing Extra's cache: a hash is a content address.
func (y *Syncer) Ahead(files []*ticket.Ticket) map[string]*ticket.Ticket {
	if len(files) == 0 {
		return nil
	}
	r, err := y.ReadRefs()
	if err != nil {
		return nil
	}
	return r.Ahead(files)
}

// Ahead is Syncer.Ahead as of this reading.
func (r *Refs) Ahead(files []*ticket.Ticket) map[string]*ticket.Ticket {
	if r == nil || r.of == nil || len(files) == 0 {
		return nil
	}
	y, refs, hashes := r.y, r.of, r.newest()
	y.extraMu.Lock()
	defer y.extraMu.Unlock()
	if y.extraCache == nil {
		y.extraCache = map[string]extraEntry{}
	}
	var wanted []string
	for _, f := range files {
		if h, ok := hashes[f.ID]; ok && y.extraCache[f.ID].hash != h {
			wanted = append(wanted, f.ID)
		}
	}
	if err := y.decodeRefs(wanted, hashes); err != nil {
		return nil
	}
	out := map[string]*ticket.Ticket{}
	for _, f := range files {
		e, ok := y.extraCache[f.ID]
		if !ok || e.t == nil || e.hash != hashes[f.ID] {
			continue
		}
		l := refs[f.ID]
		if y.isStale(f, e.t, e.content, e.hash) || f.Doc() != nil && y.ofLostChain(l, f.Doc().Bytes()) {
			// A write still queued here is not behind: pull refuses it
			// (ErrUnsent) and the next send settles it, so the card keeps
			// the file and its unsent mark rather than asking for a pull
			// that will not happen. Where the newest state here was made on
			// the write, sent or not, it is part of what the ref says.
			if e, pending := y.Pending(f.ID); pending && !y.Repo.HadAt(l.Newest(), []byte(e.Content)) {
				continue
			}
			out[f.ID] = e.t.Clone()
		}
	}
	return out
}

// Overtaken reports a file with a write still queued whose ref somebody else
// has moved past it. Ahead does not call that behind, so a screen shows the
// file, and whoever decides there has not seen what the ref says.
func (y *Syncer) Overtaken(file *ticket.Ticket) bool {
	if y == nil || y.Usable() != nil {
		return false
	}
	l, err := y.Repo.Local(file.ID)
	if err != nil {
		return false
	}
	if l.Tip != "" { // what every screen here shows, whichever tree wrote it
		return l.Confirmed != "" && !y.Repo.Contains(l.Tip, l.Confirmed)
	}
	if _, pending := y.Pending(file.ID); !pending {
		return false
	}
	ref, content := y.ticketAt(file.ID, l.Confirmed)
	return y.isStale(file, ref, content, l.Confirmed)
}

// decodeRefs reads the wanted refs in one git invocation and caches each
// decoded ticket under its hash. The caller holds extraMu.
func (y *Syncer) decodeRefs(wanted []string, hashes map[string]string) error {
	contents, err := y.Repo.ReadMany(wanted, hashes)
	if err != nil {
		return err
	}
	for _, id := range wanted {
		content, ok := contents[id]
		if !ok {
			delete(y.extraCache, id)
			continue
		}
		y.extraCache[id] = extraEntry{hash: hashes[id], t: ticketOf(id, content), content: content}
	}
	return nil
}

// Departure is a ticket whose ref is gone while the file is still here.
type Departure struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Path  string `json:"path"`

	// Unsent says a change the remote never took is still here on the local ref.
	// Path is empty then when no file is.
	Unsent bool `json:"unsent,omitempty"`
}

// Departed reports tickets somebody else has taken off the board while a file
// for them is still sitting here.
//
// The signal is a ref that this clone has seen before and cannot see now.
// Deleting the ref is exactly what logging or archiving a ticket does, so its
// absence is the board saying "this is finished elsewhere". Without noticing
// it, the next merge keeps both paths and the ticket lives twice — closed for
// its owner, open here.
//
// Nothing is moved. Which of the two is right is a question for the person, and
// a tool that guessed would sometimes reopen finished work; the caller reports
// this and names the command that settles it.
//
// A failure to list the refs is an error, never an empty list: read as "no
// refs", a passing git hiccup (a lock, a broken ref) would report every ticket
// this clone has seen as gone.
func (y *Syncer) Departed() ([]Departure, error) {
	if y == nil || y.Store == nil || y.Usable() != nil {
		return nil, nil
	}
	var out []Departure
	refs, err := y.Repo.States()
	if err != nil {
		return nil, fmt.Errorf("listing ticket refs: %w", err)
	}
	for id, l := range refs {
		if !l.Gone() {
			continue
		}
		d := Departure{ID: id, Unsent: true}
		d.Path, _ = y.localPath(id)
		if t, _, _ := y.refTicket(id); t != nil {
			d.Title = t.Title
		}
		out = append(out, d)
	}
	for id := range y.loadSeen() {
		if refs[id].Confirmed != "" || refs[id].Gone() {
			continue
		}
		path, ok := y.localPath(id)
		if !ok {
			continue // gone from the refs and not here either: nothing to say
		}
		d := Departure{ID: id, Path: path}
		if t, err := y.Store.Load(id); err == nil {
			d.Title = t.Title
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ForgetDeparted drops a ticket from the seen record, so it stops being
// reported once the person has dealt with it.
func (y *Syncer) ForgetDeparted(id string) {
	if y == nil {
		return
	}
	seen := y.loadSeen()
	if _, ok := seen[id]; !ok {
		return
	}
	delete(seen, id)
	y.saveSeen(seen)
}

// Stranded is a ticket that was finished here and has not arrived anywhere
// everybody can see it.
type Stranded struct {
	ID    string        `json:"id"`
	Title string        `json:"title"`
	Path  string        `json:"path"`
	Since time.Duration `json:"-"`
	Days  int           `json:"days"`
}

// Stranded reports tickets filed away here whose ref is still standing because
// they have not landed in any landing branch.
//
// This is the cost of not deleting a ref at filing time, and it has to be
// visible: a branch that is never merged would otherwise keep its ref for
// ever, and the board would carry a finished ticket nobody can account for.
// Naming it is the whole fix — 'jaira snapshot --drop' is the way out, and it
// is deliberately a person's decision.
func (y *Syncer) Stranded(landing []string, grace time.Duration) []Stranded {
	if y == nil || y.Store == nil || y.Usable() != nil || len(landing) == 0 {
		return nil
	}
	if grace <= 0 {
		grace = 7 * 24 * time.Hour
	}
	hashes, err := y.Repo.ListHashes()
	if err != nil {
		return nil
	}
	var out []Stranded
	for id, path := range y.Store.FiledAwayIDs() {
		if _, ok := hashes[id]; !ok {
			continue // no ref: it has already been cleared
		}
		fi, err := os.Stat(path)
		if err != nil {
			continue
		}
		age := time.Since(fi.ModTime())
		if age < grace {
			continue
		}
		// Last, because it walks the history once per ticket and branch.
		if y.Repo.Landed(id, landing) != "" {
			continue // arrived; the next snapshot run clears the ref
		}
		st := Stranded{ID: id, Path: path, Since: age, Days: int(age.Hours() / 24)}
		if t, err := y.Store.Load(id); err == nil {
			st.Title = t.Title
		}
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
