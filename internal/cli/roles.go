package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/board"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/gitwt"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/pr"
	"github.com/BeMuCa/jaira/core/role"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// newRolesCmd groups the role prompts the binary ships.
//
// Lanes carry the instructions for a step; roles carry the instructions for the
// worker that performs steps. The lanes already travel with the repository, so
// a teammate who clones gets the board — this is what gets them the drivers too.
func newRolesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "roles",
		Short: "The agent role prompts this binary ships",
		Long: `Roles are the agent prompts that drive a board: a teamlead who talks to you, a
worker who carries a ticket through every lane itself — or, with "dispatch":
"lanes" in ~/.jaira/settings.json, a dispatcher who carries it lane by lane —
and the agents they hand lanes to. They are compiled into this binary, and
'jaira roles install' writes them into your agent's skills directory.`,
	}
	cmd.AddCommand(newRolesListCmd(), newRolesInstallCmd(), newRolesPRGateCmd(), newRolesForgeCmd(), newRolesTestsCmd())
	return cmd
}

func newRolesListCmd() *cobra.Command {
	var base string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the role prompts built into this binary",
		Long: `Lists the role prompts built into this binary, and which one a teamlead
starts for a whole ticket: the "dispatch" setting in ~/.jaira/settings.json.
"worker" (the default) starts jaira-worker, one agent through every lane, with
only a lane marked context: fresh handed to a new one; "lanes" starts
jaira-dispatcher, one new agent per lane. --json carries it as dispatch and
dispatch_role.

It also says which model the cockpit's explain and discuss chats start on:
the board's own .jaira/chat-model first, then "chat-model" in settings.json —
carried as chat_model, empty for the account's own default, and where it came
from as chat_model_source.

And which command the roles run their Python scripts with: JAIRA_PYTHON first,
then "python" in settings.json, else python3 — carried as python, and where it
came from as python_source. A command, so "uv run python" works too.

And whether workers of this project may run on another machine: the "server"
entry in settings.json names the machine as Herdr knows it, how many workers
may run there at once, and the clone there for each project, by the folder name
of its main checkout here:
  "server": {"machine": "build", "max-workers": 2,
             "projects": {"shop": "~/projects/shop"}}
Carried as server (machine, clone, max_workers, refused); refused says why not,
and then the rest is empty. Without an entry everything runs here.

And how many tickets may have an agent open on this machine at once, over all
repositories: "max-workers" in settings.json, a whole number. spawn.sh starts
none past it and says who holds the places. Carried as workers (max, 0 for no
limit; refused, what is wrong with the entry; dir, where the places are kept).

And who touches the repository's version and changelog: "teamlead" when the
board's .jaira/release says so — one line, committed, shared with everybody
on the board — and "worker" otherwise, every ticket bringing its own as the
repository's instructions say. Carried as release, and where it came from as
release_source.

And which tests the lanes run: "affected" when the board's .jaira/tests says so
— only the tests of what a ticket changes and the quick checks .jaira/tests-always
names, one command per line, and the whole suite once before a person accepts
the last ticket — "ci" when it says so, the whole suite then only in the CI of
the pull request, and "affected" in its place where the repository has none —
and "all" otherwise, the whole suite in the first round of the testing lane.
Carried as tests, tests_source, which names a value that is none of them, and
tests_rule, the rule in words. 'jaira roles tests' sets it.

And which model, at which effort, each agent starts on: the orchestrator (the
teamlead), the worker (the session that carries a ticket through its lanes),
and the strong and cheap lanes by their tier. The board's .jaira/models names
them, one line each and committed, "worker sonnet high"; then "models" in
settings.json on this machine; else the account default, an empty model. Cheap
without an entry follows worker. Carried as orchestrator_model,
orchestrator_effort and orchestrator_model_source, and the same for worker,
strong and cheap.

And who opens a pull request: "agent" when the board's .jaira/pr says so —
an agent then opens it itself once every ticket on the branch is in done
('jaira roles pr-gate' checks that),
asks for the reviewer .jaira/pr-reviewer names and answers one round of
comments — and "person" otherwise, an agent pushing the branch and handing
the create line back. "none" when .jaira/pr says so: the project takes no
pull requests, and a branch whose tickets are all in done lands on the
default branch with a fast-forward push ('jaira roles pr-gate' checks that
too). Carried as pr, pr_source and pr_reviewer. And when:
"signoff" when the board's .jaira/pr-when says so — the pull request opens
once every ticket is in signoff, and its review round has to be finished
before done — and "done" otherwise. Carried as pr_when and pr_when_source.
Merging and approving stay a person's either way.

All three are read as the base holds them — the branch work arrives on —
never off this checkout's disk, which may be a branch's own word for itself:
--base <ref>, else origin's default branch (origin/HEAD, origin/main,
origin/master). Where the checkout's .jaira/pr says something else, the
source says so. Without any base the disk is read, and the source says that.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			roles, err := role.Builtins()
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			// Here rather than in a command of its own: the teamlead reads
			// this list to know what it can start, and which of two it starts
			// for a ticket is the same question.
			cur := settings.Load()
			root := bestEffortRoot()
			chat, chatSource := cur.ChatModelFor(root)
			py, pySource := cur.PythonCommand()
			release, releaseSource := settings.ReleaseFor(root)
			tests, testsSource, testsRule := settings.TestsHere(root)
			checkout := cmp.Or(gitwt.MainCheckout(root), root)
			machine, clone, maxWorkers, serverWhy := cur.ServerFor(cmp.Or(gitwt.Top(checkout), checkout))
			pr, prSource, reviewer, prWhen, prWhenSource, err := boardArrival(root, base)
			if err != nil {
				return err
			}
			limit, limitWhy := settings.WorkerLimit()
			if g.jsonOut {
				arr := make([]map[string]any, 0, len(roles))
				for _, r := range roles {
					arr = append(arr, map[string]any{
						"id": r.ID, "description": r.Description,
						"files": r.Files,
					})
				}
				out := map[string]any{
					"roles": arr, "dispatch": cur.DispatchMode(), "dispatch_role": cur.DispatchRole(),
					"chat_model": chat, "chat_model_source": chatSource,
					"python": py, "python_source": pySource,
					"release": release, "release_source": releaseSource,
					"tests": tests, "tests_source": testsSource, "tests_rule": testsRule,
					"pr": pr, "pr_source": prSource, "pr_reviewer": reviewer,
					"pr_when": prWhen, "pr_when_source": prWhenSource,
					"server": map[string]any{
						"machine": machine, "clone": clone,
						"max_workers": maxWorkers, "refused": serverWhy,
					},
					"workers": map[string]any{
						"max": limit, "refused": limitWhy,
						// Forward slashes: spawn.sh reads it, in Git Bash too.
						"dir": filepath.ToSlash(settings.WorkersDir()),
					},
				}
				for _, k := range settings.ModelKeys {
					m, source := cur.ModelFor(root, k)
					out[k+"_model"], out[k+"_effort"], out[k+"_model_source"] = m.Model, m.Effort, source
				}
				return emit(w, out)
			}
			fmt.Fprintf(w, "%-24s %s\n", "ID", "DESCRIPTION")
			for _, r := range roles {
				fmt.Fprintf(w, "%-24s %s\n", r.ID, board.FirstSentence(r.Description))
			}
			fmt.Fprintf(w, "\ndispatch: %s — a ticket handed to an agent goes to /%s (\"dispatch\" in %s)\n",
				cur.DispatchMode(), cur.DispatchRole(), settings.Path())
			fmt.Fprintf(w, "chat model: %s — what the cockpit's explain and discuss chats start on (%s)\n",
				cmp.Or(chat, "account default"), chatSource)
			fmt.Fprintf(w, "python: %s — what the roles run their Python scripts with (%s)\n", py, pySource)
			fmt.Fprintf(w, "release: %s — who touches the version and the changelog (%s)\n", release, releaseSource)
			fmt.Fprintf(w, "tests: %s — which tests the lanes run (%s)\n", tests, testsSource)
			fmt.Fprintf(w, "pr: %s — who opens a pull request (%s); reviewer: %s; opens in: %s (%s)\n",
				pr, prSource, cmp.Or(reviewer, "none"), prWhen, prWhenSource)
			// Said only to whoever wrote an entry: without one nothing changes.
			switch {
			case limitWhy != "":
				fmt.Fprintf(w, "workers: none can start — %s\n", limitWhy)
			case limit > 0:
				fmt.Fprintf(w, "workers: up to %d tickets at once on this machine, all repositories together (\"max-workers\" in %s)\n",
					limit, settings.Path())
			}
			switch {
			case serverWhy == "":
				fmt.Fprintf(w, "server: %s — up to %d workers may run there, clone %s (\"server\" in %s)\n",
					machine, maxWorkers, clone, settings.Path())
			case len(cur.Server) > 0:
				fmt.Fprintf(w, "server: none for this project — %s\n", serverWhy)
			}
			for _, k := range settings.ModelKeys {
				m, source := cur.ModelFor(root, k)
				fmt.Fprintf(w, "%s model: %s (%s)\n", k, m, source)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&base, "base", "", "read .jaira/pr, pr-when and pr-reviewer as this commit holds them (default: origin's default branch)")
	return cmd
}

func newRolesForgeCmd() *cobra.Command {
	var fallback string
	cmd := &cobra.Command{
		Use:   "forge",
		Short: "Say whether origin is on GitHub or GitLab, and how gh or glab is told it",
		Long: `Says which forge the repository's origin is on, github or gitlab, and the
address gh or glab is given for it. git config jaira.forge wins; else the host
of origin decides. An alias of ~/.ssh/config is looked up with 'ssh -G',
which connects to nothing, and the address then names the real host. Works
without a board.

--json carries forge, repo (the address; empty without an origin) and host
(set where the tool also needs --hostname). Exit 3, reason no_forge, where
nothing names a forge.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			on, err := pr.ForgeOf(prRun, g.dir, fallback)
			if err != nil {
				return prFailure(err)
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), on)
			}
			fmt.Fprintln(cmd.OutOrStdout(), strings.TrimSpace(on.Forge+" "+on.Repo))
			return nil
		},
	}
	cmd.Flags().StringVar(&fallback, "default", "", "github or gitlab: the answer where neither jaira.forge nor origin names one")
	return cmd
}

