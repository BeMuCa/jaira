---
id: 01MAFH5011MKA548H0H24535VT
title: "Web board: the roadmap page does not show milestones that are not placed on it"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "The roadmap page lists the milestones that are not placed on the roadmap, so an empty graph never looks like a board without milestones."
context: |-
  In 'jaira web', open Roadmap from the side menu on a board whose milestones have no 'after:' line. The page says only 'Nothing is on the roadmap yet', while the Milestones button at the top lists them.
  Cause: the graph draws placed milestones only, by design; a milestone is placed once its file has an 'after:' line. The server already sends the rest: 'milestones' in GET /api/repos/<repo>/roadmap, each with placed true or false.
  Where: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte. Its side drawer already copes with an unplaced milestone.
  Ruled out: placing milestones by itself, which would write to the shared board.
  Asked for by Kinan on 2026-12-22 while testing feat/web-board (PR 290).
definition-of-done: "The roadmap page lists every milestone that is not placed, with its done and total count, under the graph"
tags:
  - web
blocked-by: []
related: []
follows: 01MAFGC5KVVZA9HBJJRKH9VFBE
commits:
  - 24f201e3a4139740f09e934a07c220454e3b3531
  - d9641a9794b4a48abb4fa0a1c55006719f13bc5b
  - c2b18298648730419467aa4a34921a2ec4887092
  - cd78f524b710c8a4ef2ef48f3f42e6f030e41ab7
  - 34e1705d2eb89982efcb607e7630983ce018d9b3
  - 379f56b131d5857e6d5cfe8dc19afb4b83dff23c
  - 67215fc21aa727f4df38fe41bf8d3171c59be8c3
  - 62030a5a876e69ae14764c98e7a7f915ddb14f67
created-at: 2026-12-22T18:45:19Z
updated-at: 2026-12-22T21:09:36Z
updated-by: Kinan
claimed-by: DZQ75T-2871505
claimed-at: 2026-12-22T18:45:48Z
outcome-what: "RoadmapPage.svelte lists unplaced milestones with done/total under the graph; a click opens the drawer; c, e, x act on what has the focus; a new or connected milestone gets the focus; dist rebuilt; five browser tests; release note"
outcome-why: "The graph draws placed milestones only, so a board whose milestones have no after: line looked empty"
outcome-resolves: "Every milestone the server sends is on the page, in the graph or in the list, and the keys act on the one picked"
review-summary: "Delta review from 379f56b1. Since then only one browser test was added: it connects an existing milestone through a [+] while another is open, and checks that c recolours the connected one alone. That closes the one fix-now note. The whole change: the roadmap page lists the milestones not placed on it, under the graph with 'x of y done'; a click opens the drawer; e, c and x act on the focused row, the open milestone or the highlighted bubble, in that order; a milestone just created or connected gets the focus."
review-gaps: "note: limit: with an unplaced milestone open and the focus moved back onto a bubble in the graph, e, c and x act on that focused bubble, not on the open drawer; the comment above acted() says so, while DoD 4 read to the letter (\"focused or open\") could mean the drawer"
test-verdict: "pass: 152 e2e tests in Chromium and Firefox at 379f56b1; at 67215fc2 (one test added, no source change) the 18 roadmap and milestone tests in both; 495 unit tests, go test core/web and core/release"
hunt-verdict: "pass: bughunt done at 67215fc2, 0 change, 0 pre-existing"
round: 5
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: the missing connect test is in and passes in Chromium and Firefox; no defect found"
review-round: 5
review-check: |-
  1. In a terminal, in a repository with a jaira board, run: jaira milestone create loose-one   (this adds a milestone to that board)
  2. Run: jaira web   and open the address it prints
  3. Click Roadmap in the side menu. Under the graph you see "Not on the roadmap" with loose-one and "0 of 0 done"
  4. Click loose-one. A drawer opens on the right and says "Not on the roadmap"
  5. Press e. The form shows the name loose-one, not a milestone from the graph. Press Escape
  6. Press x. Nothing happens, no dialog opens
  7. In the terminal run: jaira milestone set loose-one --after ""   The row leaves the list and a bubble loose-one appears in the graph
  8. If no other milestone is unplaced, the heading "Not on the roadmap" is gone from under the graph
review-verdict-gaps: "note: limit: with an unplaced milestone open and the focus moved back onto a bubble in the graph, e, c and x act on that focused bubble, not on the open drawer; the comment above acted() says so, while DoD 4 read to the letter (\"focused or open\") could mean the drawer"
---

