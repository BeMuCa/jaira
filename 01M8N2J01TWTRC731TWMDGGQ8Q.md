---
id: 01M8N2J01TWTRC731TWMDGGQ8Q
title: "z macht leere Lanes nicht schmal, obwohl das Board leere Lanes hat"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Im Board macht z jede Lane ohne Ticket schmal und ein zweites z wieder breit, sichtbar sofort."
context: |-
  Berk, 30.11.2026, jaira 0.6.6: das Board hat leere Lanes, z druecken aendert nichts.
  Laut Code (v0.6.6): z schaltet thinEmpty in internal/tui/model.go:1812-1814 um, gilt nur in der Board-Ansicht (nicht v); boardFit prueft len(c.tickets)==0 in internal/tui/view.go:214; Schalter nur pro Sitzung, Start AUS (model.go:312-319).
  Noch nicht nachgestellt; Vermutungen: die Breite wird woanders gerechnet als gezeichnet, die Taste wird von einem anderen Modus geschluckt, oder 'leer' heisst im Code etwas anderes (z.B. Tickets nach Filter).
  Verwandt: NDE933 (signoff, unmerged) dreht z auf standardmaessig an.
definition-of-done: "Ein Test baut ein Board mit mindestens einer leeren Lane, drueckt z und sieht die Lane schmal; zweites z wieder breit"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-11-30T01:54:19Z
updated-at: 2026-11-30T01:56:10Z
updated-by: Berk
claimed-by: worker-dggq8q
claimed-at: 2026-11-30T01:56:10Z
---

# z macht leere Lanes nicht schmal, obwohl das Board leere Lanes hat

## Definition of Done

- [ ] Ein Test baut ein Board mit mindestens einer leeren Lane, drueckt z und sieht die Lane schmal; zweites z wieder breit
- [ ] Ursache als Notiz am Ticket (Datei:Zeile)
- [ ] Release-Notiz in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

