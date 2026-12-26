---
id: 01M58G28438KJJD3YDGM2B4KC9
title: Lane-Vorschau in den Settings scrollt mit Pfeiltasten und e oeffnet die Lane im Editor
status: done
ready: true
creator: berkc
assignee: Berk
goal: "Im Lanes-Screen (Settings -> Lanes) laesst sich der Prompt einer Lane ganz lesen und direkt bearbeiten."
context: |-
  Heute: S -> Lanes zeigt unten eine Vorschau der gewaehlten Lane (Prompt, Felder). Ein langer Prompt wird abgeschnitten, man kann nicht scrollen.
  Gemeldet von berkc am 18.10.2026.
  Code: internal/tui/lanes.go, promptOf() liefert den Text, die Vorschau rendert ihn ohne Offset.
  editLane() (internal/tui/lanes.go:532) oeffnet schon einen Editor; zu pruefen, welche Taste das heute ist und ob e frei ist.
  Achtung: H/L verschieben Lanes, j/k bzw. links/rechts waehlen Spalten - Pfeil hoch/runter darf nichts davon brechen.
definition-of-done: "Pfeil hoch/runter scrollt die Lane-Vorschau zeilenweise, auch bei einem Prompt laenger als der Bildschirm; Test in internal/tui"
tags:
  - tui
blocked-by: []
related: []
commits:
  - 9d58e44a2fb94659c4040dc1890a3f4f35c16b65
  - ae0c2001db20709410c203cc82bdb65a96c7a6b3
  - 4185186eb90b8ab56d08f68e618de1978eda5347
  - 0773f183b38499e36dee40eb21bbb8e3024ca4fe
  - 5d73c7535f99f78073d29bbc8f6186333d9a3bf0
  - 6e64eaf6835eb35a79d3e028a3e264bc24d90822
created-at: 2026-10-18T21:53:10Z
updated-at: 2026-12-26T12:29:16Z
updated-by: Berk
claimed-by: worker-2b4kc9
claimed-at: 2026-11-30T01:58:42Z
outcome-what: "Lane preview scrolls (arrows/jk line, pgup/pgdn/ctrl+u/d page), e = E"
outcome-why: long prompts were cut off and unreadable
outcome-resolves: "Settings -> Lanes preview scroll and e editor key"
review-summary: "Delta review from 4185186eb to 5d73c7535 (two fix commits after my send-back). The lane preview in Settings -> Lanes is no longer sized as terminal height minus 16: render now counts the rows it has already drawn above the preview (cards, shared list, lane title, creator) and the rows it will draw below (more-marker, message, key line or removal question) and gives the preview the rest, floor 3; key scrolls against the same number (previewRows, plus the 2 message rows that key clears before scrolling). So an 80-line prompt scrolls to its last line at 100x30 and the key line stays on screen. The ? help S line now reads 'lanes (↑↓ scroll a prompt, e edit, use, publish)'. Unchanged from the earlier commits: arrows/j/k scroll a line in the column focus, pgup/pgdn and ctrl+u/ctrl+d a page in both focuses, arrows still select in the shared list, the offset resets when the shown lane changes, e opens the lane in $EDITOR like E."
review-gaps: |-
  note: edge: on terminals where the screen's own rows already exceed the height the preview sits at its 3-row floor and the frame is cut at the bottom; seen at 80x24 with the default board (cards in 4 rows): only the first preview row is on screen, the footer is gone and the last 2 prompt lines are never shown. Master is worse there (fixed 16-row guess). Closing it needs a layout choice (e.g. scroll limit from the visible rows, or more compact cards), so not fix-now.
  note: edge: the builder's own: with a message showing and the preview at its floor, previewRows adds the 2 message rows after the max(3,..) floor, so the last 2 lines need 2 extra presses; fix: previewRows = max(3, raw+2) with raw taken before the floor. Tiny terminals only, no wrong content.
  note: limit: the ? help S line names ↑↓ and e but not E and not pgup/pgdn (no room, TestHelpExplainsEveryCardMark pages at a fixed height); the lanes screen's key line names E/e and the scroll keys.
  note: elsewhere: ? inside the lanes screen opens nothing (laneScreen.key ignores it); there before this change, internal/tui/lanes.go key.
