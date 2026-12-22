---
id: 01MACRZY6JKNN0333MT38HWPKK
title: "Web board: ticket address match, board without repo, keys while panel focused"
status: done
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
commits:
  - 99e1223d911ecb81a3c3b52a45b0b887795429a4
  - ec8db0638cf9a78097854048f26cc17f9b77fa09
  - 760c800691d7eb9a84d33bc7b0699ff7485f0a6a
  - 84beab9ca9334f38802cfe3ebeaac3bf44ea31d7
created-at: 2026-12-21T17:04:39Z
updated-at: 2026-12-22T14:23:53Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-515273
claimed-at: 2026-12-22T07:57:21Z
outcome-what: "isOpen() highlights the card the panel's answer names; an address with a board but no repository keeps the board; boardKey() leaves all but m to the ticket panel (data-ticket-panel); unit and browser tests, release note, dist rebuilt"
outcome-why: Three web board edges left by review on 2T196J
outcome-resolves: "DoD 1-5 covered by unit and e2e tests. Checked: unusual input (lowercase, prefix, ambiguous, unknown, stale panel answer), errors (unknown board falls to the existing 404 notice), no new concurrency or permissions. npm test 448/448, e2e Chromium 55/55 and Firefox 55/55, go vet and go test ./core/web/... ok"
review-summary: "Three small changes. First, a card counts as open when the address names its exact id or handle, or when the server's answer for that very address is this ticket; so a lowercase handle or a unique id prefix highlights the card, and j and k step on from it. An ambiguous or unknown address gets no ticket from the server and highlights nothing. Second, an address with a board but no repository opens that board of the first repository; if it has no such board, the page shows the default board and says so. Third, with the focus inside the ticket panel the board keeps only the m key; z, c and b no longer reach it. Checked on ec8db063: npm test 449/449, a fresh build equals the committed core/web/ui/dist. In Chromium #/?board=ops opened ops, #/?board=nope showed the notice, and a lowercase handle selected its card, with no page error."
review-gaps: |-
  note: limit: core/web/ui/src/shared/lib/keys.ts:86 goes by keyboard focus; a click on plain text in the ticket panel leaves the focus on the page, and z and c then still change the board; the ticket says focus is meant literally
  note: limit: core/web/ui/src/shared/lib/neighbour.ts:10 "|| t.handle === open" and core/web/ui/src/app/App.svelte:101 "?? route.ticket" no longer have an effect; the optimize lane left them on purpose, they do no harm
  note: elsewhere: core/web/ui/src/shared/lib/route.ts:79 an address without a repository still loses its filter (q) and needs-me, there before this change; filed as 9Z37Y5
test-verdict: "pass: gates at ec8db063: go vet and go test -race -count=1 ./... RC=0, npm test 449/449, build ok with dist unchanged, e2e Chromium 55/55 and Firefox 55/55; DoD 1-5 verified in handle.test.ts, keys.test.ts, live.test.ts, move.e2e.ts; scratch page in both browsers: lowercase handle and id prefix highlight and j/k step, ambiguous and unknown highlight nothing, #/?board=two kept, unknown board noticed, z/c/b quiet in the panel, m moves, z/c work from the board; change writes nothing, so no two-writer run"
hunt-verdict: "pass: bughunt done at ec8db063, 0 change, 1 pre-existing (filter lost on an address without a repo, already filed as 9Z37Y5)"
review-verdict: "accept: all five definition-of-done items hold in the code, no defect found in the change; the lost filter is older and filed as 9Z37Y5"
review-round: 1
review-check: |-
  1. Open the web board and click a card. Its address ends in ?ticket=<long id>. Replace that id with the six-character handle in lowercase, for example ?ticket=2t196j, and press Enter: the panel opens and the card on the board is highlighted
  2. Press j: the next card of the same lane is highlighted and opens
  3. Change the address to ?ticket=01 and press Enter: no card is highlighted
  4. Change everything after the port to /#/?board=nope and press Enter: the default board opens with the line: The board "nope" does not exist; showing the default board.
  5. If your first repository has a second board, use its name instead of nope: that board opens, without such a line
  6. Open a card, press Tab until the focus ring is on a button inside the panel, press z and then c: nothing changes on the board
  7. Press m: the "Move to lane" dialog opens for this ticket. Press Esc
  8. Click the open card on the board and press z: the empty lanes get wide; z again makes them narrow
review-verdict-gaps: |-
  note: limit: core/web/ui/src/shared/lib/keys.ts:86 goes by keyboard focus; a click on plain text in the ticket panel leaves the focus on the page, and z and c then still change the board; the ticket says focus is meant literally
  note: limit: core/web/ui/src/shared/lib/neighbour.ts:10 "|| t.handle === open" and core/web/ui/src/app/App.svelte:101 "?? route.ticket" no longer have an effect; the optimize lane left them on purpose, they do no harm
  note: elsewhere: core/web/ui/src/shared/lib/route.ts:79 an address without a repository still loses its filter (q) and needs-me, there before this change; filed as 9Z37Y5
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
- **2026-12-22 07:48 · Kinan** — bughunt: pre-existing: core/web/ui/src/shared/lib/route.ts:79 - class: the automatic address correction goes through step(), which treats filling in a missing repo like switching repos and clears q and me; example: #/?board=ops&q=tag%3Aui&me=1 is rewritten to #/first/board?board=ops, filter and needs-me gone (same for #/?q=... alone); path: App.svelte correction effect, go(fix, true), route.svelte.ts, step(); blame: 22b6ccdf (does not name 8HWPKK; before the change the address lost q too, and the board as well); ran: node step.ts calling step(parse(hash), {repo:'first', board:'ops'})
- **2026-12-22 07:48 · Kinan** — hunt report: 1 finding (0 change, 1 pre-existing), note on 8HWPKK | modules read whole: live.ts and its test, plus what each change touches; not read as a diff. Not run: unit, Go and e2e suites (asked not to); no browser. A vite build into a scratch dir matches the committed dist; minified bundles not read by eye; deleted old bundle names are listed but no longer exist. Also read whole: App.svelte, keys.ts, handle.ts, index.ts, PanelSlot.svelte and tests, move.e2e.ts.
- **2026-12-22 07:48 · Kinan** — bughunt: done at ec8db063 - 1 finding (0 change, 1 pre-existing) in 13 files, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/8HWPKK.md core/web/ui/dist/assets/index-BBqb2_Cu.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/app/App.svelte core/web/ui/src/entities/ticket/index.ts core/web/ui/src/entities/ticket/model/handle.test.ts core/web/ui/src/entities/ticket/model/handle.ts core/web/ui/src/shared/lib/keys.test.ts core/web/ui/src/shared/lib/keys.ts core/web/ui/src/shared/lib/live.test.ts core/web/ui/src/shared/lib/live.ts core/web/ui/src/widgets/panel-slot/ui/PanelSlot.svelte
- **2026-12-22 07:53 · Kinan** — testing: note: the hunter's pre-existing finding (route.ts:79, q and me cleared on an address without a repo) is already filed as 9Z37Y5; nothing new filed. Seen on the page too: #/?board=two&q=one ends as #/<repo>/board?board=two.
- **2026-12-22 07:57 · Kinan** — review: done at ec8db063
- **2026-12-22 07:58 · Kinan** — report: lowercase handle and id prefix highlight the card, a board without a repo is kept, z and c are quiet with focus in the panel, m stays | signoff, context 134k of 1000k, cache warm 60 min after the last answer | nothing open; lost filter on an address without a repo is older, filed as 9Z37Y5
- **2026-12-22 14:23 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
