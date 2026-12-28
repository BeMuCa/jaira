---
id: 01MAYY68ZR4F3NQ86CWV3777YG
title: "Lieferung: ein voller Testlauf fuer alle, und bei Rot findet jaira den Schuldigen"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: Fuenf fertige Tickets kosten einen vollen Testlauf statt fuenf.
context: |-
  Wunsch von Alex am 2026-12-28: der Teamlead sagt, welche Tickets zusammen gehen; dann laufen auch Tests, Abnahme und Pull Request zusammen, um Maschine und Zeit zu sparen.
  Der Worker testet nur seine Aenderung; die ganze Suite laeuft einmal ueber den vereinten Branch, in der CI oder, ohne CI, auf dem Rechner.
  Preis: das erste fertige Ticket wartet auf die anderen, und ein roter Lauf braucht weitere, um den Grund zu finden.
definition-of-done: "Die volle Suite laeuft einmal je Lieferung ueber genau den Commit, der gemergt wird; Test"
tags:
  - core
blocked-by:
  - 01MAYY63GQRVDDQJKMTV0MTVN8
  - 01MAY96P52Z13MG9ZBH18TC0RA
related: []
commits: []
created-at: 2026-12-28T18:21:49Z
updated-at: 2026-12-28T18:21:49Z
---

# Lieferung: ein voller Testlauf fuer alle, und bei Rot findet jaira den Schuldigen

## Definition of Done

- [ ] Die volle Suite laeuft einmal je Lieferung ueber genau den Commit, der gemergt wird; Test
- [ ] Ist sie rot und der Test keinem Ticket zuzuordnen, teilt jaira die Lieferung und prueft die Haelften, bis das Ticket feststeht; das kommt heraus, die anderen gehen weiter; Test
- [ ] Ein Ticket wartet hoechstens eine einstellbare Zeit auf die anderen (Vorgabe 30 Minuten), dann geht los, was fertig ist, ausser es haengt per blocked-by daran; Test
- [ ] Je Projekt einzuschalten, Vorgabe aus
- [ ] Gemessen an drei echten Lieferungen: volle Laeufe und Wartezeit vorher und nachher, Zahlen in der Notiz
- [ ] docs/COMMANDS.md, core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

