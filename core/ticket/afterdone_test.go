package ticket

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The after-done checklist is read only under its own heading, in each of its
// spellings, and never mistaken for — nor mixed into — the definition of done
// or the plan beside it.
func TestParseAfterDoneItemsKeepsToItsOwnHeading(t *testing.T) {
	for _, heading := range []string{"## After done", "## After acceptance", "### Nach der Abnahme", "## AFTER DONE"} {
		t.Run(heading, func(t *testing.T) {
			body := "# t\n\n## Definition of Done\n\n- [ ] criterion\n\n## Plan\n\n- [x] step\n\n" +
				heading + "\n\n- [ ] upload\n- [-] tag\n  proof: handed to the release\n\n## Progress\n\n- [ ] not a checklist item\n"
			got := ParseAfterDoneItems(body)
			if len(got) != 2 || got[0].Text != "upload" || got[1].State != StateSuperseded || got[1].Proof != "handed to the release" {
				t.Fatalf("after-done items = %+v, want upload [ ] and tag [-] with its proof", got)
			}
			if dod := ParseDoDItems(body); len(dod) != 1 || dod[0].Text != "criterion" {
				t.Errorf("definition of done = %+v, want only the criterion", dod)
			}
			if plan := ParsePlanItems(body); len(plan) != 1 || plan[0].Text != "step" {
				t.Errorf("plan = %+v, want only the step", plan)
			}
		})
	}
}

// AddItem on a ticket that has no after-done section creates it, and the item
// lands under it rather than under the definition of done.
func TestAddAfterDoneItemCreatesTheSection(t *testing.T) {
	body := "# t\n\n## Definition of Done\n\n- [ ] criterion\n"
	got, err := AddItem(body, SectionAfterDone, "upload the video")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "## After done\n\n- [ ] upload the video") {
		t.Fatalf("body = %q, want an After done section holding the item", got)
	}
	if items := ParseAfterDoneItems(got); len(items) != 1 {
		t.Errorf("after-done items = %+v, want one", items)
	}
	if dod := ParseDoDItems(got); len(dod) != 1 {
		t.Errorf("definition of done = %+v, want it unchanged", dod)
	}
}

