---
id: 01MAEPJKA1R1W9S1XMS1739NXS
title: "Web Settings: an old refusal stays beside Saved when a newer save of the same row goes through"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: A row on the web Settings page shows no error once its newest save has gone through.
context: |-
  A settings row can show an error and 'Saved' at the same time, so nobody can tell whether the choice was saved.
  Where: core/web/ui/src/pages/settings/ui/SettingsPage.svelte, write(). It clears errors[row] when a save starts, not when it succeeds.
  How: pick a value, then pick another in the same row before the first is answered. The server refuses the first, then saves the second. The first refusal arrives after the second save started, so its text stays under the row.
  Nothing wrong is saved, only the text is wrong. A reload clears it.
  Found by reading during the critique of AD3K6D, not seen in a browser. Older than that branch: write() is the same at 3f4b63a9.
definition-of-done: "when the newest save of a row goes through, an error of an older save of that row is gone; an error of the newest save stays; browser test"
tags:
  - web
blocked-by: []
related: []
follows: 01MAEAJ3A3DC628ZDQ4MAD3K6D
commits:
  - 71372cadfbf5c1ef2a4badbd3ea65273578a793c
  - 5950043659d483b14161f93d329afd18d8616e9d
  - 34333462abeb9a8500f2dbe09200176965b75cae
  - ece190972ae2028d4b8914e8c7d2c1f4457471b0
  - 1b018ff3b8ee606c59f942b1a0a90efff0a2157e
created-at: 2026-12-22T11:00:53Z
updated-at: 2026-12-22T16:35:16Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:42:08Z
outcome-what: "Web Settings: saves are numbered per repository and row, and only an answer newer than the last one counted sets the row's error or 'Saved' (tell() in SettingsPage.svelte). An answer that lands while another repository is shown is said nowhere but counts; a days value the page refuses counts as an attempt."
outcome-why: "A late refusal of an older save stayed under the row after the newest save had gone through, so nobody could tell whether the choice was saved."
outcome-resolves: "DoD 1 and 3 by browser tests for the four answer orders, the typed-value case, the two repository-switch cases, each red without the change; DoD 2 by npm test, rebuilt dist and the release note (focused settings tests in both browsers, full e2e in the testing lane)."
review-summary: "Every save of a settings row gets a number, counted per repository and row. Only an answer newer than the last one counted may set the red text under the row or the word Saved, so a late answer to an older save says nothing. A days value the page itself refuses counts as an attempt too. New since the last review: an answer that arrives while another repository is shown is still told nowhere, but it now counts, so an older answer cannot speak after it. Whole ticket judged at ece19097, not only the delta."
round: 3
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: an answer that arrives while another repository is shown is told nowhere, a refusal included; back on the row, the select shows what is saved
  note: elsewhere: SettingsPage.svelte:78,89 - Saved is one line for the whole page and a newer refusal does not take it back, so both can stand together; there before this change
  note: elsewhere: SettingsPage.svelte:112 - picks are kept per row, not per repository: a pick answered after a switch can drop the same value still being saved in the other repository, so that select shows the old value until its own answer; by reading, not run; there before this change
test-verdict: "pass: at ece19097: npm test 478/478; npm run build leaves dist unchanged; go vet clean; go test -race core/web, core/release, internal/cli ok; e2e 137/137 Chromium and 137/137 Firefox, 0 skipped; ticket-commits red on 6e724f62 only. DoD 1-3 verified; 'a save answered while another repository is shown keeps an older refusal out' is red on an adf71c7e build and green here; neighbour (newest refused while the other repo is shown, older save then lands: no 'Saved', no alert), run as a throwaway copy of that test, same: red before, green here. Page only, writes nothing new"
hunt-verdict: "pass: bughunt done at ece19097, 0 change in round 2, 1 pre-existing from round 1 (note)"
review-verdict: "accept: all three definition-of-done items hold, the blocker of the last review is closed, no new defect found"
review-round: 3
review-verdict-gaps: |-
  note: limit: an answer that arrives while another repository is shown is told nowhere, a refusal included; back on the row, the select shows what is saved
  note: elsewhere: SettingsPage.svelte:78,89 - Saved is one line for the whole page and a newer refusal does not take it back, so both can stand together; there before this change
  note: elsewhere: SettingsPage.svelte:112 - picks are kept per row, not per repository: a pick answered after a switch can drop the same value still being saved in the other repository, so that select shows the old value until its own answer; by reading, not run; there before this change
review-check: |-
  1. Run jaira web and open Settings.
  2. Under Notes language, pick one value and at once another. The second one stays, Saved stands at the top, no red text stands under the row.
  3. In Logbook on the board, type abc and press Enter. Red text appears under the row: A number of days, 0 to 9999.
  4. Type a valid number, for example 14, and press Save. The red text is gone and Saved stands at the top.
  5. Put both values back as they were.
  Late answers in the wrong order, also with a change of repository in between, cannot be produced by hand. The browser tests cover them: "the newest answered save speaks for its row" and "a save answered while another repository is shown keeps an older refusal out" in core/web/ui/e2e/move.e2e.ts.
