package web

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/phone"
)

// Messages is what the page Messages shows: the notifications and the people the
// person can chat with, as Comms has them, and the open questions of the chats.
type Messages struct {
	Notices []Notice     `json:"notices"`
	People  []ChatPerson `json:"people"`
	// Talk is the conversation asked for, nil where none was.
	Talk *Talk `json:"talk"`
	// Problems are what could not be read, a line each.
	Problems []string `json:"problems"`
	// Said is what jaira did unasked, "" for nothing.
	Said string `json:"said,omitzero"`
	// Mailbox says how the person's mailbox stands, "" while it is on.
	Mailbox string `json:"mailbox,omitzero"`
}

// Notice is one notification, or a question a chat put to the person. Every text
// in it is somebody else's.
type Notice struct {
	Key     string `json:"key"`
	Kind    string `json:"kind"`
	Label   string `json:"label"`
	Section string `json:"section"`
	// YourMove says that it asks something of the person.
	YourMove bool      `json:"your_move"`
	Read     bool      `json:"read"`
	At       time.Time `json:"at,omitzero"`
	From     string    `json:"from,omitzero"`
	// Ticket is the whole id of the ticket it is about; About is that of a
	// message, or the branch.
	Ticket string `json:"ticket,omitzero"`
	Handle string `json:"handle,omitzero"`
	Title  string `json:"title,omitzero"`
	About  string `json:"about,omitzero"`
	Branch string `json:"branch,omitzero"`
	Commit string `json:"commit,omitzero"`
	Text   string `json:"text,omitzero"`
	// Options are what a question of a chat offers to answer.
	Options []string `json:"options,omitempty"`
	// Chat is, for a question of a chat, what closing it takes.
	Chat *ChatQuestion `json:"chat,omitempty"`
	// Person is, for a message, the ChatPerson who wrote it.
	Person string `json:"person,omitzero"`
}

// ChatPerson is somebody the person can chat with. ID stays while they are not
// renamed; Was are the ids their other names have.
type ChatPerson struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Was    []string `json:"was,omitempty"`
	Unread int      `json:"unread"`
	Talked bool     `json:"talked"`
}

// Talk is the conversation with one person, oldest line first.
type Talk struct {
	With  string     `json:"with"`
	Lines []TalkLine `json:"lines"`
	// Unread are the keys of the messages in Lines not read yet.
	Unread []string `json:"unread"`
	// Blocked is why nothing can be sent to them now and what they have to do
	// about it, "" when it can.
	Blocked string `json:"blocked,omitzero"`
}

// TalkLine is one message. Refs are the tickets, milestones and people it names with @.
type TalkLine struct {
	Out   bool        `json:"out"`
	From  string      `json:"from"`
	At    time.Time   `json:"at,omitzero"`
	About string      `json:"about,omitzero"`
	Text  string      `json:"text"`
	Refs  []inbox.Ref `json:"refs,omitempty"`
}

// Unread is the number beside Messages in the bar. It is no text, so everybody
// who may see the board gets it.
type Unread struct {
	Unread int `json:"unread"`
	// ReadOnly as in Form: what is in the messages wants an unlocked device.
	ReadOnly bool `json:"read_only,omitzero"`
}

// Outgoing is a message as the page sends it; To is a ChatPerson's ID.
type Outgoing struct {
	To   string `json:"to"`
	Text string `json:"text"`
}

// SentMessage is a message that arrived on the remote. Warning is something the
// person should know about it all the same.
type SentMessage struct {
	Sent    bool   `json:"sent"`
	Warning string `json:"warning,omitzero"`
}

// Marked are the keys of notices to mark as read or as done.
type Marked struct {
	Keys []string `json:"keys"`
}

// Milestone is a milestone with its tickets where they are now.
type Milestone struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Goal    string            `json:"goal"`
	Tickets []MilestoneTicket `json:"tickets"`
}

// MilestoneTicket is one ticket of a milestone. Lane is "" where jaira does not
// know the ticket.
type MilestoneTicket struct {
	ID     string `json:"id"`
	Handle string `json:"handle"`
	Title  string `json:"title"`
	Lane   string `json:"lane"`
	Done   bool   `json:"done"`
}

// NotSent is a message that was not sent, with the reason for the person.
type NotSent string

func (n NotSent) Error() string { return string(n) }
func (n NotSent) Unwrap() error { return ErrConflict }

var (
	errMessagesLocked  = errors.New("messages are shown only on an unlocked device here")
	errMessagesForeign = errors.New("messages are shown only to the user 'jaira web' runs as, and this browser belongs to another user of this computer")
)

// ownMessages says why r may not read or write the person's messages without a
// signature: it came from another computer, or from another user of this one. The
// port is open to every account here, and the messages are the person's alone.
func ownMessages(r *http.Request) error {
	if !loopbackHost(r.Host) || proxied(r) {
		return errMessagesLocked
	}
	if !samePerson(r) {
		return errMessagesForeign
	}
	return nil
}

func (s *Server) handleUnread(w http.ResponseWriter, r *http.Request) {
	n, err := s.Source.Unread()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, Unread{Unread: n, ReadOnly: errors.Is(ownMessages(r), errMessagesLocked)})
}

// handleMessages answers a GET on this computer and, from anywhere else, a POST
// with a signed look, as handleSummary does.
func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var body phone.Signed
		if !readBody(w, r, &body) {
			return
		}
		if _, err := s.Phones.Answers(body); err != nil {
			answerPhone(w, err)
			return
		}
	} else if err := ownMessages(r); err != nil {
		writeError(w, http.StatusForbidden, err)
		return
	}
	m, err := s.Source.Messages(r.URL.Query().Get("with"))
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	if m.Notices == nil {
		m.Notices = []Notice{}
	}
	if m.People == nil {
		m.People = []ChatPerson{}
	}
	if m.Problems == nil {
		m.Problems = []string{}
	}
	if m.Talk != nil && m.Talk.Lines == nil {
		m.Talk.Lines = []TalkLine{}
	}
	if m.Talk != nil && m.Talk.Unread == nil {
		m.Talk.Unread = []string{}
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) handleMilestone(w http.ResponseWriter, r *http.Request) {
	m, err := s.Source.Milestone(r.PathValue("id"))
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	if m.Tickets == nil {
		m.Tickets = []MilestoneTicket{}
	}
	writeJSON(w, http.StatusOK, m)
}

func (o Outgoing) check() error {
	if o.To == "" || strings.TrimSpace(o.Text) == "" {
		return badForm{text: "a message needs somebody it goes to and a text"}
	}
	return nil
}

func (m Marked) check() error {
	if len(m.Keys) == 0 {
		return badForm{text: `want {"keys": ["<key of a notice>", ...]}`}
	}
	return nil
}

// messageWrite answers a write to the messages made on this computer itself; one
// from elsewhere is signed and goes through handleChange.
func messageWrite[T interface{ check() error }](do func(T) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := ownMessages(r); err != nil {
			writeError(w, http.StatusForbidden, err)
			return
		}
		var in T
		if !readBody(w, r, &in) {
			return
		}
		err := in.check()
		var out any
		if err == nil {
			out, err = do(in)
		}
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func (s *Server) sendMessage(o Outgoing) (any, error) { return s.Source.SendMessage(o) }
func (s *Server) markRead(m Marked) (any, error) {
	return map[string]bool{"ok": true}, s.Source.MarkNotices(m.Keys, false)
}
func (s *Server) markDone(m Marked) (any, error) {
	return map[string]bool{"ok": true}, s.Source.MarkNotices(m.Keys, true)
}
