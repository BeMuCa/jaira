// Package tui renders the board.
//
// The TUI is a peer of the CLI, not a wrapper around it: both link the same core
// packages directly. Shelling out to the binary for every keypress would add
// process overhead to an interaction that must feel instant, and would mean two
// different paths into the store — exactly the drift the single-write-path rule
// exists to prevent. Every mutation here goes through the same core calls the
// CLI uses, so the gates apply identically.
package tui

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/BeMuCa/jaira/core/boardwatch"
	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/move"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/pr"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/road"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/shortpath"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
)

type mode int

const (
	modeBoard mode = iota
	modeDetail
	modeFilter
	modeHelp
	modeMove
	modeCreate
	modeMessage
	modeProjects
	modeEdit
	modePipeline
	modeLanes
	modeLaneFocus
	modeSettings
	modeDefaultBoard
	modeDelete
	modeReject
	modeSendBack
	modeSettle
	modeHand
	modeDropBoard
	modeLegend
	modeMilestones
	modeLinks
	modeUsers
	modeLayer
	modeReleaseNotes
	modeComms
	modeBoards
)

// Model is the board's state.
type Model struct {
	// GoOn has the worker of a ticket go on that was given back, on whichever computer it
	// runs, and returns what the person has to know. It may take minutes, so it runs off
	// the update loop. nil does nothing.
	GoOn func(root, id string) (problem string)
	// givenBack is the ticket GoOn is due for.
	givenBack string

	store *ticket.Store
	lanes *lane.Set

	// tags is the board's colour registry (.jaira/tags), loaded once per
	// reload alongside lanes and tickets rather than once per card — the
	// registry is one small file shared by every card on the board, not a
	// per-card fact.
	tags *tag.Registry

	// milestones is the board's planning groups (.jaira/milestones), loaded
	// once per reload beside the tags, and mstones is the index running the
	// other way — from a ticket id to the groups holding it, which is the
	// direction a card and the filter both need and the files do not give.
	milestones []*milestone.Milestone
	mstones    milestone.Index
	// roads are the swimlane names of the roadmap, oldest first. They live on
	// their refs; without refs there are none, and the lanes are named Road-n.
	roads []*road.Road
	// users is the user picker's list, built when the picker opens.
	users []userRow
	// pick is the cursor and the ticks of the open picker, u's or M's; see
	// ticks.go.
	pick tickPicker

	tickets []*ticket.Ticket
	cols    []column

	// logged is the logbook of the last logbook-days days, newest first, and
	// loggedDay marks its cards — by file path — with the day they were filed.
	// See logbook.go.
	logged    []ticket.Logged
	loggedDay map[string]time.Time

	laneIdx int
	cardIdx int

	mode   mode
	filter string
	// boardName is which of the repository's boards is shown: "" is today's,
	// .jaira/lanes/, otherwise a directory under .jaira/boards/. shift+up/down
	// steps through the active ones, and the window b opens picks any.
	boardName string
	// boards is the window b opens on the board; see boardwindow.go.
	boards boardsWindow
	// allTickets is every board's tickets, m.tickets only the shown board's:
	// a blocker or a parent may sit on another board, and the link index has
	// to find it.
	allTickets []*ticket.Ticket
	input      string // shared line-editor buffer for filter/create
	message    string
	isErr      bool
	warnings   []string

	// scroll tracks the first visible card per lane so long lanes can be paged
	// without losing the cursor.
	scroll map[string]int

	// darkBG says which way the selection fill has to go to read as "one step
	// off the background". Bubble Tea reports it on start and again whenever
	// the terminal's background changes; a terminal that answers neither leaves
	// the dark default, which is what the rest of the palette already assumes.
	darkBG bool

	// anim runs the snake round the cards being worked (snake.go); off, it
	// stands still. On by default. Session-only, for the same reason thinEmpty
	// is — see the note there.
	anim bool
	// animStart is the clock the snake's position is read from, animPhase that
	// position as of the last frame, and animPending that a frame is already
	// on its way, so a second loop is never started beside the first.
	animStart   time.Time
	animPhase   int
	animPending bool
	// lastRender is how long the last View took; the frame loop spaces its
	// frames by it.
	lastRender time.Duration
	// liveClaims holds the tickets whose claim is past its lease but whose
	// agent process is still running here, read on every reload.
	liveClaims map[string]bool

	// trueColor says the terminal can show 24-bit colour, which decides how a
	// milestone bubble's fill is mixed. Reported by Bubble Tea on start; a
	// terminal that says nothing is treated as palette-only, the safe direction.
	trueColor bool

	// detailScroll is the first visible line of the open ticket. The detail pane
	// is the one view whose content has no upper bound — several checklists, a
	// body, notes — so it is the one view that must be clipped to the window and
	// scrolled rather than rendered whole.
	detailScroll int
	// derivedFor/derivedShas memoise one git derivation per open ticket: the
	// sign-off screen falls back to deriving commits when none are recorded
	// (the normal case — only done demands recording), and doing that per
	// render would shell out on every keypress.
	derivedFor  string
	derivedShas []string
	// diffFor is the ticket whose diff is loaded, diffRows its patch, diffNote
	// where the patch came from, diffDir the checkout 'o' opens files in and
	// diffNotice what the pane says when there are no rows. diffScroll is the
	// top row of the diff pane and diffFocus gives it the keys. diffSel is the
	// selected file and diffOpen the file whose rows show, -1 for none. diffScrollFor
	// is the ticket those two belong to: a reload clears diffFor but keeps the
	// scroll, and only a different ticket resets it. diffOpened is the 'o'
	// confirmation in the diff title; like copied it clears on the next key.
	diffFor       string
	diffRows      []diffRow
	diffNote      string
	diffDir       string
	diffNotice    paneNotice
	diffScroll    int
	diffHScroll   int
	diffFocus     bool
	diffSel       int
	diffOpen      int
	diffScrollFor string
	diffOpened    string
	diffOpenErr   bool
	// diffLeftW is the ticket column's width once the divider has been dragged, and
	// diffDrag says a drag is under way.
	diffLeftW int
	diffDrag  bool

	// detail holds the fully loaded ticket, since the board only reads
	// frontmatter for speed.
	detail *ticket.Ticket

	// detailFrom is the mode the detail pane was opened from, so backing out of
	// it returns there instead of always landing on the board. It defaults to
	// modeBoard, which is correct for every caller that predates modeLaneFocus.
	detailFrom mode

	// returnTo is the same idea for the overlays — the move picker and a
	// message. A dialog is not a reason to lose the page you were on, and a
	// refusal you can act on is worth nothing if acting on it moves you
	// somewhere else. Zero value is modeBoard, which is what these dismissed to
	// before.
	returnTo mode

	// rejecting is the ticket R was pressed on, held while its reason is
	// typed: on the board the cursor may move under a reload, and the
	// reason must land on the ticket it was typed for.
	rejecting *ticket.Ticket
	// rejectAsk says that the reason is done and the buttons of the window have
	// the keys (keyReject).
	rejectAsk bool
	// sendingBack is the send-back the reason prompt was opened for. It is
	// pinned here, not re-read from the cursor, because the board reloads
	// every two seconds while the person types.
	sendingBack *sendBack
	// settling is the window for what a ticket asks a person, nil when it is closed.
	settling *settling
	// handing is the window that gives or takes a ticket, nil when it is closed.
	handing *handing

	// copied marks that the id was just put on the clipboard. OSC52 gives no
	// feedback of its own, so the pane has to say the copy happened — it is
	// transient and clears on the next keypress rather than being real state.
	copied bool

	moveTarget int // lane index highlighted in the move picker
	// moving is the ticket the move picker was opened for, and moveLanes the
	// lanes of its own board, which moveTarget counts in. Both are pinned for
	// the same reason as rejecting.
	moving    *ticket.Ticket
	moveLanes *lane.Set

	// index answers what is linked to what, across the board, the logbook
	// and the archive. Built once per reload rather than per render: every
	// card on screen asks the gate whether it is blocked, and rebuilding
	// this for each of them would list the logbook once per card.
	index *link.Index
	// otherLanes keeps the lanes of the boards not on the screen until the
	// next reload, for an open ticket of one of them (see lanesOf).
	otherLanes map[string]*lane.Set

	// prCheck answers blocked-by pr#<n> from the pull request cache, read
	// once per reload like index. prCacheFile is where the cache of the
	// repository prCacheRoot lives: a board switch changes m.store, and the
	// path follows the store rather than the model.
	prCheck     *pr.Checker
	prCacheFile string
	prCacheRoot string

	// layer is the open milestone layer, nil when it is closed; see layer.go.
	layer *layerView

	// links is the open link window, nil when it is closed. It holds its own
	// rows because building them reads the logbook, which must not happen
	// per keypress.
	links *linkView

	// follow is the split view: a follow-up being written beside the ticket it
	// follows. Non-nil means both halves of the screen are in use.
	follow *follow

	// pending is a move the gate refused, kept so the refusal itself can offer
	// to override it. Sending the user to the CLI for --force means leaving the
	// board and retyping the move; the refusal is already on screen, so the
	// override belongs here.
	pending *pendingMove

	// editIdx is the field being edited in the detail pane and editBuf its
	// working value. The buffer is separate from the ticket so an abandoned edit
	// leaves the file untouched.
	editIdx int
	editBuf string

	// projects is the switcher's list, loaded when the model is built, not
	// only when 'p' is pressed, so every screen that wants it has it from the
	// first frame. Picking one swaps the store in place (switchBoard).
	projects []project.Project
	projIdx  int
	// projectRoot is the root this board is listed under in projects
	// (project.Board): its main checkout when it sits in a linked worktree.
	// "Is this entry the open board" compares against it, never store.Root.
	projectRoot string

	// me is this machine's identity (identity.Current), cached because it
	// shells out to git config and the card renderer asks for it per card.
	me string

	// myAliases is every name this person goes by, cached for the same reason
	// and refreshed with me. identity.Aliases shells out to git twice and reads
	// a file; asking it per card per frame would be paid on every keypress.
	myAliases []string

	// liveBoards marks, by root, which recorded boards have a non-stale session
	// working in them right now. It is recomputed whenever the project list
	// loads or the board reloads — not on a timer, since this is a board that
	// gets glanced at, not a monitor.
	liveBoards map[string]bool

	// laneScreen is the lane settings screen, non-nil while modeLanes is active.
	laneScreen *laneScreen

	// settingsScreen is the menu behind S, non-nil while modeSettings is
	// active. Both laneScreen and board are opened from it and, on esc,
	// return to it rather than straight to the board.
	settingsScreen *settingsScreen

	// drop is the board-removal screen, non-nil while modeDropBoard is active.
	drop *dropBoard

	// board is the default board screen, non-nil while modeDefaultBoard is
	// active. Reached only through settings — the launcher's own 'd' builds
	// its own copy for the case where no board is open yet.
	board *defaultBoardScreen

	// sessions is what any agent working this tree last checkpointed — the
	// board's view of agent memory.
	sessions []session.Session

	// refSync carries tickets on their own git refs: it queues every write
	// this board makes and, on its own slower timer, fetches what other
	// clones wrote. Held here so the board can also show what it knows
	// without asking the remote.
	refSync *refsync.Syncer

	// refs is the ticket refs as the board last read them, and refsAt when that
	// was; see rescan. Only a listing uses it, never a write.
	refs   *refsync.Refs
	refsAt time.Time

	// unsent holds the ids whose write has not reached the remote yet,
	// refreshed from disk on every reload, never from the network.
	unsent map[string]bool
	// refused is the line about writes a teammate's beat, "" when none is on
	// file (refusedLine).
	refused string

	// notFetched says that this clone has never fetched the board's refs, so
	// tickets may be missing on it (notFetchedLine).
	notFetched bool

	// inboxEntries is what waits for this person (core/inbox), newest
	// first, noteRows the rows of the Notification tab made from it, noteOpen the
	// sections opened there and noteShown the entries a folded one shows
	// (layNotes), inboxMarked the ids a card shows the mark for, and
	// inboxRead the keys of the entries already looked at. All are read on
	// every reload. inboxStuck says that marking failed since the last reload.
	// commsGone is the key of the selected notification when it left the list by
	// itself: nothing is selected then. commsTab, commsIdx, chatIdx, chatPartners and chatLines
	// are the Comms view (i): its tab, the cursor in the notification list,
	// the cursor in the partner list and the conversation it shows. chatFocus
	// says where the Chat tab's keys go, chatMsgIdx is the message selected in
	// the conversation and chatUp how many lines of its end are scrolled out
	// when it is taller than the pane, chatOf the partner each waiting message is
	// shown with, by its key, chatDrafts what is written and not sent, by the chat
	// it is for, chatSending that a
	// send is on its way, chatStatus the line about the last send or key, and
	// chatRefs with chatRefIdx the open list of what a message points at (m).
	// chatPartners are the inbox slugs of the people in the Chat tab, one per
	// person; chatNames is what each is called, chatMail their messages, chatPerson
	// the partner a slug of one of their names means. mailbox is how the reader's own
	// one stands, and mailboxBusy that one is being created.
	inboxEntries []inbox.Entry
	noteRows     []noteRow
	noteOpen     map[string]bool
	noteShown    map[string]bool
	inboxMarked  map[string]bool
	inboxRead    map[string]bool
	inboxStuck   bool
	commsTab     commsTab
	commsIdx     int
	commsGone    string
	chatIdx      int
	chatPartners []string
	chatNames    map[string]string
	chatMail     map[string][]inbox.ChatLine
	chatPerson   inbox.Slugs
	mailbox      inbox.Mailbox
	mailboxBusy  bool
	chatLines    []inbox.ChatLine
	chatFocus    chatFocus
	chatMsgIdx   int
	chatUp       int
	chatOf       map[string]string
	chatDrafts   map[chatKey]string
	// chatResumed says that a draft was just opened from the people list and nothing
	// typed since: the next enter does not send it (keyChatTyping).
	chatResumed bool
	chatSending bool
	chatStatus  string
	chatRefs    []inbox.Ref
	// The suggestions for the @ being typed: the chosen one, and the @ whose list
	// esc closed.
	chatPick    int
	chatPickOff chatAt
	chatRefIdx  int
	// asked reads the open questions of the chats of the board at askedRoot,
	// answering is the one being answered in Comms, nil for none, and
	// answerStatus what became of the last answer, until the next key.
	asked        *question.Reader
	askedRoot    string
	answering    *answering
	answerStatus string

	// flashMsg is a line about something that arrived on its own, shown on the
	// board itself rather than as a screen to dismiss, and forgotten after
	// flashFor. It is deliberately not the message screen: that one belongs to
	// what the person just did, this one to what happened while they were
	// doing it.
	flashMsg string
	// twinned is the twins the board last flashed about, so a reload that
	// finds the same ones does not say it again.
	twinned string
	flashAt time.Time

	// watch carries filesystem events. A watcher is more responsive than the
	// timer, but the timer stays as a backstop because change notifications are
	// unreliable on some filesystems, notably Windows drives mounted into WSL2.
	// Each event names the files that changed, so only those are read again.
	watch  <-chan []string
	closer func()

	// fullAt is when every ticket was last decoded from scratch; see
	// fullReparseEvery.
	fullAt time.Time

	// thinEmpty is whether lanes holding no tickets are drawn thin on the
	// multi-column board. On by default; z turns it off for the session.
	// Session-only, reset on every launch: next to nothing about
	// the board's *view* is persisted today — the filter, the cursor and the
	// per-lane scroll all start fresh — and the only saved per-user state
	// (lane.SaveDefaultBoard) is a workflow definition rather than a view
	// preference. A new file, or a new key in someone else's file, for one
	// boolean would be a second write path bought for nothing.
	thinEmpty bool

	// foldEmpty is whether neighbouring thin lanes share one strip:
	// fold-empty-lanes in settings.json, read again on every reload.
	foldEmpty bool

	// laneStart is the first rendered column: the window, stored rather than
	// recomputed from the cursor every frame, which is what lets the columns
	// hold still while the cursor moves across them. boardFit reads and
	// clamps it on every render.
	laneStart int

	// versionLine is the persistent "which version, is there an update"
	// indicator drawn in the board's top left corner, computed at
	// construction and again by the tick once versionAt is versionEvery old
	// — see versionLine() in updatecheck.go for why not on every render. It
	// survives switchBoard, since which jaira binary is running is a
	// machine-level fact, not a per-board one.
	versionLine string
	// releasePill is the "^ <version>" badge under it when a newer release is
	// known, empty otherwise.
	releasePill string
	// versionAt is when versionLine and releasePill were last computed.
	versionAt time.Time
	// notes is the release-notes popup shown once after a version change,
	// nil when closed; see openReleaseNotes.
	notes *notesView

	width, height int
}

