---
id: 01MASY0WSN2JC6TZ872XM822AE
title: Das Board zeigt eine Ref-Aenderung sofort per Ereignis statt ueber den 2-Sekunden-Takt
status: backlog
ready: false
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
updated-at: 2026-12-26T19:42:40Z
---

# Das Board zeigt eine Ref-Aenderung sofort per Ereignis statt ueber den 2-Sekunden-Takt

## Definition of Done

- [ ] Ein Move in einem anderen Worktree erscheint im offenen Board durch das Ereignis, nicht erst durch den Takt; Test
- [ ] Nach 'git pack-refs --all --prune' und nach 'git gc' kommen weitere Aenderungen noch als Ereignis an; Test
- [ ] Kommt kein Ereignis (Beobachten nicht moeglich), zeigt das Board die Aenderung spaetestens nach 30 s; Test
- [ ] Die Zahl der git-Prozesse im Leerlauf ist vorher und nachher gemessen und steht am Ticket
- [ ] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

