---
id: 01MB17QX40CNZM5FP2T9TGS7B8
title: jaira worker ls finds no workers on a board opened through a symlink into its repository
status: backlog
ready: false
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
updated-at: 2026-12-29T15:47:13Z
---

# jaira worker ls finds no workers on a board opened through a symlink into its repository

## Definition of Done

- [ ] worker ls, logs and stop find the same workers through the real path and through a symlink to the board; test over root, subdirectory and worktree, each also through a symlink

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

