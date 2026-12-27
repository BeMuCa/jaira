---
id: 01MAWFWVQENQXBCDJJXGPRM5B9
title: "Eine Einstellung legt nebeneinanderliegende leere Lanes wieder zu einem Streifen zusammen, oben steht wie viele es sind"
status: critique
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
updated-at: 2026-12-27T20:23:44Z
assignee: Sascha
assigned-by: Sascha
updated-by: alex
outcome-what: "New setting fold-empty-lanes (settings.json, row 'Fold empty lanes' under S, off by default): neighbouring empty lanes are drawn as one strip with x<n> on top and their names, or initials where the height is short, below. boardFit lays out units (a lane or a folded run)."
outcome-why: "Every empty lane costs its own 4-cell strip; Alex wants them foldable again, but only on request, since Berk removed the always-on version (8PCTY6)."
outcome-resolves: "DoD 1-3 and 5 by the tests named in the proofs; item 4 is open for Alex: look at the board with the setting on in the own terminal. Checked: concurrency (settings.Update holds the lock), error path (broken settings.json is refused and named on the row), unusual input (unknown, double-width and unnamed lanes, 10+ lanes, 3-row board, narrow terminal), permissions (none touched)."
executed-by: opus-5-6 medium
review-summary: "A new per-person setting, fold-empty-lanes in ~/.jaira/settings.json, off by default, also a row 'Fold empty lanes' under S that enter switches and saves at once. With it on, the board groups neighbouring lanes without tickets into one box before it decides how many columns fit, so the box is never cut in half and the saved width goes to the lanes with tickets. The box shows x and the number of lanes on top, below it the lane names letter by letter with a blank row between two names, or one initial per lane when the height is short. The lane holding the cursor is never folded in, so the cursor stays visible; a single empty lane and the board without the setting are drawn by the same code as before. The setting is read on every reload, so a hand edit takes effect too. Full review, not a delta."
round: 4
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: fix-now: internal/tui/view.go:608 - class: a character whose width changes once it stands behind the padding space; a lane name starting with a lone variation selector (U+FE0F, left over from a half-deleted emoji) makes the folded strip 5 cells wide instead of the budgeted 4, and the board row is 1 cell wider than the terminal at 30 of 180 widths (60..239), 0 with folding off; fix: measure or clip the padded row, not the character alone, and add the name to TestFoldedStripSaysHowManyAndWhich
  note: edge: fix-now: internal/tui/view.go:1979 - class: a place that lists what S holds and was not updated; the in-app help (?) does not name folding empty lanes, while README.md and docs/COMMANDS.md do; fix: add it to that line
  note: limit: a cursor on an empty lane splits the strip around it, on purpose, so the cursor is never hidden
  note: limit: where even the initials do not fit the height, only the first ones are shown; the number on top still counts all lanes
  note: elsewhere: internal/tui/view.go:549 renderThinColumn clips to the full height instead of the height without its border, so a single empty lane with a long name is up to 2 rows taller than its neighbours on a low window (seen with 'Human Review' at body heights 3 to 14); there before this change
test-verdict: "pass: round 2 at a2ce35857: internal/tui (3 parts), internal/wintrap and the shipped-version test green (RC=0); the hunt's class covered by TestFoldedStripSaysHowManyAndWhich over emoji+selector, joined emoji, flag, combining accent; round 1 at aadb43cf9: DoD 1-3 and 5 verified, built binary driven in a pty (setting off/on, S, z, click, empty filter, hand edit, broken settings.json refused and kept), 50 rounds of two parallel settings writes both landed. Open for the person: item 4. Whole suite: not run yet"
hunt-verdict: "pass: bughunt done at a2ce35857, round 2: 1 change, an edge and no blocker (a lane name starting with an orphaned U+FE0F makes the strip 1 cell too wide), left as a note; round 1's finding fixed"
claimed-by: NVV6MG-262865
claimed-at: 2026-12-27T20:14:17Z
review-verdict: "accept: DoD 1, 2, 3 and 5 are met by the code and its tests, no blocker; two small edges marked fix-now go back once. DoD 4 stays open for Alex. Ran green: ./internal/tui, ./core/settings, ./internal/wintrap and the named core/role test; the whole suite was not run (tests: affected)"
review-round: 3
review-verdict-gaps: |-
  note: edge: fix-now: internal/tui/view.go:608 - class: a character whose width changes once it stands behind the padding space; a lane name starting with a lone variation selector (U+FE0F, left over from a half-deleted emoji) makes the folded strip 5 cells wide instead of the budgeted 4, and the board row is 1 cell wider than the terminal at 30 of 180 widths (60..239), 0 with folding off; fix: measure or clip the padded row, not the character alone, and add the name to TestFoldedStripSaysHowManyAndWhich
  note: edge: fix-now: internal/tui/view.go:1979 - class: a place that lists what S holds and was not updated; the in-app help (?) does not name folding empty lanes, while README.md and docs/COMMANDS.md do; fix: add it to that line
  note: limit: a cursor on an empty lane splits the strip around it, on purpose, so the cursor is never hidden
  note: limit: where even the initials do not fit the height, only the first ones are shown; the number on top still counts all lanes
  note: elsewhere: internal/tui/view.go:549 renderThinColumn clips to the full height instead of the height without its border, so a single empty lane with a long name is up to 2 rows taller than its neighbours on a low window (seen with 'Human Review' at body heights 3 to 14); there before this change
