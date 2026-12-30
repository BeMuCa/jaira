---
id: 01MB17QX40CNZM5FP2T9TGS7B8
title: jaira worker ls finds no workers on a board opened through a symlink into its repository
status: in-progress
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
commits: []
created-at: 2026-12-29T15:47:13Z
updated-at: 2026-12-30T04:05:19Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-636085
claimed-at: 2026-12-30T02:39:00Z
outcome-what: "gitCommonDir (internal/cli/workers.go) asks gitref.Repo.CommonDir instead of joining git's relative answer onto the typed path"
outcome-why: "through a symlink to a subdirectory '..' was taken from the link's parent, so worker commands saw no workers"
outcome-resolves: "DoD 1: TestWorkerCommandsThroughSymlinks; all callers of gitCommonDir are fixed by the one change"
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none; gitCommonDir reuses gitref.Repo.CommonDir; ticket.CommonGitDir differs on purpose (needs git 2.31)
test-verdict: "pass: affected tests green (core/role TestWorker*, internal/cli Worker|Clone|Elsewhere|Continue|Overview, wintrap, gitref, installed-file test, vet, build); without the fix the new test fails ([] through the link to the subdirectory); worker ls outside a git repo exits 1; change writes nothing, so no concurrent-writer pass; whole suite not run yet (tests: affected)"
hunt-verdict: "fail: 1 change blocker (start and ls disagree on the .git through a link inside another repository)"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# jaira worker ls finds no workers on a board opened through a symlink into its repository

## Definition of Done

- [x] worker ls, logs and stop find the same workers through the real path and through a symlink to the board; test over root, subdirectory and worktree, each also through a symlink
  proof: core/role/worker_test.go TestWorkerCommandsThroughSymlinks (ls, logs, stop; board at root, subdirectory, worktree; each real and through a symlink); without the fix in workers.go 'ls' through the link to the subdirectory gives [], with it all pass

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
