---
id: 01MAY9F11SD7TBPQWW0TZR70QP
title: "'jaira worker watch <id>': melden, wenn ein Worker steht"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Bleibt ein Worker stehen, erfaehrt es der Teamlead in Minuten, ohne selbst nachzusehen."
context: |-
  Rueckmeldung eines anderen Teamleads vom 2026-12-28, auf Alex' Frage, was an jaira besser werden soll.
  Ein Worker, der ohne Frage aufhoert, faellt nicht auf. Zweimal in zwei Tagen: einmal etwa eine Stunde (ein Lane-Agent hatte gefragt und war beendet, der Worker wartete auf ihn), einmal 26 Minuten (der Worker meldete 'nicht fertig' und stand).
  Er hat sich dafuer ein eigenes Skript geschrieben. Fuer den zweiten Rechner gibt es das schon: 'server.sh watch'. Das Cockpit meldet einen Stillstand nach 20 Minuten, aber auch dann, wenn der Teamlead ihn gewollt hat (EJ4GAE am selben Tag).
definition-of-done: "'jaira worker watch <id>...' endet mit einer Zeile, wenn der Worker fragt, in einer Lane der Person steht, seinen Tab verliert, oder untaetig ist und weder Ticket, Dateien noch Warteschlange sich bewegen; Test je Fall"
tags:
  - cli
  - roles
blocked-by: []
related:
  - 01MAY64PBSS7M7BM6VXAE38458
commits: []
created-at: 2026-12-28T12:19:36Z
updated-at: 2026-12-28T12:19:36Z
---

# 'jaira worker watch <id>': melden, wenn ein Worker steht

## Definition of Done

- [ ] 'jaira worker watch <id>...' endet mit einer Zeile, wenn der Worker fragt, in einer Lane der Person steht, seinen Tab verliert, oder untaetig ist und weder Ticket, Dateien noch Warteschlange sich bewegen; Test je Fall
- [ ] Wartet der Worker in 'jaira queue', gilt das nicht als Stillstand; Test
- [ ] Ein gewollter Halt steht am Ticket und wird weder hier noch im Cockpit gemeldet; Test
- [ ] Bis es endet, kostet es keine Tokens; server.sh watch und dieser Befehl teilen sich die Regeln
- [ ] Die Teamlead-Rolle nennt den Befehl; docs/COMMANDS.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

