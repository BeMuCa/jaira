---
id: 01MB271MGA79W6CQPVSHGZ9QM1
title: "Nach dem Filtern steht die Auswahl nie auf einer eingeklappten Lane, solange eine offene Treffer hat"
status: signoff
ready: true
creator: Berk
goal: "Wer das Board filtert und enter drueckt, steht auf einer Lane mit Treffern und kann sofort weiterarbeiten."
context: |-
  Berk am 30.12.2026: der Filter klappt leere Lanes ein, nach enter bleibt die Auswahl aber auf einer eingeklappten Lane stehen, obwohl andere offen sind.
  Ursache: rebuild und clampCursor in internal/tui/model.go halten nur den Lane-Index im gueltigen Bereich und achten nicht darauf, ob die Lane leer ist.
  Verwandt: MKSN0Z (ein einziger Treffer ist sofort ausgewaehlt).
definition-of-done: "Nach enter im Filter springt die Auswahl von einer leeren Lane zur naechsten Lane mit Treffern, bei gleichem Abstand nach rechts; Test"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T00:54:17Z
updated-at: 2026-12-30T09:19:11Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
claimed-by: GZ9QM1-worker
claimed-at: 2026-12-30T05:26:44Z
outcome-what: "Setting a filter (enter, esc, or a picker) moves the selection off a lane the filter emptied, to the nearest lane with a hit, right before left; without a hit it stays."
outcome-why: "rebuild and clampCursor only keep the lane index in range, so the selection stayed on a folded lane while others had hits."
outcome-resolves: "leaveEmptyLane in internal/tui/model.go, called where a filter is set and not on reload; checked: concurrency none (no writes), error paths none, unusual input (no hit, no filter, one hit), permissions none."
executed-by: opus-5-6 medium
review-summary: "When a filter is set on the board - enter or esc in the / line, the u and M pickers, or b on a milestone - and the lane under the cursor holds no hit, the cursor jumps to the first card of the nearest lane that has one; of two equally near lanes it takes the right one. If the current lane still has a hit, or no lane has one, the cursor stays. Only these moments move it: arrows, typing in the filter and the background reload work as before, so a person can still step onto an empty lane. That solves the problem because the old code only kept the lane number in range and never looked whether the lane was empty. Checked: the new tests fail without the change and pass with it; the filter, lane and arrow tests of the board pass."
review-gaps: |-
  note: edge: internal/tui/model.go:1064 - with empty lanes drawn whole (z), a filter left unchanged also moves the cursor off an empty lane stepped onto on purpose: / then esc with nothing typed, or u then enter with nothing ticked (run: lane 3 -> 2). One arrow key undoes it. Fix: skip the jump when esc or a picker leaves the filter as it was; needs a choice, because enter is asked to jump always
  note: elsewhere: internal/tui/model.go:2353 (notify) - a failed background fetch while a filter is being typed closes the filter line; the typed filter stays and the cursor sits on the emptied lane (run: lane 9, no card selected). There before this change; new ticket
  note: elsewhere: internal/tui/boardwindow.go:81 (showBoard) - switching boards with a filter set puts the cursor on lane 0, with hits or without (read, not run). There before this change; new ticket
test-verdict: "pass: go test ./internal/tui -run 'Filter|Arrows|Fold|Lane|Layer' green, wintrap and shipped-version checks green; DoD 1-5 verified in the tree; real board in tmux: filter Alpha moved the selection off the emptied Todo lane to Backlog, filter Beta then enter opened the only hit. Writes nothing, so no failure path or second writer applies. whole suite: not run (tests: affected)"
hunt-verdict: "pass: bughunt done at 4ffbff383, 1 change (no blocker: esc or a picker with an unchanged filter also leaves an empty lane; known limit), 1 pre-existing (note for the person)"
review-verdict: "accept: all five definition-of-done items are met and tested, no blocker; one small edge with an unchanged filter"
review-round: 1
review-verdict-gaps: |-
  note: edge: internal/tui/model.go:1064 - with empty lanes drawn whole (z), a filter left unchanged also moves the cursor off an empty lane stepped onto on purpose: / then esc with nothing typed, or u then enter with nothing ticked (run: lane 3 -> 2). One arrow key undoes it. Fix: skip the jump when esc or a picker leaves the filter as it was; needs a choice, because enter is asked to jump always
  note: elsewhere: internal/tui/model.go:2353 (notify) - a failed background fetch while a filter is being typed closes the filter line; the typed filter stays and the cursor sits on the emptied lane (run: lane 9, no card selected). There before this change; new ticket
  note: elsewhere: internal/tui/boardwindow.go:81 (showBoard) - switching boards with a filter set puts the cursor on lane 0, with hits or without (read, not run). There before this change; new ticket
review-check: "1. im Terminal ~/jaira-demo/demo-tui6.sh starten, warten bis 'enter opens the board' da steht, enter - ein Wegwerf-Board mit vier Tickets, nichts davon ist echt; ein neuer Start stellt alles wieder her  2. / druecken, limit tippen, enter - die Auswahl springt vom leeren Backlog nach Todo auf 'Rate limit the login'  3. / druecken, das Wort mit backspace loeschen, docs tippen, enter - die Auswahl springt zurueck in den Backlog auf 'Docs for the login'  4. enter - genau dieses Ticket geht auf; esc schliesst es  5. / druecken, das Wort loeschen, zzzz tippen, enter - kein Treffer, die Auswahl bleibt in ihrer Lane  6. esc - alle Tickets sind wieder da, die Pfeiltasten gehen wie bisher"
given-back: 0 before round 1
---

