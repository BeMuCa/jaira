package report_test

import (
	"encoding/json"
	"strings"
	"testing"

	"toolshed/internal/model"
	"toolshed/internal/report"
	"toolshed/internal/testlib"
)

// season is a library with two returned loans in March and April, one overdue
// loan and one that is in time, seen on 20 April.
func season(t *testing.T) (*testlib.Library, *report.Reporter) {
	t.Helper()
	lib := testlib.New(t, "2026-03-02T09:00:00Z")
	saw := lib.Item(t, model.Item{Name: "Saw", Category: "Wood", DailyFeeCents: 100, Copies: 2})
	lib.Item(t, model.Item{Name: "Projector", Category: "Events", DailyFeeCents: 850})
	drill := lib.Item(t, model.Item{Name: "Drill", DailyFeeCents: 300})
	old := lib.Item(t, model.Item{Name: "Old"})
	ada := lib.Member(t, "Ada", model.TierBasic)
	bela := lib.Member(t, "Bela", model.TierPlus)
	at := func(s string) { lib.Clock.Set(testlib.Time(t, s)) }

	first := lib.Lend(t, saw, ada)
	at("2026-03-06T09:00:00Z")
	lib.Desk.Return(first)
	at("2026-04-08T09:00:00Z")
	second := lib.Lend(t, drill, bela)
	lib.Lend(t, saw, ada)
	at("2026-04-10T09:00:00Z")
	lib.Desk.Return(second)
	lib.Lend(t, saw, bela)
	lib.Desk.RetireItem(old)
	at("2026-04-20T09:00:00Z")
	return lib, report.New(lib.Store, lib.Cfg.Location(), lib.Desk.Today())
}

func period(t *testing.T, from, to string) report.Period {
	t.Helper()
	p, err := report.ParsePeriod(from, to)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestOverdue(t *testing.T) {
	_, reports := season(t)
	rep := reports.Overdue()
	if len(rep.Loans) != 1 {
		t.Fatalf("overdue: %+v", rep.Loans)
	}
	l := rep.Loans[0]
	if l.LoanID != "L-00003" || l.MemberName != "Ada" || l.DueOn.String() != "2026-04-15" || l.DaysLate != 5 || l.FeeSoFarCents == 0 {
		t.Errorf("got %+v", l)
	}
}

func TestRevenue(t *testing.T) {
	_, reports := season(t)
	rep := reports.Revenue(report.Period{})
	if len(rep.Months) != 2 || rep.Returns != 2 || rep.FeeCents != 400+600 || rep.OpenLoans != 2 {
		t.Fatalf("got %+v", rep)
	}
	if m := rep.Months[1]; m.Month != "2026-04" || m.Returns != 1 || m.FeeCents != 600 {
		t.Errorf("April: %+v", m)
	}
	rep = reports.Revenue(period(t, "2026-04-01", "2026-04-30"))
	if len(rep.Months) != 1 || rep.FeeCents != 600 {
		t.Errorf("only April: %+v", rep)
	}
}

func TestUsage(t *testing.T) {
	_, reports := season(t)
	rep, err := reports.Usage(report.Period{})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, it := range rep.Items {
		names = append(names, it.Name)
	}
	if got := strings.Join(names, " "); got != "Saw Drill Projector" {
		t.Errorf("order: %s", got)
	}
	if saw := rep.Items[0]; saw.Lent != 3 || saw.DaysOut != 4+12+10 || saw.LastLentOn.String() != "2026-04-10" {
		t.Errorf("Saw: %+v", saw)
	}
	rep, err = reports.Usage(period(t, "2026-03-01", "2026-03-31"))
	if err != nil || rep.Items[0].Lent != 1 || rep.Items[1].Lent != 0 {
		t.Errorf("March: %+v, %v", rep, err)
	}
}

func TestParsePeriod(t *testing.T) {
	for _, bad := range [][2]string{{"yesterday", ""}, {"", "2026-13-01"}, {"2026-04-02", "2026-04-01"}} {
		if _, err := report.ParsePeriod(bad[0], bad[1]); err == nil {
			t.Errorf("%v was accepted", bad)
		}
	}
}

func TestFormats(t *testing.T) {
	_, reports := season(t)
	rep := reports.Revenue(report.Period{})
	write := func(f report.Format) string {
		var b strings.Builder
		if err := report.Write(&b, f, rep); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	if got, want := write(report.CSV), "month,returns,fees\n2026-03,1,4.00\n2026-04,1,6.00\n"; got != want {
		t.Errorf("CSV:\n%s", got)
	}
	if got := write(report.Table); !strings.Contains(got, "2026-04        1  6.00\n") || !strings.Contains(got, "Total: 2 returns, fees 10.00") {
		t.Errorf("table:\n%s", got)
	}
	var back report.Revenue
	if err := json.Unmarshal([]byte(write(report.JSON)), &back); err != nil || back.FeeCents != 1000 {
		t.Errorf("JSON: %+v, %v", back, err)
	}
	if _, err := report.ParseFormat("pdf"); err == nil {
		t.Error("pdf was accepted")
	}
}
