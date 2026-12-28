package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"toolshed/internal/store"
)

// maxLimit is the largest page a caller can ask for.
const maxLimit = 200

// decode reads the body of a request into v. Fields that v does not have are
// refused, because they are nearly always a typing mistake.
func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return decodeError(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return decodeError(errors.Join(errors.New("unexpected text after the JSON object"), err))
	}
	return nil
}

func decodeError(err error) error {
	var tooLarge *http.MaxBytesError
	var wrongType *json.UnmarshalTypeError
	switch {
	case errors.As(err, &tooLarge):
		return errTooLarge
	case errors.As(err, &wrongType) && wrongType.Field == "":
		return badJSON("", "the body must be a JSON object")
	case errors.As(err, &wrongType):
		return badJSON(wrongType.Field, fmt.Sprintf("%s: a JSON %s does not fit here", wrongType.Field, wrongType.Value))
	case errors.Is(err, io.EOF):
		return badJSON("", "the body is empty")
	}
	// The json package has no type for this error, only the text.
	if name, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		name = strings.Trim(name, `"`)
		return badJSON(name, "unknown field "+name)
	}
	return badJSON("", "the body is not valid JSON")
}

// params reads query parameters and keeps the first error, so that a handler
// can read all of them and check once.
type params struct {
	values url.Values
	err    error
}

func query(r *http.Request) *params { return &params{values: r.URL.Query()} }

func (p *params) fail(name, message string) {
	if p.err == nil {
		p.err = badQuery(name, name+": "+message)
	}
}

func (p *params) text(name string) string { return strings.TrimSpace(p.values.Get(name)) }

// oneOf returns the parameter, or "" when it is not given.
func (p *params) oneOf(name string, allowed ...string) string {
	s := p.text(name)
	if s == "" {
		return ""
	}
	for _, a := range allowed {
		if s == a {
			return s
		}
	}
	p.fail(name, "must be one of "+strings.Join(allowed, ", "))
	return ""
}

// flag returns nil when the parameter is not given.
func (p *params) flag(name string) *bool {
	s := p.oneOf(name, "true", "false")
	if s == "" {
		return nil
	}
	yes := s == "true"
	return &yes
}

// window reads limit and cursor. The cursor belongs to one sort order.
func (p *params) window(defaultLimit int, sort string) store.Window {
	w := store.Window{Limit: defaultLimit}
	if s := p.text("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > maxLimit {
			p.fail("limit", fmt.Sprintf("must be between 1 and %d", maxLimit))
		}
		w.Limit = n
	}
	if s := p.text("cursor"); s != "" {
		after, ok := parseCursor(s, sort)
		if !ok {
			p.fail("cursor", "does not belong to this list")
		}
		w.After = after
	}
	return w
}

// makeCursor packs the sort order and the last ID of a page. Callers are told
// to treat it as an opaque text.
func makeCursor(sort, lastID string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(sort + "|" + lastID))
}

func parseCursor(s, sort string) (lastID string, ok bool) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return "", false
	}
	cursorSort, id, _ := strings.Cut(string(raw), "|")
	return id, id != "" && cursorSort == sort
}

// list is the answer of all list endpoints. NextCursor is "" on the last page.
type list[T any] struct {
	Data       []T    `json:"data"`
	Total      int    `json:"total"`
	NextCursor string `json:"next_cursor"`
}

func writeList[T any](w http.ResponseWriter, page store.Page[T], sort string, id func(T) string) {
	answer := list[T]{Data: page.Rows, Total: page.Total}
	if page.More {
		answer.NextCursor = makeCursor(sort, id(page.Rows[len(page.Rows)-1]))
	}
	writeJSON(w, http.StatusOK, answer)
}

// mapPage changes the rows of a page.
func mapPage[T, U any](page store.Page[T], change func(T) U) store.Page[U] {
	rows := make([]U, len(page.Rows))
	for i, row := range page.Rows {
		rows[i] = change(row)
	}
	return store.Page[U]{Rows: rows, Total: page.Total, More: page.More}
}

// listError turns the errors of a store query into errors of the caller.
func listError(err error) error {
	switch {
	case errors.Is(err, store.ErrBadCursor):
		return badQuery("cursor", "cursor: does not belong to this list")
	case errors.Is(err, store.ErrBadSort):
		return badQuery("sort", "sort: "+err.Error())
	}
	return err
}