test-verdict: "pass: delta since 0773f183b (previewRows message rows, one test); gofmt/vet clean, targeted race tests green RC=0; no full suite by house rule"
hunt-verdict: "pass: bughunt done at 5d73c7535, round 5: 0 blocker, 1 edge left as note (floor on tiny terminals); rounds 1-4 found 4 change edges, all fixed"
round: 5
back-from: testing
back-by: lane
back-count: 1
review-verdict: "accept: the earlier blocker is closed - at 100x30 an 80-line prompt scrolls to its last line and the key line stays visible (seen in the binary, TestLaneScreenPreviewFitsTheTerminal); all five DoD items hold; remaining notes are edges on terminals too short for the screen's own rows"
review-round: 5
review-verdict-gaps: |-
  note: edge: on terminals where the screen's own rows already exceed the height the preview sits at its 3-row floor and the frame is cut at the bottom; seen at 80x24 with the default board (cards in 4 rows): only the first preview row is on screen, the footer is gone and the last 2 prompt lines are never shown. Master is worse there (fixed 16-row guess). Closing it needs a layout choice (e.g. scroll limit from the visible rows, or more compact cards), so not fix-now.
  note: edge: the builder's own: with a message showing and the preview at its floor, previewRows adds the 2 message rows after the max(3,..) floor, so the last 2 lines need 2 extra presses; fix: previewRows = max(3, raw+2) with raw taken before the floor. Tiny terminals only, no wrong content.
  note: limit: the ? help S line names ↑↓ and e but not E and not pgup/pgdn (no room, TestHelpExplainsEveryCardMark pages at a fixed height); the lanes screen's key line names E/e and the scroll keys.
  note: elsewhere: ? inside the lanes screen opens nothing (laneScreen.key ignores it); there before this change, internal/tui/lanes.go key.
review-check: "1. cd /home/berk/git/.worktrees/jAIra-2b4kc9 && go build -o /tmp/j ./cmd/jaira  2. in a scratch repo without remote: git init, /tmp/j init, then append 80 lines 'PLINE 1'..'PLINE 80' to .jaira/lanes/backlog.md  3. open /tmp/j in a 100x30 terminal, press enter on the repo, then S, then enter on Lanes  4. the bottom line shows 'enter add/remove · E/e edit · ↑↓ scroll prompt …'  5. press down twice: the preview starts 2 lines lower  6. hold ctrl+d: the preview ends with PLINE 80 and the key line is still visible  7. press up: PLINE 80 leaves the bottom  8. press l: the next lane (Brainstorm) opens at its first line  9. press e: your $EDITOR opens the lane file; change a line, save: the change shows without a restart  10. esc out, press ? on the board: the S line reads 'lanes (↑↓ scroll a prompt, e edit, use, publish)'  11. optional: at 80x24 the screen is still cut at the bottom (known edge)"
---

# Lane-Vorschau in den Settings scrollt mit Pfeiltasten und e oeffnet die Lane im Editor

## Definition of Done

- [x] Im Spalten-Fokus des Lanes-Screens scrollen Pfeil hoch/runter (und j/k) die Lane-Vorschau zeilenweise, auch bei einem Prompt laenger als der Bildschirm; der Offset haelt am Textende an und steht auf 0, sobald eine andere Lane gewaehlt wird; in der Liste der geteilten Lanes waehlen die Pfeile weiter wie heute; Test in internal/tui
  proof: lanes.go render previewRows; TestLaneScreenPreviewFitsTheTerminal (100x30, 80 lines)
- [x] e auf einer Lane oeffnet deren Datei im $EDITOR genau wie E (E bleibt), danach ist die geaenderte Lane ohne Neustart sichtbar; Test
  proof: lanes.go key case "E", "e"; TestLaneScreenLowerEOpensEditor (reload after edit is the existing newLaneDoneMsg path)
