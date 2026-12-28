---
id: 01MAG4N5NGW6JA5X4J8VAE8R5G
title: "Web board redesign: roadmap drawn left to right with goals"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "The roadmap shows order, goal and progress of each milestone without opening it."
context: |-
  Roadmap bubbles show only a name and a count, and run top to bottom (widgets/roadmap-graph).
  New: 208px boxes with goal and progress, left to right, and a side sheet for the open milestone.
  Code: pages/roadmap, widgets/roadmap-graph, features/edit-milestone/ui.
  Read Main 180-197, 771-780, board.css 218-227 and Roadmap.dc.html.
  The order still comes from the server (milestone.Layout), so web and terminal agree.
  Decided by Kinan (2026-12-23): the design draws plain chains, but real roadmaps branch and join. Keep branches, joins and every [+], in the design's look.
  Design: https://claude.ai/code/artifact/22132825-aab4-4e8e-b871-19eaf19d8f62 (private to Kinan). Local copy in the main checkout, not in git: .ai/web-board-design/. Main.dc.html is the working page (the Main line numbers in this text are its lines), board.css the styles; the other .dc.html files only open Main in one state.
  Match how it looks, built from the existing Svelte components. Do not copy the design's own runtime or its sample data. UI paths are under core/web/ui/src/.
  Rule for all nine redesign tickets, decided by Kinan (2026-12-23): a feature that exists today and is missing from the design stays, in the new look.
  Branch off feat/web-board and merge back there. Every ticket rebuilds core/web/ui/dist, so merge one at a time and rebuild.
  The e2e suite finds elements by today's labels and classes. Update the selectors, never drop what a test checks.
definition-of-done: "Boxes show colour dot, name, n/m, goal and progress meter"
tags:
  - web
blocked-by: []
related: []
commits:
  - 13d7bc120e7ee3b008cef6e71ec506e2d327d0bf
  - 584a409b33670c8bc4edf2a25edd15b3b2c710c1
  - 1a98e3296e8579e67885deed3973e5808d36445e
  - 9208a1e90556d838dfe63a8b622945f83ad6e7f4
  - 3d65362b5f73d46bc21bb1ad1827cd1285329421
  - 1a688d9f884bf526eadb2a23d3fad85e854fbee2
  - 64fe273c4807c8213ace1512d97131da21f6eaa3
created-at: 2026-12-23T00:26:12Z
updated-at: 2026-12-23T11:19:22Z
updated-by: Kinan
claimed-by: DZQ75T-2265927
claimed-at: 2026-12-23T05:51:42Z
outcome-what: "Web roadmap drawn left to right. 208x110 milestone boxes with colour dot, name, n/m, goal and meter; side sheet in the new look; unplaced milestones as boxes; dialogs use the shared button and field styles. Branches, joins and every [+] kept; extra arrows run on free tracks beside and between the boxes, off every [+]. Opening a milestone scrolls the side sheet into view; a wide and tall picture keeps its horizontal scrollbar in the window."
outcome-why: "The roadmap showed only a name and a count and ran top to bottom; order, goal and progress of a milestone were not visible without opening it. Review found the sheet out of view at phone width."
outcome-resolves: "Boxes and sheet show goal and progress; arrow keys follow the picture (geometry.test.ts); no extra arrow touches a box or a [+]; meter rule (ratio.test.ts); sheet in view at 390px and scrollbar in view at 1280x800 (two new e2e tests); e2e 158/158 Chromium and Firefox, npm test and go test ./... ok; dist, spec and release note updated. Checked: concurrency (a reload between tap and scroll leaves no sheet, the scroll is skipped), error paths (write paths unchanged), unusual input (many unplaced milestones, 9 swimlanes and depth 6), permissions (no server change). Left for a person: branch and join, and phone width."
review-summary: "Full review of the whole change at 64fe273c. The web roadmap is now drawn left to right: a chain runs to the right, branches and swimlanes go down. The server is untouched; the page swaps the two axes of the same grid the terminal uses, so both show the same order. Each milestone is a 208x110 box with colour dot, name, done/total, two lines of goal and a progress meter, so order, goal and progress are readable without opening anything. Every last milestone has a Next button, the selected one a small + below it, and New swimlane stands under the picture. Extra joins are dashed lines that run in the gaps between boxes, never behind one. Milestones not on the roadmap are the same boxes under the picture. The side sheet has the new look with goal, meter, Edit and the ticket rows; opening a milestone scrolls the sheet into view on a phone, and a large roadmap keeps its sideways scrollbar in the window. The four milestone dialogs use the shared buttons and fields. Writes, refusals and live reload are unchanged."
round: 3
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte focusTarget - on a narrow window the arrow keys can select a box that stays cut off at the edge (measured at 390px, chain of 6: 23 of 208px visible for the 4th and 6th). Fix: after focus() call scrollIntoView({block: "nearest", inline: "nearest"}), with an e2e check at 390px.
  note: limit: core/web/ui/src/widgets/roadmap-graph/model/geometry.ts arrowPath - dashed joins that use the same gap lie on one line, as its shortcut comment says. It takes few joins: with 7 placed milestones and 3 extra joins, all three shared a stretch and could not be told apart there; the side sheet's After line names the predecessors.
  note: limit: at phone width the picture stays left to right and scrolls sideways; the design stacks a chain vertically, which cannot show a branch or a join.
  note: elsewhere: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte openSheet - on the desktop the opened sheet narrows the picture, so a clicked box near the right edge can end up out of view; the same before this ticket.
