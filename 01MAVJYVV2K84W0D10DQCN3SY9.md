---
id: 01MAVJYVV2K84W0D10DQCN3SY9
title: Die Abschnitte der Notifications sind zugeklappt und zeigen dann nur das Neue
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Oeffnet man die Notifications, sieht man nur das noch nicht Gesehene; das Alte klappt man bei Bedarf je Abschnitt auf."
context: |-
  Seit 0.7.3 (571PM3) stehen die Notifications in Abschnitten mit Ueberschrift, aber immer mit allen Eintraegen (renderNotifications in internal/tui/inbox.go, Abschnitte in core/inbox/inbox.go).
  Alte, schon gesehene Eintraege verdecken so die neuen.
  Wunsch von Berk am 27.12.2026.
definition-of-done: "Jeder Abschnitt ist beim Oeffnen zugeklappt: die Ueberschrift mit Anzahl gesamt und neu, darunter nur die ungesehenen Eintraege; Test"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-27T11:07:48Z
updated-at: 2026-12-27T22:58:13Z
updated-by: Berk
claimed-by: CN3SY9-worker
claimed-at: 2026-12-27T22:58:13Z
---

# Die Abschnitte der Notifications sind zugeklappt und zeigen dann nur das Neue

## Definition of Done

- [ ] Jeder Abschnitt ist beim Oeffnen zugeklappt: die Ueberschrift mit Anzahl gesamt und neu, darunter nur die ungesehenen Eintraege; Test
- [ ] Die Auswahl kann auf der Ueberschrift stehen; Enter klappt alle Eintraege auf und wieder zu, und man sieht, welcher Zustand gilt; Test
- [ ] Ein neuer Eintrag laesst sich direkt auswaehlen und oeffnen, ohne aufzuklappen; Test
- [ ] Ein Eintrag, der gerade durch die Auswahl gesehen wurde, verschwindet nicht unter der Auswahl, sondern erst beim naechsten Oeffnen oder Zuklappen; Test
- [ ] Eine Ueberschrift auszuwaehlen markiert keinen Eintrag als gesehen; x auf einer Ueberschrift loescht nichts; Test
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md; Hilfe (?) stimmt
- [ ] seen by a person: Abschnitte zu und auf im Board
- [ ] Die Abschnitte stehen nach Zeit: der Abschnitt mit der neuesten Meldung oben, auch innerhalb eines Abschnitts das Neueste zuerst; bei gleicher Zeit gilt die Reihenfolge Questions, Acceptance, Handed to you, PR, PR closed, Taken over, Rejected, Milestones and epics; Test
- [ ] Der Abschnitt Chat messages faellt weg: Nachrichten stehen nur noch im Chat-Tab, dort laesst sich alles, was bisher ueber die Notifications ging; keine Nachricht bleibt ungelesen haengen; Test
- [ ] Die Ueberschriften heissen kurz PR und PR CLOSED

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 22:51 · Berk** — Berk 2026-12-27: Abschnitte dynamisch nach der neuesten Meldung sortieren, wenn es nicht zu viel Umbau ist; sonst feste Reihenfolge wie im DoD-Punkt. Rejected bleibt ein eigener Abschnitt.
