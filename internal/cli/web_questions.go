package cli

import (
	"fmt"
	"slices"

	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/web"
)

// running is session.RunningAgents.
func closableQuestion(q question.Question, running map[string]bool) web.ChatQuestion {
	out := web.ChatQuestion{SeenQuestion: web.SeenQuestion{File: q.File, Text: q.Text}}
	switch {
	case q.AskedBy == "" || running == nil:
		out.Asker = web.AskerUnknown
	case !running[q.AskedBy]:
		out.Asker = web.AskerGone
	}
	return out
}

// Questions are the open questions of the chats.
func (w *webSource) Questions() ([]web.SummaryQuestion, error) {
	asked, err := w.asked()
	running := session.RunningAgents()
	out := []web.SummaryQuestion{}
	for _, q := range asked {
		if !q.IsAnswered {
			out = append(out, web.SummaryQuestion{Ticket: q.Ticket, Question: journal.OneLine(q.Head()), Asked: q.Asked, ChatQuestion: closableQuestion(q, running)})
		}
	}
	return out, err
}

// CloseQuestions closes those of seen that are open. Only what is on the list of
// this board's project is looked for: the names come from outside, and are written
// to.
func (w *webSource) CloseQuestions(seen []web.SeenQuestion) web.ClosedQuestions {
	out := web.ClosedQuestions{Problems: []string{}}
	filed, err := w.filed()
	var found []question.Question
	for _, s := range seen {
		i := slices.IndexFunc(filed, func(q question.Question) bool { return q.File == s.File })
		switch {
		case i >= 0:
			q := filed[i]
			// What the person saw; Close compares it with what is there.
			q.Text = s.Text
			found = append(found, q)
		case err != nil:
			// It may be the one that could not be read.
			out.Problems = append(out.Problems, fmt.Sprintf("%s: it was not found, and not every question could be read: %v", question.Question{Text: s.Text}.Head(), err))
		default:
			// Settled since the page was read.
			out.Closed++
		}
	}
	if len(found) == 0 {
		return out
	}
	closed, bad := question.Close(settings.Home(), found)
	out.Closed += closed
	for _, err := range bad {
		out.Problems = append(out.Problems, err.Error())
	}
	return out
}
