package pr

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// failedJobs is how many red jobs FailedTests reads the log of, and
// failedTests how many tests it names per job: enough to start on, in one
// line of a refusal.
const (
	failedJobs  = 3
	failedTests = 3
)

// failedTest finds the name of a failed test in a CI log: go test, pytest,
// cargo test, jest and vitest, and TAP.
var failedTest = regexp.MustCompile(`--- FAIL: (\S+)|\bFAILED (\S+::\S+)|\btest (\S+) \.\.\. FAILED|\bnot ok \d+ - (.+)|● (.+ › .+)|\bFAIL\s+(\S+ > .+)`)

type job struct {
	name string
	log  func() ([]byte, error)
}

// FailedTests names the red jobs of p's head commit and, where their log shows
// it, the tests that failed: "test (ubuntu-latest): TestExport". It is a help
// for whoever fixes it: what cannot be read is left out, and nil means that
// nothing could be named.
func FailedTests(run Run, look func(string) (string, error), dir string, st *Status, p PR) []string {
	forge, _, call, err := connect(run, look, dir)
	if err != nil {
		return nil
	}
	jobs := githubRed
	if forge == "gitlab" {
		jobs = gitlabRed
	}
	var out []string
	for i, j := range jobs(call, st.Repo, p) {
		name := j.name
		if i < failedJobs && j.log != nil {
			if b, err := j.log(); err == nil {
				if tests := testsIn(string(b)); len(tests) > 0 {
					name += ": " + strings.Join(tests, ", ")
				}
			}
		}
		out = append(out, name)
	}
	return out
}

func testsIn(log string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range failedTest.FindAllStringSubmatch(log, -1) {
		name := strings.TrimSpace(strings.Join(m[1:], ""))
		if seen[name] {
			continue
		}
		seen[name] = true
		if out = append(out, name); len(out) == failedTests {
			break
		}
	}
	return out
}

func githubRed(call func(...string) ([]byte, error), repo string, p PR) []job {
	var checks struct {
		Runs []struct {
			ID         int64  `json:"id"`
			Name       string `json:"name"`
			Conclusion string `json:"conclusion"`
		} `json:"check_runs"`
	}
	var status struct {
		Statuses []struct {
			Context string `json:"context"`
			State   string `json:"state"`
		} `json:"statuses"`
	}
	commit := "repos/" + repo + "/commits/" + p.HeadSHA
	if b, err := call("api", commit+"/check-runs?per_page=100"); err == nil {
		_ = json.Unmarshal(b, &checks)
	}
	if b, err := call("api", commit+"/status?per_page=100"); err == nil {
		_ = json.Unmarshal(b, &status)
	}
	var out []job
	for _, r := range checks.Runs {
		switch r.Conclusion {
		case "", "success", "neutral", "skipped":
			continue
		}
		// The id of a check run GitHub Actions made is the id of its job.
		out = append(out, job{r.Name, func() ([]byte, error) {
			return call("api", fmt.Sprintf("repos/%s/actions/jobs/%d/logs", repo, r.ID))
		}})
	}
	for _, s := range status.Statuses {
		if s.State == "failure" || s.State == "error" {
			out = append(out, job{name: s.Context})
		}
	}
	return out
}

func gitlabRed(call func(...string) ([]byte, error), repo string, p PR) []job {
	project := "projects/" + url.PathEscape(repo)
	var mr struct {
		Pipeline struct {
			ID      int64 `json:"id"`
			Project int64 `json:"project_id"`
		} `json:"head_pipeline"`
	}
	if b, err := call("api", fmt.Sprintf("%s/merge_requests/%d", project, p.Number)); err != nil || json.Unmarshal(b, &mr) != nil {
		return nil
	}
	// A fork's pipeline runs in the fork.
	if mr.Pipeline.Project != 0 {
		project = fmt.Sprintf("projects/%d", mr.Pipeline.Project)
	}
	var jobs []struct {
		ID           int64  `json:"id"`
		Name         string `json:"name"`
		AllowFailure bool   `json:"allow_failure"`
	}
	if b, err := call("api", fmt.Sprintf("%s/pipelines/%d/jobs?scope=failed&per_page=100", project, mr.Pipeline.ID)); err != nil || json.Unmarshal(b, &jobs) != nil {
		return nil
	}
	var out []job
	for _, j := range jobs {
		if j.AllowFailure {
			continue
		}
		out = append(out, job{j.Name, func() ([]byte, error) {
			return call("api", fmt.Sprintf("%s/jobs/%d/trace", project, j.ID))
		}})
	}
	return out
}
