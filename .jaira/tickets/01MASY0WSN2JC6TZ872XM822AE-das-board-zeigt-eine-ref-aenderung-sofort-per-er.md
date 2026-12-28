---
id: 01MASY0WSN2JC6TZ872XM822AE
title: Das Board zeigt eine Ref-Aenderung sofort per Ereignis statt ueber den 2-Sekunden-Takt
status: in-progress
ready: true
creator: Sascha
goal: "Bewegt ein Worker ein Ticket, zeigt das offene Board das sofort, und im Leerlauf startet es kaum noch git-Prozesse."
context: |-
  Heute fragt das Board alle 2 Sekunden git nach den Refs (Ahead in core/refsync/refsync.go). Ereignisse bekommt es nur fuer Ticket-Dateien und Sessions (fsnotify in internal/tui/model.go).
  Zu bauen: das Board beobachtet die Refs im .git-Ordner und liest nur bei einer Aenderung neu.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Gemessen am 2026-11-30 (Notiz auf AMJB8G, git 2.43 mit fsnotify):
  - refs/jaira/tickets allein zu beobachten reicht nicht. 'git pack-refs' und 'git gc' loeschen den leeren Ordner; der Beobachter ist weg, spaetere Aenderungen kommen ohne Ereignis.
  - packed-refs wird durch Umbenennen ersetzt. Also den .git-Ordner beobachten und nach dem Namen filtern.
  - Also: .git und die ganze Kette der Ref-Ordner beobachten, auch refs/jaira-local, und bei CREATE neu anmelden.
  - Als Sicherheit bleibt ein langsamer Takt von 30 s. Vorschlag aus AMJB8G, Berk hat dazu noch nichts gesagt.
  In einem Worktree liegen die Refs im gemeinsamen .git (git rev-parse --git-common-dir), nicht im Ordner des Worktrees.
  Nicht geprueft: das Ref-Format reftable, Windows, WSL auf /mnt/c, die CPU-Kosten des heutigen Takts.
definition-of-done: "Ein Move in einem anderen Worktree erscheint im offenen Board durch das Ereignis, nicht erst durch den Takt; Test"
tags:
  - concurrency
  - tui
blocked-by:
  - 01MASY05X6P152ZGE0N8MHERA9
related:
  - 01M8Q9EWPG7A45QT1PB4FWEF0J
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T19:42:40Z
updated-at: 2026-12-28T08:22:07Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-1261581
claimed-at: 2026-12-28T07:35:11Z
executed-by: opus-5-6 medium
---

# Das Board zeigt eine Ref-Aenderung sofort per Ereignis statt ueber den 2-Sekunden-Takt

## Definition of Done

- [x] Ein Move in einem anderen Worktree erscheint im offenen Board durch das Ereignis, nicht erst durch den Takt; Test
  proof: TestRefMoveInAnotherWorktreeShowsByEvent
- [x] Nach 'git pack-refs --all --prune' und nach 'git gc' kommen weitere Aenderungen noch als Ereignis an; Test
  proof: TestRefMoveInAnotherWorktreeShowsByEvent/pack-refs, /gc, /reftable (two rounds of packing each)
- [x] Kommt kein Ereignis (Beobachten nicht moeglich), zeigt das Board die Aenderung spaetestens nach 30 s; Test
  proof: TestRefMoveShowsWithoutEvents; refReadEvery in internal/tui/refwatch.go
- [x] Die Zahl der git-Prozesse im Leerlauf ist vorher und nachher gemessen und steht am Ticket
  proof: note 'measured idle': 108 -> 2 git processes in 40s; TestIdleTickStartsNoGit
- [x] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md
  proof: go test -race green: internal/tui, core/ticket, core/gitref, core/refsync; core/release/notes/M822AE.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 07:35 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 07:36 · alex** — first look: tick() in internal/tui/model.go reloads everything every 2s; git runs come from Store.List (Extra + Ahead in core/refsync), road.LoadAll, refMarks (Usable, Unsent, LostRaces). Idea: keep the 2s file rescan (stat only, needed on WSL /mnt/c), read git only on a ref event or after 30s; own writes and fetches always read fresh
- **2026-12-28 07:42 · alex** — decisions settled without a person: (1) the 2s tick stays for files (tickets, lanes, sessions, logbook: stat only, needed on WSL /mnt/c) but starts no git; git is read on a ref event, on the board's own writes and fetches, and after 30s. (2) the whole refs/ tree is watched, not only refs/jaira*: the open ticket's diff and commit list come from branches and were re-read every 2s too. (3) reftable has no files under refs/, so .git/reftable is watched as well. (4) idle before, measured on 12 ref-only tickets, 30s: 70 git processes, 5 per tick
- **2026-12-28 07:51 · alex** — measured idle, isolated clone, 12 tickets (11 ref-only, 1 as a file), both builds side by side, 40s after a 10s warm-up, git counted by a wrapper on PATH: before (0b17fc79c) 108 git processes = 6 per tick (54 for-each-ref objectname, 36 rev-parse, 18 for-each-ref refname); after 2 (the 30s net). Not counted: the fetch from the remote on its own timer.
- **2026-12-28 07:54 · alex** — dead end: a test with one move after pack-refs passes even when new folders are never watched, because the parent's CREATE event covers the first move; the test makes two moves per packing for that reason (checked by switching the re-watch off: it then fails)
- **2026-12-28 07:54 · alex** — waiting: go test -race of internal/tui, core/ticket, core/gitref, core/refsync (jaira queue, suite) since 07:54
