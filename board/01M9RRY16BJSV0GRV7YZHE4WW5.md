---
id: 01M9RRY16BJSV0GRV7YZHE4WW5
title: "Brainstorm-Lane wird tatsaechlich benutzt: Teamlead und create setzen die Option, und der Lane-Prompt stellt die Fragen des Brainstorm-Skills"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Tickets mit unklarem Ziel laufen durch die Brainstorm-Lane, und dort werden dieselben Pruef-Fragen gestellt wie im Skill jaira-role-brainstorm."
context: |-
  Was falsch ist: Die Lane brainstorm (core/lane/builtin/05-brainstorm.md) laeuft nur, wenn am Ticket die Option brainstorm angehakt ist (requires-option). Niemand hakt sie an: kein Skill (jaira-teamlead, jaira-worker) erwaehnt --option brainstorm, und NewBody (core/ticket/body.go) startet alle Optionen leer. Auf diesem Board waren deshalb fast nie Tickets in der Lane.
  Zweitens: jaira create verlangt praktisch schon ein Ziel (--goal), und die Lane soll genau das Ziel erst erarbeiten. Wer create mit Ziel aufruft, braucht die Lane nie.
  Ausloeser: Berk 13.12.2026: 'wir sind nie auf der Lane gelandet, da sollten wir was aendern'.
  Prompt-Vergleich: Der Skill core/role/builtin/jaira-role-brainstorm/SKILL.md arbeitet vor dem Board (Idee -> Tickets) und sagt selbst 'This is not the brainstorm lane'. Ihn ganz als Lane-Prompt zu nehmen passt nicht: er legt neue Tickets an. Gut am Lane-Prompt: 2-3 Optionen, Empfehlung, Ziel schreiben, duenne Notiz -> human. Was der Lane fehlt und der Skill hat: Was hat es ausgeloest? Was wurde schon verworfen (Notizen, git, CLAUDE.md)? Was muesste wahr sein, damit es eine schlechte Idee ist? Verstoesst es gegen eine Projekt-Grenze? Darf mit 'kein Ticket' enden (dann Frage 'reject?' in human).
  Optionen fuer den Ausloeser: (a) jaira-teamlead/jaira-worker: Ticket ohne klares Ziel oder mit mehreren Wegen -> --option brainstorm; (b) jaira create ohne --goal hakt brainstorm selbst an; (c) beides. Empfehlung: (c).
definition-of-done: jaira create ohne --goal legt das Ticket mit angehakter Option brainstorm an; mit --goal bleibt es wie heute; Test
tags:
  - lanes
blocked-by: []
related: []
commits: []
created-at: 2026-12-13T22:38:48Z
updated-at: 2026-12-13T22:38:48Z
---

# Brainstorm-Lane wird tatsaechlich benutzt: Teamlead und create setzen die Option, und der Lane-Prompt stellt die Fragen des Brainstorm-Skills

## Definition of Done

- [ ] jaira create ohne --goal legt das Ticket mit angehakter Option brainstorm an; mit --goal bleibt es wie heute; Test
- [ ] jaira-teamlead SKILL.md sagt, wann er --option brainstorm setzt (Ziel unklar oder mehrere Wege)
- [ ] Der Lane-Prompt 05-brainstorm.md fragt nach Ausloeser, schon Verworfenem, Gegenargument und Projekt-Grenzen und darf mit 'reject?' in human enden; Ausgabe bleibt ein goal
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

