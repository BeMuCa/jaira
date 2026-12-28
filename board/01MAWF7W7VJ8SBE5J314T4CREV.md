---
id: 01MAWF7W7VJ8SBE5J314T4CREV
title: "The queue counts a foreign process as the run's when its process id is reused"
status: backlog
ready: false
creator: Sascha
goal: What a run in the queue is shown and learned to take is only its own processor time.
context: |-
  core/queue/run_unix.go, usage.exact: a process of the last look that ps no longer lists is read again by its number alone (spent).
  If that number went to a program outside the run within the 2 s between two looks, all its processor time counts as the run's, and it stays in the tree for every later look.
  Effect: Used and the learned cores are too high, so the queue plans this kind too big and others wait.
  Rare: needs a reused id, realistic with a small pid_max (32768) and many forks. Found by reading in the bug hunt of H6XDTS; shown with a simulated id, never seen in real use. In the code since 1a80215d1 and d4b752a09 (WCTRBP).
definition-of-done: "A process whose id is taken over by one outside the run between two looks adds nothing to Used or to the learned load; a test with a reused id shows it, on Linux and macOS code paths alike"
tags:
  - concurrency
blocked-by: []
related: []
follows: 01MAWC4QVCNBGKMRN87AH6XDTS
commits: []
created-at: 2026-12-27T19:22:04Z
updated-at: 2026-12-27T19:22:04Z
---

# The queue counts a foreign process as the run's when its process id is reused

## Definition of Done

- [ ] A process whose id is taken over by one outside the run between two looks adds nothing to Used or to the learned load; a test with a reused id shows it, on Linux and macOS code paths alike

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