func newRolesPRGateCmd() *cobra.Command {
	var land, merge bool
	cmd := &cobra.Command{
		Use:   "pr-gate <base>",
		Short: "Say whether an agent may open, land or merge this branch's pull request",
		Long: `Says whether an agent may open the pull request of the checked-out branch
against <base> — the default branch of the repository it goes to, as
<remote>/<branch>. Exit 0 only when .jaira/pr says agent or none in <base> itself, at
least one commit in <base>..HEAD names a ticket in its subject
(type(A3K9QP): ...), and every ticket named that is still on the board sits
in its board's terminal lane — or, where .jaira/pr-when says signoff, in the
lane signoff or any lane after it up to the terminal one. Both files are
read as <base> holds them, not off the branch's disk: a branch cannot open
its own gate by committing them, and a board whose .jaira/ is not shared yet
keeps a person opening it. A ticket filed into the logbook is past done and
holds nothing up; one in the archive (rejected) or nowhere here (a typo, an
unfetched ref) holds it. Anything else exits 3 and says which ticket holds
it.

jaira-role-pr runs this before it opens a pull request on its own, so the
rule does not rest on a role's text alone. A person who invokes the role
needs no gate: their invocation is the decision.

Where .jaira/pr says none the same gate decides whether the branch may land
on <base> without a pull request: every ticket in the terminal lane, and
.jaira/pr-when is not read — with no pull request there is no review on one
to wait for. And every commit in <base>..HEAD must name a ticket — a merge
only when it carries content of its own: nobody reads the branch after the
gate, so a commit no ticket owns would land unseen. --json carries may_open,
pr, pr_when and tickets; a refusal is the usual error, its reason
pr_person, no_ticket, no_signoff_lane, unreadable, pending or, under none,
unnamed.

--land asks the landing question alone: exit 0 only where <base> itself
says none. jaira-role-pr lands only behind it, so a branch that commits
.jaira/pr none over a base saying agent or person never lands on the agent
rules — reason not_none.

--merge asks whether an agent may merge the pull request already open:
exit 0 only where <base>'s .jaira/land says agent — one line, committed,
read as <base> holds it like .jaira/pr — and every ticket named on the
branch is in its board's terminal lane. .jaira/pr and .jaira/pr-when are not
read. Every commit in <base>..HEAD must name a ticket, as under none.
Anything else exits 3, reason not_agent, no_ticket, unnamed, unreadable or
pending, and the person merges. --json carries may_merge and tickets.

Where .jaira/tests says ci, in <base> or in this checkout, --merge asks the forge first, on every
board: the pull request's CI has to be green, and for the commit checked out
here. Until then it exits 3, reason ci_red — the failed jobs and tests are named
— ci_running, ci_none, ci_other_commit or ci_no_pull_request, and nobody
merges. A repository without a CI for pull requests is not held; one with such a
CI on a forge jaira cannot name is, reason no_forge, until git config
jaira.forge names it.

Where <base> holds .jaira/ship-tests, --merge and --land also want the full
suite of a shipment run for the code checked out here ('jaira ship test'),
reason ship_untested.

While the person is away and has given the mandate ('jaira mandate --help'), an
agent may open and merge where .jaira/pr says person and .jaira/land says nothing:
every ticket on the branch has to be in done and to belong to that person (reason
not_owner), and a merge needs the green CI of the last commit on every board, a
repository without a CI included. The CI is asked as well for every ticket the
teamlead accepted that way, whoever merges it later. A board that says none takes
no pull request then either, and --land leaves such a ticket to the person at a
terminal (reason accepted_away). --json says by_mandate.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// An installed land.sh reads both streams from the first '{' on: with
			// the not_fetched line there it offers a merge the gate refused.
			saidNotFetched = true
			s, err := openStore()
			if err != nil {
				return err
			}
			repo := &gitrepo.Repo{Dir: s.WorkTree()}
			named, err := repo.TicketsNamed(args[0])
			if errors.Is(err, gitrepo.ErrNoSuchRef) {
				return fail(ExitUsage, "no_such_ref", "pr-gate: %q is no commit here — fetch the remote first", args[0])
			}
			if err != nil {
				return err
			}
			// Both board files are read as the base holds them, never off
			// the disk of the branch being judged: a branch that commits
			// .jaira/pr saying agent, or a pr-when of signoff, would
			// otherwise open its own gate. A change to either takes effect
			// once it has been merged into the base.
			if land && merge {
				return fail(ExitUsage, "usage", "pr-gate: --land and --merge ask two different questions; pass one")
			}
			// Merging is its own permission, read off <base> like the rest:
			// .jaira/pr says who opens a pull request, .jaira/land whether an
			// agent may merge one. The pull request exists already, so who
			// opens it is not asked, and pr-when is not read: a merge waits
			// for done whatever the pull request was opened on.
			var pr, then string
			acts := actsForPerson(s)
			byMandate := false
			if merge {
				mayLand := settings.LandIn(repo.FileAt(args[0], settings.BoardLandPath(".")))
				byMandate = !mayLand && acts
				if err := ciHoldsMerge(s.Root, repo, args[0], byMandate || len(acceptedAway(s, named)) > 0); err != nil {
					return err
				}
				if !mayLand && !byMandate {
					// Agent on this checkout's disk only is a file not yet
					// committed on the base, as for pr_person below.
					if b, err := os.ReadFile(settings.BoardLandPath(s.Root)); err == nil && settings.LandIn(string(b)) {
						return fail(ExitValidation, "not_agent",
							"pr-gate --merge: .jaira/land says agent here, but not in %s — it takes effect once it is committed there; until then a person merges; hand the merge line back", args[0])
					}
					return fail(ExitValidation, "not_agent",
						"pr-gate --merge: .jaira/land in %s does not say agent — a person merges; hand the merge line back", args[0])
				}
				then = "hand the merge line back"
			} else {
				pr = settings.PRIn(repo.FileAt(args[0], settings.BoardPRPath(".")))
				// Landing is decided by the base alone: what this checkout's
				// .jaira/pr says — and roles list reports — may be the branch's
				// own word for itself.
				if land && pr != settings.PRNone {
					return fail(ExitValidation, "not_none",
						"pr-gate --land: .jaira/pr in %s says %s, not none — nothing lands without a pull request here; push the branch and stop", args[0], pr)
				}
				// Neither a person nor a CI looked at what the teamlead accepted for
				// one who was away, and here nothing would before it arrives.
				if away := acceptedAway(s, named); land && len(away) > 0 && !byPerson() {
					return fail(ExitValidation, "accepted_away",
						"pr-gate --land: %s: %s, and no CI checks a branch that lands without a pull request — it waits for the person, who runs this at a terminal; push the branch and stop",
						strings.Join(away, ", "), ticket.AcceptedAwayText)
				}
				// The two questions stay apart: without --land the gate answers
				// only whether an agent may open a pull request, and a base that
				// takes none never gets one, whatever the branch says.
				if !land && pr == settings.PRNone {
					return fail(ExitValidation, "no_pull_requests",
						"pr-gate: .jaira/pr in %s says none — this board takes no pull requests; land with 'jaira roles pr-gate --land %s'", args[0], args[0])
				}
				byMandate = pr == settings.PRPerson && acts
				if pr == settings.PRPerson && !byMandate {
					// This checkout saying otherwise is a file not yet committed
					// on the base, not a board that wants a person: say that, and
					// not a create line the board does not want.
					if local := board.PRModeFor(s.Root); local != settings.PRPerson {
						return fail(ExitValidation, "pr_person",
							"pr-gate: .jaira/pr says %s here, but not in %s — it takes effect once it is committed there (on a board not shared yet, 'jaira share' first); until then a person opens the pull request", local, args[0])
					}
					return fail(ExitValidation, "pr_person",
						"pr-gate: .jaira/pr in %s says neither agent nor none — a person opens the pull request; hand the create line back", args[0])
				}
				// What the agent does on a no: hand the create line back where a
				// person opens pull requests; under none there is no such line.
				then = "hand the create line back"
				if pr == settings.PRNone {
					then = "push the branch and stop"
				}
			}
			if len(named) == 0 {
				return fail(ExitValidation, "no_ticket",
					"pr-gate: no commit in %s..HEAD names a ticket — nobody accepted anything on this branch; %s", args[0], then)
			}
			// Under none nobody reads the branch after the gate: a pull
			// request would show a commit that names no ticket to a person
			// before it merges, a fast-forward push shows it to nobody. So
			// every commit must belong to a ticket a person accepted. An
			// agent's merge is the same: nobody reads the pull request again
			// between the acceptance and the merge.
			if pr == settings.PRNone || merge {
				unnamed, err := repo.UnnamedCommits(args[0])
				if err != nil {
					return err
				}
				if len(unnamed) > 0 {
					return fail(ExitValidation, "unnamed",
						"pr-gate: %d commit(s) in %s..HEAD name no ticket, and nobody would see them before they land — %s; name a ticket in each, type(<ID>): ... — a revert too, as fix(<ID>): revert <what> (git rebase -i, reword) — or %s",
						len(unnamed), args[0], strings.Join(unnamed, "; "), then)
				}
			}
			// A ticket file that cannot be read is not a ticket filed away:
			// it would drop out of the list and look past done. A problem
			// naming a handle of this branch fails the gate closed; one
			// about another ticket of the board is not this branch's.
			all, err := s.List()
			var pe *ticket.PartialError
			if errors.As(err, &pe) {
				for _, p := range pe.Problems {
					for _, h := range named {
						if strings.Contains(p, h) {
							return fail(ExitValidation, "unreadable",
								"pr-gate: %s cannot be read, so whether it is accepted cannot be told — %s; fix it, or %s", h, p, then)
						}
					}
				}
			} else if err != nil {
				return err
			}
			if byMandate {
				if err := namedAreTheirs(s, named, then); err != nil {
					return err
				}
			}
			when := settings.PRWhenIn(repo.FileAt(args[0], settings.BoardPRWhenPath(".")))
			// Without a pull request there is no review on one to wait for:
			// under none the branch lands on the default branch, and only a
			// person's acceptance in done is the go-ahead for that.
			if pr == settings.PRNone || merge || byMandate {
				when = settings.PRWhenDone
			}
			// reached is, per board, every lane a ticket may sit in for the
			// pull request to open: the terminal lane, and under signoff
			// also signoff and whatever lies between it and the terminal.
			// A parking lane ordered after the terminal one is not among
			// them: blocked work has not reached anything.
			reached := map[string]map[string]bool{}
			var pending []string
			for _, h := range named {
				onBoard := false
				for _, t := range all {
					if ticket.Handle(t.ID) != h {
						continue
					}
					onBoard = true
					b := lane.BoardOf(t)
					ok, known := reached[b]
					if !known {
						if ok, err = lanesReached(s, b, when); err != nil {
							return err
						}
						reached[b] = ok
					}
					if !ok[t.Status] {
						pending = append(pending, h+" ("+t.Status+")")
					}
				}
				// Off the board, a handle counts only where the logbook holds
				// it: filed there from done. Archived means rejected, and
				// unknown may be a typo in a scope or a ticket on a ref
				// nobody fetched — neither was accepted by anyone.
				if !onBoard {
					if where := filedWhere(s, h); where != "logbook" {
						pending = append(pending, h+" ("+where+")")
					}
				}
			}
			if len(pending) > 0 {
				if pr == settings.PRNone {
					then = "push the branch and stop; it lands once they are"
				}
				return fail(ExitValidation, "pending",
					"pr-gate: not every ticket on the branch is in %s — %s; %s", when, strings.Join(pending, ", "), then)
			}
			if merge || land {
				if err := shipTested(s, repo, args[0], named); err != nil {
					return err
				}
			}
			w := cmd.OutOrStdout()
			if merge {
				if g.jsonOut {
					return emit(w, map[string]any{"may_merge": true, "tickets": named, "by_mandate": byMandate})
				}
				if byMandate {
					fmt.Fprintf(w, "pr-gate: the teamlead may merge it for the person, who is away and gave the mandate — every ticket on the branch is in done: %s\n", strings.Join(named, ", "))
					return nil
				}
				fmt.Fprintf(w, "pr-gate: an agent may merge it — .jaira/land says agent and every ticket on the branch is in done: %s\n", strings.Join(named, ", "))
				return nil
			}
			if g.jsonOut {
				return emit(w, map[string]any{"may_open": true, "pr": pr, "pr_when": when, "tickets": named, "by_mandate": byMandate})
			}
			if pr == settings.PRNone {
				fmt.Fprintf(w, "pr-gate: no pull request on this board — the branch may land on %s with a fast-forward push; every ticket on it is in done: %s\n", args[0], strings.Join(named, ", "))
				return nil
			}
			fmt.Fprintf(w, "pr-gate: an agent may open it — every ticket on the branch is in %s: %s\n", when, strings.Join(named, ", "))
			return nil
		},
	}
	cmd.Flags().BoolVar(&land, "land", false, "exit 0 only where <base> says none: the branch may land without a pull request")
	cmd.Flags().BoolVar(&merge, "merge", false, "exit 0 only where <base>'s .jaira/land says agent and every ticket on the branch is in done: an agent may merge the pull request")
	return cmd
}

// acceptedAway are the tickets among named that the teamlead accepted for a person
// who was away. One that cannot be read is refused further down.
func acceptedAway(s *ticket.Store, named []string) []string {
	var out []string
	for _, h := range named {
		if t, _, err := s.LoadAnywhere(h); err == nil && !t.AcceptedAway.IsZero() {
			out = append(out, h)
		}
	}
	return out
}

// namedAreTheirs refuses a branch that carries a ticket of somebody else: the
// mandate is one person's, for their own tickets.
func namedAreTheirs(s *ticket.Store, named []string, then string) error {
	me := coreidentity.Own(s.Root)
	var foreign []string
	for _, h := range named {
		t, _, err := s.LoadAnywhere(h)
		if err != nil {
			continue // nowhere here: the lanes below refuse it
		}
		owner := strings.TrimSpace(t.Assignee)
		if !slices.ContainsFunc(me, func(a string) bool { return coreidentity.Same(a, owner) }) {
			foreign = append(foreign, h+" ("+cmp.Or(peopleList().Canonical(owner), "nobody")+")")
		}
	}
	if len(foreign) > 0 {
		return fail(ExitValidation, "not_owner",
			"pr-gate: the mandate covers only the tickets of the person who gave it, and the branch carries others — %s; if one of these is a name of theirs too, they add it as a line to ~/.jaira/identity; %s", strings.Join(foreign, ", "), then)
	}
	return nil
}

// filedWhere says where a handle that is not on the board lives: "logbook",
// "archive" (rejected), or "unknown" — not here at all.
func filedWhere(s *ticket.Store, handle string) string {
	_, path, err := s.LoadAnywhere(handle)
	switch {
	case err != nil:
		return "unknown"
	case strings.HasPrefix(path, s.LogbookDir()+string(filepath.Separator)):
		return "logbook"
	case strings.HasPrefix(path, s.ArchiveDir()+string(filepath.Separator)):
		return "archive"
	}
	return "unknown"
}

// lanesReached is the set of lanes on board b in which a ticket counts as
// far enough along for the pull request to open under when.
func lanesReached(s *ticket.Store, b, when string) (map[string]bool, error) {
	lanes, err := boardLanes(s, b)
	if err != nil {
		return nil, err
	}
	term := lanes.Terminal()
	if term == nil {
		return nil, fail(ExitValidation, "no_terminal_lane", "pr-gate: board %q has no terminal lane, so nothing on it is ever done", cmp.Or(b, "default"))
	}
	from := term.ID
	if when == settings.PRWhenSignoff {
		from = settings.PRWhenSignoff
	}
	out := map[string]bool{}
	in := false
	for _, l := range lanes.Lanes {
		in = in || l.ID == from
		if in {
			out[l.ID] = true
		}
		if l.ID == term.ID {
			break
		}
	}
	if !out[term.ID] {
		return nil, fail(ExitValidation, "no_signoff_lane",
			"pr-gate: .jaira/pr-when says signoff, but board %q has no lane signoff before its terminal lane — fix the file or the board", cmp.Or(b, "default"))
	}
	return out, nil
}

func newRolesInstallCmd() *cobra.Command {
	var project, global, force bool
	var into, agentName string
	cmd := &cobra.Command{
		Use:   "install --project|--global|--into <dir> [--agent <name>]",
		Short: "Write the role prompts into a skills directory",
		Long: `Writes every built-in role as <skills>/<role-id>/SKILL.md, together with any
files the role ships beside its prompt, the jaira skill as <skills>/jaira/SKILL.md
(not a role: it teaches the agent the CLI), and the jaira-cockpit mod as
<skills>/jaira-cockpit/ — a Claude Code plugin folder, which Claude Code loads
by itself from the next session on (from .claude/skills once you trust the
workspace). It keeps a teamlead chat readable and shows what waits on the
board; /cockpit inside Claude Code lists what it does.

--project writes into the agent's skills directory in this repository, so the
roles arrive with a clone. --global writes into the agent's personal skills
directory, for every repository you work in. --into names a skills directory
instead, for an agent jaira does not know.

--agent names the agent to install for, and so the directory: claude by
default, into .claude/skills or ~/.claude/skills. --agent copilot writes into
.github/skills with --project and ~/.copilot/skills with --global, and leaves
the cockpit out, which only Claude Code loads. Copilot also reads
.claude/skills and .agents/skills in a repository and ~/.agents/skills at home:
when the roles already sit in one of those, nothing is written, because a
second copy would register every role twice. --agent and --into exclude each
other: --into already names the directory.

A file you have edited is never replaced. It is left exactly as it is and
reported, and the command exits 3 so a script can tell "installed" from
"installed except the ones you changed"; --force replaces it. Left alone also
means frozen: every later jaira skips it the same way, so no fix or
improvement to that file reaches you until --force puts the built-in one back.
Keep your own changes where a role reads them instead — spawn.sh, for one,
calls the repository's .jaira/worktree-setup rather than being edited. A file already
identical to the built-in one is not an edit — a second run reports it as
unchanged and exits 0. Neither is a file identical to a version an earlier
jaira shipped: it is replaced and reported as updated, without --force.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			// --project opens the store below; it must not warn about the skills it is installing.
			updateInProgress = true
			defer func() { updateInProgress = false }()
			agent, ok := role.AgentNamed(agentName)
			if !ok {
				return fail(ExitUsage, "usage", "unknown agent %q; known agents: %s", agentName, role.AgentNames())
			}
			var target, root string
			var also []string
			switch {
			case into != "":
				if project || global {
					return fail(ExitUsage, "usage", "--into replaces --project and --global; pass one of the three")
				}
				if cmd.Flags().Changed("agent") {
					return fail(ExitUsage, "usage", "--into names the directory itself; pass --agent with --project or --global")
				}
				target = into
			case project == global:
				return fail(ExitUsage, "usage", "choose exactly one of --project, --global or --into")
			case global:
				dir, rest, err := agent.GlobalTarget()
				if err != nil {
					return err
				}
				target, also = dir, rest
			default:
				s, err := openStore()
				if err != nil {
					return err
				}
				root = s.Root
				target, also = agent.ProjectTarget(root)
			}

			// The roles already sitting where this agent reads them is an
			// install that is finished, not one to repeat beside it.
			present, err := role.InstalledIn(also)
			if err != nil {
				return err
			}
			if present != "" {
				// Without the command a later upgrade runs --agent copilot
				// again, is told the same thing, and the copy it reads stays old.
				update, err := role.UpdateCommand(present, root, global)
				if err != nil {
					return err
				}
				w := cmd.OutOrStdout()
				if g.jsonOut {
					return emit(w, map[string]any{
						"agent": agent.Name, "directory": target, "already_in": present,
						"update": update, "installed": []map[string]any{}, "skipped": false,
					})
				}
				fmt.Fprintf(w, "%s already reads the roles in %s; nothing written to %s — update them there with '%s'\n",
					agent.Name, present, target, update)
				return nil
			}

			results, err := agent.Install(target, force, false)
			if err != nil {
				return err
			}
			return reportRoleInstall(cmd, agent.Name, target, results)
		},
	}
	cmd.Flags().BoolVar(&project, "project", false, "write into the agent's skills directory in this repository ("+role.Dirs(false)+")")
	cmd.Flags().BoolVar(&global, "global", false, "write into the agent's personal skills directory ("+role.Dirs(true)+")")
	cmd.Flags().StringVar(&into, "into", "", "write into this skills directory instead")
	cmd.Flags().StringVar(&agentName, "agent", role.DefaultAgent, "the agent to install for: "+role.AgentNames())
	cmd.Flags().BoolVar(&force, "force", false, "replace a file you have edited")
	return cmd
}

