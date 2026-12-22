---
id: 01MAD5QC7QA7YAADA2KMCF12T1
title: "web Settings page: stale save answers overwrite unsaved rows"
status: critique
ready: true
creator: Kinan
goal: "A save on the web Settings page never overwrites what the person has typed or ticked but not saved, and never shows another repo's settings."
context: |-
  What is wrong: core/web/ui/src/pages/settings/ui/SettingsPage.svelte write() (lines 52-62) puts the server's PATCH answer straight into the page state s.
  Case 1, wrong repo: save a row in repo A, switch to repo B before the answer arrives. write() does reading++, which drops B's in-flight load(), then sets s to A's settings. B now shows A's dispatch, chat model and language, and no reload follows.
  Case 2, out of order: two rows saved back to back; if the older answer arrives last, s holds the older state.
  Case 3, unsaved input lost: an unsaved logbook-days value resets when another row saves. Ticks made while 'Save default board' is in flight are overwritten by its answer.
  Nothing wrong is written to disk: only what the page shows is wrong, during one in-flight PATCH.
  Found by the bug hunt and testing on 095710 (web settings and lane editor); accepted at signoff 2026-12-21 as a follow-up, not a blocker.
  Fix the hunt suggested: capture the repo at call time plus a per-page write sequence number, and drop answers that are stale; keep the local value of rows other than the one saved.
definition-of-done: a PATCH answer for a repo other than the one shown is dropped; test in core/web/ui settings model
tags:
  - web
blocked-by: []
related: []
follows: 01MA7ACNACBM7N415J29095710
commits: []
created-at: 2026-12-21T20:47:10Z
updated-at: 2026-12-22T08:41:08Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-941437
claimed-at: 2026-12-22T08:12:39Z
outcome-what: "shared/lib/shown.ts reads the shown repo again after every write, also one of a repo left behind, and throws a refusal without waiting for that read. SettingsPage.svelte calls onwrite for a left repo too and, through settle() in features/edit-settings/model/settings.ts, counts a value put back to the server's as not unsaved unless that row's save is out. Unit tests, two browser tests, rebuilt dist."
outcome-why: "A save answer was put straight into the page state: it could show another repo's settings, go back to an older state, or drop unsaved input. Round 2: most settings are per person, so dropping a left repo's answer without reading again kept old values and could undo the save."
outcome-resolves: "DoD 1-2: answers for a left repo and older writes are dropped, the shown repo is read again (shown.test.ts, settings.test.ts). DoD 3 and 6: typed days and ticks survive landed and refused saves (e2e). DoD 5: a repo switch empties the page at once (e2e). DoD 4: npm test 468, go vet, e2e Chromium and Firefox 74/74, dist rebuilt with no diff; go test -race is testing's. Categories checked: concurrency (late, out-of-order, switched answers; put-back during a save), errors (refusal not held back by a slow read), input (days text compared exactly, ticks of unlisted lanes), permissions unchanged."
review-summary: none
review-gaps: "none. Searched for duplicates, dead code, fluff and cost: afterWrite has no caller left; the other late-answer counters (loader.ts, global-search/model/search.ts, LaneEditor.svelte) have other keys or belong to 0Z7V07. Left alone: the hand-written request gates in the first settings browser test, which 7JB5TH's holdBack() can replace (sent back there)."
test-verdict: "pass: npm test 462/462, build with no dist diff, go build/vet and go test ./... -race rc=0 (42 packages), e2e 72/72 on Chromium and Firefox with a fresh binary; check-ticket-commits red on 6e724f62 only (known); DoD 1-6 verified in tree and tests (late and out-of-order answers, landed and refused saves, repo switch); server code unchanged"
hunt-verdict: "fail: bughunt done at 4e9f25c5, 3 change (1 blocker: a per-user setting saved in repo A shows stale in repo B and a save there undoes it), 2 pre-existing (refused select = AD3K6D; default board has no version check, note for the person)"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# web Settings page: stale save answers overwrite unsaved rows