# Web board: the roadmap page does not show milestones that are not placed on it

## Definition of Done

- [x] The roadmap page lists every milestone that is not placed, with its done and total count, under the graph
  proof: e2e/move.e2e.ts "the roadmap lists the milestones not placed on it, and opens one", Chromium and Firefox
- [x] A click on a listed milestone opens its drawer; one that gets placed leaves the list
  proof: e2e/move.e2e.ts "the roadmap lists the milestones not placed on it, and opens one", Chromium and Firefox
- [x] With every milestone placed, no list is shown
  proof: e2e/move.e2e.ts "the roadmap lists the milestones not placed on it, and opens one", Chromium and Firefox
- [x] With an unplaced milestone focused or open, the keys e, c and x act on it and never on the one selected in the graph
  proof: e2e "c, e and x act on the unplaced milestone picked in the list, not on the one selected in the graph", with rows tabbed past and a milestone placed elsewhere; Chromium and Firefox

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 18:51 · Kinan** — bughunt: change: blocker: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:288 (keys at :246-248) - class: a row of the new list opens the drawer (detail) but leaves the graph selection (sel) alone, so the page keys that act on the selection (e, c, x) hit another milestone than the one focused and shown in the drawer; b does act on the open one. Example: placed-one on the roadmap, loose-one not; click loose-one, press c: placed-one's colour is written at once with no dialog (135 to 63), loose-one stays 197. e opens the edit form filled with placed-one, x asks to remove placed-one. The same c with only keyboard focus on the row while its drawer is open. Change because a bubble click sets sel and detail together, the new row sets detail only. ran: Chromium against a built jaira web on a throwaway repo, colours read back with jaira milestone ls --json. No test covers e, c or x from the list.
- **2026-12-22 18:51 · Kinan** — hunt report: 1 finding, 1 change (blocker), note on 4535VT | read whole: RoadmapPage.svelte, RoadmapGraph.svelte, keys.ts, shown.ts; geometry.ts up to the arrow paths; move.e2e.ts only the setup, the roadmaps helper and the new test; dist not read | layout tried in Chromium at 1200x800, 640x360 and 360x640 with 41 unplaced and 9 placed milestones: no page overflow, list and drawer reachable; a graph taller than the page puts the list below the fold. Not checked: Firefox, screen readers, the rest of the browser suite. The hunter saw the ticket's text before starting, so this was not a blind read
- **2026-12-22 18:51 · Kinan** — bughunt: done at 24f201e3 - 1 finding (1 change, 0 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/4535VT.md core/web/ui/dist/assets/index-3hZVPmga.js core/web/ui/dist/assets/index-CoyAVHh7.css core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte
- **2026-12-22 18:57 · Kinan** — The row picked in the list is kept in 'listed', apart from sel: settle() snaps sel back to a bubble on every refresh, so an unplaced id cannot live there. RoadmapGraph reports every focus, also of the bubble that is sel already, so going back to it drops the row.
- **2026-12-22 19:02 · Kinan** — bughunt: change: blocker: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:293 (onfocus sets listed; selected at :68) - class: tabbing over the list moves the keys to the last row passed, and focus arriving in the drawer does not move them back, so e and c hit another milestone than the drawer that has the focus. Example: rows loose-one and loose-zed; Enter on loose-one, Tab on into its drawer, c: loose-zed is recoloured at once. Same from the graph: Enter on bubble placed-two, Tab into its drawer, c: loose-zed is recoloured. By keyboard every later row lies between a row or bubble and the drawer, so this is the normal way in. The marked row does show the target. Change because the row's onfocus is new. ran: Chromium, throwaway repo, colours read back with jaira milestone ls --json
- **2026-12-22 19:02 · Kinan** — bughunt: change: blocker: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:68 - class: listed is not cleared when its milestone leaves the list by a write from elsewhere (CLI, teammate); byId still knows it, so it keeps the keys although no row is marked and the graph highlights something else. Example: click loose-zed, place it with jaira milestone set loose-zed --after "", Escape, c: loose-zed is recoloured while the graph highlights the far [+]; x asks to remove loose-zed. A milestone deleted elsewhere is fine, the keys fall back to the highlighted bubble. ran: Chromium, throwaway repo, colours read back with jaira milestone ls --json
- **2026-12-22 19:02 · Kinan** — hunt report: 2 findings, both change and blocker, notes on 4535VT; the round 1 case is fixed for click and row focus | read as a diff: RoadmapPage.svelte, RoadmapGraph.svelte, move.e2e.ts; dist and the feat/h9vfbe merge left out as told | tried and right: arrows, focus back in the graph, live refresh, Escape on the drawer, Edit and Save of an unplaced one; both roadmap list tests pass in Chromium and Firefox. Repo switch only read, not run
- **2026-12-22 19:02 · Kinan** — bughunt: done at c2b18298 - 2 findings (2 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/4535VT.md core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte
- **2026-12-22 19:04 · Kinan** — No separate 'picked row' state (tried, went stale twice): e, c and x read the target from the focus at the key press, in acted().
- **2026-12-22 19:07 · Kinan** — bughunt: change: blocker: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:231 (open ?? selected in acted) - class: with the focus on no element and a drawer open, e, c and x take the open milestone although the graph highlights another; at 311b9b4f they took the highlighted one. Example: open placed-two with Enter, ArrowDown to the + below it, n, create fresh. The + is gone, so the focus is nowhere; fresh is highlighted and the drawer still shows placed-two. c recolours placed-two at once, e opens the form of placed-two, x asks to remove placed-two. At the base all three act on fresh. Same cause: Enter on placed-one, ArrowDown to placed-two, click the page heading, c: placed-one now, placed-two at the base; that one may be meant, as the comment above acted says so. ran: the same Chromium script against the base build and this one, colours read back with jaira milestone ls --json. No test covers a + used with a drawer open
- **2026-12-22 19:07 · Kinan** — hunt report: 1 finding, change and blocker, note on 4535VT; both round 2 cases are fixed | read as a diff: RoadmapPage.svelte, RoadmapGraph.svelte (back to its base text), the roadmap tests in move.e2e.ts; dist and feat/h9vfbe left out as told | tried and right: row by click and by Tab, bubble then Tab into the drawer, another row focused, placed elsewhere open and closed, Edit and Save of an unplaced one, repo switch; both roadmap list tests pass in Chromium and Firefox. Connect through a + with the drawer open was read, not run: it sets the selection the same way as create
- **2026-12-22 19:07 · Kinan** — bughunt: done at cd78f524 - 1 finding (1 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/4535VT.md core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte
- **2026-12-22 19:09 · Kinan** — After create or connect the focus goes to the new bubble: the [+] that had it can be gone. With the focus nowhere the graph's highlight decides, except for an open unplaced milestone, which the graph cannot highlight.
- **2026-12-22 19:11 · Kinan** — hunt report: no findings; the round 3 case is fixed for create and for connect | read as a diff: RoadmapPage.svelte and the roadmap tests in move.e2e.ts; dist left out as told | c, e and x tried after create and connect through a + with a placed and with an unplaced drawer open, connecting the open one itself, the far + by mouse, Tab from a row and from a bubble into the drawer; c alone after a cancelled +, Edit and Save, a click on blank page, placed elsewhere, removal from the drawer: all follow the rule in the comment above acted. One difference from 311b9b4f follows from that rule and is not counted: after Remove from roadmap in the drawer, c acts on the milestone just removed, which is still open and marked in the list, where the base took the highlighted bubble (base read, not run). The five roadmap tests pass in Chromium and Firefox; no test in them covers connect. The script ran in Chromium only
- **2026-12-22 19:11 · Kinan** — bughunt: done at 379f56b1 - 0 findings (0 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/4535VT.md core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte
- **2026-12-22 19:14 · Kinan** — review: done at 379f56b1
- **2026-12-22 19:14 · Kinan** — review: fix-now: add a browser test that c after [+] > Connect an existing one acts on the milestone just connected (pick() in RoadmapPage.svelte calls focusNew(), only the Create path is tested). No source change expected.
- **2026-12-22 19:17 · Kinan** — hunt report: no findings | read as a diff: move.e2e.ts, the only file outside .jaira that changed | the new connect test passes in Chromium and Firefox on the current build, and fails in Chromium on the build of cd78f524, so it does guard the fix. The rest of the browser suite was not run
- **2026-12-22 19:17 · Kinan** — bughunt: done at 67215fc2 - 0 findings (0 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/4535VT.md core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/widgets/roadmap-graph/ui/RoadmapGraph.svelte
- **2026-12-22 19:17 · Kinan** — review: done at 67215fc2
- **2026-12-22 20:32 · Kinan** — accepted by Kinan on 2026-12-22 in the session ('move them to done'); the agent carried out the move with --force on that instruction