func reportRoleInstall(cmd *cobra.Command, agent, target string, results []role.Result) error {
	w := cmd.OutOrStdout()
	skipped := role.SkippedAny(results)
	if g.jsonOut {
		if err := emit(w, map[string]any{"agent": agent, "directory": target, "installed": roleResultsJSON(results), "skipped": skipped}); err != nil {
			return err
		}
	} else {
		printRoleResults(w, target, results, false)
	}
	if skipped {
		// A refusal, not a failure: everything else was installed, and the
		// files left alone were left alone on purpose.
		return fail(ExitValidation, "edited", "some roles were edited here and left alone; --force to replace them")
	}
	return nil
}

// roleResultsJSON is one entry per file, as 'roles install --json' lists them.
func roleResultsJSON(results []role.Result) []map[string]any {
	arr := make([]map[string]any, 0, len(results))
	for _, r := range results {
		arr = append(arr, map[string]any{
			"role": r.Role, "path": r.Path, "action": string(r.Action),
		})
	}
	return arr
}

// printRoleResults writes the text report of one install. With dry the lines
// say what would happen instead of what did.
func printRoleResults(w io.Writer, target string, results []role.Result, dry bool) {
	counts := map[role.Action]int{}
	for _, r := range results {
		counts[r.Action]++
		// Only the actions that changed or withheld something are worth a line
		// each; a run that writes nothing new should be quiet.
		switch r.Action {
		case role.Written, role.Updated, role.Overwritten:
			if dry {
				verb := map[role.Action]string{role.Written: "write", role.Updated: "update", role.Overwritten: "overwrite"}[r.Action]
				fmt.Fprintf(w, "would %s %s\n", verb, r.Path)
			} else {
				fmt.Fprintf(w, "%s %s\n", r.Action, r.Path)
			}
		case role.Skipped:
			fmt.Fprintf(w, "%s %s (edited here; --force to replace)\n", r.Action, r.Path)
		}
	}
	fmt.Fprintf(w, "%d written, %d updated, %d unchanged, %d skipped, %d overwritten\n",
		counts[role.Written], counts[role.Updated], counts[role.Unchanged], counts[role.Skipped], counts[role.Overwritten])
	fmt.Fprintf(w, "roles in %s\n", target)
}

