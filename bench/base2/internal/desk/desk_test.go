package desk_test

import (
	"errors"
	"maps"
	"slices"
	"sync"
	"testing"
	"time"

	"toolshed/internal/desk"
	"toolshed/internal/i18n"
	"toolshed/internal/journal"
	"toolshed/internal/model"
	"toolshed/internal/testlib"
)

const monday = "2026-03-02T10:00:00+01:00"

// wantCode checks that err is an answer of the desk with the given code.
func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var answer *desk.Error
	if !errors.As(err, &answer) {
		t.Errorf("got %v, want the code %s", err, code)
	} else if answer.Code != code {
		t.Errorf("got the code %s (%v), want %s", answer.Code, err, code)
	}
}

func TestLendUsesTheTier(t *testing.T) {
	lib := testlib.New(t, monday)
	saw := lib.Item(t, model.Item{Name: "Saw", Copies: 3})
	for tier, due := range map[model.Tier]string{
		model.TierBasic: "2026-03-09", model.TierPlus: "2026-03-16", model.TierStaff: "2026-03-30",
	} {
		l, err := lib.Desk.Lend(saw, lib.Member(t, "Member "+string(tier), tier))
		if err != nil {
			t.Fatal(err)
		}
		if l.DueOn.String() != due || l.Status != model.LoanOpen || l.ItemName != "Saw" {
			t.Errorf("%s: %+v, want due %s", tier, l, due)
		}
	}
	if it, _ := lib.Store.Item(saw); it.Available != 0 || it.Out != 3 {
		t.Errorf("after three loans: %+v", it)
	}
}

func TestDueDayMovesToAnOpenDay(t *testing.T) {
	lib := testlib.NewWith(t, monday, `{"open_days": ["mon", "thu"], "closed_dates": ["2026-03-09"]}`)
	id := lib.Lend(t, lib.Item(t, model.Item{Name: "Saw"}), lib.Member(t, "Ada", model.TierBasic))
	if l, _ := lib.Store.Loan(id, lib.Desk.Today()); l.DueOn.String() != "2026-03-12" {
		t.Errorf("due on %s, want the Thursday after", l.DueOn)
	}
	l, err := lib.Desk.Renew(id)
	if err != nil || l.DueOn.String() != "2026-03-19" || l.Renewals != 1 {
		t.Errorf("renewed: %+v, %v", l, err)
	}
}

func TestLendRefusals(t *testing.T) {
	lib := testlib.New(t, monday)
	ada := lib.Member(t, "Ada", model.TierBasic)
	bela := lib.Member(t, "Bela", model.TierBasic)
	saw := lib.Item(t, model.Item{Name: "Saw"})
	nail := lib.Item(t, model.Item{Name: "Nail", Copies: 99})

	_, err := lib.Desk.Lend(saw, "M-0099")
	wantCode(t, err, desk.CodeNotFound)
	_, err = lib.Desk.Lend("I-0099", ada)
	wantCode(t, err, desk.CodeNotFound)

	lib.Lend(t, saw, ada)
	_, err = lib.Desk.Lend(saw, bela)
	wantCode(t, err, desk.CodeNoCopyLeft)

	lib.Lend(t, nail, ada)
	lib.Lend(t, nail, ada)
	_, err = lib.Desk.Lend(nail, ada)
	wantCode(t, err, desk.CodeLoanLimit)

	if _, err := lib.Desk.Block(bela); err != nil {
		t.Fatal(err)
	}
	_, err = lib.Desk.Lend(nail, bela)
	wantCode(t, err, desk.CodeMemberBlocked)
	if _, err := lib.Desk.Unblock(bela); err != nil {
		t.Fatal(err)
	}
	lib.Lend(t, nail, bela)

	if _, err := lib.Desk.RetireItem(nail); err != nil {
		t.Fatal(err)
	}
	_, err = lib.Desk.Lend(nail, bela)
	wantCode(t, err, desk.CodeItemRetired)

	lib.Clock.Set(testlib.Time(t, "2026-03-10T08:00:00+01:00"))
	_, err = lib.Desk.Lend(nail, bela)
	wantCode(t, err, desk.CodeMemberOverdue)
}

