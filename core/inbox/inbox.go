// Package inbox is the list of things that reached this clone and wait for
// the person to see them: tickets handed to them, tickets taken from them, and
// messages. It lives in the repository's state directory, which every worktree
// of the clone shares, so a fetch in one worktree and a board in another read
// the same list. Nothing here is written into a ticket.
package inbox

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/ticket"
)

// FileName is the inbox file inside the state directory.
const FileName = "inbox.json"

// pruneAfter is how long an acked or expired key is remembered. It only has to outlive
// the seen-state of a worktree that has not fetched since the ack; after that
// the key is forgotten and the list stays small.
const pruneAfter = 30 * 24 * time.Hour

// Kind says what an entry is. Recorded kinds are written into the inbox file
// when a fetch sees someone else's change; derived kinds are computed from the
// board state when the inbox is read (see Derive) and are never stored.
type Kind string

const (
	Assigned Kind = "assigned"
	Taken    Kind = "taken"
	Message  Kind = "message"

	// Recorded about messages that cannot be shown as one. Their text is
	// jaira's own.
	Forged   Kind = "forged_message"
	Unopened Kind = "unopened_message"
	Plain    Kind = "plain_message"
	NewKey   Kind = "new_key"
	// FirstKey is about a key that counts unasked: this clone knew none of theirs.
	FirstKey Kind = "first_key"
	// OwnLine is about the user's line on the people list under a name this computer
	// does not hold.
	OwnLine Kind = "own_line"

	// Recorded about another computer of this user (core/remote): what a worker there
	// did, and a command for this one that was not carried out.
	WorkerNews     Kind = "worker_news"
	RefusedCommand Kind = "refused_command"

	// Derived from board state.
	Question      Kind = "question"
	RejectRequest Kind = "reject_request"
	// Task and Info are what waits in the question field and is no question (see
	// ticket.QuestionKind): something to do, something to read and confirm.
	Task          Kind = "task"
	Info          Kind = "info"
	Acceptance    Kind = "acceptance"
	PRReady       Kind = "pr_ready"
	MilestoneDone Kind = "milestone_done"
	AfterDone     Kind = "after_done"

	// ChatQuestion is a question a chat with an agent put to the person, from the
	// cockpit's records on this computer (see WithChat). Looking at it does not
	// make it read: it counts until it is answered or done.
	ChatQuestion Kind = "chat_question"

	// Recorded from someone else's change.
	GaveBack Kind = "gave_back"
	Rejected Kind = "rejected"
	// Mentioned is a note on a ticket that names the reader with @.
	Mentioned    Kind = "mentioned"
	NewMilestone Kind = "new_milestone"
	NewEpic      Kind = "new_epic"
	Roadmap      Kind = "roadmap"
	PRComment    Kind = "pr_comment"
	PRMerged     Kind = "pr_merged"
	PRClosed     Kind = "pr_closed"
	PRAssigned   Kind = "pr_assigned"
	PRReview     Kind = "pr_review_requested"
)

// fromQuestionField reports the kinds that stand for what a ticket has in its question field.
func fromQuestionField(k Kind) bool {
	return k == Question || k == RejectRequest || k == Task || k == Info
}

// Label is the short text a person sees for a kind. An unknown kind reads as
// its own name.
func Label(k Kind) string {
	switch k {
	case Assigned:
		return "assigned to you"
	case Taken:
		return "taken over"
	case Message:
		return "message"
	case Forged:
		return "forged or changed message"
	case Unopened:
		return "message that cannot be opened"
	case Plain:
		return "message without encryption or signature"
	case NewKey:
		return "new key, not confirmed"
	case FirstKey:
		return "first key of a person"
	case OwnLine:
		return "your name on the people list"
	case WorkerNews:
		return "worker on another computer"
	case RefusedCommand:
		return "command for this computer refused"
	case Question:
		return "question for you"
	case RejectRequest:
		return "reject request"
	case Task:
		return "task for you"
	case Info:
		return "for your information"
	case Acceptance:
		return "waiting for your acceptance"
	case PRReady:
		return "pull request ready"
	case MilestoneDone:
		return "milestone done"
	case AfterDone:
		return "still owed after done"
	case ChatQuestion:
		return "question from a chat"
	case GaveBack:
		return "given back to you"
	case Rejected:
		return "rejected"
	case Mentioned:
		return "you are mentioned"
	case NewMilestone:
		return "new milestone"
	case NewEpic:
		return "new epic"
	case Roadmap:
		return "new roadmap entry"
	case PRComment:
		return "review comment on your pull request"
	case PRMerged:
		return "pull request merged"
	case PRClosed:
		return "pull request closed"
	case PRAssigned:
		return "assigned to you on a pull request"
	case PRReview:
		return "review requested from you"
	}
	return string(k)
}