## Definition of Done

- [x] a PATCH answer for a repo other than the one shown is dropped; test in core/web/ui settings model
  proof: test 'a PATCH answer for a repo other than the one shown is dropped' (core/web/ui/src/features/edit-settings/model/settings.test.ts); e2e 'a settings answer of a repo left behind is dropped'
- [x] an older PATCH answer arriving after a newer one is dropped; test
  proof: tests 'an older PATCH answer after a newer one is dropped: the same row / two rows' (settings.test.ts)
- [x] saving one row keeps unsaved values of other rows (logbook days, default-board ticks); test
  proof: tests 'unsaved default-board ticks lie over every answer', 'a board save lets go of what it sent'; e2e 'a save, landed or refused, keeps typed days and unsaved ticks' (Chromium, Firefox)
- [x] npm test and go test ./... -race green; dist rebuilt from source; release note line in core/release/notes/<ID>.md
  proof: npm test 442 pass; go vet and go test ./... -race ok (golang:1.27); npm run build leaves no dist diff; e2e 55/55 Chromium and Firefox; core/release/notes/CF12T1.md
- [x] switching repo empties the page at once: no row, typed value, tick, error or 'Saved' of the previous repo is shown while the new one loads; test
  proof: e2e 'a settings answer of a repo left behind is dropped, and the switch empties the page' (core/web/ui/e2e/move.e2e.ts), Chromium and Firefox; red on the old page
- [x] a refused save resets nothing the person typed or ticked, in its own row or another; test
  proof: e2e 'a save, landed or refused, keeps typed days and unsaved ticks' (core/web/ui/e2e/move.e2e.ts), Chromium and Firefox; red on the old page

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Write core/web/ui/src/shared/lib/shown.test.ts first (red), promises answered by hand as in entities/ticket/model/loader.test.ts: another repo clears the data at once; a write answer, a refusal, and a refusal whose follow-up read crosses the switch all change nothing and return null once another repo is shown, and the new repo's own read still lands; an older write answer after a newer one is dropped; every write answer drops the reads already out and reads again; a failed read keeps the last good data; repo A, B, A again: A's answer is shown
- [x] Write core/web/ui/src/shared/lib/shown.ts: createShown<T>(get, onState) with load(repo) and write(fn), the rules of entities/ticket/model/loader.ts without its ticket parts (sketch in the note). This is the one shared answer; 7JB5TH uses it unchanged. loader.ts stays as it is
- [x] Tests in core/web/ui/src/features/edit-settings/model/settings.test.ts (red), through createShown with a fake patchSettings: DoD 1 answer for another repo dropped; DoD 2 older answer after a newer one dropped, for the same row and for two different rows, and after the read both rows show their saved value; DoD 3 ticks survive another row's save, ticks changed during 'Save default board' survive its answer, ticks sent unchanged are let go
- [x] features/edit-settings/model/settings.ts: add withTicks(db, ticks) (server rows with the unsaved ticks laid over) and unsent(ticks, sent) (drops what was sent and not changed since); delete afterWrite and its test, export the new two in index.ts instead
- [x] SettingsPage.svelte, state: s holds only what the server said, set by createShown; ticks (Record 'lanes:<id>' / 'options:<name>' -> boolean) and days (string or null, null shows s.logbook_days) hold what is not saved. toggle() writes ticks, never s; the boxes and selection() read withTicks(s.default_board, ticks); the days box and its Save button read days ?? s.logbook_days
- [x] SettingsPage.svelte, write(): go through shown.write(() => patchSettings(repo, p)); null (another repo is shown) returns without saved, errors, days, ticks or onwrite. On success set saved, call onwrite, let days go only for the days row and only if the text is still the one sent, and ticks through unsent only for the board row. A refusal sets errors[row] and resets nothing typed or ticked
- [x] SettingsPage.svelte, repo switch: the effect on repo empties days, ticks, errors and saved and calls shown.load(repo), which empties s and loadError. The board prop only feeds LaneEditor's hint, so a board switch drops nothing
- [x] Browser test in core/web/ui/e2e/move.e2e.ts, before the last test ('no page error in any of it'): a helper repoTwo() makes a second repo under root and adds it with POST /api/repos {root}; stall PATCH **/settings in repo one, switch by the address, let it through: repo two's chat model stays and no 'Saved' shows; then typed days and a tick survive a save of the dispatch row, and a refused one
- [x] Release note core/release/notes/CF12T1.md, one line: on the web Settings page a typed logbook window and unsaved default-board ticks stay while another row saves, and a late save answer no longer shows another repository's settings
- [x] Rebuild dist from source: npm ci && npm run build in core/web/ui; run npm test, build the binary after the dist build, npm run e2e with JAIRA_BIN, go test ./... -race (docker golang:1.27, no Go on this machine); one commit fix(CF12T1) with sources, dist, note and ticket file, before 7JB5TH starts

