// Package web is the review portal 'jaira web' serves: a page in the browser
// for a person who wants to see and sort the work without an agent and without
// the terminal board.
//
// There is no server in the deployment sense. The binary listens on loopback
// for as long as the command runs, and everything it shows comes from the same
// files and refs the CLI reads; sync stays git, a fetch in the background and a
// push after each change. That is also why this package holds no data of its
// own: a Source hands it the epics and the tickets, and the command that starts
// it decides where they come from.
//
// The page is a Svelte build under ui/dist, committed and embedded, so a
// 'go install' without Node still ships it. CI rebuilds it from ui/src and
// fails when the committed files differ.
package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
)

// Ticket is one card on the page.
type Ticket struct {
	ID     string `json:"id"`
	Handle string `json:"handle"`
	Title  string `json:"title"`
	Lane   string `json:"lane"`
	Done   bool   `json:"done"`
	// Direct is false for a ticket that belongs to an epic only because it
	// follows, or is a child of, one of its members.
	Direct bool `json:"direct"`
	// Via is, for a ticket that is not Direct, the id of the member it is
	// counted through: the line that would have to go to take it out.
	Via string `json:"via,omitzero"`
	// Place is where the ticket lies: board, ref, logbook or archive. A
	// filed ticket is shown, never dragged.
	Place string `json:"place"`
	// The fields the page filters by.
	Goal      string    `json:"goal,omitzero"`
	Tags      []string  `json:"tags,omitempty"`
	Creator   string    `json:"creator,omitzero"`
	Assignee  string    `json:"assignee,omitzero"`
	UpdatedBy string    `json:"updated_by,omitzero"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
	// FiledAt is the day it left the board: the logbook folder's date, or
	// for the archive the day it was rejected. Zero when nobody knows.
	FiledAt time.Time `json:"filed_at,omitzero"`
	// Rejected is the kind of no, for a ticket 'jaira reject' archived.
	Rejected string `json:"rejected,omitzero"`
	// RejectedWhy is the reason 'jaira reject' gave, shown on the card.
	RejectedWhy string `json:"rejected_why,omitzero"`
	// Board is the board it runs on, empty for today's.
	Board string `json:"board,omitzero"`
	// Question says the ticket waits for an answer.
	Question bool `json:"question,omitzero"`
	// ShortPath is the short path it is on, "bugfix", and NotChecked what
	// nobody checks on it; both empty on the full path.
	ShortPath  string   `json:"short_path,omitzero"`
	NotChecked []string `json:"not_checked,omitempty"`
	// AcceptedAway is when the teamlead accepted it for a person who was away.
	AcceptedAway time.Time `json:"accepted_while_away,omitzero"`
	// Shipment is the shipment it goes out with, nil for none.
	Shipment *Shipment `json:"shipment,omitempty"`
}

// Shipment is a shipment and how many of its tickets are done.
type Shipment struct {
	Name  string `json:"name"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

// OpenTickets is every open ticket. Problems names the files that could not be
// read: the list is short of them.
type OpenTickets struct {
	Tickets  []Ticket `json:"tickets"`
	Problems []string `json:"problems"`
}

// Rejection is why nobody will do a ticket, as 'jaira reject' wrote it.
type Rejection struct {
	Kind string    `json:"kind"`
	Why  string    `json:"why"`
	By   string    `json:"by,omitzero"`
	At   time.Time `json:"at,omitzero"`
}

// Epic is one function of the product with its progress. Body is its
// markdown text as the file has it, for the editor; Text is the same as a
// person reads it, without the heading that repeats the title and without
// comments, for the page.
type Epic struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Body        string `json:"body"`
	Text        string `json:"text"`
	Done        int    `json:"done"`
	// Signoff counts the tickets waiting in the signoff lane for a person to
	// accept them; they are not in Done.
	Signoff int      `json:"signoff"`
	Total   int      `json:"total"`
	Tickets []Ticket `json:"tickets"`
	// Closed is an epic 'jaira epic close' closed: it takes a ticket only
	// with force, and the page hides it unless asked to show it.
	Closed bool `json:"closed"`
	// External are the keys of the tasks in another system the epic stands
	// for. Link is the URL when it is one the page may open, empty when the
	// file carries none or something else.
	External []External `json:"external"`
}

