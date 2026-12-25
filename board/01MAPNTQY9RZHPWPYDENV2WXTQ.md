---
id: 01MAPNTQY9RZHPWPYDENV2WXTQ
title: jaira share veroeffentlicht auch die Lanes des Boards
status: in-progress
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
  Gefunden im Probelauf des Projekts nml-tool.
definition-of-done: "jaira share laesst .jaira/lanes/ committen: ein Klon zeigt dieselben Lanes, Reihenfolge und Korrekturen; Test mit echtem Klon (Entscheidung Alex 2026-12-25)"
tags:
  - lanes
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-25T13:21:47Z
updated-at: 2026-12-25T13:40:18Z
updated-by: Sascha
claimed-by: NVV6MG-3234085
claimed-at: 2026-12-25T13:24:36Z
executed-by: opus-5-6 medium
---

# jaira share veroeffentlicht auch die Lanes des Boards

## Definition of Done

- [ ] jaira share laesst .jaira/lanes/ committen: ein Klon zeigt dieselben Lanes, Reihenfolge und Korrekturen; Test mit echtem Klon (Entscheidung Alex 2026-12-25)
- [ ] Ein Board, das mit einer aelteren jaira geteilt wurde, erfaehrt, dass seine Lanes noch ignoriert sind, und mit welchem Befehl es sie veroeffentlicht; nichts wird ungefragt veroeffentlicht
- [ ] jaira share nennt vor dem Commit, dass die Lane-Dateien mitgehen; --undo macht das Board wieder ganz privat
- [ ] Ein Klon eines geteilten Boards ohne Tickets wird als Board erkannt, ohne jaira init
- [ ] Hilfetexte und Doku sagen dasselbe wie das neue Verhalten, Release-Note liegt in core/release/notes
- [ ] A linked worktree whose .jaira came without tickets/ still opens the main checkout's board
- [ ] A rule jaira did not write that still ignores the lane files is named by jaira share instead of claiming they go along
- [ ] share, the hint and the release note say that pulling the published lanes replaces a teammate's own ignored lane files

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] ticket: one test for 'is this a board' (tickets dir, or a shared .jaira without one), used by Discover, the project scan and the TUI browser
- [x] share: take the old lanes line out, load the lanes so files exist, name them before the commit, warn when another rule ignores them
- [ ] update and init: say when a shared board's lanes are still ignored, write nothing
- [ ] tests with a real clone: lanes, order, edits; ticketless clone; old share; undo
- [ ] help texts, README, docs/COMMANDS.md, comments, release note

## Progress
- **2026-12-25 13:24 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-25 13:27 · Sascha** — Decisions settled from the code: (1) the publish command for a board an older jaira shared is 'jaira share' run again; it takes /.jaira/lanes/ out of .gitignore. (2) The hint comes from 'jaira update' (every command after an upgrade points there until it ran) and from 'jaira init' on a shared board; neither writes. (3) A shared board without .jaira/tickets is recognised by .jaira/.gitattributes naming the jaira merge driver, never by lanes/: ~/.jaira has lanes/ too. A linked worktree in that state still uses the main checkout's board.
- **2026-12-25 13:27 · Sascha** — Found: git pull overwrites an IGNORED untracked file without a word (tried with git here). A teammate who changed their own .jaira/lanes on a board an older jaira shared loses that change when they pull the commit that publishes the lanes. Not preventable from share; said in share's output, in the hint and in the release note.
