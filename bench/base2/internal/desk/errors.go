package desk

import (
	"errors"

	"toolshed/internal/i18n"
	"toolshed/internal/model"
)

// Kind groups errors by what the caller can do about them.
type Kind int

// The kinds of errors.
const (
	Invalid  Kind = iota + 1 // the input is wrong
	NotFound                 // the record does not exist
	Refused                  // a rule of the desk says no
)

// The codes of the errors. Codes are part of the API and never change.
const (
	CodeInvalid         = "invalid"
	CodeNotFound        = "not_found"
	CodeMemberBlocked   = "member_blocked"
	CodeMemberForgotten = "member_forgotten"
	CodeMemberOverdue   = "member_overdue"
	CodeLoanLimit       = "loan_limit"
	CodeItemRetired     = "item_retired"
	CodeNoCopyLeft      = "no_copy_left"
	CodeCopiesInUse     = "copies_in_use"
	CodeEmailTaken      = "email_taken"
	CodeAlreadyReturned = "already_returned"
	CodeLoanOverdue     = "loan_overdue"
	CodeRenewalLimit    = "renewal_limit"
	CodeOpenLoans       = "open_loans"
)

// Error is an answer of the desk that is not a failure of the program.
type Error struct {
	Kind    Kind
	Code    string
	Message string
	Field   string // the input field at fault, if there is one

	// key and args make up the message in the catalogue of the web pages. A
	// validation error of the model has no key.
	key  string
	args []any
}

func (e *Error) Error() string { return e.Message }

// In returns the message in a language of the web pages.
func (e *Error) In(l *i18n.Language) string {
	if e.key == "" {
		return e.Message
	}
	return l.Text(e.key, e.args...)
}

// answer builds an error whose message is the text "error.<name>" of the
// catalogue.
func answer(kind Kind, code, name string, args ...any) *Error {
	e := &Error{Kind: kind, Code: code, key: "error." + name, args: args}
	e.Message = e.In(i18n.English)
	return e
}

// refuse says no with the text that has the name of the code.
func refuse(code string, args ...any) error { return answer(Refused, code, code, args...) }

func notFound(what, id, field string) error {
	e := answer(NotFound, CodeNotFound, "no_"+what, id)
	e.Field = field
	return e
}

// invalid turns a validation error of the model into an error of the desk.
func invalid(err error) error {
	e := &Error{Kind: Invalid, Code: CodeInvalid, Message: err.Error()}
	var field *model.FieldError
	if errors.As(err, &field) {
		e.Field = field.Field
	}
	return e
}
