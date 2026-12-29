---
id: 01MB15G66RDHG7PVPWS5WNB8X9
title: jaira web shows a fetch that never reached the remote as a fetch that worked
status: backlog
ready: false
creator: Sascha
goal: "The page says when its last fetch did not reach the remote, instead of 'fetched just now'."
context: |-
  'jaira web' runs 'jaira fetch --background' as a child and reads its exit code (core/web/web.go:332, internal/cli/web.go fetchInChild).
  Without a network that child ends with exit 0, because Incoming (core/refsync/refsync.go) takes an unreachable remote for no error. The page then sets last_fetch to now and shows no fetch_error.
  Seen on 2026-12-29 by the bug hunt of DF2AND: JAIRA_NO_FETCH=1 jaira fetch --background --wait 1s against http://127.0.0.1:1/none exits 0. The fault is older than DF2AND.
  Not checked: the page itself in a browser.
definition-of-done: "A background fetch started by 'jaira web' that does not reach the remote is shown on the page as failed, last_fetch stays at the last one that worked; test"
tags:
  - web
blocked-by: []
related: []
follows: 01MB0MK6K7FS529RGHABDF2AND
commits: []
created-at: 2026-12-29T15:08:03Z
updated-at: 2026-12-29T15:08:03Z
---

# jaira web shows a fetch that never reached the remote as a fetch that worked

## Definition of Done

- [ ] A background fetch started by 'jaira web' that does not reach the remote is shown on the page as failed, last_fetch stays at the last one that worked; test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

