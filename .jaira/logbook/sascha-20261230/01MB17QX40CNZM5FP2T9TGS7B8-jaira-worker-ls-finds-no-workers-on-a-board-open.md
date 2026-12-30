---
id: 01MB17QX40CNZM5FP2T9TGS7B8
title: jaira worker ls finds no workers on a board opened through a symlink into its repository
status: done
ready: true
creator: Sascha
goal: "The worker commands look into the clone's own .git directory, however the board's path is spelled."
context: |-
  gitCommonDir (internal/cli/workers.go:417) joins git's relative answer to --git-common-dir onto the path as typed. Is that path a symlink to a subdirectory of the repository, '..' is taken from the link's parent, and the result is a directory outside the clone.
  Example: jaira -C <symlink to the board> worker ls says 'No workers here' with exit 0 while workers run. The same function feeds the 'already starting' claim (workers.go:205), worker logs/stop/start (workers.go:403) and workers_overview.go:381.
  Found on 2026-12-29 by the bug hunt of DF2AND; the fault is older. gitref.Repo.CommonDir, new with DF2AND, already does it right and could be called instead.
definition-of-done: "worker ls, logs and stop find the same workers through the real path and through a symlink to the board; test over root, subdirectory and worktree, each also through a symlink"
tags: []
blocked-by: []
related: []
follows: 01MB0MK6K7FS529RGHABDF2AND
commits:
  - 6600f88aa9f1c91dcc08676d11ed2ef4102fe8a8
  - 8cd4f2d5363bba44f6bc698e5767381303e34fff
  - 248936118211490758c4b629a0820e64d8af5c2e
  - f6d0d31fcf9ee67f1013cff00e1c7f05673cbab1
created-at: 2026-12-29T15:47:13Z
updated-at: 2026-12-30T12:33:36Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-4135583
claimed-at: 2026-12-30T05:37:16Z
outcome-what: "gitCommonDir (internal/cli/workers.go) asks gitref.Repo.CommonDir instead of joining git's relative answer onto the typed path"
outcome-why: "through a symlink to a subdirectory '..' was taken from the link's parent, so worker commands saw no workers"
outcome-resolves: "DoD 1: TestWorkerCommandsThroughSymlinks; all callers of gitCommonDir are fixed by the one change"
executed-by: sonnet-5-6 medium
review-summary: "The worker commands now ask git for the clone's .git folder in a way that also works when the board's path goes through a symlink (the shared CommonDir that resolves the link first). Where the typed path leads out of its working tree (a link from elsewhere into a subdirectory), start and continue now use the real path; otherwise the typed path stays, so worktrees are still placed where earlier starts put them. Release note and two tests added; no script changed in the end."
review-gaps: |-
  note: limit: through a link from outside into a subdirectory, a new start now places the worktree beside the real repository; one an older jaira made beside the link is not found again (start fails loudly, nothing lost, git worktree remove clears it)
  note: elsewhere: from a symlink to a subdirectory without its own .jaira no command finds the board (ticket.Discover walks the typed path), there before this change
  note: elsewhere: a direct spawn.sh call with a link to a subdirectory as root still resolves .git textually (core/role/builtin/jaira-dispatcher/scripts/spawn.sh:236,330,354,679), there before this change; jaira itself passes the tree top
test-verdict: "pass: affected tests green (core/role TestWorker*|TestSpawn*|installed files, internal/cli HerePath|Worker|Clone|Elsewhere|Continue|Overview, wintrap, vet); whole suite not run yet"
hunt-verdict: "pass: bughunt done at 248936118 (4th reading, 0 findings); earlier blockers fixed; 1 edge note for the person; no secrets hunter: no permissions, secrets or outbound data touched"
round: 3
back-from: testing
back-by: lane
back-count: 2
review-verdict: "accept: the definition of done is met and no blocker found; touched tests, wintrap and vet green on 248936118; whole suite not run (waits for the run before acceptance)"
review-round: 3
review-verdict-gaps: |-
  note: limit: through a link from outside into a subdirectory, a new start now places the worktree beside the real repository; one an older jaira made beside the link is not found again (start fails loudly, nothing lost, git worktree remove clears it)
  note: elsewhere: from a symlink to a subdirectory without its own .jaira no command finds the board (ticket.Discover walks the typed path), there before this change
  note: elsewhere: a direct spawn.sh call with a link to a subdirectory as root still resolves .git textually (core/role/builtin/jaira-dispatcher/scripts/spawn.sh:236,330,354,679), there before this change; jaira itself passes the tree top
review-check: "1. cd ~/projects/.worktrees/jaira-tgs7b8 && go build -o ~/.cache/jaira-tgs7b8 ./cmd/jaira && ln -sfn \"$PWD\" ~/.cache/tgs7b8-link - builds this change and makes a link to the board, no output  2. ~/.cache/jaira-tgs7b8 worker ls - note the workers listed (or \"No workers here\")  3. ~/.cache/jaira-tgs7b8 -C ~/.cache/tgs7b8-link worker ls - the same list as in step 2  4. go test ./core/role -run TestWorkerCommandsThroughSymlinks - ok; only this covers the case that was broken (a link into a subdirectory with its own board)"
given-back: 0 before round 3
---

