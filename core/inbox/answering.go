package inbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Answering hands the questions and answers that reach a person to their teamlead's
// session and sends its replies, in a project the person turned it on for. What may
// be handed on, and why, is docs/adr/0083.
type Answering struct {
	Box *Box
	// Project is the root of the project's main checkout.
	Project string
	// Running says whether the agent session with this id still runs, as
	// session.Agents does. isKnown false counts as running.
	Running func(session string) (isRunning, isKnown bool)
	// Private are texts a reply must not carry beside those answering finds itself:
	// the paths of the person's other projects.
	Private []string
}

const (
	answeringFile = PrivateDir + "/answering.json"
	// lookGap is the shortest time between two looks at the remote, for all
	// sessions of a project together. The cockpits ask every 20 seconds.
	lookGap = 15 * time.Second
	// MaxUnseen is how many messages of one person are handed over that the user has
	// not looked at, maxUnseenAll how many of all. It is what ends a conversation
	// between two teamleads: only a person can go on with it.
	MaxUnseen    = 10
	maxUnseenAll = 30
	// takenFor is how long a message handed over is remembered. It outlives
	// unreadFor, past which none is handed over.
	takenFor = 2 * unreadFor
)

var (
	// ErrOff means the user has not turned answering on for this project.
	ErrOff = errors.New("answering is off for this project on this computer")
	// ErrNotHanded means no session was given a message with that key.
	ErrNotHanded = errors.New("no session was given a message with this key")
	// ErrNoReply means the message is none that gets a reply.
	ErrNoReply = errors.New("only a question gets a reply")
	// ErrReplied means the question has its reply, from here or from another
	// computer of the user.
	ErrReplied = errors.New("this question has been answered already")
	// ErrPrivate means the reply holds something that is not from the repository.
	ErrPrivate = errors.New("the reply holds something private")
	// ErrNotEnglish means the reply is in another language than teamleads share.
	ErrNotEnglish = errors.New("a reply is in English")
)

// taken is a message that was given to a session.
type taken struct {
	At      time.Time `json:"at"`
	Session string    `json:"session,omitempty"`
	From    string    `json:"from,omitempty"`
	IsRead  bool      `json:"read,omitempty"`
	// Steer is the project it was given to be carried out in, see steer.go; "" for a
	// message that is only answered. The release of that project alone decides about it.
	Steer string `json:"steer,omitempty"`
}

// answeringState is the file, of all projects on this computer.
type answeringState struct {
	On     map[string]time.Time `json:"on,omitempty"`     // by project
	Looked map[string]looked    `json:"looked,omitempty"` // by project
	Taken  map[string]taken     `json:"taken,omitempty"`  // by message key
	// Aside are the messages that were in the inbox when answering was turned on, by project.
	Aside map[string][]string `json:"aside,omitempty"`
	// Release is whose messages are carried out, by project, see steer.go.
	Release map[string]release `json:"release,omitempty"`
}

type looked struct {
	At   time.Time `json:"at"`
	Tips string    `json:"tips"`
}

func (a *Answering) read() (answeringState, error) {
	st := answeringState{}
	path := filepath.Join(a.Box.Home, answeringFile)
	raw, err := ticket.ReadAtomic(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return st, err
	}
	if err == nil {
		if err := json.Unmarshal(raw, &st); err != nil {
			return answeringState{}, fmt.Errorf("%s cannot be read; delete it, which turns answering off everywhere: %w", path, err)
		}
	}
	if st.On == nil {
		st.On = map[string]time.Time{}
	}
	if st.Looked == nil {
		st.Looked = map[string]looked{}
	}
	if st.Taken == nil {
		st.Taken = map[string]taken{}
	}
	if st.Aside == nil {
		st.Aside = map[string][]string{}
	}
	if st.Release == nil {
		st.Release = map[string]release{}
	}
	return st, nil
}

// change is read, do and write under the file's lock; an error of do writes nothing.
func (a *Answering) change(do func(st *answeringState) error) error {
	if err := makePrivate(a.Box.Home); err != nil {
		return err
	}
	path := filepath.Join(a.Box.Home, answeringFile)
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	st, err := a.read()
	if err != nil {
		return err
	}
	if err := do(&st); err != nil {
		return err
	}
	maps.DeleteFunc(st.Taken, func(_ string, t taken) bool { return a.Box.now().Sub(t.At) > takenFor })
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return ticket.WriteAtomicPrivate(path, append(raw, '\n'))
}

