---
id: 01MAWA2J8JWQBJNCXZS280CEVF
title: jairas eigener Block in AGENTS.md und CLAUDE.md haelt ein Ticket nicht mehr vor signoff auf
status: critique
ready: true
creator: Sascha
goal: "Ein Ticket kommt nach signoff, auch wenn jaira selbst seinen Block in AGENTS.md oder CLAUDE.md neu geschrieben hat."
context: |-
  Nach dem Update auf 0.8.0 schreibt jeder jaira-Befehl den Block in AGENTS.md und CLAUDE.md neu (committet ist 0.6.3).
  Der Schritt nach signoff wird dann abgelehnt: beide Dateien sind geaendert und nicht committet.
  Am 27.12.2026 blieben TC2VR4 und MHERA9 daran haengen, jedes Mal musste der Teamlead antworten. Das trifft jedes Projekt nach jedem Update.
  Von Hand hilft: git checkout -- AGENTS.md CLAUDE.md direkt vor dem Verschieben.
definition-of-done: "Sind AGENTS.md und CLAUDE.md nur innerhalb von jairas Block geaendert, zaehlt das bei 'jaira move' nicht als offene Aenderung; eine Aenderung ausserhalb des Blocks zaehlt wie bisher; Test fuer beides"
tags:
  - cli
blocked-by: []
related:
  - 01MAS5K697T55W8JBGB6TC2VR4
commits: []
created-at: 2026-12-27T17:51:47Z
updated-at: 2026-12-27T17:55:17Z
assignee: Sascha
assigned-by: Sascha
updated-by: Sascha
claimed-by: NVV6MG-2789570
claimed-at: 2026-12-27T17:52:12Z
outcome-what: "The bug-hunt check behind 'jaira move' ignores an uncommitted AGENTS.md or CLAUDE.md in which only jaira's own block was renewed; the block in this repository is brought to 0.8.0"
outcome-why: "Every jaira command after an update rewrites the block, and the move to signoff was then refused although nobody changed anything"
outcome-resolves: "DoD 1: gitrepo.HuntCoverage compares HEAD and disk outside the block, tests for both sides, CRLF and a board in a subdirectory. DoD 2: both files committed. Checked: concurrency (read only), error paths (git or disk cannot answer: counts as open), unusual input (CRLF, deleted, mode change, no block), permissions (nothing new trusted)"
executed-by: opus-5-6 medium
---

# jairas eigener Block in AGENTS.md und CLAUDE.md haelt ein Ticket nicht mehr vor signoff auf

## Definition of Done

- [x] Sind AGENTS.md und CLAUDE.md nur innerhalb von jairas Block geaendert, zaehlt das bei 'jaira move' nicht als offene Aenderung; eine Aenderung ausserhalb des Blocks zaehlt wie bisher; Test fuer beides
  proof: core/gitrepo/git.go withoutOwnBlocks/onlyBlockChanged; core/gitrepo/huntcoverage_test.go TestHuntCoverage/jaira's_own_block (block only: covered; outside, local area, deleted, added: still open)
- [x] Der Block in diesem Repository ist auf den aktuellen Stand gebracht und mit committet
  proof: AGENTS.md:2 and CLAUDE.md:29 carry jaira:version 0.8.0, committed on feat/80cevf

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 17:52 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 17:55 · Sascha** — decision (worker 2026-12-27): the area below jaira:local counts as OUTSIDE the block - a person wrote it, jaira only preserves it. A block added or removed, or a file created or deleted, still counts as open: only renewing an existing block is let through.
- **2026-12-27 17:55 · Sascha** — The refusal came from the bug-hunt gate (hunt_uncommitted via gitrepo.HuntCoverage), the only place 'jaira move' looks at uncommitted files. core/agentfile is a package of its own because core/board's tests import gitrepo: gitrepo importing board would be a cycle.
- **2026-12-27 17:55 · Sascha** — Not touched, same block though: uncommitted.sh (close-tab.sh, reap.sh keep the tab/worktree) and land.sh still count a renewed block as uncommitted. The definition of done names 'jaira move' only. Also: a block committed under the ticket's id AFTER the hunt still makes the hunt stale.
- **2026-12-27 17:55 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
