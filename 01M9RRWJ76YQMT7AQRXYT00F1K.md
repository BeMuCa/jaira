---
id: 01M9RRWJ76YQMT7AQRXYT00F1K
title: "Graph-Ansicht erster Schnitt: zentrierte Zeichenflaeche, Loop-Schiene, Fan-out-Bloecke, Schrumpfen und Scrollen, Filter"
status: testing
ready: true
creator: Berk
assignee: Berk
goal: "Die Graph-Ansicht (v/G) zeigt die Lanes als Knoten mit Pfeilen, mittig, mit sichtbaren Loops und Agenten-Fan-out, passt sich der Fensterbreite an und zeigt nur die per M/u// gewaehlten Tickets."
context: |-
  Was heute fehlt: Der Graph aus WFHPZT (v und G oeffnen ihn) ist eine Zeile mit Text, kein Knoten-und-Pfeil-Bild.
  Ausloeser: Berks Skizze vom 09.12.2026 und ein Brainstorm dazu (Fable). Berk am 13.12.2026: 'Vorschlag ist gut, setzen wir um'.
  Dieser Ticket ist der erste Schnitt aus dem Brainstorm:
  - F1 Zeichenflaeche: Lanes als Kaesten, Pfeile dazwischen; F8 Lane-Name oben im Rahmen, Tier unten im Rahmen; F2 mittig im Fenster.
  - F3 Loop-Schiene: Rueckkante (critique/optimize/testing -> in-progress) als Bogen unter der Zeile, mit Grenze (x3).
  - F4 Fan-out: Lane mit agents >= 2 wird zu so vielen Bloecken uebereinander, jeder mit seinem Ticket oder '· frei'. Ab 4 Agenten oder zu wenig Hoehe: Zeilen in einem Kasten statt Bloecke.
  - F5 Schrumpfstufen bis zu einer Mindestbreite, danach F6 Scrollen links/rechts. 80x24 muss benutzbar sein.
  - F7 Filter: M (Milestone), u (User), / wirken auch im Graph. Heute zaehlt pipelineSteps aus m.tickets ungefiltert (internal/tui/pipeline.go); das Board filtert ueber m.filter (model.go).
  Entschieden (Empfehlungen des Brainstorms, von Berk angenommen):
  - Worker, deren Ticket ausgefiltert ist, zaehlen nicht mit; die Worker-Zeile nennt sie als '+n'.
  - Kurznamen: Lane-Namen abschneiden, kein neues Feld in der Lane-Datei.
  - human-Lane bleibt in der Zeile (Umweg darueber ist ein spaeterer Schnitt), blocked ebenso.
  - Leere Lanes blass. t bleibt im Graph 'Tier'.
  Spaeter, nicht hier: Ticket verfolgen (tab), Schiene leuchtet bei Rueckgabe, Navigation hoch/runter, Ideas ueber Backlog stapeln.
  Nicht bauen: allgemeiner Graph-Layouter, wandernde Punkte, Kanten im Graph bearbeiten, Zoom-Tasten, Maus, jedes Ticket als eigener Punkt (ab 7 bleibt es eine Zahl).
  Basis: Branch feat/wfhpzt (WFHPZT, noch nicht auf master).
definition-of-done: "Lanes erscheinen als Kaesten mit Pfeilen, Name oben und Tier unten im Rahmen, mittig im Fenster; Test"
tags:
  - tui
