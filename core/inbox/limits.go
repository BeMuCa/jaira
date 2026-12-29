package inbox

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxText is the longest message, in characters.
	MaxText = 4000
	// MaxWaiting is how many messages one inbox ref holds at most.
	MaxWaiting = 100
	// readFor is how long an acknowledged message stays on its ref, and
	// unreadFor how long any message does.
	readFor   = 7 * 24 * time.Hour
	unreadFor = 28 * 24 * time.Hour
)

// Ask is what a message wants.
type Ask string

const (
	AskQuestion Ask = "question"
	AskAnswer   Ask = "answer"
	AskInfo     Ask = "info"
	AskRequest  Ask = "request"
)

// Asks is every kind of message.
var Asks = []Ask{AskQuestion, AskAnswer, AskInfo, AskRequest}

// GuessAsk is the kind of a text nobody gave one: a question when it ends in a
// question mark, else information.
func GuessAsk(text string) Ask {
	if strings.HasSuffix(strings.TrimSpace(text), "?") {
		return AskQuestion
	}
	return AskInfo
}

var (
	// ErrBadMail means a message lacks something or is too long.
	ErrBadMail = errors.New("message refused")
	// ErrSecret means the text looks like it carries a credential.
	ErrSecret = errors.New("the text looks like it holds a password, a token or a private key")
)

var langTag = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)

// check is what every message must have, on the way out and on the way in.
func (m Mail) check() error {
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: %s", ErrBadMail, fmt.Sprintf(format, a...))
	}
	n := utf8.RuneCountInString(m.Text)
	switch {
	case strings.TrimSpace(m.From) == "" || strings.TrimSpace(m.To) == "":
		return bad("no sender or recipient")
	case strings.TrimSpace(m.Text) == "":
		return bad("no text")
	case !utf8.ValidString(m.Text):
		return bad("the text is not valid UTF-8")
	case n > MaxText:
		return bad("%d characters, at most %d", n, MaxText)
	case !slices.Contains(Asks, m.Ask):
		return bad("kind %q is not one of %v", m.Ask, Asks)
	case strings.TrimSpace(m.About) == "" || utf8.RuneCountInString(m.About) > 250:
		return bad("it must name the ticket or branch it is about")
	case !langTag.MatchString(m.Lang):
		return bad("language %q is not a tag like de or en-GB", m.Lang)
	}
	return nil
}

// secrets are the shapes a credential has: the prefixes the big services give
// their tokens, private key blocks, a password in a URL, and a word for secret
// followed by a value. Where digit is set the value must have one, so that "the
// token is required" stays a sentence.
var secrets = []struct {
	re    *regexp.Regexp
	digit bool
}{
	{regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY`), false},
	{regexp.MustCompile(`(?i)AGE-SECRET-KEY-`), false},
	{regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`), false},
	{regexp.MustCompile(`\b(?:gh[pousr]_|github_pat_|glpat-|xox[a-z]-|npm_|pypi-|dop_v1_|hf_|AIza|ya29\.)[0-9A-Za-z_\-]{16,}`), false},
	{regexp.MustCompile(`\beyJ[0-9A-Za-z_\-]{8,}\.[0-9A-Za-z_\-]{8,}\.`), false},
	{regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.\-]*://[^\s/:@]*:[^\s/@]+@`), false},
	{regexp.MustCompile(`\b(?:sk|rk|pk)[-_]([0-9A-Za-z_\-]{20,})`), true},
	{regexp.MustCompile(`(?i)\b(?:bearer|basic)\s+([0-9a-z+/_\-.=]{16,})`), true},
	{regexp.MustCompile(`(?i)` + secretWord + `["'` + "`" + `]?\s*[:=]\s*["'` + "`" + `]?[^\s"'` + "`" + `]{6,}`), false},
	{regexp.MustCompile(`(?i)` + secretWord + `\s+(?:is|ist|lautet|это)\s+["'` + "`" + `]?([^\s"'` + "`" + `]{6,})`), true},
}

const secretWord = `(?:passwor[dt]|passwd|passphrase|kennwort|pwd|пароль|secret|token|api[ _-]?key|access[ _-]?key)`

// longWord is a run long enough to be a random key.
var longWord = regexp.MustCompile(`[0-9A-Za-z+=]{24,}`)

// looksSecret says whether text carries what looks like a credential. A long run
// that mixes upper case, lower case and several digits counts as a random key; a
// commit hash, a ticket id and a branch name do not have all three.
func looksSecret(text string) bool {
	for _, s := range secrets {
		for _, m := range s.re.FindAllStringSubmatch(text, -1) {
			if !s.digit || strings.ContainsAny(m[1], "0123456789") {
				return true
			}
		}
	}
	for _, w := range longWord.FindAllString(text, -1) {
		up, low, digits := 0, 0, 0
		for _, r := range w {
			switch {
			case r >= 'A' && r <= 'Z':
				up++
			case r >= 'a' && r <= 'z':
				low++
			case r >= '0' && r <= '9':
				digits++
			}
		}
		if up >= 3 && low >= 3 && digits >= 3 {
			return true
		}
	}
	return false
}

// langWords are short words that tell the languages apart which this is used in
// most. A tie or none leaves it to the locale.
var langWords = map[string]string{}

func init() {
	for lang, words := range map[string]string{
		"de": "der die das und ist nicht ich du wir ihr bitte kannst für mit auf ein eine zu auch noch schon wenn dann hast habe ja nein danke",
		"en": "the and is are not you we please can could for with on a an to of it this that have has yes no thanks when then",
	} {
		for _, w := range strings.Fields(words) {
			langWords[w] = lang
		}
	}
}

// GuessLang is the language of a text nobody tagged: what its letters and words
// say, else the language of this computer's locale, else English.
func GuessLang(text string) string {
	if lang := spokenLang(text); lang != "" {
		return lang
	}
	for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if loc := os.Getenv(v); loc != "" {
			lang, _, _ := strings.Cut(strings.ToLower(loc), "_")
			lang, _, _ = strings.Cut(lang, ".")
			if len(lang) == 2 && langTag.MatchString(lang) {
				return lang
			}
			break
		}
	}
	return "en"
}

// spokenLang is Russian when most letters are Cyrillic, German or English by the
// short words, "" when the text does not say.
func spokenLang(text string) string {
	letters, cyrillic := 0, 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
			if unicode.Is(unicode.Cyrillic, r) {
				cyrillic++
			}
		}
	}
	if cyrillic*2 > letters {
		return "ru"
	}
	count := map[string]int{}
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if l := langWords[w]; l != "" {
			count[l]++
		}
	}
	switch {
	case count["de"] > count["en"]:
		return "de"
	case count["en"] > count["de"]:
		return "en"
	}
	return ""
}