// External is one key of a task in another system, as the epic carries it.
type External struct {
	Key  string `json:"key"`
	URL  string `json:"url"`
	Link string `json:"link,omitzero"`
}

// EpicFields are what a person writes about an epic.
type EpicFields struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Body        string `json:"body"`
}

// EpicEdit rewrites an epic: a nil field stays as it is. Base is what the
// editor read; a field it changes that somebody else changed since is
// refused with ErrConflict, and nothing is written.
type EpicEdit struct {
	Title       *string     `json:"title"`
	Description *string     `json:"description"`
	Body        *string     `json:"body"`
	Base        *EpicFields `json:"base"`
	// AddExternal puts keys on the epic or relinks one it carries, each
	// "<KEY> [<URL>]"; DropExternal takes keys off. The editor sends what
	// changed against what it read, so two editors adding a key each both
	// keep theirs.
	AddExternal  []string `json:"add_external"`
	DropExternal []string `json:"drop_external"`
}

// Lane is one lane of the board, in the board's order. Kind is what the
// page colours by beside the position: work, human (a person moves it on),
// terminal or parking.
type Lane struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// Board is one board of the project with its lanes, in its order. Name is what
// 'jaira boards' calls it, "default" for today's.
type Board struct {
	Name  string `json:"name"`
	Lanes []Lane `json:"lanes"`
}

// The kinds a Lane has.
const (
	LaneWork     = "work"
	LaneHuman    = "human"
	LaneTerminal = "terminal"
	LaneParking  = "parking"
)

// Check is one item of a ticket's definition of done.
type Check struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// Note is one progress note; Text is markdown as its author wrote it.
type Note struct {
	At     time.Time `json:"at"`
	Author string    `json:"author"`
	Text   string    `json:"text"`
}

// TicketDetail is what the page shows of one ticket when it is opened.
type TicketDetail struct {
	ID      string `json:"id"`
	Handle  string `json:"handle"`
	Title   string `json:"title"`
	Lane    string `json:"lane"`
	Place   string `json:"place"`
	Goal    string `json:"goal"`
	Context string `json:"context"`
	// Assignee is under the name the people list gives, empty for nobody.
	Assignee string `json:"assignee"`
	// ShortPath, ShortPathWhy and NotChecked: see Ticket.
	ShortPath    string   `json:"short_path,omitzero"`
	ShortPathWhy string   `json:"short_path_why,omitzero"`
	NotChecked   []string `json:"not_checked,omitempty"`
	// AcceptedAway: see Ticket.
	AcceptedAway time.Time `json:"accepted_while_away,omitzero"`

	DoD   []Check `json:"dod"`
	Notes []Note  `json:"notes"`
	// Rejected is nil for a ticket that was never rejected.
	Rejected *Rejection `json:"rejected,omitempty"`
	Shipment *Shipment  `json:"shipment,omitempty"`
}

// Source is where the page's data comes from and where a change goes.
//
// The writes only record the change locally (and queue its ref); sending it
// is Push's job, so a remote that is down never makes the change itself fail.
type Source interface {
	Epics() ([]Epic, error)
	// Unassigned is the open tickets in no epic; with all set, every ticket
	// in no epic that ever was — finished, logged and archived ones too.
	Unassigned(all bool) ([]Ticket, error)
	// Open is every open ticket of every board, in an epic or not, each once.
	Open() (OpenTickets, error)
	Ticket(id string) (TicketDetail, error)
	// Boards is every board of the project, today's first.
	Boards() ([]Board, error)
	// Waiting is what waits for the person this command runs as.
	Waiting() (Waiting, error)
	// Summary is where the project stands for somebody who was away.
	Summary() (Summary, error)
	// Messages is the notifications and the chat, with the conversation with one
	// ChatPerson where with names them.
	Messages(with string) (Messages, error)
	// Unread is how many notices are not read.
	Unread() (int, error)
	// SendMessage is 'jaira msg': an error means nothing was sent.
	SendMessage(Outgoing) (SentMessage, error)
	// MarkNotices marks the notices with these keys read, or done, which takes
	// them off the list. A key nothing waits under is passed over.
	MarkNotices(keys []string, done bool) error
	// Questions are the open questions of the chats, the one asked last first; those
	// that could be read come with an error too.
	Questions() ([]SummaryQuestion, error)
	// CloseQuestions settles questions without an answer. One that is not open any
	// more counts as closed.
	CloseQuestions([]SeenQuestion) ClosedQuestions
	Milestone(id string) (Milestone, error)
	// Form is what a ticket written for board needs; "" as in NewTicket.
	Form(board string) (Form, error)
	// CreateTicket is 'jaira create'. It and SetAssignee send by themselves,
	// because the person is told what became of this very write. An error means
	// there is no ticket.
	CreateTicket(NewTicket) (Created, error)
	// SetAssignee gives a ticket to somebody, or to nobody. was is who the
	// page showed; somebody else by now is refused with ErrConflict. isByPerson: an
	// unlocked device signed it; anything else may be an agent's.
	SetAssignee(ticketID, assignee, was string, isByPerson bool) (Sending, error)
	CreateEpic(name, title, description string) error
	SetEpic(name string, edit EpicEdit) error
	// Assign puts a ticket into epic; with from set it takes it out of that
	// epic as well, which is a move. A closed epic refuses it with
	// ErrConflict unless force is set, and stays closed when it is.
	Assign(epic, from, ticketID string, force bool) error
	Unassign(epic, ticketID string) error
	// SetClosed closes an epic or opens it again. Closing one that still
	// counts an unfinished ticket is refused with ErrConflict unless force
	// is set.
	SetClosed(epic string, closed, force bool) error
}