review-check: "1. cd ~/projects/.worktrees/jaira-prm5b9 && go run ./cmd/jaira  2. look at the board: every empty lane is a thin strip of its own, as before  3. press S, go down to 'Fold empty lanes' and press enter: the row changes from off to on  4. press esc: empty lanes next to each other (at the time of this review Critique, Optimize, Testing) are one strip with their number on top, x3, and their names or initials below, no dashes between them (DoD 4: seen by a person, in your own terminal)  5. press the right arrow across the strip: the cursor goes on to the next lane with tickets and stays visible  6. press z: every lane is wide again; z once more folds them back"
stop-after-fix: "true"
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
- **2026-12-27 19:43 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 19:43 · Sascha** — waiting: bug hunt (subagent) since 19:43
- **2026-12-27 20:08 · alex** — bughunt: change: internal/tui/view.go:592 - class: a lane name holding an emoji with variation selector U+FE0F; the folded strip splits the name into runes, the lone selector is a row of its own, is padded with two spaces and measures 3 cells, so the strip is drawn 5 cells wide while boardFit budgets 4 (the single strip clips with clampBlock and stays at 4); example: '⚙️ Setup' folded at height 30 is 5 wide and the board row is 1 cell wider than the terminal at some widths, View then cuts the last column's right border; cosmetic, not a blocker; ran: scratch test over widths 60..239, overflow 1 with folding, 0 without
- **2026-12-27 20:08 · alex** — hunt report: 1 finding, 1 change (edge, no blocker), note on PRM5B9 | read as whole: internal/tui/logbook.go; board layout, reload, settings screen and settings Load/Update read in full, the rest of internal/tui/model.go, view.go, core/settings/settings.go, README.md, docs/COMMANDS.md only as diff and by grep; random boards (400, 20-279 wide) and go test -race ./internal/tui ./core/settings ran green | not whole-module: an old defect elsewhere in those files would not have been seen; the hunter saw the ticket's goal, context and part of its done-when by mistake before starting; no real terminal tried
- **2026-12-27 20:08 · alex** — bughunt: done at aadb43cf9 - 1 finding (1 change, 0 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/PRM5B9.md core/settings/settings.go docs/COMMANDS.md internal/tui/foldstrip_test.go internal/tui/logbook.go internal/tui/model.go internal/tui/settings.go internal/tui/view.go
- **2026-12-27 20:08 · alex** — testing: class: a character made of several runes is split over rows of the folded strip; example: the bughunt change note; fix: split names into grapheme clusters, test over emoji+selector, ZWJ, flag, combining accent. Sent back although the hunter calls it cosmetic: the row then exceeds the terminal, which the board guarantees it never does (TestBoardRowFillsTerminalWidth).
- **2026-12-27 20:08 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 20:09 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 20:09 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 20:09 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 20:09 · alex** — waiting: bug hunt round 2 (subagent) since 20:09
- **2026-12-27 20:13 · alex** — bughunt: change: internal/tui/view.go:608 - class: a lane name that starts with a variation selector (U+FE0F) with no emoji before it; the pad is measured from the character alone, but the selector joins the space before it and widens it to 2 cells, so the folded strip is 5 cells wide while boardFit budgets 4; example: name: "<U+FE0F> Setup" in .jaira/lanes/review.md, the leftover of a half-deleted emoji; board row 1 cell wider than the terminal at 30 of 180 widths, 0 without folding; edge, not a blocker: cosmetic and rare; ran: scratch test through the lane file, widths 60..239. Whole emoji, ZWJ, flags, keycaps, accents, Hangul, Thai, Devanagari hold 4 cells
- **2026-12-27 20:13 · alex** — hunt report: 1 finding, 1 change (edge, no blocker), note on PRM5B9 | read whole: none; read as a diff since aadb43cf9: internal/tui/view.go, internal/tui/foldstrip_test.go, the other 7 files are unchanged | the hunter was not fresh: it saw the ticket's goal, context, notes and the full branch diff before starting; no real terminal tried, widths are lipgloss's; only the new test and the fold tests ran, not the whole suite
- **2026-12-27 20:13 · alex** — bughunt: done at a2ce35857 - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/PRM5B9.md core/settings/settings.go docs/COMMANDS.md internal/tui/foldstrip_test.go internal/tui/logbook.go internal/tui/model.go internal/tui/settings.go internal/tui/view.go
- **2026-12-27 20:13 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 20:13 · alex** — waiting: review (fresh agent) since 20:13
- **2026-12-27 20:21 · alex** — review: done at a2ce35857
- **2026-12-27 20:21 · alex** — review: fix-now: (1) internal/tui/view.go:608 - class: a character whose width changes once it stands behind the padding space; a lane name starting with a lone variation selector (U+FE0F, left over from a half-deleted emoji) makes the folded strip 5 cells wide instead of the budgeted 4, and the board row is 1 cell wider than the terminal at 30 of 180 widths (60..239), 0 with folding off; fix: measure or clip the padded row, not the character alone, and add the name to TestFoldedStripSaysHowManyAndWhich (2) internal/tui/view.go:1979 - class: a place that lists what S holds and was not updated; the in-app help (?) does not name folding empty lanes, while README.md and docs/COMMANDS.md do; fix: add it to that line
- **2026-12-27 20:21 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 20:21 · alex** — stop-after-fix set by the worker: the two fix-now notes are a few lines, no lock, no parser
- **2026-12-27 20:23 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
