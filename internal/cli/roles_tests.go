package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/pr"
	"github.com/BeMuCa/jaira/core/settings"
)

func newRolesTestsCmd() *cobra.Command {
	var limit string
	cmd := &cobra.Command{
		Use:   "tests [all|affected|ci]",
		Short: "Show or set which tests the lanes of this board run",
		Long: `Shows which tests the lanes and roles run on this board, or sets it for
everybody on it: the value is written to .jaira/tests, which is committed.

  all       the whole suite in the first round of the testing lane (the default)
  affected  only the tests of what a ticket changes and the commands
            .jaira/tests-always names; the whole suite once, before the last
            ticket of a branch is accepted
  ci        like affected, but the whole suite runs only in the CI of the pull
            request; 'jaira roles pr-gate --merge' then refuses until that CI is
            green for the last commit. --limit is how long the tests of one
            package may take here, 5m without it; what takes longer is the CI's

In a repository without a CI for pull requests — no GitHub workflow that runs on
pull_request, no .gitlab-ci.yml — or with .jaira/pr saying none, ci applies as
affected, and this command says so.

--json carries tests (what applies), tests_set (what the file asks for),
tests_rule and tests_source.`,
		Args: maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if limit != "" && (len(args) == 0 || args[0] != settings.TestsCI) {
				return fail(ExitUsage, "usage", "tests: --limit belongs to ci — jaira roles tests ci --limit %s", limit)
			}
			if len(args) == 1 {
				if _, _, ok := settings.TestsIn(strings.TrimSpace(args[0] + " " + limit)); !ok {
					if limit != "" {
						return fail(ExitUsage, "usage", "tests: --limit %q is no time — write it as 10m or 90s", limit)
					}
					return fail(ExitUsage, "usage", "tests: %q is neither all, affected nor ci", args[0])
				}
				if err := settings.SetBoardTests(s.Root, args[0], limit); err != nil {
					return err
				}
			}
			set, setLimit := settings.BoardTests(s.Root)
			mode, source, _ := settings.TestsFor(s.Root)
			always, _ := settings.TestsAlways(s.Root) // an error is in source
			rule := settings.TestsRule(mode, always, setLimit)
			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, map[string]any{"tests": mode, "tests_set": set, "tests_rule": rule, "tests_source": source})
			}
			fmt.Fprintf(w, "tests: %s (%s) — %s\n", mode, source, rule)
			if len(args) == 1 {
				fmt.Fprintln(w, "commit .jaira/tests, so everybody on the board works by it")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&limit, "limit", "", "with ci: how long the tests of one package may take here, such as 10m (default 5m)")
	return cmd
}

// ciHoldsMerge refuses a merge under .jaira/tests ci until the CI of the pull
// request is green for the commit checked out here: it is the only run of the
// whole suite there is. Both files are read as base holds them, like the rest
// of the gate, so a branch can neither turn the mode off nor take the
// workflows away to get past it.
func ciHoldsMerge(repo *gitrepo.Repo, base string) error {
	mode, _, _ := settings.TestsIn(repo.FileAt(base, settings.BoardTestsPath(".")))
	if mode != settings.TestsCI || settings.PRIn(repo.FileAt(base, settings.BoardPRPath("."))) == settings.PRNone {
		return nil
	}
	top := &gitrepo.Repo{Dir: gitwt.Top(repo.Dir)}
	if !settings.PullRequestCI(
		func(dir string) []string { return top.FilesAt(base, dir) },
		func(file string) string { return top.FileAt(base, file) },
	) {
		return nil
	}
	branch, err := currentBranch(repo.Dir)
	if err != nil {
		return err
	}
	out, err := prRun(repo.Dir, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	head := strings.TrimSpace(string(out))
	st, err := pr.Read(prRun, prLook, pr.Query{Dir: repo.Dir, Branch: branch})
	if err != nil {
		return prFailure(err)
	}
	const rule = "pr-gate --merge: .jaira/tests says ci, so the CI of the pull request is the one run of the whole suite — "
	if len(st.PRs) == 0 {
		return fail(ExitValidation, "ci_no_pull_request", rule+"%s has no open pull request in %s", branch, st.Repo)
	}
	for _, p := range st.PRs {
		switch {
		case p.HeadSHA != head:
			return fail(ExitValidation, "ci_other_commit", rule+"%s stands at %s on the forge and at %s here: push or pull, then wait for its CI",
				pr.Label(p), gitrepo.ShortSHA(p.HeadSHA), gitrepo.ShortSHA(head))
		case p.CI == "failure":
			red := strings.Join(pr.FailedTests(prRun, prLook, repo.Dir, st, p), "; ")
			if red == "" {
				red = p.URL
			}
			return fail(ExitValidation, "ci_red", rule+"it is red for %s: %s", gitrepo.ShortSHA(head), red)
		case p.CI == "pending":
			return fail(ExitValidation, "ci_running", rule+"it is still running for %s", gitrepo.ShortSHA(head))
		case p.CI != "success":
			return fail(ExitValidation, "ci_none", rule+"nothing ran for %s", gitrepo.ShortSHA(head))
		}
	}
	return nil
}
