---
id: 01MAMCKWXZ3MMTRPB0TFEFJ80C
title: "A git call to the remote has no time limit: jaira web stops fetching for ever after one dead connection"
status: backlog
ready: false
creator: Sascha
goal: "A git call to the remote that gets no answer ends by itself, and the caller says so."
context: |-
  One 'git fetch' on a dead connection (laptop suspended, ssh without keepalive) never returns, and jaira waits for it without a limit.
  Seen 2026-12-24 in the bug hunt of 5NKCF2: 'jaira web' with a git whose first fetch sleeps 400 s fetched nothing after that and showed no error; only a restart helps.
  Where: core/gitref/gitref.go, Repo.run (cmd.Run without a context); internal/cli/web.go, fetchInChild waits for its child.
  Known: since 5NKCF2 other processes are free again after 5 minutes (core/bgrun/lock.go), the hung one is not.
  Mind: killing a fetch that is slow but alive must not cut a ticket or milestone write in half; only the network calls (fetch, push, ls-remote, set-head) need the limit.
definition-of-done: A git network call that gets no answer ends after a fixed time and counts as an unreachable remote; test with a git that sleeps
tags:
  - concurrency
  - cli
blocked-by: []
related: []
follows: 01MAM8JD25FC1JGW9B105NKCF2
commits: []
created-at: 2026-12-24T16:02:17Z
updated-at: 2026-12-24T16:02:17Z
---

# A git call to the remote has no time limit: jaira web stops fetching for ever after one dead connection

## Definition of Done

- [ ] A git network call that gets no answer ends after a fixed time and counts as an unreachable remote; test with a git that sleeps
- [ ] jaira web shows the failed fetch and fetches again at its next interval; test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

