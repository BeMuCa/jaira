package outbox

import "testing"

func TestAnEntryKnowsTheContentsItSuperseded(t *testing.T) {
	b := &Box{Dir: t.TempDir()}
	queue := func(op Op, content string) Entry {
		t.Helper()
		if err := b.Queue("id", op, []byte(content), "lease", "ada"); err != nil {
			t.Fatal(err)
		}
		e, _ := b.Pending("id")
		return e
	}
	queue(OpWrite, "one\n")
	queue(OpWrite, "two\n")
	e := queue(OpWrite, "two\n")
	for state, want := range map[string]bool{"one\r\n": true, "two\n": true, "three\n": false} {
		if got := e.Continues([]byte(state)); got != want {
			t.Errorf("Continues(%q) = %v", state, got)
		}
	}
	queue(OpDelete, "")
	if e := queue(OpWrite, "three\n"); e.Continues([]byte("one\n")) {
		t.Error("carried over a delete")
	}
	e = queue(OpWrite, "four\n")
	if err := b.Replace(e, []byte("merged\n"), "sha", "ada"); err != nil {
		t.Fatal(err)
	}
	if e, _ := b.Pending("id"); e.Continues([]byte("three\n")) {
		t.Error("kept over Replace")
	}
	seen := queue(OpWrite, "five\n")
	queue(OpWrite, "six\n")
	sha := "next"
	if err := b.settle(seen, &sha); err != nil {
		t.Fatal(err)
	}
	if e, _ := b.Pending("id"); e.Continues([]byte("five\n")) {
		t.Error("kept over settle")
	}
}

// An entry changed since it was read is left alone and the step does not run;
// one still as read is replaced, or dropped where there is nothing to send.
func TestExchangeChangesOnlyTheEntryThatWasRead(t *testing.T) {
	b := &Box{Dir: t.TempDir()}
	queue := func(content string) Entry {
		t.Helper()
		if err := b.Queue("id", OpWrite, []byte(content), "lease", "ada"); err != nil {
			t.Fatal(err)
		}
		e, _ := b.Pending("id")
		return e
	}
	exchange := func(seen Entry, content []byte) bool {
		t.Helper()
		ran := false
		ok, err := b.Exchange(seen, content, "sha", func(change func() error) error {
			ran = true
			return change()
		})
		if err != nil || ran != ok {
			t.Fatalf("Exchange = %v, %v; ran %v", ok, err, ran)
		}
		return ok
	}
	old := queue("one\n")
	now := queue("two\n")
	if exchange(old, []byte("merged\n")) {
		t.Fatal("a newer entry was exchanged")
	}
	if !exchange(now, []byte("merged\n")) {
		t.Fatal("the entry as read was not exchanged")
	}
	e, ok := b.Pending("id")
	if !ok || e.Content != "merged\n" || e.Lease != "sha" || !e.Merged {
		t.Fatalf("got %+v", e)
	}
	if !exchange(e, nil) {
		t.Fatal("not dropped")
	}
	if _, ok := b.Pending("id"); ok {
		t.Fatal("the entry stayed")
	}
	if exchange(e, nil) {
		t.Fatal("a gone entry was exchanged")
	}
}
