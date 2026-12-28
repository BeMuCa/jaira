---
id: 01MAY2VEW5YJZVR7CRYB868H39
title: "Das Modell ist je Ticket waehlbar, nicht nur je Projekt"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Der Teamlead schaetzt ein Ticket ein und gibt ihm sein Modell; jeder Worker dieses Tickets startet damit, auch nach einem Neustart."
context: |-
  Wunsch von Alex am 2026-12-28, ueber den Teamlead eines anderen Projekts gemeldet: klein (z.B. ein Bugfix) Haiku, mittel Sonnet, gross oder weitreichend Opus.
  Heute gilt ein Worker-Modell fuer das ganze Projekt: .jaira/models, sonst 'models' in ~/.jaira/settings.json. Ein Ticket kann keins haben.
  Wer ein einzelnes Ticket anders fahren will, aendert .jaira/models, startet spawn.sh und aendert die Datei zurueck. Starten zwei Tickets zugleich, bekommt eins das falsche Modell.
  Anlass: Haiku trug fuenf kleine Tickets, blieb aber an zwei grossen haengen; Sonnet machte beide fertig.
  Stellen: Modellwahl in core/role/builtin/jaira-dispatcher/scripts/spawn.sh (ab etwa Zeile 894), 'jaira roles list --json' (worker_model, worker_model_source), 'jaira show --for-lane' (model, model_source), Give back im Cockpit, 'jaira worker start'.
definition-of-done: "Ein Feld am Ticket nennt Modell und optional Effort, gesetzt bei 'jaira create' und spaeter mit 'jaira set'; es geht vor .jaira/models und settings.json; ohne das Feld bleibt alles wie bisher; Test"
tags:
  - core
  - roles
  - cockpit
blocked-by: []
related:
  - 01MAN16V5G9PJK8KMV0KHX1E36
  - 01M658C7SP4V29E95574CXH98W
  - 01M803BW9Q21K6F982HTHT600Q
commits: []
created-at: 2026-12-28T10:24:03Z
updated-at: 2026-12-28T10:24:03Z
---

# Das Modell ist je Ticket waehlbar, nicht nur je Projekt

## Definition of Done

- [ ] Ein Feld am Ticket nennt Modell und optional Effort, gesetzt bei 'jaira create' und spaeter mit 'jaira set'; es geht vor .jaira/models und settings.json; ohne das Feld bleibt alles wie bisher; Test
- [ ] spawn.sh, 'jaira worker start' und Give back starten den Worker mit dem Modell des Tickets; Test je Weg
- [ ] Festgelegt und getestet ist, was fuer die Lanes strong und cheap und fuer das Review eines solchen Tickets gilt
- [ ] 'jaira show' (auch --json, mit Quelle) und das Cockpit zeigen das Modell des Tickets
- [ ] Ein ungueltiger Wert wird abgelehnt und erreicht nie eine Shell; Test
- [ ] Die Teamlead-Rolle sagt: Groesse einschaetzen und das Modell beim Anlegen oder Starten setzen, mit der Zuordnung klein, mittel, gross
- [ ] core/shipped/shipped.sha256 stimmt; docs/COMMANDS.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

