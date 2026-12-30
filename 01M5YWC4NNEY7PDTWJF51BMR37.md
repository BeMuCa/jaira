---
id: 01M5YWC4NNEY7PDTWJF51BMR37
title: "Nach dem Release von PR #91 mit der veroeffentlichten Version pruefen: Release-Notes blaettern (GK1QGT), volle Breite (X3A8RZ), Band um bearbeitete Karten (C8V6DQ)"
status: human
ready: true
creator: berkc
assignee: berkc
goal: "Die drei TUI-Aenderungen aus PR #91 sind mit dem echten Release-Binary (nicht dem Branch-Build) von einem Menschen gesehen und bestaetigt."
context: |-
  Wunsch von berkc am 27.10.2026 beim Signoff: GK1QGT akzeptiert, aber mit der Version nach dem PR testen.
  X3A8RZ: berkc sah noch eine Luecke rechts - getestet mit installiertem 0.5.4, das den Fix nicht enthaelt (der Fix ist nur in PR #91).
  C8V6DQ: Band braucht ein Ticket mit lebendem Claim; Farben: tuerkis Agent, violett Review, bernstein wartet auf Menschen; 'c' stoppt die Bewegung.
  Vorher: #91 mergen, Release schneiden, 'jaira self upgrade'.
definition-of-done: "GK1QGT: 'w' im Launcher zeigt eine Version pro Seite, neueste zuerst; links/rechts blaettert"
tags:
  - cli
blocked-by: []
related:
  - 01M5659BR7RYZ6RVC84HGK1QGT
  - 01M5631PZGXXE3QB21MPX3A8RZ
  - 01M58G2DJP5P0634Z4FSC8V6DQ
commits: []
created-at: 2026-10-27T14:31:35Z
updated-at: 2026-12-30T00:55:21Z
updated-by: Berk
question: "Bitte nach Merge von #91 und dem Release testen und die drei Punkte abhaken."
---

# Nach dem Release von PR #91 mit der veroeffentlichten Version pruefen: Release-Notes blaettern (GK1QGT), volle Breite (X3A8RZ), Band um bearbeitete Karten (C8V6DQ)

## Definition of Done

- [ ] GK1QGT: 'w' im Launcher zeigt eine Version pro Seite, neueste zuerst; links/rechts blaettert
- [ ] X3A8RZ: die Lanes fuellen die Terminalbreite; rechts hoechstens ein Rest der Teilung frei
- [ ] C8V6DQ: ein geclaimtes Ticket bekommt das tuerkise Band; ein Ticket in review violett, in human bernstein; 'c' haelt es an

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 00:55 · Berk** — Berk hat am 30.12.2026 nach diesem Ticket gefragt. Die drei Aenderungen sind laengst veroeffentlicht, installiert ist jetzt 0.8.10: die Pruefung kann stattfinden. Zustaendig bleibt Berk.