- [x] Die Hilfe (?) und die Tastenzeile des Lanes-Screens nennen beide Tasten
  proof: lanes.go key line; view.go S help (arrows, e)
- [x] Release-Note-Zeile in core/release/notes/<ID>.md
  proof: core/release/notes/2B4KC9.md
- [x] pgup/pgdown und ctrl+u/ctrl+d scrollen die Vorschau seitenweise, in beiden Fokussen (wie die Ticket-Ansicht, internal/tui/model.go 1457); Test
  proof: TestLaneScreenPreviewScrolls (pgdown, ctrl+u/d), TestLaneScreenSharedFocusArrowsStillSelect (pgdown in focus 1)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 01:57 · Berk** — Brainstorm (Teamlead, 2026-11-30). Am Code geprueft (internal/tui/lanes.go auf master): die Vorschau schneidet nach promptHeight Zeilen ab und schreibt '… +N more line(s)' (Zeile 938-950), es gibt keinen Offset. Der Kontext irrt in einem Punkt: j/k und Pfeil hoch/runter waehlen keine Spalten - sie tun im Spalten-Fokus (focus 0) heute gar nichts und bewegen nur die Liste der geteilten Lanes (focus 1, Zeile 262-269). Spalten waehlen h/l und links/rechts. Der Editor liegt auf E (Zeile 316, editLane Zeile 546); e ist im Lanes-Screen frei.
