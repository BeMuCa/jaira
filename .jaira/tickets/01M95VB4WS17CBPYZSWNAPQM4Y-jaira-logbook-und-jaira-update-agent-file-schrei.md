---
id: 01M95VB4WS17CBPYZSWNAPQM4Y
title: jaira logbook und jaira update --agent-file schreiben in einem Worktree in den Haupt-Checkout
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Im Worktree eines Tickets schreiben 'jaira logbook' und 'jaira update --agent-file' nur in diesen Worktree, so dass der Branch des Tickets die Dateien traegt."
context: |-
  Heute: 'jaira logbook <id>' in einem git worktree (z. B. ../.worktrees/<repo>-<id>) legt die Datei .jaira/logbook/<you>-<date>/... im Haupt-Checkout ab, nicht im Worktree.
  Folge: der Branch des Tickets traegt die Logbook-Datei nicht. Ein Teamlead hat sie am 06.12. bei 6 Tickets von Hand per mv in den Worktree verschoben und dort committet.
  Gleicher Fehler am 05.12. mit 'jaira update --agent-file agents' im Worktree: es schrieb in den Haupt-Checkout und loeschte dort CLAUDE.md, statt den Import @AGENTS.md einzutragen.
  Vermutung, nicht geprueft: beide Befehle finden die Board-Wurzel ueber das gemeinsame git-Verzeichnis (git rev-parse --git-common-dir) statt ueber den Worktree (--show-toplevel).
definition-of-done: "'jaira logbook <id>' in einem git worktree schreibt nur in diesen Worktree; ein Test baut den Fall mit git worktree add"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-06T14:15:20Z
updated-at: 2026-12-06T14:30:27Z
updated-by: Sascha
claimed-by: NX2CFP-60878
claimed-at: 2026-12-06T14:20:54Z
outcome-what: "ticket.Discover keeps a linked worktree on its own board when git checked out its .jaira without the empty tickets directory; logbook, update --agent-file and every other command now write into the worktree"
outcome-why: "a shared board's tickets live on refs, so its tickets dir is empty and git leaves it out of every worktree; Discover then fell back to the main checkout's board"
outcome-resolves: "logbook files left in the main checkout instead of on the ticket's branch; update --agent-file rewriting or deleting the main checkout's CLAUDE.md"
review-summary: "core/ticket/store.go Discover doc comment still says only a board-less worktree falls back; name the committed-board-without-tickets case there | core/ticket/store.go sharedBoardIn comment says the worktree 'has .jaira/lanes' — lanes can be gitignored (LanesIgnoreLine); say '.jaira but no .jaira/tickets'"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# jaira logbook und jaira update --agent-file schreiben in einem Worktree in den Haupt-Checkout

## Definition of Done

- [x] 'jaira logbook <id>' in einem git worktree schreibt nur in diesen Worktree; ein Test baut den Fall mit git worktree add
  proof: internal/cli/worktreeboard_test.go TestLogbookInWorktreeOfSharedBoardWritesThere; core/ticket/store.go sharedBoardIn
- [x] 'jaira update --agent-file agents' in einem Worktree aendert nur Dateien dieses Worktrees und loescht keine CLAUDE.md; ein Test
  proof: internal/cli/worktreeboard_test.go TestUpdateAgentFileInWorktreeOfSharedBoardWritesThere
- [x] go test ./... gruen; Release-Notiz unter core/release/notes/<ID>.md
  proof: go test ./... exit 0; core/release/notes/APQM4Y.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-06 14:20 · Sascha** — parent session: uds:/run/user/1000/cc-socks/69224.sock
- **2026-12-06 14:21 · Sascha** — open decisions: none — a bug fix; teamlead: fix the class (every root lookup via common git dir), test each in git worktree add
- **2026-12-06 14:28 · Sascha** — cause: ticket.Discover fell back to the main checkout's board whenever the worktree had no .jaira/tickets — git drops the empty tickets dir of a shared board whose tickets live on refs. Fixed once in Discover (every command goes through it), not per command. Mark = a .jaira dir in the worktree (only git puts one there; .jaira/lanes is no mark: LanesIgnoreLine can keep lanes out of git). The worktree's tickets dir is created on discovery. Private board (no .jaira in worktree) keeps the fallback. Other common-dir uses (stateHome, info/exclude, project registry) are per-repository on purpose — left.
- **2026-12-06 14:29 · Sascha** — critique: two stale comments in core/ticket/store.go (Discover doc, sharedBoardIn 'has .jaira/lanes'). Let stand: MkdirAll of the worktree's tickets dir inside Discover — the alternative (Paths reading a missing tickets dir as empty) changes ErrNoStore for every caller. Not this ticket: a fresh clone of a shared board without tickets/ says 'run jaira init', and init handles it cleanly (checked) — a refusal with a remedy, no write in the wrong place.
