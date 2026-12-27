package journal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/BeMuCa/jaira/core/ticket"
)

// MaxWords and MaxDone bound a summary: it is read in one glance after hours
// away, or it is not read.
const (
	MaxWords = 120
	MaxDone  = 5
)

// The states a summary opens with.
const (
	Working = "working"
	Waiting = "waiting"
	Hanging = "stuck"
)

// Summary is where the project stands, in the parts it is always made of.
type Summary struct {
	State string `json:"state"`
	// Line is the one sentence behind the state.
	Line string `json:"line"`
	// Done are results, each starting with its time.
	Done   []string `json:"done"`
	Needed []string `json:"needed"`
	Next   string   `json:"next"`
	IfYes  string   `json:"if_yes"`
	IfNo   string   `json:"if_no"`

	WrittenAt time.Time `json:"written_at"`
	// Seen is how many journal lines its writer had read, Version how many
	// summaries came before it.
	Seen    int `json:"seen"`
	Version int `json:"version"`
}

type words struct {
	states                                   map[string]string
	done, needed, next, ifYes, ifNo, nothing string
}

var english = words{
	states: map[string]string{Working: "Working", Waiting: "Waiting for you", Hanging: "Stuck"},
	done:   "Done", needed: "Needed from you", next: "Next", ifYes: "if yes, then", ifNo: "if no, then", nothing: "nothing",
}

// languages has the values settings.LanguageChoices offers.
var languages = map[string]words{
	"Deutsch": {
		states: map[string]string{Working: "Arbeite", Waiting: "Wartet auf dich", Hanging: "Hängt"},
		done:   "Fertig", needed: "Von dir gebraucht", next: "Als Nächstes", ifYes: "wenn ja, dann", ifNo: "wenn nein, dann", nothing: "nichts",
	},
	"Русский": {
		states: map[string]string{Working: "Работаю", Waiting: "Жду тебя", Hanging: "Застряло"},
		done:   "Готово", needed: "Нужно от тебя", next: "Дальше", ifYes: "если да, то", ifNo: "если нет, то", nothing: "ничего",
	},
}

// Text is the summary as the person reads it; the headings are in language,
// English where it is none of languages.
func (s Summary) Text(language string) string {
	w, ok := languages[language]
	if !ok {
		w = english
	}
	var b strings.Builder
	list := func(head string, items []string) {
		if len(items) == 0 {
			fmt.Fprintf(&b, "\n%s: %s\n", head, w.nothing)
			return
		}
		fmt.Fprintf(&b, "\n%s:\n", head)
		for _, it := range items {
			fmt.Fprintf(&b, "- %s\n", it)
		}
	}
	fmt.Fprintf(&b, "%s: %s\n", w.states[s.State], s.Line)
	list(w.done, s.Done)
	list(w.needed, s.Needed)
	fmt.Fprintf(&b, "\n%s: %s\n", w.next, s.Next)
	if s.IfYes != "" {
		fmt.Fprintf(&b, "- %s %s\n- %s %s\n", w.ifYes, s.IfYes, w.ifNo, s.IfNo)
	}
	return b.String()
}

// Words counts the words of text: what has a letter or a digit in it.
func Words(text string) int {
	n := 0
	for _, f := range strings.Fields(text) {
		if strings.ContainsFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			n++
		}
	}
	return n
}

// timed is a time of day, a date allowed before it, then the result.
var timed = regexp.MustCompile(`^(\d[\d.\-/]*\s)?([01]?\d|2[0-3]):[0-5]\d\s+\S`)

// Check says what keeps s from being a summary, one line per point.
func (s Summary) Check(language string) (wrong []string) {
	if _, ok := english.states[s.State]; !ok {
		wrong = append(wrong, fmt.Sprintf("the state is %q: use %s, %s or %s", s.State, Working, Waiting, Hanging))
	}
	if s.Line == "" {
		wrong = append(wrong, "one sentence on where it stands is missing")
	}
	if len(s.Done) > MaxDone {
		wrong = append(wrong, fmt.Sprintf("%d results are done: name at most %d", len(s.Done), MaxDone))
	}
	for _, d := range s.Done {
		if !timed.MatchString(d) {
			wrong = append(wrong, fmt.Sprintf("a result starts with its time, as in \"14:30 ...\": %q", d))
		}
	}
	if s.State == Waiting && len(s.Needed) == 0 {
		wrong = append(wrong, "it waits for the person, so say what is needed from them")
	}
	if s.Next == "" {
		wrong = append(wrong, "what comes next is missing")
	}
	switch {
	case (s.IfYes == "") != (s.IfNo == ""):
		wrong = append(wrong, "say both what happens on a yes and what on a no")
	case len(s.Needed) > 0 && s.IfYes == "":
		wrong = append(wrong, "something is needed from the person, so say what happens on a yes and what on a no")
	}
	if n := Words(s.Text(language)); n > MaxWords {
		wrong = append(wrong, fmt.Sprintf("%d words with the headings: at most %d", n, MaxWords))
	}
	return wrong
}

