---
id: 01MAWY1W8D2PQYA1X3Y4SPXYHR
title: Cockpit und Rollen-Skripte holen vor einem Schreibbefehl keine Ticket-Datei mehr
status: backlog
ready: false
creator: alex
goal: "Ein Knopf im Cockpit schreibt das Ticket direkt; der Umweg 'jaira pull', Datei anlegen, Datei wieder loeschen ist weg."
context: |-
  Seit J1ZPNG schreiben note, move, dod, set und claim auch ohne Ticket-Datei. Das Cockpit holt die Datei trotzdem vor jedem Knopf.
  Stelle: ticketHere in core/mod/builtin/jaira-cockpit/hooks/register.tsx (pull, danach leave() mit git clean) und diskOf in hooks/board.ts.
  Folge heute: es geht, kostet aber zwei Netzzugriffe, und der Pull traegt den Druecker als Assignee ein, wenn das Ticket niemandem gehoert.
  Ebenso ueberholt: der Block mit 'pull' in look() in core/role/builtin/jaira-dispatcher/scripts/server.sh und die Option --copy in spawn.sh.
  Achtung: Cockpit und Rollen koennen neben einem aelteren jaira laufen, das ohne Datei noch ablehnt. Mindestversion pruefen oder die alte Stelle als Rueckfall lassen.
  Tests, die das alte Verhalten festhalten: tests/board.test.ts, Suche nach 'not on your disk'.
definition-of-done: "Ein Knopf auf einem Ticket ohne Datei ruft kein 'jaira pull' auf und hinterlaesst keine Datei; Test in board.test.ts"
tags:
  - cockpit
  - cli
blocked-by: []
related: []
follows: 01MASY0ABFWQ2FWCFGXXJ1ZPNG
commits: []
created-at: 2026-12-27T23:40:56Z
updated-at: 2026-12-27T23:40:56Z
---

# Cockpit und Rollen-Skripte holen vor einem Schreibbefehl keine Ticket-Datei mehr

## Definition of Done

- [ ] Ein Knopf auf einem Ticket ohne Datei ruft kein 'jaira pull' auf und hinterlaesst keine Datei; Test in board.test.ts
- [ ] server.sh liest den Stand ohne 'jaira pull'; Test
- [ ] Mit einem jaira vor J1ZPNG sagt das Cockpit, was fehlt, oder nimmt den alten Weg; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

