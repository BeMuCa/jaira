---
id: 01MAY96P52Z13MG9ZBH18TC0RA
title: "Tests-Modus 'ci': die ganze Suite laeuft nur in der CI des Pull Requests"
status: backlog
ready: true
creator: alex
assignee: alex
goal: Ein Projekt mit CI laesst die ganze Testsuite nur dort laufen; auf dem eigenen Rechner laufen nur die Tests der Aenderung.
context: |-
  Wunsch von Alex am 2026-12-28: der Modus, den das Board von jaira schon so benutzt, soll allgemein erlaubt sein, um Zeit zu sparen.
  Heute kennt .jaira/tests zwei Werte: 'all' (Vorgabe) und 'affected'. Auch bei 'affected' laeuft die ganze Suite noch einmal lokal, vor der letzten Abnahme oder vor dem Pull Request (jaira-role-pr); die CI laesst sie danach noch einmal laufen.
  Hier entscheidet der Teamlead das von Hand und sagt es jedem Worker und Reviewer einzeln. Am 2026-12-28 wartete ein Review rund 50 Minuten in der Schlange auf einen Lauf, den die CI ohnehin macht (M822AE).
definition-of-done: "'.jaira/tests' kennt 'ci': lokal laufen nur die Tests der Aenderung und .jaira/tests-always, die ganze Suite nur in der CI des Pull Requests; 'all' und 'affected' bleiben wie sie sind; Test"
tags:
  - gates
  - roles
blocked-by: []
related:
  - 01M5MNX3NGYBHKCQ2YBQ4N1B66
  - 01MAY8X26VZYCYV52FXF52P4MZ
commits: []
created-at: 2026-12-28T12:15:02Z
updated-at: 2026-12-28T12:15:02Z
---

# Tests-Modus 'ci': die ganze Suite laeuft nur in der CI des Pull Requests

## Definition of Done

- [ ] '.jaira/tests' kennt 'ci': lokal laufen nur die Tests der Aenderung und .jaira/tests-always, die ganze Suite nur in der CI des Pull Requests; 'all' und 'affected' bleiben wie sie sind; Test
- [ ] testing, review, Worker, Dispatcher, Tester, PR- und Teamlead-Rolle starten unter 'ci' nie die ganze Suite und warten nicht auf sie; auch kein Paket, das allein laenger als eine einstellbare Zeit braucht
- [ ] Ein DoD-Punkt, der die ganze Suite verlangt, haelt das Ticket vor signoff nicht auf; signoff zeigt 'ganze Suite: laeuft in der CI'
- [ ] Gemergt wird unter 'ci' nur, wenn die CI fuer genau den letzten Commit gruen ist; rot haelt den Merge auf und nennt den Test; Test
- [ ] Hat das Repo keine CI fuer Pull Requests, sagt jaira das und nimmt 'affected'; Test
- [ ] Der Modus ist auf der Settings-Seite des Boards und mit einem Befehl zu setzen, nicht nur in der Datei
- [ ] core/shipped/shipped.sha256 stimmt; docs/COMMANDS.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

