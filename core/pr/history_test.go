package pr

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestReadHistory(t *testing.T) {
	known := func(h string) bool { return h == "A3K9QP" || h == "B7XQ2M" }
	at := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	gh := `{"data":{"repository":{"pullRequests":{"nodes":[{"number":12,"title":"Export","mergedAt":"2026-12-26T10:00:00Z","headRefName":"feat/a3k9qp","commits":{"nodes":[{"commit":{"messageHeadline":"fix(B7XQ2M): x"}},{"commit":{"messageHeadline":"feat(UPDATE): y"}}]}}]},
	 "releases":{"nodes":[{"tagName":"v2.0.0","name":"Two","publishedAt":null,"isDraft":true},{"tagName":"v1.0.0","name":"One","publishedAt":"2026-12-26T10:00:00Z"}]}}}}`
	gl := func(rel rule) []rule {
		return []rule{
			{key: ghOrigin, out: "git@gitlab.com:me/jaira.git\n"},
			{key: "git config jaira.forge", err: exitErr{1, ""}},
			{key: "glab repo view", out: `{"id":7,"path_with_namespace":"me/jaira"}`},
			{key: "merge_requests?state=merged", out: `[{"iid":12,"title":"fix(B7XQ2M): Export","merged_at":"2026-12-26T10:00:00Z","source_branch":"feat/a3k9qp"}]`},
			rel,
		}
	}
	want := &History{
		Merged:   []MergedPR{{12, "Export", at, []string{"B7XQ2M", "A3K9QP"}}},
		Released: []Released{{"v1.0.0", "One", at}},
	}
	h, err := ReadHistory((&fake{rules: ghRules(gh)}).run, found, "/repo", known)
	if err != nil || !reflect.DeepEqual(h, want) {
		t.Errorf("github: %+v, %v", h, err)
	}
	want.Merged[0].Title = "fix(B7XQ2M): Export"
	h, err = ReadHistory((&fake{rules: gl(rule{key: "releases?", out: `[{"tag_name":"v9","name":"later","released_at":"2999-01-01T00:00:00Z"},{"tag_name":"v1.0.0","name":"One","released_at":"2026-12-26T10:00:00Z"}]`})}).run, found, "/repo", known)
	if err != nil || !reflect.DeepEqual(h, want) {
		t.Errorf("gitlab: %+v, %v", h, err)
	}
	// Releases switched off: the merges are still known, and the error too.
	h, err = ReadHistory((&fake{rules: gl(rule{key: "releases?", err: exitErr{1, "403"}})}).run, found, "/repo", known)
	if err == nil || h == nil || len(h.Merged) != 1 || len(h.Merged[0].Tickets) != 2 {
		t.Errorf("gitlab without releases: %+v, %v", h, err)
	}
	if h, err = ReadHistory((&fake{rules: ghRules(`{"errors":[{"message":"rate limit"}]}`)}).run, found, "/repo", known); h != nil || err == nil || !strings.Contains(err.Error(), "rate limit") {
		t.Errorf("github error: %+v, %v", h, err)
	}
}