// YourMove reports whether a kind asks something of the reader: a question, a task, an
// information that waits to be confirmed, an acceptance, a step owed after it, a ticket handed to them or back to them, a
// rejection, a mention, a message, or a pull request that waits on them. The rest is for their information.
func YourMove(k Kind) bool {
	switch k {
	case Question, RejectRequest, Task, Info, Acceptance, Assigned, GaveBack, Rejected, Mentioned, Message, Forged, Plain, NewKey, FirstKey, OwnLine, WorkerNews, RefusedCommand,
		PRReady, PRComment, PRAssigned, PRReview, ChatQuestion, AfterDone:
		return true
	}
	return false
}

// sections are the headings a list groups its entries under, in the order that
// counts between two whose newest entries are equally old. The Notification tab of
// the board leaves the messages out: they are in the chat with their sender.
var sections = []struct {
	title string
	kinds []Kind
}{
	{"QUESTIONS FROM CHATS", []Kind{ChatQuestion}},
	{"QUESTIONS", []Kind{Question, RejectRequest}},
	{"TASKS FOR YOU", []Kind{Task}},
	{"FOR YOUR INFORMATION", []Kind{Info}},
	{"ACCEPTANCE", []Kind{Acceptance}},
	{"OWED AFTER DONE", []Kind{AfterDone}},
	{"HANDED TO YOU", []Kind{Assigned, GaveBack}},
	{"MENTIONS", []Kind{Mentioned}},
	{"PR", []Kind{PRReady, PRComment, PRAssigned, PRReview}},
	{"PR CLOSED", []Kind{PRMerged, PRClosed}},
	{"WORKERS ON OTHER COMPUTERS", []Kind{WorkerNews, RefusedCommand}},
	{"CHAT MESSAGES", []Kind{Message}},
	{"KEYS AND UNPROVEN MESSAGES", []Kind{Forged, Plain, NewKey, FirstKey, OwnLine}},
	{"MESSAGES NOT OPENED", []Kind{Unopened}},
	{"TAKEN OVER", []Kind{Taken}},
	{"REJECTED", []Kind{Rejected}},
	{"MILESTONES AND EPICS", []Kind{NewMilestone, NewEpic, Roadmap, MilestoneDone}},
}

// Section is the heading a kind is listed under and its place among the
// headings. An unknown kind goes under OTHER, after all of them.
func Section(k Kind) (order int, title string) {
	for i, s := range sections {
		if slices.Contains(s.kinds, k) {
			return i, s.title
		}
	}
	return len(sections), "OTHER"
}

// Marker is the one ASCII character a list row starts with for a kind. An
// unknown kind has a blank.
func Marker(k Kind) string {
	switch k {
	case Question, RejectRequest, ChatQuestion:
		return "?"
	case AfterDone, Task:
		return "-"
	case Info:
		return "i"
	case Acceptance:
		return "*"
	case GaveBack:
		return "<"
	case Assigned:
		return ">"
	case Rejected, Forged, Plain, NewKey, FirstKey, OwnLine, RefusedCommand:
		return "!"
	case Taken:
		return "~"
	case Message, Unopened, WorkerNews, Mentioned:
		return "@"
	case PRReady, PRComment, PRMerged, PRClosed, PRAssigned, PRReview:
		return "#"
	case NewMilestone, NewEpic, Roadmap, MilestoneDone:
		return "+"
	}
	return " "
}

// Entry is one thing waiting in the inbox. Key identifies it across fetches:
// recording the same key twice keeps one entry, and an acked key never comes
// back.
type Entry struct {
	Key    string    `json:"key"`
	Kind   Kind      `json:"kind"`
	ID     string    `json:"id,omitempty"`
	Title  string    `json:"title,omitempty"`
	From   string    `json:"from"`
	At     time.Time `json:"at"`
	Batch  string    `json:"batch,omitempty"`
	Branch string    `json:"branch,omitempty"`
	Commit string    `json:"commit,omitempty"`
	Text   string    `json:"text,omitempty"`

	// Of a message: what it wants, the ticket or branch it is about, and the
	// language of its text.
	Ask   Ask    `json:"message_kind,omitempty"`
	About string `json:"about,omitempty"`
	Lang  string `json:"lang,omitempty"`

	// Chat is the question of a ChatQuestion. It never leaves this computer:
	// derived entries are written into no file.
	Chat *question.Question `json:"-"`
}

