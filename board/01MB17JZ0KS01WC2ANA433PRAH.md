---
id: 01MB17JZ0KS01WC2ANA433PRAH
title: "Vollmacht: auch 'jaira reject' nimmt kein fremdes Ticket weg"
status: backlog
ready: false
creator: Sascha
goal: "Solange die Vollmacht gilt, nimmt ein Agent einem anderen auch ueber reject und pull kein Ticket weg."
context: |-
  Bekannte Grenze aus 3YBZEQ: unter der Vollmacht lehnen 'jaira set assignee=' und 'jaira take' ein fremdes Ticket ab. 'jaira reject --force' und danach 'jaira pull' tun es noch.
  --force bei reject ist Agenten schon durch ihre Rolle verboten, darum kein Blocker.
  Loesung: reject stellt dieselbe Frage wie set und take, eine Zeile und ein Test.
definition-of-done: "Unter der Vollmacht lehnt 'jaira reject --force' eines Agenten ein fremdes Ticket mit Exit 3 ab; Test"
tags:
  - cli
blocked-by: []
related: []
follows: 01MAY9KGR6AYHJGYPK123YBZEQ
commits: []
created-at: 2026-12-29T15:44:31Z
updated-at: 2026-12-29T15:44:31Z
---

# Vollmacht: auch 'jaira reject' nimmt kein fremdes Ticket weg

## Definition of Done

- [ ] Unter der Vollmacht lehnt 'jaira reject --force' eines Agenten ein fremdes Ticket mit Exit 3 ab; Test
- [ ] Ohne Vollmacht und fuer die Person selbst aendert sich nichts; Test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

