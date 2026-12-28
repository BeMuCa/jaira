---
id: 01MAY9KGR6AYHJGYPK123YBZEQ
title: "Eigene Vollmacht: der Teamlead nimmt ab, fuehrt nach done und merged, wenn die Person weg ist"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Ist die Person weg, arbeitet das Projekt bis zum Ende weiter: signoff, done, Pull Request und Merge macht der Teamlead; ist sie am Rechner, nimmt sie selbst ab."
context: |-
  Entscheidung von Alex am 2026-12-28: zwei getrennte Einstellungen, die man zusammen einschalten kann: 'weg' (E38458) und diese Vollmacht. Sie gilt nur, solange man nicht am Rechner ist: 'Когда я возле компьютера, я буду сам смотреть.'
  Anlass: in zwei Projekten durfte der Teamlead schon auf Alex' Wort abnehmen, jaira kennt das aber nur fuer Pull Requests (.jaira/pr, .jaira/land). Er umgeht signoff darum bei jedem Ticket mit --force, was die Rolle verbietet, und Worker bauen Abnahmeseiten, die niemand oeffnet.
  Vorsicht: ein Agent darf sich die Vollmacht nicht selbst geben, auch nicht dadurch, dass er 'weg' setzt.
definition-of-done: "Die Vollmacht ist eine eigene Einstellung je Projekt und Person, Vorgabe aus; sie wirkt nur zusammen mit 'weg' und endet, sobald die Person zurueck ist; Test aller vier Kombinationen (decision Alex 2026-12-28)"
tags:
  - gates
  - cockpit
  - roles
blocked-by:
  - 01MAY64PBSS7M7BM6VXAE38458
related:
  - 01MAY8X26VZYCYV52FXF52P4MZ
  - 01M55VN02AXPN8W084A3VW1WB1
commits: []
created-at: 2026-12-28T12:22:03Z
updated-at: 2026-12-28T12:22:03Z
---

# Eigene Vollmacht: der Teamlead nimmt ab, fuehrt nach done und merged, wenn die Person weg ist

## Definition of Done

- [ ] Die Vollmacht ist eine eigene Einstellung je Projekt und Person, Vorgabe aus; sie wirkt nur zusammen mit 'weg' und endet, sobald die Person zurueck ist; Test aller vier Kombinationen (decision Alex 2026-12-28)
- [ ] Einschalten kann sie nur die Person: im Terminal, im Cockpit oder im Web mit entsperrtem Geraet; Aufrufe eines Agenten werden abgelehnt; Test
- [ ] Rechte wirken nur, wenn die Person selbst 'weg' gesetzt oder geschrieben hat; ein vom Agenten allein gesetztes 'weg' macht nur still; Test
- [ ] Mit Vollmacht: signoff -> done, Pull Request oeffnen und mergen ohne --force; ohne sie bleibt alles wie heute; Test
- [ ] Pflicht bleiben: Definition of Done, Review im frischen Agenten, kein Blocker, gruene CI auf dem letzten Commit; Push am Pull Request vorbei, Loeschen von Fremdem und neue Rechte sind nicht enthalten
- [ ] Am Ticket steht 'vom Teamlead abgenommen, Person war weg'; Board, Web und Zusammenfassung zeigen es, und die Rueckkehr nennt alle so abgenommenen Tickets
- [ ] Eine Abnahmeseite entsteht dann nur auf Wunsch
- [ ] Tickets, die einer anderen Person gehoeren, bleiben unberuehrt; Test
- [ ] core/shipped/shipped.sha256 stimmt; docs/COMMANDS.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

