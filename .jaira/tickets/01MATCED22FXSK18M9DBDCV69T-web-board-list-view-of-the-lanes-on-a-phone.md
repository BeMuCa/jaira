---
id: 01MATCED22FXSK18M9DBDCV69T
title: "Web board: List view of the lanes on a phone"
status: optimize
ready: true
creator: Kinan
assignee: Kinan
goal: "On a phone the board can show all lanes below each other to unfold, or one at a time to swipe"
context: |-
  Wrong today: feat/web-board only swipes between lanes on a phone; with 14 lanes that is slow. Upstream master has a List / Swipe switch (N5VFPB).
  Why: the merge of master f632334c1 kept the web board's own Board.svelte. Nobody decided to drop the switch.
  Kinan approved bringing it back on 2026-12-27. Plan: ~/.claude/plans/why-are-this-removed-delightful-fairy.md (Part 2).
  Copy core/web/ui/src/widgets/board/model/view.ts and view.test.ts from f632334c1 unchanged. Style with the branch's own CSS, do not bring back shadcn.
definition-of-done: "Below 760px a Swipe / List switch stands above the lanes; List shows the filled lanes below each other, each unfoldable, and a filter unfolds every lane with a match"
tags:
  - web
blocked-by: []
related: []
commits: []
created-at: 2026-12-26T23:54:43Z
updated-at: 2026-12-27T12:40:23Z
updated-by: Kinan
claimed-by: DZQ75T-3137219
claimed-at: 2026-12-27T12:40:23Z
outcome-what: "Swipe / List switch for the lanes below 760px; List shows filled lanes below each other, unfoldable, kept per browser and repository; keys step over cards on screen only"
outcome-why: "the web-board merge dropped upstream's N5VFPB switch; 14 lanes are slow to swipe"
outcome-resolves: "all seven items: switch and list in Board.svelte, kept state via view.ts, inSight() for keys and m, e2e at 390px, spec and release note N5VFPB, dist rebuilt; npm test 534/534, e2e 278/278"
review-summary: none
---

# Web board: List view of the lanes on a phone

## Definition of Done

- [x] Below 760px a Swipe / List switch stands above the lanes; List shows the filled lanes below each other, each unfoldable, and a filter unfolds every lane with a match
  proof: core/web/ui/src/widgets/board/ui/Board.svelte (switch, lanes, isUnfolded); e2e 'at phone width the lanes list below each other, unfold, and are kept over a reload'
- [x] The browser keeps the chosen view, and per project the open lanes, over a reload; an e2e case at 390px shows it
  proof: e2e 'at phone width the lanes list below each other, unfold, and are kept over a reload' (reload keeps view and lane); widgets/board/model/view.test.ts
- [x] Release note N5VFPB and the web-board design spec match the switch
  proof: core/release/notes/N5VFPB.md; docs/superpowers/specs/2026-12-19-web-board-design.md Board, Flow map, Drag and drop, Key map
- [x] npm test and npm run e2e pass and core/web/ui/dist is rebuilt
  proof: on a01f5d858: npm test 534/534, npm run e2e 278/278, npm run build leaves dist clean
- [x] List by keyboard and screen reader: the switch is a named group of two buttons with aria-pressed, a lane header is a heading holding a button with aria-expanded, name and count; j, k and the arrows step only over cards on screen, and m never takes the current card of a folded lane
  proof: core/web/ui/src/widgets/board/ui/Board.svelte .fold button and shared/ui/Choice; e2e 'at phone width the lanes list below each other, unfold, and are kept over a reload' (group, pressed, expanded, name Todo 1, Enter, j and m pass folded lanes)
- [x] In List a lane, folded or open, keeps File away, the read-only mark, the same count as in Swipe and its drop target; empty lanes are left out; at 760px and wider nothing changes, also with List stored
  proof: core/web/ui/src/widgets/board/ui/Board.svelte extras snippet and isList; e2e 'at phone width the lanes list below each other, unfold, and are kept over a reload' (File away folded, filled lanes, 1200px) and 'in the list a card dragged onto a folded lane moves there'; read-only mark by code only (same snippet as Swipe)
- [x] A stored value that is broken, or a storage the browser refuses, gives Swipe with every lane folded and no error; two tabs and two repositories do not overwrite each other's open lanes
  proof: widgets/board/model/view.test.ts (broken, refused, two tabs, two projects); e2e 'at phone width the lanes list below each other, unfold, and are kept over a reload' (broken and refused storage)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Model: `git show f632334c1:<path>` for core/web/ui/src/widgets/board/model/view.ts and view.test.ts into the same paths, byte for byte. The project argument is the existing prop `repo` of Board.svelte (the key App passes as live.repo). Do not touch App.svelte or widgets/header.