blocked-by: []
related: []
follows: 01M857RDEP36JX7Y3S52WFHPZT
commits: []
created-at: 2026-12-13T22:37:59Z
updated-at: 2026-12-14T00:04:03Z
updated-by: Berk
outcome-what: "Rewrote the graph view (v/G): new internal/tui/graph.go draws the lanes in one centred row on the layerCanvas - name in the top edge, tier/Person in the bottom edge, arrows between, loop rails under the row with ▲ into the target and a label with the limit, one block per agent for agentic lanes with agents>=2 (rows in one box from 4 agents or when the height is short), three shrink stages then a sideways window around the focused lane with ◀n/n▶ and an outside line. pipelineSteps/workerLines read only the tickets the board filter lets through; M, u, / work in the graph (filterBack returns / to it), esc clears a filter before leaving; workers on hidden tickets show as +n. Old snake, legend and renderStep removed; help, README, COMMANDS and release note updated."
outcome-why: "WFHPZT left the graph a snake of text cells without drawn loops or fan-out and unfiltered; Berk accepted the brainstorm's first cut (graph.md L30-L34) on 13.12.2026."
outcome-resolves: "DoD 1-5, 7, 8 by tests in internal/tui/graph_test.go; DoD 6 (seen by a person at 120 and 80 columns) is left for Berk on the test board. Checked: concurrency n/a (render is pure over model state), error paths n/a (no I/O added), unusual input (0 tickets, long and wide-rune names, 9 agents, missing loop target, every lane a loop, widths 30..250, heights 16..60) in TestGraphNeverOverflowsTheTerminal, permissions n/a."
review-summary: "none"
round: 7
back-from: testing
back-by: lane
back-count: 1
review-gaps: "none: round 6 adds railTop only"
test-verdict: "pass: at 36302f5d0 go build ./... ok, go vet ./internal/tui ok, go test -race -p 1 -count=1: internal/tui ok 103.820s, core/role ok 41.326s, core/shipped ok 1.822s; DoD 1-5,7,8 verified by their tests; DoD 6 left for the person; function exercised on the copied 14-lane test board in tmux at 120x35 and 80x24 (captures in the reports folder); writes: none new"
hunt-verdict: "fail: 1 change blocker (railCell matches fan-out trunk corners, not only rails)"
review-verdict: "accept: DoD 1-5, 7 and 8 hold in the code and tests (the TestGraph* tests in internal/tui/graph_test.go; the whole tui package passes with -race). The filter path uses the board's own matches(), and the pickers, / and notify return to the graph. No crash, data loss or wrong count found. One fix-now: the zero-lane row that DoD 8 names is missing from the table test."
review-round: 5
review-check: "1. tmux new -s graph -x 120 -y 35  2. /home/berk/jaira-reports/testboards/run-graph.sh  3. press v: the lanes stand in one centred row of boxes, name in the top edge, tier or Person in the bottom edge, ▶ between them  4. under Critique, Optimize and Testing a rail runs back to Implementing with a ▲ into it, and below it the line '↺ Critique · Optimize · Testing → Implementing, at most 3× in a row'  5. Critique is three stacked blocks, each '◆ <handle>' or '· free', with a waiting '●' above  6. press → a few times: the heavy-framed box moves along, and Implementing gets a double frame while a loop lane is focused  7. press u, tick one name with space, press enter: you are back in the graph, the top line reads 'Showing: assignee:… · n of 29 tickets', and the Workers list ends with '+1 on tickets the filter hides'  8. press esc: the top line reads 'Showing: all 29 tickets' and you are still in the graph; esc again leaves  9. press q to quit, then tmux kill-session -t graph; tmux new -s g80 -x 80 -y 24; run step 2 again and press v  10. the boxes are smaller, the row carries ◀n on the left and n▶ on the right, and Critique is rows inside one box  11. press → repeatedly: the window scrolls with the focused lane and a line under the rail names the lanes outside  12. if steps 3-11 look right, tick DoD 6 yourself: jaira dod T00F1K 6 --done --proof 'seen at 120x35 and 80x24 on the boardgraph test board'  13. optional: cd /home/berk/git/.worktrees/fix-T00F1K && go test -race -p 1 -run TestGraph ./internal/tui prints ok"
review-verdict-gaps: |-
  note: edge: fix-now: DoD 8 lists '0 lanes', but TestGraphNeverOverflowsTheTerminal (internal/tui/graph_test.go:362) has no zero-lane variant and no other test covers it. Add "no lanes": func(t *testing.T, m *Model) { m.lanes.Lanes = nil } to its table. The behaviour is already right: a scratch test at 30/80/250 x 16/24/60, pressing left/right/t/+/-/enter, passed; that file is deleted
  note: edge: renderPipeline (internal/tui/pipeline.go) cuts the info block from the bottom on a short terminal. At 80x24 the Workers list shows 2 of 4 workers and nothing says more exist (capture 80x24-1-critique-focused.txt). A closing "+n more" line when lines are cut would fix it
  note: edge: when the graph scrolls, a loop rail whose target is outside the window just runs off the edge (capture 80x24-2-scrolled-right.txt: "────┴───") with no arrow there. The brief (graph.md L19) says it ends at the edge with an arrow. The rail label still names the target
  note: edge: the body is centred on the whole graph height, so when + adds a fan-out block the main row moves down a line or two. The brief (graph.md L15) proposed holding the main row in place and growing the fan-out up and down around it
  note: limit: where two rails cross, the later one draws a plain line through without a junction. This is deliberate (in-progress note 13.12. 23:32): a junction would read as a connection
  note: limit: '· free' is English like the rest of the TUI, not '· frei' from the brainstorm mock. This is deliberate (in-progress note 13.12. 23:24)
  note: limit: DoD 6 (seen by a person at 120 and 80 columns) is left open for the person, correctly unticked
