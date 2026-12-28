package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/spf13/cobra"
)

// noteHeading is where progress notes are written. The rule for putting one
// there lives in core/ticket.AppendNote, which this command and a ticket
// take-over both use; this alias is kept for the readers in this package.
const noteHeading = ticket.NoteHeading

func newNoteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "note <id> <text>",
		Short: "Record what you have worked out so far, so a later session can pick it up",
		Long: `Appends a timestamped note to the ticket's Progress section.

Write one when you learn something a later session would otherwise have to
rediscover: what you tried, what did not work, what you were about to do next.
A session that stops abruptly — a limit, a crash, a closed laptop — leaves
nothing behind except what was written down, and the point of this board is that
the work does not have to be reconstructed from memory.

Three parts, in order: what you were doing, what you found — especially what
did not work, the part everyone skips — and what the next step is. Skip the
third and the reader has to re-derive a decision you already made.

Write it as if the reader has mild ADHD and knows none of what you know — what
you were doing first, short concrete lines with one point each, names and paths
rather than adjectives, no jargon and no preamble.`,
		Args: minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			text := strings.TrimSpace(strings.Join(args[1:], " "))
			if text == "" {
				return fail(ExitUsage, "usage", "a note with no text records nothing")
			}
			who := identity()

			t, err := s.Mutate(args[0], func(t *ticket.Ticket) error {
				return ticket.AppendNote(t.Doc(), text, time.Now(), who)
			})
			if err != nil {
				return err
			}
			if g.jsonOut {
				env, err := envFor(s, t)
				if err != nil {
					return err
				}
				return emit(cmd.OutOrStdout(), ticketJSON(t, env.Lanes))
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Noted on %s.\n", ticket.Handle(t.ID))
			return nil
		},
	}
}

func newReceiptCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "receipt <id> <result>",
		Short: "Record that this round's side effect happened, so its script is not run again",
		Long: `Writes the receipt for the ticket's current lane, which must declare
receipt: required. Run it once the script has done its work, with a short result
such as a message id or an upload url.

Refused when the lane does not require a receipt, and when this round already
has one: a second receipt would mean the side effect was recorded twice. A send
back into the lane is a new round, so it may write a receipt again.`,
		Args: minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			result := strings.TrimSpace(strings.Join(args[1:], " "))
			if result == "" {
				return fail(ExitUsage, "usage", "a receipt with no result records nothing")
			}
			cur, err := s.Load(args[0])
			if err != nil {
				return err
			}
			env, err := envFor(s, cur)
			if err != nil {
				return err
			}
			l, ok := env.Lanes.Get(cur.Status)
			if !ok || !l.ReceiptRequired {
				return fail(ExitValidation, "no_receipt", "lane %q does not require a receipt", cur.Status)
			}

			t, receipt, err := writeReceipt(s, cur, l, result)
			if err != nil {
				return err
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), ticketJSON(t, env.Lanes))
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Receipt for %s in %s: %s\n", ticket.Handle(t.ID), l.ID, receipt)
			return nil
		},
	}
}

// writeReceipt writes the receipt for lane l, which seen — the copy the
// caller read before taking the lock — was in. Lane and round are checked
// again on the fresh copy under the lock: a move landing in between would
// otherwise stamp the receipt with a round its script never ran in, and that
// round's side effect would never happen.
func writeReceipt(s *ticket.Store, seen *ticket.Ticket, l *lane.Lane, result string) (*ticket.Ticket, string, error) {
	var receipt string
	t, err := s.Mutate(seen.ID, func(t *ticket.Ticket) error {
		if t.Status != seen.Status || ticket.CurrentRound(t) != ticket.CurrentRound(seen) {
			return fail(ExitValidation, "receipt_moved", "%s moved from %s round %d to %s round %d while the receipt was written; read 'jaira show %s --for-lane %s' again", ticket.Handle(t.ID), seen.Status, ticket.CurrentRound(seen), t.Status, ticket.CurrentRound(t), ticket.Handle(t.ID), t.Status)
		}
		// Checked on the fresh copy, so two sessions writing at once cannot
		// both pass the check.
		if gate.HasReceipt(t, l.ID) {
			return fail(ExitValidation, "receipt_exists", "lane %s already has its receipt for this round (%s); a second one would record the side effect twice", l.ID, ticket.Handle(t.ID))
		}
		receipt = gate.ReceiptKey(t, l.ID) + " " + result
		return t.Doc().SetScalar(gate.ReceiptField(l.ID), receipt)
	})
	return t, receipt, err
}

func newResumeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "resume",
		Short: "Show work that was left in progress, with everything recorded about it",
		Long: `Lists tickets that were being worked on and stopped.

A session that ends abruptly leaves tickets mid-flight: a plan step marked as in
progress, a claim that has expired, a ticket parked in a working lane. This
gathers them with their progress notes and the step each was on, so a new session
can carry on rather than starting by working out where things were left.`,
		Args:    noArgs(),
		PostRun: startsSession,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			// Each ticket is judged by its own board's lanes. A board that
			// has gone away leaves its tickets unjudged by lane, as an
			// unknown lane would.
			lanesOf := lane.LanesOf(s.Root)
			all, err := s.List()
			if err != nil {
				if pe, ok := err.(*ticket.PartialError); ok {
					fmt.Fprintf(cmd.ErrOrStderr(), "jaira: warning: %v\n", pe)
				} else {
					return err
				}
			}

			type inflight struct {
				t     *ticket.Ticket
				step  string
				why   string
				notes []string
			}
			var out []inflight
			for _, t := range all {
				var l *lane.Lane
				known := false
				if set := lanesOf(t); set != nil {
					l, known = set.Get(t.Status)
				}
				var why, step string
				for _, it := range t.PlanItems {
					if it.State == ticket.StateDoing {
						step = it.Text
					}
				}
				for _, it := range t.DoDItems {
					if it.State == ticket.StateDoing && step == "" {
						step = it.Text
					}
				}
				switch {
				case step != "":
					why = "a step is still marked in progress"
				case t.ClaimedBy != "" && !t.ClaimedAt.IsZero() && time.Since(t.ClaimedAt) > ClaimTTL:
					why = fmt.Sprintf("claim by %s expired %s ago", t.ClaimedBy, rough(time.Since(t.ClaimedAt)))
				case known && l.Agentic && !l.Terminal:
					why = fmt.Sprintf("parked in %s, which is a working lane", l.Name)
				default:
					continue
				}
				// Reload in full: listing gives the body, but notes are worth
				// reading from the file that is actually on disk right now.
				full, err := s.Load(t.ID)
				if err != nil {
					full = t
				}
				out = append(out, inflight{t: full, step: step, why: why, notes: progressNotes(full.Body)})
			}

			if g.jsonOut {
				items := make([]map[string]any, 0, len(out))
				for _, i := range out {
					items = append(items, map[string]any{
						"id": i.t.ID, "handle": ticket.Handle(i.t.ID), "title": i.t.Title,
						"status": i.t.Status, "reason": i.why, "current_step": i.step,
						"goal": i.t.Goal, "notes": i.notes, "mode": i.t.Mode,
					})
				}
				return emit(cmd.OutOrStdout(), map[string]any{"in_flight": items, "count": len(items)})
			}

			w := cmd.OutOrStdout()
			if len(out) == 0 {
				fmt.Fprintf(w, "Nothing was left in progress.\n")
				return nil
			}
			for _, i := range out {
				fmt.Fprintf(w, "%s  %s\n", ticket.Handle(i.t.ID), i.t.Title)
				fmt.Fprintf(w, "    %s · %s\n", i.t.Status, i.why)
				if i.step != "" {
					fmt.Fprintf(w, "    was on: %s\n", i.step)
				}
				// resume is the restart point: a dispatcher that lost its
				// session reads the mode back from here, so it has to be here
				// and not only in "jaira show".
				if i.t.Mode != "" {
					fmt.Fprintf(w, "    mode: %s\n", i.t.Mode)
				}
				for _, n := range i.notes {
					fmt.Fprintf(w, "    %s\n", n)
				}
				fmt.Fprintln(w)
			}
			fmt.Fprintf(w, "%d ticket(s) left in progress.\n", len(out))
			return nil
		},
	}
}

