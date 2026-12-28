package web

import (
	"fmt"
	"net/http"

	"github.com/BeMuCa/jaira/core/phone"
)

// SeenQuestion is a question of a chat as the page showed it: its record, and its
// text word for word. One that reads differently by now is not the one the person
// closes.
type SeenQuestion struct {
	File string `json:"file"`
	Text string `json:"text"`
}

// Who still waits for the answer to a question: "" is a session that runs.
const (
	AskerGone    = "gone"
	AskerUnknown = "unknown"
)

// ChatQuestion is what the page needs of a question to close it, and to say whether
// anybody waits for the answer.
type ChatQuestion struct {
	SeenQuestion
	Asker string `json:"asker,omitzero"`
}

// CloseQuestions are the questions to close without an answer.
type CloseQuestions struct {
	Questions []SeenQuestion `json:"questions"`
}

// ClosedQuestions is how many of them are not open any more. Problems are the
// others, a line each.
type ClosedQuestions struct {
	Closed   int      `json:"closed"`
	Problems []string `json:"problems"`
}

func (c CloseQuestions) check() error {
	if len(c.Questions) == 0 {
		return fmt.Errorf(`want {"questions": [{"file": "<its record>", "text": "<as it was shown>"}, ...]}: %w`, ErrInvalid)
	}
	return nil
}

func (s *Server) closeQuestions(c CloseQuestions) (any, error) {
	return s.Source.CloseQuestions(c.Questions), nil
}

// handleQuestions answers only to a signed look, as handleSummary does.
func (s *Server) handleQuestions(w http.ResponseWriter, r *http.Request) {
	var body phone.Signed
	if !readBody(w, r, &body) {
		return
	}
	if _, err := s.Phones.Answers(body); err != nil {
		answerPhone(w, err)
		return
	}
	qs, err := s.Source.Questions()
	out := map[string]any{"questions": qs, "problem": ""}
	if err != nil {
		out["problem"] = err.Error()
	}
	writeJSON(w, http.StatusOK, out)
}