# jaira worker ls finds no workers on a board opened through a symlink into its repository

## Definition of Done

- [x] worker ls, logs and stop find the same workers through the real path and through a symlink to the board; test over root, subdirectory and worktree, each also through a symlink
  proof: core/role/worker_test.go TestWorkerCommandsThroughSymlinks (ls, logs, stop from root, subdirectory, worktree, each also through a symlink; start through the link to the subdirectory too); internal/cli TestHerePathKeepsTheTypedPathInItsOwnTree

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 02:38 · Sascha** — Teamlead 2026-12-30 (Alex away, limit short): subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 02:39 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 02:53 · Sascha** — waiting: tests of internal/cli, wintrap, gitref, vet (background task b1qtldd06) since 02:53
- **2026-12-30 03:31 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 03:31 · Sascha** — note: spawn.sh and reap.sh resolve 'cd $root && cd $common' logically; jaira hands them git's physical toplevel, only a direct spawn.sh call with a link to a subdirectory as root would go wrong (older, not fixed). From a symlink to a subdirectory without its own .jaira no command finds the board (ticket.Discover walks the typed path; older).
- **2026-12-30 03:34 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 03:34 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 03:37 · Sascha** — waiting: bughunt agent and testing build/probe (bkwuhxfxk) since 03:37
- **2026-12-30 04:01 · Sascha** — waiting: bughunt agent since 04:01
- **2026-12-30 04:03 · Sascha** — bughunt: change: blocker: internal/cli/workers.go:476 - class: Go now resolves git's relative common dir physically, while the role scripts resolve it with a textual (logical) cd, so the two disagree whenever the textual '..' path also exists; places: core/role/builtin/jaira-dispatcher/scripts/spawn.sh:236,330,354,474,679,856 close-tab.sh:160,165 server.sh:338 (reap.sh uses pwd -P, but cd itself is still textual); example: a link x/y/l -> repo/a/b while x/ is another git repository: 'jaira -C x/y/l worker start <id>' writes the record to x/.git/jaira/panes, then 'worker ls' says 'No workers here' and a second start is refused as 'another clone'. Narrow precondition, but before this change Go read the same x/.git and listed it. Likely fix: 'cd -P' / pwd -P on both cd steps. Ran: scratch Go test with the worker rig (start, ls, second start through the link; find .git/jaira/panes); the before-state is from reading the old join.
- **2026-12-30 04:03 · Sascha** — bughunt: pre-existing: internal/cli/workers.go:193 - class: the start root keeps the textual link path, so a link into a subdirectory is not seen as inside its repository (gitwt.Top walks the link's parents); spawn.sh:320 then places the worktree beside the link and names it after the link; example: a link x/y/l -> repo/a/b, 'worker start' creates x/y/.worktrees/l-<id> instead of beside repo; blame: ce10cbcb (workers.go:193), f4c296c6 (spawn.sh:320), both before the ticket; ran: scratch Go test with the worker rig.
- **2026-12-30 04:03 · Sascha** — hunt report: 2 findings (1 change blocker, 1 pre-existing), notes on TGS7B8 | read whole: internal/cli/workers.go, the release note, the new test; gitref.CommonDir, gitwt and the script lines that resolve the git dir read as far as the change touches them, not the whole internal/cli package | not checked: Windows paths, the herdr starter through a link, the old binary in the trap case (read only)
- **2026-12-30 04:03 · Sascha** — bughunt: done at 6600f88aa - first hunt, 2 findings (1 change, 1 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/TGS7B8.md core/role/worker_test.go internal/cli/workers.go
- **2026-12-30 04:04 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 04:05 · Sascha** — hunt blocker: cause is that the typed link path reaches gitwt.Top (walks textual parents); fixed with herePath() (EvalSymlinks) at all three g.dir uses in workers*.go, plus pwd -P for spawn.sh's root for a direct call; also covers the hunt's pre-existing worktree-beside-the-link
- **2026-12-30 04:05 · Sascha** — waiting: tests (background) since 04:05
- **2026-12-30 04:23 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 04:23 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 04:23 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 04:23 · Sascha** — waiting: bughunt agent (fix reading) since 04:23
- **2026-12-30 04:27 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/spawn.sh:146 (and :278, wt derived from it; internal/cli/workers.go:189 same) - class: the worktree's place is now derived from the resolved repository path, so a worktree that an older jaira made beside the typed link is not found again (edge, not a blocker: loud failure, nothing lost, 'git worktree remove' clears it; 'worker continue' with a record uses the old folder); example: ~/alias -> /data/myrepo, old start makes ~/.worktrees/alias-abc123, new start for the same ticket tries /data/.worktrees/myrepo-abc123 and exits 1 'feat/abc123 is already used by worktree'; ran: old spawn.sh (4fe6cfa2a) then new one through a symlink with a stub claude (old exit 0, new exit 1)
- **2026-12-30 04:27 · Sascha** — hunt report: 1 finding (1 change, 0 blockers), note on TGS7B8 | read whole: spawn.sh, shipped.sha256, workers_continue.go; as a diff: worker_test.go, workers.go; ran TestWorkerCommandsThroughSymlinks -count=3 and core/shipped tests, both pass | not checked: Windows/WSL and macOS path spellings
- **2026-12-30 04:27 · Sascha** — bughunt: done at 8cd4f2d53 - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/TGS7B8.md core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/worker_test.go core/shipped/shipped.sha256 internal/cli/workers.go internal/cli/workers_continue.go
- **2026-12-30 04:27 · Sascha** — testing: note: edge: a worktree an older jaira made beside a typed link is not found again (start exits 1 'already used by worktree', nothing lost; 'git worktree remove' clears it) - hunt fix check, spawn.sh:146
- **2026-12-30 04:27 · Sascha** — waiting: closing bughunt agent since 04:27
- **2026-12-30 04:29 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/spawn.sh:189 (with :315-319) - class: the physical root (pwd -P, also herePath in internal/cli/workers.go:189) now decides where a worktree belongs and whether root already is one, so wherever a symlink is on the path this differs from what earlier starts did with the path as typed; example 1: repository reached through a link ($H/proj -> $R/proj), worktree made earlier at $H/.worktrees/proj-abc123 - the next start now wants $R/.worktrees/proj-abc123 and is refused "feat/abc123 is checked out in another worktree already" (also moves where new worktrees land, a folder claude may not trust); example 2: .worktrees itself is a link to another disk, root = the ticket's own worktree (a lane agent) - basename(dirname) is no longer .worktrees, so it derives <disk>/.worktrees/p-abc123-abc123 and is refused the same way. A fix has to resolve symlinks only for git's relative --git-common-dir, or recognise a standing worktree of the branch; ran: spawn.sh --check --starter claude-bg --no-parent abc123 ABC123 worker|critique <link root> in scratch repos - spawn.sh of 6600f88aa~1 exit 0, spawn.sh of HEAD exit 1, both examples
- **2026-12-30 04:29 · Sascha** — hunt report: 1 finding (change, blocker), note on TGS7B8 | read whole: workers.go, spawn.sh (lines 1-199 and the 1000+ tail included, usage text skimmed), workers_continue.go (its first 60 lines only in part), release note, shipped.sha256 (hash of spawn.sh matches), the diff of worker_test.go | not checked: no go test run (behaviour probed with spawn.sh --check only); macOS and Windows Git Bash path forms read only
- **2026-12-30 04:29 · Sascha** — bughunt: done at 8cd4f2d53 - closing hunt, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/TGS7B8.md core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/worker_test.go core/shipped/shipped.sha256 internal/cli/workers.go internal/cli/workers_continue.go
- **2026-12-30 04:30 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 04:30 · Sascha** — decision (worker 2026-12-30): herePath keeps the typed path unless gitwt.Top of it and of the real path differ; spawn.sh pwd -P taken out (it moved worktrees: closing hunt). A direct spawn.sh call through a link into a subdirectory stays as before this ticket.
- **2026-12-30 04:30 · Sascha** — waiting: tests (background) since 04:30
- **2026-12-30 05:14 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:14 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:14 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:14 · Sascha** — waiting: bughunt agent (4th reading) since 05:14
- **2026-12-30 05:30 · Sascha** — hunt report: no findings | read whole: internal/cli/workers_herepath_test.go; as a diff with its surroundings: internal/cli/workers.go, core/role/worker_test.go, spawn.sh (core/gitwt and the callers of herePath read too) | ran: TestHerePath, TestWorkerCommandsThroughSymlinks, go test ./core/shipped (pass); not checked: full suites (machine queue), Windows, a linked worktree with relative gitdir (git here is 2.47)
- **2026-12-30 05:30 · Sascha** — bughunt: done at 248936118 - fix check, 0 findings (0 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/TGS7B8.md core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/worker_test.go core/shipped/shipped.sha256 internal/cli/workers.go internal/cli/workers_continue.go internal/cli/workers_herepath_test.go
- **2026-12-30 05:30 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:32 · Sascha** — waiting: review agent in its own tab since 05:32
- **2026-12-30 05:32 · Sascha** — waiting: review agent (tab t1s0) since 05:32
- **2026-12-30 05:37 · Sascha** — review: done at 248936118
- **2026-12-30 05:37 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:38 · Sascha** — report: worker commands now find the workers through a symlink to the board (herePath + gitref.CommonDir), pushed to origin, no PR | signoff, context 165k of 1000k, cache warm 60 min | person: accept (review-check), 3 review notes; whole suite: not run yet; no acceptance page built (the check is terminal commands, limit short)
- **2026-12-30 05:38 · Sascha** — Accepted from signoff: Alex 2026-12-29 'можешь все принять'. Done by the teamlead with --force; batch 3.