func TestReturnSettlesTheFee(t *testing.T) {
	lib := testlib.New(t, monday)
	ada := lib.Member(t, "Ada", model.TierBasic)
	saw := lib.Item(t, model.Item{Name: "Saw", DailyFeeCents: 125, DepositCents: 5000})
	id := lib.Lend(t, saw, ada)
	if _, err := lib.Desk.Block(ada); err != nil {
		t.Fatal(err)
	}
	lib.Clock.Set(testlib.Time(t, "2026-03-11T18:00:00+01:00"))
	l, err := lib.Desk.Return(id)
	if err != nil {
		t.Fatalf("a blocked member must be able to return: %v", err)
	}
	if l.FeeCents != 1250 || l.Status != model.LoanReturned {
		t.Errorf("returned: %+v", l)
	}
	if it, _ := lib.Store.Item(saw); it.Available != 1 {
		t.Errorf("available: %d", it.Available)
	}
	_, err = lib.Desk.Return(id)
	wantCode(t, err, desk.CodeAlreadyReturned)
	_, err = lib.Desk.Return("L-00099")
	wantCode(t, err, desk.CodeNotFound)
}

func TestRenewRefusals(t *testing.T) {
	lib := testlib.New(t, monday)
	ada := lib.Member(t, "Ada", model.TierBasic)
	saw := lib.Item(t, model.Item{Name: "Saw", Copies: 3})
	first := lib.Lend(t, saw, ada)
	second := lib.Lend(t, saw, ada)
	for _, due := range []string{"2026-03-16", "2026-03-23"} {
		if l, err := lib.Desk.Renew(first); err != nil || l.DueOn.String() != due {
			t.Fatalf("got %+v, %v, want due %s", l, err, due)
		}
	}
	_, err := lib.Desk.Renew(first)
	wantCode(t, err, desk.CodeRenewalLimit)

	lib.Desk.Block(ada)
	_, err = lib.Desk.Renew(second)
	wantCode(t, err, desk.CodeMemberBlocked)
	lib.Desk.Unblock(ada)

	lib.Clock.Set(testlib.Time(t, "2026-03-10T08:00:00+01:00"))
	_, err = lib.Desk.Renew(second)
	wantCode(t, err, desk.CodeLoanOverdue)
	if _, err := lib.Desk.Return(second); err != nil {
		t.Fatal(err)
	}
	_, err = lib.Desk.Renew(second)
	wantCode(t, err, desk.CodeAlreadyReturned)
	lib.Desk.RetireItem(saw)
	_, err = lib.Desk.Renew(first)
	wantCode(t, err, desk.CodeItemRetired)
}

func TestEditItem(t *testing.T) {
	lib := testlib.New(t, monday)
	saw := lib.Item(t, model.Item{Name: "Saw", Copies: 2, Tags: []string{"wood"}})
	ada := lib.Member(t, "Ada", model.TierPlus)
	lib.Lend(t, saw, ada)
	lib.Lend(t, saw, ada)

	name, fee, one, none := " Fret saw ", int64(75), 1, 0
	it, err := lib.Desk.EditItem(saw, desk.ItemChange{Name: &name, DailyFeeCents: &fee})
	if err != nil || it.Name != "Fret saw" || it.DailyFeeCents != 75 || it.Copies != 2 || len(it.Tags) != 1 {
		t.Errorf("edited: %+v, %v", it, err)
	}
	seq := lib.Store.Seq()
	if _, err := lib.Desk.EditItem(saw, desk.ItemChange{Name: &name}); err != nil || lib.Store.Seq() != seq {
		t.Errorf("an edit without a change wrote an event: %v", err)
	}
	_, err = lib.Desk.EditItem(saw, desk.ItemChange{Copies: &one})
	wantCode(t, err, desk.CodeCopiesInUse)
	_, err = lib.Desk.EditItem(saw, desk.ItemChange{Copies: &none})
	wantCode(t, err, desk.CodeInvalid)
	_, err = lib.Desk.EditItem("I-0099", desk.ItemChange{Name: &name})
	wantCode(t, err, desk.CodeNotFound)
}

