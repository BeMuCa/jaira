---
id: 01MATCED22FXSK18M9DBDCV69T
title: "Web board: List view of the lanes on a phone"
status: done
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
commits:
  - 807df6a15d898621e0adaaab030456b9bd02a77c
  - f1d07f7d6b1b401ab1a2041010dcbede6f9313fc
  - b4a88b50a6340ca80f09aa57e600b6f468988fb8
  - 685a8b598aadf953a3b12b1d061834ec2c50cccf
created-at: 2026-12-26T23:54:43Z
updated-at: 2026-12-27T13:38:01Z
updated-by: Kinan
claimed-by: DZQ75T-243028
claimed-at: 2026-12-27T13:24:52Z
outcome-what: "Swipe / List switch for the lanes below 760px; List shows filled lanes below each other, unfoldable, kept per browser and repository; keys step over cards on screen only"
outcome-why: "the web-board merge dropped upstream's N5VFPB switch; 14 lanes are slow to swipe"
outcome-resolves: "all seven items: switch and list in Board.svelte, kept state via view.ts, inSight() for keys and m, e2e at 390px, spec and release note N5VFPB, dist rebuilt; npm test 534/534, e2e 278/278"
review-summary: "On a window narrower than 760px the board now has a \"Show lanes as: Swipe / List\" switch above the lanes. Swipe is the board as it was. List drops the flow map and puts every lane that holds a card below the other, folded; a tap on the lane name unfolds its cards, and File away and the read-only mark stay on the lane header. While a filter or \"needs me\" is on, every lane with a match is open, and what is folded then is forgotten when the filter changes. The browser remembers the view for all repositories and the open lanes per repository; a tap writes only its own lane, so two tabs do not undo each other. The keys j, k, the arrows and m now skip cards in folded lanes. Wide windows draw the same board as before from the same card code, moved into a shared snippet. The merge of feat/web-board fits: its create buttons, its \"just created\" ticket and this switch work side by side."
review-gaps: |-
  note: edge: BoardPage.svelte:52-58 and Board.svelte:49-59 - cards hidden from sight stay picked: folding a lane, or going from Swipe to List, does not unpick its cards, so m or a drag still moves them (needs Ctrl or Shift click in a narrow window; the bar keeps showing the count). Fix: unpick what is folded, or decide to keep it and say so in the spec
  note: limit: Board.svelte:39 - when a filter hides every card of the last lane, List leaves that lane out and File away with it; clearing the filter brings both back (the plan takes this on purpose)
  note: limit: in List without a filter a ticket just created goes into the folded Backlog lane; after its panel is closed only the count shows it
test-verdict: "pass: on b4a88b50a npm test 538/538, e2e 286/286, dist = fresh build, go vet clean, go test ./... 47 ok, only the 2 known TestReap*SSHAlias fail (also alone); DoD 1-7 verified; 390px touch by hand in Chromium and Firefox ok; change writes only localStorage, two tabs and two repos keep both; broken/refused storage give Swipe (e2e); not checked: finger drag, real phone, screen reader"
hunt-verdict: "pass: bughunt done at b4a88b50a, 2 change (both edges, no blocker: folded lane keeps picked cards picked; File away gone under a filter hiding the last lane, already settled), 0 pre-existing"
review-verdict: "accept: all seven definition-of-done items hold in the code and in a browser at 390px; no blocker, one edge about picked cards in folded lanes"
review-round: 1
review-verdict-gaps: |-
  note: edge: BoardPage.svelte:52-58 and Board.svelte:49-59 - cards hidden from sight stay picked: folding a lane, or going from Swipe to List, does not unpick its cards, so m or a drag still moves them (needs Ctrl or Shift click in a narrow window; the bar keeps showing the count). Fix: unpick what is folded, or decide to keep it and say so in the spec
  note: limit: Board.svelte:39 - when a filter hides every card of the last lane, List leaves that lane out and File away with it; clearing the filter brings both back (the plan takes this on purpose)
  note: limit: in List without a filter a ticket just created goes into the folded Backlog lane; after its panel is closed only the count shows it
review-check: |-
  1. In a terminal: cd ~/orca/workspaces/jaira/.worktrees/web-board-DCV69T && docker run --rm --init -u $(id -u):$(id -g) -v "$HOME:$HOME" -v /tmp:/tmp -e HOME="$HOME/.cache/jaira-go-home" -e GOFLAGS=-buildvcs=false -w "$PWD" golang:1.27 go build -o /tmp/jaira-dcv69t ./cmd/jaira && /tmp/jaira-dcv69t web --port 4791 --no-open - after the build it prints "jaira web: http://127.0.0.1:4791/". Your own board on port 4747 is not touched; Ctrl-C stops this one.
  2. Open http://127.0.0.1:4791/ in Chrome, press F12, then Ctrl+Shift+M, and set the width to 390 - above the lanes stands "Show lanes as" with Swipe chosen, and the lanes lie side by side as before.
  3. Press List - the row of lane marks goes away and the lanes stand below each other, all folded, each with its name and its number of tickets; lanes without cards, such as Todo when it is empty, are not there; Done shows File away (do not press it, it files real tickets).
  4. Press the lane name Human Review, then reload the page - its cards show below the name, and after the reload List is still chosen and Human Review is still open, the other lanes folded.
  5. Type phone into the filter field - only lanes with a match are left, all open; press Human Review to fold it, then empty the field - all filled lanes are back and Human Review is open again, as you left it in step 4.
  6. Set the width to 1200, then back to 390 - at 1200 the switch is gone and the normal board shows every lane side by side; at 390 List is back with Human Review open.
