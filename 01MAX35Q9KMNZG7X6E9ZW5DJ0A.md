---
id: 01MAX35Q9KMNZG7X6E9ZW5DJ0A
title: "Zwei verschiedene Lanes laufen parallel nebeneinander, bevor das Ticket weitergeht"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Ein Ticket kann zugleich in zwei verschiedenen Lanes bearbeitet werden (z.B. Testing und Critique) und geht erst weiter, wenn beide fertig sind."
context: |-
  Heute hat ein Ticket genau einen Status, und ein Board ist eine Reihenfolge von Lanes. agents: N (FSPJP9) startet N Agenten auf DERSELBEN Lane, nicht zwei verschiedene.
  - Berk am 28.12.2026: beim Platzieren im Graph soll 'parallel zu einer Lane' gehen.
  - Das aendert das Ticketformat (ein Status reicht nicht mehr), das Gate, move, next, das Mergen von Tickets und die Darstellung. Deshalb getrennt vom Platzieren vor/hinter.
  - Erst denken, dann bauen. Zu klaeren: wo der Stand der zweiten Lane steht, was passiert, wenn eine der beiden zurueckschickt, und ob eine Gruppe von Prompts in einer Lane denselben Nutzen kleiner bringt.
definition-of-done: "Ein Brainstorm am Ticket nennt mindestens zwei Wege mit Kosten, darunter 'mehrere Prompts in einer Lane', und Berk hat einen gewaehlt"
tags:
  - lanes
blocked-by: []
related: []
follows: 01M9WPNK7AFFJ021WMNCJV6Q8C
commits: []
created-at: 2026-12-28T01:10:25Z
updated-at: 2026-12-28T01:10:25Z
---

# Zwei verschiedene Lanes laufen parallel nebeneinander, bevor das Ticket weitergeht

## Definition of Done

- [ ] Ein Brainstorm am Ticket nennt mindestens zwei Wege mit Kosten, darunter 'mehrere Prompts in einer Lane', und Berk hat einen gewaehlt
- [ ] Die weiteren DoD-Punkte sind nach der Wahl geschrieben

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

