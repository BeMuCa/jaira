---
id: 01MAYVV43QR8P3GG72BXGZCHG4
title: "jaira web: Aenderungen am Board erscheinen sofort statt nach Timer"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer das Board im Web offen hat, sieht jede Aenderung sofort."
context: |-
  Heute fragt die Seite in Abstaenden nach; bis dahin zeigt sie einen alten Stand.
  Entscheidung Alex 2026-12-28: Funktionen aus PR 392 (kinan9011) kommen in Teilen, selbst gebaut, in unserem schlichten Design ohne Marke. Den Seiten-Code des PRs (core/web/ui) nicht oeffnen: seine Vorlage steht unter AGPL, jaira unter MIT. Hier steht das Verhalten, das reicht.
definition-of-done: "Aendert ein Agent, das Terminal oder ein Fetch ein Ticket, zeigt die offene Seite es ohne Neuladen; Test"
tags:
  - web
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T17:40:46Z
updated-at: 2026-12-28T17:40:46Z
---

# jaira web: Aenderungen am Board erscheinen sofort statt nach Timer

## Definition of Done

- [ ] Aendert ein Agent, das Terminal oder ein Fetch ein Ticket, zeigt die offene Seite es ohne Neuladen; Test
- [ ] Bricht die Verbindung ab, verbindet die Seite sich neu und holt den ganzen Stand; bis dahin sagt sie, dass sie offline ist; Test
- [ ] Ein angefangener Text, eine offene Karte und die Scrollposition bleiben beim Aktualisieren stehen
- [ ] Eine offene Seite im Hintergrund kostet den Server fast nichts; gemessen, Zahl in der Notiz
- [ ] Zugriff wie bisher (Host, Origin, --allow-host); dist neu gebaut; core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

