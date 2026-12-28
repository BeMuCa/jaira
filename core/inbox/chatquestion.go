package inbox

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/ticket"
)

const chatPrefix = "chat_question:"

// noteTime is how long after an answer the cockpit's note of it may still change
// the ticket. A ticket changed later than that may ask the same question anew.
const noteTime = time.Minute

// WithChat is derived with the open questions of the chats (question.Reader). A
// question that also stands in the question field of its ticket is there once, as
// the chat's: that one has the options and can be answered. One that was
// answered is there no more, in either form, until its ticket changes again: a
// ticket does not say when its question was set, and one shown twice is better
// than a new one nobody sees.
func WithChat(derived []Entry, asked []question.Question, tickets []*ticket.Ticket) []Entry {
	if len(asked) == 0 {
		return derived
	}
	out := slices.DeleteFunc(slices.Clone(derived), func(e Entry) bool {
		return (e.Kind == Question || e.Kind == RejectRequest) && slices.ContainsFunc(asked, func(q question.Question) bool {
			return strings.EqualFold(q.Ticket, ticket.Handle(e.ID)) && sameQuestion(q.Head(), e.Text) &&
				(q.Answered.IsZero() || !e.At.After(q.Answered.Add(noteTime)))
		})
	})
	for _, q := range asked {
		if q.IsAnswered {
			continue
		}
		e := Entry{
			Key:  chatPrefix + q.File + ":" + shortHash(q.Text+"\x00"+strings.Join(q.Options, "\x00")),
			Kind: ChatQuestion, Title: q.Head(), At: q.Asked, About: q.Ticket, Text: q.Body(), Chat: &q,
		}
		if i := slices.IndexFunc(tickets, func(t *ticket.Ticket) bool { return q.Ticket != "" && strings.EqualFold(ticket.Handle(t.ID), q.Ticket) }); i >= 0 {
			e.ID = tickets[i].ID
		}
		out = append(out, e)
	}
	return out
}

// sameQuestion says whether the question of a chat is the one in a ticket's
// question field, which holds all of it on one line: the question, then what
// stands under it and the options. Two worded differently are two: one too many
// in the list is better than one nobody sees.
func sameQuestion(head, field string) bool {
	head, field = plain(head), plain(field)
	// A head that ends without a mark may be the start of a longer question.
	return head != "" && (field == head || strings.ContainsAny(head[len(head)-1:], "?!.:") && strings.HasPrefix(field, head+" "))
}

var emphasis = regexp.MustCompile("[*_`]+")

func plain(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(emphasis.ReplaceAllString(s, "")), " "))
}