func TestEmailBelongsToOneMember(t *testing.T) {
	lib := testlib.New(t, monday)
	if _, err := lib.Desk.AddMember(model.Member{Name: "Ada", Email: "ada@example.org"}); err != nil {
		t.Fatal(err)
	}
	_, err := lib.Desk.AddMember(model.Member{Name: "Other", Email: "ADA@example.org"})
	wantCode(t, err, desk.CodeEmailTaken)
	lib.Member(t, "No email", model.TierBasic)
	lib.Member(t, "No email either", model.TierBasic)
}

func TestEveryChangeIsPublishedOnce(t *testing.T) {
	lib := testlib.New(t, monday)
	var seen []string
	lib.Bus.Subscribe("*", func(ev journal.Event) { seen = append(seen, ev.Type) })
	saw := lib.Item(t, model.Item{Name: "Saw"})
	ada := lib.Member(t, "Ada", model.TierBasic)
	loan := lib.Lend(t, saw, ada)
	lib.Desk.Lend(saw, ada)
	lib.Desk.Renew(loan)
	lib.Desk.Return(loan)
	lib.Desk.Block(ada)
	lib.Desk.Block(ada)
	want := []string{journal.ItemAdded, journal.MemberAdded, journal.LoanLent, journal.LoanRenewed, journal.LoanReturned, journal.MemberBlocked}
	if len(seen) != len(want) {
		t.Fatalf("published %q", seen)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Errorf("event %d is %s, want %s", i, seen[i], want[i])
		}
	}
}