# Nach dem Filtern steht die Auswahl nie auf einer eingeklappten Lane, solange eine offene Treffer hat

## Definition of Done

- [x] Nach enter im Filter springt die Auswahl von einer leeren Lane zur naechsten Lane mit Treffern, bei gleichem Abstand nach rechts; Test
  proof: internal/tui/filterlane_test.go TestFilterLeavesAnEmptiedLane (nearest, tie goes right)
- [x] Gibt es keinen Treffer, bleibt die Auswahl, wo sie ist; Test
  proof: internal/tui/filterlane_test.go TestFilterLeavesAnEmptiedLane/no_hit_stays
- [x] Gibt es genau einen Treffer, ist er danach ausgewaehlt; Test
  proof: internal/tui/filterlane_test.go TestFilterLeavesAnEmptiedLane/the_only_hit
- [x] Mit den Pfeiltasten verhaelt sich das Board wie bisher; Test
  proof: internal/tui/filterlane_test.go TestFilterLeavesTheArrowsAlone, lanewindow_test.go TestArrows*
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/GZ9QM1.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] leaveEmptyLane beside setFilterTerm, called where a filter is set (enter, esc, pickers)
- [x] test over the table: nearest, tie, no hit, single hit, no filter; pickers; arrows and reload
- [x] release note

## Progress
- **2026-12-30 05:28 · Berk** — decision (worker 2026-12-30): esc in the filter line and the pickers (user, tag, milestone) leave the emptied lane too - they set the same filter. A plain reload never moves the cursor, or the arrows could not stay on an empty lane.
- **2026-12-30 05:29 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 05:29 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 05:30 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 05:31 · Berk** — bughunt: change: internal/tui/model.go:1064 (leaveEmptyLane, called at 1057, 1628, 1632) - class: it only asks whether a filter is set, not whether this action changed it or whether the filter emptied the lane, so the cursor jumps off an empty lane the person stepped onto on purpose; also through ticks.go:83 (u/M then enter). Examples, with z (empty lanes drawn whole): filter lane:todo, right to the empty lane 3, then / and esc with nothing typed moves the cursor to lane 2; u and enter with nothing ticked does the same. A filter that hides nothing (a single space, or "tag:" without a value) moves it from the already empty lane 3 to 4. Not a blocker: only the selection moves, one arrow key brings it back; ran: scratch test in internal/tui through go test -overlay (3 -> 2, 3 -> 2, 3 -> 4, 3 -> 4)
- **2026-12-30 05:31 · Berk** — bughunt: pre-existing: internal/tui/model.go:2372 (notify, called at 1408 for a failed background fetch) - class: a filter comes into force without enter, esc or a picker, so the cursor stays on the folded lane it emptied; also internal/tui/boardwindow.go:81 (another board shown while a filter is set puts the cursor on lane 0, with hits or without; read only). Example: cursor on lane 9, type /Refactor, a background fetch fails before enter: the message takes the keys, enter closes it, the board is back with filter "Refactor" and the cursor on lane 9 with 0 cards, the only hit being in lane 2; blame: 95a04de58f, daa30f5a8c (before the ticket); ran: scratch test in internal/tui through go test -overlay
- **2026-12-30 05:31 · Berk** — hunt report: 2 findings, 1 change (no blocker), 1 pre-existing, both notes on GZ9QM1; correction to the pre-existing one: the failed-fetch call of notify is internal/tui/model.go:1423, not 1408 | read whole: internal/tui/filterlane_test.go, the release note, ticks.go; not whole: internal/tui/model.go (3134 lines: about 220-508, 545-712, 775-1160, 1326-2192 and 2195-2375 read, the rest only searched for filter and laneIdx) and the package internal/tui beyond every place that writes the filter or laneIdx | not checked: the move/delete/reject code at the end of model.go, the full test suite (only the filter tests ran, all pass), a real terminal; the boardwindow.go case is read, not run
- **2026-12-30 05:31 · Berk** — bughunt: done at 4ffbff383 - first hunt, 2 findings (1 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/GZ9QM1.md internal/tui/filterlane_test.go internal/tui/model.go
- **2026-12-30 05:31 · Berk** — hunt report, replaces the one before: internal/tui/model.go is now read whole (its rest was read after the closing line), no further finding; findings stay 2 (1 change, no blocker, 1 pre-existing) | read whole: model.go, filterlane_test.go, release note, ticks.go; the rest of internal/tui only where it writes the filter or laneIdx | not checked: the full test suite and a real terminal; the boardwindow.go case is read, not run; unconfirmed: keptFile (model.go:1267) writes the flash line without a lock, and I did not establish whether the background fetch or ref reject can reach it off the update loop
- **2026-12-30 05:32 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 05:34 · Berk** — review: done at 4ffbff383
- **2026-12-30 05:34 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-30 05:35 · Berk** — report: a filter moves the selection off a lane it emptied | signoff, context unknown | open: 3 notes, none a blocker; whole suite: not run yet
