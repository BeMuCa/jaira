---
id: 01MAFGC5KVVZA9HBJJRKH9VFBE
title: "Web board: a click outside a picker or search popup does not close it"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "A click outside the search, people, tags, milestones, lane or key map popup of the web board closes it, as Esc does."
context: |-
  In 'jaira web', click Milestones, Tags or the search box at the top: a popup opens. A click beside it does nothing; only Esc, Cancel or the popup's own key closes it.
  Cause: each popup is a native <dialog> opened with showModal(). A browser does not close such a dialog on an outside click unless it carries closedby="any", and none of them does.
  Files: SearchDialog.svelte, TickPicker.svelte (people, tags, milestones), LanePicker.svelte, KeyMap.svelte under core/web/ui/src.
  Support: Chrome 134, Firefox 141, Safari 27.3. Older browsers keep today's behaviour.
  Left out on purpose: MoveDialog and the roadmap's dialog hold typed text or a confirmation, which a stray click would lose.
  Found by Kinan while testing feat/web-board (PR 290) on 2026-12-22.
definition-of-done: "A click outside the search, people, tags, milestones, lane and key map popups closes them, and a click inside does not"
tags:
  - web
blocked-by: []
related: []
commits:
  - 311b9b4f26d08301d15af64aab8dfc6343e253bb
  - e8bb4ea179e95f47c92fdff3d802315dc2a3d0d8
  - 30c85665bdfd7f53b9a8f2e7101507177c59fa9c
  - d9641a9794b4a48abb4fa0a1c55006719f13bc5b
  - 0e23c208e99a7cb4932a067f696c0496298f4cf8
  - cd78f524b710c8a4ef2ef48f3f42e6f030e41ab7
  - d83f00bb4d1e6e7aec5b19addeb649fd7743afd7
created-at: 2026-12-22T18:31:46Z
updated-at: 2026-12-22T21:09:33Z
updated-by: Kinan
claimed-by: DZQ75T-3105454
claimed-at: 2026-12-22T19:02:48Z
outcome-what: "Shared action closeBeside (shared/lib/beside.ts) on the four popups; dist rebuilt; browser tests, now also for the move dialog; release note"
outcome-why: "A modal <dialog> ignores outside clicks, and closedby=\"any\" lets a Firefox tap press the button under it"
outcome-resolves: "A press beside those popups closes them through the same onclose path as Esc and reaches nothing under them; the move dialog and roadmap form stay open"
review-summary: "Delta review from 30c85665: only a test was added, that a click beside the move dialog keeps its text. The change as a whole: the search, tags, people, milestones, lane and key map popups close when you click or tap in the dimmed page beside them. One small helper (core/web/ui/src/shared/lib/beside.ts) closes them on the click, and only when the press also began outside, so a click on the padding or a text selection dragged out keeps them open and a tap in Firefox presses nothing underneath. Closing works like Esc, so unapplied ticks are dropped. The move dialog and the roadmap form stay open."
review-gaps: "none"
test-verdict: "pass: at 0e23c208 on feat/4535vt (cd78f524, contains it), 150 e2e tests in Chromium and Firefox, 495 unit tests, go test core/web and core/release"
hunt-verdict: "pass: bughunt done at 0e23c208, 0 change, 0 pre-existing"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: all four criteria hold in Chromium and Firefox, the missing move dialog test is in, no defects found"
review-round: 3
review-verdict-gaps: "none"
review-check: |-
  1. In the worktree /home/rukawa/orca/workspaces/jaira/h9vfbe run: /tmp/claude-1000/s/677358430457/scratchpad/jaira-new2 web (a binary with this change; if it is gone, go run ./cmd/jaira web needs Go). The board opens in the browser.
  2. Press t, tick a tag, then click the dimmed page beside the popup. The popup closes and the board is not filtered.
  3. Press t again and click the empty edge inside the popup. It stays open. Press Esc.
  4. Repeat the click beside with Ctrl+K (search), u (people), ? (key map), the Milestones button, and m on a focused card (lane picker). Each one closes.
  5. Press Ctrl+K, type a word, and drag a text selection from the field out into the dimmed page. The search stays open.
  6. Focus a card in todo, press m and pick Done. A dialog lists what is missing. Type into a field and click beside it. The dialog stays and keeps your text.
  7. On the Roadmap page edit a milestone, type a goal and click beside the form. The form stays and keeps your text.
  8. On a touchscreen, in Firefox if you can, open the search and tap beside it, right over the Theme button. The search closes and the theme does not change.
---

# Web board: a click outside a picker or search popup does not close it

## Definition of Done

- [x] A click outside the search, people, tags, milestones, lane and key map popups closes them, and a click inside does not
  proof: e2e/move.e2e.ts "a click beside a popup that holds nothing typed closes it, a click inside does not", Chromium and Firefox
- [x] An outside click on a picker leaves the filter as it was, like Esc
  proof: same test: a tag ticked, then a click beside; the address holds no tag: filter
- [x] The move dialog and the roadmap dialog still stay open on an outside click
  proof: e2e "a click beside the roadmap form keeps it and what was typed" and "a retried note the server rejects keeps its field and text" (move dialog)
