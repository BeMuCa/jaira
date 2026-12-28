package httpapi

import (
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"toolshed/internal/config"
	"toolshed/internal/reqlog"
)

// route serves pattern with one endpoint per method. The method is looked up
// here and not in the mux, so that a wrong one gets an error envelope too.
func (a *API) route(pattern string, methods map[string]endpoint) {
	var allowed []string
	for method := range methods {
		allowed = append(allowed, method)
	}
	slices.Sort(allowed)
	allow := strings.Join(allowed, ", ")

	a.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		method := r.Method
		if method == http.MethodHead {
			method = http.MethodGet
		}
		ep, ok := methods[method]
		if !ok {
			w.Header().Set("Allow", allow)
			a.fail(w, r, errMethod)
			return
		}
		who, err := a.authorize(r, ep.role)
		if err == nil {
			err = checkParams(r, ep.params)
		}
		if err != nil {
			a.fail(w, r, err)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		if err := ep.handle(w, r, who); err != nil {
			a.fail(w, r, err)
		}
	})
}

// authorize checks the bearer token of the request and returns its entry in the
// settings.
func (a *API) authorize(r *http.Request, need config.Role) (config.Token, error) {
	scheme, secret, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") || secret == "" {
		return config.Token{}, errNoToken
	}
	token, ok := a.cfg.FindToken(strings.TrimSpace(secret))
	if !ok {
		return config.Token{}, errBadToken
	}
	reqlog.SetUser(r, token.Name)
	if !token.Role.Includes(need) {
		return config.Token{}, errRole(need)
	}
	return token, nil
}

// checkParams refuses query parameters the endpoint does not know. They are
// nearly always a typing mistake, and a filter that is silently ignored gives a
// wrong answer that looks right.
func checkParams(r *http.Request, known []string) error {
	given, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return badQuery("", "the query of the address cannot be read")
	}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if !slices.Contains(known, name) {
			return unknownParameter(name, known)
		}
	}
	return nil
}
