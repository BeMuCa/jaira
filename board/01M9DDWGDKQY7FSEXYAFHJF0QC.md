---
id: 01M9DDWGDKQY7FSEXYAFHJF0QC
title: "Der Teamlead schneidet ein zu grosses Ticket in kleinere, verlinkte Tickets, bevor es gebaut wird"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Kein Ticket kommt mehr so gross in signoff, dass ein Mensch es nicht in einer Sitzung pruefen kann."
context: |-
  WQNRQN kam mit +8268 Zeilen, 67 Dateien und 60 Commits in signoff. Es traegt das ganze Postfach, dazu VX6N7V auf demselben Branch.
  Berk am 09.12.: zu grosse Tickets, z. B. ab 8 DoD-Punkten, soll der Teamlead in kleinere Happen schneiden und verlinken.
  Die Teamlead-Regeln stehen in core/role/builtin/jaira-teamlead/SKILL.md.
  Ob kleinere Tickets Tokens sparen, ist nicht gemessen: jedes Ticket laeuft durch alle Lanes (feste Kosten pro Ticket), dafuer liest jede Lane einen kleineren Diff und es gibt weniger Ruecklaeufe. Messen geht mit dem Benchmark TGZQRJ.
definition-of-done: "Die Teamlead-Rolle prueft vor dem Start jedes Ticket: ab 8 DoD-Punkten oder bei mehr als einem eigenstaendig auslieferbaren Teil wird es in Folgetickets geschnitten (--follows oder --parent), jedes allein mergebar"
tags:
  - lanes
blocked-by: []
related:
  - 01M6HZQN4HSDJ55MYC5AWQNRQN
commits: []
created-at: 2026-12-09T12:54:04Z
updated-at: 2026-12-13T21:54:44Z
updated-by: Berk
---

# Der Teamlead schneidet ein zu grosses Ticket in kleinere, verlinkte Tickets, bevor es gebaut wird

## Definition of Done

- [ ] Die Teamlead-Rolle prueft vor dem Start und waehrend der Arbeit: geht ein Ticket ueber sein urspruengliches Ziel hinaus oder enthaelt es Arbeit, die nicht zu seiner Aufgabe gehoert, wird dieser Teil als eigenes Ticket abgeschnitten (--follows oder --parent), jedes allein mergebar
- [ ] Der Schnitt steht als Notiz am Ursprungsticket: welche Teile, warum so geschnitten
- [ ] Waechst ein Ticket waehrend der Arbeit ueber sein Ziel hinaus, meldet die Lane das (Notiz plus Vorschlag fuer das abgeschnittene Ticket), statt weiterzubauen
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-13 21:54 · Berk** — Berk 13.12.: nicht die Zahl der DoD-Punkte ist die Grenze, sondern ob ein Ticket ueber sein urspruengliches Ziel hinausgeht und Arbeit enthaelt, die nicht zu seiner Aufgabe gehoert. Wie klein geschnitten wird, kann spaeter eine Teamlead-Einstellung werden (Brainstorm Teamlead-Stile, 13.12.); das heutige Verhalten bleibt der Standard.
