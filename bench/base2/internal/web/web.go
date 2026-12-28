// Package web serves the pages for the people at the desk: plain HTML that also
// works on the old tablet next to the drill press.
package web

import (
	"embed"
	"log"
	"net/http"

	"toolshed/internal/bus"
	"toolshed/internal/clock"
	"toolshed/internal/config"
	"toolshed/internal/desk"
	"toolshed/internal/store"
)

// maxForm is the size a submitted form may have.
const maxForm = 64 << 10

//go:embed static
var static embed.FS

// Site is the handler for all pages.
type Site struct {
	desk     *desk.Desk
	store    *store.Store
	cfg      *config.Config
	clock    clock.Clock
	log      *log.Logger
	pages    pageSet
	sessions *sessions
	items    *itemCache
	mux      *http.ServeMux
}

// New returns the site. It follows the item events on b.
func New(d *desk.Desk, st *store.Store, cfg *config.Config, c clock.Clock, b *bus.Bus, l *log.Logger) *Site {
	s := &Site{
		desk:     d,
		store:    st,
		cfg:      cfg,
		clock:    c,
		log:      l,
		pages:    parsePages(cfg),
		sessions: newSessions(c),
		items:    newItemCache(c),
		mux:      http.NewServeMux(),
	}
	b.Subscribe("item.*", s.items.drop)

	s.mux.Handle("GET /static/", http.FileServerFS(static))
	s.mux.HandleFunc("GET /login", s.showLogin)
	s.mux.HandleFunc("POST /login", s.login)
	s.mux.HandleFunc("POST /logout", s.form(s.logout))
	s.mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/items", http.StatusSeeOther)
	})
	s.mux.HandleFunc("GET /items", s.page(s.listItems))
	s.mux.HandleFunc("GET /items/{id}", s.page(s.showItem))
	s.mux.HandleFunc("GET /members", s.page(s.listMembers))
	s.mux.HandleFunc("GET /members/{id}", s.page(s.showMember))
	s.mux.HandleFunc("GET /loans", s.page(s.showLoans))
	s.mux.HandleFunc("POST /loans/lend", s.form(s.lend))
	s.mux.HandleFunc("POST /loans/return", s.form(s.takeBack))
	s.mux.HandleFunc("GET /", s.page(func(w http.ResponseWriter, r *http.Request, sess *session) {
		s.notFound(w, r, sess, "message.no_page", r.URL.Path)
	}))
	return s
}

// ServeHTTP implements http.Handler.
func (s *Site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Vary", "Accept-Language")
	s.mux.ServeHTTP(w, r)
}

// SweepSessions forgets the sessions that have expired.
func (s *Site) SweepSessions() { s.sessions.sweep() }
