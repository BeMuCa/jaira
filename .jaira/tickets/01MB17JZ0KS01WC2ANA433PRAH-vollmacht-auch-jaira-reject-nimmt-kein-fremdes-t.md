---
id: 01MB17JZ0KS01WC2ANA433PRAH
title: "Vollmacht: auch 'jaira reject' nimmt kein fremdes Ticket weg"
status: in-progress
ready: true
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
updated-at: 2026-12-29T22:40:13Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-4151819
claimed-at: 2026-12-29T22:39:31Z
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
- **2026-12-29 22:38 · Sascha** — Teamlead 2026-12-29 (Alex away, usage limit short): branched from feat/3ybzeq (PR 419, not merged yet). Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-29 22:40 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