func TestEventsSayWhoDidIt(t *testing.T) {
	lib := testlib.New(t, monday)
	var by []string
	lib.Bus.Subscribe("*", func(ev journal.Event) { by = append(by, ev.By) })
	board, front := lib.Desk.As("board"), lib.Desk.As("front desk")
	saw, err := board.AddItem(model.Item{Name: "Saw", Copies: 1})
	if err != nil {
		t.Fatal(err)
	}
	ada, err := front.AddMember(model.Member{Name: "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := front.Lend(saw.ID, ada.ID); err != nil {
		t.Fatal(err)
	}
	lib.Clock.Set(testlib.Time(t, "2026-03-10T10:00:00+01:00"))
	if _, err := lib.Desk.RemindOverdue(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"board", "front desk", "front desk", journal.System}; !slices.Equal(by, want) {
		t.Errorf("made by %q, want %q", by, want)
	}
}

func TestCatalogueDescribesTheEvents(t *testing.T) {
	lib := testlib.New(t, monday)
	seen := map[string]journal.Event{}
	lib.Bus.Subscribe("*", func(ev journal.Event) { seen[ev.Type] = ev })
	ada := lib.Member(t, "Ada", model.TierBasic)
	saw := lib.Item(t, model.Item{Name: "Saw"})
	loan := lib.Lend(t, saw, ada)
	name := "Rip saw"
	for _, step := range []func() error{
		func() error { _, err := lib.Desk.EditItem(saw, desk.ItemChange{Name: &name}); return err },
		func() error { _, err := lib.Desk.Renew(loan); return err },
		func() error { lib.Clock.Advance(20 * 24 * time.Hour); _, err := lib.Desk.RemindOverdue(); return err },
		func() error { _, err := lib.Desk.Return(loan); return err },
		func() error { _, err := lib.Desk.RetireItem(saw); return err },
		func() error { _, err := lib.Desk.Block(ada); return err },
		func() error { _, err := lib.Desk.Unblock(ada); return err },
		func() error { _, err := lib.Desk.Forget(ada); return err },
	} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	for _, info := range journal.Catalogue {
		ev, ok := seen[info.Type]
		if !ok {
			t.Errorf("%s never happened", info.Type)
			continue
		}
		data := map[string]any{}
		if err := ev.Decode(&data); err != nil {
			t.Fatal(err)
		}
		got, want := slices.Sorted(maps.Keys(data)), slices.Sorted(slices.Values(info.Data))
		if !slices.Equal(got, want) {
			t.Errorf("%s has the data %q, the catalogue says %q", info.Type, got, want)
		}
	}
}

func TestForget(t *testing.T) {
	lib := testlib.New(t, monday)
	saw := lib.Item(t, model.Item{Name: "Saw"})
	ada, err := lib.Desk.AddMember(model.Member{Name: "Ada Brandt", Email: "ada@example.org", Phone: "030 1"})
	if err != nil {
		t.Fatal(err)
	}
	loan := lib.Lend(t, saw, ada.ID)
	_, err = lib.Desk.Forget(ada.ID)
	wantCode(t, err, desk.CodeOpenLoans)
	if m, _ := lib.Store.Member(ada.ID, lib.Desk.Today()); m.Name != "Ada Brandt" {
		t.Errorf("a refusal changed the member: %+v", m)
	}
	if _, err := lib.Desk.Return(loan); err != nil {
		t.Fatal(err)
	}
	m, err := lib.Desk.Forget(ada.ID)
	if err != nil || !m.Forgotten || m.Name != model.FormerMember || m.Email != "" || m.Phone != "" {
		t.Errorf("forgotten: %+v, %v", m, err)
	}
	for name, change := range map[string]func() error{
		"forget":  func() error { _, err := lib.Desk.Forget(ada.ID); return err },
		"block":   func() error { _, err := lib.Desk.Block(ada.ID); return err },
		"unblock": func() error { _, err := lib.Desk.Unblock(ada.ID); return err },
		"lend":    func() error { _, err := lib.Desk.Lend(saw, ada.ID); return err },
	} {
		t.Run(name, func(t *testing.T) { wantCode(t, change(), desk.CodeMemberForgotten) })
	}
	_, err = lib.Desk.Forget("M-0099")
	wantCode(t, err, desk.CodeNotFound)
	again, err := lib.Desk.AddMember(model.Member{Name: "Ada Brandt", Email: "ada@example.org"})
	if err != nil || again.ID == ada.ID {
		t.Errorf("the address of a former member can be used again: %+v, %v", again, err)
	}
}

func TestRefusalsHaveATextInEveryLanguage(t *testing.T) {
	lib := testlib.New(t, monday)
	_, err := lib.Desk.Lend("I-0099", lib.Member(t, "Ada", model.TierBasic))
	var answer *desk.Error
	if !errors.As(err, &answer) {
		t.Fatal(err)
	}
	if got := answer.In(i18n.English); got != answer.Message || got != `no item "I-0099"` {
		t.Errorf("English: %s", got)
	}
	if got := answer.In(i18n.German); got != `es gibt keinen Gegenstand "I-0099"` {
		t.Errorf("German: %s", got)
	}
}

func TestRemindOverdueOncePerDay(t *testing.T) {
	lib := testlib.New(t, monday)
	saw := lib.Item(t, model.Item{Name: "Saw", Copies: 5})
	for _, name := range []string{"Ada", "Bela"} {
		lib.Lend(t, saw, lib.Member(t, name, model.TierBasic))
	}
	lib.Lend(t, saw, lib.Member(t, "Carla", model.TierPlus))
	remind := func(want int) {
		t.Helper()
		if n, err := lib.Desk.RemindOverdue(); err != nil || n != want {
			t.Errorf("%s: %d reminders, %v, want %d", lib.Desk.Today(), n, err, want)
		}
	}
	lib.Clock.Set(testlib.Time(t, "2026-03-09T09:00:00+01:00"))
	remind(0)
	lib.Clock.Advance(24 * time.Hour)
	remind(2)
	remind(0)
	lib.Reopen(t)
	remind(0)
	lib.Desk.Return("L-00001")
	lib.Clock.Advance(24 * time.Hour)
	remind(1)
}

func TestLastCopyGoesToOnePerson(t *testing.T) {
	lib := testlib.New(t, monday)
	saw := lib.Item(t, model.Item{Name: "Saw"})
	var members []string
	for range 8 {
		members = append(members, lib.Member(t, "Member", model.TierBasic))
	}
	var wg sync.WaitGroup
	results := make(chan error, len(members))
	for _, id := range members {
		wg.Go(func() {
			_, err := lib.Desk.Lend(saw, id)
			results <- err
		})
	}
	wg.Wait()
	close(results)
	lent := 0
	for err := range results {
		if err == nil {
			lent++
			continue
		}
		wantCode(t, err, desk.CodeNoCopyLeft)
	}
	if lent != 1 {
		t.Errorf("the only copy was lent %d times", lent)
	}
}