// Sync is what the page says about the last round trip to the remote.
type Sync struct {
	LastFetch  time.Time `json:"last_fetch,omitzero"`
	FetchError string    `json:"fetch_error,omitzero"`
	LastPush   time.Time `json:"last_push,omitzero"`
	PushError  string    `json:"push_error,omitzero"`
	// Refused are the writes somebody else beat, a line each with what to do.
	Refused []string `json:"refused,omitempty"`
}

// Server serves the API of one project; a Hub puts the page in front of it.
type Server struct {
	Source Source
	// Fetch brings the remote's refs into this clone; Push sends what Assign
	// queued. Either may be nil on a board with no remote.
	Fetch func() error
	Push  func() error
	// Watch calls changed each time the board changed, until stop. nil: an open
	// page learns of it with its next reread.
	Watch func(changed func()) (stop func(), err error)
	// Refused lists the writes the remote refused that nobody has dealt with;
	// nil on a board with no remote. Asked for with every sync record.
	Refused func() []string
	// AllowHost is one more host name GET requests may name, for a private
	// proxy on this machine that passes the page on. It writes only what a
	// phone signed. Empty: loopback only.
	AllowHost string
	// Phones are the phones that may decide under AllowHost; nil for none.
	Phones *phone.Store
	// Name is what to ask the person this command runs as about their name, as
	// JSON with an "ask" that is "" for nothing; AnswerName takes the answer.
	// A name of somebody else is ErrConflict. nil: nobody is asked.
	Name       func() any
	AnswerName func(NameAnswer) error
	// Workers looks at every worker of the person, whatever the project.
	Workers func(context.Context) Workers
	// Away is where the person is for every project, and SetAway changes it. nil:
	// not known here.
	Away    func() (AwayProjects, error)
	SetAway func(c AwayChange, isByPerson bool) error
	// Log records every error answer, failed fetch or push, and panic, with
	// its time and cause. nil records nothing.
	Log *log.Logger

	mu   sync.Mutex
	sync Sync
	// tried is when the last fetch ran, whether it got there or not.
	tried time.Time
	// pushing keeps two drops in quick succession from flushing one outbox
	// at the same time: the outbox has no lock of its own.
	pushing sync.Mutex
	feed    feed
	// ended is closed once the hub serves this project by another Server, or not
	// at all: an open page then has to connect again. nil: never.
	ended <-chan struct{}
}

// SyncState returns a copy of the sync record.
func (s *Server) SyncState() Sync {
	s.mu.Lock()
	st := s.sync
	s.mu.Unlock()
	if s.Refused != nil {
		st.Refused = s.Refused()
	}
	return st
}

