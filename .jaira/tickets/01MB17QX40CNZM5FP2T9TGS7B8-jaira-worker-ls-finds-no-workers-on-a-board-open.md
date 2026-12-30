---
id: 01MB17QX40CNZM5FP2T9TGS7B8
title: jaira worker ls finds no workers on a board opened through a symlink into its repository
status: critique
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
updated-at: 2026-12-30T03:31:19Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-636085
claimed-at: 2026-12-30T02:39:00Z
outcome-what: "gitCommonDir (internal/cli/workers.go) asks gitref.Repo.CommonDir instead of joining git's relative answer onto the typed path"
outcome-why: "through a symlink to a subdirectory '..' was taken from the link's parent, so worker commands saw no workers"
outcome-resolves: "DoD 1: TestWorkerCommandsThroughSymlinks; all callers of gitCommonDir are fixed by the one change"
executed-by: sonnet-5-6 medium
---

# jaira worker ls finds no workers on a board opened through a symlink into its repository

## Definition of Done

- [x] worker ls, logs and stop find the same workers through the real path and through a symlink to the board; test over root, subdirectory and worktree, each also through a symlink
  proof: core/role/worker_test.go TestWorkerCommandsThroughSymlinks (ls, logs, stop; board at root, subdirectory, worktree; each real and through a symlink); failed with no_store/no workers before the fix path, passes now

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
