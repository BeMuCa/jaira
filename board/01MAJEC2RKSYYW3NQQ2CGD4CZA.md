---
id: 01MAJEC2RKSYYW3NQQ2CGD4CZA
title: Zwei Acceptance-Fenster kurz nacheinander geoeffnet mischen ihre Tickets
status: backlog
ready: false
creator: Sascha
goal: "Das Acceptance-Fenster zeigt und wertet immer nur die Notizen des Tickets, das es im Titel nennt."
context: |-
  Oeffnet eine Person im Cockpit Acceptance auf Ticket A und gleich danach auf B, kann B ohne seine Notizen dastehen, auch ohne seinen Blocker.
  Dann steht dort 'Execute: done', und ein Druck nimmt B mit ungesehenem Blocker an, falls keine Pruefung von jaira es ablehnt.
  Ursache: openAcceptance in core/mod/builtin/jaira-cockpit/hooks/register.tsx schreibt die gemeinsamen Atome giving, choosing, seen und story mit Wartezeiten dazwischen. once() sperrt nur je Ticket. Antwortet jaira show fuer A spaeter als fuer B, ueberschreibt A die Daten von B.
  Nachgestellt in der Bugjagd zu V7Q8J5 mit einem angehaltenen jaira show fuer A. Der Fehler war vor V7Q8J5 da.
definition-of-done: "Antwortet jaira show fuer das zuerst geoeffnete Ticket zuletzt, zeigt das Fenster die Notizen und Marken des zuletzt geoeffneten; ein Test stellt es nach"
tags:
  - cockpit
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T21:54:29Z
updated-at: 2026-12-23T21:54:29Z
---

# Zwei Acceptance-Fenster kurz nacheinander geoeffnet mischen ihre Tickets

## Definition of Done

- [ ] Antwortet jaira show fuer das zuerst geoeffnete Ticket zuletzt, zeigt das Fenster die Notizen und Marken des zuletzt geoeffneten; ein Test stellt es nach
- [ ] Execute nimmt kein Ticket an, dessen Notizen das Fenster nicht geladen hat

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