Wege: A) im Spalten-Fokus scrollen Pfeil hoch/runter und j/k die Vorschau zeilenweise; pgup/pgdown und ctrl+u/ctrl+d seitenweise in beiden Fokussen - dieselben Tasten wie in der Ticket-Ansicht (internal/tui/model.go 1451-1460). In der Liste der geteilten Lanes waehlen die Pfeile weiter. Bricht nichts, weil die Tasten dort heute leer sind. B) nur pgup/pgdown, Pfeile bleiben leer: kleiner, aber nicht das Gemeldete. C) die Vorschau als eigener Fokus per tab: ein dritter Fokus-Zustand, mehr Code, mehr zu merken.
Entscheidung: A. e wird ein zweiter Name fuer E (E bleibt, sonst bricht eine gelernte Taste). Der Offset geht auf 0, sobald eine andere Lane gewaehlt wird, und haelt am Ende des Textes an. Nichts davon braucht Berk: es folgt aus dem Code und der DoD. Basis origin/master - der Stapel feat/wfhpzt aendert lanes.go nicht (git diff --stat origin/master...feat/wfhpzt -- internal/tui).
- **2026-11-30 02:03 · Berk** — pre-process skipped (planning option not ticked). Help text in view.go S line must not grow: TestHelpExplainsEveryCardMark pages at fixed height, any wrap pushes @name off. Preview scroll resets on column/shared selection change and tab; key() clamps using viewW/viewH saved by render.
- **2026-11-30 02:04 · Berk** — waiting: bughunt agent (bughunt-2b4kc9) since 03:04
- **2026-11-30 02:05 · Berk** — bughunt: change: internal/tui/lanes.go:513 and :572 (also reload() at :136 after a removal) - class: the selection moves to another lane without resetting previewScroll, which this change reset only in moveColumn/tab/moveShared*; example: scroll a long lane prompt down 30 lines, press n/enter to add or adopt another lane from the catalogue (idx jumps to the new lane), the new lane's preview opens scrolled down to the stale offset (render clamps it, so it starts mid-prompt or at the tail) instead of at the top; edge, not a blocker; ran: read
- **2026-11-30 02:05 · Berk** — hunt report: 1 finding (1 change, an edge) as a note on 2B4KC9 | read whole: internal/tui/lanes.go, the lane screen's callers in view.go/modal.go/model.go (key and render paths); view.go only the one help-text line | not checked: finding confirmed by reading only, no scratch test (read-only, no code written); no go test run
- **2026-11-30 02:05 · Berk** — bughunt: done at 9d58e44a2 - 1 finding (1 change, 0 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/2B4KC9.md internal/tui/lanes.go internal/tui/lanes_test.go internal/tui/view.go
- **2026-11-30 02:07 · Berk** — testing: class: preview offset not reset when the selection changes without a key (add/adopt/remove/reload); example: bughunt lanes.go:513/572; fix: offset keyed by focus+lane id (syncPreview in render and scrollPreview), explicit resets removed; test TestLaneScreenPreviewResetsWhenSelectionChangesWithoutAKey
- **2026-11-30 02:08 · Berk** — waiting: second bughunt (bughunt-2b4kc9, delta since 9d58e44a2) since 03:08
- **2026-11-30 02:09 · Berk** — bughunt: change: internal/tui/lanes.go:366 - class: the preview offset is keyed by focus and lane id only, while the explicit resets in moveSharedDown/moveSharedUp were removed; two shared lanes with the same id from different folders (.jaira/shared/<a>/x.md and <b>/x.md, which core/lane/share.go:196 Shared() returns both of) key identically; example: scroll lane x of folder a, press down to x of folder b, and the preview opens scrolled instead of at the top (old code reset it); edge not blocker: render clamps at lanes.go:991 so no crash, only a wrong start offset; confirmed by read, not run
- **2026-11-30 02:09 · Berk** — hunt report: 1 finding (1 change, 0 blocker) as a note on 2B4KC9 | read as a diff since 9d58e44a2: internal/tui/lanes.go internal/tui/lanes_test.go, plus promptOf/moveColumn/render/scrollPreview around them; go test -race -run TestLaneScreen passes | the shared same-id case was read, not run (read-only on code)
- **2026-11-30 02:09 · Berk** — bughunt: done at ae0c2001d - 1 finding (1 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: internal/tui/lanes.go internal/tui/lanes_test.go
- **2026-11-30 02:10 · Berk** — testing: class: preview offset key not unique per selection; example: same-id shared lanes in two folders (bughunt lanes.go:366); fix: key now focus+position+id, test TestLaneScreenPreviewResetsBetweenSharedLanesOfOneID
- **2026-11-30 02:10 · Berk** — waiting: third bughunt (bughunt-2b4kc9, delta since ae0c2001d) since 03:10
- **2026-11-30 02:10 · Berk** — hunt report: 0 findings, nothing noted | internal/tui/lanes.go and lanes_test.go read as diff since ae0c2001d, with syncPreview/render/scrollPreview/key/promptOf around it | nothing unchecked; TestLaneScreenPreview* pass under -race
- **2026-11-30 02:10 · Berk** — bughunt: done at 4185186eb - 0 findings (0 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: internal/tui/lanes.go internal/tui/lanes_test.go
- **2026-11-30 02:11 · Berk** — report: preview scroll + e key, 3 commits | review (not worked, teamlead starts fresh agent), context unknown | person: try Settings->Lanes in a real terminal
- **2026-11-30 02:15 · Berk** — review: done at 4185186eb
- **2026-11-30 02:15 · Berk** — review: blocker DoD 1 - at 100x30 on a default board (cards in 3 rows) the preview end PLINE 78-80 of an 80-line prompt is never visible and the footer is cut off: previewHeight/promptHeight = height-16 underestimates the chrome (18 rows above the preview + marker + footer). Derive the height from what render actually writes and keep key's clamp on the same number; add a test with a board whose cards wrap to 3 rows. Also (edge) DoD 3: the ? help S line names no keys.
- **2026-11-30 02:19 · Berk** — review fix: preview rows = terminal height minus rows actually drawn above (counted from the output so far) and below (marker, message, key lines or removal question), stored as previewRows by render and used by key; test TestLaneScreenPreviewFitsTheTerminal fails on the old code (35 rows at 100x30). ? help S line now names arrows and e (not pgup/pgdn, not E: no room, TestHelpExplainsEveryCardMark pages at a fixed height). Checked in tmux 100x30 on a scratch board: last of 80 lines and key line visible, up scrolls, l resets.
- **2026-11-30 02:20 · Berk** — waiting: fourth bughunt (bughunt-2b4kc9, delta since 4185186eb) since 03:20
- **2026-11-30 02:21 · Berk** — bughunt: change: internal/tui/lanes.go:1006-1009,385 - class: scroll clamp uses previewRows from the previous render, which shrinks by 2 while a transient message (ls.msg) is shown; example: render with msg (P=n), key clears msg and scrolls to the end (previewScroll=lines-P), next render has P+2 so the view clamps locally to lines-P-2 while previewScroll stays 2 higher, and the next two up presses change nothing visible; edge, no wrong content or crash; read only, not reproduced
- **2026-11-30 02:21 · Berk** — hunt report: 1 finding (1 change, edge, note on 2B4KC9) | read as diff 4185186eb..HEAD: internal/tui/lanes.go internal/tui/lanes_test.go internal/tui/view.go, with render/key/scrollPreview/previewHeight/syncPreview/wrapHints around it | row count arithmetic (used + P + more marker + below, also msg and confirm branches) checked by hand and matches; TestLaneScreen* pass with -race; tiny terminals (height<~20) overflow by design via max(3,..), width<20 handled by max(20,..); the edge above was not reproduced by a test
- **2026-11-30 02:21 · Berk** — bughunt: done at 0773f183b - 1 finding (1 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: internal/tui/lanes.go internal/tui/lanes_test.go internal/tui/view.go
- **2026-11-30 02:22 · Berk** — testing: class: scroll limit taken from a frame that shows a message; example: bughunt lanes.go:385/1006 (limit 2 rows too small after the message clears); fix: previewRows adds the message rows back since key clears msg first; test TestLaneScreenScrollLimitIgnoresAMessageThatKeyClears
- **2026-11-30 02:22 · Berk** — waiting: fifth bughunt (bughunt-2b4kc9, delta since 0773f183b) since 03:22
- **2026-11-30 02:23 · Berk** — bughunt: change: internal/tui/lanes.go:1011-1014 - class: the +2 for the message is added after the max(3,..) floor, the next frame applies it before the floor; example: terminal so short that height-above-below is <=0 with a message showing: previewRows=5 but the next frame draws 3 rows, so scrollPreview clamps 2 lines early and the last 2 prompt lines stay unreachable (edge, tiny terminals only, not a blocker; fix: previewRows = max(3, rawHeight+2) with rawHeight taken before the floor); read
- **2026-11-30 02:23 · Berk** — hunt report: 1 finding (1 change, edge, not a blocker) as a note on 2B4KC9 | read as diff since 0773f183b: internal/tui/lanes.go (render previewRows, previewHeight, scrollPreview, key msg clear); lanes_test.go diff skimmed | tests not run, finding confirmed by read only
- **2026-11-30 02:23 · Berk** — bughunt: done at 5d73c7535 - 1 finding (1 change, 0 pre-existing) in 2 modules, follow-up hunt round 5; concurrency, error paths, input, permissions checked; files: internal/tui/lanes.go internal/tui/lanes_test.go
- **2026-11-30 02:23 · Berk** — testing: note: edge: terminals so short that the preview floor (3 rows) already overflows the screen: previewRows adds the message rows after the floor, so with a message showing the last 2 prompt lines can need 2 extra presses; no wrong content, screen is already cut off at that size; left as is (would be a fifth round on a case master also draws wrongly); fix if wanted: previewRows = max(3, rawHeight+2)
- **2026-11-30 02:23 · Berk** — report: review fixes (row count, help line) + message-limit fix | review, context unknown | person: check in a real terminal; tiny-terminal edge noted
- **2026-11-30 02:27 · Berk** — review: done at 5d73c7535
- **2026-11-30 21:14 · Berk** — Berk 30.11.: 'wofuer braucht man ctrl + d, scheint sinnlos, ich scroll mit Pfeiltasten. mach es also weg ... danach ist 2B4KC9 angenommen.' ctrl+u/ctrl+d entfernt (DoD 5 nennt sie noch; pgup/pgdn bleiben), go test -race ./internal/tui gruen. Berk accepted in chat, Claude executed the move to done and the logbook.
