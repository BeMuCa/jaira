package web

import (
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"toolshed/internal/clock"
	"toolshed/internal/config"
	"toolshed/internal/reqlog"
)

const (
	cookieName = "toolshed_session"
	// sessionLength covers a day at the desk, so nobody is logged out with a
	// queue at the door.
	sessionLength = 12 * time.Hour
)

// session is a logged-in browser.
type session struct {
	user    string
	csrf    string
	expires time.Time
}

// sessions are kept in memory only: after a restart everybody logs in again.
type sessions struct {
	clock clock.Clock

	mu   sync.Mutex
	byID map[string]*session
}

func newSessions(c clock.Clock) *sessions {
	return &sessions{clock: c, byID: map[string]*session{}}
}

func (s *sessions) start(user string) (id string) {
	id = rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byID[id] = &session{user: user, csrf: rand.Text(), expires: s.clock.Now().Add(sessionLength)}
	return id
}

func (s *sessions) find(r *http.Request) *session {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sess := s.byID[cookie.Value]
	if sess == nil || !s.clock.Now().Before(sess.expires) {
		return nil
	}
	return sess
}

func (s *sessions) end(r *http.Request) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.byID, cookie.Value)
	}
}

func (s *sessions) sweep() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.clock.Now()
	for id, sess := range s.byID {
		if !now.Before(sess.expires) {
			delete(s.byID, id)
		}
	}
}

// pageFunc handles a request of a logged-in person.
type pageFunc func(w http.ResponseWriter, r *http.Request, sess *session)

// page sends visitors without a session to the login and brings them back
// afterwards.
func (s *Site) page(h pageFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := s.sessions.find(r)
		if sess == nil {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		reqlog.SetUser(r, sess.user)
		w.Header().Set("Cache-Control", "no-store")
		h(w, r, sess)
	}
}

// form is page for submitted forms. It checks the CSRF token.
func (s *Site) form(h pageFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := s.sessions.find(r)
		if sess == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		reqlog.SetUser(r, sess.user)
		r.Body = http.MaxBytesReader(w, r.Body, maxForm)
		if err := r.ParseForm(); err != nil {
			s.message(w, r, sess, http.StatusBadRequest, "message.bad_request", "message.bad_form")
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("csrf")), []byte(sess.csrf)) != 1 {
			s.message(w, r, sess, http.StatusForbidden, "message.expired", "message.try_again")
			return
		}
		h(w, r, sess)
	}
}

type loginPage struct {
	Next  string
	Error string
}

func (s *Site) showLogin(w http.ResponseWriter, r *http.Request) {
	s.renderLogin(w, r, http.StatusOK, localPath(r.URL.Query().Get("next")), "")
}

// renderLogin shows the form again after an error, which is a key of the
// catalogue.
func (s *Site) renderLogin(w http.ResponseWriter, r *http.Request, status int, next, problem string) {
	lang := language(r)
	page := loginPage{Next: next}
	if problem != "" {
		page.Error = lang.Text(problem)
	}
	s.render(w, r, nil, status, "login", lang.Text("login.title"), page)
}

func (s *Site) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxForm)
	if err := r.ParseForm(); err != nil {
		s.message(w, r, nil, http.StatusBadRequest, "message.bad_request", "message.bad_form")
		return
	}
	next := localPath(r.PostForm.Get("next"))
	token, ok := s.cfg.FindToken(strings.TrimSpace(r.PostForm.Get("token")))
	if !ok {
		s.renderLogin(w, r, http.StatusUnauthorized, next, "login.unknown")
		return
	}
	reqlog.SetUser(r, token.Name)
	if !token.Role.Includes(config.RoleDesk) {
		s.renderLogin(w, r, http.StatusForbidden, next, "login.wrong_role")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    s.sessions.start(token.Name),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *Site) logout(w http.ResponseWriter, r *http.Request, _ *session) {
	s.sessions.end(r)
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// localPath returns next if it is a path on this site and the item list
// otherwise, so that a link cannot send people elsewhere after the login.
func localPath(next string) string {
	u, err := url.Parse(next)
	if err != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(next, "/") ||
		strings.HasPrefix(next, "//") || strings.Contains(next, `\`) {
		return "/items"
	}
	return next
}
