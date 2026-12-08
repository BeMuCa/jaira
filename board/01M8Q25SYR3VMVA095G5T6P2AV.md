---
id: 01M8Q25SYR3VMVA095G5T6P2AV
title: Board-Lanes haben eine Mindest- und Hoechstbreite; in der kompakten Ansicht (z) bleiben offene Lanes so breit wie ohne z
status: blocked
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
updated-at: 2026-12-07T10:36:36Z
updated-by: Berk
claimed-by: t6p2av-worker
claimed-at: 2026-11-30T20:26:55Z
outcome-what: "boardFit sizes open lanes with fullColWidth: lanes that fit at minColWidth (18) share the terminal, capped at maxColWidth (28), computed without thin lanes; the window is fitted at that real width"
outcome-why: "Berk: open lanes had grown fat (46 cols with z at 200) and z stretched them instead of showing more lanes"
outcome-resolves: "DoD 1-3 and 5; DoD 4 (seen by a person) is Berk's. Checked: concurrency n/a (pure function on render), error paths n/a, unusual input: width below min (one lane, drawn at min as before), 0 lanes guarded by the early return, 300+ cols (cap, blank right edge); permissions n/a"
review-summary: "Delta review from 426e9607a to 9c9ceaa37 (the fix-now round). The whole change: boardFit now sizes open lanes with fullColWidth - as many lanes as fit at minColWidth 18 share the terminal, capped at maxColWidth 28, and thin (z) lanes are left out of that sum, so z no longer stretches open lanes; it only frees room for more lanes, and leftover space stays blank at the right edge. This round changed two test lines only: TestZShowsAllFourteenLanesAt200 now fails (Fatalf) instead of logging when all 14 lanes already fit without z, so it can no longer pass without proving anything; and the Skipf text in TestZMakesRoomForLanesThatWereOffScreen now says 160 columns, matching the width the test runs at. Both findings of the previous review are answered."
review-gaps: |-
  note: limit: with z the open lanes keep the width they had without z, so on a wide terminal where everything already fits (e.g. 252 columns, 13 lanes) z leaves a blank strip on the right; that is what the ticket asks for, and 18/28 are tuning values to be set with Berk at the running board (DoD 4)
  note: elsewhere: internal/tui/lanefocus.go:44 comment still says a board column is clamped to 22-34 columns; wrong before this change too, now 18-28
  note: elsewhere: on a terminal narrower than 18 columns a lane is still drawn 18 wide, wider than the screen (view.go max(minColWidth, ...)); the old code did the same at 22
test-verdict: "pass (round 2, stop-after-fix): build/vet clean; go test -race -p 2 -count=1 ./internal/tui over the lane-width, fold and z tests RC=0; delta is 2 test lines; DoD 1-3,5 still hold, DoD 4 left for the person"
hunt-verdict: "pass: stop-after-fix, no hunt in round 2"
review-verdict: "accept: delta 426e9607a..9c9ceaa37 closes both fix-now findings (Fatalf precondition, Skipf text); the four width tests pass under -race, none skipped; gofmt/vet clean; DoD 1-3 and 5 met, DoD 4 is the person's and correctly open"
review-round: 2
review-verdict-gaps: |-
  note: limit: with z the open lanes keep the width they had without z, so on a wide terminal where everything already fits (e.g. 252 columns, 13 lanes) z leaves a blank strip on the right; that is what the ticket asks for, and 18/28 are tuning values to be set with Berk at the running board (DoD 4)
  note: elsewhere: internal/tui/lanefocus.go:44 comment still says a board column is clamped to 22-34 columns; wrong before this change too, now 18-28
  note: elsewhere: on a terminal narrower than 18 columns a lane is still drawn 18 wide, wider than the screen (view.go max(minColWidth, ...)); the old code did the same at 22