hunt-verdict: "pass: bughunt done at 64fe273c, 1 change (edge, not a blocker: keyboard selection can leave a box partly cut off; noted), 0 pre-existing"
test-verdict: "pass: at 64fe273c npm test 321/321, rebuilt dist identical, go vet and go test -race -count=1 ./... RC 0, e2e 158/158 Chromium and Firefox; DoD 1-6 and 8-13 checked in tree; scratch board: branch, join and skipping join drawn, goal/meter/sheet correct at 1440 and 390 light and dark; read-only milestones folder gives 500 shown on page with files unchanged; 5 rounds of 3 parallel writes all landed; DoD 7 (seen by a person) left for the person"
review-verdict: "accept: no blocker; every definition-of-done item an agent can check is met at 64fe273c. Run here: npm test 321/321, fresh build equals the committed dist, go test ./... exit 0, the 20 roadmap and milestone e2e tests in Chromium and in Firefox. The full e2e suite was not rerun here; testing ran it on this same commit"
review-round: 3
review-verdict-gaps: |-
  note: edge: core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte focusTarget - on a narrow window the arrow keys can select a box that stays cut off at the edge (measured at 390px, chain of 6: 23 of 208px visible for the 4th and 6th). Fix: after focus() call scrollIntoView({block: "nearest", inline: "nearest"}), with an e2e check at 390px.
  note: limit: core/web/ui/src/widgets/roadmap-graph/model/geometry.ts arrowPath - dashed joins that use the same gap lie on one line, as its shortcut comment says. It takes few joins: with 7 placed milestones and 3 extra joins, all three shared a stretch and could not be told apart there; the side sheet's After line names the predecessors.
  note: limit: at phone width the picture stays left to right and scrolls sideways; the design stacks a chain vertically, which cannot show a branch or a join.
  note: elsewhere: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte openSheet - on the desktop the opened sheet narrows the picture, so a clicked box near the right edge can end up out of view; the same before this ticket.
review-check: |-
  1. Build: cd /home/rukawa/orca/workspaces/jaira/ae8r5g && go build -o ~/ai-tmp/jaira-ae8r5g ./cmd/jaira (without Go on the host use the docker line in /home/rukawa/projects/jaira/.ai/web-board-redesign/common.md)
  2. Open a new terminal and make a throwaway board: mkdir -p ~/ai-tmp/road2/home && cd ~/ai-tmp/road2 && J=~/ai-tmp/jaira-ae8r5g && export HOME=$PWD/home JAIRA_HOME=$PWD/home/.jaira && git init && git config user.name me && git config user.email me@example.invalid && git commit --allow-empty -m init && $J init
  3. Fill it: $J milestone create alpha --goal "first round" --after ""; $J milestone create beta --goal second --after alpha; $J milestone create gamma --goal third --after beta; $J milestone create delta --goal joins --after gamma,alpha; $J milestone create eps --goal branch --after alpha; $J milestone create loose --goal "not placed"
  4. Run: $J web --port 0. Open the address it prints and click Roadmap on the left.
  5. Seen by a person, branch and join: alpha, beta, gamma, delta stand in one line from left to right. eps stands under beta with a solid arrow from alpha. A dashed arrow runs from alpha below beta and gamma to delta, never behind a box.
  6. Each box shows its goal and 0/0 without a click. loose is a box under "Not on the roadmap".
  7. Click beta. A ring is round it, a small + is under it, and the sheet on the right shows goal, progress and Edit.
  8. Press Right, then Left. The ring goes to gamma and back to beta. Press Down twice. It goes to the small +, then to eps.
  9. Seen by a person, phone width: press F12, open the device view, set 390px. The picture scrolls sideways, the page does not. Tap beta: its sheet comes into view.
  10. Stop the server with Ctrl-C and close the terminal.
