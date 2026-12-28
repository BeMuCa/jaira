---
id: 01MAY10PPX8BHD7G4GY06X32GG
title: "Der jaira-Block in AGENTS.md und CLAUDE.md kostet bei jeder Anfrage: nur einmal schreiben und kuerzen"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Ein Agent bekommt den jaira-Block hoechstens einmal, und nur das, was jede Session braucht; wer das Board bearbeitet, findet den Rest trotzdem."
context: |-
  Anlass: Alex fragte am 2026-12-28, wohin die Tokens gehen; ein anderes Projekt meldete die Doppelung.
  Heute schreibt 'jaira init/update' denselben Block (rund 2200 Woerter) in AGENTS.md und in CLAUDE.md. Bindet CLAUDE.md die AGENTS.md mit '@AGENTS.md' ein, bekommt der Agent ihn zweimal, mit jeder Anfrage.
  Das meiste darin braucht nur eine Session, die am Board arbeitet: Lanes, Milestones, Epics, Boards, Commit-Regeln.
  Zu bedenken:
  - jaira muss fuer jeden Agenten mit einer Shell gehen, nicht nur fuer Claude Code. Einen Skill liest nicht jeder; eine Datei oder ein Befehl, auf den der Block zeigt, schon.
  - Regeln, die auch ohne Board-Arbeit gelten (Handle im Commit, .jaira/tickets/ nicht von Hand aendern, kein PR ohne Auftrag), muessen im Block bleiben.
  - Was hinter 'jaira:local' steht, gehoert dem Projekt und bleibt unberuehrt.
  - CFN1YW aendert den Text des Blocks; darauf aufsetzen.
definition-of-done: "Bindet eine der beiden Dateien die andere ein, steht der Block nur in der eingebundenen; eine schon doppelte wird durch 'jaira update' aufgeraeumt; Test"
tags:
  - core
  - docs
blocked-by: []
related:
  - 01M263QP00MQZ4WR4VC5D4ETTS
  - 01MASY0EJRATMDH2TF73CFN1YW
commits: []
created-at: 2026-12-28T09:51:58Z
updated-at: 2026-12-28T12:04:24Z
updated-by: alex
---

# Der jaira-Block in AGENTS.md und CLAUDE.md kostet bei jeder Anfrage: nur einmal schreiben und kuerzen

## Definition of Done

- [ ] Bindet eine der beiden Dateien die andere ein, steht der Block nur in der eingebundenen; eine schon doppelte wird durch 'jaira update' aufgeraeumt; Test
- [ ] Der Block ist hoechstens 600 Woerter lang; der Rest steht an einer Stelle, die jeder Agent mit einer Shell lesen kann, und der Block sagt, wann man sie liest
- [ ] Text hinter jaira:local und um den Block herum bleibt erhalten; Test
- [ ] Ein Agent, der nur den kurzen Block hat, nimmt ein Ticket, arbeitet es und schliesst es ohne Regelverstoss ab; an einem Wegwerf-Board mit Claude Code ausprobiert, Ergebnis als Notiz
- [ ] Woerter vorher und nachher stehen in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 10:10 · alex** — 'jaira update --agent-file agents' haelt den Block schon heute nur in AGENTS.md und laesst in CLAUDE.md den Import '@AGENTS.md'. Zu tun bleibt: das von selbst erkennen, wenn die eine Datei die andere einbindet, und kuerzen.
- **2026-12-28 12:04 · alex** — Hinweis eines anderen Teamleads vom 2026-12-28, von Alex hier nicht selbst gesagt: sein Projektstandard kommt ohne CLAUDE.md aus, alle Regeln stehen in AGENTS.md. 'jaira update' darf dort keine CLAUDE.md neu anlegen, solange AGENTS.md den Block traegt; pruefen, dazu ein Test.