type column struct {
	lane    *lane.Lane
	tickets []*ticket.Ticket
	// filed is how many of tickets, at the end, are logbook cards rather
	// than tickets on the board. Only the terminal lane has any.
	filed int
}

// pendingMove is everything a refused move needs to be retried as a forced one.
// confirm records that f has already been pressed: overriding a gate is not a
// single keystroke, so the notice asks a second time before it writes.
type pendingMove struct {
	ticketID string
	shown    *ticket.Ticket // the state the gate refused
	target   *lane.Lane
	actor    string // who the gate was asked on behalf of, and who claims
	claiming bool
	refusals gate.Violations
	confirm  bool
	note     string // the send-back reason, written with the forced move
	// answers is move.Request.Answers: note is what the person did about its question
	answers *ticket.Ticket
}

// sendBack is a move out of a person's lane waiting for its reason: which
// ticket, the lane it was in when the prompt opened, where it goes, and the
// page the prompt returns to.
type sendBack struct {
	id     string
	from   string
	target *lane.Lane
	back   mode
}

// New builds a board model.
func New(s *ticket.Store) (*Model, error) {
	// Loaded here, not only inside the 'p' handler, so the switcher's tabs and
	// its 1-9 binding work from the very first frame — a board that has to be
	// opened once with 'p' before it knows its own neighbours is the bug this
	// exists to fix.
	m := &Model{store: s, scroll: map[string]int{}, projects: project.Load(), projectRoot: project.Board(s.Root), darkBG: true, anim: true, thinEmpty: true, animStart: time.Now(), noteOpen: map[string]bool{}, noteShown: map[string]bool{}}
	m.versionLine, m.releasePill = versionLine()
	m.versionAt = time.Now()
	// Mutations from the board record who made them, the same as the CLI's.
	m.refreshPeople()
	// And they are queued for the ticket's own ref, the same as the CLI's.
	// Queued, not sent: nothing in the update loop may wait for a network, so
	// the board files the write and a command with a route sends it.
	m.refSync = newSyncer(s, m.me)
	m.notFetched = m.refSync.NeverFetched()
	m.refSync.Kept = m.keptFile
	s.Recorder = m.refSync
	// The board lists every 2 seconds, so it is the one reader worth a cache of
	// decoded tickets; the CLI is one-shot and never asks for it.
	s.EnableCache()
	m.fullAt = time.Now()
	if err := m.reload(); err != nil {
		return nil, err
	}
	m.openReleaseNotes()
	return m, nil
}

// switchBoard swaps the store underneath the running program. This used to
// quit the program and let the CLI loop start a new one, which dropped the
// alternate screen between the two — the terminal flashing through on every
// board switch. Swapping in place keeps the screen up; the price is resetting
// the per-board view state by hand, which is exactly the state a restart
// used to throw away.
//
// The old watcher's pending waitForChange command stays blocked on the old
// channel forever — one parked goroutine per switch, the same leak profile the
// process restart had, and bounded by how often a person can press a key.
func (m *Model) switchBoard(root string) tea.Cmd {
	s, err := ticket.Discover(root)
	if err != nil {
		m.notify(err.Error(), true)
		return nil
	}
	project.Remember(s.Root)
	m.Close()
	m.store = s
	m.projectRoot = project.Board(s.Root)
	// Mutations from the board record who made them, the same as the CLI's.
	m.refreshPeople()
	m.refSync = newSyncer(s, m.me)
	m.notFetched = m.refSync.NeverFetched()
	m.refs, m.roads = nil, nil // of the board left behind
	m.refSync.Kept = m.keptFile
	s.Recorder = m.refSync
	s.EnableCache()
	m.fullAt = time.Now()
	m.scroll = map[string]int{}
	m.laneIdx, m.cardIdx = 0, 0
	m.detail = nil
	m.detailScroll = 0
	// A refused move and an unwritten follow-up both name tickets in the store
	// being swapped out.
	m.pending = nil
	m.follow = nil
	m.filter, m.input = "", ""
	m.chatPartners, m.mailboxBusy = nil, false
	m.boardName = ""
	m.projects = project.Load()
	if err := m.reload(); err != nil {
		m.notify(err.Error(), true)
		return nil
	}
	m.startWatching()
	return waitForChange(m.watch)
}

// reload rebuilds the whole view from disk.
//
// It asks git for the refs. The tick does without for as long as nothing says a
// ref moved; see rescan.
//
// Every list is read again, but a ticket file is only decoded again when its
// modification time or size moved, its ref moved, or the file watcher named it
// (see Store.EnableCache). Decoding every ticket every 2 seconds was what kept
// an idle board at 50-80 % of a CPU core; stat-ing the files costs nothing
// measurable. Reading from disk each time, rather than applying events to the
// view, keeps edits made entirely outside this process (a git pull, another
// session, a hand edit) on the same path as our own.
// refreshPeople reads the board's people list, and with it the name this
// board acts as and the names that mean this person. Called when a board is
// opened, before its ref syncer is made from m.me.
func (m *Model) refreshPeople() {
	boardPeople.Store(identity.People(m.store.Root))
	m.me = identity.Current(m.store.Root)
	m.store.Actor = m.me
	m.myAliases = identity.Aliases(m.store.Root)
}

func (m *Model) reload() error {
	refs, err := m.refSync.ReadRefs()
	if err == nil {
		m.refs, m.refsAt = refs, time.Now()
	} else {
		// A passing git hiccup must not take every ticket without a file off the
		// board: the last reading stays, and the next tick asks again.
		m.refsAt = time.Time{}
	}
	if m.refSync != nil {
		roads, err := road.LoadAll(m.refSync)
		switch {
		case errors.Is(err, road.ErrNoRefs):
			m.roads = nil
		case err != nil:
			m.flash("roads could not be read: " + err.Error())
			m.refsAt = time.Time{}
		default:
			m.roads = roads
		}
	}
	// A reload is exactly the moment the git state behind a derived commit
	// list may have changed — a teammate's commit naming the handle arrives,
	// the board refreshes, and a stale memo would keep the sign-off screen
	// on yesterday's answer (or on "no commits" forever).
	m.derivedFor = ""
	// The same reasoning holds for the diff of the open ticket: a push to its
	// branch changes it, so the next render asks git again. The scroll stays.
	m.diffFor = ""
	return m.rescan()
}

// rescan is reload without git: the files are looked at again, and what comes
// from the refs — tickets without a file, roads, the open ticket's commits and
// diff — stays as the last reload read it. An idle board runs only this, every
// two seconds.
func (m *Model) rescan() error {
	lanes, err := lane.LoadBoard(m.store.Root, m.boardName)
	if errors.Is(err, lane.ErrNoSuchBoard) {
		// Its lanes went away under the open board: today's board is what
		// is left to show, and the person is told why the view changed.
		m.notify(err.Error(), true)
		m.boardName = ""
		lanes, err = lane.Load(m.store.Root)
	}
	if err != nil {
		return err
	}
	m.lanes = lanes
	m.warnings = lanes.Warnings
	tags, err := tag.Load(m.store.Root)
	if err != nil {
		return err
	}
	m.tags = tags
	all, err := milestone.LoadAll(m.store.Root)
	if err != nil {
		return err
	}
	m.milestones = all
	m.mstones = milestone.Build(all)
	m.flashTwins()
	// The relation index is built from the tickets this reload is about to
	// read, so it goes with them rather than outliving them.
	m.index = nil
	m.otherLanes = nil
	m.prCheck = nil

	tickets, err := m.store.ListFrom(m.refs)
	if err != nil {
		var pe *ticket.PartialError
		if ok := asPartial(err, &pe); !ok {
			return err
		}
		m.warnings = append(m.warnings, pe.Problems...)
	}
	// Only this board's tickets: a ticket of another board sits in lanes
	// this one does not have.
	m.allTickets = tickets
	m.tickets = tickets[:0:0]
	for _, t := range tickets {
		if lane.BoardOf(t) == m.boardName {
			m.tickets = append(m.tickets, t)
		}
	}
	// Read here, so a hand edit of settings.json lands like any other change.
	cur := settings.Load()
	m.foldEmpty = cur.FoldEmptyLanes
	m.loadLogbook(cur.LogbookWindow())
	if sess, err := session.Load(m.store); err == nil {
		m.sessions = sess
	}
	m.refMarks()
	m.loadInbox()
	m.refreshLiveClaims()
	m.rebuild()
	m.refreshLiveBoards()
	m.refreshLayer()
	return nil
}

// refreshLiveBoards recomputes which recorded boards, this one included, have
// a session actively working in them. It reads this board's own state from
// m.sessions rather than the disk a second time — reload already loaded it.
func (m *Model) refreshLiveBoards() {
	live := make(map[string]bool, len(m.projects))
	here := project.Canonical(m.store.Root)
	for _, p := range m.projects {
		// An entry stands for its main checkout and every linked worktree of
		// it (project.Trees): an agent in any of them makes the line live.
		for _, tree := range project.Trees(p.Root) {
			if live[p.Root] {
				break
			}
			if tree == here {
				for _, s := range m.sessions {
					if !s.Stale() {
						live[p.Root] = true
						break
					}
				}
				continue
			}
			if boardHasLiveSession(tree) {
				live[p.Root] = true
			}
		}
	}
	m.liveBoards = live
}

