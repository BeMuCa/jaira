---
id: 01M9WPNK7AFFJ021WMNCJV6Q8C
title: "Graph: G zeigt nur, a schaltet das Anpassen ein, s speichert"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Der Graph ist zuerst eine reine Ansicht; erst nach a lassen sich Modell, Tier, Anbieter, Agentenzahl, Schleifen und Lanes aendern, und erst s schreibt."
context: |-
  Auslöser (Berk 15.12.2026 beim Ansehen von T00F1K): 'Macht es überhaupt Sinn die Tickets anzuzeigen, man sieht ja nicht mal ob sie aktiv laufen. Stattdessen könnten wir das wie eine Settingsseite nutzen und neben agent und tier Änderung auch lanes adden, und die lanes verbinden (zb join lanes zu anderen boards, oder schleifen verbinden wie optimize zu implementing bei uns.)'
  Heute (Branch feat/T00F1K-graph): der Graph kann Tier und Agentenzahl einer Lane ändern und schreibt das in .jaira/lanes/<lane>.md (Bestätigungszeile 'Pre-process: tier cheap, 1 agent(s), written to .jaira/lanes/pre-process.md').
  Schleifen stehen heute in der Lane-Datei (loop-Ziel, max-rounds). Join-Lanes sind Ticket VBYDNG (join-from), Übergabe-Lanes DEGZ5T (handover-to) - beide noch im Backlog.
  Offen vor dem Bau: welche Tasten (a add lane, l link?), wo eine neue Lane eingefügt wird, wie eine Schleife gezeichnet wird, solange man sie zieht.
  Erst nach T00F1K bauen; Join-Verbindungen erst, wenn VBYDNG steht.
  Berk am 28.12.2026, geht vor, wo es dem Text oben widerspricht:
  - G zeigt nur das Board als Graph, nichts daran ist aenderbar. Heute (T00F1K) aendern t und +/- direkt in der Ansicht.
  - a schaltet das Anpassen ein. Dann erscheinen die aenderbaren Punkte: Modell, Tier, Anbieter, Agentenzahl (Fan-out), und x loescht die gewaehlte Lane. s speichert, esc verwirft.
  - Lanes hinzufuegen (l) ist ein eigenes Folgeticket: RBHAX8. Den Anbieter gibt es erst mit dem Milestone fuer andere Anbieter; bis dahin fehlt der Punkt.
definition-of-done: In der Graph-Ansicht legt eine Taste eine neue Lane hinter der gewählten an; die Datei unter .jaira/lanes entsteht (Test)
tags:
  - tui
blocked-by: []
related: []
follows: 01M9RRWJ76YQMT7AQRXYT00F1K
commits: []
created-at: 2026-12-15T11:16:12Z
updated-at: 2026-12-28T01:11:11Z
updated-by: Berk
---

# Graph-Ansicht als Einstellungsseite: Lanes anlegen und verbinden

## Definition of Done

- [ ] In der reinen Ansicht aendert keine Taste eine Lane-Datei (auch t und +/- nicht); a schaltet das Anpassen ein, die Tastenzeile zeigt den Modus; Test
- [ ] Eine Schleife von der gewählten Lane zu einer früheren lässt sich setzen und entfernen; die Lane-Datei trägt sie (Test)
- [ ] Eine Join-Verbindung zu einem anderen Board lässt sich setzen, sobald VBYDNG gebaut ist (Test)
- [ ] Release-Note in core/release/notes/<ID>.md
- [ ] Im Anpassen lassen sich Tier, Modell und Agentenzahl aendern; s schreibt alles auf einmal in die Lane-Dateien, esc schreibt nichts; Test
- [ ] x loescht die gewaehlte Lane nach Rueckfrage; liegen Tickets darin, wird abgelehnt und ihre Zahl genannt; Test
- [ ] seen by a person: Graph ansehen, a, Agentenzahl aendern, s

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

