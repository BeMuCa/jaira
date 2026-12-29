---
id: 01MASG1RFV504A1DPRJ5PSQ1H5
title: Lanes and sessions are found in a repository whose path has glob characters
status: backlog
ready: false
creator: Sascha
goal: "jaira works the same in a repository whose folder name contains [ ] * or ?"
context: |-
  In a repository at .../shop[1] * 'jaira lanes --json' lists no lane of the board and exits 0, although .jaira/lanes is full. Every command that asks for a lane then behaves as if the board had none.
  Cause: filepath.Glob is given the unescaped path. It reads [ ] * ? as a pattern, matches nothing and reports no error.
  Places: core/lane/lane.go:574 and :785, core/lane/boards.go:119, core/lane/share.go:201, core/lane/order.go:216, core/session/session.go:45, core/release/cut.go:31, core/selfupdate/replace_windows.go:50.
  Found 2026-12-26 while testing 0BF3AG, which fixed the same fault in core/worker/worker.go by reading the folder with os.ReadDir.
definition-of-done: |-
  A test runs 'jaira lanes' in a repository at 'shop[1] *' and gets the same lanes as in 'shop'
  Every place named in the context reads its folder without treating the path as a pattern
tags: []
blocked-by: []
related: []
follows: 01MAS5JXDE9600FQYV8J0BF3AG
commits: []
created-at: 2026-12-26T15:38:29Z
updated-at: 2026-12-29T09:29:25Z
rejected-kind: obsolete
rejected-why: "Schon erledigt mit NP4YQC. Alex am 2026-12-29 im Chat: 'Тикеты можешь реджектен'."
rejected-by: Sascha
rejected-at: "2026-12-29T09:29:25Z"
assignee: ""
updated-by: Sascha
---

# Lanes and sessions are found in a repository whose path has glob characters

## Definition of Done

- [ ] A test runs 'jaira lanes' in a repository at 'shop[1] *' and gets the same lanes as in 'shop'
Every place named in the context reads its folder without treating the path as a pattern

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