// FetchNow runs one fetch and records its outcome. It is what the background
// loop calls every interval.
func (s *Server) FetchNow() {
	if s.Fetch == nil {
		return
	}
	err := recovered(s.Fetch)
	if err != nil {
		s.logf("fetch failed: %v", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tried = time.Now()
	if err == nil {
		s.sync.LastFetch = s.tried
	}
	s.sync.FetchError = errText(err)
}

func (s *Server) pushNow() error {
	if s.Push == nil {
		return nil
	}
	s.pushing.Lock()
	defer s.pushing.Unlock()
	err := recovered(s.Push)
	s.pushed(err)
	return err
}

// pushed puts what a push came to into the log and on the sync record.
func (s *Server) pushed(err error) {
	if err != nil {
		s.logf("push failed: %v", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sync.LastPush = time.Now()
	s.sync.PushError = errText(err)
}

// Loop fetches every interval until stop is closed, but skips one that due says
// is not needed yet, by when the last fetch was. The first fetch runs at once,
// so the page opened right after the command shows today's state.
func (s *Server) Loop(every time.Duration, due func(last time.Time) bool, stop <-chan struct{}) {
	s.FetchNow()
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			s.mu.Lock()
			last := s.tried // not the last that worked: a remote that is gone is not asked every tick
			s.mu.Unlock()
			if due(last) {
				s.FetchNow()
			}
		}
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// Handler returns the routes of the JSON API under /api/.
//
// Every request must name a loopback host. Binding to 127.0.0.1 keeps other
// machines out, but not a web page in the same browser: through DNS
// rebinding a foreign site can reach a port on loopback under its own host
// name. Checking Host refuses that, and checking Origin on writes refuses a
// cross-site form post. AllowHost widens the first check by exactly one name,
// and for reading only: whoever reaches the proxy in front of it is not known
// here, so nothing that comes through it may write — but for what a phone
// proves by a signature or a one-time code (signedPaths).
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/epics", s.handleEpics)
	mux.HandleFunc("GET /api/unassigned", s.handleUnassigned)
	mux.HandleFunc("GET /api/tickets", s.handleOpen)
	mux.HandleFunc("GET /api/tickets/{id}", s.handleTicket)
	mux.HandleFunc("GET /api/form", s.handleForm)
	mux.HandleFunc("POST /api/tickets", s.handleCreateTicket)
	mux.HandleFunc("PATCH /api/tickets/{id}", s.handleSetAssignee)
	mux.HandleFunc("GET /api/boards", s.handleBoards)
	mux.HandleFunc("POST /api/epics", s.handleCreateEpic)
	mux.HandleFunc("PATCH /api/epics/{name}", s.handleSetEpic)
	mux.HandleFunc("POST /api/epics/{name}/tickets", s.handleAssign)
	mux.HandleFunc("DELETE /api/epics/{name}/tickets/{id}", s.handleUnassign)
	mux.HandleFunc("POST /api/epics/{name}/close", s.handleClose)
	mux.HandleFunc("POST /api/epics/{name}/reopen", s.handleReopen)
	mux.HandleFunc("GET /api/name", s.handleName)
	mux.HandleFunc("POST /api/name", s.handleAnswerName)
	mux.HandleFunc("GET /api/sync", s.handleSync)
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("GET /api/waiting", s.handleWaiting)
	mux.HandleFunc("GET /api/phone", s.handlePhone)
	mux.HandleFunc("POST /api/phone/code", s.handlePhoneCode)
	mux.HandleFunc("POST /api/phone", s.handleRegisterPhone)
	mux.HandleFunc("POST /api/decisions", s.handleDecide)
	mux.HandleFunc("POST /api/asks", s.handleAsk)
	mux.HandleFunc("POST /api/asks/answers", s.handleAnswers)
	mux.HandleFunc("POST /api/changes", s.handleChange)
	mux.HandleFunc("POST /api/summary", s.handleSummary)
	mux.HandleFunc("POST /api/workers", s.handleWorkers)
	mux.HandleFunc("GET /api/messages", s.handleMessages)
	mux.HandleFunc("POST /api/messages", s.handleMessages)
	mux.HandleFunc("GET /api/messages/unread", s.handleUnread)
	mux.HandleFunc("POST /api/messages/send", messageWrite(s.sendMessage))
	mux.HandleFunc("POST /api/messages/read", messageWrite(s.markRead))
	mux.HandleFunc("POST /api/messages/done", messageWrite(s.markDone))
	mux.HandleFunc("POST /api/questions", s.handleQuestions)
	mux.HandleFunc("POST /api/questions/close", messageWrite(s.closeQuestions))
	mux.HandleFunc("GET /api/away", s.handleAway)
	mux.HandleFunc("POST /api/away", s.handleAway)
	mux.HandleFunc("POST /api/away/set", messageWrite(s.setAway))
	mux.HandleFunc("GET /api/milestones/{id}", s.handleMilestone)
	return s.logged(s.guard(mux))
}

func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reads := r.Method == http.MethodGet || r.Method == http.MethodHead
		if !loopbackHost(r.Host) {
			if !s.allowedHost(r.Host) {
				http.Error(w, "jaira web answers only on 127.0.0.1", http.StatusForbidden)
				return
			}
			if !reads && !signedPaths[r.URL.Path] {
				writeError(w, http.StatusForbidden, errReadOnlyHost)
				return
			}
		}
		if !reads && signedPaths[r.URL.Path] {
			if s.Phones == nil || !phone.OriginOf(r.Header.Get("Origin"), s.AllowHost) {
				writeError(w, http.StatusForbidden, errPhoneOnly)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		} else if !reads {
			if o := r.Header.Get("Origin"); o != "" && !loopbackHost(strings.TrimPrefix(strings.TrimPrefix(o, "http://"), "https://")) {
				http.Error(w, "cross-origin write refused", http.StatusForbidden)
				return
			}
			// A proxy may put its upstream's name, 127.0.0.1, into Host. What
			// it adds beside it still says the request came through one.
			if s.readOnly(r) {
				writeError(w, http.StatusForbidden, errReadOnlyHost)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

var errReadOnlyHost = errors.New("this address only reads; change the board where 'jaira web' runs")

// readOnly reports whether r came in through the proxy AllowHost is for.
func (s *Server) readOnly(r *http.Request) bool {
	return !loopbackHost(r.Host) || s.AllowHost != "" && proxied(r)
}

func proxied(r *http.Request) bool {
	for _, h := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Real-Ip"} {
		if r.Header.Get(h) != "" {
			return true
		}
	}
	return false
}

func (s *Server) allowedHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	return s.AllowHost != "" && strings.EqualFold(strings.TrimSuffix(host, "."), s.AllowHost)
}

// ParseAllowHost checks the name for Server.AllowHost: a bare host name or IP
// address, without scheme, port, path or wildcard.
func ParseAllowHost(raw string) (string, error) {
	name := strings.TrimSuffix(raw, ".")
	if ip := net.ParseIP(name); ip != nil && ip.To4() != nil {
		return name, nil
	}
	if !hostNameRe.MatchString(name) {
		return "", fmt.Errorf("%q is no host name: want one name like board.example.ts.net, without http://, port, path or *", raw)
	}
	return name, nil
}

var hostNameRe = regexp.MustCompile(`^(?i)[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

func loopbackHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func (s *Server) handleEpics(w http.ResponseWriter, _ *http.Request) {
	epics, err := s.Source.Epics()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if epics == nil {
		epics = []Epic{}
	}
	for i := range epics {
		if epics[i].Tickets == nil {
			epics[i].Tickets = []Ticket{}
		}
	}
	writeJSON(w, http.StatusOK, epics)
}

func (s *Server) handleUnassigned(w http.ResponseWriter, r *http.Request) {
	tickets, err := s.Source.Unassigned(r.URL.Query().Get("all") == "1")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if tickets == nil {
		tickets = []Ticket{}
	}
	writeJSON(w, http.StatusOK, tickets)
}

func (s *Server) handleOpen(w http.ResponseWriter, _ *http.Request) {
	open, err := s.Source.Open()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if open.Tickets == nil {
		open.Tickets = []Ticket{}
	}
	if open.Problems == nil {
		open.Problems = []string{}
	}
	writeJSON(w, http.StatusOK, open)
}

// The errors a Source wraps so the handler answers with what went wrong
// rather than 500: no such epic or ticket, a name already taken or not
// usable, and a change that does not apply (a follow-up has no member line
// to take out).
var (
	ErrNotFound = errors.New("not found")
	ErrExists   = errors.New("exists already")
	ErrInvalid  = errors.New("invalid")
	ErrConflict = errors.New("does not apply")
)

func statusOf(err error) int {
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrExists), errors.Is(err, ErrConflict):
		return http.StatusConflict
	case errors.Is(err, ErrInvalid):
		return http.StatusBadRequest
	case errors.Is(err, ErrRemote):
		return http.StatusBadGateway
	}
	return http.StatusInternalServerError
}

func (s *Server) handleTicket(w http.ResponseWriter, r *http.Request) {
	t, err := s.Source.Ticket(r.PathValue("id"))
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	if t.DoD == nil {
		t.DoD = []Check{}
	}
	if t.Notes == nil {
		t.Notes = []Note{}
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleBoards(w http.ResponseWriter, _ *http.Request) {
	boards, err := s.Source.Boards()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if boards == nil {
		boards = []Board{}
	}
	for i := range boards {
		if boards[i].Lanes == nil {
			boards[i].Lanes = []Lane{}
		}
	}
	writeJSON(w, http.StatusOK, boards)
}

func (s *Server) handleCreateEpic(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string `json:"name"`
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Name) == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf(`want {"name": "<epic name>", "title": ..., "description": ...}`))
		return
	}
	s.write(w, s.Source.CreateEpic(body.Name, body.Title, body.Description))
}

func (s *Server) handleSetEpic(w http.ResponseWriter, r *http.Request) {
	var edit EpicEdit
	if err := json.NewDecoder(r.Body).Decode(&edit); err != nil ||
		edit.Title == nil && edit.Description == nil && edit.Body == nil && len(edit.AddExternal) == 0 && len(edit.DropExternal) == 0 {
		writeError(w, http.StatusBadRequest, fmt.Errorf(`want {"title": ..., "description": ..., "body": ..., "add_external": [...], "drop_external": [...], "base": <what the editor read>}`))
		return
	}
	s.write(w, s.Source.SetEpic(r.PathValue("name"), edit))
}

func (s *Server) handleAssign(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID    string `json:"id"`
		From  string `json:"from"`
		Force bool   `json:"force"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf(`want {"id": "<ticket id>", "from": "<epic it leaves, if any>", "force": <true into a closed epic>}`))
		return
	}
	s.write(w, s.Source.Assign(r.PathValue("name"), body.From, body.ID, body.Force))
}

// handleClose closes an epic. The body is optional: {"force": true} closes
// one that still counts unfinished tickets.
func (s *Server) handleClose(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Force bool `json:"force"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf(`want {"force": <true to close with unfinished tickets>} or no body`))
			return
		}
	}
	s.write(w, s.Source.SetClosed(r.PathValue("name"), true, body.Force))
}

func (s *Server) handleReopen(w http.ResponseWriter, r *http.Request) {
	s.write(w, s.Source.SetClosed(r.PathValue("name"), false, false))
}

func (s *Server) handleUnassign(w http.ResponseWriter, r *http.Request) {
	s.write(w, s.Source.Unassign(r.PathValue("name"), r.PathValue("id")))
}

// write answers a change. Whatever part of it was recorded is pushed even
// when another part failed — a move whose second half failed has still
// written its first — and a failed push is reported in the sync record and
// retried by the next one.
func (s *Server) write(w http.ResponseWriter, err error) {
	s.pushNow()
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, s.SyncState())
}

// NameAnswer is what a person answered about their name: "set" it for this
// computer, "join" the person who has it here, be called Name only "here",
// "rename" the name they have here, or "keep" that one.
type NameAnswer struct {
	Do   string `json:"do"`
	Name string `json:"name"`
}

// handleName asks only on this computer: whoever reads through the proxy may
// be somebody else, and could not answer.
func (s *Server) handleName(w http.ResponseWriter, r *http.Request) {
	if s.Name == nil || !loopbackHost(r.Host) || proxied(r) {
		writeJSON(w, http.StatusOK, map[string]string{"ask": ""})
		return
	}
	writeJSON(w, http.StatusOK, s.Name())
}

func (s *Server) handleAnswerName(w http.ResponseWriter, r *http.Request) {
	var a NameAnswer
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil || a.Do == "" || s.AnswerName == nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf(`want {"do": "set"|"join"|"here"|"rename"|"keep", "name": "<for set and here>"}`))
		return
	}
	if err := s.AnswerName(a); err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	s.handleName(w, r)
}

func (s *Server) handleSync(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.SyncState())
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

// Listen opens a listener on loopback. port 0 picks a free one.
func Listen(port int) (net.Listener, error) {
	return net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
}