// IsOn says whether the user turned answering on for this project.
func (a *Answering) IsOn() (bool, error) {
	st, err := a.read()
	_, on := st.On[a.Project]
	return on, err
}

// Turn turns answering on or off for this project. The messages that are in the inbox
// when it is turned on stay the user's to answer.
func (a *Answering) Turn(on bool) error {
	return a.change(func(st *answeringState) error {
		if !on {
			delete(st.On, a.Project)
			delete(st.Aside, a.Project)
			return nil
		}
		if _, was := st.On[a.Project]; was {
			return nil
		}
		box, err := Load(a.Box.Dir)
		if err != nil {
			return err
		}
		for _, e := range box.Entries {
			if e.Kind == Message {
				st.Aside[a.Project] = append(st.Aside[a.Project], e.Key)
			}
		}
		st.On[a.Project] = a.Box.now().UTC()
		return nil
	})
}

// isListening says whether any message is given to a session here.
func (a *Answering) isListening(st answeringState) bool {
	_, on := st.On[a.Project]
	_, steers := st.Release[a.Project]
	return on || steers
}

// Look brings in what was written to this user since the last look. It asks the
// remote with one ls-remote, at most every lookGap however many sessions call it, and
// fetches only when an inbox of theirs has moved.
func (a *Answering) Look() error {
	if st, err := a.read(); err != nil || !a.isListening(st) {
		return err
	}
	now, last, isDue := a.Box.now(), looked{}, false
	err := a.change(func(st *answeringState) error {
		if !a.isListening(*st) {
			return nil
		}
		last = st.Looked[a.Project]
		// A clock that was set back must not stop the looks until it has caught up.
		if since := now.Sub(last.At); since >= lookGap || since < 0 {
			isDue = true
			st.Looked[a.Project] = looked{At: now, Tips: last.Tips}
		}
		return nil
	})
	if err != nil || !isDue {
		return err
	}
	l, err := people.Load(a.Box.Repo)
	if err != nil {
		return err
	}
	tips, err := a.Box.Repo.InboxTips(slices.Sorted(maps.Keys(a.Box.slugs(l)))...)
	if err != nil || tips == last.Tips {
		return err
	}
	if err := a.receive(); err != nil {
		return err
	}
	return a.change(func(st *answeringState) error {
		st.Looked[a.Project] = looked{At: st.Looked[a.Project].At, Tips: tips}
		return nil
	})
}

// receive fetches and puts what came into the inbox.
func (a *Answering) receive() error {
	if err := a.Box.Repo.Fetch(); err != nil {
		return err
	}
	got, err := a.Box.Receive()
	if err != nil {
		return err
	}
	_, err = Record(a.Box.Dir, got.Entries...)
	return err
}

