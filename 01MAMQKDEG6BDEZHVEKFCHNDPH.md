---
id: 01MAMQKDEG6BDEZHVEKFCHNDPH
title: "jaira web: am Rechner entscheiden, mit Windows Hello oder Touch ID"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Person entscheidet auch am Rechner im Browser ueber ein Ticket, genauso sicher wie am Handy."
context: |-
  Alex am 2026-12-24: die Seite soll am Rechner und am Handy nutzbar sein. Execute verlangt heute ein registriertes Geraet mit Passkey.
  Der Code in core/web/ui/src/pages/waiting/model/passkey.ts ist nicht an das iPhone gebunden (userVerification required, ES256), am Rechner hat es niemand probiert; Texte und Befehle sagen ueberall 'phone'.
  Sorge: laufen Agenten auf demselben Rechner wie der Browser, duerfen sie die Freigabe nicht ausloesen koennen.
definition-of-done: "Ein Rechner registriert sich mit dem Einmal-Code wie ein Handy, mehrere Geraete nebeneinander; Execute, Antworten und Overview gehen dort; Test mit virtuellem Passkey"
tags:
  - web
  - acceptance
blocked-by:
  - 01MAMQK9WKXADCVJH6KJM95NQG
related: []
follows: 01MAMQK9WKXADCVJH6KJM95NQG
commits: []
created-at: 2026-12-24T19:14:15Z
updated-at: 2026-12-24T19:14:15Z
---

# jaira web: am Rechner entscheiden, mit Windows Hello oder Touch ID

## Definition of Done

- [ ] Ein Rechner registriert sich mit dem Einmal-Code wie ein Handy, mehrere Geraete nebeneinander; Execute, Antworten und Overview gehen dort; Test mit virtuellem Passkey
- [ ] Jede Entsperrung verlangt die Person (Gesicht, Finger oder PIN); ein Geraet ohne diese Pruefung wird abgelehnt; Test
- [ ] Was ein Agent auf demselben Rechner bei offener Sitzung koennte, ist geprueft und in docs/PHONE.md ehrlich beschrieben; eine kuerzere Sitzung am Rechner ist erwogen und die Wahl begruendet
- [ ] Texte sagen 'device' statt 'phone', wo beides gemeint ist; 'jaira web phone' geht weiter; bestehende Registrierungen bleiben gueltig, Test
- [ ] seen by a person: am Windows-Rechner registriert und ein Ticket mit Execute entschieden
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

