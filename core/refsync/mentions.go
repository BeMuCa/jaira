package refsync

import (
	"bytes"
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// mentionsSince is the inbox Seen key that says since when this clone reports
// mentions: the minute of its first fetch that could. A note is dated to the
// minute.
const mentionsSince = "mentions:since"

// mentions finds the notes of one run that name this user with @.
type mentions struct {
	y     *Syncer
	mine  func(string) bool
	since string
	batch string
	names []string // every name a note can use, read once a note holds an @
	who   *people.List
}

func (y *Syncer) mentionsOf(mine func(string) bool, seen map[string]string, batch string) *mentions {
	since := cmp.Or(seen[mentionsSince], time.Now().UTC().Truncate(time.Minute).Format(time.RFC3339))
	return &mentions{y: y, mine: mine, since: since, batch: batch}
}

// in reports each note that names this user, was written by somebody else and
// was not on the ticket at prevSHA, the commit this clone last saw. Without that
// commit a note counts only when it is not older than since: a ticket that comes
// back from the logbook brings notes that were there all along.
func (m *mentions) in(id, prevSHA string, content []byte) []inbox.Entry {
	if m.mine == nil || !bytes.Contains(content, []byte("@")) {
		return nil
	}
	now, ok := decodeTicket(id, content)
	if !ok {
		return nil
	}
	var out []inbox.Entry
	for _, n := range ticket.Notes(now.Body) {
		author := cmp.Or(n.Author, now.UpdatedBy)
		// The whole entry: what is code in it depends on the list item it is.
		if m.mine(author) || !m.nameMe(n.Raw) {
			continue
		}
		at := n.At
		if at.IsZero() {
			at = now.UpdatedAt
		}
		out = append(out, inbox.Entry{
			Key: inbox.MentionKey(id, n.Raw), Kind: inbox.Mentioned, ID: id, Title: now.Title,
			From: m.y.name(author), At: at, Batch: m.batch, Text: n.Text,
		})
	}
	if len(out) == 0 {
		return nil
	}
	if prevSHA != "" {
		if old, err := m.y.Repo.ReadAt(id, prevSHA); err == nil {
			if was, ok := decodeTicket(id, old); ok {
				had := map[string]bool{}
				for _, n := range ticket.Notes(was.Body) {
					had[inbox.MentionKey(id, n.Raw)] = true
				}
				return slices.DeleteFunc(out, func(e inbox.Entry) bool { return had[e.Key] })
			}
		}
	}
	since, err := time.Parse(time.RFC3339, m.since)
	return slices.DeleteFunc(out, func(e inbox.Entry) bool { return err != nil || e.At.Before(since) })
}

// nameMe says whether text names this user, by any name the people list gives
// them or they go by here. A list that cannot be read leaves the latter.
func (m *mentions) nameMe(text string) bool {
	if !strings.Contains(text, "@") {
		return false
	}
	if m.names == nil {
		m.who, _ = people.Load(m.y.Repo)
		m.names = inbox.PeopleNames(m.who, m.y.Me...)
	}
	return slices.ContainsFunc(inbox.NamedPeople(text, m.names), func(n string) bool { return m.mine(m.who.Canonical(n)) })
}

// recordMentions records what the notes of a ticket say to this user before
// noteSeen marks its commit as seen: the next fetch would compare against that
// and never tell. As with noteSeen a failure costs one notification, not the
// write that is already on the remote.
func (y *Syncer) recordMentions(id string, content []byte) {
	if y.Store == nil || !inbox.Exists(y.RepoState()) {
		return
	}
	st, err := inbox.Load(y.RepoState())
	if err != nil || st.Seen == nil {
		return
	}
	mine := y.IsMine
	if y.WhoIsMe != nil {
		mine = y.WhoIsMe()
	}
	batch := time.Now().UTC().Format(time.RFC3339)
	_, _ = inbox.Record(y.RepoState(), y.mentionsOf(mine, st.Seen, batch).in(id, st.Seen[id], content)...)
}
