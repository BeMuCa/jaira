package ticket_test

import (
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A stamp names one state: every write moves updated-at forward.
func TestEveryWriteMovesUpdatedAtForward(t *testing.T) {
	now := time.Date(2026, 5, 1, 12, 0, 0, 500, time.UTC)
	sec := now.Truncate(time.Second)
	at := func(d time.Duration) string { return ticket.FormatTime(sec.Add(d)) }
	for _, c := range []struct{ name, last, want string }{
		{"same second", at(0), "2026-05-01T12:00:00.001Z"},
		{"same second again", "2026-05-01T12:00:00.001Z", "2026-05-01T12:00:00.002Z"},
		{"a minute ahead", at(time.Minute), "2026-05-01T12:01:00.001Z"},
		{"carried to a whole second", "2026-05-01T12:00:00.999Z", "2026-05-01T12:00:01Z"},
		{"almost an hour ahead", at(time.Hour - time.Second), "2026-05-01T12:59:59.001Z"},
		{"an hour ahead", at(time.Hour), at(0)},
		{"older", at(-time.Minute), at(0)},
		{"missing", "", at(0)},
		{"unreadable", "yesterday", at(0)},
	} {
		t.Run(c.name, func(t *testing.T) {
			fields := map[string]string{ticket.FieldID: "x"}
			if c.last != "" {
				fields[ticket.FieldUpdatedAt] = c.last
			}
			d := ticket.NewDoc(fields, nil, "")
			if err := ticket.Touch(d, now); err != nil {
				t.Fatal(err)
			}
			if got, _, _ := d.Scalar(ticket.FieldUpdatedAt); got != c.want {
				t.Errorf("last %q: got %q, want %q", c.last, got, c.want)
			}
		})
	}
}

// The two forms of a stamp order as times, not as text: "…47.001Z" sorts
// before "…47Z" as a string.
func TestAStampWithAFractionIsLaterThanTheWholeSecond(t *testing.T) {
	var got []time.Time
	for _, at := range []string{"2026-05-01T09:55:47Z", "2026-05-01T09:55:47.001Z"} {
		tk, err := ticket.Decode(ticket.NewDoc(map[string]string{
			ticket.FieldID: "x", ticket.FieldStatus: "backlog", ticket.FieldUpdatedAt: at,
		}, nil, ""), "")
		if err != nil {
			t.Fatal(err)
		}
		if ticket.FormatStamp(tk.UpdatedAt) != at {
			t.Errorf("%s reads back as %s", at, ticket.FormatStamp(tk.UpdatedAt))
		}
		got = append(got, tk.UpdatedAt)
	}
	if !got[1].After(got[0]) {
		t.Errorf("%v is not after %v", got[1], got[0])
	}
}