// State is the whole inbox file: what waits, the keys already acked, the keys
// looked at and not acked (Read), and the commit each ticket ref was at when a
// fetch last read it (Seen). Seen is shared by every worktree of the clone, so a
// fetch in any of them classifies a ref change against what the others already
// reported.
type State struct {
	Entries []Entry              `json:"entries"`
	Acked   map[string]time.Time `json:"acked,omitempty"`
	// Read holds the At of each entry when it was looked at (see ReadGone).
	Read map[string]time.Time `json:"read,omitempty"`
	// Since is when an entry came in here, Looked when it was looked at, and Expired
	// when its time was over (see Current): it left Entries then and does not come back.
	Since   map[string]time.Time `json:"since,omitempty"`
	Looked  map[string]time.Time `json:"looked,omitempty"`
	Expired map[string]time.Time `json:"expired,omitempty"`
	// nil until a fetch has written it; a fetch that listed no ticket writes {}.
	Seen map[string]string `json:"seen"`
}

// Load reads the inbox in dir. A clone that has never had an entry has no file
// and an empty inbox, not an error. An inbox.json that does not parse is moved to
// inbox.json.corrupt, replacing an older one, and read as empty, so a fetch goes
// on. The move holds the inbox lock: a file another process has just written in
// its place must not be moved.
func Load(dir string) (*State, error) {
	st, err := read(dir)
	if !errors.Is(err, errUnreadable) {
		return st, err
	}
	unlock, err := ticket.LockFile(filepath.Join(dir, "inbox.lock"))
	if err != nil {
		return nil, err
	}
	defer unlock()
	return loadLocked(dir)
}

// loadLocked is Load for a caller that already holds the inbox lock.
func loadLocked(dir string) (*State, error) {
	st, err := read(dir)
	if !errors.Is(err, errUnreadable) {
		return st, err
	}
	path := filepath.Join(dir, FileName)
	if err := os.Rename(path, path+".corrupt"); err != nil {
		return nil, err
	}
	return &State{}, nil
}

var errUnreadable = errors.New("inbox: unreadable")

func read(dir string) (*State, error) {
	raw, err := ticket.ReadAtomic(filepath.Join(dir, FileName))
	if errors.Is(err, fs.ErrNotExist) {
		return &State{}, nil
	}
	if err != nil {
		return nil, err
	}
	var st State
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, errUnreadable
	}
	return &st, nil
}

// Record adds entries that are not there yet, not acked and not expired, and returns the
// ones it added: what a fetch found new, as opposed to what was already
// waiting. Each write is a read-modify-write under the lock, so two processes
// recording at once lose nothing.
func Record(dir string, entries ...Entry) ([]Entry, error) {
	if len(entries) == 0 {
		return nil, nil
	}
	return RecordFetch(dir, nil, entries...)
}

// RecordFetch is Record for a fetch: the same write also replaces the stored
// Seen map with seen, the ticket refs this fetch listed, so the inbox is written
// even when nothing is new, the next fetch in any worktree classifies against
// these commits, and a ref that is gone leaves Seen with it. A nil seen leaves
// Seen as it is.
func RecordFetch(dir string, seen map[string]string, entries ...Entry) ([]Entry, error) {
	var added []Entry
	err := update(dir, func(st *State, now time.Time) {
		if seen != nil {
			st.Seen = seen
		}
		have := map[string]bool{}
		for _, e := range st.Entries {
			have[e.Key] = true
		}
		for _, e := range entries {
			if have[e.Key] {
				continue
			}
			if _, acked := st.Acked[e.Key]; acked {
				continue
			}
			if _, expired := st.Expired[e.Key]; expired {
				st.Expired[e.Key] = now // remembered for as long as fetches find it
				continue
			}
			have[e.Key] = true
			st.Since[e.Key] = now
			st.Entries = append(st.Entries, e)
			added = append(added, e)
		}
	})
	return added, err
}

// NoteSeen records one ticket ref's commit in Seen, leaving the others as they
// are: an own write between two fetches. A Seen that no fetch has written stays
// nil, so an inbox that only holds acks still reads as never fetched.
func NoteSeen(dir, id, sha string) error {
	return update(dir, func(st *State, _ time.Time) {
		if st.Seen != nil {
			st.Seen[id] = sha
		}
	})
}

// Exists says whether the inbox in dir has been written yet. Every worktree of a
// clone shares this file, so its absence means no fetch of the clone has
// finished.
func Exists(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, FileName))
	return err == nil
}