// clean makes every part one line and drops empty items.
func (s *Summary) clean() {
	for _, p := range []*string{&s.Line, &s.Next, &s.IfYes, &s.IfNo} {
		*p = OneLine(*p)
	}
	for _, l := range []*[]string{&s.Done, &s.Needed} {
		out := []string{}
		for _, it := range *l {
			if it = OneLine(it); it != "" {
				out = append(out, it)
			}
		}
		*l = out
	}
}

// BadSummary is a summary refused for its form.
type BadSummary struct{ Wrong []string }

func (e *BadSummary) Error() string {
	return "the summary is not written:\n  - " + strings.Join(e.Wrong, "\n  - ")
}

// ErrOldRead means somebody wrote a summary since the one that was read.
var ErrOldRead = errors.New("somebody wrote a newer summary since you read the journal; read it again: jaira journal summary")

// Mark names what a reader had before them: so many lines, and the so-many-th
// summary. The lines alone would not do, because a summary adds none, and two
// writers from one read would overwrite each other unnoticed.
type Mark struct{ Lines, Version int }

func (m Mark) String() string { return fmt.Sprintf("%d.%d", m.Lines, m.Version) }

// ParseMark reads what String wrote.
func ParseMark(s string) (m Mark, err error) {
	lines, version, ok := strings.Cut(s, ".")
	if ok {
		if m.Lines, err = strconv.Atoi(lines); err == nil {
			m.Version, err = strconv.Atoi(version)
		}
	}
	if !ok || err != nil || m.Lines < 0 || m.Version < 0 {
		return Mark{}, fmt.Errorf("%q is not what 'jaira journal summary' prints, such as 57.3", s)
	}
	return m, nil
}

// Summary is the summary as last written, nil when there is none.
func (j *Journal) Summary() (*Summary, error) {
	b, err := ticket.ReadAtomic(j.file("summary.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var s Summary
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", j.file("summary.json"), err)
	}
	return &s, nil
}

// Unread is the summary, the lines written after its writer had read, folded,
// and the mark the next writer hands to WriteSummary.
func (j *Journal) Unread() (s *Summary, news []Entry, mark Mark, err error) {
	if s, err = j.Summary(); err != nil {
		return nil, nil, Mark{}, err
	}
	all, err := j.All()
	if err != nil {
		return nil, nil, Mark{}, err
	}
	from := 0
	if s != nil {
		from, mark.Version = min(s.Seen, len(all)), s.Version
	}
	mark.Lines = len(all)
	return s, Fold(slices.Clone(all[from:])), mark, nil
}

// WriteSummary replaces the summary its writer had read, and no newer one. The
// journal itself stays as it is.
func (j *Journal) WriteSummary(s Summary, read Mark, language string, now time.Time) error {
	s.clean()
	if wrong := s.Check(language); len(wrong) > 0 {
		return &BadSummary{wrong}
	}
	unlock, err := j.lock()
	if err != nil {
		return err
	}
	defer unlock()
	_, _, mark, err := j.Unread()
	if err != nil {
		return err
	}
	if read.Lines > mark.Lines || read.Version > mark.Version {
		return &BadSummary{[]string{fmt.Sprintf("the journal stands at %s, not %s: take what 'jaira journal summary' prints", mark, read)}}
	}
	if read.Version < mark.Version {
		return ErrOldRead
	}
	s.Seen, s.Version = read.Lines, read.Version+1
	s.WrittenAt = now.UTC().Truncate(time.Second)
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return ticket.WriteAtomic(j.file("summary.json"), append(b, '\n'))
}
