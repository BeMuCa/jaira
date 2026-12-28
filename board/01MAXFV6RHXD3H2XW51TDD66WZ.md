---
id: 01MAXFV6RHXD3H2XW51TDD66WZ
title: "Drei Restfehler vom Board-Formular: kaputte Lane fehlt stumm, 'board created' nicht zu sehen, Pfad mit [ findet keine Lanes"
status: backlog
ready: false
creator: Berk
goal: "A person sees in the B form which lane file does not load, sees that a board was created also at 80x24, and a repository whose path contains [ loads its lanes like any other."
context: |-
  Three real defects left over from 4G07X9 (board catalogue and the new-board form, B in the lane settings). None loses data; the review and hunt of 28.12. reproduced all three except where said.

  1. A lane file that does not load is missing from the B form without a word. Put 'max-rounds: zero' into .jaira/lanes/review.md, open the lane settings, press B: Review stands there unticked, as the built-in lane, and nothing names the broken file. Enter creates the board without it. Only ticking it is refused, with the file named. A broken lane with an id of its own is not listed at all. Cause: openBoardForm in internal/tui/newboard.go drops the warnings lane.Load returns.

  2. At 80x24 the line 'board x created with 10 lanes; saved to your catalogue' is below the window, so the form just closes. A failed save to the catalogue is on the same line. It shows from 27 rows on. Place: internal/tui/lanes.go, the message of the lane settings screen; older than 4G07X9.

  3. A repository path that contains [ (such as /tmp/a[b) finds no lanes: filepath.Glob reads the path as a pattern. 'jaira boards publish default' there writes a board with no lanes and exits 0. Places: hasLaneFiles in core/lane/boards.go, readLaneDir in core/lane/lane.go, and the same pattern in core/lane/boardshare.go, links.go, share.go, order.go. Older than 4G07X9. os.ReadDir and a suffix check would do.

  Line numbers are left out because 4G07X9 is not on master yet; the names hold on its branch.
definition-of-done: "The B form names every lane file of today's board that did not load, with the fault, when it opens; Test"
tags: []
blocked-by: []
related: []
follows: 01M5GFAV1C3DV9NWZFXC4G07X9
commits: []
created-at: 2026-12-28T04:51:52Z
updated-at: 2026-12-28T05:42:36Z
updated-by: Berk
---

# Drei Restfehler vom Board-Formular: kaputte Lane fehlt stumm, 'board created' nicht zu sehen, Pfad mit [ findet keine Lanes

## Definition of Done

- [ ] The B form names every lane file of today's board that did not load, with the fault, when it opens; Test
- [ ] At 80x24 the message after creating a board is on screen, the failed catalogue save too; Test
- [ ] A repository path with [ in it loads its lanes, and publish and create copy them; Test
- [ ] A board's own order, description and corrections are not written through a link that leads out of .jaira; the file behind it stays as it was; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 05:12 · Berk** — From the hunt on 4G07X9: the lane commands check what they read, not where they write. 'jaira lanes publish' without --force writes through a dangling link and creates the file outside the repository (core/lane/share.go copyLane; Adopt and RefreshDrift write the same way, read but not run). Older than 4G07X9 (0a15748b6). Boards already refuse it: noLinkedDirs in core/lane/links.go.
- **2026-12-28 05:33 · Berk** — The point about lane commands writing through a link is done in 4G07X9 after all; nothing left to do here for it.
- **2026-12-28 05:37 · Berk** — DATA LOSS, older than 4G07X9 (order.go writeIDList, fb9cf7d0b): a board's own files are still written through a link. Repro: a repository with .jaira/tickets, no lane files and .jaira/lanes/order as a link to a file outside; the first plain 'jaira list' exits 0 and overwrites that file with lane ids. 'lanes add' on a board in use does the same, 'corrections' gets a line appended, and 'description' through a dangling link creates the file outside (core/lane/boards.go:140). Fix: noLinkTarget from core/lane/links.go (on 4G07X9's branch) before these writes.
- **2026-12-28 05:37 · Berk** — From 4G07X9's last hunt, edge: in the lane settings the first press of a on a shared lane shows every adopt error as 'already exists in your catalogue; press a again to overwrite', a refused link too (internal/tui/lanes.go:782). The second press names the link and copies nothing.
- **2026-12-28 05:42 · Berk** — From 4G07X9's review, older and on master: with a review.md in ~/.jaira/lanes that has no default-board line, 'jaira init' sets up a board without a review lane and says nothing (core/lane/lane.go:384 and :898). The reviewer ran it. May deserve a ticket of its own.
