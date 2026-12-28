package cli

import "testing"

// A decision names the lane the person was shown: on a ticket that left it,
// nothing is written.
func TestWebDecisionsOnATicketThatLeftItsLaneWriteNothing(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("moved meanwhile")
	at := "/" + id
	lane := b.want(200, "GET", at, "")["status"].(string)
	before := b.want(200, "GET", at, "")["version"]
	for _, c := range []struct{ method, path, body string }{
		{"POST", "/notes", `{"text":"said","from":"elsewhere"}`},
		{"POST", "/reject", `{"why":"no","from":"elsewhere"}`},
		{"DELETE", "", `{"confirm":"` + id[len(id)-6:] + `","from":"elsewhere"}`},
	} {
		b.want(409, c.method, at+c.path, c.body)
		if got := b.want(200, "GET", at, "")["version"]; got != before {
			t.Fatalf("%s %s wrote the ticket", c.method, c.path)
		}
	}
	b.want(200, "POST", at+"/notes", `{"text":"said","from":"`+lane+`"}`)
}

// The write that carries an answer empties the question it answered, and only
// that one.
func TestWebAnAnswerEmptiesTheQuestionItAnswered(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("asks")
	at := "/" + id
	for _, path := range []string{"/notes", "/move"} {
		for _, shown := range []string{"A or B?", "an older question"} {
			lane := b.want(200, "GET", at, "")["status"].(string)
			b.want(200, "PATCH", at, `{"question":"A or B?"}`)
			body := `{"text":"A","from":"` + lane + `","answers":` + quote(shown) + `}`
			if path == "/move" {
				to := "backlog"
				if lane == to {
					to = "todo"
				}
				body = `{"to":"` + to + `","note":"A","from":"` + lane + `","answers":` + quote(shown) + `}`
			}
			got, _ := b.want(200, "POST", at+path, body)["question"].(string)
			want := ""
			if shown != "A or B?" {
				want = "A or B?"
			}
			if got != want {
				t.Errorf("%s answering %q: question = %q, want %q", path, shown, got, want)
			}
		}
	}
}
