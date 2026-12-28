package settings

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/pr"
)

// workflowsDir and gitlabCI are where GitHub and GitLab read a repository's
// CI from, relative to its top.
const (
	workflowsDir = ".github/workflows"
	gitlabCI     = ".gitlab-ci.yml"
)

// PullRequestCI reports whether a repository on forge tests every pull request
// to branch: a GitHub workflow that runs on each push to one, or a GitLab
// pipeline. branch is "" where it is not known, and any branch filter matches
// then. list names the files directly in a directory and read returns a file's
// content, "" without one, both relative to the top of the repository, so the
// caller decides whether a checkout or a commit is asked.
func PullRequestCI(forge, branch string, list func(dir string) []string, read func(file string) string) bool {
	if forge == "gitlab" {
		return strings.TrimSpace(read(gitlabCI)) != ""
	}
	for _, name := range list(workflowsDir) {
		if ext := path.Ext(name); ext != ".yml" && ext != ".yaml" {
			continue
		}
		if onPullRequest(read(workflowsDir+"/"+name), branch) {
			return true
		}
	}
	return false
}

// onPullRequest reports whether a workflow runs for each new commit of every
// pull request to branch. Not counted: pull_request_target, which checks out
// the base and not the change; types without synchronize, such as a workflow
// for the merge on closed; a branches filter that leaves branch out; and paths,
// which skips the pull requests it does not name. paths-ignore counts: it
// leaves out only what the project says needs no tests.
func onPullRequest(workflow, branch string) bool {
	var w struct {
		On any `yaml:"on"`
	}
	if yaml.Unmarshal([]byte(workflow), &w) != nil {
		return false
	}
	const event = "pull_request"
	on, isMap := w.On.(map[string]any)
	if !isMap {
		return slices.Contains(words(w.On), event)
	}
	v, ok := on[event]
	if !ok {
		return false
	}
	filter, _ := v.(map[string]any)
	if types := filter["types"]; types != nil && !slices.Contains(words(types), "synchronize") {
		return false
	}
	if filter["paths"] != nil {
		return false
	}
	if branch == "" {
		return true
	}
	if in := filter["branches"]; in != nil {
		matched, ok := branchMatches(words(in), branch)
		return ok && matched
	}
	matched, ok := branchMatches(words(filter["branches-ignore"]), branch)
	return ok && !matched
}

// words is a YAML value that may be one string or a list of them.
func words(v any) []string {
	switch v := v.(type) {
	case string:
		return []string{v}
	case []any:
		var out []string
		for _, e := range v {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// branchPattern turns GitHub's branch pattern, quoted by regexp.QuoteMeta, into
// a regular expression: * stops at a slash and ** does not; ?, + and [] mean
// what they mean in one, and a backslash takes the meaning away.
var branchPattern = strings.NewReplacer(`\\`, `\`, `\*\*`, `.*`, `\*`, `[^/]*`, `\?`, `?`, `\+`, `+`, `\[`, `[`, `\]`, `]`)

// branchMatches applies a workflow's branch patterns in their order, the last
// match deciding; ! takes back. ok is false for a pattern that is none.
func branchMatches(patterns []string, branch string) (matched, ok bool) {
	for _, p := range patterns {
		p, not := strings.CutPrefix(p, "!")
		m, err := regexp.MatchString("^(?:"+branchPattern.Replace(regexp.QuoteMeta(p))+")$", branch)
		if err != nil {
			return false, false
		}
		if m {
			matched = !not
		}
	}
	return matched, true
}

// DefaultBranch is the name of origin's default branch in the working tree at
// top, "" when it is not known here: the branch whose pull requests decide
// whether TestsCI applies, to the lanes and to the merge gate alike.
func DefaultBranch(top string) string {
	return strings.TrimPrefix((&gitrepo.Repo{Dir: top}).OriginDefault(), "refs/remotes/origin/")
}

// noPullRequestCI says why the working tree root is in has no CI jaira can
// leave the whole suite to, "" when it has one.
func noPullRequestCI(root string) string {
	top := gitwt.Top(root)
	if top == "" {
		top = root
	}
	forge, err := pr.ForgeOf(pr.Exec, top, "")
	if err != nil {
		return "the CI of a pull request cannot be asked (" + err.Error() + ")"
	}
	if PullRequestCI(forge.Forge, DefaultBranch(top), func(dir string) []string {
		entries, _ := os.ReadDir(filepath.Join(top, filepath.FromSlash(dir)))
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		return names
	}, func(file string) string {
		b, _ := os.ReadFile(filepath.Join(top, filepath.FromSlash(file)))
		return string(b)
	}) {
		return ""
	}
	if forge.Forge == "gitlab" {
		return "this repository has no CI for pull requests (no " + gitlabCI + ")"
	}
	return "this repository has no CI for pull requests (no workflow in " + workflowsDir + " that runs on pull_request for every change to the default branch)"
}
