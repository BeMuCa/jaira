package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"toolshed/internal/config"
	"toolshed/internal/desk"
	"toolshed/internal/reqlog"
)

// apiError is an error with everything that goes into the envelope.
type apiError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field"`
}

func (e *apiError) Error() string { return e.Message }

var (
	errNoEndpoint = &apiError{Status: http.StatusNotFound, Code: "not_found", Message: "no such endpoint"}
	errMethod     = &apiError{Status: http.StatusMethodNotAllowed, Code: "method_not_allowed", Message: "the endpoint does not support this method"}
	errNoToken    = &apiError{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "a bearer token is needed"}
	errBadToken   = &apiError{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "the token is not known"}
	errTooLarge   = &apiError{Status: http.StatusRequestEntityTooLarge, Code: "body_too_large", Message: "the body has more than 64 KiB"}
)

func errRole(need config.Role) error {
	return &apiError{Status: http.StatusForbidden, Code: "forbidden", Message: fmt.Sprintf("the token needs the role %s", need)}
}

func badJSON(field, message string) error {
	return &apiError{Status: http.StatusBadRequest, Code: "bad_json", Message: message, Field: field}
}

func badQuery(field, message string) error {
	return &apiError{Status: http.StatusBadRequest, Code: "bad_query", Message: message, Field: field}
}

func unknownParameter(name string, known []string) error {
	message := "unknown parameter " + name
	if len(known) > 0 {
		message += " (known: " + strings.Join(known, ", ") + ")"
	}
	return &apiError{Status: http.StatusBadRequest, Code: "unknown_parameter", Message: message, Field: name}
}

func notFound(what, id string) error {
	return &apiError{Status: http.StatusNotFound, Code: desk.CodeNotFound, Message: fmt.Sprintf("no %s %q", what, id)}
}

var statusOfKind = map[desk.Kind]int{
	desk.Invalid:  http.StatusUnprocessableEntity,
	desk.NotFound: http.StatusNotFound,
	desk.Refused:  http.StatusConflict,
}

// fail writes err as an error envelope. Errors that are not meant for the
// caller are logged and answered with a plain "internal".
func (a *API) fail(w http.ResponseWriter, r *http.Request, err error) {
	var answer *apiError
	var refused *desk.Error
	switch {
	case errors.As(err, &answer):
	case errors.As(err, &refused):
		answer = &apiError{
			Status:  statusOfKind[refused.Kind],
			Code:    refused.Code,
			Message: refused.Message,
			Field:   refused.Field,
		}
	default:
		a.log.Printf("%s %s (%s): %v", r.Method, r.URL.Path, reqlog.ID(r), err)
		answer = &apiError{Status: http.StatusInternalServerError, Code: "internal", Message: "internal error"}
	}
	if answer.Status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", `Bearer realm="toolshed"`)
	}
	writeJSON(w, answer.Status, map[string]any{"error": answer})
}

// writeJSON writes v as the whole answer. An error here means the caller has
// gone away, there is nobody left to tell.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
}
