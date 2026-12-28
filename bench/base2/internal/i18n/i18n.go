// Package i18n is the catalogue of the texts on the web pages, in every language
// the pages have, and the way each language writes days, times and amounts.
//
// The refusals of the desk are part of the catalogue too. Their English text is
// also what the API and the command line answer.
package i18n

import (
	"fmt"
	"strings"
	"time"

	"toolshed/internal/model"
)

// Language is one language of the catalogue.
type Language struct {
	// Tag is the code of the language in HTML and HTTP, like "en".
	Tag string

	texts      map[string]string
	dateLayout string
	timeLayout string
	decimal    string // between the whole amount and the cents
}

// The languages of the pages.
var (
	English = &Language{
		Tag:        "en",
		texts:      english,
		dateLayout: model.DateLayout,
		timeLayout: model.DateLayout + " 15:04",
		decimal:    ".",
	}
	German = &Language{
		Tag:        "de",
		texts:      german,
		dateLayout: "02.01.2006",
		timeLayout: "02.01.2006 15:04",
		decimal:    ",",
	}
)

// Languages lists all languages, the one for everybody else first.
var Languages = []*Language{English, German}

// Text returns the text for key with args filled in as fmt.Sprintf does. Days
// among the args are written the way of the language. A key that is not in the
// catalogue is returned as it is, so that a gap can be seen on the page.
func (l *Language) Text(key string, args ...any) string {
	text, ok := l.texts[key]
	if !ok {
		return key
	}
	if len(args) == 0 {
		return text
	}
	filled := make([]any, len(args))
	for i, arg := range args {
		if day, ok := arg.(model.Date); ok {
			arg = l.Date(day)
		}
		filled[i] = arg
	}
	return fmt.Sprintf(text, filled...)
}

// Has reports whether the catalogue has a text for key.
func (l *Language) Has(key string) bool { _, ok := l.texts[key]; return ok }

// Date writes a day. A day that is not set is "".
func (l *Language) Date(d model.Date) string {
	if d.IsZero() {
		return ""
	}
	return d.In(time.UTC).Format(l.dateLayout)
}

// Time writes a time with its day, in the zone t is in.
func (l *Language) Time(t time.Time) string { return t.Format(l.timeLayout) }

// Money writes an amount of cents.
func (l *Language) Money(cents int64) string {
	return strings.Replace(model.FormatMoney(cents), ".", l.decimal, 1)
}
