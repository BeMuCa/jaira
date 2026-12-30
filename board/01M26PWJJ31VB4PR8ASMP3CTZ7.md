---
id: 01M26PWJJ31VB4PR8ASMP3CTZ7
title: Ein erzwungener Move nach done laesst keine offene Checkliste zurueck
status: backlog
ready: false
creator: BeMuCa
goal: "Nach einem 'move --force --to done' steht nie ein done-Ticket mit unerfuelltem DoD auf dem Board."
context: |-
  Aus notes/jaira_findings_2026-09-11.md, Punkt 2, requirementsgenie-Board. RKZG83 wurde mit --force nach done geschoben. Die Ablehnung wurde korrekt gedruckt, aber danach stand das Ticket als done mit DoD 0/1 da. Berk musste 'jaira dod RKZG83 1 --done' von Hand nachschieben.
  So ist es gebaut: core/move/move.go:106 - 'if len(vs) > 0 && !req.Force' - force ueberspringt ALLE Violations und schreibt danach nur status. Kein Nachziehen, kein Sonderfall.
  Verifiziert am 10.09. auf einem Wegwerf-Board: signoff -> done --force, Exit 0, sechs ueberschriebene Refusals, der offene DoD darunter.
  Berks Vorschlag: entweder beim Force das Haekchen mitziehen, oder ein eigenes --force-dod verlangen, damit done nie mit offener Checkliste koexistiert. Das Mitziehen ist NICHT selbstverstaendlich richtig - ein automatisch gesetzter Haken ist eine Unterschrift, die niemand geleistet hat. Eine dritte Moeglichkeit ist, den Widerspruch nur sichtbar zu machen statt ihn aufzuloesen.
  Verwandt, aber nicht dasselbe: 48QE0E will den DoD-Gate schon vor der menschlichen Lane greifen lassen. Dieses Ticket handelt vom Force-Pfad danach.
definition-of-done: "Ein 'move --force --to done' mit offenem DoD hinterlaesst keinen Zustand, in dem 'done' und offene Checkliste widerspruchslos nebeneinanderstehen; die gewaehlte Loesung ist im Ticket begruendet; Tests decken sie ab; go test ./... -race gruen"
tags:
  - gates
blocked-by: []
commits: []
created-at: 2026-09-10T22:26:50Z
updated-at: 2026-09-10T22:26:50Z
---

# Ein erzwungener Move nach done laesst keine offene Checkliste zurueck

## Definition of Done

- [ ] Ein 'move --force --to done' mit offenem DoD hinterlaesst keinen Zustand, in dem 'done' und offene Checkliste widerspruchslos nebeneinanderstehen; die gewaehlte Loesung ist im Ticket begruendet; Tests decken sie ab; go test ./... -race gruen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