// withAfterDone writes one after-done item in the given state onto a ticket;
// none writes no section at all.
func withAfterDone(t *testing.T, s *Store, id string, st State, none bool) {
	t.Helper()
	if none {
		return
	}
	if _, err := s.Mutate(id, func(tk *Ticket) error {
		body, err := AddItem(tk.Doc().Body(), SectionAfterDone, "upload the artifact")
		if err != nil {
			return err
		}
		if body, err = SetItemState(body, SectionAfterDone, 0, st); err != nil {
			return err
		}
		tk.Doc().SetBody(body)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// Every state an after-done item can be in, and none at all: only a settled
// list — done, superseded, or empty — lets the ticket into the logbook.
func TestLogbookWaitsForTheAfterDoneChecklist(t *testing.T) {
	cases := []struct {
		name   string
		st     State
		none   bool
		refuse bool
	}{
		{"no after-done section", 0, true, false},
		{"open", StateTodo, false, true},
		{"in progress", StateDoing, false, true},
		{"done", StateDone, false, false},
		{"handed off as superseded", StateSuperseded, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, id := syncTestStore(t)
			withAfterDone(t, s, id, c.st, c.none)
			tk, err := s.Load(id)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.Logbook(id, "as-20261214")
			var owes *AfterDoneOpenError
			if c.refuse {
				if !errors.As(err, &owes) {
					t.Fatalf("Logbook = %v, want an AfterDoneOpenError", err)
				}
				if !strings.Contains(err.Error(), "upload the artifact") || !strings.Contains(err.Error(), "--after-done --done") {
					t.Errorf("refusal %q does not name the step and how to tick it", err)
				}
				if _, statErr := os.Stat(tk.Path); statErr != nil {
					t.Errorf("the refused ticket left the board: %v", statErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Logbook = %v, want it filed", err)
			}
		})
	}
}

// A box in a subheading below After done does not hold the move to done, so the
// logbook has to.
func TestLogbookWaitsForABoxInASubheadingBelowAfterDone(t *testing.T) {
	s, id := syncTestStore(t)
	if _, err := s.Mutate(id, func(tk *Ticket) error {
		tk.Doc().SetBody(tk.Doc().Body() + "\n## After done\n### Migration plan\n- [ ] x\n")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var owes *AfterDoneOpenError
	if _, err := s.Logbook(id, "as-20261214"); !errors.As(err, &owes) {
		t.Fatalf("Logbook = %v, want an AfterDoneOpenError", err)
	}
}

// The sweeps that file without a person naming the ticket — a doorway lane,
// logbook --all, a lane cap — leave a ticket with open after-done steps where
// it is, file the rest, and never write to the one they leave behind.
func TestSweepsLeaveTicketsThatStillOweSomething(t *testing.T) {
	t.Run("FileLane", func(t *testing.T) {
		s, ts := trimStore(t, 3)
		withAfterDone(t, s, ts[1].ID, StateTodo, false)
		prepared := map[string]bool{}
		out, kept, err := s.FileLane("done", "as-20261214", "", func(tk *Ticket) error {
			prepared[tk.ID] = true
			return nil
		}, nil)
		if err != nil {
			t.Fatalf("FileLane error = %v, want none: a ticket kept on purpose is no failure", err)
		}
		if len(kept) != 1 || !strings.Contains(kept[0], Handle(ts[1].ID)) {
			t.Fatalf("kept = %v, want it to name %s", kept, Handle(ts[1].ID))
		}
		if len(out) != 2 || out[0].ID != ts[0].ID || out[1].ID != ts[2].ID {
			t.Fatalf("filed %v, want t00 and t02", out)
		}
		if prepared[ts[1].ID] {
			t.Error("prepare (the commit stamp) ran on the ticket that stays on the board")
		}
		if _, statErr := os.Stat(ts[1].Path); statErr != nil {
			t.Errorf("the owing ticket left the board: %v", statErr)
		}
	})
	t.Run("FileLane, step added after the lane was read", func(t *testing.T) {
		s, ts := trimStore(t, 2)
		// prepare runs between the lane read and Logbook: adding the step
		// there is the race a parallel 'dod --after-done --add' makes.
		out, kept, err := s.FileLane("done", "as-20261214", "", func(tk *Ticket) error {
			if tk.ID == ts[0].ID {
				withAfterDone(t, s, tk.ID, StateTodo, false)
			}
			return nil
		}, nil)
		if err != nil {
			t.Fatalf("FileLane error = %v, want none: the late step is a keep, not a failure", err)
		}
		if len(kept) != 1 || !strings.Contains(kept[0], Handle(ts[0].ID)) {
			t.Fatalf("kept = %v, want it to name %s", kept, Handle(ts[0].ID))
		}
		if len(out) != 1 || out[0].ID != ts[1].ID {
			t.Fatalf("filed %v, want only t01", out)
		}
	})
	t.Run("TrimLane", func(t *testing.T) {
		s, ts := trimStore(t, 4)
		// Cap 1, newest t03 kept: t00, t01, t02 overflow; t00 still owes.
		withAfterDone(t, s, ts[0].ID, StateTodo, false)
		out, _, _ := s.TrimLane("done", 1, "as-20261214", ts[3].ID)
		for _, tr := range out {
			if tr.ID == ts[0].ID {
				t.Fatal("the cap filed a ticket that still owes an after-done step")
			}
		}
		if len(out) != 2 {
			t.Errorf("trimmed %d, want the two that owe nothing", len(out))
		}
		if _, statErr := os.Stat(ts[0].Path); statErr != nil {
			t.Errorf("the owing ticket left the board: %v", statErr)
		}
	})
}

// Every spelling of the after-done heading gates the logbook — jaira's own
// "after-done" included — and one that also holds another section's word is
// the after-done section alone.
func TestAfterDoneHeadingSpellingsAllGate(t *testing.T) {
	for _, heading := range []string{"## After done", "## After-done", "## after_done", "## After done steps", "## After-acceptance", "## Nach der Abnahme", "## Nach Abnahme"} {
		t.Run(heading, func(t *testing.T) {
			body := "# t\n\n## Plan\n\n- [x] step\n\n" + heading + "\n\n- [ ] upload\n"
			if got := ParseAfterDoneItems(body); len(got) != 1 {
				t.Fatalf("after-done items = %+v, want the one step", got)
			}
			if plan := ParsePlanItems(body); len(plan) != 1 {
				t.Errorf("plan = %+v, want only its own step", plan)
			}
			if dod := ParseDoDItems(body); len(dod) != 0 {
				t.Errorf("definition of done = %+v, want none", dod)
			}
			if _, err := SetItemState(body, SectionAfterDone, 0, StateDone); err != nil {
				t.Errorf("dod --after-done cannot address the item: %v", err)
			}
		})
	}
}

// A lane cap that leaves an owing ticket on the board says so — as what it
// kept, not as an error: every caller words an error as a failed trim.
func TestTrimLaneNamesWhatItKeeps(t *testing.T) {
	s, ts := trimStore(t, 3)
	withAfterDone(t, s, ts[0].ID, StateTodo, false)
	_, kept, err := s.TrimLane("done", 1, "as-20261214", ts[2].ID)
	if err != nil {
		t.Fatalf("TrimLane error = %v, want none", err)
	}
	if len(kept) != 1 || !strings.Contains(kept[0], Handle(ts[0].ID)) || !strings.Contains(kept[0], "after-done") {
		t.Fatalf("kept = %v, want it to name %s and the step it owes", kept, Handle(ts[0].ID))
	}
}

// A sweep told which tickets to take speaks of those only: a file it cannot
// read is none of them, and one somebody else filed meanwhile has simply left,
// whether the stamp or the move is what finds it gone.
func TestFileLaneForChosenTicketsReportsNothingElse(t *testing.T) {
	s, ts := trimStore(t, 1)
	tk := ts[0]
	if err := os.WriteFile(filepath.Join(s.TicketsDir(), "01ARZ3NDEKTSV4RRFFQ69G5FAV-junk.md"), []byte("junk"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, stampFails := range []bool{true, false} {
		out, kept, err := s.FileLane("done", "as-20261214", "", func(*Ticket) error {
			if _, err := s.Logbook(tk.ID, "other-20261214"); err != nil {
				t.Fatal(err)
			}
			if !stampFails {
				return nil
			}
			_, err := s.Load(tk.ID)
			return err
		}, func(*Ticket) bool { return true })
		var perr *PartialError
		want := []string{Handle(tk.ID) + " is no longer in done"}
		if len(out) != 0 || len(kept) != 0 || !errors.As(err, &perr) || !slices.Equal(perr.Problems, want) {
			t.Errorf("stampFails %v: out %v kept %v err %v; want only %q", stampFails, out, kept, err, want)
		}
		if _, err := s.Restore(filepath.Base(tk.Path)); err != nil {
			t.Fatal(err)
		}
	}
}