// boardArrival reads .jaira/pr, .jaira/pr-reviewer and .jaira/pr-when as the
// base holds them — the gate reads them there, so that is what decides —
// with the source of the first saying where it came from and, where this
// checkout's own file says something else, that this branch changes it.
// base is the ref given, else origin's default branch; with neither, the
// files are read off this disk and the source says so.
func boardArrival(root, base string) (pr, prSource, reviewer, prWhen, prWhenSource string, err error) {
	repo := &gitrepo.Repo{Dir: root}
	// A base named on the command line that is no commit here is an error,
	// never a reason to read the disk: the disk may be the branch's own word.
	if base != "" && (root == "" || !repo.IsCommit(base)) {
		return "", "", "", "", "", fail(ExitValidation, "no_such_ref",
			"roles list: --base %q is no commit here — fetch the remote first", base)
	}
	shown := base
	if root != "" && base == "" {
		// Full ref names: a local branch called origin/main must not stand
		// in for the remote one.
		base = repo.OriginDefault()
		shown = strings.TrimPrefix(base, "refs/remotes/")
	}
	if root == "" || base == "" || !repo.IsCommit(base) {
		pr, prSource = settings.PRFor(root)
		if pr != settings.PRPerson && root != "" && !repo.Tracks(settings.BoardPRPath(".")) {
			prSource = "from .jaira/pr on this disk only — not committed, so 'jaira roles pr-gate' does not see it yet: commit it (on a board not shared yet, 'jaira share' first)"
		} else if root != "" {
			prSource += " — read off this disk: no base to read it from (origin's default branch, or --base)"
		}
		prWhen, prWhenSource = settings.PRWhenFor(root)
		reviewer = settings.PRReviewerFor(root)
	} else {
		content := repo.FileAt(base, settings.BoardPRPath("."))
		pr = settings.PRIn(content)
		switch {
		case pr != settings.PRPerson || board.PRWordIn(content) == settings.PRPerson:
			prSource = "from .jaira/pr in " + shown + ", the base"
		case board.PRWordIn(content) == "":
			prSource = "the default — no .jaira/pr in " + shown + ", the base"
		default:
			prSource = fmt.Sprintf("the default — .jaira/pr in %s, the base, says %q, which is neither agent nor none", shown, board.PRWordIn(content))
		}
		// Against the merge base, not the base: a branch cut before the base
		// got its file changes nothing, it only lacks what a merge brings.
		changed := false
		if local := board.PRModeFor(root); local != pr {
			from := settings.PRPerson
			if mb := repo.MergeBase(base, "HEAD"); mb != "" {
				from = settings.PRIn(repo.FileAt(mb, settings.BoardPRPath(".")))
			}
			changed = local != from
		}
		if local := board.PRModeFor(root); changed {
			prSource += fmt.Sprintf("; this branch changes .jaira/pr to %s, which counts once it is in %s", local, shown)
			if !repo.Tracks(settings.BoardPRPath(".")) {
				prSource += " (not committed here; on a board not shared yet, 'jaira share' first)"
			}
		}
		prWhen, prWhenSource = settings.PRWhenIn(repo.FileAt(base, settings.BoardPRWhenPath("."))), "the default"
		if prWhen == settings.PRWhenSignoff {
			prWhenSource = "from .jaira/pr-when in " + shown + ", the base"
		}
		reviewer = settings.PRReviewerIn(repo.FileAt(base, settings.BoardPRReviewerPath(".")))
	}
	if pr == settings.PRNone {
		prWhen, prWhenSource = settings.PRWhenDone, "no pull request under .jaira/pr none"
	}
	return pr, prSource, reviewer, prWhen, prWhenSource, nil
}