given-back: 0 before round 1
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
  proof: on b4a88b50a: npm test 538/538, npm run e2e 286/286, npm run build leaves core/web/ui/dist clean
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
- **2026-12-27 12:43 · Kinan** — optimize: merged feat/web-board (1b507ce0d, with RNHVRK) as b4a88b50a. Only dist/index.html conflicted; dist is rebuilt from the merged source. BoardPage.svelte, move.e2e.ts and the design spec merged cleanly, both sides kept.
Ran on b4a88b50a: npm test 538/538; a fresh build equals the committed dist; 24 of 24 e2e cases in Chromium (switch, create buttons, File away, empty board, phone width). Item 4's proof names the state before the merge: the full e2e and the Go suite have not run on the merge.
Tried on a throwaway board at 390px and 320px: the header's create button and the switch do not overlap, no sideways scroll. A ticket made under a filter that does not match it shows in the unfolded lane.
Limit, left as it is: in List without a filter a new ticket opens in the panel; after closing it, it lies in the Backlog lane, which stays folded and only counts one more.
- **2026-12-27 12:47 · Kinan** — bughunt: change: core/web/ui/src/pages/board/ui/BoardPage.svelte:52-58,64-69 and widgets/board/ui/Board.svelte:40-48 - class: folding hides cards but does not unpick them, so picked cards stay actionable while off screen (also on Swipe to List, which folds lanes, and a drag of a picked card carries the hidden ones); example: in List Ctrl+click a Todo card, fold Todo, press m: the picker opens for the unseen card, bar still says '1 picked'; not a blocker (needs a modifier key in a window under 760px; the count stays visible); ran: scratch e2e in zz copy of move.e2e.ts (removed), picker count 1 after fold
- **2026-12-27 12:47 · Kinan** — bughunt: change: core/web/ui/src/widgets/board/ui/Board.svelte:39,181,187 - class: what hangs on a lane is lost when List leaves out a lane with no cards on screen, here File away on the terminal lane under a filter or needs-me; example: todo and done ticket, filter matching only the todo one: List shows lanes [todo] and no File away button, Swipe keeps it on the thin done strip; not a blocker (clearing the filter brings it back); ran: scratch e2e (List File away count 0, Swipe 1)
- **2026-12-27 12:47 · Kinan** — hunt report: 2 findings, both change, neither a blocker, as notes on DCV69T | read whole: Board.svelte, BoardPage.svelte, view.ts, view.test.ts, release note N5VFPB; move.e2e.ts only harness and the new tests, the design spec only its diff; dist not read, rebuilt and identical to the committed one | checked: npm test 538/538, the two list e2e tests pass in chromium; not checked: firefox, real touch device, screen reader, the rest of the e2e suite
- **2026-12-27 12:47 · Kinan** — bughunt: done at b4a88b50a - 2 findings (2 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/N5VFPB.md core/web/ui/dist/assets/index-CwPH_xm-.css core/web/ui/dist/assets/index-D4yGNJfp.js core/web/ui/dist/assets/index-DBfIzZtl.css core/web/ui/dist/assets/index-DhAQzi25.js core/web/ui/dist/assets/index-DtoafkLg.js core/web/ui/dist/assets/index-cauLF_xl.css core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/board/ui/BoardPage.svelte core/web/ui/src/widgets/board/model/view.test.ts core/web/ui/src/widgets/board/model/view.ts core/web/ui/src/widgets/board/ui/Board.svelte docs/superpowers/specs/2026-12-19-web-board-design.md
- **2026-12-27 13:24 · Kinan** — testing: note: on b4a88b50a: go vet clean; go test ./... -timeout 60m: 47 packages ok, core/role FAIL only on TestReapLooksUpAnSSHAlias and TestReapTellsGlabTheProjectBehindAnSSHAlias; both fail alone too (known, container, not this ticket). Hand run at 390px touch, Chromium and Playwright Firefox, two repositories: switch, unfold, reload, filter, mouse drag onto a folded lane, move from the panel, File away, create button, own open lanes per repository, second tab, back to Swipe: all as demanded. Not checked: drag by finger (a CDP long press moved nothing in emulation), a real phone, a screen reader. Both bughunt findings are edges, neither a blocker.
- **2026-12-27 13:27 · Kinan** — review: ran at 390px on this repository's own board in Chromium, with step 1 of review-check verbatim: switch, unfold, reload, filter, needs me by h, fold under a filter, 1200px and back; no page error, no write sent. Not checked: the test suites again (testing's numbers taken), Firefox, a real phone, a screen reader, a drag by finger.
- **2026-12-27 13:27 · Kinan** — review: done at b4a88b50a
- **2026-12-27 13:37 · Kinan** — Kinan accepted this on 2026-12-27 in the session; the agent only carried out the move.
