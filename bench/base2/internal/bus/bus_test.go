package bus

import (
	"slices"
	"testing"

	"toolshed/internal/journal"
)

func TestPublish(t *testing.T) {
	b := New()
	var got []string
	note := func(name string) Handler {
		return func(ev journal.Event) { got = append(got, name+" "+ev.Type) }
	}
	b.Subscribe("*", note("all"))
	b.Subscribe("item.*", note("items"))
	b.Subscribe(journal.LoanLent, note("lent"))
	for _, eventType := range []string{journal.ItemAdded, journal.LoanLent, journal.LoanReturned} {
		b.Publish(journal.Event{Type: eventType})
	}
	want := []string{"all item.added", "items item.added", "all loan.lent", "lent loan.lent", "all loan.returned"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestMatchNeedsTheWholeGroup(t *testing.T) {
	if Match("item.*", "items.added") || Match("item", "item.added") || Match("", "item.added") {
		t.Error("a pattern matched too much")
	}
}
