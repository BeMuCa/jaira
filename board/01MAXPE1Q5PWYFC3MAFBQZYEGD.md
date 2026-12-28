---
id: 01MAXPE1Q5PWYFC3MAFBQZYEGD
title: "jaira web schlaegt beim Schreiben einer Nachricht nach @ Personen, Tickets und Milestones vor"
status: backlog
ready: false
creator: alex
goal: "Wer in jaira web eine Nachricht schreibt, waehlt nach @ aus einer Liste, statt Namen und Handles auswendig zu tippen."
context: |-
  In jaira web muss man nach @ den Namen, das Handle oder den Milestone genau tippen; im Terminal (Comms, seit T81WNT) erscheint dort eine Liste.
  Der Teamlead hat das am 2026-12-28 aus T81WNT herausgenommen, weil es im Web mehr als ein paar Zeilen ist.
  Es fehlt: eine Liste am Textfeld in core/web/ui/src/pages/messages/ui/ChatView.svelte und ihre Daten. GET /api/messages liefert Personen, aber weder Tickets noch Milestones.
  Die Regeln stehen in internal/tui/chatmention.go (suggestions): Personen, dann Milestones, dann Tickets; nichts nach einem fertigen Namen mit Leerzeichen.
definition-of-done: "Nach @ erscheint im Textfeld eine Liste mit Personen, Milestones und Tickets, gefiltert nach dem Getippten; Test"
tags:
  - web
blocked-by: []
related: []
follows: 01MAWY4WK88Y5STWGG9KT81WNT
commits: []
created-at: 2026-12-28T06:47:01Z
updated-at: 2026-12-28T06:47:01Z
---

# jaira web schlaegt beim Schreiben einer Nachricht nach @ Personen, Tickets und Milestones vor

## Definition of Done

- [ ] Nach @ erscheint im Textfeld eine Liste mit Personen, Milestones und Tickets, gefiltert nach dem Getippten; Test
- [ ] Bedienbar mit Tastatur, Maus und Finger; Strg+Enter sendet weiterhin; geprueft im Browser am Telefon und am Rechner

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

