---
id: 01MASY0ABFWQ2FWCFGXXJ1ZPNG
title: "Schreibbefehle brauchen keine Ticket-Datei mehr, die Marken 'pull it' und 'behind ref' verschwinden"
status: backlog
ready: false
creator: Sascha
goal: "Jedes Ticket laesst sich aus jedem Checkout lesen und aendern, ohne vorher 'jaira pull' zu tippen."
context: |-
  Heute lehnen note, move, dod, set und claim ab, wenn das Ticket nur auf seinem Ref liegt oder die Datei aelter ist: 'pull it first' (ErrOnRefOnly in core/ticket/store.go, StaleError in core/refsync/refsync.go).
  Zu bauen: diese Befehle lesen und schreiben den Ref direkt und legen keine Datei an.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Loest zwei Tickets ab, die dasselbe Problem mit Dateien flicken: 1K3RA8 (Branch feat/1K3RA8, holt die Datei selbst nach) und EZ3V6D (Marken entfernen). Vor dem Bauen beide lesen.
  Board ohne git oder ohne Remote: dort gibt es keine Refs, es schreibt weiter Dateien. Das war der Vorschlag auf AMJB8G; Berk hat dazu noch nichts gesagt.
  Wer ein Ticket in Arbeit nimmt (claim, pull), darf es damit nicht jemand anderem wegnehmen: die Pruefung auf den Assignee in Pull bleibt.
  Danach veraltet: 'pull it' in Hilfetexten, Rollen und dem Agenten-Block in CLAUDE.md.
definition-of-done: "note, move, dod, set und claim gehen auf ein Ticket ohne Datei in diesem Checkout; danach zeigt git status nichts Neues; ein Test je Befehl"
tags:
  - concurrency
  - cli
blocked-by:
  - 01MASY05X6P152ZGE0N8MHERA9
related:
  - 01M5MNWJF240306ZVDA41K3RA8
  - 01M5GFCE8T532CJF8NZMEZ3V6D
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T19:42:22Z
updated-at: 2026-12-26T19:42:22Z
---

# Schreibbefehle brauchen keine Ticket-Datei mehr, die Marken 'pull it' und 'behind ref' verschwinden

## Definition of Done

- [ ] note, move, dod, set und claim gehen auf ein Ticket ohne Datei in diesem Checkout; danach zeigt git status nichts Neues; ein Test je Befehl
- [ ] Die Marken 'pull it' und 'behind ref' kommen in TUI, 'jaira list' und Fehlermeldungen nicht mehr vor
- [ ] Eine vorhandene alte Datei verdeckt den Stand des Refs nicht und wird nicht auf den Ref zurueckgeschrieben; Test
- [ ] Ein Board ohne git oder ohne Remote schreibt weiter Dateien; Test
- [ ] Ein Ticket, das jemand anderem gehoert, wechselt den Assignee durch claim oder pull nicht stillschweigend; Test
- [ ] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

