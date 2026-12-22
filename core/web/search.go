package web

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// SearchHit is one ticket the search over all repositories found. Board is ""
// for the default board; Place is board, ref, logbook,
// archive or rejected.
type SearchHit struct {
	Repo      string    `json:"repo"`
	RepoName  string    `json:"repo_name"`
	Board     string    `json:"board"`
	ID        string    `json:"id"`
	Handle    string    `json:"handle"`
	Title     string    `json:"title"`
	Lane      string    `json:"lane"`
	Place     string    `json:"place"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SearchError names a repository that did not answer.
type SearchError struct {
	Repo  string `json:"repo"`
	Error string `json:"error"`
}

// SearchResult is GET /api/search. More says at least one repository had more
// hits than it was allowed to send.
type SearchResult struct {
	Results []SearchHit   `json:"results"`
	More    bool          `json:"more"`
	Errors  []SearchError `json:"errors"`
}

// searchPerRepo is how many hits one repository sends, newest first.
const searchPerRepo = 50

// handleSearch runs q over every listed repository at once. A repository that
// cannot be opened, or takes longer than SearchTimeout, is named and the
// others still answer.
func (h *Hub) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	out := SearchResult{Results: []SearchHit{}, Errors: []SearchError{}}
	if q == "" {
		writeJSON(w, http.StatusOK, out)
		return
	}
	wait := h.SearchTimeout
	if wait <= 0 {
		wait = 5 * time.Second
	}
	h.mu.RLock()
	entries := make([]*repoEntry, 0, len(h.order))
	for _, k := range h.order {
		if e := h.repos[k]; e != nil {
			entries = append(entries, e)
		}
	}
	h.mu.RUnlock()

	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, e := range entries {
		e.mu.Lock()
		hd, broken := e.handle, e.err
		e.mu.Unlock()
		if hd == nil || broken != "" || hd.Search == nil {
			if broken != "" {
				out.Errors = append(out.Errors, SearchError{Repo: e.name, Error: broken})
			}
			continue
		}
		wg.Add(1)
		go func(e *repoEntry, search func(context.Context, string, int) ([]SearchHit, bool, error)) {
			defer wg.Done()
			type answer struct {
				hits []SearchHit
				more bool
				err  error
			}
			// Ends with the request or after wait: a search nobody waits for
			// stops instead of queueing ahead of the repository's board reads.
			ctx, cancel := context.WithTimeout(r.Context(), wait)
			defer cancel()
			done := make(chan answer, 1) // buffered: a late answer is dropped, not waited for
			go func() {
				a, err := recoverRepo(func() (answer, error) {
					hits, more, err := search(ctx, q, searchPerRepo)
					return answer{hits: hits, more: more}, err
				})
				a.err = err
				done <- a
			}()
			var a answer
			select {
			case a = <-done:
			case <-ctx.Done():
				a.err = errors.New("took too long to answer")
			}
			mu.Lock()
			defer mu.Unlock()
			if a.err != nil {
				out.Errors = append(out.Errors, SearchError{Repo: e.name, Error: a.err.Error()})
				return
			}
			for _, hit := range a.hits {
				hit.Repo, hit.RepoName = e.key, e.name
				out.Results = append(out.Results, hit)
			}
			out.More = out.More || a.more
		}(e, hd.Search)
	}
	wg.Wait()
	slices.SortFunc(out.Results, func(a, b SearchHit) int {
		return cmp.Or(b.UpdatedAt.Compare(a.UpdatedAt), cmp.Compare(a.ID, b.ID))
	})
	slices.SortFunc(out.Errors, func(a, b SearchError) int { return cmp.Compare(a.Repo, b.Repo) })
	writeJSON(w, http.StatusOK, out)
}