---

# Web board redesign: roadmap drawn left to right with goals

## Definition of Done

- [x] Boxes show colour dot, name, n/m, goal and progress meter
  proof: core/web/ui/src/entities/milestone/ui/MilestoneBox.svelte; e2e 'every roadmap box holds its size and names its milestone'
- [x] Branches, joins and every [+] still work; arrow keys follow the picture (geometry tests)
  proof: core/web/ui/src/widgets/roadmap-graph/model/geometry.test.ts: 'arrow keys follow the picture', 'the arrow keys reach every box and every [+]', 'every leaf offers Next'; e2e 144/144
- [x] The side sheet matches the design and keeps Edit
  proof: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte aside.detail with Edit; e2e saveEdit tests; screenshots light/dark 1440 and 390
- [x] Milestones not placed on the roadmap are shown as boxes too
  proof: RoadmapPage.svelte .unplaced uses MilestoneBox; e2e 'the roadmap lists the milestones not placed on it, and opens one'
- [x] npm test, npm run e2e and go test ./... pass; core/web/ui/dist is rebuilt; core/release/notes/<this ticket's id>.md tells the user what changed
  proof: npm test 321/321, e2e 156/156 Chromium and Firefox, go test ./... exit 0; dist rebuilt; core/release/notes/AE8R5G.md
- [x] docs/superpowers/specs/2026-12-19-web-board-design.md describes the new behaviour wherever this ticket changes it
  proof: docs/superpowers/specs/2026-12-19-web-board-design.md, 'Roadmap view'
- [x] seen by a person: a roadmap with a branch and a join, and phone width
  proof: Kinan accepted the ticket on 2026-12-23 in the teamlead session
- [x] Branches, joins and every [+] are kept, drawn left to right with the design's boxes (decision Kinan 2026-12-23)
  proof: e2e 'the roadmap draws a branch and a join left to right, with every [+], and the arrows follow'
- [x] Every feature of the pages this ticket touches that works today still works, in the new look, also where the design leaves it out (decision Kinan 2026-12-23)
  proof: e2e 156/156 with no check dropped; Edit, Next colour, Remove, keys line and unplaced list kept in RoadmapPage.svelte
- [x] Every box holds its size and stays readable for any milestone: no goal, a very long goal, a long unbroken name, markup in a name, two milestones with one name (⚠ and the ID), 0 tickets, an unknown colour; the full name is in the side sheet and in the box's accessible name (e2e)
  proof: e2e 'every roadmap box holds its size and names its milestone, whatever its text'
- [x] The meter never lies at the ends: 0 done is empty, all done is full, 1 of 400 is not empty and 399 of 400 is not full (unit test)
  proof: core/web/ui/src/entities/milestone/model/ratio.test.ts 'the meter never lies at the ends'
- [x] Every arrow the server sends can be seen: a join that skips a milestone on the same line runs below the boxes, not behind them (geometry test)
  proof: geometry.test.ts: 'no arrow between any two milestones touches a box or a [+], or leaves the picture', 'a join that skips a milestone on its line runs below the boxes'
- [x] Selection, focus and the open side sheet survive a live reload, and a milestone removed elsewhere hands the selection on; an empty roadmap still offers New swimlane (geometry tests and the existing e2e)
  proof: e2e 'the roadmap keeps selection, focus and the side sheet over a live reload'; geometry.test.ts 'an empty roadmap has the far [+] and nothing else'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Set up: npm ci in core/web/ui, run npm test as the baseline, confirm git status stays clean