## Progress
- **2026-12-22 07:25 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send --to term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50)
- **2026-12-22 07:30 · Kinan** — pre-process: why the plan looks like this.
Class: a page applies an async answer without asking whether it still belongs to what is shown. createLoader (entities/ticket/model/loader.ts, 7VBM68 commits 8d8be12c, d796a33c) already has the rules: clear on another repo, drop late answers, show a write's answer and then read again. It is typed to a ticket (id, updated_at, 404), and settings and roadmap have neither id nor stamp, so its rules are reused, not its code.
Sketch of shared/lib/shown.ts: state repo, reading, sent, landed. load(r): if r differs from repo, set repo and emit {data:null, error:''}; mine = ++reading; emit only while mine is the newest, a failure emits the error and keeps the data. write(fn): r = repo, n = ++sent; await fn; if r is no longer repo return null; if n > landed, landed = n and emit the answer; then void load(repo) and return the answer. On a refusal: if r is no longer repo return null; await load(repo); check r again; throw.
Older/newer: by the order sent, counted over the whole page, because each answer is the whole settings. Only an answered write counts as newer; a refused one does not, so an older success after a newer refusal is shown.
Different rows out of order: the older answer is dropped too. It can hold a row the newer one lacks, because the server may take them in another order than they were sent. That is why every write reads again: the last answer's read starts after all answered writes, so it has every row.
Ticks: today they live inside s.default_board, the server's own object (toggle() mutates it), so any answer replaces them. They move to a state of their own; then every answer and every read may replace s. That also covers ticks made while the board save is in flight.
- **2026-12-22 07:30 · Kinan** — pre-process: each place on SettingsPage where something can arrive late.
Read answer or read error after a switch: dropped by load(), as today. New: s is emptied at the switch, today repo A's rows stay until B's read is in.
Save answer after a switch: dropped, no Saved, no onwrite, and B's own read is not cancelled. Back on A before the answer: it is shown, it is A's.
Refusal after a switch: dropped with its text. The read after a refusal that crosses a switch: dropped as well.
Refusal on the same repo: only errors[row] and a fresh read of s; typed days and ticks stay, in the days row too (today it resets them on any row's refusal). A refusal is shown even when a newer save of that row landed: it is true, and the row's next save clears it.
Board prop: settings do not depend on it, nothing is dropped on a board switch.
Input classes: empty or invalid days stay typed under the message (parseDays, unchanged); a tick for a lane the server no longer lists is ignored; a value changed elsewhere shows with the read after a save; failure halfway is the refusal path; encoding, CRLF, Windows, permissions do not apply, the server is untouched.
Ruled out: {#key live.repo} in App.svelte as EpicsPage has it. App.svelte belongs to another session now, and it would not cover order or unsaved input. Ruled out: taking only the saved row from an answer; it needs a second rule for the same row and still shows a wrong value when the server took two saves in another order.
Outside this ticket, seen in a browser on today's build: LaneEditor.svelte on the same page has the same gap, and a refused select keeps showing the refused value. Both are follow-up tickets.
dist: parallel branches rebuild it too; on a merge conflict rebuild, never merge it by hand.
- **2026-12-22 07:59 · Kinan** — teamlead 2026-12-22: origin/feat/web-board moved to 760c8006 (1KE1PC, 7QZGSR, 8HWPKK: live.ts, App.svelte, keys.ts, handle.ts, e2e/move.e2e.ts). Merge it into feat/cf12t1 after the 7JB5TH commit and before testing; rebuild dist from source, rerun all gates, push, send the sha to the teamlead.
- **2026-12-22 08:12 · Kinan** — critique and optimize, round 1, on 4e9d4eaf: nothing to send back. Judged and let stand:
shared/lib/shown.ts beside entities/ticket/model/loader.ts: two on purpose (pre-process note 07:30). loader.ts is keyed by ticket id, orders by updated_at and handles 404; shown.ts orders by sent writes. Merging them would add branches to both.
{#key live.repo} in App.svelte: ruled out in the same note; it covers neither the order of answers nor unsaved input.
SettingsPage days and ticks: two states, both needed. days is null when nothing is typed; ticks lie over the server's list, so no answer can overwrite them.
settings.test.ts repeats two cases of shown.test.ts through a small copy of the page's wiring: definition of done 1 asks for the test there. The page itself is covered by the two browser tests.
Release note: says what changed, not what to do. Left, because the fix asks nothing of the reader and other fixes (78F7CD) read the same way.
Not run here: tests and e2e, that is testing's part.
- **2026-12-22 08:26 · Kinan** — bughunt: change: blocker: core/web/ui/src/pages/settings/ui/SettingsPage.svelte:58 with core/web/ui/src/shared/lib/shown.ts:54 (and :49, :51) - class: a setting that belongs to the person, not to the repo, is saved in repo A and its answer arrives after a switch to repo B: it is dropped as "another repo's" and B is not read again. Only chat_model is per repo; logbook_days, dispatch, language and default_board are one file per person (internal/cli/web_config.go PatchSettings), so B keeps showing the old value until the page is read again. Example 1: untick lane backlog in A, Save default board with the PATCH held, switch to B, let it through: disk has backlog off, B shows it ticked; then change one other box in B and save: the whole selection is sent and A's saved untick is undone on disk (data loss). Example 2: dispatch worker saved the same way: disk worker, B shows lanes. Needs B's read to be answered before A's PATCH is written; each repo has its own server lock, so nothing orders the two. Not in the build before the ticket: there B showed the right value for both examples (and A's chat model, the bug this ticket fixes). ran: scratch playwright script with the dist of 4e9f25c5 and of origin/feat/web-board against one server
- **2026-12-22 08:26 · Kinan** — bughunt: change: core/web/ui/src/pages/settings/ui/SettingsPage.svelte:108 (days, shownDays line 32) - class: a value typed and then put back to what was saved still counts as unsaved, so it hides every later server value. Example: days 28, type 5, type 28 again; the terminal or another tab sets 99; save any other row: the page still shows 28 with an active Save button, the build before the ticket showed 99. Same pattern: a box ticked and unticked again stays in ticks (toggle, line 79) and hides a change made elsewhere; that half behaved the same before the ticket. ran: scratch playwright script, both builds
- **2026-12-22 08:26 · Kinan** — bughunt: change: core/web/ui/src/shared/lib/shown.ts:50 - class: a refusal is only handed on after the read that follows it has ended, so a slow or hanging read hides the refusal. Example: PATCH dispatch answered 400 while the GET settings after it is held: no message under the row until the GET ends; the build before the ticket showed it at once. The roadmap page waits the same way, and did so before. ran: scratch playwright script, both builds
- **2026-12-22 08:26 · Kinan** — bughunt: pre-existing: core/web/ui/src/pages/settings/ui/SettingsPage.svelte:117 - class: a select whose save is refused keeps showing the refused choice, because the saved value it is bound to did not change; also :126 (chat model) and :135 (language), those two by reading. Example: disk has dispatch worker, choose lanes, PATCH answered 400: the message shows and the select still says lanes. blame: 8f934035b (before the ticket). ran: scratch playwright script, same result in the build before the ticket
- **2026-12-22 08:26 · Kinan** — bughunt: pre-existing: core/web/ui/src/features/edit-settings/model/settings.ts:22 (sent from SettingsPage.svelte:163) - class: the default board is saved as a whole selection with no version check, so a save from a page read earlier undoes what was saved elsewhere since. Example: page open; another tab or the terminal turns lane backlog off; change only another box and Save default board: backlog is on again on disk, nothing is said. blame: 8f934035b (before the ticket). ran: scratch playwright script, same result in the build before the ticket
- **2026-12-22 08:26 · Kinan** — hunt report: 5 findings, 3 change (1 blocker), 2 pre-existing, notes on CF12T1; 1 more on 7JB5TH | modules read whole: SettingsPage.svelte, features/edit-settings (index, api, types, settings.ts), RoadmapPage.svelte, edit-milestone MilestoneForm and ConnectPicker, shown.ts with its test, live.ts, App.svelte wiring in part, internal/cli/web_config.go settings part; e2e/move.e2e.ts only the settings and roadmap tests; dist not read, only run. Live rereads while a colour or create write is out: tried in Chromium, nothing wrong | not checked: Firefox, the test suites (testing's part), LaneEditor.svelte. Not a blind hunt: the hunter had printed both tickets in full before reading the rule against it; every finding was confirmed on the code or in the browser
- **2026-12-22 08:26 · Kinan** — bughunt: done at 4e9f25c5 - 5 findings (3 change, 2 pre-existing) in 11 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/CF12T1.md core/web/ui/dist/assets/index-DpC0UXIZ.js core/web/ui/dist/assets/index-DzlIBrVf.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/edit-settings/index.ts core/web/ui/src/features/edit-settings/model/settings.test.ts core/web/ui/src/features/edit-settings/model/settings.ts core/web/ui/src/pages/settings/ui/SettingsPage.svelte core/web/ui/src/shared/lib/shown.test.ts core/web/ui/src/shared/lib/shown.ts
- **2026-12-22 08:32 · Kinan** — testing: class: an answer of a left repo is dropped without rereading the shown one, though logbook_days, dispatch, language and default_board are per user; example: bughunt blocker note at 4e9f25c5 (confirmed by reading shown.ts: r !== repo returns null, no load); fix: reread the shown repo when a write to a left repo lands, keep the answer dropped, test over all per-user rows. The two smaller bughunt change notes ride along. shown.ts is shared with the roadmap page, which 7JB5TH covers.
- **2026-12-22 08:41 · Kinan** — in-progress round 2: shown.write reads the repo now shown after every write (landed, refused, switched away), never awaited; a dropped answer still returns null. SettingsPage calls onwrite() also for a left repo: onwrite is App.svelte's live refresh, and the logbook window is per person, so the board shown would stay stale. Put-back rule is settle() in settings.ts, run on typing, ticking and after a refusal; off while that row's save is out (count by row, deliberately not reset on a repo switch: the save is still the person's). A board save sends the whole selection, so every tick equal to what was sent is let go. Known edge, not handled: a refused save answered after a switch returns null, so a box put back in the other repo during that flight stays a tick until touched again. 7JB5TH: added e2e 'a repo switch clears the roadmap notice'; it and 'days and a box put back ...' were seen red (old SettingsPage, notice reset removed).
