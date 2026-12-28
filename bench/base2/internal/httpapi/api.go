// Package httpapi serves the JSON API under /api/v1. The endpoints are
// described in docs/api.md.
package httpapi

import (
	"log"
	"net/http"
	"slices"

	"toolshed/internal/config"
	"toolshed/internal/desk"
	"toolshed/internal/store"
)

// maxBody is the size a request body may have.
const maxBody = 64 << 10

// API answers the requests of other programs.
type API struct {
	desk  *desk.Desk
	store *store.Store
	cfg   *config.Config
	log   *log.Logger
	mux   *http.ServeMux
}

// endpoint handles a request that passed the checks of route. A returned error
// is written as an error envelope.
type endpoint struct {
	role   config.Role
	handle handler
	params []string // the query parameters it knows, all others are refused
}

// handler answers a request that came with the token who.
type handler func(w http.ResponseWriter, r *http.Request, who config.Token) error

// listParams are the parameters that every list has.
var listParams = []string{"limit", "cursor", "sort"}

// read returns an endpoint for everybody with a token.
func read(h handler, params ...string) endpoint { return endpoint{config.RoleRead, h, params} }

// readList is read for a list, with the names of its filters.
func readList(h handler, filters ...string) endpoint {
	return read(h, slices.Concat(listParams, filters)...)
}

// New returns the handler for /api/ and /healthz.
func New(d *desk.Desk, st *store.Store, cfg *config.Config, l *log.Logger) *API {
	a := &API{desk: d, store: st, cfg: cfg, log: l, mux: http.NewServeMux()}
	a.route("/api/v1/items", map[string]endpoint{
		http.MethodGet:  readList(a.listItems, "q", "category", "tag", "available", "retired"),
		http.MethodPost: {role: config.RoleAdmin, handle: a.createItem},
	})
	a.route("/api/v1/items/{id}", map[string]endpoint{http.MethodGet: read(a.getItem)})
	a.route("/api/v1/items/{id}/log", map[string]endpoint{http.MethodGet: readList(a.itemLog)})
	a.route("/api/v1/members", map[string]endpoint{
		http.MethodGet:  readList(a.listMembers, "q", "tier", "blocked", "forgotten"),
		http.MethodPost: {role: config.RoleDesk, handle: a.createMember},
	})
	a.route("/api/v1/members/{id}", map[string]endpoint{http.MethodGet: read(a.getMember)})
	a.route("/api/v1/members/{id}/log", map[string]endpoint{http.MethodGet: readList(a.memberLog)})
	a.route("/api/v1/members/{id}/forget", map[string]endpoint{
		http.MethodPost: {role: config.RoleAdmin, handle: a.forgetMember},
	})
	a.route("/api/v1/loans", map[string]endpoint{
		http.MethodGet:  readList(a.listLoans, "status", "item", "member"),
		http.MethodPost: {role: config.RoleDesk, handle: a.createLoan},
	})
	a.route("/api/v1/loans/{id}", map[string]endpoint{http.MethodGet: read(a.getLoan)})
	a.route("/api/v1/loans/{id}/return", map[string]endpoint{
		http.MethodPost: {role: config.RoleDesk, handle: a.returnLoan},
	})
	a.route("/api/v1/loans/{id}/renew", map[string]endpoint{
		http.MethodPost: {role: config.RoleDesk, handle: a.renewLoan},
	})
	a.route("/api/v1/reports/overdue", map[string]endpoint{http.MethodGet: read(a.overdueReport, "format")})
	a.route("/api/v1/reports/revenue", map[string]endpoint{http.MethodGet: read(a.revenueReport, "format", "from", "to")})
	a.route("/api/v1/reports/usage", map[string]endpoint{http.MethodGet: read(a.usageReport, "format", "from", "to")})
	a.mux.HandleFunc("GET /healthz", a.health)
	a.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		a.fail(w, r, errNoEndpoint)
	})
	return a
}

// ServeHTTP implements http.Handler.
func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.mux.ServeHTTP(w, r) }

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "seq": a.store.Seq()})
}