- [x] Failing tests in widgets/roadmap-graph/model/geometry.test.ts: x comes from row, y from col and lane; far [+] under the last lane; Next right of every leaf; sibling [+] under the selected box only; parent arrow right-to-left elbow; extra arrow; skipping join runs below; arrow keys (right=successor, down=sibling or next swimlane, left from a top stays, right from a leaf reaches its Next)
- [x] Rewrite geometry.ts to pass them (numbers and formulas in the pre-process note); drop fillWidth, filledCells, shortName and their tests
- [x] entities/milestone: model/ratio.ts with its failing test first, ui/MilestoneMeter.svelte, ui/MilestoneBox.svelte (dot, name, n/m, two-line goal, meter); export them from index.ts
- [x] RoadmapGraph.svelte: wires and lane lines as an aria-hidden SVG, boxes and [+] as HTML buttons placed over it by geometry; root carries data-graph; keep data-target, aria-pressed, focusTarget and the accessible names
- [x] RoadmapPage.svelte: side sheet in the design's look with Show on board, Edit, Next colour, Remove, the After line and one-line ticket rows; unplaced milestones as MilestoneBox; acted() looks for [data-graph] instead of svg; the keys line stays
- [x] features/edit-milestone/ui: the four dialogs use the shared .btn and .field classes instead of their own button and input styles
- [x] e2e: scope bubble() to [data-graph], find the far [+] by its name, ArrowDown becomes ArrowRight where it meant the successor, unplaced rows found by '^name,'; drop no check; add a branch-and-join roadmap (positions, every [+], arrow keys) and the box edge cases
- [x] Look at it in Chromium, light and dark, 1440 and 390px, with a branch, a join, a skipping join, two swimlanes and an unplaced milestone; compare with board.css 203-227; the page itself never scrolls sideways
- [x] Spec 2026-12-19-web-board-design.md: replace the Roadmap view line (188) with the new behaviour; write core/release/notes/AE8R5G.md (left to right, arrow keys turned with it, goal and progress on the box)
- [x] npm test, npm run build, build the binary from the new dist, npm run e2e in Chromium and Firefox, go test ./...; commit code, dist, note, spec and ticket file together and push feat/ae8r5g