---

# Web Settings: an old refusal stays beside Saved when a newer save of the same row goes through

## Definition of Done

- [x] when the newest save of a row goes through, an error of an older save of that row is gone; an error of the newest save stays; browser test
  proof: core/web/ui/e2e/move.e2e.ts 'the newest answered save speaks for its row' (4 orders); SettingsPage.svelte tell()
- [x] npm test and npm run e2e green; dist rebuilt from source; release note line in core/release/notes/<ID>.md
  proof: npm test 478/478; npm run e2e 135/135 Chromium and Firefox; dist rebuilt from source; core/release/notes/739NXS.md
- [x] an older save answered late says nothing: its refusal does not appear after the newest save went through, does not replace the newest refusal, and its success does not clear the newest refusal or a typed value refused by the page; browser test
  proof: core/web/ui/e2e/move.e2e.ts 'the newest answered save speaks for its row' and 'a save that lands late keeps the refusal of a days value typed since'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/web/ui/src/pages/settings/ui/SettingsPage.svelte: replace the bare errors[row] writes by one rule, the one shown.ts uses for data (sent and landed), per row. const sent: Record<string, number> = {} and told: Record<string, number> = {} (plain, not $state). const next = (row) => (sent[row] = (sent[row] ?? 0) + 1). const tell = (row, n, error) => { if (n > (told[row] ?? 0)) { told[row] = n; errors[row] = error; } }. Comment: of the saves answered, the newest speaks for the row.
- [x] core/web/ui/src/pages/settings/ui/SettingsPage.svelte write(): const n = next(row) first; keep errors[row] = '' and saved = ''; after 'if (!answer) return' call tell(row, n, ''); in catch tell(row, n, (e as Error).message). saveDays(): a value the page refuses is an attempt too: tell('days', next('days'), r.error) instead of errors.days = r.error. Keep the line of XBXT15 (typing a valid value sets errors.days = '') as it is. The repo effect sets errors = {} and leaves both counters running, so an answer from before a switch and back stays older. Do not change shown.ts, picks or saved.
- [x] core/web/ui/e2e/move.e2e.ts, after 'an older refusal does not take away a newer pick', with its held-routes pattern on #set-lang (two picks, both PATCHes held): test 'the newest answered save speaks for its row': (a) first refused, then second lands: no alert, 'Saved' shown; (b) second lands, then first refused: no alert; (c) second refused, then first lands: the alert stays; (d) both refused, second first, with two different texts: the text of the second stays. And for #set-days: save 5 is held, 'abc' + Enter, 5 lands: #err-days stays. Put the language and the days back with patchElsewhere. The test at 'an older refusal ...' stays unedited: it wants the first refusal shown while the second save is out.
- [x] core/release/notes/739NXS.md, one line; npm test, npm run build, go build, npm run e2e in both browsers.

