---
id: 01MAXAF3Q0SXC6KM84YEJJX2QB
title: Archivieren neben einer gleichzeitigen Aenderung laesst das Ticket auf dem Board und im Archiv zurueck
status: backlog
ready: false
creator: alex
goal: "Archive, Logbook, Delete und Restore verschieben eine Ticketdatei nie, waehrend eine andere Aenderung an demselben Ticket laeuft."
context: |-
  Ein Ticket kann nach dem Archivieren zugleich auf dem Board und im Archiv liegen.
  Store.Archive, Logbook, Delete und Restore (core/ticket/store.go:478, 653, 610, 928) nehmen die Ticketsperre nicht, die Mutate haelt.
  Beispiel: Archive laeuft, waehrend Mutate dasselbe Ticket gelesen und noch nicht geschrieben hat. Beide melden Erfolg, Mutate legt die Datei wieder an, und die Ref bekommt nach dem Ablegen wieder ein offenes Ticket.
  Nachgestellt im Bug-Hunt von TJS93Y am 2026-12-28 mit einem Archive innerhalb der Mutate-Funktion: 1 Datei auf dem Board, 1 im Archiv.
  Zu beachten: wer die Sperre schon haelt und Archive ruft, darf sich nicht selbst aussperren; die Aufrufer pruefen.
definition-of-done: "Ein Test, der ohne die Aenderung rot ist: Archive, Logbook, Delete und Restore neben einem laufenden Mutate lassen genau eine Datei zurueck"
tags:
  - concurrency
blocked-by: []
related: []
follows: 01MAX302MYZ6T24CN2C2TJS93Y
commits: []
created-at: 2026-12-28T03:17:52Z
updated-at: 2026-12-29T09:29:51Z
rejected-kind: obsolete
rejected-why: "Schon erledigt mit J1ZPNG und 3VFAH9. Alex am 2026-12-29 im Chat: 'Тикеты можешь реджектен'."
rejected-by: Sascha
rejected-at: "2026-12-29T09:29:51Z"
assignee: ""
updated-by: Sascha
---

# Archivieren neben einer gleichzeitigen Aenderung laesst das Ticket auf dem Board und im Archiv zurueck

## Definition of Done

- [ ] Ein Test, der ohne die Aenderung rot ist: Archive, Logbook, Delete und Restore neben einem laufenden Mutate lassen genau eine Datei zurueck

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

