package i18n

import (
	"regexp"
	"slices"
	"testing"
	"time"

	"toolshed/internal/model"
)

func TestChoose(t *testing.T) {
	for header, want := range map[string]*Language{
		"":                                 English,
		"de":                               German,
		"de-AT,de;q=0.9,en;q=0.8":          German,
		"DE-ch":                            German,
		"en-GB,en;q=0.9,de;q=0.8":          English,
		"fr-FR, fr;q=0.9, de;q=0.5, *;q=0": German,
		"en;q=0.3, de;q=0.7":               German,
		"de;q=0.5,en;q=0.5":                German,
		"de;q=0":                           English,
		"de;q=0, *":                        English,
		"de;q=high":                        English,
		"fr":                               English,
		"*":                                English,
		"dede, , ;q=1":                     English,
	} {
		if got := Choose(header); got != want {
			t.Errorf("Choose(%q) = %s, want %s", header, got.Tag, want.Tag)
		}
	}
}

func TestLanguagesHaveTheSameTexts(t *testing.T) {
	verbs := regexp.MustCompile(`%[a-z]`)
	for _, l := range Languages {
		for key, text := range l.texts {
			if text == "" || !English.Has(key) {
				t.Errorf("%s: %q is empty or not in the English catalogue", l.Tag, key)
			}
		}
		for key, text := range english {
			if !l.Has(key) {
				t.Errorf("%s: %q is missing", l.Tag, key)
				continue
			}
			if want, got := verbs.FindAllString(text, -1), verbs.FindAllString(l.texts[key], -1); !slices.Equal(want, got) {
				t.Errorf("%s: %q takes %q, want %q", l.Tag, key, got, want)
			}
		}
	}
}

func TestText(t *testing.T) {
	due := model.Date{Year: 2026, Month: 3, Day: 9}
	if got := German.Text("error.loan_overdue", "L-00001", due); got != "L-00001 war am 09.03.2026 fällig" {
		t.Errorf("got %q", got)
	}
	if got := English.Text("no.such_key", 1); got != "no.such_key" {
		t.Errorf("a gap shows as %q", got)
	}
}

func TestFormats(t *testing.T) {
	at := time.Date(2026, 3, 9, 8, 5, 0, 0, time.UTC)
	day := model.DateOf(at, time.UTC)
	for _, tt := range []struct {
		lang              *Language
		date, time, money string
	}{
		{English, "2026-03-09", "2026-03-09 08:05", "1234.50"},
		{German, "09.03.2026", "09.03.2026 08:05", "1234,50"},
	} {
		if d, c, m := tt.lang.Date(day), tt.lang.Time(at), tt.lang.Money(123450); d != tt.date || c != tt.time || m != tt.money {
			t.Errorf("%s: %q, %q, %q", tt.lang.Tag, d, c, m)
		}
		if got := tt.lang.Date(model.Date{}); got != "" {
			t.Errorf("%s: no day is written as %q", tt.lang.Tag, got)
		}
	}
}
