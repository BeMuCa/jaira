package pr

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
)

// MergedPR is one pull request that was merged.
type MergedPR struct {
	Number  int
	Title   string
	At      time.Time
	Tickets []string
}

// Released is one release the forge published.
type Released struct {
	Tag  string
	Name string
	At   time.Time
}

// History is what the forge says was merged and released lately, in no
// particular order: the 100 merged pull requests touched last and the 20
// newest releases.
type History struct {
	Merged   []MergedPR
	Released []Released
}

const historyQuery = `query($owner:String!,$name:String!){
 repository(owner:$owner,name:$name){
 pullRequests(states:MERGED,first:100,orderBy:{field:UPDATED_AT,direction:DESC}){nodes{number title mergedAt headRefName commits(first:100){nodes{commit{messageHeadline}}}}}
 releases(first:20,orderBy:{field:CREATED_AT,direction:DESC}){nodes{tagName name publishedAt isDraft}}}}`

// ReadHistory asks the forge of the repository in dir, settled as Read
// settles it, for its merged pull requests and its releases. known reports
// whether a handle is a ticket of this board (Query.Known). An error beside a
// history means that it is not whole.
func ReadHistory(run Run, look func(string) (string, error), dir string, known func(string) bool) (*History, error) {
	forge, origin, call, err := connect(run, look, dir)
	if err != nil {
		return nil, err
	}
	read := gitlabHistory
	if forge == "github" {
		read = githubHistory
	}
	h, err := read(call, origin)
	if h == nil {
		return nil, err
	}
	for i := range h.Merged {
		h.Merged[i].Tickets = slices.DeleteFunc(h.Merged[i].Tickets, func(t string) bool { return !known(t) })
	}
	return h, err
}

func githubHistory(call func(...string) ([]byte, error), origin string) (*History, error) {
	repo, _, err := githubTarget(call, origin)
	if err != nil {
		return nil, err
	}
	owner, name, ok := ownerName(repo)
	if !ok {
		return nil, fmt.Errorf("gh repo view: %q is not owner/name", repo)
	}
	out, err := call("api", "graphql", "-f", "owner="+owner, "-f", "name="+name, "-f", "query="+historyQuery)
	if err != nil {
		return nil, err
	}
	var a struct {
		Data *struct {
			Repository *struct {
				PullRequests struct {
					Nodes []struct {
						Number      int       `json:"number"`
						Title       string    `json:"title"`
						MergedAt    time.Time `json:"mergedAt"`
						HeadRefName string    `json:"headRefName"`
						Commits     struct {
							Nodes []struct {
								Commit struct {
									MessageHeadline string `json:"messageHeadline"`
								} `json:"commit"`
							} `json:"nodes"`
						} `json:"commits"`
					} `json:"nodes"`
				} `json:"pullRequests"`
				Releases struct {
					Nodes []struct {
						TagName     string    `json:"tagName"`
						Name        string    `json:"name"`
						PublishedAt time.Time `json:"publishedAt"`
						IsDraft     bool      `json:"isDraft"`
					} `json:"nodes"`
				} `json:"releases"`
			} `json:"repository"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(out, &a); err != nil {
		return nil, fmt.Errorf("gh api graphql: unreadable answer: %v", err)
	}
	if len(a.Errors) > 0 {
		return nil, fmt.Errorf("gh api graphql: %s", a.Errors[0].Message)
	}
	if a.Data == nil || a.Data.Repository == nil {
		return nil, fmt.Errorf("gh api graphql: no repository %s", repo)
	}
	h := &History{}
	for _, n := range a.Data.Repository.PullRequests.Nodes {
		var subjects []string
		for _, c := range n.Commits.Nodes {
			subjects = append(subjects, c.Commit.MessageHeadline)
		}
		h.Merged = append(h.Merged, MergedPR{n.Number, n.Title, n.MergedAt, ticketsOf(subjects, n.HeadRefName)})
	}
	for _, r := range a.Data.Repository.Releases.Nodes {
		if !r.IsDraft {
			h.Released = append(h.Released, Released{r.TagName, r.Name, r.PublishedAt})
		}
	}
	return h, nil
}

// gitlabHistory names a merge request's tickets by its title and branch only:
// the list carries no commits, and one more call each would be a hundred.
func gitlabHistory(call func(...string) ([]byte, error), origin string) (*History, error) {
	repo, _, err := gitlabTarget(call, origin)
	if err != nil {
		return nil, err
	}
	get := func(path string, into any) error {
		path = "projects/" + url.PathEscape(repo) + path
		out, err := call("api", path)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(out, into); err != nil {
			return fmt.Errorf("glab api %s: unreadable answer: %v", path, err)
		}
		return nil
	}
	var mrs []struct {
		IID          int       `json:"iid"`
		Title        string    `json:"title"`
		MergedAt     time.Time `json:"merged_at"`
		SourceBranch string    `json:"source_branch"`
	}
	if err := get("/merge_requests?state=merged&per_page=100&order_by=updated_at", &mrs); err != nil {
		return nil, err
	}
	h := &History{}
	for _, m := range mrs {
		h.Merged = append(h.Merged, MergedPR{m.IID, m.Title, m.MergedAt, ticketsOf([]string{m.Title}, m.SourceBranch)})
	}
	var rels []struct {
		TagName    string    `json:"tag_name"`
		Name       string    `json:"name"`
		ReleasedAt time.Time `json:"released_at"`
	}
	if err := get("/releases?per_page=20", &rels); err != nil {
		// A project can have its releases switched off; its merges still count.
		return h, err
	}
	for _, r := range rels {
		if r.ReleasedAt.After(time.Now()) {
			continue // announced, not out yet
		}
		h.Released = append(h.Released, Released{r.TagName, strings.TrimSpace(r.Name), r.ReleasedAt})
	}
	return h, nil
}
