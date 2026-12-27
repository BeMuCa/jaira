---
id: 01MASY0JV4RDVWC97D4ZMRBFRQ
title: jaira update hebt vorhandene Ticket-Dateien verlustfrei auf ihren Ref
status: backlog
ready: false
creator: Sascha
goal: "Wer sein Board aktualisiert, verliert keine Aenderung, die nur in einer Ticket-Datei steht."
context: |-
  Vorhandene Checkouts haben Ticket-Dateien, die neuer oder anders sind als ihr Ref. Wird die Datei zum Abzug (CFN1YW), wuerde der naechste Abzug solche Aenderungen ueberschreiben.
  Zu bauen: 'jaira update' vergleicht jede Datei unter .jaira/tickets/ mit ihrem Ref und bringt Fehlendes auf den Ref.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Faelle:
  - Die Datei ist ein frueherer Stand des Refs (gitref.Had): nichts zu tun.
  - Die Datei hat etwas, das der Ref nicht hat: feldweise zusammenfuehren mit core/merge, nie ueberschreiben, vorher eine Kopie behalten und ihren Pfad nennen.
  - Es gibt keinen Ref: anlegen. Vorsicht: fehlt der Ref, weil das Ticket gelandet oder abgelegt ist, darf es nicht wiederkommen.
  - In der Outbox (core/outbox) wartet noch ein ungesendeter Schreibvorgang.
  Jeder Worktree hat eigene Dateien, nicht nur der Haupt-Checkout.
  Muss zusammen mit CFN1YW in dasselbe Release.
definition-of-done: "Eine Datei, die neuer oder anders ist als ihr Ref, wird zusammengefuehrt; danach steht jede Aenderung aus Datei und Ref auf dem Ref; ein Test je Fall aus dem Kontext"
tags:
  - concurrency
  - cli
blocked-by:
  - 01MASY0EJRATMDH2TF73CFN1YW
related: []
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T19:42:30Z
updated-at: 2026-12-26T19:42:30Z
---

# jaira update hebt vorhandene Ticket-Dateien verlustfrei auf ihren Ref

## Definition of Done

- [ ] Eine Datei, die neuer oder anders ist als ihr Ref, wird zusammengefuehrt; danach steht jede Aenderung aus Datei und Ref auf dem Ref; ein Test je Fall aus dem Kontext
- [ ] Vor jeder Zusammenfuehrung bleibt eine Kopie der Datei, und update nennt ihren Pfad
- [ ] Ein gelandetes oder abgelegtes Ticket kommt durch update nicht zurueck aufs Board; Test
- [ ] Zweimal update hintereinander aendert beim zweiten Mal nichts; --dry-run zeigt, was passieren wuerde, und schreibt nichts; Test
- [ ] Kommt im selben Release wie CFN1YW
- [ ] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

