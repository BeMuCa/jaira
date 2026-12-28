package textutil

import (
	"slices"
	"strings"
	"testing"
)

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Bohrer & Bits": "bohrer-bits", "  Säge  ": "saege", "Größe 10": "groesse-10", "---": "", "é2": "e2",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestContainsAll(t *testing.T) {
	text := "Extension ladder 7 m, Größe XL"
	for query, want := range map[string]bool{
		"ladder": true, "LADDER ext": true, "groesse": true, "größe": true, "ladder saw": false, "": true,
	} {
		if got := ContainsAll(text, query); got != want {
			t.Errorf("ContainsAll(%q) = %t", query, got)
		}
	}
}

func TestNaturalCompare(t *testing.T) {
	want := []string{"Hammer", "Ladder 2", "ladder 007", "Ladder 10", "Ladder 10 b", "Säge", "Saw", "Zange"}
	got := slices.Clone(want)
	slices.Reverse(got)
	slices.SortFunc(got, NaturalCompare)
	if !slices.Equal(got, want) {
		t.Errorf("sorted: %q", got)
	}
	if NaturalCompare("Saw", "saw") == 0 {
		t.Error("different strings must not be equal")
	}
}

func TestTable(t *testing.T) {
	table := NewTable("Name", ">Fee")
	table.Row("Säge", "3.50")
	table.Row("Hammer drill", "12.00")
	table.Row("No fee")
	var b strings.Builder
	if _, err := table.WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	want := "Name            Fee\nSäge           3.50\nHammer drill  12.00\nNo fee\n"
	if b.String() != want {
		t.Errorf("got\n%s", b.String())
	}
}

func TestPairs(t *testing.T) {
	var b strings.Builder
	if err := Pairs(&b, [2]string{"ID", "I-0001"}, [2]string{"Much too long", ""}, [2]string{"Name", "Saw"}); err != nil {
		t.Fatal(err)
	}
	if want := "ID:   I-0001\nName: Saw\n"; b.String() != want {
		t.Errorf("got %q", b.String())
	}
}

func TestPluralAndTruncate(t *testing.T) {
	for want, got := range map[string]string{
		"1 loan": Plural(1, "loan"), "0 loans": Plural(0, "loan"), "3 copies": Plural(3, "copy"),
		"2 days": Plural(2, "day"), "2 boxes": Plural(2, "box"), "2 branches": Plural(2, "branch"),
		"abc": Truncate("abc", 3), "ab...": Truncate("ab cdefg", 6), "ä": Truncate("äöü", 1),
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