review-check: "1. cd /home/berk/git/.worktrees/jAIra-t6p2av && go build -o /tmp/jaira-t6p2av ./cmd/jaira   2. copy a board that has NO git remote (never one with a remote - the TUI pushes refs): git clone --no-local <repo> /tmp/boardcopy && cd /tmp/boardcopy && git remote remove origin   3. make the terminal about 200 columns wide and run /tmp/jaira-t6p2av   4. look: every lane with tickets is about 18 cells wide and about 11 lanes sit side by side (before: 9 lanes, 22 wide)   5. press z: empty lanes become thin strips, the lanes with tickets keep exactly the same width, and more lanes appear on the right   6. press z again: you are back at step 4   7. widen the terminal to about 300 columns: no lane with tickets gets wider than 28 cells; leftover space stays blank on the right   8. DoD 4 (seen by a person) is this look: tick it if the widths feel right, or say which min/max you want instead of 18/28   9. optional: go test -race -p 2 ./internal/tui -run 'TestZShowsAllFourteenLanesAt200|TestZKeepsOpenLaneWidth|TestOpenLaneNeverWiderThanMax' prints ok"
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: "true"
blocked-reason: "Berk 07.12.: erst ansehen, wie das Board nach 8PCTY6 (und NDE933) aussieht, dann entscheiden, ob Mindest-/Hoechstbreite noch noetig ist"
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
- **2026-11-30 20:33 · Berk** — critique (worker, own diff read from the payload): no simpler shape - the change removes the stretch block and adds one 2-line helper that the tests also read. No sibling width computation elsewhere in internal/tui (grepped). The old comment's reason for stretching (blank right third read as waste) is overridden by the ticket on purpose; the new comment says so. Only fix: two comment wordings in view.go (title length, 'lanes lanes'), uncommitted, will ride with the next code commit.
- **2026-11-30 20:33 · Berk** — waiting: bughunt agent (sonnet subagent) since 21:33
- **2026-11-30 20:37 · Berk** — hunt report: 0 findings | read whole: internal/tui/view.go layout path (boardFit, fullColWidth, fitWindow, renderBoard) plus the three test files and the release note; no other file uses minColWidth/colW | not checked: real-terminal rendering (TUI not run); go test -race -p 2 ./internal/tui passed (ok, 175s)
- **2026-11-30 20:37 · Berk** — bughunt: done at 7227395f5 - 0 findings (0 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/T6P2AV.md internal/tui/lanefold_test.go internal/tui/lanewidth_test.go internal/tui/lanewindow_test.go internal/tui/view.go
- **2026-11-30 20:37 · Berk** — bughunt: done at 426e9607a - 0 findings (0 change, 0 pre-existing) in 1 module, follow-up hunt; delta 7227395f5..426e9607a in internal/tui/view.go is comment-only; concurrency, error paths, input, permissions checked; files: core/release/notes/T6P2AV.md internal/tui/lanefold_test.go internal/tui/lanewidth_test.go internal/tui/lanewindow_test.go internal/tui/view.go
- **2026-11-30 20:38 · Berk** — waiting: review lane agent (opus subagent) since 21:38
- **2026-11-30 20:41 · Berk** — review: done at 426e9607a
- **2026-11-30 20:41 · Berk** — review: fix-now: lanewidth_test.go:159 turn the t.Logf precondition (all 14 lanes already fit without z) into t.Fatalf so TestZShowsAllFourteenLanesAt200 cannot pass vacuously; fix the Skipf text at lanewindow_test.go:222 that still says 200 columns. Nothing else blocks; verdict stays accept.
- **2026-11-30 20:41 · Berk** — fix-now closed: lanewidth_test.go TestZShowsAllFourteenLanesAt200 now Fatalf when 14 lanes fit without z; lanewindow_test.go Skipf text says 160. Set stop-after-fix=true: test-only, 2 lines, no lock or parser. L3 (lanefocus.go:44 comment '22-34') left as elsewhere, pre-existing.
- **2026-11-30 20:43 · Berk** — waiting: follow-up bughunt to 9c9ceaa37 (hunter subagent), then fresh review agent, since 21:43
- **2026-11-30 20:43 · Berk** — bughunt: done at 9c9ceaa37 - 0 findings (0 change, 0 pre-existing) in 2 modules, follow-up hunt; delta 426e9607a..9c9ceaa37 is two test lines (Logf to Fatalf in lanewidth_test.go, Skipf text in lanewindow_test.go); concurrency, error paths, input, permissions checked; files: core/release/notes/T6P2AV.md internal/tui/lanefold_test.go internal/tui/lanewidth_test.go internal/tui/lanewindow_test.go internal/tui/view.go
- **2026-11-30 20:44 · Berk** — review: done at 9c9ceaa37
- **2026-11-30 20:45 · Berk** — report: open lanes 18..28 wide (view.go minColWidth/maxColWidth, fullColWidth ignores thin lanes), z keeps widths and shows more lanes; 4 new tests + 4 adapted | signoff, context unknown | DoD 4 seen-by-a-person open for Berk; binary /home/berk/git/.worktrees/bin-t6p2av/jaira; tune constants if titles too short
- **2026-12-07 10:36 · Berk** — Berk 07.12.: auf blocked gesetzt. Erst anschauen, wie das Board zurzeit aussieht (nach 8PCTY6 und NDE933), und ob die Aenderung noetig ist. Nacht-Review 07.12.: sicher zu mergen, kollidiert aber mit 8PCTY6 (2 Konflikte) und NDE933. --force von Claude auf Berks Wort.
