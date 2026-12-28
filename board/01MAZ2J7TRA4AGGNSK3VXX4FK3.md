---
id: 01MAZ2J7TRA4AGGNSK3VXX4FK3
title: "Ein Worker auf einem anderen Computer erfaehrt nicht, dass sein Ticket zurueckkam"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Gibt jemand ein Ticket zurueck, macht sein Worker weiter, egal auf welchem Computer er laeuft."
context: |-
  Von Alex am 2026-12-28 bemerkt ('надо это пофиксить': das muss behoben werden).
  5KQQRJ lief per 'jaira worker start --on' auf dem zweiten Computer und kam in signoff. Alex gab es um 19:35 UTC mit drei Punkten zurueck: Ticket in in-progress, Grund als Notiz, der Worker dort stand still und wusste nichts.
  'jaira worker answer <ID> --on <Computer>' half nicht: 'asks nothing, as far as this computer knows' - es geht nur bei einer offenen Frage.
  Zwischen Computern gibt es heute nur start, stop, ls und answer (core/remote, internal/cli/workers_remote.go). Notloesung: worker stop --on, dann worker start --on; der neue Worker liest das Ticket.
definition-of-done: "Neuer Befehl 'jaira worker continue <ID> [--on <Computer>]': lebt der Worker dort und ist sein Kontext noch warm, macht er weiter, sonst startet ein neuer auf demselben Branch; Test"
tags:
  - core
blocked-by: []
related:
  - 01MAZ18HEJ6T00CSAXSKNDA9F2
commits: []
created-at: 2026-12-28T19:38:15Z
updated-at: 2026-12-28T19:40:12Z
updated-by: Sascha
---

# Ein Worker auf einem anderen Computer erfaehrt nicht, dass sein Ticket zurueckkam

## Definition of Done

- [ ] Neuer Befehl 'jaira worker continue <ID> [--on <Computer>]': lebt der Worker dort und ist sein Kontext noch warm, macht er weiter, sonst startet ein neuer auf demselben Branch; Test
- [ ] Uebertragen wird nur 'lies das Ticket und mach weiter', kein freier Text; der Grund steht als Notiz am Ticket; Test
- [ ] Give back im Cockpit, im Web und 'jaira move' aus signoff oder human zurueck rufen das selbst auf; die Person muss nicht wissen, wo der Worker laeuft; Test
- [ ] Der Empfaenger holt erst das Ticket und prueft, dass es noch im genannten Stand ist; sonst tut er nichts und meldet es; Test
- [ ] Ist der Computer aus oder laeuft dort kein listen, sagt es Cockpit, Web und Terminal nach hoechstens 2 Minuten und bietet an, hier weiterzumachen (Branch vom Remote); Test
- [ ] Steht ein Ticket laenger als 5 Minuten in einer Agenten-Lane und sein Worker still, meldet jaira das dem Teamlead; Test
- [ ] Nie zwei Worker fuer ein Ticket, auch nicht auf zwei Computern; Test
- [ ] Rollen (Teamlead, Worker, Dispatcher) nennen den Befehl; core/shipped/shipped.sha256, docs/COMMANDS.md, core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 19:40 · Sascha** — Nachtrag (teamlead 2026-12-28): Give back hat um 19:37 UTC doch etwas getan: das Cockpit auf dem Server startete dort einen NEUEN Worker (Tab 5KQQRJ/worker), weil es den laufenden auf dem anderen Computer nicht kennt. Der alte stand dort still weiter: also zwei Worker fuer ein Ticket, und die Arbeit wanderte vom freien auf den ueberlasteten Computer. Der alte ist mit 'worker stop --on' beendet.
