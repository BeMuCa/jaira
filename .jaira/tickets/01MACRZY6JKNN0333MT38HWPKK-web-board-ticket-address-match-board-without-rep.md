---
id: 01MACRZY6JKNN0333MT38HWPKK
title: "Web board: ticket address match, board without repo, keys while panel focused"
status: testing
ready: true
creator: Kinan
goal: "Fix the three small web board edges review left on 2T196J, each with a test"
context: |-
  2T196J (web board view) was accepted on 2026-12-21 with three edge notes left for a follow-up.
  1. core/web/ui/src/app/App.svelte:43 same() matches only the exact id or exact handle. The server resolves lowercase handles and unique id parts (core/ticket/store.go:1570). So #/<repo>/board?ticket=2t196j opens the panel but highlights no card.
  2. core/web/ui/src/shared/lib/live.ts:82: #/?board=ops (a board but no repository) drops the board with no notice. live.test.ts:368 asserts that silence today.
  3. core/web/ui/src/pages/board/ui/BoardPage.svelte binds z/c/b on window, so they also fire while the ticket panel (an <aside>, not role=dialog) has focus. Harmless today; it clashes once the panel gets the TUI drawer key b (open the blocker).
  MF8HD1 (detail panel) touches the same files; start this after MF8HD1 lands.
definition-of-done: "?ticket= with a lowercase handle or a unique id prefix highlights the card, matched as the server resolves it, with a test"
tags:
  - web
blocked-by: []
related: []
follows: 01MA7AB0N5P69YHSDPQV2T196J
commits: []
created-at: 2026-12-21T17:04:39Z
updated-at: 2026-12-22T07:43:34Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-3770686
claimed-at: 2026-12-22T07:25:48Z
outcome-what: "isOpen() highlights the card the panel's answer names; an address with a board but no repository keeps the board; boardKey() leaves all but m to the ticket panel (data-ticket-panel); unit and browser tests, release note, dist rebuilt"
outcome-why: Three web board edges left by review on 2T196J
outcome-resolves: "DoD 1-5 covered by unit and e2e tests. Checked: unusual input (lowercase, prefix, ambiguous, unknown, stale panel answer), errors (unknown board falls to the existing 404 notice), no new concurrency or permissions. npm test 448/448, e2e Chromium 55/55 and Firefox 55/55, go vet and go test ./core/web/... ok"
review-summary: none
review-gaps: "left, not worth a round of its own: core/web/ui/src/shared/lib/neighbour.ts:10 '|| t.handle === open' and core/web/ui/src/app/App.svelte:101 '?? route.ticket' no longer have an effect, because step() now passes the found ticket's id; when no ticket is found, no list holds it either. If App.svelte is opened again: call neighbour() only with ticket.id, drop the handle match and its test at neighbour.test.ts:18"
---

# Web board: ticket address match, board without repo, keys while panel focused

## Definition of Done

- [x] ?ticket= with a lowercase handle or a unique id prefix highlights the card, matched as the server resolves it, with a test
  proof: handle.test.ts 'a lowercase handle or an id prefix opens the card the panel was answered with'; e2e 'a lowercase handle or an id prefix in the address highlights the card...'
- [x] #/?board=<name> without a repository keeps the board choice or shows a notice, never drops it silently; live.test.ts updated
  proof: live.test.ts 'a board without a repository opens that board of the first repo', '...that the first repo lacks is named in the notice'
- [x] z/c/b do nothing while focus is inside the ticket panel, with a test
  proof: keys.test.ts 'z, c and b are quiet with focus inside the ticket panel...'; e2e 'z and c are quiet with focus in the panel...'
- [x] an ambiguous or unknown ?ticket= highlights no card; j and k step from the ticket a lowercase handle or id prefix opened
  proof: handle.test.ts 'an ambiguous or unknown address... opens no card'; e2e 'a lowercase handle or an id prefix...' (j steps on, '01' highlights none)
