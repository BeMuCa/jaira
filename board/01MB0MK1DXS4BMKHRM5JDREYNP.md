---
id: 01MB0MK1DXS4BMKHRM5JDREYNP
title: Ein neuer Titel aendert auch Ueberschrift und Dateinamen des Tickets
status: backlog
ready: false
creator: Sascha
goal: "Nach 'jaira set <id> title=...' zeigt das Ticket ueberall den neuen Titel, auch im Pull Request."
context: |-
  'jaira set <id> title=...' aendert nur das Frontmatter. Die Zeile '# Titel' im Text und der Dateiname behalten den alten Titel, und kein Befehl aendert sie.
  Anlass: ein anderer Teamlead hat am 2026-12-29 25 Tickets uebersetzt; die Merge Requests zeigen weiter die alte Sprache.
  Stellen: core/ticket/body.go (schreibt die Ueberschrift), core/ticket/id.go (Slug, Filename), 'jaira set', 'jaira export'.
definition-of-done: "Setzt man den Titel und gleicht die Ueberschrift noch dem alten, wird sie mit geaendert; eine von Hand geaenderte bleibt; Test"
tags:
  - core
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-29T10:12:30Z
updated-at: 2026-12-29T10:12:30Z
---

# Ein neuer Titel aendert auch Ueberschrift und Dateinamen des Tickets

## Definition of Done

- [ ] Setzt man den Titel und gleicht die Ueberschrift noch dem alten, wird sie mit geaendert; eine von Hand geaenderte bleibt; Test
- [ ] Der naechste Export und der Commit-Hook schreiben die Datei unter dem neuen Namen und nehmen die alte weg; zwei Dateien eines Tickets entstehen nie; Test
- [ ] Tickets, deren Titel schon geaendert wurde, lassen sich mit demselben Befehl nachziehen; Test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