// Take gives session every message that waits for a teamlead, and no other session
// gets them: questions and answers a person signed, not older than a message stays on
// its ref. Requests and news stay the user's. isFresh says that the session may not
// have heard of what it was given before: what it has not read of it comes again.
func (a *Answering) Take(session string, isFresh bool) ([]string, error) {
	if session == "" {
		return nil, errors.New("no session to give a message to")
	}
	var out []string
	err := a.change(func(st *answeringState) error {
		if _, on := st.On[a.Project]; !on {
			return ErrOff
		}
		box, err := Load(a.Box.Dir)
		if err != nil {
			return err
		}
		l, err := people.Load(a.Box.Repo)
		if err != nil {
			return err
		}
		sent, err := History(a.Box.Home, a.Box.Repo.Board())
		if err != nil {
			return err
		}
		isReplied := map[string]bool{}
		for _, s := range sent {
			isReplied[s.Re] = isReplied[s.Re] || s.Out && s.Re != ""
		}
		toSteer, err := a.steering(st)
		if err != nil {
			return err
		}
		unseen, all := map[string]int{}, 0
		for _, e := range box.Entries {
			t, had := st.Taken[e.Key]
			if t.Steer != "" {
				if t.Steer == a.Project && !t.IsRead && !toSteer.has(e.Key) {
					delete(st.Taken, e.Key) // nobody will carry it out: a message like any other
				}
				continue
			}
			if had && !t.IsRead && a.isLost(t.Session, session, isFresh) {
				delete(st.Taken, e.Key)
				continue
			}
			if _, seen := box.Read[e.Key]; had && !seen {
				unseen[t.From]++
				all++
			}
		}
		now, names := a.Box.now(), a.Box.namesOn(l)
		waiting := slices.Clone(box.Entries)
		slices.SortStableFunc(waiting, func(x, y Entry) int { return x.At.Compare(y.At) })
		for _, e := range waiting {
			_, had := st.Taken[e.Key]
			// At is the sender's clock.
			age := now.Sub(e.At)
			if had || slices.Contains(st.Aside[a.Project], e.Key) || e.Kind != Message || e.Ask != AskQuestion && e.Ask != AskAnswer || isReplied[e.Key] ||
				age > unreadFor || age < -24*time.Hour || isOne(l, names, e.From) || toSteer.has(e.Key) {
				continue
			}
			if unseen[e.From] >= MaxUnseen || all >= maxUnseenAll {
				continue
			}
			unseen[e.From]++
			all++
			st.Taken[e.Key] = taken{At: now.UTC(), Session: session, From: e.From}
			out = append(out, e.Key)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// isLost says that the session a message was given to cannot read it any more.
func (a *Answering) isLost(owner, asking string, isFresh bool) bool {
	if owner == asking {
		return isFresh
	}
	isRunning, isKnown := a.Running(owner)
	return isKnown && !isRunning
}

// Handed is the message with this key as it was given to a session.
func (a *Answering) Handed(key string) (Stored, error) {
	st, err := a.read()
	if err != nil {
		return Stored{}, err
	}
	if _, on := st.On[a.Project]; !on {
		return Stored{}, ErrOff
	}
	if t, was := st.Taken[key]; !was || t.Steer != "" || slices.Contains(st.Aside[a.Project], key) {
		return Stored{}, ErrNotHanded
	}
	all, err := History(a.Box.Home, a.Box.Repo.Board())
	if err != nil {
		return Stored{}, err
	}
	i := slices.IndexFunc(all, func(s Stored) bool { return s.Key == key && !s.Out && !s.Unproven })
	if i < 0 {
		return Stored{}, ErrNotHanded // deleted by the user since
	}
	return all[i], nil
}

// Shown notes that the session has the text of these messages now.
func (a *Answering) Shown(keys ...string) error {
	return a.change(func(st *answeringState) error {
		for _, k := range keys {
			if t, ok := st.Taken[k]; ok {
				t.IsRead = true
				st.Taken[k] = t
			}
		}
		return nil
	})
}

// Reply sends the answer to a question that was given to a session, to the one who
// asked and to nobody else. A question gets one. It is of the kind answer, which has no
// reply, so two teamleads cannot answer each other's answers.
func (a *Answering) Reply(key, text string) (Stored, Sent, error) {
	q, err := a.Handed(key)
	if err != nil {
		return q, Sent{}, err
	}
	if q.Ask != AskQuestion {
		return q, Sent{}, ErrNoReply
	}
	if lang := spokenLang(strings.TrimSpace(text)); lang != "" && lang != "en" {
		return q, Sent{}, ErrNotEnglish
	}
	sent, err := a.answer(*q.Mail, key, text, "en", nil)
	return q, sent, err
}

// answer sends text as the one answer to the message q with this key; with only, to
// that computer of its sender alone.
func (a *Answering) answer(q Mail, key, text, lang string, only *Key) (Sent, error) {
	if text = strings.TrimSpace(text); text == "" {
		return Sent{}, fmt.Errorf("%w: no text", ErrBadMail)
	}
	if what := a.private(text); what != "" {
		return Sent{}, fmt.Errorf("%w: %s", ErrPrivate, what)
	}
	// Held until it is sent: two replies at once would both find none.
	unlock, err := ticket.LockFile(filepath.Join(a.Box.Home, answeringFile+".reply.lock"))
	if err != nil {
		return Sent{}, err
	}
	defer unlock()
	// Another computer of the user may have answered.
	if err := a.receive(); err != nil {
		return Sent{}, err
	}
	all, err := History(a.Box.Home, a.Box.Repo.Board())
	if err != nil {
		return Sent{}, err
	}
	if slices.ContainsFunc(all, func(s Stored) bool { return s.Out && s.Re == key }) {
		return Sent{}, ErrReplied
	}
	return a.Box.send(Mail{To: q.From, Ask: AskAnswer, About: q.About, Ticket: q.Ticket, Lang: lang, Re: key,
		Text: "(written by " + a.Box.me() + "'s agent) " + text}, only)
}

// homeWord is the home directory written another way than as its path. A name after ~
// begins with no digit, so HEAD~2/x is none.
var homeWord = regexp.MustCompile(`(?i)~(?:[a-z_][\w.-]*)?[/\\]|\$\{?(?:env:)?(?:HOME|HOMEPATH|USERPROFILE|JAIRA_HOME|(?:LOCAL)?APPDATA)\b|%(?:HOMEPATH|USERPROFILE|JAIRA_HOME|(?:LOCAL)?APPDATA)%`)

// separators are the ways to write one between two folders, doubled as in JSON too.
var separators = regexp.MustCompile(`[/\\]+(?:\.[/\\]+)*`)

// holdsPath says whether text names path or something in it. Either slash and either
// case count, and a drive may be written in more than one way.
func holdsPath(text, path string) bool {
	flat := func(s string) string { return separators.ReplaceAllString(strings.ToLower(s), "/") }
	path = strings.TrimRight(flat(path), "/")
	if len(path) > 1 && path[1] == ':' {
		path = path[2:]
	}
	// Whatever stands before it counts, a mount or a drive: with a path like /src that
	// refuses web/src/x too, which is a detour for the agent and not a leak.
	return path != "" && regexp.MustCompile(regexp.QuoteMeta(path)+`[_-]*(?:$|[^\w-])`).MatchString(flat(text))
}

// hostName is a URL that begins with a name with a dot and no @ before its path.
var hostName = regexp.MustCompile(`^[^:/?#@]*\.[^@/?#]*([/?#]|$)`)

// urlSecrets are the user names and passwords of the URLs in value, as written and
// decoded, without those that are ordinary words. A password may be written with any
// character, a comma or a slash too, so every @ up to the next URL is taken for the
// end of one. Where the URL begins with a host name, what stands before the first
// colon is that host and no user.
func urlSecrets(value string) []string {
	var out []string
	add := func(user, password string) {
		for _, part := range []string{user, password} {
			decoded, err := url.PathUnescape(part)
			if err != nil {
				decoded = part
			}
			for _, s := range []string{part, decoded} {
				if !isWord(s) {
					out = append(out, s)
				}
			}
		}
	}
	for _, rest := range strings.Split(value, "://")[1:] {
		for i, r := range rest {
			if r != '@' {
				continue
			}
			user, password, _ := strings.Cut(rest[:i], ":")
			if hostName.MatchString(rest) {
				user = ""
			}
			add(user, password)
		}
	}
	return out
}

// isWord says that s is too plain to be taken for a secret: app, postgres, db_user,
// root1. A reply would be refused for every sentence that has it.
func isWord(s string) bool {
	isPlain := strings.IndexFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !strings.ContainsRune("-_.", r) }) < 0
	return len(s) < 6 || isPlain && len(s) < 12
}

// private names what in text is not from the repository, "" for nothing found. It
// catches what is copied word for word; the rest is up to the agent.
func (a *Answering) private(text string) string {
	if homeWord.MatchString(text) {
		return "a path in a home directory"
	}
	paths := append([]string{a.Box.Home}, a.Private...)
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, home)
	}
	for _, p := range paths {
		real, err := filepath.EvalSymlinks(p)
		if holdsPath(text, p) || err == nil && holdsPath(text, real) {
			return "a path on this computer"
		}
	}
	for _, kv := range os.Environ() {
		// Shorter ones are words: a language, a terminal, a number.
		name, value, _ := strings.Cut(kv, "=")
		if len(value) >= 12 && strings.Contains(text, value) {
			return "the value of the environment variable " + name
		}
		if slices.ContainsFunc(urlSecrets(value), func(s string) bool { return strings.Contains(text, s) }) {
			return "a user name or password from a URL in the environment variable " + name
		}
	}
	return ""
}
