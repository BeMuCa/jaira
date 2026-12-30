package cli

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/gitrepo"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// mailboard is what the page Messages is read from at one moment.
type mailboard struct {
	looked     inbox.Looked
	tickets    []*ticket.Ticket
	milestones []*milestone.Milestone
	who        *people.List
	me         []string
	problems   []string
}

// mailboard reads the notifications as Comms does. What cannot be read is named,
// and the rest still shown.
func (w *webSource) mailboard() (mailboard, error) {
	b := mailboard{who: coreidentity.People(w.s.Root), me: coreidentity.Aliases(w.s.Root)}
	missing := func(what string, err error) { b.problems = append(b.problems, fmt.Sprintf("%s: %v", what, err)) }
	filed, err := w.filed()
	if err != nil {
		missing("not every question could be read", err)
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	all, err := w.s.List()
	if err != nil {
		if !errors.As(err, new(*ticket.PartialError)) {
			return b, err
		}
		missing("not every ticket could be read", err)
	}
	b.tickets = oncePerTicket(all)
	if b.milestones, err = milestone.LoadAll(w.s.Root); err != nil {
		missing("the milestones could not be read", err)
	}
	dir := w.s.RepoStateDir()
	if b.looked, err = inbox.Look(w.s, b.tickets, b.milestones, coreidentity.MatcherOf(b.me), refsync.PRKnown(dir), question.Current(w.s, b.tickets, filed), settings.Load().NotificationLimits()); err != nil {
		return b, err
	}
	if !b.looked.Upkeep.None() {
		if err := inbox.Keep(dir, b.looked.Upkeep); err != nil {
			missing("what was read or is over could not be written down", err)
		}
	}
	return b, nil
}

func (w *webSource) Unread() (int, error) {
	b, err := w.mailboard()
	n := 0
	for _, e := range b.looked.Entries {
		if !b.looked.Read[e.Key] {
			n++
		}
	}
	return n, err
}

// mail is the person's message box under the names they have now, nil where there
// is none. It is the caller's own, down to the author of its ref commits: what
// actAsNow changes meanwhile does not reach it.
func (w *webSource) mail(me []string) *inbox.Box {
	w.mu.Lock()
	defer w.mu.Unlock()
	box := w.refs.Mail()
	if box != nil {
		repo := *w.refs.Repo
		repo.AuthorName = me[0]
		box.Repo, box.Me = &repo, me
	}
	return box
}

// unnamed says that the page still asks who the person is. Until they said it no
// key of theirs may go out: the people list would have it under a guessed name,
// or under somebody else's.
func (w *webSource) unnamed() bool {
	ask := openQuestion(w.s.Root).Ask
	return ask == askForName || ask == askIfYou
}

// circle is who can be written to; open is whose conversation the page has open.
// Somebody on the people list with no mailbox is in it only as that one.
func (w *webSource) circle(box *inbox.Box, b mailboard, open string) (inbox.Circle, error) {
	if inbox.BySlug(b.who, open) == nil {
		open = ""
	}
	talks, err := box.Chats(b.who)
	if err != nil {
		return inbox.Circle{}, err
	}
	return inbox.CircleOf(inbox.Around{List: b.who, Me: b.me, Talks: talks, Stands: box.Mailbox(b.who), Tickets: b.tickets, Open: open}), nil
}

const noMail = "messages travel on a git ref and need a home directory for the key; this board has no repository, or this computer no home"

func (w *webSource) Messages(with string) (web.Messages, error) {
	b, err := w.mailboard()
	if err != nil {
		return web.Messages{}, err
	}
	box := w.mail(b.me)
	w.publishKey(box)
	out := web.Messages{Problems: b.problems}
	if w.keyPublished.Swap(false) {
		out.Said = inbox.KeyPublished
	} else if box != nil && box.Mailbox(b.who) != inbox.MailboxOn {
		out.Mailbox = mailboxLine(box.Mailbox(b.who))
	}
	var c inbox.Circle
	if box == nil {
		out.Problems = append(out.Problems, noMail)
	} else if c, err = w.circle(box, b, with); err != nil {
		out.Problems = append(out.Problems, fmt.Sprintf("the messages could not be read: %v", err))
	}
	unread, agents := map[string][]inbox.Entry{}, session.ReadAgents()
	for _, e := range b.looked.Entries {
		_, section := inbox.Section(e.Kind)
		n := web.Notice{Key: e.Key, Kind: string(e.Kind), Label: inbox.Label(e.Kind), Section: section, YourMove: inbox.YourMove(e.Kind),
			Read: b.looked.Read[e.Key], At: e.At, From: inbox.Clean(b.who.Canonical(e.From)), Title: inbox.Clean(e.Title),
			About: inbox.Clean(e.About), Branch: inbox.Clean(e.Branch), Commit: inbox.Clean(e.Commit), Text: cleanLines(e.Text)}
		if q := e.Chat; q != nil {
			// Not its ticket: the page opens that instead of the question.
			chat := closableQuestion(*q, agents)
			n.Chat = &chat
			for _, o := range q.Options {
				n.Options = append(n.Options, cleanLines(o))
			}
		} else if e.ID != "" {
			n.Ticket, n.Handle = e.ID, ticket.Handle(e.ID)
		}
		if i := slices.IndexFunc(c.Partners, func(p string) bool { return c.Slugs.Wrote(e, p) }); i >= 0 {
			n.Person = c.Partners[i]
			if !n.Read {
				unread[n.Person] = append(unread[n.Person], e)
			}
		}
		out.Notices = append(out.Notices, n)
	}
	for _, p := range c.Partners {
		v := web.ChatPerson{ID: p, Name: inbox.Clean(c.Name(b.who, p)), Unread: len(unread[p]), Talked: len(c.Talks[p]) > 0}
		for slug, partner := range c.Slugs {
			if partner == p && slug != p {
				v.Was = append(v.Was, slug)
			}
		}
		slices.Sort(v.Was)
		out.People = append(out.People, v)
	}
	if with = c.Slugs.Partner(with); slices.Contains(c.Partners, with) {
		t := web.Talk{With: with, Blocked: w.blocked(box, c, b.who, with)}
		for _, l := range c.Talks[with] {
			t.Lines = append(t.Lines, web.TalkLine{Out: l.Out, From: inbox.Clean(b.who.Canonical(l.From)), At: l.At, About: inbox.Clean(l.About), Text: cleanLines(l.Text),
				Refs: append(inbox.Refs(l.Text, b.tickets, b.milestones), c.PersonRefs(b.who, l.Text, coreidentity.MatcherOf(b.me))...)})
		}
		for _, e := range unread[with] {
			t.Unread = append(t.Unread, e.Key)
		}
		out.Talk = &t
	}
	return out, nil
}

// cleanLines is inbox.Clean for a text that keeps its lines and their
// indentation.
func cleanLines(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, l := range lines {
		indent := l[:len(l)-len(strings.TrimLeft(l, " \t"))]
		lines[i] = strings.TrimRight(indent+inbox.Clean(l), " \t")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

// blocked says why partner can get no message, and who has to do what about it.
func (w *webSource) blocked(box *inbox.Box, c inbox.Circle, who *people.List, partner string) string {
	if err := box.Repo.Usable(); err != nil {
		return fmt.Sprintf("Messages travel on a git ref and need the board's remote: %v", err)
	}
	name := c.Name(who, partner)
	if inbox.BySlug(who, partner) == nil && who.Find(name) != nil {
		return "The people list has two people whose names lead to this chat; see 'jaira people' on the computer."
	}
	keys, err := box.Keys(name)
	switch {
	case err != nil:
		return fmt.Sprintf("The message keys could not be read: %v", err)
	case who.Find(name) != nil && who.Find(name).MailboxOff():
		return fmt.Sprintf("%s switched their mailbox off. Only they can switch it on again.", inbox.Clean(name))
	case len(keys) == 0:
		return fmt.Sprintf("%s has no mailbox on this board yet. Each person creates their own: in the Chat tab of the board (i, then C) or with 'jaira mailbox on'.", inbox.Clean(name))
	case !slices.ContainsFunc(keys, func(k inbox.PersonKey) bool { return k.Confirmed }):
		return fmt.Sprintf("%s has only a new message key, %s, that you have not confirmed. Ask them whether it is theirs, then run on the computer: %s", inbox.Clean(name), keys[0].Fingerprint, inbox.TrustCommand(name, keys[0].Fingerprint))
	}
	if stands := box.Mailbox(who); stands != inbox.MailboxOn && stands != inbox.MailboxWanted {
		return mailboxLine(stands)
	}
	return ""
}

// publishKey puts this computer's message key on the people list, as opening the
// board does: only for a person who has a mailbox, or asked for one that is not there
// yet. As long as the key is not there under the name the person has now, each look
// at the page tries again; not while they are unnamed. It asks the remote, so it runs
// beside the page.
func (w *webSource) publishKey(box *inbox.Box) {
	if box == nil || box.Me[0] == coreidentity.Unknown || box.Repo.Usable() != nil {
		return
	}
	who := coreidentity.People(w.s.Root)
	if stands := box.Mailbox(who); stands != inbox.MailboxOn && stands != inbox.MailboxWanted {
		return
	}
	keys, err := box.Keys(box.Me[0])
	if err != nil || slices.ContainsFunc(keys, func(k inbox.PersonKey) bool { return k.Here }) || w.unnamed() || w.keyGoing.Swap(true) {
		return
	}
	go func() {
		defer w.keyGoing.Store(false)
		w.mu.Lock()
		w.actAsNow()
		w.mu.Unlock()
		w.pushing.Lock()
		defer w.pushing.Unlock()
		if wrote, _ := w.refs.PublishKey(); wrote {
			w.keyPublished.Store(true)
		}
	}()
}

// SendMessage sends as the Chat tab of Comms does: the kind and the language are
// read off the text, and it is about what is checked out.
func (w *webSource) SendMessage(o web.Outgoing) (web.SentMessage, error) {
	b, err := w.mailboard()
	if err != nil {
		return web.SentMessage{}, err
	}
	box := w.mail(b.me)
	if box == nil {
		return web.SentMessage{}, web.NotSent("Not sent: " + noMail)
	}
	if w.unnamed() {
		return web.SentMessage{}, web.NotSent("Not sent: jaira does not know yet what to call you. Open this page on the computer where 'jaira web' runs, answer the question about your name, and send again.")
	}
	c, err := w.circle(box, b, o.To)
	if err != nil {
		return web.SentMessage{}, err
	}
	partner := c.Slugs.Partner(o.To)
	if !slices.Contains(c.Partners, partner) {
		return web.SentMessage{}, web.NotSent("Not sent: this person is not on the board any more.")
	}
	if why := w.blocked(box, c, b.who, partner); why != "" {
		return web.SentMessage{}, web.NotSent("Not sent. " + why)
	}
	text := strings.TrimSpace(o.Text)
	mail := inbox.Mail{To: c.Name(b.who, partner), Text: text, Ask: inbox.GuessAsk(text), Lang: inbox.GuessLang(text)}
	// The store reads through the syncer actAsNow changes, and so does the journal
	// after the fetch in Send.
	w.mu.Lock()
	mail.About, mail.Ticket = gitrepo.WorkingOn(w.s)
	w.mu.Unlock()
	w.pushing.Lock()
	defer w.pushing.Unlock()
	sent, err := box.Send(mail)
	if err != nil {
		return web.SentMessage{}, web.NotSent(sendFailure(mail.To, sent, err).Error())
	}
	out := web.SentMessage{Sent: true}
	if len(sent.Unconfirmed) > 0 {
		out.Warning = fmt.Sprintf("Sent, but not to a new key of %s. Ask them whether it is theirs, then run on the computer: %s", inbox.Clean(mail.To), inbox.TrustCommand(mail.To, sent.Unconfirmed[0]))
	} else if sent.Published {
		out.Warning = "Sent; " + inbox.KeyPublished
	}
	if sent.NoCopy != "" {
		out.Warning = strings.TrimSpace(cmp.Or(out.Warning, "Sent.") + " " + sent.NoCopy)
	}
	return out, nil
}

// MarkNotices is, with done, x in Comms, and else what looking at an entry there
// does. A question of a chat has no read mark: it counts until it is answered or
// done.
func (w *webSource) MarkNotices(keys []string, done bool) error {
	b, err := w.mailboard()
	if err != nil {
		return err
	}
	var entries []inbox.Entry
	for _, e := range b.looked.Entries {
		if slices.Contains(keys, e.Key) && (done || e.Kind != inbox.ChatQuestion) {
			entries = append(entries, e)
		}
	}
	switch dir := w.s.RepoStateDir(); {
	case len(entries) == 0:
		return nil
	case done:
		return ackLoaded(dir, entries)
	default:
		return inbox.MarkRead(dir, entries...)
	}
}

func (w *webSource) Milestone(id string) (web.Milestone, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	all, err := milestone.LoadAll(w.s.Root)
	if err != nil {
		return web.Milestone{}, err
	}
	i := slices.IndexFunc(all, func(m *milestone.Milestone) bool { return strings.EqualFold(m.ID, id) })
	if i < 0 {
		return web.Milestone{}, fmt.Errorf("milestone %s: %w", id, web.ErrNotFound)
	}
	ix, _, err := boardIndex(w.s)
	if err != nil {
		return web.Milestone{}, err
	}
	out := web.Milestone{ID: all[i].ID, Name: all[i].Name, Goal: all[i].Goal}
	for _, id := range all[i].Members() {
		ref, _ := ix.Lookup(id)
		out.Tickets = append(out.Tickets, web.MilestoneTicket{ID: id, Handle: ticket.Handle(id), Title: cmp.Or(ref.Title, "not known here"), Lane: ref.Lane, Done: ref.Done})
	}
	return out, nil
}
