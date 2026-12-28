---
id: 01MAY9HWJKAZ7W81C613EJNK5X
title: "'jaira dod --text' nimmt den Haken weg, wenn sich ein Punkt aendert"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Ein geaenderter Punkt der Definition of Done gilt erst wieder als erfuellt, wenn er neu belegt ist."
context: "Rueckmeldung eines anderen Teamleads vom 2026-12-28: er aenderte drei Punkte nach einer Entscheidung der Person; alle drei blieben abgehakt, mit dem alten Beleg. '--todo --proof \"\"' nahm den Haken weg, der Beleg blieb stehen. So kommt ein Ticket mit einem nie geprueften Punkt durch das Gate."
definition-of-done: "'jaira dod <n> --text' an einem abgehakten Punkt nimmt Haken und Beleg weg und sagt es; der alte Beleg steht als Notiz am Ticket; Test"
tags:
  - cli
  - gates
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T12:21:09Z
updated-at: 2026-12-28T12:21:09Z
---

# 'jaira dod --text' nimmt den Haken weg, wenn sich ein Punkt aendert

## Definition of Done

- [ ] 'jaira dod <n> --text' an einem abgehakten Punkt nimmt Haken und Beleg weg und sagt es; der alte Beleg steht als Notiz am Ticket; Test
- [ ] Ein Schalter behaelt beides, fuer reine Schreibfehler; Test
- [ ] '--todo' nimmt auch den Beleg weg; Test
- [ ] docs/COMMANDS.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

