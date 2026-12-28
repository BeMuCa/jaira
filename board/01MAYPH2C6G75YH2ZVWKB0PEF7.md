---
id: 01MAYPH2C6G75YH2ZVWKB0PEF7
title: "people trust und distrust: Hinweise und Randfaelle aus dem Review von FKB2JE"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Die Hinweise zu eigenen Computern stimmen in jeder Lage und nennen den Weg, der hilft."
context: |-
  Offene Punkte aus dem Review von FKB2JE (2026-12-28); keiner hielt es auf. Sie stehen woertlich in dessen 'review gaps'.
  Code: core/inbox/trust.go (keysOf, confirm, confirmOwn, disown, unheldText), core/inbox/box.go (over, Settle), internal/cli/people.go.
definition-of-done: "Der Hinweis own_line bleibt stehen, wenn ein Agent mit JAIRA_USER im selben Klon die Post holt; Test"
tags:
  - core
blocked-by: []
related:
  - 01MAYCG4FTR88G22GDK3FKB2JE
commits: []
created-at: 2026-12-28T16:07:54Z
updated-at: 2026-12-28T17:28:06Z
updated-by: Sascha
---

# people trust und distrust: Hinweise und Randfaelle aus dem Review von FKB2JE

## Definition of Done

- [ ] Der Hinweis own_line bleibt stehen, wenn ein Agent mit JAIRA_USER im selben Klon die Post holt; Test
- [ ] Auf einer Zeile mit dem Schluessel dieses Computers warten weitere Schluessel auch dann auf eine Bestaetigung, wenn die Zeile anders heisst als hier bekannt; Test
- [ ] Lehnt 'people trust --own' oder 'people distrust' ab, nennt die Antwort den Befehl, der hilft; Test je Fall
- [ ] 'people distrust' nennt die Schluessel, die ueber den zurueckgenommenen dazukamen, und sagt, wo einer neu zu bestaetigen ist; Test
- [ ] Der Hinweistext stimmt auch, wenn die Person eine zweite, hier bekannte Zeile hat; core/release/notes/<ID>.md
- [ ] Ein Name aus 'jaira whoami --here' zaehlt als auf diesem Computer gehalten, wie der aus --set; der Hinweis own_line nennt fuer ein einzelnes Board --here; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 17:28 · Sascha** — Gesehen am 2026-12-28 mit 0.8.5: nach 'jaira whoami --here Alex' blieb der Hinweis own_line stehen; erst eine Zeile in ~/.jaira/identity half (Box.held in core/inbox/trust.go).
