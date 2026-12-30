package ticket

import (
	"fmt"
	"strings"
	"time"
)

// Handover is a ticket going from one person to another. Message is what the giver tells
// the receiver; Branch and Commit are where the work is, empty when none was handed over.
type Handover struct{ To, Message, Branch, Commit string }

// HandMessage is a message that goes along with a ticket as it is stored: one line.
func HandMessage(text string) string { return strings.Join(strings.Fields(text), " ") }

// HandOver makes h.To the assignee. What an earlier handover left on the ticket goes, also
// where it went to the same person: this one says all there is to say.
func (s *Store) HandOver(id string, h Handover) error {
	h.Message = HandMessage(h.Message)
	_, err := s.Mutate(id, func(t *Ticket) error {
		d := t.Doc()
		if err := d.SetScalar(FieldAssignee, h.To); err != nil {
			return err
		}
		for field, val := range map[string]string{FieldHandoverBranch: h.Branch, FieldHandoverCommit: h.Commit, FieldHandoverMessage: h.Message} {
			if err := setOrRemove(d, field, val); err != nil {
				return err
			}
		}
		// Who handed it over, also where the assignee stays the same.
		if s.Actor != "" {
			if err := d.SetScalar(FieldAssignedBy, s.Actor); err != nil {
				return err
			}
		}
		note := fmt.Sprintf("%s handed this ticket to %s", s.Actor, h.To)
		if h.Branch != "" {
			note += fmt.Sprintf(" on %s at %s", h.Branch, h.Commit[:min(7, len(h.Commit))])
		}
		return AppendNote(d, withMessage(note, h.Message), time.Now(), s.Actor)
	})
	return err
}

// TakeOver makes the actor the assignee and returns who held the ticket. message is for them,
// and dropped when nobody did. name is what the board calls a person.
func (s *Store) TakeOver(id, message string, name func(string) string) (prev string, err error) {
	_, err = s.Mutate(id, func(t *Ticket) error {
		prev = t.Assignee
		d := t.Doc()
		if err := d.SetScalar(FieldAssignee, s.Actor); err != nil {
			return err
		}
		// The work stays where the last handover left it: whoever takes the ticket goes on
		// there, and Mutate would otherwise drop it.
		if t.HandoverBranch != "" {
			if err := d.SetScalar(FieldHandoverBranch, t.HandoverBranch); err != nil {
				return err
			}
			if err := d.SetScalar(FieldHandoverCommit, t.HandoverCommit); err != nil {
				return err
			}
		}
		note, err := RecordTaken(d, s.Actor, name(prev), message)
		if err != nil {
			return err
		}
		return AppendNote(d, note, time.Now(), s.Actor)
	})
	return prev, err
}

// RecordTaken puts the message for the one a ticket was taken from on it, and returns the note
// that says who took it from whom. from is empty when nobody held it.
func RecordTaken(d *Doc, by, from, message string) (note string, err error) {
	note = by + " took this ticket"
	if from == "" {
		return note, d.Remove(FieldHandoverMessage)
	}
	message = HideHomeIn(HandMessage(message))
	return withMessage(note+" over from "+from, message), setOrRemove(d, FieldHandoverMessage, message)
}

// HandedMessage is what was said when the ticket last changed hands and who said it, "" for
// nothing. name is what the board calls a person.
func (t *Ticket) HandedMessage(name func(string) string) string {
	if t.HandoverMessage == "" {
		return ""
	}
	by := name(t.AssignedBy)
	if by != "" && strings.EqualFold(by, name(t.Assignee)) {
		return by + " took it over: " + t.HandoverMessage
	}
	return strings.TrimPrefix(by+": "+t.HandoverMessage, ": ")
}

func withMessage(note, message string) string {
	if message == "" {
		return note
	}
	return note + ": " + message
}

func setOrRemove(d *Doc, field, val string) error {
	if val == "" {
		return d.Remove(field)
	}
	return d.SetScalar(field, val)
}
