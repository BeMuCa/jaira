---
id: 01MAPNTQY9RZHPWPYDENV2WXTQ
title: jaira share veroeffentlicht auch die Lanes des Boards
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer ein geteiltes Board klont, sieht und benutzt dieselben Lanes wie der, der es geteilt hat."
context: |-
  Nach jaira share arbeitet ein Kollege mit anderen Lanes als der, der geteilt hat, und niemand sagt es ihm.
  Nachgestellt mit 0.7.0: Board ohne signoff teilen, committen, klonen. AGENTS.md nennt die 9 Lanes des Boards, jaira lanes im Klon zeigt die 13 eingebauten.
  Ursache: jaira share schreibt /.jaira/lanes/ in .gitignore (AddLanesIgnore in core/board/gitignore.go, Aufruf in internal/cli/share.go). Das war Absicht: Lanes galten als Sache des Rechners.
  Alex hat am 25.12.2026 entschieden, dass sie mit dem Board reisen. Das jaira-Repo selbst committet seine Lanes schon.
  Dazu gefunden: hat das geteilte Board kein Ticket, fehlt .jaira/tickets im Klon, und jaira list sagt 'no .jaira directory found; run jaira init'.
  Gefunden im Probelauf.
definition-of-done: "jaira share laesst .jaira/lanes/ committen: ein Klon zeigt dieselben Lanes, Reihenfolge und Korrekturen; Test mit echtem Klon (Entscheidung Alex 2026-12-25)"
tags:
  - lanes
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-25T13:21:47Z
updated-at: 2026-12-25T13:45:40Z
updated-by: Sascha
claimed-by: NVV6MG-3234085
claimed-at: 2026-12-25T13:24:36Z
executed-by: opus-5-6 medium
outcome-what: "jaira share takes the old /.jaira/lanes/ line out of .gitignore instead of writing it, so the lanes are committed with the board, and promises them only when git answered; update and init name a shared board whose lanes are still ignored, update also lane files the team does not have; a clone without tickets/ is recognised by the committed .gitattributes"
outcome-why: "A clone of a shared board ran the built-in lanes instead of the board's, and nobody said so; a clone without tickets was no board at all"
outcome-resolves: "All eight items, see their proofs"
review-summary: "internal/cli/share.go: with git unable to answer (ignore_unknown) lanesIgnoredBy is empty and share still says the lanes go with the board - say it only when git answered; core/ticket/store.go branchRoot comment has an unwrapped line - reflow"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# jaira share veroeffentlicht auch die Lanes des Boards

## Definition of Done

- [x] jaira share laesst .jaira/lanes/ committen: ein Klon zeigt dieselben Lanes, Reihenfolge und Korrekturen; Test mit echtem Klon (Entscheidung Alex 2026-12-25)
  proof: internal/cli/sharelanes_test.go TestACloneOfASharedBoardHasItsLanes
- [x] Ein Board, das mit einer aelteren jaira geteilt wurde, erfaehrt, dass seine Lanes noch ignoriert sind, und mit welchem Befehl es sie veroeffentlicht; nichts wird ungefragt veroeffentlicht
  proof: internal/cli/sharelanes_test.go TestAnOldShareIsToldHowToPublishItsLanes
- [x] jaira share nennt vor dem Commit, dass die Lane-Dateien mitgehen; --undo macht das Board wieder ganz privat
  proof: internal/cli/sharelanes_test.go TestACloneOfASharedBoardHasItsLanes (named before the commit line), TestShareUndoMakesTheLanesPrivateToo
- [x] Ein Klon eines geteilten Boards ohne Tickets wird als Board erkannt, ohne jaira init
  proof: internal/cli/sharelanes_test.go TestACloneOfASharedBoardHasItsLanes (list without init), core/ticket/discover_test.go TestDiscoverAClonedBoardWithoutTickets, core/project/discover_test.go TestDiscoverFindsAClonedBoardWithoutTickets
- [x] Hilfetexte und Doku sagen dasselbe wie das neue Verhalten, Release-Note liegt in core/release/notes
  proof: README.md, docs/COMMANDS.md (init, update, share), help of share and update, core/release/notes/V2WXTQ.md
- [x] A linked worktree whose .jaira came without tickets/ still opens the main checkout's board
  proof: core/ticket/discover_test.go TestDiscoverSharedWorktreeWithoutTicketsUsesMain
- [x] A rule jaira did not write that still ignores the lane files is named by jaira share instead of claiming they go along
  proof: internal/cli/sharelanes_test.go TestShareNamesAForeignRuleOnTheLanes
- [x] share, the hint and the release note say that pulling the published lanes replaces a teammate's own ignored lane files
  proof: lanesReplaceNote in internal/cli/update.go, asserted by TestAnOldShareIsToldHowToPublishItsLanes; core/release/notes/V2WXTQ.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] ticket: one test for 'is this a board' (tickets dir, or a shared .jaira without one), used by Discover, the project scan and the TUI browser
- [x] share: take the old lanes line out, load the lanes so files exist, name them before the commit, warn when another rule ignores them
- [x] update and init: say when a shared board's lanes are still ignored, write nothing
- [x] tests with a real clone: lanes, order, edits; ticketless clone; old share; undo
- [x] help texts, README, docs/COMMANDS.md, comments, release note

## Progress
- **2026-12-25 13:24 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-25 13:27 · Sascha** — Decisions settled from the code: (1) the publish command for a board an older jaira shared is 'jaira share' run again; it takes /.jaira/lanes/ out of .gitignore. (2) The hint comes from 'jaira update' (every command after an upgrade points there until it ran) and from 'jaira init' on a shared board; neither writes. (3) A shared board without .jaira/tickets is recognised by .jaira/.gitattributes naming the jaira merge driver, never by lanes/: ~/.jaira has lanes/ too. A linked worktree in that state still uses the main checkout's board.
- **2026-12-25 13:27 · Sascha** — Found: git pull overwrites an IGNORED untracked file without a word (tried with git here). A teammate who changed their own .jaira/lanes on a board an older jaira shared loses that change when they pull the commit that publishes the lanes. Not preventable from share; said in share's output, in the hint and in the release note.
- **2026-12-25 13:41 · Sascha** — Found by the clone test: a clone from before the lanes were shared keeps lane files the team does not have after the pull (git adds and overwrites, it does not delete), so its board still differs. Not deleted by jaira: it may be the person's own lane. 'jaira update' names them (lanes_uncommitted).
- **2026-12-25 13:41 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-25 13:41 · Sascha** — critique: internal/cli/share.go: with git unable to answer (ignore_unknown) lanesIgnoredBy is empty and share still says the lanes go with the board - say it only when git answered; core/ticket/store.go branchRoot comment has an unwrapped line - reflow
- **2026-12-25 13:41 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-25 13:45 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
