package pr

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// fakeForge answers gh and glab calls by the longest key the call contains.
func fakeForge(origin string, answers map[string]string) Run {
	return func(_, name string, args ...string) ([]byte, error) {
		line := name + " " + strings.Join(args, " ")
		if strings.HasPrefix(line, "git remote get-url origin") {
			return []byte(origin + "\n"), nil
		}
		best := ""
		for k := range answers {
			if strings.Contains(line, k) && len(k) > len(best) {
				best = k
			}
		}
		if best == "" {
			return nil, errors.New("unexpected: " + line)
		}
		return []byte(answers[best]), nil
	}
}

func TestFailedTestsNamesTheRedJobsAndTheirTests(t *testing.T) {
	look := func(string) (string, error) { return "/bin/x", nil }
	for _, c := range []struct {
		name, origin, repo string
		answers            map[string]string
		want               []string
	}{
		{"github", "https://github.com/o/r.git", "o/r", map[string]string{
			"repos/o/r/commits/abc/check-runs": `{"check_runs":[{"id":1,"name":"lint","conclusion":"success"},{"id":2,"name":"unit","conclusion":"failure"},{"id":3,"name":"slow","conclusion":"timed_out"},{"id":4,"name":"skip","conclusion":"skipped"}]}`,
			"repos/o/r/commits/abc/status":     `{"statuses":[{"context":"jenkins","state":"error"},{"context":"docs","state":"success"}]}`,
			"actions/jobs/2/logs":              "2026 --- FAIL: TestA (0.1s)\n2026     --- FAIL: TestA/sub (0.1s)\n2026 --- FAIL: TestA (0.1s)\n",
		}, []string{"unit: TestA, TestA/sub", "slow", "jenkins"}},
		{"gitlab", "https://gitlab.com/g/p.git", "g/p", map[string]string{
			"projects/g%2Fp/merge_requests/7": `{"head_pipeline":{"id":9,"project_id":33}}`,
			"projects/33/pipelines/9/jobs":    `[{"id":4,"name":"pytest"},{"id":5,"name":"flaky","allow_failure":true}]`,
			"projects/33/jobs/4/trace":        "FAILED tests/test_x.py::test_export - assert 1\n",
		}, []string{"pytest: tests/test_x.py::test_export"}},
		{"nothing readable", "https://github.com/o/r.git", "o/r", nil, nil},
	} {
		got := FailedTests(fakeForge(c.origin, c.answers), look, "", &Status{Repo: c.repo}, PR{Number: 7, HeadSHA: "abc"})
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A pipeline counts only for the commit it ran on: GitLab names the older one
// until a new one is created, which it never is after [skip ci].
func TestGitLabCIIsTheHeadCommitsOwn(t *testing.T) {
	look := func(string) (string, error) { return "/bin/x", nil }
	for _, c := range []struct{ name, sha, parents, want string }{
		{"the head's own", "new", "", "success"},
		{"an older commit's", "old", `["older"]`, "pending"},
		{"the merged result", "merge", `["target","new"]`, "success"},
		{"a commit that cannot be read", "gone", "", "pending"},
	} {
		answers := map[string]string{
			"glab repo view":   `{"path_with_namespace":"g/p","id":1}`,
			"api user":         `{"username":"me"}`,
			"merge_requests/7": `{"iid":7,"state":"opened","sha":"new","head_pipeline":{"status":"success","sha":"` + c.sha + `","project_id":33}}`,
		}
		for _, k := range []string{"/discussions", "/reviewers", "/commits?per_page"} {
			answers["merge_requests/7"+k] = `[]`
		}
		if c.parents != "" {
			answers["projects/33/repository/commits/"+c.sha] = `{"parent_ids":` + c.parents + `}`
		}
		st, err := Read(fakeForge("https://gitlab.com/g/p.git", answers), look, Query{Number: 7})
		if err != nil {
			t.Fatal(err)
		}
		if got := st.PRs[0].CI; got != c.want {
			t.Errorf("%s: CI %q, want %q", c.name, got, c.want)
		}
	}
}