// boardHasLiveSession reads another board's session state to answer "is an
// agent working there right now". It must never take the render down: a board
// removed since it was recorded, or sitting on a disconnected drive, simply
// reports not-live. ticket.At and session.Load already tolerate a missing or
// unreadable directory (Glob on a directory that is not there matches
// nothing, no error), so recover() here is a second line of defence against
// anything neither of them anticipated, not the primary guard.
func boardHasLiveSession(root string) (live bool) {
	defer func() {
		if recover() != nil {
			live = false
		}
	}()
	st, err := ticket.At(root)
	if err != nil {
		return false
	}
	sessions, err := session.Load(st)
	if err != nil {
		return false
	}
	for _, s := range sessions {
		if !s.Stale() {
			return true
		}
	}
	return false
}

func asPartial(err error, target **ticket.PartialError) bool {
	pe, ok := err.(*ticket.PartialError)
	if ok {
		*target = pe
	}
	return ok
}

// rebuild groups tickets into columns, applying the current filter.
func (m *Model) rebuild() {
	// Remember what was selected so a refresh does not move the cursor out from
	// under the user. Matching is by ticket ID, never by index.
	var selectedID string
	if t := m.selected(); t != nil {
		selectedID = t.ID
	}
	// Remember the lane too, by ID, wherever the lane is the page rather than a
	// cursor position. Lanes come and go between reloads, so an index would not
	// survive; the ID does.
	var heldLane string
	if m.holdsLane() && m.laneIdx >= 0 && m.laneIdx < len(m.cols) {
		heldLane = m.cols[m.laneIdx].lane.ID
	}

	statuses := make([]string, 0, len(m.tickets))
	for _, t := range m.tickets {
		statuses = append(statuses, t.Status)
	}
	lanes := m.lanes.Columns(statuses)

	byLane := map[string][]*ticket.Ticket{}
	for _, t := range m.tickets {
		if m.filter != "" && !matches(t, m.filter, m.mstones) {
			continue
		}
		byLane[t.Status] = append(byLane[t.Status], t)
	}
	for _, ts := range byLane {
		sort.Slice(ts, func(i, j int) bool {
			if ts[i].UpdatedAt.Equal(ts[j].UpdatedAt) {
				return ts[i].ID < ts[j].ID
			}
			return ts[i].UpdatedAt.After(ts[j].UpdatedAt)
		})
	}

	// The logbook goes below what is still on the board, already newest
	// first, and through the same filter: narrowing the board to a tag or a
	// milestone narrows what it remembers too.
	var filed []*ticket.Ticket
	for _, l := range m.logged {
		if m.filter == "" || matches(l.Ticket, m.filter, m.mstones) {
			filed = append(filed, l.Ticket)
		}
	}
	terminal := m.lanes.Terminal()

	m.cols = make([]column, 0, len(lanes))
	for _, l := range lanes {
		col := column{lane: l, tickets: byLane[l.ID]}
		if terminal != nil && l.ID == terminal.ID {
			col.tickets = append(col.tickets, filed...)
			col.filed = len(filed)
		}
		m.cols = append(m.cols, col)
	}

	m.clampCursor()
	switch {
	case heldLane != "":
		m.holdLane(heldLane, selectedID)
	case selectedID != "":
		m.selectByID(selectedID)
	}
}

// viewMode resolves whatever is on screen down to the page underneath it: a
// dialog or a message belongs to the page behind it, and an open ticket belongs
// to the view it was opened from, which is where esc puts the user back.
func (m *Model) viewMode() mode {
	md := m.mode
	if md == modeMove || md == modeMessage {
		md = m.returnTo
	}
	if md == modeDetail {
		md = m.detailFrom
	}
	return md
}

// holdsLane reports whether the view showing right now is one lane rather than
// all of them. In those views m.laneIdx is the page the user is on, so a ticket
// moved elsewhere must not drag the screen along with it — on the multi-column
// board the new lane is already visible and following the ticket is the point.
func (m *Model) holdsLane() bool {
	md := m.viewMode()
	return md == modePipeline || md == modeLaneFocus
}

// holdLane keeps a single-lane view pointed at the lane it was showing. Inside
// that lane the cursor still follows the selected ticket — cards are sorted by
// updated_at, so any unrelated edit reorders them — and if the ticket left the
// lane the cursor stays at its index, landing on whatever slid into the gap.
func (m *Model) holdLane(laneID, selectedID string) {
	for li, c := range m.cols {
		if c.lane.ID != laneID {
			continue
		}
		m.laneIdx = li
		for ci, t := range c.tickets {
			if t.ID == selectedID {
				m.cardIdx = ci
				break
			}
		}
		m.clampCursor()
		return
	}
	// The lane itself is gone from the board. Pointing at a lane that no longer
	// exists is worse than following the ticket.
	if selectedID != "" {
		m.selectByID(selectedID)
	}
}

// selectByID puts the cursor on a ticket and reports whether it found one.
// A filter can hide a card that is genuinely on the board, and a caller that
// could not tell the difference moved nothing and said nothing.
func (m *Model) selectByID(id string) bool {
	for li, c := range m.cols {
		for ci, t := range c.tickets {
			if t.ID == id {
				m.laneIdx, m.cardIdx = li, ci
				return true
			}
		}
	}
	m.clampCursor()
	return false
}

func (m *Model) clampCursor() {
	if len(m.cols) == 0 {
		m.laneIdx, m.cardIdx = 0, 0
		return
	}
	if m.laneIdx >= len(m.cols) {
		m.laneIdx = len(m.cols) - 1
	}
	if m.laneIdx < 0 {
		m.laneIdx = 0
	}
	n := len(m.cols[m.laneIdx].tickets)
	if m.cardIdx >= n {
		m.cardIdx = n - 1
	}
	if m.cardIdx < 0 {
		m.cardIdx = 0
	}
}

func (m *Model) selected() *ticket.Ticket {
	if m.laneIdx < 0 || m.laneIdx >= len(m.cols) {
		return nil
	}
	col := m.cols[m.laneIdx]
	if m.cardIdx < 0 || m.cardIdx >= len(col.tickets) {
		return nil
	}
	return col.tickets[m.cardIdx]
}

func (m *Model) currentLane() *lane.Lane {
	if m.laneIdx < 0 || m.laneIdx >= len(m.cols) {
		return nil
	}
	return m.cols[m.laneIdx].lane
}

// boardPeople is the open board's people list: who goes by which name. The
// filter is a free function the tests call with nothing else, so the list sits
// here rather than on the Model; it is set wherever the board is opened, next
// to myAliases, and a nil list compares names as plain strings, as before.
// Atomic because the ref syncer's background fetch names people through it
// while the update loop may be reading the list again.
var boardPeople atomic.Pointer[people.List]

// matches reports whether t passes the board filter q. Each word of q is a
// condition of its own and all of them must hold: "user:berk 7mg5gb" is
// berk's ticket 7MG5GB, not a ticket whose assignee is called "berk 7mg5gb".
// A plain phrase therefore finds the tickets that hold each of its words,
// which is never fewer than held it whole; a phrase or a field value that
// has to stay whole goes in double quotes.
func matches(t *ticket.Ticket, q string, ms milestone.Index) bool {
	for _, term := range filterTerms(strings.ToLower(q)) {
		if !matchesTerm(t, term, ms) {
			return false
		}
	}
	return true
}

// filterTerms splits a filter into its conditions at whitespace outside
// double quotes — user:"Alexander Sacharov" is one person, not a person and
// a word — keeping the quotes, so a filter put back together from its terms
// reads as it was typed. A key left waiting for its value takes the next
// word: "tag: ui" stays one condition.
func filterTerms(q string) []string {
	var out []string
	for _, part := range splitOutsideQuotes(q, unicode.IsSpace) {
		if n := len(out); n > 0 && strings.HasSuffix(out[n-1], ":") {
			// With the space: a known key trims its value, and a word that
			// only looks like one — "fix: crash" — is searched as written.
			out[n-1] += " " + part
			continue
		}
		out = append(out, part)
	}
	return out
}