## Progress
- **2026-12-22 14:49 · Kinan** — Planned. Clearing errors[row] on every success is not enough: an older success would then erase the newest refusal, and an older refusal that arrives last would still stand beside 'Saved'. Hence a number per row, and only an answer newer than the last one told may speak.
An older refusal is still shown while the newer save is out, and goes when that one lands. An existing browser test wants it, and it is true at that moment.
Not changed: 'Saved' is one line for the whole page. If one save lands and the next one of the same row is refused, both texts stand, and both are true.
Work after XBXT15; see its note.
- **2026-12-22 15:15 · Kinan** — Beyond the plan: an older success answered late also sets no 'Saved' (tell returns whether it spoke), else 'Saved' stood beside the newest refusal. The 5 new tests are red on a binary built from bd43c45c.
- **2026-12-22 15:31 · Kinan** — critique: BLOCKER, unmet definition of done 1 ("an error of the newest save stays"), new with 71372cad.
Where: core/web/ui/src/pages/settings/ui/SettingsPage.svelte, sent, told, next(), tell().
What happens: in repo A save a row and let the answer wait (n=1). Switch to repo B, save the same row there, or press Enter on "abc" in the days field (n=2, told=2). Switch back to A. The save of A is refused: tell() sees 1 <= 2 and says nothing. The newest save of A failed in silence. Replayed with the real shown.ts: no error as committed, "refused" with a counter per repo and row.
Change: count per repository and row, as refusals.send(`${repo}/${key}`) does on the roadmap. Read the key once, at the moment of sending: const k = `${repo}/${row}` at the top of write() and of the refusal in saveDays(); sent and told are indexed by k, errors stays indexed by row. Correct the comment above the counters: a switch leaves them running, each repository has its own.
Do not reset the counters on a switch: an older answer would then speak again.
Test in core/web/ui/e2e/move.e2e.ts, after "a save that lands late keeps the refusal of a days value typed since": hold the PATCH of repo one (days 5) with holdBack, its pattern bound to /repos/<one>/settings and refuse true; toTwo; days "abc" + Enter, wait for #err-days; toOne; wait until #set-days is back and #err-days is gone; release; #err-days must say "refused". Put logbook_days back. It must be red on 59500436.
Then rebuild dist, npm test, e2e. No change to the release note.
- **2026-12-22 15:37 · Kinan** — critique round 2: the blocker is closed by 34333462. sent and told are counted under repo and row, the key is read when the save is sent, errors stays by row, and the new browser test walks the reported path. Read by eye, browser test not run here. Nothing new opened.
- **2026-12-22 15:46 · Kinan** — bughunt: pre-existing: core/web/ui/src/pages/settings/ui/SettingsPage.svelte:110-129 - class: the page-wide 'Saved' is not taken back by a newer refusal; example: change a row twice, the first save answers ok, the second is refused: 'Saved' stands beside the error under the row. ran: read (base 265ff936 had the same)
- **2026-12-22 15:46 · Kinan** — hunt report: 1 finding, pre-existing | read whole: web/config.go web.go http.ts refusals.svelte.ts shown.ts LaneEditor RoadmapPage SettingsPage draft.svelte.ts draft.ts edit/{checklist,set,tags,file}.go cli/{web_write,web_config,web_late}.go milestone/write.go | not read: test and e2e files, built ui/dist; nothing executed, all findings are by reading
- **2026-12-22 15:46 · Kinan** — bughunt: done at adf71c7e - 1 finding (0 change, 1 pre-existing), first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/739NXS.md core/web/ui/dist/assets/index-ByUR-HLi.js core/web/ui/dist/assets/index-Cmaxqg96.js core/web/ui/dist/assets/index-DyHqxUQZ.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/settings/ui/SettingsPage.svelte
- **2026-12-22 16:04 · Kinan** — review: done at adf71c7e
- **2026-12-22 16:04 · Kinan** — review: BLOCKER, definition of done 1 and 3.
Class: an answer that arrives while another repository is shown is not counted, so an older answer may speak after it.
Example, reproduced in Chromium at adf71c7e: in repo A pick two languages, both saves out. Switch to repo B; the second save lands. Switch back to A; the first save is refused. Its text stands under the row, although the second choice is saved and shown. By reading, the same gap lets an older success say 'Saved' after the newest save was refused while B was shown.
Where: core/web/ui/src/pages/settings/ui/SettingsPage.svelte, write(): 'if (!answer) return' leaves told[k] as it was.
Fix, tried in a copy: if (!answer) { told[k] = Math.max(told[k] ?? 0, n); return; } - errors stays untouched, for another repository is shown. With it the example and the eight existing tests of these rows are green.
Add the example as a browser test in core/web/ui/e2e/move.e2e.ts, after 'a refusal is told after the same row was answered in another repository'. Then rebuild dist.
Weight: nothing wrong is saved, only the text is wrong, and it is rare.
- **2026-12-22 16:07 · Kinan** — hunt report: round 2, no new findings (round 1 pre-existing 'Saved' note stands) | read as a diff: pages/settings/ui/SettingsPage.svelte (write(): an answer for a repo left behind advances told[k], success and refusal alike, shown.write answers null for both), e2e/move.e2e.ts new test | not run: tests (tester's); built ui/dist not compared with source
- **2026-12-22 16:07 · Kinan** — bughunt: done at ece19097 - 0 findings in the diff since adf71c7e, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/739NXS.md core/web/ui/dist/assets/index-B9a8_kL8.js core/web/ui/dist/assets/index-ByUR-HLi.js core/web/ui/dist/assets/index-Cmaxqg96.js core/web/ui/dist/assets/index-DyHqxUQZ.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/settings/ui/SettingsPage.svelte
- **2026-12-22 16:07 · Kinan** — critique round 3, ece19097: the review's blocker is closed. An answer that arrives while another repository is shown now counts as told, landed or refused alike (shown.write gives null for both).
Replayed with the real shown.ts, 12 orders: the save answered away landed or refused, then the older one landed or refused, then no newer save, one that lands, one that is refused. The older one never speaks, a newer save always does, the other repository sees nothing. Without the line the older refusal appears.
Days and default-board row go through the same code; a switch has already emptied days and ticks, so the early return leaves nothing behind there. Math.max is needed: an older answer may arrive after a newer one.
Left: a newest save refused while another repository is shown is told nowhere, the accepted limit in the planning note of 7SM3HX.
- **2026-12-22 16:21 · Kinan** — review: walked by script against the real write() and shown.ts: every order of 2 and 3 saves of one row, landed or refused, with 0 to 4 repository switches anywhere, 13368 runs, 0 wrong; the same walk at adf71c7e finds the old blocker. Fresh dist build identical to the committed one, npm test 478/478, 12 focused settings tests green in Chromium and in Firefox. Full suites not rerun in this review.
- **2026-12-22 16:21 · Kinan** — review: done at ece19097
- **2026-12-22 16:35 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