- [x] widgets/board/ui/Board.svelte, state: new prop `filter: string` (empty when nothing narrows). `const phone = new MediaQuery("max-width: 759px")` from svelte/reactivity; `let kept = $derived(recall(repo))`, assigned in show() and fold(), so a repository switch reads its own lanes (Board is not remounted there); `isList = phone.current && kept.view === "list"`; `folded`, isUnfolded(), show(), fold() as in the original. `lanes = isList ? cols.filter((c) => c.cards.length) : cols`: by cards, not by `thin`, because z widens empty lanes.
- [x] Board.svelte, switch: under `{#if phone.current}`, first element, above Flow: a visible label "Show lanes as" and shared/ui/Choice.svelte (options swipe / list, labelledby that label, onpick show). show() also scrolls the board to 0,0. Flow is drawn only when not isList: the original leaves its lane strip out of List too, and the lane headers name every filled lane.
- [x] Board.svelte, shared cards: move the whole `<ul class="cards">` with its li handlers, transitions and BoardCard into one snippet `cards(c)`. Keep ONE each-block and ONE <section> with data-lane, --lane and the drag handlers over `lanes`; only its inside branches: isList (list header, then cards(c) if unfolded), thin, else the Swipe header and cards(c).
- [x] Board.svelte, list header: <header> with <h2><button aria-expanded> holding Icon down/up, lane icon, title and c.count (min-height 44px); beside that button, never inside it, the read-only mark and File away under the same `canFile`. The two extras are used by both headers, so put them in a small snippet. After folding, `await tick()` and scroll the section into view with block nearest: the header is sticky and the lane may have been folded from far down.
- [x] Board.svelte, CSS: class:list on .board, inside the 759px media query: .lanes as a column of full width, .lane and .lead `flex: none; width: auto` (their flex-basis would become a height), no scroll snap. Tokens and .btn/.seg of this branch only.
- [x] Keyboard: Board.svelte exports `inSight()`: `lanes`, in List only the unfolded ones. pages/board/ui/BoardPage.svelte binds the Board and uses it in key() for moveCursor and in pick() for the cursor.id branch, falling back to cols. Leave visible() and the pruning alone: folding does not unpick, the picked bar still counts those cards. BoardPage passes `filter` as the query plus the needs-me state, since both narrow.
- [x] e2e/move.e2e.ts, a case in its own browser context (390x844, storage of its own, pageerror into `errors`): Swipe first; List shows filled lanes only, folded, no flow map; Enter on a lane button unfolds it (aria-expanded, card seen); File away shows on a folded last lane; reload keeps view and lane; a filter unfolds each lane with a match, one folded there is as left before once the filter is gone; j and m skip a folded lane; no sideways scroll; at 1200px the normal board, back at 390px List; broken storage and refused storage give Swipe.
- [x] Same e2e file: with a mouse at 390px in List, drag a card onto the header of a folded filled lane and check the lane with onDisk().
- [x] Docs, same commit: docs/superpowers/specs/2026-12-19-web-board-design.md, sections Board (switch, List, what is kept and where, filter), Flow map (not drawn in List), Drag and drop (folded lane is a target, an empty one is not there: use Move), Key map (keys step over cards on screen). core/release/notes/N5VFPB.md stays one line; say filled lanes and that a filter unfolds the matches.
- [x] Checks: npm ci, npm test, npm run build in core/web/ui, then go build the binary (dist is embedded) and run the new e2e cases plus the drag, picker and File away ones with --test-name-pattern; the two always-run go tests of the lane payload. Commit dist with the source. The full npm run e2e belongs to the whole-suite run before acceptance, so item 4 stays open until then. When feat/rnhvrk is merged, rebuild dist instead of merging it by hand.

## Progress
- **2026-12-27 11:39 · Kinan** — Why the plan looks like this. No question is open: the original (Board.svelte at f632334c1) decides the switch, empty lanes left out, lanes folded at first, filter folds not kept, no lane strip in List.
Class of fault to watch: code that takes "in cols" for "on screen". List adds folded lanes, so the keyboard cursor and m would reach cards nobody sees; hence inSight(). j and k in the open ticket panel step through the data of the lane, not the screen, and stay as they are.
Inputs named: no tickets or no match (only the page state stands there, the switch stays), a lane with logbook cards only (shown, count 0 as in Swipe), an unknown lane, 500 cards (built only when unfolded), a move by another session into a folded lane (count changes), broken or refused storage, two tabs, two repositories. Lane ids are JSON strings, so special characters are safe. Permissions, CRLF, Windows paths: do not apply, nothing is written on the server.
Limit taken: with a filter that hides the whole last lane, List leaves that lane out and its File away with it; clearing the filter brings it back.
- **2026-12-27 12:37 · Kinan** — Beside the plan: the kind icon is aria-hidden inside the list's lane button (its title would join the button name); folds under a filter are a $derived reset by the filter, not an effect. Full e2e ran here on a01f5d858: 278/278, targeted 46/46. Not checked: Firefox, a real phone or screen reader, the read-only mark in List on screen.
- **2026-12-27 12:39 · Kinan** — critique: nothing to send back. Read the whole diff at 807df6a15 against the plan, f632334c1 and the design spec; view.ts and view.test.ts equal the original byte for byte, a fresh build equals the committed dist, npm test 534/534. The full e2e and the two always-run go tests were not run here.
Tried in Chromium at 390px touch: a lane folded from 900px down comes back into view with the focus on its button; folds under a filter reset with the filter and survive a live refresh, the kept lanes stay as they were; the read-only mark shows in List (open until now); no sideways scroll at 320px; with List stored, 1200px shows the normal board. Lane buttons are 44px high.
Small, left as they are: 1. The switch buttons are 36px high and File away 28px; both come from the shared Choice and .btn.sm, not from this change. 2. After m moves the current card into a folded lane, no card has the focus and the next j starts at the first card on screen.
New screenshots lie beside the older ones: lane button light and dark, sticky header, read-only, no match, 320px, 1200px with List stored.
