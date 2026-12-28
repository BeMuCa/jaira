---
id: 01MAX7H0ACS7AJ7BZSHQBT6ECP
title: "jaira web: changing an assignee always fails since boards can be chosen"
status: done
ready: true
creator: alex
goal: "The assignee of a ticket can be changed in 'jaira web' again, on the computer and on an unlocked device."
context: |-
  Open a ticket under Board in 'jaira web': the Assignee field shows an error instead of the list of people.
  Cause: core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte calls fetchForm() without its argument, so it asks GET /api/form?board=undefined and gets 400: no such board "undefined".
  Since R20N86 (0d2798b25) fetchForm(board) in features/write-ticket/api/write.ts wants a board. Found and checked with curl on 2026-12-28 while working 3RYR2E; not fixed there.
  npm run build does not type-check, which is why nothing noticed; 'npx tsc --noEmit -p .' also reads mod/ and is full of other errors.
definition-of-done: "Opening a ticket in 'jaira web' lists the people and changing the assignee writes it, seen in a browser on the computer"
tags:
  - web
blocked-by: []
related: []
commits:
  - 0deba54638085599c8dc24dced037ef3caeb29b9
  - 5ab5adfa51030807cb0b0dd012da8442aab215df
  - 9d6039e8568456abcd3c68e35e865edd25e2d581
created-at: 2026-12-28T02:26:29Z
updated-at: 2026-12-28T02:51:18Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-3696932
claimed-at: 2026-12-28T02:28:47Z
outcome-what: AssigneeSelect asks GET /api/form for board default instead of undefined; npm run check (svelte-check over src) added and run in CI; Lane type exported; dist rebuilt; release note
outcome-why: "since R20N86 fetchForm needs a board and this caller gave none, so the field showed an error; the build reads no types, so nothing noticed"
outcome-resolves: "DoD 1: seen in a browser on two boards; DoD 2: the check exits 1 on the old call; DoD 3: note written. Checked: error paths (check fails when svelte-check does not finish), unusual input (second board), permissions (locked device reads without error), concurrency: nothing new"
executed-by: opus-5-6 medium
review-summary: "The Assignee field in 'jaira web' now asks the server for the names of board 'default' instead of 'undefined'. The server answers with the same people for every board, and 'default' always exists, so the list loads on any board and the choice is written. A new 'npm run check' (svelte-check through check.mjs) type-checks the page and runs in CI; it leaves out errors inside core/mod. The Lane type is exported, vite.config.ts left the tsconfig, the page is rebuilt and a release note is added. Reviewed by running it: in headless Chromium on a scratch project a pick was saved on the default board and on a second board; the old call makes the check exit 1; 176 page tests pass; a fresh build equals the committed one."
review-gaps: |-
  note: limit: the write from an unlocked device was not tried, because registering a device needs a person; it uses the same field and the same request for the names
  note: limit: npm run check does not judge core/mod, vite.config.ts or the *.test.ts files
  note: elsewhere: core/mod/builtin/jaira-cockpit/hooks/texts.ts:328 defines a key a second time in the same object, so the earlier text is never used; there before this change
test-verdict: "pass: at 5ab5adfa5 from a clean copy: npm ci, check, npm test (176), build all exit 0, dist identical to the committed one; go test core/web, core/release, wintrap, the core/role check and internal/cli -run 'Web|Assign' exit 0. DoD 1-3 verified: headless Chromium lists the people and saves, on two boards; the check exits 1 on fetchForm() and on fetchForm(undefined), and 1 when svelte-check is missing. Two tabs writing at once: one saved, the other told 'belongs to Ada since you opened it'. Not tested: the write from an unlocked device (registering one is refused to agents). whole suite: not run yet"
hunt-verdict: "pass: bughunt done at 5ab5adfa5, 0 change, 0 pre-existing"
review-verdict: "accept: all three criteria hold, the pick was saved in a browser on two boards and the check turns red on the old call; no defects found in the change. Open: the whole suite has not run yet"
review-round: 1
review-verdict-gaps: |-
  note: limit: the write from an unlocked device was not tried, because registering a device needs a person; it uses the same field and the same request for the names
  note: limit: npm run check does not judge core/mod, vite.config.ts or the *.test.ts files
  note: elsewhere: core/mod/builtin/jaira-cockpit/hooks/texts.ts:328 defines a key a second time in the same object, so the earlier text is never used; there before this change
