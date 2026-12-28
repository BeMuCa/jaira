// Package reqlog gives every web request an ID and writes the access log.
package reqlog

import (
	"context"
	"crypto/rand"
	"log"
	"net/http"
	"regexp"
	"runtime/debug"
	"strings"
)

// Header carries the request ID in both directions.
const Header = "X-Request-Id"

// A caller may bring its own ID, but nothing that could forge a log line.
var validID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

type contextKey struct{}

type info struct {
	id   string
	user string
}

// ID returns the ID of the request.
func ID(r *http.Request) string {
	if in, ok := r.Context().Value(contextKey{}).(*info); ok {
		return in.id
	}
	return ""
}

// SetUser notes the name of the token a request came with, for the access log.
func SetUser(r *http.Request, name string) {
	if in, ok := r.Context().Value(contextKey{}).(*info); ok {
		in.user = name
	}
}

// Wrap adds request IDs and the access log to next. A panic in a handler is
// logged and answered with status 500, so that one bad page does not take the
// desk down.
func Wrap(next http.Handler, l *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		in := &info{id: r.Header.Get(Header), user: "-"}
		if !validID.MatchString(in.id) {
			in.id = strings.ToLower(rand.Text()[:16])
		}
		w.Header().Set(Header, in.id)
		rec := &recorder{ResponseWriter: w}
		defer func() {
			if p := recover(); p != nil {
				l.Printf("panic in %s %s (%s): %v\n%s", r.Method, r.URL.Path, in.id, p, debug.Stack())
				if rec.status == 0 {
					http.Error(rec, "internal error", http.StatusInternalServerError)
				}
			}
			l.Printf("%s %q %d %dB user=%q id=%s", r.Method, r.URL.Path, rec.status, rec.size, in.user, in.id)
		}()
		next.ServeHTTP(rec, r.WithContext(context.WithValue(r.Context(), contextKey{}, in)))
	})
}

// recorder remembers the status and the size of an answer.
type recorder struct {
	http.ResponseWriter
	status int
	size   int
}

func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.size += n
	return n, err
}

// Unwrap gives http.ResponseController access to the original writer.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