// progressNotes reads the entries under the Progress heading.
func progressNotes(body string) []string {
	var out []string
	in := false
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			in = strings.EqualFold(trimmed, noteHeading)
			continue
		}
		if in && strings.HasPrefix(trimmed, "- ") {
			out = append(out, strings.TrimPrefix(trimmed, "- "))
		}
	}
	return out
}

func newTellCmd() *cobra.Command {
	var to, about string
	cmd := &cobra.Command{
		Use:   "tell <from> --to <id> [<text>...] [--ticket <id>]",
		Short: "Tell the worker of another ticket what it needs from yours",
		Long: `Writes a note on the ticket --to names, saying what the ticket <from> hands
over to it: an endpoint, a data format, a decision — 'POST /api/import,
multipart, answer {key}'. --ticket <id> hands over a ticket instead of text,
or beside it. A handover is one line: line breaks in the text are joined by
' / '.

The receiver's 'jaira show <id> --for-lane <lane>' lists every handover under
handovers, and marks the ones written since the ticket entered its lane as
new. A handover that arrives while a lane is being worked is named again by
the move out of that lane, so a changed one is seen before the work goes on.
This passes on what the other ticket's worker needs to know. It does not give
a ticket away: 'jaira handover <id> <person>' does that.

To change what you handed over, hand it over again: the newest from a ticket
is the one that holds, and the earlier ones stay as its history.`,
		Args: minArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if strings.TrimSpace(to) == "" {
				return fail(ExitUsage, "usage", "--to names the ticket the handover is for")
			}
			from, _, err := s.LoadAnywhere(args[0])
			if err != nil {
				return err
			}
			text := strings.TrimSpace(strings.Join(args[1:], " "))
			if about != "" {
				other, _, err := s.LoadAnywhere(about)
				if err != nil {
					return err
				}
				text = fmt.Sprintf("ticket %s — %s\n%s", ticket.Handle(other.ID), other.Title, text)
			}
			// Checked as the reader will get it: text of nothing but control
			// characters would be written as a handover nobody can read.
			if text = ticket.HandoverLine(text); text == "" {
				return fail(ExitUsage, "usage", "a handover with no text and no --ticket hands over nothing")
			}
			who := identity()
			t, err := s.Mutate(to, func(t *ticket.Ticket) error {
				if t.ID == from.ID {
					return fail(ExitUsage, "usage", "%s cannot hand over to itself", ticket.Handle(t.ID))
				}
				return ticket.AppendNote(t.Doc(), ticket.HandoverText(from.ID, text), time.Now(), who)
			})
			// The receiver is written, so it has to be a file here; the
			// sender is only read and may stay on its ref.
			if errors.Is(err, ticket.ErrOnRefOnly) {
				return fail(ExitValidation, "on_ref_only", "%s is on its ref and not on your disk; run 'jaira pull %s' first, then hand over again", to, to)
			}
			if err != nil {
				return err
			}
			if g.jsonOut {
				env, err := envFor(s, t)
				if err != nil {
					return err
				}
				return emit(cmd.OutOrStdout(), ticketJSON(t, env.Lanes))
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Handed over from %s to %s.\n", ticket.Handle(from.ID), ticket.Handle(t.ID))
			return nil
		},
	}
	cmd.Flags().StringVar(&to, "to", "", "the ticket the handover is for")
	cmd.Flags().StringVar(&about, "ticket", "", "hand over this ticket, instead of text or beside it")
	return cmd
}
