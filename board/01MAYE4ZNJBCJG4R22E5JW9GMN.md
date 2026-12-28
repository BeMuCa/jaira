---
id: 01MAYE4ZNJBCJG4R22E5JW9GMN
title: "Cockpit: eine Frage, die gleich nach dem Schliessen neu gestellt wird, geht nicht verloren"
status: backlog
ready: true
creator: alex
assignee: alex
goal: Jede neu gestellte Frage erreicht die Person.
context: |-
  Zwei Funde aus dem Review von DTC767 (2026-12-28):
  1. register.tsx, closeFromBoard: stellt eine Session dieselbe Frage neu, nachdem sie im Web geschlossen wurde, aber bevor das Cockpit das uebernimmt (etwa 10 s), verschwindet auch die neue. Vorschlag des Reviews: den Zeitpunkt der letzten Frage am Thread behalten und aeltere Schliessungen uebergehen; touchedAt taugt dafuer nicht.
  2. threads.ts, settled (etwa Zeile 370), schon frueher so: eine Frage, die beantwortet und in derselben Runde wortgleich neu gestellt wird, gilt als nie erledigt; ihre Antwort wird nicht festgehalten.
definition-of-done: "Beide Faelle mit Test: die neue Frage steht in Cockpit, Web und Comms, die Antwort auf die alte ist festgehalten"
tags:
  - cockpit
blocked-by: []
related:
  - 01MAY03HHNGAB0YECHYXDTC767
commits: []
created-at: 2026-12-28T13:41:29Z
updated-at: 2026-12-28T13:41:29Z
---

# Cockpit: eine Frage, die gleich nach dem Schliessen neu gestellt wird, geht nicht verloren

## Definition of Done

- [ ] Beide Faelle mit Test: die neue Frage steht in Cockpit, Web und Comms, die Antwort auf die alte ist festgehalten
- [ ] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