review-check: "1. cd ~/projects/.worktrees/jaira-bt6ecp && go run ./cmd/jaira web  2. choose Board, then the tab 'All tickets': the open tickets stand in their lanes  3. click a ticket: the field Assignee is a list of names, with no 'no such board' error  4. pick another name (this changes the real ticket): 'Saved.' appears below the field  5. close the ticket and open it again: the new name is still there  6. pick the old name again: 'Saved.' appears"
given-back: 0 before round 1
---

# jaira web: changing an assignee always fails since boards can be chosen

## Definition of Done

- [x] Opening a ticket in 'jaira web' lists the people and changing the assignee writes it, seen in a browser on the computer
  proof: AssigneeSelect.svelte:34; headless Chromium against 'jaira web' on a scratch project, 2026-12-28: form?board=default 200, list nobody/Ada/Linus, 'Saved.' and the ticket file changed, on the default board and on a second one
- [x] A test or check turns red when a page asks for board=undefined
  proof: core/web/ui/check.mjs, run by ci.yaml web-dist: with the old call it exits 1 with 'AssigneeSelect.svelte 33:20 Expected 1 arguments, but got 0', now 0
- [x] core/release/notes/<ticket>.md
  proof: core/release/notes/BT6ECP.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] fetchForm in AssigneeSelect asks for the board 'default'
- [x] npm run check: svelte-check over src, run in CI; must report the old call
- [x] release note, dist rebuilt
- [x] try it in a browser against a scratch project, on the computer

## Progress
- **2026-12-28 02:28 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 02:36 · alex** — Why 'default' and not the ticket's board or '': the field reads only the people, which are the same on every board; '' goes through the ticket template and a ticket's own board may be gone, both can answer 400. svelte-check cannot leave imported files out, and core/mod has 9 type errors of its own under this tsconfig (one real-looking: texts.ts:328 has a key twice), so check.mjs drops what it finds there. vite.config.ts left the tsconfig: it needs @types/node.
- **2026-12-28 02:36 · alex** — Not tested: the write from an unlocked device. 'jaira web device add' refuses an agent's shell on purpose, so no device was registered. Seen: the locked page through --allow-host gets the form (200) and shows no error. The device uses the same component and the same call.
- **2026-12-28 02:36 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 02:36 · alex** — worked: critique on critique opus-5-6 medium (by jaira move)
- **2026-12-28 02:38 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 02:38 · alex** — waiting: bug hunt (subagent) since 02:38
- **2026-12-28 02:42 · alex** — hunt report: 0 findings; ran: npm run check (exit 0; exit 1 with fetchForm(), with fetchForm(undefined), with a syntax error, and without svelte-check on the PATH), npm test (0 failed), a fresh build equals the committed dist | read whole: features/write-ticket (its two *.test.ts were run, not read), entities/lane, check.mjs, package.json, tsconfig.json, vite.config.ts, core/web/write.go, internal/cli/web_write.go; ci.yaml up to the web-dist and cockpit jobs; package-lock.json as a diff; dist by rebuilding | not checked: the write from an unlocked device, and nothing was clicked in a browser in this hunt; the hunter had seen the ticket's text and notes before the role's rule against it was loaded, so these eyes were not fully fresh
- **2026-12-28 02:42 · alex** — bughunt: done at 5ab5adfa5 - 0 findings (0 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: .github/workflows/ci.yaml core/release/notes/BT6ECP.md core/web/ui/check.mjs core/web/ui/dist/assets/index-CcMf482b.js core/web/ui/dist/index.html core/web/ui/package-lock.json core/web/ui/package.json core/web/ui/src/entities/lane/index.ts core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte core/web/ui/tsconfig.json
- **2026-12-28 02:42 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 02:42 · alex** — waiting: review (fresh agent) since 02:42
- **2026-12-28 02:48 · alex** — review: done at 5ab5adfa5
- **2026-12-28 02:48 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 02:49 · alex** — report: 'jaira web' lists the people and saves the assignee again; new type check of the page in CI | signoff, context 132k of 1000k, cache warm 60 min after the last answer | a person tries it in the browser: https://claude.ai/artifact/V2guWjvKWUjYSnXw1QWjso ; whole suite: not run yet; branch pushed to origin, no pull request
- **2026-12-28 02:50 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