- [x] A tap beside a popup closes it and presses nothing under it, in Firefox and Chromium
  proof: e2e "a tap beside a popup closes it and presses nothing under it"; fails in Firefox with closedby="any"

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 18:41 · Kinan** — closedby="any" instead of an own click handler: a click on the dialog's padding also has the dialog as target, so a handler needs geometry and drag cases the browser already covers. The e2e popup test must stand before the roadmap tests, which leave the page on another repo.
- **2026-12-22 18:50 · Kinan** — bughunt: change: blocker: core/web/ui/src/features/global-search/ui/SearchDialog.svelte:65 - class: in Firefox with touch input, a tap beside a closedby="any" dialog closes it and also presses whatever lies under the finger; same attribute in features/filter-board/ui/TickPicker.svelte:43, features/move-ticket/ui/LanePicker.svelte:32, widgets/key-map/ui/KeyMap.svelte:12. Cause: the dialog closes on pointerup, and Firefox sends mousedown/mouseup/click after touchend to the page that is no longer inert. Example: ticket panel open, search open, tap beside it over "Claim": the search closes and the ticket file on disk is written (updated_at changed, Claim button gone). Over the theme button the theme switches, 3 of 3. With closedby removed from the live dialog the same tap writes nothing. Not affected: Firefox with a mouse, Chromium with mouse or touch. Limit: seen in Playwright Firefox 159 with synthesized touch, not on a real touchscreen. The new e2e test clicks with the mouse only, so it cannot see this. ran: node /tmp/claude-1000/s/677358430457/scratchpad/hunt/h4.mjs (Claim) and h2.mjs (theme)
- **2026-12-22 18:50 · Kinan** — hunt report: 1 finding, 1 change (blocker), 0 pre-existing, noted on H9VFBE | read whole: the four dialog components, App.svelte, BoardPage.svelte, MoveDialog.svelte, shared/lib/keys.ts; e2e/move.e2e.ts only its diff and its setup/helpers | not checked: Safari, a real touchscreen, the generated dist bundle, the full e2e suite. LanePicker and TickPicker were not tapped through in Firefox touch over a live button; they are listed because they carry the same attribute
- **2026-12-22 18:50 · Kinan** — bughunt: done at 311b9b4f - 1 findings (1 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/H9VFBE.md core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/filter-board/ui/TickPicker.svelte core/web/ui/src/features/global-search/ui/SearchDialog.svelte core/web/ui/src/features/move-ticket/ui/LanePicker.svelte core/web/ui/src/widgets/key-map/ui/KeyMap.svelte
- **2026-12-22 18:51 · Kinan** — closedby="any" is out: Firefox hands the tap on to the button under it (Mozilla bug 2022750). src/shared/lib/beside.ts closes on click, the last event of a tap; works in every browser.
- **2026-12-22 18:58 · Kinan** — hunt report: round 2, 0 findings; the round 1 blocker is gone at 30c85665: a tap beside search and lane picker over Claim writes nothing to disk, a tap beside all five popups over the theme button switches nothing, in Playwright Firefox and Chromium | read whole: shared/lib/beside.ts; read as a diff since 311b9b4f: the four dialog components, e2e/move.e2e.ts, the release note. Also ran, both browsers: padding clicks, drags in and out, right and middle click, Space and Enter in the dialogs, Esc | not checked: Safari, a real touchscreen, the generated dist bundle, the full e2e suite. The new tap test guards the Firefox fault only when run with JAIRA_E2E_BROWSER=firefox, since Chromium never had it. Scripts: /tmp/claude-1000/s/677358430457/scratchpad/hunt/r2.mjs and r2claim.mjs
- **2026-12-22 18:58 · Kinan** — bughunt: done at 30c85665 - 0 findings (0 change, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/H9VFBE.md core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/filter-board/ui/TickPicker.svelte core/web/ui/src/features/global-search/ui/SearchDialog.svelte core/web/ui/src/features/move-ticket/ui/LanePicker.svelte core/web/ui/src/shared/lib/beside.ts core/web/ui/src/widgets/key-map/ui/KeyMap.svelte
- **2026-12-22 19:03 · Kinan** — review: done at 30c85665
- **2026-12-22 19:03 · Kinan** — review: fix-now: core/web/ui/e2e/move.e2e.ts - no test that the move dialog stays open on a click beside it (DoD 3). Behaviour is right in Chromium and Firefox. In 'a retried note the server rejects keeps its field and text', call beside() after note.fill(bad) and assert the note still holds the text.
- **2026-12-22 19:09 · Kinan** — review: done at 0e23c208
- **2026-12-22 19:11 · Kinan** — hunt report: round 3, 0 findings | read as a diff since e8bb4ea1: core/web/ui/e2e/move.e2e.ts, the only file changed outside .jaira, with beside() and the Retry loop it relies on (MoveDialog, model/move.svelte.ts) | the test 'a retried note the server rejects keeps its field and text' passes in Chromium and Firefox; a scratch copy that makes the move dialog close on a click beside it fails in both, so the new lines do guard this. Not checked: the full e2e suite, Safari, a real touchscreen
- **2026-12-22 19:11 · Kinan** — bughunt: done at 0e23c208 - 0 findings (0 change, 0 pre-existing) in 1 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/H9VFBE.md core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/filter-board/ui/TickPicker.svelte core/web/ui/src/features/global-search/ui/SearchDialog.svelte core/web/ui/src/features/move-ticket/ui/LanePicker.svelte core/web/ui/src/shared/lib/beside.ts core/web/ui/src/widgets/key-map/ui/KeyMap.svelte
- **2026-12-22 20:32 · Kinan** — accepted by Kinan on 2026-12-22 in the session ('move them to done'); the agent carried out the move with --force on that instruction
