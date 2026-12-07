---
id: 01M9815HF7AVY5J45ZYQRA4YEJ
title: "Tickets und Git lokal: Ideen-Sammlung zu Refs, Suche und sofort sichtbaren Moves"
status: ideas
ready: true
creator: Berk
assignee: Berk
goal: "Alle Ideen dazu, wie jaira Tickets lokal in git haelt, an einer Stelle, damit Berk sie spaeter in einem Rutsch entscheiden und in Tickets schneiden kann."
context: |-
  Gesammelt am 30.11. und 07.12. im Chat mit Berk und in Fables Brainstorm zu AMJB8G (Notiz steht auf AMJB8G).
  Problem heute: ein Ticket gibt es zweimal, als Datei in .jaira/tickets und als Ref refs/jaira/tickets/<ULID>. Am 07.12.: 79 Dateien, 250 Refs. Die Datei haengt dem Ref oft hinterher ('pull first', 'behind ref', geaenderte Ticket-Dateien in git status auf master, Merge-Konflikte in Ticket-Dateien).
  Problem 2: der lokale Ref bewegt sich erst, nachdem der Remote den Push angenommen hat (core/gitref/gitref.go:515-524, publish). Ohne Netz sieht das Board im Haupt-Checkout die Moves der Worker nicht.
  Problem 3: das Board merkt Ref-Aenderungen nur ueber den 2-s-Tick (core/refsync, Ahead); fsnotify beobachtet nur TicketsDir und SessionsDir (internal/tui/model.go:941-993).

  Ideen, von Berk gutgeheissen:
  - Eine einzige Kopie pro offenem Ticket, an der alle arbeiten (Hauptsession und alle Worker). Berk 07.12.: 'klingt sehr gut, sollten wir ausbessern'.
  - Lokaler Ref bewegt sich sofort; was der Remote bestaetigt hat, steht auf einem zweiten Ref, wie master und origin/master. Fables Folge-Ticket T3, mit Spike vorweg. Berk 07.12.: 'klingt gut'.

  Ideen, noch offen:
  - Hybrid (Fables Empfehlung): offene Tickets nur auf dem Ref, abgelegte (logbook/archive) als Dateien.
  - Berks Variante 07.12.: Ref UND lokale Datei behalten. Die lokalen Dateien dienen nur als Such-Index (grep, Duplikat-Suche vor create); bei Treffern holt jaira genau diese Tickets frisch vom Ref. Offene Frage: wie verhindert man, dass jemand die veraltete Datei liest oder editiert (z. B. als git-ignorierten Cache statt eingecheckter Datei)?
  - Suche ohne Dateien: 'jaira list -q <text>' sucht schon heute ueber Titel, Goal und ID, ohne Netz, auch in Tickets, die nur auf dem Ref liegen. Volltext ueber den Body fehlt.
  - Board merkt Ref-Aenderung per Ereignis statt Polling: .git beobachten (packed-refs nach Name, refs-Kette), bei CREATE neu anmelden; git pack-refs/gc loescht sonst den Watch. Ein langsamer Sicherheits-Tick (~30 s) bleibt.
  - Sessions der Worktrees im Haupt-Board zeigen (FWEF0J) ueber RepoStateDir, nicht ueber einen Ref.

  Risiken (aus AMJB8G):
  - Ein alter jaira-Build haelt einen vorgezogenen lokalen Ref fuer bestaetigt und pusht falsch.
  - Boards ohne git brauchen weiter Dateien: zwei Speicherarten, mehr Code.
  - Ein Ticket nur in .git ist fuer ls, grep und Editor-Suche unsichtbar. Berk 07.12.: Token-Kosten bei der Duplikat-Suche beachten.

  Offene Fragen an Berk aus AMJB8G: F1 duerfen Boards ohne git Dateien behalten; F2 Wortlaut der Storage-Constraint in CLAUDE.md; F3 reicht ein 'jaira edit'; F4 Sicherheits-Tick 30 s oder keiner.
definition-of-done: "Berk hat jede Idee als ja, nein oder spaeter markiert"
tags:
  - concurrency
blocked-by: []
related: []
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-07T10:35:37Z
updated-at: 2026-12-07T10:35:37Z
---

# Tickets und Git lokal: Ideen-Sammlung zu Refs, Suche und sofort sichtbaren Moves

## Definition of Done

- [ ] Berk hat jede Idee als ja, nein oder spaeter markiert
- [ ] Fuer jede Ja-Idee gibt es ein eigenes Ticket mit Goal und DoD, und dieses Ticket verweist darauf

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

