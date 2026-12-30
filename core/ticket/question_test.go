package ticket

import "testing"

// Every text comes back with the kind it was written with, whatever it starts with.
func TestAQuestionKeepsItsKindAndItsText(t *testing.T) {
	for _, text := range []string{
		"which way?", "Test it: all three\nand tick them", "reject? reason: twice", "Task: is this one?", "task:no space",
		"task: which of the two?", "info: is it right?", "question: task: which?", "question: which way?", " leading space", "ends with: ",
	} {
		for _, kind := range QuestionKinds {
			d := NewDoc(map[string]string{FieldID: "A", FieldStatus: "human"}, nil, "")
			if err := SetQuestion(d, kind, text); err != nil {
				t.Fatal(err)
			}
			again, err := ParseDoc(d.Bytes())
			if err != nil {
				t.Fatalf("%s %q: %v\n%s", kind, text, err, d.Bytes())
			}
			got, err := Decode(again, "a.md")
			if err != nil || got.QuestionKind != kind || got.Question != text {
				t.Errorf("%s %q was read as %s %q, %v", kind, text, got.QuestionKind, got.Question, err)
			}
			if got.IsRejectRequest() != (kind == KindQuestion && text == "reject? reason: twice") {
				t.Errorf("%s %q: reject request %v", kind, text, got.IsRejectRequest())
			}
		}
	}
}

// A ticket from before the kinds is a question with the text it has, and what is
// written now is one plain text field for a jaira that does not know them.
func TestTheQuestionFieldIsReadableWithoutKinds(t *testing.T) {
	for raw, want := range map[string]string{"": "", "Bitte testen und abhaken.": "Bitte testen und abhaken.", "question: which?": "question: which?"} {
		d := NewDoc(map[string]string{FieldID: "A", FieldStatus: "human", FieldQuestion: raw}, nil, "")
		if got, err := Decode(d, "a.md"); err != nil || got.QuestionKind != KindQuestion || got.Question != want {
			t.Errorf("%q was read as %s %q, %v", raw, got.QuestionKind, got.Question, err)
		}
	}
	d := NewDoc(map[string]string{FieldID: "A", FieldStatus: "human"}, nil, "")
	for _, c := range []struct {
		kind       QuestionKind
		text, want string
	}{{KindQuestion, "which?", "which?"}, {KindTask, "test it", "task: test it"}, {KindInfo, "it is out", "info: it is out"}, {KindTask, "  ", ""}} {
		if err := SetQuestion(d, c.kind, c.text); err != nil {
			t.Fatal(err)
		}
		if raw, _, err := d.Scalar(FieldQuestion); err != nil || raw != c.want {
			t.Errorf("%s %q is stored as %q, %v", c.kind, c.text, raw, err)
		}
	}
}