- [x] z and c still work with the panel open while focus is on the board, and m still moves the open ticket with focus inside the panel
  proof: e2e 'z and c are quiet with focus in the panel, and work from the board beside it', 'the wide panel covers the board, yet m ... work over it'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] address match: pure helper isOpen(x, ref, panel) in core/web/ui/src/entities/ticket/model/handle.ts, exported from entities/ticket/index.ts: true for the exact id or handle as today, or when panel.id === ref and panel.ticket.id === x.id. Tests in handle.test.ts: exact, lowercase handle, prefix, ambiguous (panel.ticket null), panel still on another ref
- [x] core/web/ui/src/app/App.svelte: same() calls isOpen with route.ticket and panel; step() passes ticket?.id ?? route.ticket to neighbour() and compares next with it
- [x] board without a repo, core/web/ui/src/shared/lib/live.ts reconcile(): keep wantBoard when wantRepo is ''. correctionNotice(): drop the silent first line; the repository line only when want.repo is not ''
- [x] live.test.ts: #/?board=ops opens board ops of the first repo; if that repo lacks it the 404 fallback gives the notice 'The board "ops" does not exist'; the assert that expects '' for {repo '', board 'ops'} now expects that notice, the one for {repo '', board ''} stays ''
- [x] keys: PanelSlot.svelte's <aside> gets data-ticket-panel; boardKey() in core/web/ui/src/shared/lib/keys.ts returns null for a target inside it, except for m; correct the KEYS comment on z, c and m. keys.test.ts: z, c, b null inside the panel, m still 'move', z, c, b work outside
- [x] browser tests in core/web/ui/e2e/move.e2e.ts: ?ticket=<lowercase handle> and ?ticket=<id without its last character> give that card the class selected and j steps on; with a panel button focused z and c change nothing on the board, with a card focused they do
- [x] write core/release/notes/8HWPKK.md, one line starting '- ' per change (address match, board without repo, z and c in the panel)
- [x] in core/web/ui: npm test, npm run build, then build jaira with that dist and run JAIRA_BIN=<binary> npm run e2e; commit src, core/web/ui/dist, the note and the ticket file together as fix(8HWPKK)

## Progress
- **2026-12-22 07:25 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead); one worktree feat/1ke1pc for 1KE1PC, 7QZGSR, 8HWPKK
- **2026-12-22 07:30 · Kinan** — The line numbers in the context are old. State today:
1. App.svelte same() is still exact only: missing.
2. live.ts reconcile() and correctionNotice() still drop the board silently: missing.
3. Half met. YWGZM3 and 8BKBNK made BoardPage.svelte key() return while a ticket is open, so b (now the panel's first blocker) and all other board keys are quiet. Only z, c and m run before that return. m is meant to: the e2e test 'the wide panel covers the board, yet m ...' needs it. So only z and c are left.
Address match: the panel's read already goes through store.go resolve(), and its answer carries the full id. The page reuses that id and rebuilds no match rule. The highlight therefore comes with the panel's answer, not before it. Rejected: rewriting the address to the full id; it would clear and reload the panel each time.
Board without a repo: keep the choice rather than only show a notice; an unknown board falls into the existing 404 fallback, which has its notice.
Focus is meant literally: a click on plain text in the panel leaves focus on the page body, and z and c work then.
Merge: feat/cf12t1 also changes the UI, so core/web/ui/dist will conflict; rebuild it with npm run build, do not merge it by hand. No file of cf12t1 or tq4yrm is touched otherwise.
- **2026-12-22 07:43 · Kinan** — critique: no finding. The address match reuses the panel's answer instead of a second match rule, the board without a repository falls into the existing 404 notice. The filter lost by such an address is older and already filed as 9Z37Y5.
- **2026-12-22 07:43 · Kinan** — optimize: no code changed. left, not worth a round of its own: core/web/ui/src/shared/lib/neighbour.ts:10 '|| t.handle === open' and core/web/ui/src/app/App.svelte:101 '?? route.ticket' no longer have an effect, because step() now passes the found ticket's id; when no ticket is found, no list holds it either. If App.svelte is opened again: call neighbour() only with ticket.id, drop the handle match and its test at neighbour.test.ts:18
