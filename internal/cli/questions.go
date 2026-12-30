package cli

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// questionKey names a question for the command line: its file name is long, and
// a place in the list moves.
func questionKey(q question.Question) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(q.File)))[:6]
}

// openQuestions are the questions of this project that wait for the person.
func openQuestions(s *ticket.Store) ([]question.Question, error) {
	asked, err := question.NewReader(settings.Home(), s.Root).Open()
	all, listed := s.List()
	if err == nil {
		err = listed
	}
	var out []question.Question
	for _, q := range question.Current(s, all, asked) {
		if !q.IsAnswered {
			out = append(out, q)
		}
	}
	return out, err
}

func newQuestionsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "questions",
		Short: "List the open questions to the person, and close one with their answer",
		Long: `Lists the questions the cockpit put to the person that nobody has answered:
a key, the ticket and the question.

'jaira questions answer <key|ticket> <the person's words>' closes one they
answered in their own words, somewhere else. Write only what the person said.
The answer goes onto the ticket as an 'answer:' note that says the teamlead
entered it; it reaches no session as the person's own reply, so it approves
nothing.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			open, err := openQuestions(s)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "jaira: %v\n", err)
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				rows := []map[string]any{}
				for _, q := range open {
					rows = append(rows, map[string]any{"key": questionKey(q), "ticket": q.Ticket, "question": journal.OneLine(q.Head()), "options": q.Options, "asked": q.Asked})
				}
				return emit(w, map[string]any{"questions": rows, "count": len(rows)})
			}
			if len(open) == 0 {
				fmt.Fprintln(w, "No open questions to the person.")
			}
			for _, q := range open {
				fmt.Fprintf(w, "%s  %-8s %s\n", questionKey(q), q.Ticket, journal.OneLine(q.Head()))
			}
			return nil
		},
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "answer <key|ticket> <words...>",
		Short: "Close a question with what the person said",
		Args:  minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			words := journal.OneLine(strings.Join(args[1:], " "))
			if words == "" {
				return fail(ExitUsage, "usage", "an answer with no words is none")
			}
			open, err := openQuestions(s)
			var found []question.Question
			for _, q := range open {
				if strings.EqualFold(questionKey(q), args[0]) || q.Ticket != "" && strings.EqualFold(q.Ticket, args[0]) {
					found = append(found, q)
				}
			}
			switch {
			case len(found) == 0 && err != nil:
				return err
			case len(found) == 0:
				return fail(ExitNotFound, "no_question", "no open question %q: 'jaira questions' lists them", args[0])
			case len(found) > 1:
				var keys []string
				for _, q := range found {
					keys = append(keys, questionKey(q)+" "+journal.OneLine(q.Head()))
				}
				return fail(ExitUsage, "several_questions", "%s has several open questions, name one by its key: %s", args[0], strings.Join(keys, "; "))
			}
			q := found[0]
			if err := question.Record(settings.Home(), q, words+" (entered by the teamlead)"); err != nil {
				return fail(ExitValidation, "not_closed", "%v", err)
			}
			if q.Ticket == "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Closed %s. It is about no ticket, so no note was written.\n", questionKey(q))
				return nil
			}
			note := newNoteCmd()
			note.SetOut(cmd.OutOrStdout())
			note.SetErr(cmd.ErrOrStderr())
			note.SetContext(cmd.Context())
			text := fmt.Sprintf("answer: %s -> %s (entered by the teamlead, not by the person themselves)", journal.OneLine(q.Head()), words)
			if err := note.RunE(note, []string{q.Ticket, text}); err != nil {
				return fail(ExitError, "note_lost", "the question is closed, but its note is not on %s (%v). Write it: jaira note %s %s", q.Ticket, err, ticket.ShellWord(q.Ticket), ticket.ShellWord(text))
			}
			return nil
		},
	})
	return cmd
}