// filterValues is the alternatives of one field's value: split at commas
// outside quotes, unquoted, and with the empty ones dropped — "user:sam,"
// while the next name is being typed is sam alone, not sam and nobody.
func filterValues(val string) []string {
	var out []string
	for _, v := range splitOutsideQuotes(val, func(r rune) bool { return r == ',' }) {
		if v = strings.TrimSpace(strings.ReplaceAll(v, `"`, "")); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// splitOutsideQuotes cuts s at every rune sep matches outside double quotes,
// keeping the quotes on the parts and dropping empty ones.
func splitOutsideQuotes(s string, sep func(rune) bool) []string {
	var out []string
	start, quoted := -1, false
	for i, r := range s {
		switch {
		case r == '"':
			quoted = !quoted
		case sep(r) && !quoted:
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, s[start:])
	}
	return out
}

// splitTerm takes one key's condition out of a filter: the other conditions
// as they were typed, and the values it held, lower-cased. The pickers use
// it to own their key of the filter and leave the rest alone.
func splitTerm(filter, key string) (rest, values []string) {
	for _, term := range filterTerms(filter) {
		k, val, ok := strings.Cut(term, ":")
		if !ok || !strings.EqualFold(k, key) {
			rest = append(rest, term)
			continue
		}
		for _, v := range filterValues(val) {
			values = append(values, strings.ToLower(v))
		}
	}
	return rest, values
}

// setFilterTerm puts key's condition into the board filter with values as
// its alternatives, or takes it out when there are none, and keeps every
// other condition as typed.
func (m *Model) setFilterTerm(key string, values ...string) {
	rest, _ := splitTerm(m.filter, key)
	if len(values) > 0 {
		rest = append(rest, key+":"+strings.Join(values, ","))
	}
	m.filter = strings.Join(rest, " ")
	m.input = m.filter
	m.rebuild()
	m.leaveEmptyLane()
}

// leaveEmptyLane takes the cursor off a lane the filter emptied to the nearest
// lane with a hit, the right one of two equally near. It is for the moment a
// filter is set, not for every rebuild: the arrows may step onto an empty lane
// on purpose, and a reload must not take the cursor off it again.
func (m *Model) leaveEmptyLane() {
	if m.filter == "" {
		return
	}
	hit := func(i int) bool { return i >= 0 && i < len(m.cols) && len(m.cols[i].tickets) > 0 }
	for d := range m.cols {
		for _, i := range []int{m.laneIdx + d, m.laneIdx - d} {
			if hit(i) {
				if d > 0 {
					m.laneIdx, m.cardIdx = i, 0
				}
				return
			}
		}
	}
}

// matchesTerm is one condition of the filter, already lower-cased.
func matchesTerm(t *ticket.Ticket, q string, ms milestone.Index) bool {
	// A "key:value" query narrows the search to one field — "assignee:berk"
	// finds berk's tickets without also matching every ticket whose prose
	// mentions them. An unrecognized key is not an error: "http:" in a pasted
	// URL is a search term, not a field, so it falls through to full text.
	if key, val, ok := strings.Cut(q, ":"); ok {
		if _, known := matchField(t, key, "", ms); known {
			vals := filterValues(val)
			// A key with no value yet leaves the board as it is, the way an
			// empty filter does.
			if len(vals) == 0 {
				return true
			}
			// A comma lists alternatives for one field: "user:berk,sam" is
			// either of them.
			return slices.ContainsFunc(vals, func(v string) bool {
				hit, _ := matchField(t, key, v, ms)
				return hit
			})
		}
	}
	q = strings.ReplaceAll(q, `"`, "")

	// The body is included because half of what a ticket says lives there — the
	// description and both checklists — and searching only the frontmatter meant
	// the thing you remembered reading was the thing you could not find.
	fields := []string{t.ID, t.Title, t.Goal, t.Context, t.DoD, t.Assignee, t.Status, t.ModelTier, t.Body}
	fields = append(fields, t.Tags...)
	for _, it := range append(append([]ticket.DoDItem{}, t.DoDItems...), t.PlanItems...) {
		fields = append(fields, it.Text)
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}

// matchField answers one "key:value" condition. known is false for a key
// that names no field.
func matchField(t *ticket.Ticket, key, val string, ms milestone.Index) (hit, known bool) {
	var field string
	switch key {
	case "id", "ticket":
		field = t.ID
	case "title":
		field = t.Title
	case "goal":
		field = t.Goal
	case "context":
		field = t.Context
	case "assignee":
		field = boardPeople.Load().Canonical(t.Assignee)
	case "user":
		// A person, so exact like tag below — "user:be" is nobody — and
		// either end of the ticket: the one it is assigned to and the one
		// who wrote it. The board's user picker writes this key.
		return boardPeople.Load().Same(t.Assignee, val) || boardPeople.Load().Same(t.Creator, val), true
	case "tag", "tags":
		// Exact, unlike every other key here, and deliberately: a tag is a
		// name from a closed vocabulary, not prose. Substring matching made
		// "tag:cur" answer with every ticket tagged "security", which is a
		// wrong answer rather than a loose one — and it would have made the
		// board filter disagree with 'jaira list --tag', which is exact.
		return tag.Matches(t.Tags, val), true
	case "milestone":
		// Exact on the name, like tag above and for the same reason: a
		// milestone is a name from a closed set, and this is the key the
		// board's own gesture writes into the filter, so a loose match
		// would quietly widen a filter nobody typed.
		return ms.Matches(t.ID, val), true
	case "lane", "status":
		field = t.Status
	case "body":
		field = t.Body
	default:
		return false, false
	}
	return strings.Contains(strings.ToLower(field), val), true
}

// Init satisfies tea.Model.
func (m *Model) Init() tea.Cmd {
	m.startWatching()
	// The ref fetch runs once at startup and then on its own slower timer:
	// being handed a ticket should show up without the user asking, but not at
	// the cadence of the local rescan.
	// Asked for explicitly: the selection fill has a direction, and without an
	// answer the board keeps the dark default and would paint a black block on
	// a light terminal.
	return tea.Batch(tick(), waitForChange(m.watch), fetchRefs(m.refSync), refTick(), tea.RequestBackgroundColor, m.animKick())
}

// startWatching subscribes to changes in the ticket and session directories and
// of the refs of the clone.
// Failure is not fatal: the periodic rescan already keeps the board correct, so a
// platform without working notifications is merely less immediate.
func (m *Model) startWatching() {
	changes, stop, err := boardwatch.Watch(m.store, m.store.SessionsDir())
	if err != nil {
		m.watch = nil
		return
	}
	m.watch, m.closer = changes, stop
	// A ref that moved between the first read and these watches has no event.
	m.refsAt = time.Time{}
}

// refReadEvery is how long the board goes without asking git for the refs when
// no event says one moved: the net under the watcher, which sees nothing on some
// file systems (a Windows drive mounted into WSL2, a network drive). The tick
// before the 30th second asks, so a change shows after 30 seconds at the latest.
const refReadEvery = 30*time.Second - tickEvery

// Close releases the watcher.
func (m *Model) Close() {
	if m.closer != nil {
		m.closer()
	}
}

// changeMsg says which files the watcher saw change: ticket and session files,
// and those of git that carry refs.
type changeMsg struct{ paths []string }

func waitForChange(ch <-chan []string) tea.Cmd {
	if ch == nil {
		return nil
	}
	return func() tea.Msg {
		paths, ok := <-ch
		if !ok {
			return nil // of a board left behind
		}
		return changeMsg{paths: paths}
	}
}

// flashFor is how long a line about an arrival stays on the board. Long enough
// to notice while looking elsewhere on the screen, short enough that it is gone
// before it becomes part of the furniture.
const flashFor = 30 * time.Second

// fileReminder is how many finished tickets may sit in the terminal lane before
// the board mentions them.
//
// A number, not a rule: nothing happens at the threshold except a line in the
// hint bar. Ten is enough that a normal day does not trip it and a forgotten
// fortnight does.
const fileReminder = 10

// fileCommand is the cut itself, spelled out on the board. A count alone tells
// a reader that something has piled up and leaves them no way to act on it —
// and a reader who never sees the command never runs it, which is how a board
// ends up filing on its own again.
const fileCommand = "jaira logbook --all"

// readyToFile counts what is waiting in the terminal lane, or 0 when there is
// not enough of it to be worth a word.
func (m *Model) readyToFile() int {
	if m.lanes == nil {
		return 0
	}
	terminal := m.lanes.Terminal()
	if terminal == nil {
		return 0
	}
	n := 0
	for _, t := range m.tickets {
		if t.Status == terminal.ID && !t.RefOnly {
			n++
		}
	}
	if n < fileReminder {
		return 0
	}
	return n
}

// flash puts a line on the board without taking the screen.
func (m *Model) flash(msg string) { m.flashMsg, m.flashAt = msg, time.Now() }

// keptFile names where a file that a write brought up to its ref was put aside,
// because it held something the ref never had.
func (m *Model) keptFile(id, path string) {
	m.flash("the file of " + ticket.Handle(id) + " was older than its ref and held something of its own: kept in " + path)
}

// flashTwins says, once per set of twins, that two milestones share a name and
// how to end it. The same twins found again on the next reload stay quiet.
func (m *Model) flashTwins() {
	twins := milestone.Twins(m.milestones)
	var key []string
	for _, t := range twins {
		key = append(key, strings.Join(t.Labels, ","))
	}
	if k := strings.Join(key, ";"); k != m.twinned {
		// A fetch's news is up: the twins wait for the next reload rather
		// than replace it.
		if len(twins) > 0 && m.flashLine() != "" {
			return
		}
		m.twinned = k
		if len(twins) > 0 {
			t := twins[0]
			m.flash(fmt.Sprintf("⚠ milestones named %q: rename one with %s", t.Name, t.RenameCommand()))
		}
	}
}

// flashLine returns what to show, or "" once it has been up long enough.
func (m *Model) flashLine() string {
	if m.flashMsg == "" || time.Since(m.flashAt) > flashFor {
		return ""
	}
	return m.flashMsg
}

type tickMsg time.Time

// tickEvery is how often the board looks at its files again.
const tickEvery = 2 * time.Second

// fullReparseEvery is how often the tick throws the ticket cache away and
// decodes everything. The 2-second tick already sees a changed size or
// modification time and a moved ref, and the watcher names the files it saw
// change. What neither sees is an edit that keeps a file's size and its
// timestamp, outside the cache's 2-second racy window (cp -p, tar, rsync -t, a
// clock that differs on a network drive). That is rare, so this catches it late
// and cheaply: one decode per ticket, once per interval. It also drops cache
// entries for paths that no longer exist.
const fullReparseEvery = 15 * time.Minute

// tick drives a periodic rescan. A file watcher is more responsive, but a timer
// is the backstop that keeps the board correct on filesystems where change
// notifications are unreliable — notably Windows drives mounted into WSL2,
// where a git pull would otherwise stay invisible. Each tick stats every ticket
// file and decodes only what changed. It asks git only every refReadEvery.
func tick() tea.Cmd {
	return tea.Tick(tickEvery, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Update satisfies tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	if m.givenBack == "" {
		return next, cmd
	}
	id, root, goOn := m.givenBack, m.store.Root, m.GoOn
	m.givenBack = ""
	if goOn == nil {
		return next, cmd
	}
	return next, tea.Batch(cmd, func() tea.Msg { return wentOnMsg{id: id, problem: goOn(root, id)} })
}

// wentOnMsg is what became of the worker of a ticket that was given back.
type wentOnMsg struct{ id, problem string }

func (m *Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.BackgroundColorMsg:
		m.darkBG = msg.IsDark()
		return m, nil

	case tea.ColorProfileMsg:
		m.trueColor = msg.Profile == colorprofile.TrueColor
		return m, nil

	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft && m.mode == modeDetail && m.diffPaneShown() && m.onDiffDivider(msg.X) {
			m.diffDrag = true
		}
		return m, nil

	case tea.MouseMotionMsg:
		if m.diffDrag {
			m.diffLeftW = clampDiffLeft(msg.X-2, m.width)
		}
		return m, nil

	case tea.MouseReleaseMsg:
		m.diffDrag = false
		return m, nil

	case tickMsg:
		if time.Since(m.fullAt) >= fullReparseEvery {
			m.store.ForgetAll()
			m.fullAt = time.Now()
		}
		// The release cache is read again here, not only at construction: the
		// check runs hourly, and a board left open all day would otherwise
		// never show a release published after it was opened.
		if time.Since(m.versionAt) >= versionEvery {
			m.versionLine, m.releasePill = versionLine()
			m.versionAt = time.Now()
		}
		// Preserve the cursor and any open pane across a background refresh.
		if time.Since(m.refsAt) >= refReadEvery {
			_ = m.reload()
		} else {
			_ = m.rescan()
		}
		return m, tea.Batch(tick(), m.animKick())

	case animFrameMsg:
		return m, m.frame()

	case chatSentMsg:
		m.chatSent(msg)
		return m, nil

	case mailboxMsg:
		m.mailboxOpened(msg)
		return m, nil

	case refTickMsg:
		return m, tea.Batch(fetchRefs(m.refSync), refTick())

	case wentOnMsg:
		if msg.problem != "" {
			m.notify(fmt.Sprintf("%s is given back, but no worker goes on with it:\n\n%s", ticket.Handle(msg.id), msg.problem), true)
		}
		return m, nil

	case refRejectedMsg:
		m.refRejected(msg)
		return m, nil
	case refFetchedMsg:
		if msg.err != nil {
			if msg.keyed {
				m.flash(inbox.KeyPublished) // said once, whatever failed after it
			}
			// A remote that cannot be reached is the normal state the outbox
			// exists for, and a board that said so every minute would be
			// noise. Anything else is worth one line.
			m.notify(msg.err.Error(), true)
			return m, nil
		}
		before := m.flashAt
		m.announceMilestones(msg.milestones, msg.merged)
		m.announceArrivals(msg.arrivals)
		if msg.keyed {
			news := inbox.KeyPublished
			if m.flashAt != before {
				news = m.flashMsg + "; " + news
			}
			m.flash(news)
		}
		if re := msg.warn; re != nil {
			// The same words as 'jaira fetch': without them the board retries
			// every few minutes in silence while the person believes the
			// milestone reaches their teammates. On the status line beside the
			// fetch's other news, not as a message: this arrives in the
			// background, and a message would take the keys of whatever the
			// person is typing.
			news := re.Warning()
			if m.flashAt != before {
				news = m.flashMsg + "; " + news // this fetch's own news first
			}
			m.flash(news)
		}
		// A teammate's 'jaira people alias' or 'rename' arrives with this
		// fetch: the names the board shows and filters by are read again.
		// Who it acts as stays what it was at open — the store, the ref
		// syncer and its commits all name one person one way until the
		// board is opened again, and that name is still theirs.
		boardPeople.Store(identity.People(m.store.Root))
		_ = m.reload()
		return m, nil

	case changeMsg:
		// Only these files are read again; every other ticket comes from the cache.
		m.store.Forget(msg.paths...)
		_ = m.reload()
		return m, waitForChange(m.watch)

	case editorDoneMsg:
		if msg.err != nil {
			os.RemoveAll(msg.dir)
			m.notify(msg.err.Error(), true)
			return m, nil
		}
		if err := m.applyExternalEdit(msg.id, msg.path, msg.body); err != nil {
			// It is the only copy of what was typed.
			m.notify(err.Error()+"\n\nYour text is kept in "+msg.path, true)
			return m, nil
		}
		os.RemoveAll(msg.dir)
		return m, nil

	case diffOpenedMsg:
		if m.mode == modeDetail && m.detail != nil && m.detail.ID == msg.id {
			m.diffOpened, m.diffOpenErr = msg.text, msg.err != nil
			if msg.err != nil {
				m.diffOpened = msg.err.Error()
			}
		}
		return m, nil

	case boardEditorDoneMsg:
		if m.board != nil {
			if msg.err != nil {
				m.board.msg, m.board.isErr = msg.err.Error(), true
			} else {
				m.board.msg, m.board.isErr = "", false
			}
		}
		return m, nil

	case newLaneDoneMsg:
		if msg.err != nil {
			// An editor that exits non-zero (vim :cq) is an abort: nothing is
			// copied, but the message says what that leaves the catalogue with.
			if m.laneScreen != nil {
				m.laneScreen.msg, m.laneScreen.isErr = editorFailedMsg(msg), true
			}
			return m, nil
		}
		// The catalogue is written first, so the drift the new screen works
		// out below already sees it.
		var text string
		var isErr bool
		switch {
		case msg.path != "":
			text, isErr = catalogueNewLane(msg.path)
		case msg.syncTo != "":
			text, isErr = writeThrough(msg.edited, msg.syncTo, msg.syncFrom)
		}
		// The new file may parse to a fresh lane, or to a warning if it was
		// left unedited (an id collision with the last skeleton, say) — either
		// way a full reload is what makes the settings screen agree with it.
		if err := m.reload(); err != nil {
			m.notify(err.Error(), true)
			return m, nil
		}
		if m.laneScreen != nil {
			m.laneScreen = newLaneScreen(m.store, m.lanes)
			if text != "" {
				m.laneScreen.msg, m.laneScreen.isErr = text, isErr
			}
		}
		return m, nil

	case tea.KeyPressMsg:
		// A key can bring the board back on screen or switch the snake on,
		// and either may need the frame loop running again.
		next, cmd := m.key(msg)
		return next, tea.Batch(cmd, m.animKick())

	// A paste arrives as an event of its own, never as a key, so it needs a
	// branch of its own: the terminal wraps a bracketed paste in its own escape
	// sequence and the decoder turns that into a tea.PasteMsg, which never
	// reaches Model.key. That is why every input field swallowed pasted text.
	//
	// A key binding could not do it either. cmdKey reads a key by its physical
	// position, but the decoder clears Key.Text as soon as a modifier beyond
	// shift is down (see the note at keylayout.go's cmdKey), so a ctrl+v carries
	// no character to place. Handling the event instead makes the layout
	// irrelevant: a Cyrillic or German keyboard pastes through this same branch
	// as a US one, because the paste never was a key combination to begin with.
	case tea.PasteMsg:
		m.insertText(msg.Content)
		return m, nil
	}
	return m, nil
}

// insertText puts text into whichever buffer the mode is collecting into.
//
// Typed characters and pasted blocks land here alike, so a field can never
// again take one and swallow the other — that divergence is the fault this
// ticket fixes. A keypress carries a single character and never a line break,
// so the folding a paste needs is a no-op on typed text.
func (m *Model) insertText(text string) {
	if text == "" {
		return
	}

	// One definition of "line break" for every buffer below. A bracketed paste
	// can carry CRLF or a lone CR, and a terminal that sends the bare CR is not
	// unusual; left raw it would reach the editor buffer and from there the
	// ticket file.
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	switch m.mode {
	case modeEdit:
		// The field editor is the one multi-line buffer — enter inserts a line
		// there — so a pasted paragraph keeps its shape.
		m.editBuf += text

	case modeFilter:
		s := foldToOneLine(text)
		if s == "" {
			return
		}
		m.input += s
		m.filter = m.input
		m.rebuild()

	case modeReject:
		if !m.rejectAsk {
			m.input += foldToOneLine(text)
		}

	case modeCreate, modeDelete, modeSendBack, modeSettle, modeHand:
		m.input += foldToOneLine(text)

	case modeLayer:
		if l := m.layer; l != nil && (l.stage == stageForm || l.stage == stageRoadName) {
			l.form.vals[l.form.field] += foldToOneLine(text)
		}

	case modeComms:
		if m.answering != nil {
			m.answering.typed(foldToOneLine(text))
			return
		}
		if m.commsTab == commsChat && m.chatFocus == chatTyping {
			m.setChatInput(m.chatInput() + foldToOneLine(text))
		}
	case modeSettings:
		if m.settingsScreen != nil {
			m.settingsScreen.addText(text)
		}
	}
}

func (m *Model) key(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	// Commands are read by the key's position, not by the character the layout
	// printed on it, so the board answers a Cyrillic keyboard too. Typed text
	// keeps coming from k.Text further down and is not touched by this.
	s := cmdKey(k)

	// Line-editing modes consume most keys, so they are handled first.
	switch m.mode {
	case modeEdit:
		return m.editKey(k)

	case modeFilter:
		switch s {
		case "enter":
			m.filter = m.input
			m.mode = modeBoard
			m.rebuild()
			m.leaveEmptyLane()
		case "esc":
			m.input = ""
			m.mode = modeBoard
			m.leaveEmptyLane()
		case "backspace":
			if r := []rune(m.input); len(r) > 0 {
				m.input = string(r[:len(r)-1])
				m.filter = m.input
				m.rebuild()
			}
		default:
			// k.Text is what the key produced, so multi-byte characters survive.
			// Gating on a one-byte string dropped every umlaut.
			m.insertText(k.Text)
		}
		return m, nil

	case modeCreate:
		switch s {
		case "enter":
			title := strings.TrimSpace(m.input)
			m.input = ""
			m.mode = modeBoard
			if title != "" {
				m.createTicket(title)
			}
		case "esc":
			m.input = ""
			m.mode = modeBoard
		case "backspace":
			if r := []rune(m.input); len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		default:
			m.insertText(k.Text)
		}
		return m, nil

	case modeDelete:
		switch s {
		case "enter":
			m.confirmDelete()
		case "esc":
			m.input = ""
			m.mode = modeDetail
		case "backspace":
			if r := []rune(m.input); len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		default:
			m.insertText(k.Text)
		}
		return m, nil

	case modeReject:
		return m, m.keyReject(k, s)

	case modeSendBack:
		if m.sendingBack == nil {
			// Nothing to send back: a stale way back led here.
			m.mode, m.input = modeBoard, ""
			return m, nil
		}
		switch s {
		case "enter":
			if why := strings.TrimSpace(m.input); why != "" {
				m.confirmSendBack(why)
			}
		case "esc":
			m.leaveSendBack()
		case "backspace":
			if r := []rune(m.input); len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		default:
			m.insertText(k.Text)
		}
		return m, nil

	case modeSettle:
		m.keySettle(k, s)
		return m, nil

	case modeHand:
		m.keyHand(k, s)
		return m, nil

	case modeMove:
		switch s {
		case "enter":
			m.applyMove()
		case "esc", "q":
			m.mode = m.returnTo
		case "j", "down", "l", "right":
			if m.moveTarget < len(m.moveLanes.Lanes)-1 {
				m.moveTarget++
			}
		case "k", "up", "h", "left":
			if m.moveTarget > 0 {
				m.moveTarget--
			}
		}
		return m, nil

	case modePipeline:
		// The compact view is the board seen another way, not a page below it,
		// so q and esc leave it exactly as q leaves the board: back to the
		// launcher, or out of jaira when it was started without one.
		if s == "q" || s == "esc" || s == "ctrl+c" {
			m.Close()
			return m, tea.Quit
		}
		quit, cmd := m.pipelineKey(s)
		if quit {
			m.Close()
			return m, tea.Quit
		}
		return m, cmd

	case modeHelp:
		switch s {
		case "esc", "q", "enter", "?":
			m.mode = modeBoard
			m.detailScroll = 0
		// The help is taller than most terminals, so it scrolls with the same
		// keys an open ticket does rather than inventing a second vocabulary.
		case "down", "j":
			m.detailScroll++
		case "up", "k":
			if m.detailScroll > 0 {
				m.detailScroll--
			}
		case "pgdown", "ctrl+d":
			m.detailScroll += max(1, m.height-4)
		case "pgup", "ctrl+u":
			m.detailScroll = max(0, m.detailScroll-max(1, m.height-4))
		case "g":
			m.detailScroll = 0
		}
		return m, nil

	case modeLegend:
		switch s {
		case "esc", "t", "q":
			m.mode = m.returnTo
		}
		return m, nil

	case modeReleaseNotes:
		if m.notes.key(s) {
			markSeen(m.store.StateDir())
			m.notes = nil
			m.mode = modeBoard
		}
		return m, nil

	case modeUsers:
		m.keyTicks(s, "u", m.userNames())
		return m, nil

	case modeBoards:
		m.keyBoards(s)
		return m, nil

	case modeMilestones:
		m.keyTicks(s, "M", m.milestoneNames())
		return m, nil

	case modeComms:
		return m, m.keyComms(k)

	case modeLinks:
		m.keyLinks(s)
		return m, nil

	case modeLayer:
		return m.keyLayer(k)

	case modeMessage:
		// A refused move offers its own way out. f arms the override and y takes
		// it; every other exit drops the offer with the message, so a stale f can
		// never fire a move the user has already walked away from. enter is not a
		// yes — the second question needs a key of its own.
		if p := m.pending; p != nil {
			switch {
			case s == "f" && !p.confirm:
				m.armForce()
				return m, nil
			case s == "y" && p.confirm:
				m.forceMove()
				return m, nil
			case s == "n":
				m.pending = nil
				m.mode = m.returnTo
				return m, nil
			}
		}
		if s == "esc" || s == "q" || s == "enter" || s == "?" {
			m.pending = nil
			m.mode = m.returnTo
		}
		return m, nil

	case modeLanes:
		done := m.laneScreen.key(s)
		cmd := m.laneScreen.pendingCmd
		if done {
			m.laneScreen = nil
			// Reached only through settings now, so closing it goes back one
			// level to the menu, not all the way to the board.
			m.mode = modeSettings
			if err := m.reload(); err != nil {
				m.notify(err.Error(), true)
			}
		}
		return m, cmd

	case modeSettings:
		// While a value is open for typing, only enter, esc and backspace are keys;
		// every other key is typed text.
		if m.settingsScreen.open != "" && s != "enter" && s != "esc" && s != "backspace" {
			m.insertText(k.Text)
			return m, nil
		}
		switch action := m.settingsScreen.key(s); action {
		case settingsActionBack:
			m.settingsScreen = nil
			m.mode = modeBoard
		case settingsActionLanes:
			m.laneScreen = newLaneScreen(m.store, m.lanes)
			m.mode = modeLanes
		case settingsActionSaved:
			// The board draws by the new value from now on.
			if err := m.reload(); err != nil {
				m.notify(err.Error(), true)
			}
		case settingsActionDefaultBoard:
			db, err := lane.LoadDefaultBoard()
			if err != nil {
				m.notify(err.Error(), true)
			} else {
				m.board = newDefaultBoardScreen(m.lanes, db)
				m.mode = modeDefaultBoard
			}
		}
		return m, nil

	case modeDefaultBoard:
		done, cmd := m.board.key(s)
		if done {
			m.board = nil
			m.mode = modeSettings
		}
		return m, cmd

	case modeProjects:
		switch s {
		case "esc", "q", "p":
			m.mode = modeBoard
		case "j", "down":
			if m.projIdx < len(m.projects)-1 {
				m.projIdx++
			}
		case "k", "up":
			if m.projIdx > 0 {
				m.projIdx--
			}
		case "enter":
			if m.projIdx < len(m.projects) {
				cmd := m.switchBoard(m.projects[m.projIdx].Root)
				// A board that would not open says why, over this list.
				if m.mode != modeMessage {
					m.mode = modeBoard
				}
				return m, cmd
			}
		case "x":
			// Removing a board is offered where you already stand looking at
			// the list of them, and it opens a screen rather than acting: this
			// is the one key on this screen that cannot be taken back.
			if m.projIdx < len(m.projects) {
				p := m.projects[m.projIdx]
				m.drop = newDropBoard(p.Root, p.Name, p.Root == m.projectRoot)
				m.mode = modeDropBoard
			}
		}
		return m, nil

	case modeDropBoard:
		if m.drop == nil {
			m.mode = modeProjects
			return m, nil
		}
		done, removed := m.drop.key(s)
		if !done {
			return m, nil
		}
		m.drop = nil
		m.mode = modeProjects
		if removed {
			// Load drops any board whose .jaira is gone, so a fully removed one
			// leaves the list by itself; a partly removed one stays, correctly.
			m.projects = project.Load()
			if m.projIdx >= len(m.projects) {
				m.projIdx = max(0, len(m.projects)-1)
			}
			m.refreshLiveBoards()
		}
		return m, nil

	case modeDetail:
		m.copied = false
		m.diffOpened, m.diffOpenErr = "", false
		switch s {
		case "esc", "q", "enter":
			// In the diff pane enter opens the selected file, or closes it again.
			if s == "enter" && m.diffFocus && m.diffPaneShown() {
				m.toggleDiffFile()
				return m, nil
			}
			// One level back: out of the split first, onto the ticket the follow-up
			// was written for, and only then out of the ticket.
			if m.follow != nil {
				m.closeFollowUp()
				return m, nil
			}
			m.leaveDetail()
		case "n":
			m.startFollowUp()
		case "l":
			// The same window, over the open ticket rather than over the
			// board. This is where it is wanted most: reading one ticket is
			// exactly when "what else is this attached to" comes up.
			m.openLinks()
		case "tab":
			if m.follow != nil {
				m.follow.focusLeft = !m.follow.focusLeft
			} else if m.diffPaneShown() {
				m.diffFocus = !m.diffFocus
			}
		case "left":
			if m.diffFocus && m.diffPaneShown() {
				m.diffPan(-diffPanStep)
			}
		case "right":
			if m.diffFocus && m.diffPaneShown() {
				m.diffPan(diffPanStep)
			}
		case "o":
			if m.diffPaneShown() {
				return m, m.openDiffRow()
			}
		case "shift+down":
			m.scrollSrc(1)
		case "shift+up":
			m.scrollSrc(-1)
		case "e":
			m.startEdit()
		case "E":
			return m.openInEditor()
		case "a":
			if m.atHumanCheckpoint() {
				m.accept()
			} else if m.waitsHere(m.detail) {
				m.openSettle()
			}
		case "f":
			if m.atHumanCheckpoint() {
				m.followUp()
			}
		case "y":
			if m.detail != nil {
				m.copied = true
				return m, tea.SetClipboard(m.detail.ID)
			}
		case "m":
			m.openMove()
		case "X":
			// Not x: x is archive on the board and must keep meaning that
			// everywhere. Shift, then the handle typed back — the only
			// irreversible thing the board can do costs two deliberate acts.
			if m.detail != nil && !m.refuseLogged(m.detail) && !m.refuseReferenced(m.detail) {
				m.mode = modeDelete
				m.input = ""
			}
		case "R":
			m.startReject(m.detail)
		case "H":
			m.openHandOver()
		case "T":
			m.openTake()
		case "b":
			// A blocked ticket names its blocker; the reader's next question is
			// always "and what is that one waiting on" — so the link is walkable.
			// Repeated presses follow the chain; esc returns to the board.
			if m.detail != nil && len(m.detail.BlockedBy) > 0 {
				// The first ticket it waits on; a pull request is no ticket
				// to open, so one that waits only on pull requests says so.
				dep := ""
				for _, d := range m.detail.BlockedBy {
					if _, isPR, _ := ticket.ParsePRRef(d); !isPR {
						dep = d
						break
					}
				}
				if dep == "" {
					m.notify("waits for "+strings.Join(m.detail.BlockedBy, ", ")+" — a pull request, not a ticket", false)
				} else if full, err := m.store.Load(dep); err != nil {
					m.notify(err.Error(), true)
				} else {
					m.detail = full
					m.detailScroll = 0
				}
			}
		// Arrows scroll, j/k switch tickets: the arrows are the base movement
		// vocabulary and must work on every screen a ticket can be read on,
		// while jumping to the neighbouring ticket stays one key away. In the
		// split they move whichever pane tab has focused.
		case "down":
			m.scrollFocused(1)
		case "up":
			m.scrollFocused(-1)
		case "pgdown", "ctrl+d":
			m.scrollFocused(max(1, m.height-4))
		case "pgup", "ctrl+u":
			m.scrollFocused(-max(1, m.height-4))
		case "j":
			m.leaveDetail()
			m.moveCard(1)
		case "k":
			m.leaveDetail()
			m.moveCard(-1)
		}
		return m, nil

	case modeLaneFocus:
		if s == "ctrl+c" {
			m.Close()
			return m, tea.Quit
		}
		m.laneFocusKey(s)
		return m, nil
	}

	// Board mode.
	// 1-9 switches board here exactly as it does in the compact view — both
	// call switchToProject so "which board is number three" is decided once.
	if len(s) == 1 && s[0] >= '1' && s[0] <= '9' {
		return m, m.switchToProject(int(s[0] - '0'))
	}
	switch s {
	case "q", "ctrl+c":
		m.Close()
		return m, tea.Quit
	// The arrows alone change lanes: l opens the link window and L the
	// milestone layer, and an h left meaning "lane left" beside them would
	// be half of a pair whose other half now does something else.
	case "left":
		m.stepLane(-1)
	case "right":
		m.stepLane(1)
	case "j", "down":
		m.moveCard(1)
	case "k", "up":
		m.moveCard(-1)
	case "g":
		m.cardIdx = 0
	case "G":
		m.cardIdx = len(m.cols[m.laneIdx].tickets) - 1
		m.clampCursor()
	case "enter":
		m.openDetail()
	case "x":
		m.archiveSelected()
	case "R":
		m.startReject(m.selected())
	case "H":
		m.openHandOver()
	case "T":
		// Not t: t is the legend of the tags.
		m.openTake()
	case "v":
		// The compact view: the whole flow on one screen, for watching several
		// agents rather than working one ticket.
		m.mode = modePipeline
	case "z":
		// Next to v: both are about what the screen shows, not about a ticket.
		m.toggleEmptyLanes()
	case "c":
		m.toggleAnim()
	case "t":
		// The legend for the colour a tagged card's box is drawn in. It is
		// drawn over the board, so it has to record what it is covering.
		m.returnTo = m.mode
		m.mode = modeLegend
	case "M":
		// Not m: m is move and must keep meaning that. The picker narrows the
		// board to the rounds of work ticked in it, which is the whole reason
		// a milestone is worth having.
		if len(m.milestones) == 0 {
			m.notify("No milestones on this board yet.\n\nCreate one with 'jaira milestone create <name>' and add tickets to it.", false)
		} else {
			m.openTicks(modeMilestones, "milestone")
		}
	case "b":
		// The window of every board. Not F: f is the follow-up on an open
		// ticket. The detail view has a b of its own, which never reaches
		// here.
		m.openBoards()
	case "shift+down":
		// shift, because the arrows alone already move between lanes and
		// cards. The open ticket scrolls on shift+arrows instead, in its own
		// handler.
		m.stepBoard(1)
	case "shift+up":
		m.stepBoard(-1)
	case "u":
		// Next to the milestone picker in purpose: narrowing the board to
		// some of the people on it, through the same one filter.
		m.openUsers()
	case "l":
		// Everything connected to this card, wherever the other end now
		// lives — the board, a ref, the logbook, the archive.
		m.openLinks()
	case "L":
		// The board's second view: the milestones as bubbles, what comes
		// after what, and how far along each one is.
		m.openLayer()
	case "i":
		// Comms: notifications for you, and the chat with your team.
		m.openComms()
	case "/":
		m.mode = modeFilter
		m.input = m.filter
	case "esc":
		if m.filter != "" {
			m.filter, m.input = "", ""
			m.rebuild()
		}
	case "?":
		m.mode = modeHelp
		m.detailScroll = 0
	case "p":
		// The list can change while the TUI is open (another board opened
		// elsewhere), so this reload stays — it is just no longer the only place
		// the list gets loaded.
		m.projects = project.Load()
		m.projIdx = 0
		m.refreshLiveBoards()
		if len(m.projects) <= 1 {
			m.notify("No other boards recorded yet.\n\nOpen jaira inside another repository and it will appear here.", false)
		} else {
			m.mode = modeProjects
		}
	case "n":
		m.mode = modeCreate
		m.input = ""
	case "m":
		m.openMove()
	case "r":
		if err := m.reload(); err != nil {
			m.notify(err.Error(), true)
		} else {
			m.notify("Reloaded", false)
		}
	case "S":
		m.settingsScreen = newSettingsScreen(m.store.Root, m.boardName)
		m.mode = modeSettings
	}
	return m, nil
}

func (m *Model) moveLane(d int) {
	if len(m.cols) == 0 {
		return
	}
	m.laneIdx = (m.laneIdx + d + len(m.cols)) % len(m.cols)
	m.cardIdx = 0
	m.clampCursor()
}

// stepLane is the board's ←/→. With thinEmpty on, it steps over the lanes drawn
// thin (the ones holding no tickets) and lands on the next lane that holds one.
// If only the current lane has tickets, the cursor stays. Lane focus keeps
// moveLane, which steps onto every lane.
func (m *Model) stepLane(d int) {
	if !m.thinEmpty || len(m.cols) == 0 {
		m.moveLane(d)
		return
	}
	n := len(m.cols)
	for i := 1; i < n; i++ {
		j := ((m.laneIdx+d*i)%n + n) % n
		if len(m.cols[j].tickets) > 0 {
			m.laneIdx = j
			m.cardIdx = 0
			m.clampCursor()
			return
		}
	}
	// Every lane is empty (e.g. a filter matches nothing): step one lane as before.
	if len(m.cols[m.laneIdx].tickets) == 0 {
		m.moveLane(d)
	}
}

// toggleEmptyLanes flips whether lanes holding no tickets are drawn thin.
// A thin lane is still on the board, so the cursor may sit on it. The board's
// ←/→ step over thin lanes (stepLane); lane focus is unaffected.
func (m *Model) toggleEmptyLanes() {
	m.thinEmpty = !m.thinEmpty
}

// cardSlots is how many colour slots a card's bar carries — one per row of
// cardHeight, so the bar can show more than one tag without the card growing a
// row. cardHeight returns this constant, so raising it makes the card taller
// rather than leaving the bar short of the rows it has to paint.
const cardSlots = 3

// cardSlot is one cell of a card's bar: a registry colour, and whether there is
// one at all. An uncoloured slot is painted in the card's own shade, so it is
// invisible rather than blank.
type cardSlot struct {
	colour   int
	coloured bool
}

// cardColors is the bar down a card's left edge, read top to bottom: slot 1 is
// the registry's colour for the ticket's first tag, slot 2 for its second and
// slot 3 for its third, all in the order the tags stand on the ticket. All
// three slots belong to tags; the sprint marker moved off this bar (ticket
// 0YGWXQ).
//
// A tag with no line in the registry, a missing tag, and any tag past the
// third all leave their slot uncoloured: the card renders with the lane's
// shade there, so a tag nobody has assigned a colour to costs nothing on the
// board, only a colourless line in the legend.
func (m *Model) cardColors(t *ticket.Ticket) [cardSlots]cardSlot {
	var slots [cardSlots]cardSlot
	if m.tags == nil {
		return slots
	}
	// Only the first cardSlots tags are drawn; the rest stay on the ticket
	// and in `jaira show`. This is a display limit, never a validation one —
	// boards already carry tickets with more tags than there are slots.
	for i := 0; i < cardSlots && i < len(t.Tags); i++ {
		if c, ok := m.tags.Colour(t.Tags[i]); ok {
			slots[i] = cardSlot{colour: c, coloured: true}
		}
	}
	return slots
}

// milestoneColors is the bar down a card's RIGHT edge, read top to bottom and
// mirrored to cardColors: slot 1 is the colour of the first milestone holding
// this ticket, slot 2 the second, slot 3 the third, in the order the milestone
// files give them — which is an order a person controls by editing a file.
//
// Two edges rather than two halves of one bar: the left bar says what a ticket
// is about and the right says which round of work it belongs to, and those are
// answers to different questions. Putting them on opposite edges is what makes
// them readable at a glance without a legend telling you which cell means
// which.
//
// A ticket in no milestone leaves every slot uncoloured, and a fourth
// milestone colours nothing — the same display limit the tag bar has, never a
// validation one.
func (m *Model) milestoneColors(t *ticket.Ticket) [cardSlots]cardSlot {
	var slots [cardSlots]cardSlot
	if m.mstones == nil {
		return slots
	}
	held := m.mstones.For(t.ID)
	for i := 0; i < cardSlots && i < len(held); i++ {
		if ms := held[i]; ms.HasColour() {
			slots[i] = cardSlot{colour: ms.Colour, coloured: true}
		}
	}
	return slots
}

// milestoneNames is the milestone picker's rows as the labels they show: the
// name, and <name>-<ID> where two milestones share one.
func (m *Model) milestoneNames() []string {
	labels := milestone.Labels(m.milestones)
	out := make([]string, len(m.milestones))
	for i, ms := range m.milestones {
		out[i] = labels[ms.ID]
	}
	return out
}

// activeTags is every tag carried by a ticket on the board, deduplicated and
// sorted. It reads m.tickets — every ticket the board holds, not only the
// ones a lane happens to have on screen — so the legend does not change
// underneath a scroll or a narrow terminal that hides a lane.
func (m *Model) activeTags() []string {
	seen := map[string]bool{}
	var names []string
	for _, t := range m.tickets {
		for _, raw := range t.Tags {
			// Deduplicated on the normalized form, so a hand-written "UI"
			// beside "ui" is one legend line, not a coloured one and a
			// colourless twin.
			name := raw
			if n, _, err := tag.Normalize(raw); err == nil {
				name = n
			}
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	return names
}

func (m *Model) moveCard(d int) {
	m.cardIdx += d
	m.clampCursor()
}

// notify puts a message on screen. Dismissing it goes back to the page it was
// raised on. A message raised by the move picker keeps the picker's own answer:
// the picker is on its way out, and the page behind it is what the message
// belongs to. The rest dismiss to the board: the legend and the u/M pickers
// keep their own way back in returnTo, which a message over them would
// overwrite. Comms keeps the page it was opened over (the board) for the same
// reason: a message raised in it must not make Comms its own way back.
func (m *Model) notify(msg string, isErr bool) {
	m.message, m.isErr = msg, isErr
	switch m.mode {
	case modeBoard, modePipeline, modeLaneFocus, modeDetail, modeLinks, modeLayer,
		modeSettings, modeLanes, modeDefaultBoard, modeProjects:
		m.returnTo = m.mode
	case modeMove, modeMessage, modeComms:
		// Leave returnTo alone.
	case modeSendBack:
		// Back to the prompt with what was typed: the send-back keeps its
		// own way back in sendingBack.
		m.returnTo = modeSendBack
	case modeSettle:
		m.returnTo = modeSettle
	case modeEdit:
		// A draft is on no disk: a refused save goes back to what was typed.
		m.returnTo = modeBoard
		if m.editDraft() != nil {
			m.returnTo = modeEdit
		}
	default:
		m.returnTo = modeBoard
	}
	m.mode = modeMessage
}

func (m *Model) openDetail() {
	t := m.selected()
	if t == nil {
		return
	}
	// A logbook card was read whole when the window was loaded, and from its
	// own file: Load would answer from the board, which for a ticket that is
	// filed and on the board at once is the other copy.
	full := t
	if !m.isLogged(t) {
		var err error
		if full, err = m.store.Load(t.ID); err != nil {
			m.notify(err.Error(), true)
			return
		}
	}
	m.showDetail(full)
}

// showDetail opens full's detail. Looking at the ticket is what acks the
// assignments the inbox held about it, so every way into the detail comes
// through here.
func (m *Model) showDetail(full *ticket.Ticket) {
	m.showDetailWithoutAck(full)
	m.ackTicket(full.ID)
}

// showDetailWithoutAck shows full without acking anything: Comms opens a ticket
// this way, because it acks only the entry it was opened from.
func (m *Model) showDetailWithoutAck(full *ticket.Ticket) {
	m.detail = full
	m.detailFrom = m.mode
	m.detailScroll = 0
	m.mode = modeDetail
}

// isMe reports whether a recorded name is this person, under any of the names
// they go by. One person is not one string — a work address in one ticket, a
// git user.name in another — and a marker that called your own change somebody
// else's would be worse than no marker at all.
func (m *Model) isMe(who string) bool {
	who = strings.TrimSpace(who)
	if who == "" {
		return false
	}
	for _, a := range m.myAliases {
		if identity.Same(a, who) {
			return true
		}
	}
	return identity.Same(m.me, who)
}

// subject is the ticket a key acts on: the open one in the details, which the
// board cursor need not be on, and the card under the cursor everywhere else.
func (m *Model) subject() *ticket.Ticket {
	if m.mode == modeDetail {
		return m.detail
	}
	return m.selected()
}

func (m *Model) openMove() {
	t := m.subject()
	if t == nil || m.refuseLogged(t) {
		return
	}
	lanes, err := m.lanesOf(t)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	m.moving, m.moveLanes = t, lanes
	m.moveTarget = 0
	for i, l := range lanes.Lanes {
		if l.ID == t.Status {
			m.moveTarget = i
		}
	}
	m.returnTo = m.mode
	m.mode = modeMove
}

// lanesOf is the lanes of the board t runs on. The details can show a ticket of
// another board than the one on the screen.
func (m *Model) lanesOf(t *ticket.Ticket) (*lane.Set, error) {
	b := lane.BoardOf(t)
	if b == m.boardName {
		return m.lanes, nil
	}
	if set := m.otherLanes[b]; set != nil {
		return set, nil
	}
	set, err := lane.LoadBoard(m.store.Root, b)
	if err != nil {
		return nil, err
	}
	if m.otherLanes == nil {
		m.otherLanes = map[string]*lane.Set{}
	}
	m.otherLanes[b] = set
	return set, nil
}

// lanesShown is lanesOf for drawing t: a board that cannot be read leaves the
// lanes on the screen, and the key that needs its own says why it cannot.
func (m *Model) lanesShown(t *ticket.Ticket) *lane.Set {
	if set, err := m.lanesOf(t); err == nil {
		return set
	}
	return m.lanes
}

// gateEnvFor is gateEnv against the board t runs on, as the CLI's envFor is.
func (m *Model) gateEnvFor(t *ticket.Ticket) (gate.Env, error) {
	lanes, err := m.lanesOf(t)
	env := m.gateEnv()
	if lanes != m.lanes && err == nil {
		env.Lanes = lanes
	}
	return env, err
}

// linkIndex is this reload's relation index, built on first use so a board
// that never asks about a link never reads the logbook at all.
func (m *Model) linkIndex() *link.Index {
	if m.index == nil {
		m.index = link.Build(m.store, m.lanes, m.allTickets)
	}
	return m.index
}

// gateEnv assembles the state gate.CheckAdvance needs, the same way the CLI's
// loadEnv does, so both interfaces enforce identically — the promise
// core/gate's own package doc makes. The two render sites below (renderCard,
// renderDetail) pay nothing extra for the DeriveCommits closure: gate.Ready
// and gate.Actionable never call it, only CheckAdvance does, and that only
// runs at the moment a move is actually attempted.
func (m *Model) gateEnv() gate.Env {
	repo := &gitrepo.Repo{Dir: m.store.WorkTree()}
	return gate.Env{
		People: boardPeople.Load(),
		Lanes:  m.lanes,
		All:    m.allTickets,
		// Without this the board and the command line disagree about the
		// one thing this pair of fields exists for: a blocker that finished
		// and was filed away clears the dependency in the CLI and went on
		// blocking here.
		Satisfied: m.linkIndex().Satisfied,
		// The board reads what list and next last learned about a pull
		// request and never asks the forge itself: it has to stay instant.
		PR: m.prWait,
		DeriveCommits: func(t *ticket.Ticket) []string {
			shas, err := repo.CommitsForTicket(t.Path, t.ID)
			if err != nil {
				return nil
			}
			return shas
		},
		// Asked only once DeriveCommits found nothing, at the same lane.
		CommitsElsewhere: func(t *ticket.Ticket) []string {
			branches, _ := repo.BranchesNamingTicket(t.ID)
			return branches
		},
		// Asks git only for a move into a lane a person releases.
		Hunt: func(t *ticket.Ticket) gate.HuntReport {
			return gate.HuntReport(repo.HuntCheck(t))
		},
		// Asks git only for a ticket on the short path that is moved on.
		Outgrown: func(t *ticket.Ticket) (string, error) {
			return shortpath.Outgrown(m.store.Root, m.store.WorkTree(), t, true)
		},
	}
}

// prWait answers a blocked-by pr#<n> from the shared cache list and next
// fill, never from the forge. The checker lives until the next reload, so
// a render reads the cache file at most once, and a long-running board sees
// what a later command wrote.
func (m *Model) prWait(n int) gate.PRWait {
	if m.prCacheRoot != m.store.Root {
		m.prCacheRoot, m.prCacheFile, m.prCheck = m.store.Root, "", nil
	}
	if m.prCheck == nil {
		if m.prCacheFile == "" {
			// RepoStateDir asks git: once per repository, not per reload.
			m.prCacheFile = filepath.Join(m.store.RepoStateDir(), pr.CacheFile)
		}
		m.prCheck = &pr.Checker{File: m.prCacheFile, Offline: true}
	}
	a := m.prCheck.Ask(n)
	return gate.PRWait{Merged: a.Merged(), Why: a.Why()}
}

// applyMove moves the ticket the picker was opened for to the lane it points at.
func (m *Model) applyMove() {
	t := m.moving
	if t == nil || m.moveTarget >= len(m.moveLanes.Lanes) {
		m.mode = m.returnTo
		return
	}
	if m.unseen(t) {
		return
	}
	m.moveTo(t.ID, m.moveLanes.Lanes[m.moveTarget], "")
}

// unseen refuses to act on t when the ticket has been written since t was put on
// the screen, in another worktree or by a teammate: a write lands on the newest
// state, and what a person decides here holds for the one they looked at. The
// screen shows the new state afterwards, and the key works on that.
func (m *Model) unseen(t *ticket.Ticket) bool {
	if m.detail != nil && m.detail.ID == t.ID && (m.mode == modeDetail || m.returnTo == modeDetail) {
		t = m.detail
	}
	now, err := m.store.Load(t.ID)
	if err != nil {
		m.notify(err.Error(), true)
		return true
	}
	if t.Doc() == nil || bytes.Equal(now.Doc().Bytes(), t.Doc().Bytes()) {
		return false
	}
	m.pending = nil
	switch m.mode {
	case modeDelete:
		m.mode = modeDetail
	case modeMove, modeReject, modeMessage:
		m.mode = m.returnTo
	}
	if m.detail != nil && m.detail.ID == t.ID {
		m.detail = now
	}
	why := ticket.Handle(t.ID) + " was changed while you looked at it, and is in " + now.Status + " now; nothing was done. Look at it again."
	if err := m.reload(); err != nil {
		why += "\n\n" + err.Error()
	}
	m.notify(why, true)
	return true
}

// confirmSendBack carries out the send-back the prompt was opened for — that
// ticket, not whichever the cursor rests on now — and only while it still
// sits in the lane it was sent back from: a ticket that moved while the
// reason was typed is not moved again on a reason written for where it was.
func (m *Model) confirmSendBack(why string) {
	sb := m.leaveSendBack()
	t, err := m.store.Load(sb.id)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	if t.Status != sb.from {
		m.notify(fmt.Sprintf("%s left %s while you typed, to %s — nothing was moved. Your reason was:\n\n  %s",
			ticket.Handle(sb.id), sb.from, t.Status, why), true)
		return
	}
	m.moveTo(sb.id, sb.target, why)
}

// leaveSendBack closes the reason prompt onto the page it was opened from.
// returnTo is set back as well: a message raised over the prompt pointed it
// at the prompt, and a move that finishes after would reopen it empty.
func (m *Model) leaveSendBack() *sendBack {
	sb := m.sendingBack
	m.sendingBack, m.input = nil, ""
	m.mode, m.returnTo = sb.back, sb.back
	return sb
}

// moveTo runs the same gate checks and the same core mutation the CLI uses.
// why is what a person typed for a send-back out of their own lane, empty
// until the prompt has asked for it, or with the settle window open the note it wrote.
func (m *Model) moveTo(id string, target *lane.Lane, why string) {
	full, err := m.store.Load(id)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	env, err := m.gateEnvFor(full)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	// Work a person sends back out of their own lane leaves with the reason,
	// or the next session finds the ticket in an earlier lane and no word of
	// what was wrong with it — the loss fe5a979 kept the follow-up ticket for.
	// An empty reason keeps the prompt open, as reject's does.
	note := ""
	var answers *ticket.Ticket
	if m.settling != nil {
		answers, note = m.settling.t, why
	} else if sendsBackFromPerson(env.Lanes, full.Status, target.ID) {
		if why == "" {
			m.sendingBack = &sendBack{id: full.ID, from: full.Status, target: target, back: m.returnTo}
			m.input = ""
			m.mode = modeSendBack
			return
		}
		note = fmt.Sprintf("sent back to %s from %s: %s", target.ID, full.Status, why)
	}
	// Moving an unassigned ticket claims it — the same rule the CLI's move
	// applies. Set before the gate check so the promotion gate's assignee
	// requirement is satisfied by the pull itself.
	me := identity.Current(m.store.Root)
	claiming := strings.TrimSpace(full.Assignee) == ""
	if claiming {
		full.Assignee = me
	}
	vs := gate.CheckAdvance(env, full, gate.Request{
		To: target.ID, Actor: me, ActorAliases: identity.Aliases(m.store.Root), ByPerson: true,
	})
	if len(vs) > 0 {
		m.pending = &pendingMove{
			ticketID: full.ID,
			shown:    full,
			target:   target,
			actor:    me,
			claiming: claiming,
			refusals: vs,
			note:     note,
			answers:  answers,
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Cannot move to %s:\n\n", target.Name)
		b.WriteString(refusalBullets(vs))
		b.WriteString("\nEdit the ticket to supply what is missing, or press f to override — the same override the CLI spells --force.")
		m.notify(b.String(), true)
		return
	}
	m.pending = nil
	// Move re-runs the gate itself; nothing has changed the ticket between the
	// pre-check above and here, so it lands the same verdict and writes.
	res, err := move.Move(m.store, env, full.ID, move.Request{
		To: target.ID, Actor: me, ActorAliases: identity.Aliases(m.store.Root), ByPerson: true,
		ClaimOnPull: true, Note: note, Answers: answers, Folder: m.settleFolder(), Prepare: m.settlePrepare(),
	})
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	trimMsg := settleMessage(res.Trimmed, res.Kept, res.Filed, res.Holds, target.ID)
	if res.LeftShortPath != "" {
		left := fmt.Sprintf("%s left the short path: %s.\nIt is in %s, and every lane counts again.",
			ticket.Handle(full.ID), res.LeftShortPath, res.Ticket.Status)
		trimMsg = strings.TrimSpace(left + "\n\n" + trimMsg)
	}
	trimErr := res.SettleErr
	if env.Lanes.GivesBack(full.Status, res.Ticket.Status) {
		m.givenBack = full.ID
	}
	m.finishMove(full.ID)
	if m.mode == modeMessage {
		// finishMove has worse news of its own; do not paper over it.
		return
	}
	if trimErr != nil {
		if trimMsg != "" {
			trimMsg += "\n"
		}
		m.notify(trimMsg+"trimming the "+target.ID+" lane failed: "+trimErr.Error(), true)
		return
	}
	if trimMsg != "" {
		m.notify(trimMsg, false)
	}
}

// sendsBackFromPerson reports a move from a lane a person decides in — one
// only a person may move work on from, or one a question waits in — to an
// earlier lane: the give-back that has to say why.
func sendsBackFromPerson(lanes *lane.Set, from, to string) bool {
	l, ok := lanes.Get(from)
	return ok && (l.RequiresHumanExit || l.RequiresQuestion) && lanes.SendsBack(from, to)
}

// sendBackPrompt is the status line while a send-back waits for its reason.
func (m *Model) sendBackPrompt() string {
	to := ""
	if m.sendingBack != nil {
		to = ticket.Handle(m.sendingBack.id) + " to " + m.sendingBack.target.ID
	}
	return styWarn.Render("send back "+to+" — what is still open: ") + m.input + stySelected.Render("▏")
}

func refusalBullets(vs gate.Violations) string {
	var b strings.Builder
	for _, v := range vs {
		fmt.Fprintf(&b, "  • %s\n", v.Message)
	}
	return b.String()
}

// armForce is the first f: it asks again rather than writing. A gate refusal is
// the project's own opinion about the ticket, so overriding it takes two keys.
func (m *Model) armForce() {
	p := m.pending
	p.confirm = true
	var b strings.Builder
	fmt.Fprintf(&b, "Move %s to %s anyway, overriding %d refusal(s)?\n\n",
		ticket.Handle(p.ticketID), p.target.Name, len(p.refusals))
	b.WriteString(refusalBullets(p.refusals))
	m.notify(b.String(), true)
}

// forceMove carries out the move the gate refused. This is the TUI's --force:
// the CLI overrides by simply not returning the refusal and then running the
// same mutation (internal/cli/flow.go), so the two agree on what a forced move
// leaves behind — including that nothing is written to record the override. What
// it overrode is said out loud instead, the way the CLI prints it.
func (m *Model) forceMove() {
	p := m.pending
	m.pending = nil
	if m.unseen(p.shown) {
		return
	}
	env, err := m.gateEnvFor(p.shown)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	res, err := move.Move(m.store, env, p.ticketID, move.Request{
		To: p.target.ID, Actor: p.actor, ActorAliases: identity.Aliases(m.store.Root),
		Force: true, ByPerson: true, ClaimOnPull: true, Note: p.note, Answers: p.answers, Folder: m.settleFolder(), Prepare: m.settlePrepare(),
	})
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s → %s\n\nOverrode %d gate refusal(s):\n\n",
		ticket.Handle(p.ticketID), p.target.Name, len(p.refusals))
	b.WriteString(refusalBullets(p.refusals))

	trimMsg := settleMessage(res.Trimmed, res.Kept, res.Filed, res.Holds, p.target.ID)
	trimErr := res.SettleErr
	if env.Lanes.GivesBack(p.shown.Status, res.Ticket.Status) {
		m.givenBack = p.ticketID
	}
	m.finishMove(p.ticketID)
	if m.mode == modeMessage {
		// finishMove has worse news of its own; do not paper over it.
		return
	}
	if trimMsg != "" {
		b.WriteString("\n" + trimMsg)
	}
	if trimErr != nil {
		b.WriteString("\ntrimming the " + p.target.ID + " lane failed: " + trimErr.Error())
		m.notify(b.String(), true)
		return
	}
	m.notify(b.String(), false)
}

// settleFolder is the logbook folder (initials-date) a move's settle files
// into, exactly as the CLI's move builds it.
func (m *Model) settleFolder() string {
	return fmt.Sprintf("%s-%s",
		identity.Initials(identity.Current(m.store.Root)), time.Now().Format("20060102"))
}

// settlePrepare stamps commits on each ticket a settle files into the
// logbook, exactly as the CLI's move does.
func (m *Model) settlePrepare() func(*ticket.Ticket) error {
	derive := m.gateEnv().DeriveCommits
	return func(tk *ticket.Ticket) error {
		_, serr := m.store.StampCommits(tk, derive, ticket.StillIn(tk.Status))
		return serr
	}
}

// settleMessage turns a settle's result — as core/move.Result reports it —
// into the notice a move write-site shows: a doorway lane (logbook-on-entry)
// files everything straight into the logbook, a capped lane (holds) trims the
// oldest beyond the newest Holds. The message names every ticket that left —
// including the ones already gone when an error stopped the loop, so even a
// partial sweep is never silent.
func settleMessage(trimmed []ticket.Trimmed, kept []string, filed bool, holds int, laneID string) string {
	if len(trimmed) == 0 && len(kept) == 0 {
		return ""
	}
	var b strings.Builder
	for _, tr := range trimmed {
		if filed {
			fmt.Fprintf(&b, "%s filed to the logbook — restore it with 'jaira restore %s'.\n",
				ticket.Handle(tr.ID), filepath.Base(tr.Path))
			continue
		}
		fmt.Fprintf(&b, "%s left for the logbook (%s holds %d) — restore it with 'jaira restore %s'.\n",
			ticket.Handle(tr.ID), laneID, holds, filepath.Base(tr.Path))
	}
	// Kept on purpose, so said plainly beside what left — never as a failure.
	for _, k := range kept {
		fmt.Fprintf(&b, "kept in %s: %s\n", laneID, k)
	}
	return b.String()
}

// finishMove puts the user back on the page the move was started from and
// refreshes what that page shows. An open ticket is reloaded rather than closed:
// the move was made while looking at it, so it has to show the lane it landed
// in, not the one it left.
func (m *Model) finishMove(id string) {
	if m.settling != nil {
		m.closeSettle()
	}
	m.mode = m.returnTo
	if err := m.reload(); err != nil {
		m.notify(err.Error(), true)
		return
	}
	// A move the user made themselves still follows the ticket — unlike one made
	// from another shell, this cursor jump is the answer to "where did it go".
	m.selectByID(id)
	if m.mode != modeDetail {
		return
	}
	full, err := m.store.Load(id)
	if err != nil {
		// Closing the ticket is better than leaving a stale one on screen.
		m.leaveDetail()
		return
	}
	m.detail = full
}

// createTicket adds a ticket to the lane new ones go to straight from the board.
func (m *Model) createTicket(title string) {
	now := time.Now()
	me := identity.Current(m.store.Root)
	fields := map[string]string{
		ticket.FieldID:      ticket.NewID(now),
		ticket.FieldTitle:   title,
		ticket.FieldStatus:  m.lanes.NewTicketLane(),
		ticket.FieldReady:   "false",
		ticket.FieldCreator: me,
		// Unassigned on purpose, same as the CLI's create: capturing and
		// claiming are two acts, and the claim happens when someone pulls the
		// ticket into work.
		ticket.FieldCreatedAt: ticket.FormatTime(now),
		ticket.FieldUpdatedAt: ticket.FormatTime(now),
	}
	// On a board picked with b the ticket belongs to that board; today's
	// board writes no board: line, as the CLI's create does not.
	if m.boardName != "" {
		fields[ticket.FieldBoard] = m.boardName
	}
	lists := map[string][]string{ticket.FieldBlockedBy: nil, ticket.FieldCommits: nil}
	// NewBody is the one starting shape for a ticket, CLI or TUI: without this,
	// a board-created ticket had no Options section at all, so a default
	// board's "always brainstorm" setting silently did not apply to half the
	// tickets created against it.
	db, _ := lane.LoadDefaultBoard()
	body := ticket.NewBody(title, nil, lane.ResolveOptions(m.lanes, db))
	if gate.CheckNew(m.lanes, fields, lists, body) != nil {
		m.openDraft(nil, fields, lists, body)
		return
	}
	t, err := gate.Create(m.store, m.lanes, fields, lists, body)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	if err := m.reload(); err != nil {
		m.notify(err.Error(), true)
		return
	}
	m.selectByID(t.ID)
	// Capture stays cheap — the prompt still asks only for a title — but a ticket
	// with nothing but a title cannot leave the backlog, and sending the user to
	// the CLI to fix that was the reason the board could capture work but not
	// specify it. Hand straight over to the field editor instead.
	if full, err := m.store.Load(t.ID); err == nil {
		m.detail = full
		m.startEdit()
	}
}

// refuseReferenced says which tickets still point at t and reports whether any
// do: deleting it would leave them a dangling link, as 'jaira delete' refuses.
func (m *Model) refuseReferenced(t *ticket.Ticket) bool {
	refs, err := m.store.ReferencesTo(t.ID)
	if err != nil {
		m.notify(err.Error(), true)
		return true
	}
	if len(refs) == 0 {
		return false
	}
	handle := ticket.Handle(t.ID)
	m.notify(fmt.Sprintf("%s is still referenced by %s. Nothing was deleted.\n\nDelete or repair those first, or delete it anyway with:\n\n  jaira delete %s --force",
		handle, strings.Join(refs, ", "), handle), true)
	return true
}

// confirmDelete removes the open ticket if what was typed is its handle.
//
// A yes/no dialog would be wrong here. Everything else the board does is
// reversible — an archived ticket is restored, a forced move is reported and can
// be moved back — and this is not, so the second step asks for something only
// someone looking at the ticket can supply.
func (m *Model) confirmDelete() {
	t := m.detail
	if t == nil {
		m.mode = modeBoard
		return
	}
	handle := ticket.Handle(t.ID)
	typed := strings.TrimSpace(m.input)
	m.input = ""
	if !strings.EqualFold(typed, handle) {
		m.mode = modeDetail
		m.notify(fmt.Sprintf("That is not %s. Nothing was deleted.", handle), true)
		return
	}
	if m.unseen(t) {
		return
	}
	// Again: somebody may have linked to it while the handle was typed.
	m.mode = modeDetail
	if m.refuseReferenced(t) {
		return
	}
	path, err := m.store.Delete(t.ID, ticket.Unchanged(t))
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	m.mode = modeBoard
	m.detail = nil
	if err := m.reload(); err != nil {
		m.notify(err.Error(), true)
		return
	}
	gone := handle
	if path != "" {
		gone = filepath.Base(path)
	}
	m.notify(fmt.Sprintf("Deleted %s.\n\n%s is gone; there is no restore for this one.", handle, gone), false)
}

// archiveSelected takes a ticket off the board.
//
// It moves the file rather than deleting it, and it is offered here because the
// board is where you notice that a done ticket has stopped being worth looking
// at. Restoring is 'jaira restore', which is why nothing asks for confirmation:
// the action is reversible.
func (m *Model) archiveSelected() {
	t := m.selected()
	if t == nil || m.refuseLogged(t) {
		return
	}
	if m.unseen(t) {
		return
	}
	dst, err := m.store.Archive(t.ID)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	if err := m.reload(); err != nil {
		m.notify(err.Error(), true)
		return
	}
	m.mode = modeBoard
	m.detail = nil
	m.notify(fmt.Sprintf("Archived %s.\n\nNothing was deleted — bring it back with:\n\n  jaira restore %s",
		ticket.Handle(t.ID), filepath.Base(dst)), false)
}

// startReject opens the window that explains what rejecting t does and asks for
// the reason (rejectWindow). Nothing is written before its y.
//
// Its own key rather than a question on x: x tidies a ticket away and must
// go on doing only that, and a rejection is a decision with a reason, which
// is what tells the two apart in the archive months later. The board is a
// person at a keyboard, so nothing here asks whether the caller may reject —
// that refusal is the CLI's, which agents drive.
func (m *Model) startReject(t *ticket.Ticket) {
	if t == nil || m.refuseLogged(t) {
		return
	}
	m.returnTo = m.mode
	m.rejecting, m.rejectAsk = t, false
	m.input = ""
	m.mode = modeReject
}

// confirmReject rejects the ticket with the typed reason. Without one the
// archive says so, and still tells the ticket from one x tidied away.
//
// A card with no file here is rejected on its ref, which needs the network,
// so that runs as a command and refRejected reports it.
func (m *Model) confirmReject() tea.Cmd {
	t, why := m.rejecting, cmp.Or(strings.TrimSpace(m.input), noRejectReason)
	m.input, m.rejecting = "", nil
	if m.unseen(t) {
		return nil
	}
	if t.RefOnly {
		return m.rejectOnRef(t, why)
	}
	// Stamped before the ticket leaves the board, as 'jaira reject' does:
	// a rejected ticket's commits are the record of what was tried.
	// Best-effort, like there — finding none must not stop the rejection.
	_, _ = m.store.StampCommits(t, m.gateEnv().DeriveCommits)
	dst, err := m.store.Reject(t.ID, ticket.RejectWontfix, why, "", time.Now())
	if err != nil {
		m.mode = m.returnTo
		m.notify(err.Error(), true)
		return nil
	}
	m.mode = modeBoard
	m.detail = nil
	if err := m.reload(); err != nil {
		m.notify(err.Error(), true)
		return nil
	}
	m.notify(fmt.Sprintf("Rejected %s: %s\n\nIt is in the archive with its reason — bring it back with:\n\n  jaira restore %s",
		ticket.Handle(t.ID), why, filepath.Base(dst)), false)
	return nil
}

// refRejectedMsg is the outcome of rejecting a card on its ref.
type refRejectedMsg struct {
	t      *ticket.Ticket
	why    string
	heldBy string
	err    error
}

// rejectOnRef rejects a card that has no file here on its ref, as 'jaira
// reject' does: no archive file in this checkout's branch, and everybody sees
// it after their next fetch. It fetches and pushes, so it runs off the update
// loop.
func (m *Model) rejectOnRef(t *ticket.Ticket, why string) tea.Cmd {
	y := m.refSync
	m.mode = modeBoard
	m.detail = nil
	m.notify(fmt.Sprintf("Rejecting %s on its ref …", ticket.Handle(t.ID)), false)
	return func() tea.Msg {
		_, heldBy, err := y.Reject(t.ID, ticket.RejectWontfix, why, "", time.Now())
		return refRejectedMsg{t: t, why: why, heldBy: heldBy, err: err}
	}
}

func (m *Model) refRejected(msg refRejectedMsg) {
	h := ticket.Handle(msg.t.ID)
	if msg.err != nil {
		m.notify(fmt.Sprintf("%s was not rejected: %v\n\nNothing was written.", h, msg.err), true)
		return
	}
	if err := m.reload(); err != nil {
		m.notify(err.Error(), true)
		return
	}
	text := fmt.Sprintf("Rejected %s: %s\n\nWritten to its ref, not to a file here — everybody sees it after their next fetch.", h, msg.why)
	if msg.heldBy != "" {
		text += "\n\n" + refsync.HeldByWarning(h, msg.heldBy)
	}
	m.notify(text, false)
}
