package store_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"toolshed/internal/desk"
	"toolshed/internal/store"
)

// lines writes log entries in a short form for comparing.
func lines(t *testing.T, st *store.Store, q store.LogQuery) []string {
	t.Helper()
	page, err := st.Log(q)
	if err != nil {
		t.Fatal(err)
	}
	var short []string
	for _, e := range page.Rows {
		changes, err := json.Marshal(e.Changes)
		if err != nil {
			t.Fatal(err)
		}
		short = append(short, strings.Join([]string{e.By, e.Type, e.ItemID, e.MemberID, e.LoanID, string(changes)}, " "))
	}
	return short
}

func TestLogTellsWhoDidWhat(t *testing.T) {
	lib := stocked(t)
	copies, notes := 3, "sharp & new"
	if _, err := lib.Desk.As("front desk").EditItem("I-0002", desk.ItemChange{Copies: &copies, Notes: &notes}); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.Desk.As("board").Return("L-00002"); err != nil {
		t.Fatal(err)
	}
	item := []string{
		`system item.added I-0002   {}`,
		`system loan.lent I-0002 M-0001 L-00002 {"due_on":"2026-03-16"}`,
		`front desk item.edited I-0002   {"copies":3,"notes":"sharp \u0026 new"}`,
		`board loan.returned I-0002 M-0001 L-00002 {"fee_cents":100}`,
	}
	member := []string{`system member.added  M-0001  {}`, item[1], item[3]}
	check := func(when string) {
		t.Helper()
		if got := lines(t, lib.Store, store.LogQuery{Item: "I-0002"}); !slices.Equal(got, item) {
			t.Errorf("%s, item:\n%s", when, strings.Join(got, "\n"))
		}
		if got := lines(t, lib.Store, store.LogQuery{Member: "M-0001"}); !slices.Equal(got, member) {
			t.Errorf("%s, member:\n%s", when, strings.Join(got, "\n"))
		}
	}
	check("at once")
	lib.Reopen(t)
	check("after reopen")
	if err := lib.Store.Compact(lib.Clock.Now()); err != nil {
		t.Fatal(err)
	}
	lib.Reopen(t)
	check("after compact")
}

func TestLogIsPaged(t *testing.T) {
	lib := stocked(t)
	all, err := lib.Store.Log(store.LogQuery{Sort: "-seq"})
	if err != nil || all.Total != 9 || all.Rows[0].Seq != 9 {
		t.Fatalf("%+v, %v", all, err)
	}
	page, err := lib.Store.Log(store.LogQuery{Sort: "-seq", Window: store.Window{After: all.Rows[1].Position(), Limit: 2}})
	if err != nil || page.Total != 9 || !page.More || len(page.Rows) != 2 || page.Rows[0].Seq != 7 {
		t.Errorf("%+v, %v", page, err)
	}
	if _, err := lib.Store.Log(store.LogQuery{Window: store.Window{After: "x"}}); !errors.Is(err, store.ErrBadCursor) {
		t.Errorf("bad position: %v", err)
	}
	if _, err := lib.Store.Log(store.LogQuery{Sort: "at"}); !errors.Is(err, store.ErrBadSort) {
		t.Errorf("bad sort: %v", err)
	}
}
