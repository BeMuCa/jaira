package web

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"
)

// One repository that fails, hangs or panics is named; the others answer.
func TestSearchNamesTheRepoThatDidNotAnswer(t *testing.T) {
	f := newFixture(t, "good", "failing", "slow", "panicking")
	f.hub.SearchTimeout = 100 * time.Millisecond
	open := f.hub.Open
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	f.hub.Open = func(root string) (*Handle, error) {
		hd, err := open(root)
		if err != nil {
			return nil, err
		}
		name := baseName(root)
		hd.Search = func(ctx context.Context, q string, limit int) ([]SearchHit, bool, error) {
			switch name {
			case "failing":
				return nil, false, errors.New("disk gone")
			case "slow":
				<-release
			case "panicking":
				panic("boom")
			}
			return []SearchHit{
				{ID: "A", Title: q, UpdatedAt: time.Unix(1, 0)},
				{ID: "B", Title: q, UpdatedAt: time.Unix(2, 0)},
			}, true, nil
		}
		return hd, nil
	}
	f.hub.Reconcile()
	var got SearchResult
	f.get("/api/search?q="+url.QueryEscape("<b> 🎉"), &got)
	if len(got.Results) != 2 || got.Results[0].ID != "B" || got.Results[0].RepoName != "good" || got.Results[0].Title != "<b> 🎉" || !got.More {
		t.Errorf("results = %+v", got)
	}
	var named []string
	for _, e := range got.Errors {
		named = append(named, e.Repo)
	}
	if len(named) != 3 || named[0] != "failing" || named[1] != "panicking" || named[2] != "slow" {
		t.Errorf("errors = %+v", got.Errors)
	}
	var none SearchResult
	f.get("/api/search?q=%20%20", &none)
	if len(none.Results) != 0 || len(none.Errors) != 0 {
		t.Errorf("an empty query found %+v", none)
	}
}
