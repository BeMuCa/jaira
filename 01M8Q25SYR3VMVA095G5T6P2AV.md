---
id: 01M8Q25SYR3VMVA095G5T6P2AV
title: Board-Lanes haben eine Mindest- und Hoechstbreite; in der kompakten Ansicht (z) bleiben offene Lanes so breit wie ohne z
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Auf dem Board passen wieder fast alle Lanes nebeneinander: eine offene Lane ist nie schmaler als eine Mindest- und nie breiter als eine Hoechstbreite, und z aendert die Breite der offenen Lanes nicht."
context: |-
  Berk 30.11.: frueher (Ende August) waren offene Lanes schmaler und man sah fast alle Lanes, auch die eingeklappten. Heute sind offene Lanes 'dick'.
  Untersucht (Agent, 30.11., Bericht nicht im Repo): die Formel hat sich seit 27.08. nicht geaendert. Heute: internal/tui/view.go:81 minColWidth=22, view.go:87 thinColWidth=4, view.go:207-237 boardFit. Volle Lanes werden auf die ganze Terminalbreite gestreckt (view.go:232-234). Mit z (model.go:1845 toggleEmptyLanes) werden leere Lanes 4 breit, und der frei werdende Platz geht an die offenen Lanes - die werden dadurch noch breiter (bei 200 Spalten: 46 statt 22).
  Warum es voller wirkt: Standard-Board hat seit VSC1GW (19.09.) 13 statt 10 Lanes, Berks Board 14; Karten sind hoeher geworden (NJPQWE, QQ3EX4, S1VM40).
  Berks Wunsch: (1) Mindestbreite UND Hoechstbreite pro offener Lane; (2) mit z bleiben die offenen Lanes so breit wie ohne z - der gewonnene Platz zeigt weitere Lanes statt die vorhandenen zu strecken. Vorschlag aus der Untersuchung: Minimum ca. 16-18, Maximum ca. 28; endgueltige Werte am laufenden Board mit Berk festlegen.
definition-of-done: Eine offene Lane ist nie breiter als die Hoechstbreite; ein Test bei 200 und 300 Spalten zeigt es
tags:
  - tui
blocked-by: []
related: []
follows: 01M8N2J01TWTRC731TWMDGGQ8Q
commits: []
created-at: 2026-11-30T20:26:09Z
updated-at: 2026-11-30T20:32:37Z
updated-by: Berk
claimed-by: t6p2av-worker
claimed-at: 2026-11-30T20:26:55Z
---

# Board-Lanes haben eine Mindest- und Hoechstbreite; in der kompakten Ansicht (z) bleiben offene Lanes so breit wie ohne z

## Definition of Done

- [x] Eine offene Lane ist nie breiter als die Hoechstbreite; ein Test bei 200 und 300 Spalten zeigt es
  proof: internal/tui/lanewidth_test.go TestOpenLaneNeverWiderThanMax (200 and 300 cols, 10 and 14 lanes, with/without z)
- [x] Mit z haben offene Lanes dieselbe Breite wie ohne z; ein Test vergleicht beide
  proof: internal/tui/lanewidth_test.go TestZKeepsOpenLaneWidth; view.go fullColWidth ignores thin lanes
- [x] Bei 200 Spalten und 14 Lanes, davon 7 leer, sind mit z alle 14 Lanes sichtbar; ein Test zeigt es
  proof: internal/tui/lanewidth_test.go TestZShowsAllFourteenLanesAt200
- [ ] seen by a person: Berk hat das Board in seinem Terminal mit und ohne z angesehen
- [x] Release-Notiz in core/release/notes/<ID>.md
  proof: core/release/notes/T6P2AV.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 20:27 · Berk** — decisions (worker): minColWidth 22->18, new maxColWidth 28. 18 not 16: at 200 cols 11 lanes fit instead of 9, card titles keep 14 inner cells, and lanes.go's settings board (laneColWidth 16) stays narrower than the main board as its comment says. 28 is the investigation's proposal. Width rule: colW = clamp(width / lanes-that-fit-at-min-without-z, min, max), computed WITHOUT thin lanes, so z never changes it; window then fitted with that real cost. Space left over (z, or a cap at max) stays blank at the right edge instead of stretching - that is what DoD 2 asks for. No open decision for Berk beyond tuning the two constants.
- **2026-11-30 20:32 · Berk** — shotgen on a remote-less copy of the real board (14 lanes): 200 cols without z 11 lanes of 18, with z all 14 (9x18 + 5 strips); 300 cols all 14 at 21. v (pipeline) unaffected - it never calls boardFit. At 18 card titles truncate around 12 chars ('Boards laufe…'); if Berk finds that too tight, raise minColWidth (view.go) - every test reads the constants. Tests changed on purpose: TestZDrawsEmptyLanesThinAndKeepsThemAll now wants equal colW, TestFoldGivesItsWidthToFullLanes became TestFoldSavesWidthWithoutWideningFullLanes, TestBoardRowFillsTerminalWidth allows the blank edge when all lanes show or at the cap, TestZMakesRoom... runs at 160 since 10 lanes now fit 200. No golden files exist in this repo; shotgen has none.
