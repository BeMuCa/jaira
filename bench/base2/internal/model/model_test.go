package model

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func day(t *testing.T, s string) Date {
	t.Helper()
	d, err := ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDateArithmetic(t *testing.T) {
	d := day(t, "2028-02-27")
	if got := d.AddDays(3).String(); got != "2028-03-01" {
		t.Errorf("AddDays(3) = %s", got)
	}
	if got := d.AddDays(-58).String(); got != "2027-12-31" {
		t.Errorf("AddDays(-58) = %s", got)
	}
	if got := day(t, "2028-03-01").Sub(d); got != 3 {
		t.Errorf("Sub = %d, want 3", got)
	}
	if !d.Before(d.AddDays(1)) || d.Before(d) || !d.After(d.AddDays(-1)) {
		t.Error("Before or After is wrong")
	}
	if d.Weekday() != time.Sunday {
		t.Errorf("Weekday = %s", d.Weekday())
	}
}

func TestDateOfUsesTheZone(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	late := time.Date(2026, 7, 1, 22, 30, 0, 0, time.UTC)
	if got := DateOf(late, berlin).String(); got != "2026-07-02" {
		t.Errorf("in Berlin it is %s", got)
	}
	if got := DateOf(late, time.UTC).String(); got != "2026-07-01" {
		t.Errorf("in UTC it is %s", got)
	}
}

func TestDateJSON(t *testing.T) {
	var v struct{ A, B Date }
	if err := json.Unmarshal([]byte(`{"A":"2026-03-02","B":""}`), &v); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(v)
	if err != nil || string(out) != `{"A":"2026-03-02","B":""}` {
		t.Errorf("got %s, %v", out, err)
	}
	for _, bad := range []string{"2026-02-30", "02.03.2026", "2026-3-2", "today"} {
		if _, err := ParseDate(bad); err == nil {
			t.Errorf("ParseDate(%q) did not fail", bad)
		}
	}
}

func TestMoney(t *testing.T) {
	good := map[string]int64{"0": 0, "12": 1200, "12.5": 1250, "12,50": 1250, " 0.05 ": 5, "100000": 100_000_00}
	for in, want := range good {
		if got, err := ParseMoney(in); err != nil || got != want {
			t.Errorf("ParseMoney(%q) = %d, %v, want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", ".", "-1", "1.234", "1.", "1.2.3", "4 EUR", "100000.01", "99999999999999999999"} {
		if got, err := ParseMoney(in); err == nil {
			t.Errorf("ParseMoney(%q) = %d, want an error", in, got)
		}
	}
	for cents, want := range map[int64]string{0: "0.00", 5: "0.05", 1250: "12.50", -399: "-3.99"} {
		if got := FormatMoney(cents); got != want {
			t.Errorf("FormatMoney(%d) = %s, want %s", cents, got, want)
		}
	}
}

func TestIDs(t *testing.T) {
	if ItemID(7) != "I-0007" || MemberID(12) != "M-0012" || LoanID(31) != "L-00031" || ItemID(12345) != "I-12345" {
		t.Error("an ID has the wrong form")
	}
	for in, want := range map[string]string{
		"i-7": "I-0007", " M-0012 ": "M-0012", "l-31": "L-00031", "I-0": "I-0", "drill": "drill", "7": "7", "": "",
	} {
		if got := NormalizeID(in); got != want {
			t.Errorf("NormalizeID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestItemCleanAndValidate(t *testing.T) {
	it := Item{Name: "  Drill ", Tags: []string{"Hot Stuff", "hot-stuff", " ", "Wood"}, Copies: 1}.Clean()
	if it.Name != "Drill" || strings.Join(it.Tags, ",") != "hot-stuff,wood" {
		t.Errorf("Clean gave %q %q", it.Name, it.Tags)
	}
	if err := it.Validate(); err != nil {
		t.Error(err)
	}
	for field, spoil := range map[string]func(*Item){
		"name":            func(it *Item) { it.Name = "" },
		"category":        func(it *Item) { it.Category = "a\nb" },
		"tags":            func(it *Item) { it.Tags = make([]string, 13) },
		"copies":          func(it *Item) { it.Copies = 0 },
		"daily_fee_cents": func(it *Item) { it.DailyFeeCents = -1 },
		"deposit_cents":   func(it *Item) { it.DepositCents = 100_000_01 },
		"notes":           func(it *Item) { it.Notes = strings.Repeat("ä", 2001) },
	} {
		bad := it
		spoil(&bad)
		var fe *FieldError
		if err := bad.Validate(); !errors.As(err, &fe) || fe.Field != field {
			t.Errorf("%s: got %v", field, err)
		}
	}
}

func TestMemberCleanAndValidate(t *testing.T) {
	m := Member{Name: "Ada ", Email: " Ada@Example.org ", Phone: "030  555", Tier: "Plus"}.Clean()
	if m.Name != "Ada" || m.Email != "ada@example.org" || m.Phone != "030 555" || m.Tier != TierPlus {
		t.Errorf("Clean gave %+v", m)
	}
	if err := m.Validate(); err != nil {
		t.Error(err)
	}
	for field, spoil := range map[string]func(*Member){
		"name":  func(m *Member) { m.Name = strings.Repeat("x", 121) },
		"email": func(m *Member) { m.Email = "Ada <ada@example.org>" },
		"phone": func(m *Member) { m.Phone = strings.Repeat("1", 41) },
		"tier":  func(m *Member) { m.Tier = "gold" },
	} {
		bad := m
		spoil(&bad)
		var fe *FieldError
		if err := bad.Validate(); !errors.As(err, &fe) || fe.Field != field {
			t.Errorf("%s: got %v", field, err)
		}
	}
}

func TestLoanStatus(t *testing.T) {
	l := Loan{DueOn: day(t, "2026-03-09")}
	if got := l.Status(day(t, "2026-03-09")); got != LoanOpen {
		t.Errorf("on the due day: %s", got)
	}
	if got := l.Status(day(t, "2026-03-10")); got != LoanOverdue {
		t.Errorf("on the day after: %s", got)
	}
	l.ReturnedAt = time.Date(2026, 3, 12, 9, 0, 0, 0, time.UTC)
	if got := l.Status(day(t, "2026-03-20")); got != LoanReturned {
		t.Errorf("after the return: %s", got)
	}
}

func TestShortName(t *testing.T) {
	for name, want := range map[string]string{
		"Ada Lovelace":          "Ada L.",
		"Ada Maria Lovelace":    "Ada L.",
		"Ludwig van Beethoven":  "Ludwig B.",
		"Jule Öztürk-Lang":      "Jule Ö.",
		" Ada  Brandt ":         "Ada B.",
		"Ada (Brandt)":          "Ada B.",
		"Ada -":                 "Ada",
		"Ada":                   "Ada",
		"Holzwerkstatt Nord 12": "Holzwerkstatt 1.",
	} {
		if got := ShortName(name); got != want {
			t.Errorf("ShortName(%q) = %q, want %q", name, got, want)
		}
	}
}
