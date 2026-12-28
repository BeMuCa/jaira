package settings

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"

	"github.com/BeMuCa/jaira/core/gitwt"
)

// workflowsDir and gitlabCI are where GitHub and GitLab read a repository's
// CI from, relative to its top.
const (
	workflowsDir = ".github/workflows"
	gitlabCI     = ".gitlab-ci.yml"
)

// PullRequestCI reports whether a repository tests its pull requests: a
// GitHub workflow that runs on every push to one, or a GitLab pipeline. list
// names the files directly in a directory and read returns a file's content,
// "" without one, both relative to the top of the repository, so the caller
// decides whether a checkout or a commit is asked.
func PullRequestCI(list func(dir string) []string, read func(file string) string) bool {
	if strings.TrimSpace(read(gitlabCI)) != "" {
		return true
	}
	for _, name := range list(workflowsDir) {
		if ext := path.Ext(name); ext != ".yml" && ext != ".yaml" {
			continue
		}
		if onPullRequest(read(workflowsDir + "/" + name)) {
			return true
		}
	}
	return false
}

// onPullRequest reports whether a workflow runs for each new commit of a pull
// request. One that names its types without synchronize — a workflow for the
// merge, say, on closed — does not test the last commit.
func onPullRequest(workflow string) bool {
	var w struct {
		On any `yaml:"on"`
	}
	if yaml.Unmarshal([]byte(workflow), &w) != nil {
		return false
	}
	isPR := func(v any) bool { return v == "pull_request" || v == "pull_request_target" }
	switch on := w.On.(type) {
	case string:
		return isPR(on)
	case []any:
		for _, v := range on {
			if isPR(v) {
				return true
			}
		}
	case map[string]any:
		for event, v := range on {
			if !isPR(event) {
				continue
			}
			filter, _ := v.(map[string]any)
			switch types := filter["types"].(type) {
			case nil:
				return true
			case string:
				if types == "synchronize" {
					return true
				}
			case []any:
				for _, t := range types {
					if t == "synchronize" {
						return true
					}
				}
			}
		}
	}
	return false
}

// checkoutHasPullRequestCI asks PullRequestCI of the working tree root is in.
func checkoutHasPullRequestCI(root string) bool {
	top := gitwt.Top(root)
	if top == "" {
		top = root
	}
	return PullRequestCI(func(dir string) []string {
		entries, _ := os.ReadDir(filepath.Join(top, filepath.FromSlash(dir)))
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		return names
	}, func(file string) string {
		b, _ := os.ReadFile(filepath.Join(top, filepath.FromSlash(file)))
		return string(b)
	})
}