---

# Graph-Ansicht erster Schnitt: zentrierte Zeichenflaeche, Loop-Schiene, Fan-out-Bloecke, Schrumpfen und Scrollen, Filter

## Definition of Done

- [x] Lanes erscheinen als Kaesten mit Pfeilen, Name oben und Tier unten im Rahmen, mittig im Fenster; Test
  proof: internal/tui/graph_test.go TestGraphDrawsLanesAsBoxesWithArrowsCentred; drawing in internal/tui/graph.go graphCanvas/drawBox
- [x] Jede Loop-Rueckkante ist als Schiene mit ihrer Grenze sichtbar; Test
  proof: internal/tui/graph_test.go TestGraphDrawsEveryLoopAsARail; graph.go graphRails + rail drawing in graphCanvas
- [x] Eine Lane mit agents >= 2 zeigt je Agent einen Block mit seinem Ticket oder '· frei', ab 4 Agenten oder zu wenig Hoehe Zeilen in einem Kasten; Test
  proof: internal/tui/graph_test.go TestGraphFansOutALaneWithSeveralAgents (3 blocks, 4 agents rows, short window rows, waiting); graph.go layoutGraph rowsFrom=4
- [x] Bei schmalem Fenster schrumpft der Graph stufenweise und scrollt danach links/rechts; 80x24 bleibt benutzbar; Test
  proof: internal/tui/graph_test.go TestGraphShrinksThenScrolls (stages at 200/130/110, scroll at 80/50, 80x24 keeps focus/rail/keys) + TestGraphNeverOverflowsTheTerminal; graph.go graphStages, graphWindow, graphLines
- [x] M, u und / waehlen auch im Graph die gezeigten Tickets; Worker ausgefilterter Tickets erscheinen als '+n'; Test
  proof: internal/tui/graph_test.go TestGraphFollowsTheBoardFilter; pipeline.go shownTickets/pipelineSteps/workerLines hidden +n, pipelineKey M u /, model.go filterBack + esc clears filter in graph
- [ ] seen by a person: Graph bei 120 und bei 80 Spalten auf einem Testboard
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/T00F1K.md
- [x] edges: 0 tickets / 0 lanes / lane names longer than the box / 9 agents / a loop to a lane not on the board / width 30..250 and height 16..60 never overflow the terminal; one table test
  proof: internal/tui/graph_test.go TestGraphNeverOverflowsTheTerminal (9 variants incl. no lanes and no tickets x widths 30..250 x heights 16..60 x every focus)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] pipelineSteps reads only tickets the board filter lets through; workers on filtered tickets counted apart as +n
