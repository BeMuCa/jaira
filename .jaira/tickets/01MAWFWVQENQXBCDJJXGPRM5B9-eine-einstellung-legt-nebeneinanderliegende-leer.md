---
id: 01MAWFWVQENQXBCDJJXGPRM5B9
title: "Eine Einstellung legt nebeneinanderliegende leere Lanes wieder zu einem Streifen zusammen, oben steht wie viele es sind"
status: optimize
ready: true
creator: Sascha
goal: "Wer will, sieht im TUI alle leeren Lanes, die nebeneinander liegen, als einen einzigen Streifen und liest oben sofort, wie viele Lanes darin stecken. Wer nichts einstellt, sieht das Board wie heute."
context: |-
  Alex am 2026-12-27: im TUI sollen sich die Lanes ohne Tickets wieder zu einer zusammenlegen lassen, aber nur ueber eine Einstellung; oben soll in der Art 'x3 lane | XYASD' stehen, damit klar ist, wie viele Lanes versteckt sind.
  Heute ist jede leere Lane ein eigener duenner Streifen (4 Zellen); bei vielen leeren Lanes kostet das Breite.
  Das Zusammenlegen gab es schon: 4QMKAF (Commits c6f605bd4, 7f5513ad6), internal/tui/view.go boardFit und renderThinColumn.
  Berk hat es mit 8PCTY6 (35b7597d1) wieder entfernt: zusammengelegte Streifen mit Strichen zwischen den Namen lasen sich schlechter. Darum bleibt Berks Ansicht der Standard, und die Striche kommen nicht zurueck.
  Die Einstellungen stehen in core/settings/settings.go und im TUI unter S.
definition-of-done: "Eine Einstellung in ~/.jaira/settings.json, auch unter S zu schalten, legt nebeneinanderliegende leere Lanes zu einem Streifen zusammen; Standard ist aus, und ohne sie sieht das Board genau aus wie heute; Test fuer beides (decision Alex 2026-12-27)"
tags:
  - tui
blocked-by: []
related:
  - 01M8Q45B7M30BBNJ03TC8PCTY6
  - 01M8Q25SYR3VMVA095G5T6P2AV
commits: []
created-at: 2026-12-27T19:33:32Z
updated-at: 2026-12-27T19:43:13Z
assignee: Sascha
assigned-by: Sascha
updated-by: Sascha
outcome-what: "New setting fold-empty-lanes (settings.json, row 'Fold empty lanes' under S, off by default): neighbouring empty lanes are drawn as one strip with x<n> on top and their names, or initials where the height is short, below. boardFit lays out units (a lane or a folded run)."
outcome-why: "Every empty lane costs its own 4-cell strip; Alex wants them foldable again, but only on request, since Berk removed the always-on version (8PCTY6)."
outcome-resolves: "DoD 1-3 and 5 by the tests named in the proofs; item 4 is open for Alex: look at the board with the setting on in the own terminal. Checked: concurrency (settings.Update holds the lock), error path (broken settings.json is refused and named on the row), unusual input (unknown, double-width and unnamed lanes, 10+ lanes, 3-row board, narrow terminal), permissions (none touched)."
executed-by: opus-5-6 medium
review-summary: "none"
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "nothing to remove: loadLogbook takes the days so settings.json is read once per reload; renderThinColumn and renderFoldedStrip stay two, a single strip must look exactly as before; left alone: renderThinColumn makes the board taller than the window when a name is longer than the height (there before)"
---

# Eine Einstellung legt nebeneinanderliegende leere Lanes wieder zu einem Streifen zusammen, oben steht wie viele es sind

## Definition of Done

- [x] Eine Einstellung in ~/.jaira/settings.json, auch unter S zu schalten, legt nebeneinanderliegende leere Lanes zu einem Streifen zusammen; Standard ist aus, und ohne sie sieht das Board genau aus wie heute; Test fuer beides (decision Alex 2026-12-27)
  proof: core/settings/settings.go FoldEmptyLanes; internal/tui/settings.go switchFold; TestEmptyLanesFoldOnlyWhenSettingsSaySo, TestSettingsEnterSwitchesFolding
- [x] Oben am zusammengelegten Streifen steht die Zahl der Lanes darin (x3), darunter oder daneben, welche es sind (Anfangsbuchstaben oder Namen, je nach Platz), ohne Striche dazwischen; eine einzelne leere Lane sieht aus wie heute; Test (decision Alex 2026-12-27)
  proof: internal/tui/view.go renderFoldedStrip; TestFoldedStripSaysHowManyAndWhich, TestSingleEmptyLaneLooksAsWithoutFolding
- [x] z zeigt weiter alle Lanes in voller Breite, links/rechts, Verschieben, Maus und ein Filter ohne Treffer gehen mit zusammengelegtem Streifen; Test
  proof: TestZWidensFoldedLanes, TestArrowsAndMouseAcrossAFoldedStrip, TestMovingATicketIntoAFoldedLane, TestCursorLaneNeverFolds
- [ ] seen by a person: Alex hat das Board mit eingeschalteter Einstellung im eigenen Terminal gesehen
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/PRM5B9.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 19:42 · Sascha** — Entscheidungen beim Bauen: (1) Die Lane mit dem Cursor wird nie mitgefaltet, sonst waere der Cursor unsichtbar; ein Cursor auf einer leeren Lane teilt darum den Streifen. (2) Im Streifen trennt eine Leerzeile zwei Namen, Leerzeichen innerhalb eines Namens fallen weg (HumanReview), damit eine Leerzeile immer 'naechste Lane' heisst; passen die Namen nicht in die Hoehe, steht je Lane ein Anfangsbuchstabe. (3) Ab x10 ist der Streifen 5 statt 4 Zellen breit. (4) Die Einstellung wird bei jedem reload gelesen, also wirkt auch eine Aenderung von Hand sofort.
- **2026-12-27 19:42 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 19:42 · Sascha** — critique: internal/tui/view.go stripWidth: drop the n<2 branch, len("x1")+2 is thinColWidth already; internal/tui/view.go renderFoldedStrip: drop the lane-ID fallback for an empty name, core/lane/lane.go:446 already fills it. Let stand: renderThinColumn beside renderFoldedStrip, a single strip must look exactly as today.
- **2026-12-27 19:42 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 19:42 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 19:43 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
