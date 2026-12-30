---
id: 01MB36B56PNSRS4DQ6H328NMRX
title: jaira web stops on SIGHUP although the parent ignored it (nohup)
status: backlog
ready: false
creator: Sascha
goal: nohup jaira web survives a closed terminal
context: "Found by the bug hunt of 13AAMN, internal/cli/web.go:263: signal.Notify on SIGHUP re-enables a signal the parent had ignored, so 'nohup jaira web' still stops when its terminal closes. Seen: trap \"\" HUP; jaira web --no-open; kill -HUP -> process gone. Older than 13AAMN."
definition-of-done: a jaira web started with SIGHUP ignored keeps running on SIGHUP; test
tags: []
blocked-by: []
related: []
follows: 01MB2W24NAPKFR4D7RFT13AAMN
commits: []
created-at: 2026-12-30T10:01:15Z
updated-at: 2026-12-30T10:01:15Z
---

# jaira web stops on SIGHUP although the parent ignored it (nohup)

## Definition of Done

- [ ] a jaira web started with SIGHUP ignored keeps running on SIGHUP; test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

