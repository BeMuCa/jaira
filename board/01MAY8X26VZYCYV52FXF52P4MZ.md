---
id: 01MAY8X26VZYCYV52FXF52P4MZ
title: "Kurzer Weg 'bugfix': kleine Tickets lassen critique, optimize und die Fehlersuche aus"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Ein kleiner Bugfix kommt mit wenigen Schritten bis signoff; der Teamlead entscheidet das je Ticket, und jeder sieht, dass weniger geprueft wurde."
context: |-
  Wunsch von Alex am 2026-12-28: kleine Tickets brauchen nicht alle Lanes, der Teamlead darf auf Risiko springen. Den Weg unten hat Alex am selben Tag angenommen.
  Heute laeuft eine Aenderung von drei Zeilen durch fast dieselben Lanes wie ein grosses Feature. Auslassen kann man nur brainstorm und pre-process (requires-option in der Lane-Datei): sie laufen nur, wenn das Ticket sie ankreuzt.
  Kurzer Weg: in-progress mit Test, testing ohne Bughunt, review im frischen Agenten einmal, signoff, done. Es fallen weg: brainstorm, pre-process, critique, optimize, Bughunt. Die ganze Testsuite laeuft wie immer im Pull Request.
  Warum das Review bleibt: 1YAR2C war eine kleine Aenderung an einem Skript und brach Strg-C auf dem Mac (RNZ0DZ).
  Zu beachten: heute verlangen die Teamlead-Rolle, signoff und die Abnahme einen Bughunt auf dem letzten Commit; testing schuldet hunt-verdict.
definition-of-done: "Ein Ticket traegt den kurzen Weg als Feld, gesetzt bei 'jaira create' oder mit 'jaira set', mit einem Satz, warum das Risiko vertretbar ist; ohne Grund abgelehnt; Test"
tags:
  - lanes
  - roles
blocked-by: []
related:
  - 01MAY2VEW5YJZVR7CRYB868H39
  - 01M6PDEWCNE5PBHCX4EZE06PWN
  - 01M55VN02AXPN8W084A3VW1WB1
commits: []
created-at: 2026-12-28T12:09:47Z
updated-at: 2026-12-28T12:09:47Z
---

# Kurzer Weg 'bugfix': kleine Tickets lassen critique, optimize und die Fehlersuche aus

## Definition of Done

- [ ] Ein Ticket traegt den kurzen Weg als Feld, gesetzt bei 'jaira create' oder mit 'jaira set', mit einem Satz, warum das Risiko vertretbar ist; ohne Grund abgelehnt; Test
- [ ] next_lane, 'jaira move', das Cockpit und die Rollen folgen dem kurzen Weg; kein Gate verlangt etwas aus einer ausgelassenen Lane; Test
- [ ] Pflicht bleiben: ein Test, der ohne die Aenderung rot ist, das Review im frischen Agenten, die Definition of Done und signoff
- [ ] Board, TUI, Web, Cockpit, signoff und Abnahme zeigen 'bugfix' und was nicht geprueft wurde; ein fehlender Bughunt gilt dort nicht als Fehler
- [ ] Nicht erlaubt, wenn die Aenderung Ticketdaten, Refs, Sperren, Schluessel oder Rechte beruehrt oder gewohntes Verhalten aendert; die Teamlead-Rolle nennt die Regel, ein Board kann Pfade dafuer in einer Datei nennen; Test
- [ ] Wird die Aenderung groesser als die Grenze (Vorgabe 100 Zeilen ohne Tests und erzeugte Dateien, einstellbar) oder findet das Review einen Blocker, geht das Ticket auf den vollen Weg zurueck und sagt warum; Test
- [ ] Welche Lanes der kurze Weg auslaesst, steht in den Lane-Dateien des Boards; aeltere Boards laufen unveraendert weiter; Test
- [ ] Die Teamlead-Rolle sagt, wann sie den kurzen Weg waehlt, zusammen mit der Modellwahl (868H39)
- [ ] core/shipped/shipped.sha256 stimmt; docs/COMMANDS.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

