package ticket

import "strings"

// QuestionKind says what the text in the question field asks of the person.
type QuestionKind string

const (
	// KindQuestion wants an answer. It is what a ticket without a kind means.
	KindQuestion QuestionKind = "question"
	// KindTask wants something done, which the person then reports as done.
	KindTask QuestionKind = "task"
	// KindInfo wants only to be read and confirmed.
	KindInfo QuestionKind = "info"
)

// QuestionKinds are the kinds, for a flag's usage and its check.
var QuestionKinds = []QuestionKind{KindQuestion, KindTask, KindInfo}

// ParseQuestionKind reads a kind a person or an agent named; "" is a question.
func ParseQuestionKind(s string) (QuestionKind, bool) {
	if s = strings.ToLower(strings.TrimSpace(s)); s == "" {
		return KindQuestion, true
	}
	for _, k := range QuestionKinds {
		if s == string(k) {
			return k, true
		}
	}
	return "", false
}

// The kind stands in the question field itself, in front of the text: "task: <text>",
// "info: <text>". A jaira that does not know kinds then shows it as it is, and
// the kind cannot outlive the text it belongs to. A question has no prefix, except
// one whose own words start like one: that is written "question: <text>".
// splitQuestion and JoinQuestion are the only places that know this.

func splitQuestion(raw string) (QuestionKind, string) {
	for _, k := range []QuestionKind{KindTask, KindInfo} {
		if text, ok := strings.CutPrefix(raw, string(k)+": "); ok {
			return k, text
		}
	}
	if text, ok := strings.CutPrefix(raw, string(KindQuestion)+": "); ok && looksPrefixed(text) {
		return KindQuestion, text
	}
	return KindQuestion, raw
}

// JoinQuestion is the field's value for a text of this kind, "" for an empty text.
func JoinQuestion(kind QuestionKind, text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	switch {
	case kind == KindTask || kind == KindInfo:
		return string(kind) + ": " + text
	case looksPrefixed(text):
		return string(KindQuestion) + ": " + text
	}
	return text
}

func looksPrefixed(text string) bool {
	for _, k := range QuestionKinds {
		if strings.HasPrefix(text, string(k)+": ") {
			return true
		}
	}
	return false
}

// SetQuestion writes the question of a ticket with its kind; an empty text takes
// both off.
func SetQuestion(d *Doc, kind QuestionKind, text string) error {
	return d.SetScalar(FieldQuestion, JoinQuestion(kind, text))
}

// IsRejectRequest reports a question that asks the person to reject the ticket.
func (t *Ticket) IsRejectRequest() bool {
	return t.QuestionKind != KindTask && t.QuestionKind != KindInfo && strings.HasPrefix(strings.ToLower(strings.TrimSpace(t.Question)), "reject?")
}