## Progress
- **2026-12-23 00:36 · Kinan** — Decisions by Kinan, 2026-12-23. Roadmap: real roadmaps branch and join, and web and terminal must show the same order. Features the design leaves out stay, in the new look: nothing that works today is lost.
- **2026-12-23 00:43 · Kinan** — decision (teamlead 2026-12-23): started beside 44VTZY, because Kinan asked for parallel work. Left-to-right geometry, joins and arrow keys with their tests first; the design's look follows after 44VTZY is in feat/web-board.
- **2026-12-23 00:43 · Kinan** — dispatcher: in-progress runs in two phases. Phase 1: geometry, branches, joins, every [+] and arrow keys, tests first, committed. Then the worker reports and stops in the lane without moving the ticket. The dispatcher waits for 'merge: feat/44vtzy' in origin/feat/web-board (at most 4 h). Phase 2: merge origin/feat/web-board into feat/ae8r5g (never feat/44vtzy itself), then the design's look with 44VTZY's tokens and controls, dist, docs, release note, e2e, and the move.
- **2026-12-23 00:46 · Kinan** — Pre-process: how the roadmap turns, and why.
SERVER: unchanged. Layout keeps row = depth, col = branch. The page swaps the axes: x from row, y from col plus lane. The slot names right/below/far are the server's (connectable?kind=) and stay, although "below" (successor) is now drawn to the right and "right" (sibling) below. Say so in a comment in geometry.ts.
NUMBERS (px): BW 208, BH 110 (14 padding, 20 name, 8, 40 goal, 8, 6 meter, 14), CELL_X 256 (box + 48 wire), CELL_Y 154, LANE_GAP 20, PAD 8.
- box: x = PAD + row*CELL_X, y = PAD + col*CELL_Y + lane*LANE_GAP.
- Next (kind below): x = box right + 16, 84 x 36, centred on the box. Offered by EVERY leaf, always, as the design draws it; today only the selected one has it. settle() is unchanged.
- sibling (kind right): 36 x 28, icon only, 8 under the selected box, centred. Only the selected box that has a parent, as today.
- far: "New swimlane", 148 x 36, x = PAD, y = PAD + cols*CELL_Y + lanes*LANE_GAP. Dashed lane line after every lane at PAD + (col+width)*CELL_Y + i*LANE_GAP + LANE_GAP/2.
- canvas wide enough for Next of the deepest leaf and for the far button.
WIRES: 1.5px, round, colour --muted, open chevron head, 6px clear of both boxes. Parent arrow: elbow with its bend in the middle of the 48px gap; that gap never holds a box, and a subtree owns its rows, so it crosses nothing. Extra arrow: dashed curve that ends 28px under the middle of the target's left side. Control length max(40, dx/2) forwards, fixed 48 backwards (dx/2 would swing out of the picture on the left). When both boxes are on the same line and more than one step apart, push both control points down by 100: the curve then passes about 75px below the middle, in the gap between the rows. Straight, it would be hidden behind the boxes between.
STEP: keep the score (along + 2*across, in cells) but a candidate counts only when it lies wholly past the cursor's edge in that direction (gap >= 0). Without it, Left from a swimlane top jumps to the narrower far button, whose centre is further left.
HTML OVER SVG: a goal of two lines with an ellipsis cannot be done in SVG text. Buttons also give Enter and Space for free: remove the onkeydown handlers, or a press acts twice.
METER: ratio = done/total, and for work in between kept within 0.04..0.96. Replaces the terminal's 14 cells, keeps its promise. Same component in the box and the sheet.
TOKENS: 44VTZY runs at the same time and is not merged. Use today's variable names (it keeps them as aliases) and the shared .btn, .btn.primary, .field; do not edit app/styles.css here. After taking in the umbrella compare with the design again.
E2E: a milestone taken off the roadmap is now a box too, with the same accessible name. bubble() must be scoped to [data-graph] or its count()==0 checks fail.
- **2026-12-23 00:46 · Kinan** — Small points settled in pre-process, each easy to change:
1. Phone: the design stacks a chain vertically with full-width boxes. That cannot show a branch or a join. Taken: the picture stays left to right and scrolls sideways in its own frame, the side sheet sits under it, unplaced boxes take the full width. Alternative for Kinan: a second, vertical picture for the phone (more code, a second set of arrow-key rules).
2. Unplaced boxes also get the meter, which the design leaves out, because the definition of done asks for progress on boxes.
3. Swimlanes are 64px apart instead of the design's 40px, to leave room for the sibling [+] and for skipping joins.
4. The sheet's heading wraps instead of being cut: it is the one place that shows a long name in full.
Edges checked: CRLF, Windows paths and file permissions do not apply, the server and the files are untouched. Two writers: the page only re-reads, as today. Blocker rule stays the default.
- **2026-12-23 00:52 · Kinan** — Phase 1 done in code. Extra arrows: the pre-process curve (+100px control points) still ran behind the skipped box, so dropped: every extra arrow not going to the next column is routed through the box-free gaps (arrowPath; test tries all pairs). PAD_X is 24, not 8, so an arrow entering a first box has room. Lane lines stay between swimlanes only, as before. For phase 2: plan step 3 still owes dropping fillWidth/filledCells/shortName (the SVG box uses them until MilestoneBox); step 5 (HTML boxes) still open; e2e already uses ArrowRight for the successor; dist not rebuilt yet, release note written (extend it).
- **2026-12-23 02:42 · Kinan** — from the review of 44VTZY: shortName in widgets/roadmap-graph geometry.ts cuts a long name by code point, so a flag or joined emoji can be split. Plan step 3 drops shortName; if it stays, cut by grapheme.
- **2026-12-23 03:00 · Kinan** — Phase 2: boxes are HTML <button>s over an aria-hidden SVG (two-line goal cannot be done in SVG text). Rows of the unplaced list share accessible names with boxes, so e2e scopes to [data-graph] or the region. Sheet keeps the wording 'n of m tickets done'. Seen by a person still open: a roadmap with a branch and a join, and phone width (phone scrolls the picture sideways, sheet under it).
- **2026-12-23 03:02 · Kinan** — critique round 1 (own commits 13d7bc12 and 1a98e329; the merge 584a409b is 44VTZY's work, not judged): 1. core/web/ui/src/widgets/roadmap-graph/model/geometry.ts:156 arrowPath routes extra arrows into the [+] buttons: a join from a leaf runs on the left edge of its "Next" (both at box right + 16), and a join that skips a milestone runs through the sibling [+] of the selected box (line at BH+22, button at BH+8..36). Use one free track beside every box instead: go up or down at from.x+BW+11, run between lines at from.y+BH+40 (going up: from.y-4), turn up or down at to.x-37, end as now. The next-column case is then the same elbow without the middle part, so drop the curve. Checked: 0 of 240 pairs touch a box or a [+].
2. core/web/ui/src/widgets/roadmap-graph/model/geometry.test.ts "no arrow between any two milestones goes behind a box": it checks boxes only. Check every [+] from targets() too, with each box selected in turn, edges included.
3. core/web/ui/src/entities/milestone/ui/MilestoneBox.svelte:39 repeats BW x BH as 208px/110px, and RoadmapPage.svelte:421 reaches into it with :global(.box) to undo the width. Give .box width: 100% (keep height: 110px), put width: 208px on .unplaced li in RoadmapPage and 100% there at phone width; the graph already passes its own size. The :global goes.
4. core/web/ui/src/entities/milestone/index.ts:7 exports ratio, which only MilestoneMeter uses, by relative path. Drop the export.
- **2026-12-23 03:02 · Kinan** — critique round 1, looked at and let stand: HTML buttons over an SVG (note 03:00), swapped axes with the server's slot names kept, hasChild counting parents only (the server's placement rule), two extra arrows sharing a stretch (shortcut comment in arrowPath), the dot and --c lines standing in both MilestoneBox and the side sheet, the meter's 4 % ends.
- **2026-12-23 03:39 · Kinan** — critique round 1, all four closed. One change to finding 1: 'turn at to.x-37' is -13 for a target in the first column (PAD_X 24); clamped to PAD_X-16 = 8, the track used before, no Next reaches there.
- **2026-12-23 03:40 · Kinan** — critique round 2 (only 9208a1e9 against the four findings of round 1): all four closed, nothing new. The clamp of the last turn to x = 8 for a target in the first column is right: no Next stands left of that column. The all-pairs test now takes in every [+], edges included (geometry and ratio tests 12/12), and dist carries the new path.
- **2026-12-23 03:50 · Kinan** — optimize: cleanup only, no behaviour change, so no release note line. Checked: npm test 321/321, go test ./core/web/... ok, dist rebuilt, roadmap and milestone e2e 22/22 in Chromium and in Firefox. NOT run here: the full e2e suite (the shared lock had two runs ahead) and the full go test ./...; testing owes both.
- **2026-12-23 03:54 · Kinan** — bughunt: change: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:420-423 - class: at phone width (759px and less) the side sheet has no share of the screen, it stands after the picture and after every unplaced milestone, and nothing scrolls to it; so opening any milestone shows no reaction once those fill the screen. Example: 390x844, 5 unplaced milestones: tap m1 or an unplaced box, the sheet opens at y=1180 with 0px visible; the build before the ticket (52f8e735) showed 226px of it, by max-height: 55% and a shrinking graph. Not a blocker: the sheet is there after scrolling down. ran: playwright probe, old and new binary on the same board, Chromium and Firefox (exit 0)
- **2026-12-23 03:54 · Kinan** — bughunt: change: core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte:86 - class: a roadmap both wider and taller than the window; .frame lost max-height: 100%, so it scrolls sideways itself while .graph scrolls it up and down, and its horizontal scrollbar sits at the bottom of the whole picture, out of sight. Example: 1280x800, 9 swimlanes and a chain of 6: the frame ends at y=2056 in a window 800 high, while 1636px of picture stand in 1000px; the build before the ticket (52f8e735) ended it at y=767, scrollbar in view. Not a blocker: arrow keys, trackpad and shift+wheel still reach everything; a plain mouse has to scroll to the bottom first. ran: playwright probe, old and new binary on the same board, Chromium and Firefox (exit 0)
- **2026-12-23 03:54 · Kinan** — bughunt: pre-existing: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:319 - class: opening the side sheet narrows the picture and nothing scrolls the picked milestone back into view, so a box near the right edge disappears behind the edge the moment it is clicked. Example: 1280x800, click m5 of a chain of 6: 0px of its width visible after the sheet opens; the build before the ticket does the same (top1, top2, top4, top5 of 8 swimlanes). blame: the flex row of graph and sheet, and onopen without a scroll, are in 52f8e735 (before the ticket). ran: playwright probe, old and new binary on the same board (exit 0)
- **2026-12-23 03:54 · Kinan** — hunt report: 3 findings, 2 of them change (edges, no blocker), 1 pre-existing, all as notes on AE8R5G | read whole: roadmap page, roadmap-graph (geometry, widget, tests), milestone entity, edit-milestone forms, the server's roadmap handler and core/milestone Layout they rest on; e2e file read as the ticket's diff only, not whole; geometry fuzzed over 4000 random roadmaps (every target reachable by arrow keys, no box or [+] overlaps, no parent arrow touches one); dist rebuilt and identical to the source; double clicks on Remove and Connect harmless | not checked: Safari, touch, screen readers, forced colours; the full e2e suite was not run
- **2026-12-23 03:54 · Kinan** — bughunt: done at 3d65362b - 3 findings (2 change, 1 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/AE8R5G.md core/web/ui/dist/assets/index-BLoTzS6F.js core/web/ui/dist/assets/index-BZsldUmW.css core/web/ui/dist/assets/index-CPmRcQdc.js core/web/ui/dist/assets/index-CmIB5KdV.js core/web/ui/dist/assets/index-Crx3Tva2.css core/web/ui/dist/assets/index-DXIjtou2.css core/web/ui/dist/assets/index-g0af4tuQ.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/entities/milestone/index.ts core/web/ui/src/entities/milestone/model/ratio.test.ts core/web/ui/src/entities/milestone/model/ratio.ts core/web/ui/src/entities/milestone/ui/MilestoneBox.svelte core/web/ui/src/entities/milestone/ui/MilestoneMeter.svelte core/web/ui/src/features/edit-milestone/ui/ChoosePlus.svelte core/web/ui/src/features/edit-milestone/ui/ConfirmRemove.svelte core/web/ui/src/features/edit-milestone/ui/ConnectPicker.svelte core/web/ui/src/features/edit-milestone/ui/MilestoneForm.svelte core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/widgets/roadmap-graph/model/geometry.test.ts core/web/ui/src/widgets/roadmap-graph/model/geometry.ts core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte docs/superpowers/specs/2026-12-19-web-board-design.md
- **2026-12-23 04:12 · Kinan** — review: fix-now: 1. core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte: at 759px and less the opened side sheet is out of view; scroll it into view when a milestone is opened, and check that in e2e at 390px.
2. core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte .frame and RoadmapPage.svelte .graph: the sideways scrollbar of a wide and tall roadmap is out of view; on the desktop let .graph scroll both ways, keep the own frame at phone width.
No blocker, the verdict is accept. Rebuild dist after the change.
- **2026-12-23 04:12 · Kinan** — review: done at 3d65362b
- **2026-12-23 04:39 · Kinan** — Review fix-now closed: openSheet() in RoadmapPage scrolls the sheet into view (box, unplaced box, Enter; also when the same milestone is tapped again). Bughunt change 2 closed too: .graph is stretched again so .frame's max-height binds and its horizontal scrollbar stays in the window. Left: the pre-existing hunt finding (box hidden behind the sheet on desktop). Both new e2e checks were red on 3d65362b. Screenshots not retaken; the e2e measures positions at 390 and 1280.
- **2026-12-23 04:44 · Kinan** — critique round 3 (only 1a688d9f against the review fix-now and bughunt change 2; 66 lines without dist, so optimize stays its own pass): both closed, nothing new. openSheet is the one place all three ways of opening use, and scrollIntoView with block nearest is what BoardPage, SearchDialog and LaneEditor do. The frame limit is the line the ticket had dropped (52f8e735), with .graph stretched so it has a height to count from. Let stand: the pre-existing box behind the sheet on desktop (note 03:54). Read only, no tests run in this lane.
- **2026-12-23 04:46 · Kinan** — optimize round 3: one test cleanup in core/web/ui/e2e/move.e2e.ts, no app change, so dist and release note stay. Checked with a binary built from this tree: npm test 321/321, roadmap e2e 15/15 in Chromium and in Firefox. NOT run here: the full e2e suite and go test ./...; testing owes both.
- **2026-12-23 05:08 · Kinan** — bughunt: change: core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte:25-28 (focusTarget, called from RoadmapPage.svelte:264 and :177) with the left-to-right geometry in model/geometry.ts:9,44 - class: a move of the selection onto a box that is already partly in the frame; focus() alone leaves it cut off at the edge, the browser scrolls only when the box is wholly outside. Example: 390x800, a chain of 6, Right arrow from the first box: every second box is selected with 23 of its 208px visible, name out of sight (360: 8px, 430: 43px, 600: 24px, 1000: 84px, 1280: 108px at worst). The build before the ticket (52f8e735) showed the whole box at every one of these widths in Chromium. Not a blocker: a strip of the box stays visible and Enter acts on the right milestone. ran: playwright probe with 500ms between keys, new build in Chromium and Firefox, old build in Chromium (exit 0)
- **2026-12-23 05:08 · Kinan** — hunt report: 1 finding, 1 change, 0 blockers, a note on AE8R5G; the two change findings of the first hunt no longer reproduce | read whole: none, no new source file; read as a diff since 3d65362b: RoadmapPage.svelte, RoadmapGraph.svelte, move.e2e.ts, release note, spec; dist rebuilt from source and identical; npm test 321/321, e2e 158/158 in Chromium and in Firefox | not checked: go test (no Go file changed since 3d65362b), a real phone; one Firefox run of my own scratch probe failed and passed on the rerun, its cause was not looked into
- **2026-12-23 05:08 · Kinan** — bughunt: done at 64fe273c - 1 finding (1 change, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/AE8R5G.md core/web/ui/dist/assets/index-BLoTzS6F.js core/web/ui/dist/assets/index-BZsldUmW.css core/web/ui/dist/assets/index-CPmRcQdc.js core/web/ui/dist/assets/index-CPwPhJZn.js core/web/ui/dist/assets/index-CeLEarkL.css core/web/ui/dist/assets/index-CmIB5KdV.js core/web/ui/dist/assets/index-Crx3Tva2.css core/web/ui/dist/assets/index-DXIjtou2.css core/web/ui/dist/assets/index-g0af4tuQ.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/entities/milestone/index.ts core/web/ui/src/entities/milestone/model/ratio.test.ts core/web/ui/src/entities/milestone/model/ratio.ts core/web/ui/src/entities/milestone/ui/MilestoneBox.svelte core/web/ui/src/entities/milestone/ui/MilestoneMeter.svelte core/web/ui/src/features/edit-milestone/ui/ChoosePlus.svelte core/web/ui/src/features/edit-milestone/ui/ConfirmRemove.svelte core/web/ui/src/features/edit-milestone/ui/ConnectPicker.svelte core/web/ui/src/features/edit-milestone/ui/MilestoneForm.svelte core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/widgets/roadmap-graph/model/geometry.test.ts core/web/ui/src/widgets/roadmap-graph/model/geometry.ts core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte docs/superpowers/specs/2026-12-19-web-board-design.md
- **2026-12-23 05:36 · Kinan** — testing: note: edge: selection moved by keys onto a box partly in the frame stays cut off (bughunt 05:08; RoadmapGraph.svelte focusTarget); not a blocker - box stays selected, Enter acts on it; fix: after focus() call scrollIntoView({block:'nearest',inline:'nearest'}), e2e at 390px over a chain of 6
- **2026-12-23 05:51 · Kinan** — review: done at 64fe273c
- **2026-12-23 05:52 · Kinan** — report: web roadmap drawn left to right with goal and progress on each box, side sheet, unplaced milestones and dialogs in the new look; branches, joins, every [+] and Edit kept; server unchanged. Head 64fe273c, pushed, all suites green (npm 321/321, e2e 158/158 Chromium and Firefox, go test -race ok) | signoff, context 274k of 1000k (cockpit's figure for the session this dispatcher ran in), cache warm 60 min after the last answer | open: a person looks at a roadmap with a branch and a join and at phone width (steps in review-check). Edges left as notes: at phone width the arrow keys can select a box that stays cut off (23 of 208px, fix: scrollIntoView after focus in RoadmapGraph.svelte); dashed joins in the same gap share one line; on the desktop the side sheet can cover the clicked box near the right edge (before this ticket too).
- **2026-12-23 11:19 · Kinan** — accepted by Kinan on 2026-12-23 in the teamlead session; the move to done was carried out for them with --force