- [x] graph geometry: one row in board order on a layerCanvas, name in top border, tier in bottom border, three shrink stages chosen from width
- [x] loop rails under the row: drop from each loop lane, rail to its target with ▲, label with limit; one rail per target
- [x] fan-out: agentic lane with agents>=2 drawn as one block per agent (ticket handle or '· free'); rows in one box from 4 agents or when height is short
- [x] scroll window around the focused lane below the smallest stage, ◀n / n▶ markers and an outside summary line
- [x] centre horizontally and vertically; header line 'Showing: ...'; M u / esc in the graph keys, filter typing returns to the graph
- [x] tests per DoD item, update old snake/legend tests, help + hints, release note

## Progress
- **2026-12-13 23:24 · Berk** — in-progress: The graph is drawn on the Milestone Roadmap's layerCanvas (layerdraw.go) and arrowLines, one rune per cell; lane names with wide runes become '?' (cellText) because the canvas cannot hold a 2-cell rune. Stage widths: {14,10,3} {10,9,2} {8,6,1 rows}; stage 1 small=9 so Backlog/Blocked stay whole at 120; Berk's 14-lane board fits stage 2 at 120 (115 cols), scrolls at 80. Rails are drawn one arrowLines each, so where two rails cross the later one shows as a plain line through the earlier (no junction) - deliberate, a junction would read as a connection. '· free' is English like the rest of the TUI, not '· frei' from the brainstorm mock. Not built (Spaeter/NICHT): ticket follow (tab), rail lighting on send-back, up/down navigation, Ideas stacked over Backlog, HITL detour, Blocked aside. esc in the graph now clears a set filter first (as on the board), and quits only when none is set.
- **2026-12-13 23:25 · Berk** — critique: internal/tui/graph.go contains() duplicates slices.Contains, already used in pipeline.go loopTargets - use it; graph.go cutName() duplicates truncate() in view.go (names are cellText'd, so every rune is one cell and truncate gives the same result) - use truncate; graph.go graphRails sorts with a hand-written insertion sort - slices.SortStableFunc says the same in one call
- **2026-12-13 23:26 · Berk** — critique round 2: the three duplications from round 1 are gone (b1c73022c). Left alone: graphCanvas is a method though it reads nothing of m - harmless, matches layerScene in layerdraw.go being on Model. One canvas, one row, board order as layout is the brainstorm's L38 (no general layouter).
- **2026-12-13 23:30 · Berk** — bughunt: change: internal/tui/graph.go:418-444 (boxContent) - class: counts in a plain box are cut to the box width instead of being fitted, so digits and the agent count vanish silently; example: a lane with no step (6-wide box at the narrowest stage, 4 inner cells) holding 1234 tickets shows '●123'; a 8-wide box with 100 tickets and 2 workers shows '●100 ◆' without the 2, a 6-wide one with 100 tickets and 1 worker drops the ◆ entirely. Not a blocker by reach: needs 100+ tickets in one lane at the narrowest stage, and the focused lane's info line still states both counts; ran: scratch test calling boxContent (w=6 tickets=1234 -> '●123'; w=8 tickets=100 agents=2 -> '●100 ◆')
- **2026-12-13 23:30 · Berk** — bughunt: change: internal/tui/graph.go:384-412 - class: each rail is drawn with its own arrowLines and simply overwrites cells another rail already drew, so a cell two rails share gets no junction; example: Implementing rejects-to Todo and Review rejects-to Implementing: Implementing's stub start is overwritten by the ▲ into it, and the Todo rail ends in a bare '│' at Implementing's column, which reads as Review -> Todo as well. A lane that is both a loop source and a loop target always hits this; plain crossings draw fine. Not a blocker: the rail labels under the graph state each loop correctly; ran: scratch render 200x40 with those two rejects-to (rail row shows '└───...───│' with no corner, '▲' in place of the stub)
- **2026-12-13 23:30 · Berk** — bughunt: change: internal/tui/model.go:2064-2078 (notify) reached via pipeline.go:420 - class: modeFilter is not among the modes notify returns to, so a message raised while / is typed over the graph dismisses to the board instead of the graph; example: a refFetchedMsg error (model.go:1228) arriving while filtering the graph leaves the person on the board with the half-typed filter applied. notify is older, but filter mode over the graph is new with this change. Edge, not a blocker; ran: scratch test pipelineKey('/') then notify -> returnTo == modeBoard
- **2026-12-13 23:30 · Berk** — hunt report: 3 findings, all change, none a blocker, as notes on T00F1K | read whole: internal/tui/graph.go, internal/tui/pipeline.go; read as the change's diff plus the code it reaches: internal/tui/model.go (filter mode, graph view keys, rebuild/holdsLane, notify), internal/tui/view.go (render switch), ticks.go/users.go (picker return), layerdraw.go canvas; docs and release note read for claims only | not checked: how East Asian ambiguous-width glyphs (●◆▶↺) render in real terminals, since that needs a live terminal; the TUI itself was not started (real remote)
- **2026-12-13 23:30 · Berk** — bughunt: done at 461eeaec7 - 3 findings (3 change, 0 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/T00F1K.md docs/COMMANDS.md internal/tui/graph.go internal/tui/graph_test.go internal/tui/model.go internal/tui/pipeline.go internal/tui/pipeline_test.go internal/tui/view.go
- **2026-12-13 23:32 · Berk** — in-progress round 2: fixed the three bughunt findings - boxContent fits the count (dot goes first, then the agents, digits never cut; TestGraphBoxCountIsNeverCut), a lane that both sends and receives drops its rail one column right of its ▲ and all ▲ are drawn after all rail lines (TestGraphRailsOfALaneThatSendsAndReceives), notify over / returns to filterBack (TestGraphMessageOverTheFilterReturnsToTheGraph). Also dropped the stage-2 'rows' flag: the demo at 120 cols showed rows although the height allowed blocks; DoD 3 asks rows only from 4 agents or when the height is short. Crossing rails still show as a plain line through (no junction), deliberately.
- **2026-12-13 23:32 · Berk** — critique round 3 (fix ebf0ea7b6): none - each fix sits where its finding was (boxContent, the rail loop, notify's mode switch), no new helper beside an existing one.
- **2026-12-13 23:41 · Berk** — bughunt: change: internal/tui/graph.go:470 - class: a count with more digits than the box's inner width still goes through cut(dots, inner), which drops trailing digits without any marker, so the box shows a smaller, wrong number; this contradicts the comment at graph.go:452 ('a number is never cut'); reachable at the narrowest stage (graph.go:30, small 6 -> inner 4; box 8 -> inner 6); example: 10000 tickets in a no-step lane shows '1000', 12345 shows '1234', 1234567 in a worked lane shows '123456'; TestGraphBoxCountIsNeverCut stops at 9999; not a blocker: it needs 10000+ tickets in one lane; ran: scratch test calling boxContent (deleted), blame ebf0ea7b6/ad186b88d (T00F1K)
- **2026-12-13 23:41 · Berk** — hunt report: 1 finding, 1 change (an edge, not a blocker), noted on T00F1K | read as a diff since 461eeaec7: internal/tui/graph.go (rail drop column, boxContent, blocks at the narrowest stage), internal/tui/model.go (notify in filter mode), internal/tui/graph_test.go; no new files | everything checked; go test -race -p 1 ./internal/tui passes
- **2026-12-13 23:41 · Berk** — bughunt: done at ebf0ea7b6 - 1 finding (1 change, 0 pre-existing) in 3 modules, follow-up hunt since 461eeaec7; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/T00F1K.md docs/COMMANDS.md internal/tui/graph.go internal/tui/graph_test.go internal/tui/model.go internal/tui/pipeline.go internal/tui/pipeline_test.go internal/tui/view.go
- **2026-12-13 23:42 · Berk** — in-progress round 3: a count longer than the box is now written in thousands (10k, 123k) instead of losing digits; TestGraphBoxCountIsNeverCut covers 10000 and 123456. core/role TestHerdrHcTabList timing failure in testing round 2 was load from the parallel hunt; alone it passes.
- **2026-12-13 23:42 · Berk** — critique round 4 (3ff1c20e4): none - five lines in boxContent where the finding was.
- **2026-12-13 23:43 · Berk** — bughunt: change: internal/tui/graph.go:508 - class: a ticket count cut to the box width so trailing digits vanish (the boxContent fix in 3ff1c20e4 writes thousands, its neighbour waitingText still cuts), reached from graph.go:290 and :312; example: a fan-out lane in rows at the narrowest stage (box 8, text width 6) with 100000 unheld tickets shows '●10000', 123456 shows '●12345'; not a blocker: needs 100000+ waiting tickets in one lane, but it is the same wrong-count class the last round's fix closed for plain boxes; ran: scratch test waitingText(n,6) for 99999/100000/123456 -> '●99999'/'●10000'/'●12345' (file deleted)
- **2026-12-13 23:43 · Berk** — hunt report: 1 finding, 1 change (edge, not blocker), as a note on T00F1K | read as a diff since ebf0ea7b6: internal/tui/graph.go, internal/tui/graph_test.go plus the callers and neighbours of boxContent (layoutGraph widths, waitingText); no new files | nothing left unchecked
- **2026-12-13 23:44 · Berk** — bughunt: done at 3ff1c20e4 - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt since ebf0ea7b6; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/T00F1K.md docs/COMMANDS.md internal/tui/graph.go internal/tui/graph_test.go internal/tui/model.go internal/tui/pipeline.go internal/tui/pipeline_test.go internal/tui/view.go
- **2026-12-13 23:47 · Berk** — in-progress round 4: one countText (graph.go) now writes every ticket count in the graph - box middle line and the waiting line over a fan-out - as ●n, n, then thousands; the agents in a box give way before a digit does. Grepped graph.go for other count writers: agent rows show handles, tierFoot an agent count of one digit (1-9) - no third site. Tests TestGraphBoxCountIsNeverCut, TestGraphWaitingCountIsNeverCut.
- **2026-12-13 23:47 · Berk** — critique round 5: none - the two count sites now share countText instead of two copies of the same fallback.
- **2026-12-13 23:50 · Berk** — hunt report: 0 findings, nothing noted | read as a diff since 3ff1c20e4: internal/tui/graph.go (boxContent, waitingText, new countText, their two callers and cut), internal/tui/graph_test.go; no file new to the change; nothing read whole | could not check: nothing open; a scratch sweep (box widths 1-14, 0 to 12345678 tickets, 0-12 agents, waitingText widths 1-14) found text outside the box only for a lane with 0 tickets and agents, which pipelineSteps cannot produce (an agent is counted only for a ticket in that lane), so dropped; scratch test deleted, go test -race -p 1 -run TestGraph ./internal/tui ok
- **2026-12-13 23:50 · Berk** — bughunt: done at 583d95ce5 - 0 findings (0 change, 0 pre-existing) in 1 module, follow-up hunt since 3ff1c20e4; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/T00F1K.md docs/COMMANDS.md internal/tui/graph.go internal/tui/graph_test.go internal/tui/model.go internal/tui/pipeline.go internal/tui/pipeline_test.go internal/tui/view.go
- **2026-12-13 23:55 · Berk** — review: done at 583d95ce5
- **2026-12-13 23:55 · Berk** — review: fix-now: add a "no lanes" variant (m.lanes.Lanes = nil) to the table in TestGraphNeverOverflowsTheTerminal (internal/tui/graph_test.go:362). DoD 8 names 0 lanes and its proof claims this test, but no variant covers it. The behaviour is already right (scratch run passed), so this adds a test row and no code change. Verdict stays accept; the other notes in review-gaps go to the person as they are.
- **2026-12-13 23:57 · Berk** — in-progress round 5 (review fix-now + small edges): zero-lane row added to TestGraphNeverOverflowsTheTerminal (review L1); a short window ends the cut info with '… n more lines in a taller window' instead of a silently shorter worker list (L2, TestGraphSaysWhatAShortWindowCuts); a rail that runs past the scroll window's edge ends in ◀/▶ in the margin (L3, TestGraphShrinksThenScrolls). Left for Berk: L4 the main row moves when a fan-out grows (brief L15 'Abhilfe' optional) - a fixed row would waste height on boards without fan-out; '· free' English (L6).
- **2026-12-13 23:57 · Berk** — critique round 6 (ef3783f88): none - railCell reads the canvas the window already cuts, so the edge arrow needs no second record of the rails' extents.
- **2026-12-13 23:59 · Berk** — bughunt: change: blocker: internal/tui/graph.go:587 (railCell) with graph.go:663 - class: railCell takes any of ─┴┬┼└┘┌┐ in the column past the window's right edge as a rail running on, but the trunk of a fan-out drawn as blocks puts the same corner glyphs (┐ top mid, ┘ bottom mid) in the first gap column after its lane, so a lane with 2+ agents as the last box in view prints an edge ▶ on its second block's row with no rail anywhere; example: 80x40, every lane Agents=2 and RejectsTo cleared, focus Backlog or Todo: the row '└▶│· free│┘ ... └▶│· free│     ▶' ends in ▶ although the board has no loop rail; the left edge is safe only because that column always holds the head ▶; ran: scratch test in internal/tui (graphLinesOf on that model, go test -race -p 1 -run, deleted afterwards); blame: ef3783f88 (names T00F1K)
- **2026-12-13 23:59 · Berk** — hunt report: 1 finding, 1 change (blocker: false edge arrow from fan-out trunk corners), 0 pre-existing, as a note on T00F1K | read as a diff since 583d95ce5: internal/tui/graph.go, internal/tui/pipeline.go, internal/tui/graph_test.go, no file new to the change | not checked: nothing open; the narrow-terminal case of one box wider than the view was tried at width 12 and cannot trigger, since the only box in view is the focused heavy one
- **2026-12-13 23:59 · Berk** — bughunt: done at ef3783f88 - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt since 583d95ce5; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/T00F1K.md docs/COMMANDS.md internal/tui/graph.go internal/tui/graph_test.go internal/tui/model.go internal/tui/pipeline.go internal/tui/pipeline_test.go internal/tui/view.go
- **2026-12-14 00:00 · Berk** — in-progress round 6: the edge arrow asks only the rail rows (railTop = lay.bottom+2), so a fan-out trunk corner past the right edge no longer reads as a rail; TestGraphEdgeArrowOnlyForRails fails on ef3783f88 (2 hits) and passes now.
- **2026-12-14 00:00 · Berk** — critique round 7: none - three lines where the blocker was.
- **2026-12-14 00:02 · Berk** — hunt report: 0 findings, nothing noted | read as a diff since ef3783f88: internal/tui/graph.go (graphLines, railCell, rail drawing in graphCanvas, drop), internal/tui/graph_test.go; no other file changed, none new | nothing left unchecked; ran: go test -race -p 1 -run TestGraph ./internal/tui/ (ok)
- **2026-12-14 00:02 · Berk** — bughunt: done at 36302f5d0 - 0 findings (0 change, 0 pre-existing) in 1 module, follow-up hunt since ef3783f88; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/T00F1K.md docs/COMMANDS.md internal/tui/graph.go internal/tui/graph_test.go internal/tui/model.go internal/tui/pipeline.go internal/tui/pipeline_test.go internal/tui/view.go
