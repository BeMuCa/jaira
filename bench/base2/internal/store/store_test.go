package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"toolshed/internal/journal"
	"toolshed/internal/model"
	"toolshed/internal/store"
	"toolshed/internal/testlib"
)

func stocked(t *testing.T) *testlib.Library {
	t.Helper()
	lib := testlib.New(t, "2026-03-02T09:00:00Z")
	lib.Item(t, model.Item{Name: "Ladder 10", Category: "Ladders", DailyFeeCents: 200, Tags: []string{"indoor"}})
	lib.Item(t, model.Item{Name: "Ladder 2", Category: "Ladders", DailyFeeCents: 100, Copies: 2})
	lib.Item(t, model.Item{Name: "Circular saw", Category: "Power tools", DailyFeeCents: 200, Notes: "with guide rail"})
	lib.Item(t, model.Item{Name: "Broken saw", Category: "Power tools"})
	if _, err := lib.Desk.RetireItem("I-0004"); err != nil {
		t.Fatal(err)
	}
	lib.Member(t, "Ada", model.TierPlus)
	lib.Member(t, "Bela", model.TierBasic)
	lib.Lend(t, "I-0001", "M-0002")
	lib.Lend(t, "I-0002", "M-0001")
	return lib
}

func TestItemQueries(t *testing.T) {
	lib := stocked(t)
	yes, no := true, false
	for _, tt := range []struct {
		name string
		q    store.ItemQuery
		want string
	}{
		{"all", store.ItemQuery{}, "I-0001 I-0002 I-0003 I-0004"},
		{"active", store.ItemQuery{Retired: &no}, "I-0001 I-0002 I-0003"},
		{"retired", store.ItemQuery{Retired: &yes}, "I-0004"},
		{"by name", store.ItemQuery{Sort: "name"}, "I-0004 I-0003 I-0002 I-0001"},
		{"by fee, equal fees by ID", store.ItemQuery{Sort: "-fee"}, "I-0001 I-0003 I-0002 I-0004"},
		{"available", store.ItemQuery{Available: &yes}, "I-0002 I-0003"},
		{"not available", store.ItemQuery{Available: &no}, "I-0001 I-0004"},
		{"category", store.ItemQuery{Category: "power TOOLS"}, "I-0003 I-0004"},
		{"tag", store.ItemQuery{Tag: "Indoor"}, "I-0001"},
		{"search in the notes", store.ItemQuery{Search: "rail saw"}, "I-0003"},
		{"window", store.ItemQuery{Window: store.Window{Offset: 1, Limit: 2}}, "I-0002 I-0003"},
		{"after", store.ItemQuery{Sort: "-fee", Window: store.Window{After: "I-0003"}}, "I-0002 I-0004"},
		{"after a row that is filtered out", store.ItemQuery{Retired: &yes, Window: store.Window{After: "I-0002"}}, "I-0004"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			page, err := lib.Store.Items(tt.q)
			if err != nil {
				t.Fatal(err)
			}
			var ids []string
			for _, row := range page.Rows {
				ids = append(ids, row.ID)
			}
			if got := strings.Join(ids, " "); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
	if _, err := lib.Store.Items(store.ItemQuery{Sort: "color"}); !errors.Is(err, store.ErrBadSort) {
		t.Errorf("bad sort: %v", err)
	}
	if _, err := lib.Store.Items(store.ItemQuery{Window: store.Window{After: "I-0099"}}); !errors.Is(err, store.ErrBadCursor) {
		t.Errorf("bad position: %v", err)
	}
}

func TestPageKnowsWhetherMoreFollows(t *testing.T) {
	lib := stocked(t)
	page, _ := lib.Store.Items(store.ItemQuery{Window: store.Window{Limit: 3}})
	if !page.More || page.Total != 4 || len(page.Rows) != 3 {
		t.Errorf("first page: %+v", page)
	}
	page, _ = lib.Store.Items(store.ItemQuery{Window: store.Window{Limit: 3, After: "I-0003"}})
	if page.More || page.Total != 4 || len(page.Rows) != 1 {
		t.Errorf("last page: %+v", page)
	}
}

func TestMemberAndLoanQueries(t *testing.T) {
	lib := stocked(t)
	today := model.Date{Year: 2026, Month: 3, Day: 12} // the basic loan is overdue
	members, err := lib.Store.Members(store.MemberQuery{Sort: "-name", Today: today})
	if err != nil || len(members.Rows) != 2 {
		t.Fatalf("members: %+v, %v", members, err)
	}
	if m := members.Rows[0]; m.Name != "Bela" || m.OpenLoans != 1 || m.OverdueLoans != 1 {
		t.Errorf("Bela: %+v", m)
	}
	if m := members.Rows[1]; m.Name != "Ada" || m.OpenLoans != 1 || m.OverdueLoans != 0 {
		t.Errorf("Ada: %+v", m)
	}
	for _, tt := range []struct {
		q    store.LoanQuery
		want []string
	}{
		{store.LoanQuery{Status: model.LoanOpen}, []string{"L-00001", "L-00002"}},
		{store.LoanQuery{Status: model.LoanOverdue}, []string{"L-00001"}},
		{store.LoanQuery{Status: model.LoanReturned}, nil},
		{store.LoanQuery{Item: "I-0002"}, []string{"L-00002"}},
		{store.LoanQuery{Member: "M-0002", Sort: "due"}, []string{"L-00001"}},
		{store.LoanQuery{Sort: "-due"}, []string{"L-00002", "L-00001"}},
	} {
		tt.q.Today = today
		page, err := lib.Store.Loans(tt.q)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, l := range page.Rows {
			ids = append(ids, l.ID)
		}
		if !slices.Equal(ids, tt.want) {
			t.Errorf("%+v: got %v", tt.q, ids)
		}
	}
}

// state returns everything the queries can see.
func state(t *testing.T, st *store.Store) []any {
	t.Helper()
	items, err := st.Items(store.ItemQuery{})
	if err != nil {
		t.Fatal(err)
	}
	members, _ := st.Members(store.MemberQuery{})
	loans, _ := st.Loans(store.LoanQuery{})
	log, _ := st.Log(store.LogQuery{})
	return []any{items, members, loans, log, st.Seq(), st.NextItemID(), st.NextMemberID(), st.NextLoanID()}
}

func TestStateSurvivesReopenAndCompact(t *testing.T) {
	lib := stocked(t)
	if _, err := lib.Desk.Return("L-00002"); err != nil {
		t.Fatal(err)
	}
	before := state(t, lib.Store)
	lib.Reopen(t)
	if after := state(t, lib.Store); !reflect.DeepEqual(before, after) {
		t.Errorf("after reopen\n%+v\nwant\n%+v", after, before)
	}
	if err := lib.Store.Compact(lib.Clock.Now()); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(lib.Dir, journal.FileName)); err != nil || info.Size() != 0 {
		t.Errorf("the journal is not empty: %v, %v", info.Size(), err)
	}
	lib.Reopen(t)
	if after := state(t, lib.Store); !reflect.DeepEqual(before, after) {
		t.Errorf("after compact\n%+v\nwant\n%+v", after, before)
	}
	seq := lib.Store.Seq()
	lib.Item(t, model.Item{Name: "New"})
	lib.Reopen(t)
	if got := lib.Store.Seq(); got != seq+1 {
		t.Errorf("Seq = %d, want %d", got, seq+1)
	}
}

func TestOpenRefusesWhatItDoesNotUnderstand(t *testing.T) {
	for name, line := range map[string]string{
		"unknown type":   `{"seq":1,"at":"2026-03-02T09:00:00Z","type":"item.painted","data":{"id":"I-0001"}}`,
		"unknown record": `{"seq":1,"at":"2026-03-02T09:00:00Z","type":"item.retired","data":{"id":"I-0001"}}`,
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, journal.FileName), []byte(line+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Open(dir, func(string) {}); err == nil || !strings.Contains(err.Error(), "line 1") {
			t.Errorf("%s: got %v", name, err)
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, store.SnapshotFile), []byte(`{"version":9}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Open(dir, func(string) {}); err == nil || !strings.Contains(err.Error(), "version 9") {
		t.Errorf("snapshot of the future: %v", err)
	}
}

func TestVerify(t *testing.T) {
	lib := stocked(t)
	if found := lib.Store.Verify(); len(found) != 0 {
		t.Errorf("a sound library has problems: %q", found)
	}
	lent := testlib.Time(t, "2026-03-02T09:00:00Z")
	loan := model.Loan{ID: "L-00009", ItemID: "I-0001", MemberID: "M-0099", LentAt: lent, DueOn: model.Date{Year: 2026, Month: 3, Day: 9}}
	if _, err := lib.Store.Append(lent, journal.CommandLine, journal.LoanLent, loan); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"L-00009: member M-0099 does not exist",
		"I-0001: 2 copies are lent, but there are only 1",
	}
	if found := lib.Store.Verify(); !slices.Equal(found, want) {
		t.Errorf("found %q", found)
	}
}

// damaged opens a data directory with the given snapshot and journal.
func damaged(t *testing.T, snapshot, events string) []string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{store.SnapshotFile: snapshot, journal.FileName: events} {
		if text == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	st, err := store.Open(dir, func(msg string) { t.Error(msg) })
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	return st.Verify()
}

func TestVerifyComparesEverythingWithEverything(t *testing.T) {
	const (
		saw  = `{"id":"I-0001","name":"Saw","tags":[],"copies":2,"added_at":"2026-03-02T09:00:00Z"}`
		ada  = `{"id":"M-0001","name":"Ada","tier":"basic"}`
		loan = `{"id":"L-00001","item_id":"I-0001","member_id":"M-0001","lent_at":"2026-03-02T09:00:00Z","due_on":"2026-03-09"`
	)
	snap := func(items, members, loans, log string) string {
		return `{"version":2,"seq":5,"items":[` + items + `],"members":[` + members + `],"loans":[` + loans + `],"log":[` + log + `]}`
	}
	for _, tt := range []struct {
		name, snapshot, events, want string
	}{
		{"sound", snap(saw, ada, loan+`}`, ""), "", ""},
		{"no item", snap("", ada, loan+`}`, ""), "", "L-00001: item I-0001 does not exist"},
		{"fee of an open loan", snap(saw, ada, loan+`,"fee_cents":250}`, ""), "", "L-00001: has a fee of 2.50, but was not returned"},
		{"loan of a former member", snap(saw, `{"id":"M-0001","name":"former member","tier":"basic","forgotten":true}`, loan+`}`, ""), "",
			"L-00001: is open, but member M-0001 is forgotten"},
		{"strange ID", snap(saw, ada+`,{"id":"Bela","name":"Bela","tier":"basic"}`, "", ""), "", "Bela: is not an ID like M-1"},
		{"same email", snap("", `{"id":"M-0001","name":"Ada","tier":"basic","email":"a@example.org"},{"id":"M-0002","name":"Eve","tier":"basic","email":"a@example.org"}`, "", ""), "",
			"M-0002: has the same email as M-0001"},
		{"missing events", snap(saw, ada, "", ""), `{"seq":8,"at":"2026-03-02T09:00:00Z","by":"cli","type":"member.blocked","data":{"id":"M-0001"}}`,
			"journal: begins with event 8, but the snapshot ends with event 5"},
		{"log with another value", snap(saw, ada, "", `{"seq":3,"type":"item.edited","item_id":"I-0001","changes":{"copies":7}}`), "",
			"I-0001: copies is 2, but the log says 7"},
		{"log with a return", snap(saw, ada, loan+`}`, `{"seq":3,"type":"loan.returned","loan_id":"L-00001","changes":{}}`), "",
			"L-00001: is open, but the log has 1 returns"},
		{"log of nothing", snap(saw, ada, "", `{"seq":3,"type":"item.added","item_id":"I-0009","changes":{}}`), "",
			`log: event 3 is about "I-0009", which does not exist`},
		{"log of the future", snap(saw, ada, "", `{"seq":9,"type":"item.added","item_id":"I-0001","changes":{}}`), "",
			"log: has event 9, but the last event is 5"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := strings.Join(damaged(t, tt.snapshot, tt.events), "\n"); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestPublicMemberListCannotBeUsedToGuess(t *testing.T) {
	lib := testlib.New(t, "2026-03-02T09:00:00Z")
	if _, err := lib.Desk.AddMember(model.Member{Name: "Ada Brandt", Email: "ada@example.org", Phone: "030 1"}); err != nil {
		t.Fatal(err)
	}
	for search, want := range map[string]int{"": 1, "ada b": 1, "m-0001": 1, "brandt": 0, "example.org": 0, "030": 0} {
		page, err := lib.Store.Members(store.MemberQuery{Search: search, Public: true})
		if err != nil || len(page.Rows) != want {
			t.Errorf("%q: %+v, %v", search, page.Rows, err)
		}
	}
}
