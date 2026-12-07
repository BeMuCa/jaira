---
id: 01M96YG9DNT5EN0SHTT6YH1X7K
title: "Kommt ein Ticket nach done und hat ein Folge-Ticket, fragt jaira, ob das Folge-Ticket jetzt dran ist"
status: backlog
ready: false
creator: Berk
goal: "Wer ein Ticket abschliesst, erfaehrt sofort, dass es offene Folge-Tickets hat (follows auf dieses), und kann sie mit einem Schritt anfangen oder bewusst liegen lassen."
context: |-
  Heute: weder 'jaira move ... --to done' noch 'jaira logbook' erwaehnen Folge-Tickets (geprueft 07.12 in internal/cli/move.go und logbook.go; flow.go, links.go, epics.go, delete.go nennen follows, aber nicht nach done). Folge-Tickets bleiben so unbemerkt im backlog liegen.
  Wunsch berkc 07.12: nach Abschluss fragen, ob das Folge-Ticket gemacht werden soll.
  Vorschlag: CLI druckt nach dem Move nach done die offenen Folge-Tickets (ID, Titel, Lane) und eine Zeile zum Anfangen (jaira claim <id>); --json liefert sie als Feld; die TUI fragt nach accept in signoff in einem kleinen Dialog (anfangen / spaeter). Agenten sehen es im JSON und melden es dem Menschen, statt es selbst zu starten.
definition-of-done: "jaira move <id> --to done nennt alle offenen Tickets mit follows=<id> mit ID, Titel und Lane und eine Zeile zum Anfangen; --json hat sie als Feld; Test"
tags:
  - cli
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-07T00:29:49Z
updated-at: 2026-12-07T00:29:49Z
---

# Kommt ein Ticket nach done und hat ein Folge-Ticket, fragt jaira, ob das Folge-Ticket jetzt dran ist

## Definition of Done

- [ ] jaira move <id> --to done nennt alle offenen Tickets mit follows=<id> mit ID, Titel und Lane und eine Zeile zum Anfangen; --json hat sie als Feld; Test
- [ ] Die TUI fragt nach dem Annehmen in signoff, ob ein Folge-Ticket jetzt angefangen werden soll (anfangen / spaeter); TUI-Test
- [ ] Ohne Folge-Tickets aendert sich die Ausgabe nicht; Test
- [ ] Release-Note-Zeile in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