// Ack removes the entries with these keys and remembers the keys as acked.
func Ack(dir string, keys ...string) error {
	set := map[string]bool{}
	for _, k := range keys {
		set[k] = true
	}
	return update(dir, func(st *State, now time.Time) {
		for _, k := range keys {
			st.Acked[k] = now
		}
		ackWhere(st, now, func(e Entry) bool { return set[e.Key] })
	})
}

// MarkRead remembers that the reader has looked at these entries. They keep
// waiting until they are acked, and stay read for as long as they wait.
func MarkRead(dir string, entries ...Entry) error {
	return update(dir, func(st *State, now time.Time) {
		for _, e := range entries {
			st.Read[e.Key] = e.At
			if _, ok := st.Looked[e.Key]; !ok && !stays(e) {
				st.Looked[e.Key] = now
			}
		}
	})
}

// AckTicket acks every entry about one ticket.
func AckTicket(dir, id string) error {
	return update(dir, func(st *State, now time.Time) {
		ackWhere(st, now, func(e Entry) bool { return e.ID == id })
	})
}

// AckTicketAssignments acks the assignments and takeovers about one ticket. A
// message, a give-back or a pull-request comment about it stays until it is
// acked by its key.
func AckTicketAssignments(dir, id string) error {
	return update(dir, func(st *State, now time.Time) {
		ackWhere(st, now, func(e Entry) bool {
			return e.ID == id && (e.Kind == Assigned || e.Kind == Taken)
		})
	})
}

// drop takes every entry that matches out of the inbox without acknowledging it.
func drop(dir string, match func(Entry) bool) error {
	return update(dir, func(st *State, _ time.Time) { st.Entries = slices.DeleteFunc(st.Entries, match) })
}

func ackWhere(st *State, now time.Time, match func(Entry) bool) {
	kept := []Entry{}
	for _, e := range st.Entries {
		if match(e) {
			st.Acked[e.Key] = now
			continue
		}
		kept = append(kept, e)
	}
	st.Entries = kept
}

// pruneMarks forgets the marks and times nothing waits under any more. A derived
// entry is not in the file: its mark stays until it is acked, or Keep drops it.
func pruneMarks(st *State) {
	waiting := map[string]bool{}
	for _, e := range st.Entries {
		waiting[e.Key] = true
	}
	for _, of := range []map[string]time.Time{st.Read, st.Since, st.Looked} {
		for k := range of {
			_, acked := st.Acked[k]
			_, expired := st.Expired[k]
			if acked || expired || !waiting[k] && !isDerivedKey(k) {
				delete(of, k)
			}
		}
	}
}

// update takes the lock, applies fn to the stored state, prunes old keys and
// marks and writes the file back atomically.
func update(dir string, fn func(st *State, now time.Time)) error {
	// The entries carry the text of messages.
	if err := ticket.KeepOutOfGit(dir, 0o755); err != nil {
		return err
	}
	unlock, err := ticket.LockFile(filepath.Join(dir, "inbox.lock"))
	if err != nil {
		return err
	}
	defer unlock()
	st, err := loadLocked(dir)
	if err != nil {
		return err
	}
	for _, of := range []*map[string]time.Time{&st.Acked, &st.Read, &st.Since, &st.Looked, &st.Expired} {
		if *of == nil {
			*of = map[string]time.Time{}
		}
	}
	now := time.Now()
	fn(st, now)
	for _, of := range []map[string]time.Time{st.Acked, st.Expired} {
		for k, t := range of {
			// A ticket that comes back brings its old notes with it.
			if now.Sub(t) > pruneAfter && !isDerivedKey(k) && !strings.HasPrefix(k, mentionPrefix) {
				delete(of, k)
			}
		}
	}
	pruneMarks(st)
	if st.Entries == nil {
		st.Entries = []Entry{}
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	// It holds the text of messages.
	return ticket.WriteAtomicPrivate(filepath.Join(dir, FileName), append(raw, '\n'))
}

// ansi matches the escape sequences a terminal would act on: CSI, OSC and a
// bare ESC.
var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b`)

// Clean makes text safe to print on one line: escape sequences go, line breaks
// and tabs become spaces, and any other control or format character (a
// right-to-left override, a zero-width space) is dropped. The stored text is not
// changed; Clean is applied where it is shown.
func Clean(text string) string {
	text = ansi.ReplaceAllString(text, "")
	var b strings.Builder
	for _, r := range text {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			b.WriteRune(' ')
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
