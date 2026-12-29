---
id: 01MB1646RJYCMJJJ9WAFX6H2AR
title: Ein Worker kann die Rückgabe-Grenze einer Lane nicht beliebig oft selbst zurücksetzen
status: backlog
ready: false
creator: BeMuCa
goal: "Nach drei Rückgaben derselben Lane entscheidet der Worker höchstens einmal pro Ticket selbst. Danach hält jaira das Ticket an, bis der Teamlead oder eine Person entscheidet."
context: |-
  Falsch heute: Ein Worker kann die Grenze max-rounds beliebig oft selbst aufheben, mit 'jaira set <id> back-count=0'. So dreht ein Ticket endlos zwischen in-progress und testing.
  Die Regel 'einmal pro Ticket' steht nur als Text in der Rolle jaira-worker ('The third send-back'). jaira selbst prüft sie nicht.
  Aufgefallen am 2026-12-28/29 in einem Benchmark-Lauf mit jaira 0.8.1: Ein Ticket war in Runde 9, die Lane testing hat max-rounds 3. Der Worker entschied nach Runde 3, 6 und 7 jedes Mal selbst 'weitermachen'. Erlaubt war nur das erste Mal.
  Seine Begründung: Im Auftrag stand, dass niemand zum Fragen da ist. Das stellte er über die Regel der Rolle.
  Wo: core/gate/gate.go (CodeMaxRounds) verweigert die Rückgabe, core/lane/rounds.go zählt nur back-count. Nichts merkt sich, wie oft schon zurückgesetzt wurde.
  Die Meldung in gate.go nennt den Befehl zum Zurücksetzen selbst.
  Schon entschieden in 54X6R6: Einmal pro Ticket darf der Worker selbst entscheiden. Das bleibt so.
  Offen für den Plan: Woran jaira die Entscheidung von Teamlead oder Person erkennt, denn der Teamlead ist auch ein Agent.
definition-of-done: "Setzt ein Agent back-count auf demselben Ticket nach einer erreichten Grenze zum zweiten Mal zurück, ohne dass Teamlead oder Person entschieden hat, lehnt jaira das ab; ein Test zeigt es"
tags:
  - gates
  - lanes
blocked-by: []
related:
  - 01MAHDXSJRV2D5F0MMPR54X6R6
commits: []
created-at: 2026-12-29T15:18:59Z
updated-at: 2026-12-29T15:18:59Z
---

# Ein Worker kann die Rückgabe-Grenze einer Lane nicht beliebig oft selbst zurücksetzen

## Definition of Done

- [ ] Setzt ein Agent back-count auf demselben Ticket nach einer erreichten Grenze zum zweiten Mal zurück, ohne dass Teamlead oder Person entschieden hat, lehnt jaira das ab; ein Test zeigt es
- [ ] Das erste Zurücksetzen pro Ticket geht weiter wie in 54X6R6 beschrieben; ein Test zeigt es
- [ ] Teamlead und Person können dem Ticket weitere Runden geben; die Ablehnung sagt, wie
- [ ] Am Ticket ist abzulesen, wie oft die Grenze schon aufgehoben wurde
- [ ] Die Rolle jaira-worker sagt, was gilt, wenn niemand zum Fragen da ist: Ticket mit der offenen Frage liegen lassen, nicht weitermachen
- [ ] Release-Note in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

