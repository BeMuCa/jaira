---
id: 01MAEPJKA1R1W9S1XMS1739NXS
title: "Web Settings: an old refusal stays beside Saved when a newer save of the same row goes through"
status: critique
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
commits: []
created-at: 2026-12-22T11:00:53Z
updated-at: 2026-12-22T16:06:54Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:42:08Z
outcome-what: "Web Settings: saves are numbered per repository and row, and only an answer newer than the last one counted sets the row's error or 'Saved' (tell() in SettingsPage.svelte). An answer that lands while another repository is shown is said nowhere but counts; a days value the page refuses counts as an attempt."
outcome-why: "A late refusal of an older save stayed under the row after the newest save had gone through, so nobody could tell whether the choice was saved."
outcome-resolves: "DoD 1 and 3 by browser tests for the four answer orders, the typed-value case, the two repository-switch cases, each red without the change; DoD 2 by npm test, rebuilt dist and the release note (focused settings tests in both browsers, full e2e in the testing lane)."
review-summary: "Each save of a settings row gets a number, counted per repository and row. Only an answer newer than the last one already told may set the error under the row or the word Saved. So a late answer to an older save says nothing. A days value that the page itself refuses counts as an attempt too. One case is missed: an answer that arrives while another repository is shown is not counted."
round: 3
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  blocker: DoD 1 and 3 - an older refusal still appears after the newest save went through, when that newest answer arrived while another repository was shown (SettingsPage.svelte write(), the early return on !answer leaves told[k] behind); reproduced in a browser at adf71c7e
  note: elsewhere: SettingsPage.svelte - Saved is one line for the whole page and is not taken back when a newer save is refused, so both can stand together; there before this change
test-verdict: "pass: gates at adf71c7e green: go test -race -p 2 ./... 42 packages ok RC=0; e2e 136/136 Chromium and 136/136 Firefox; npm test 478/478; go vet, gofmt, windows cross vet+build clean; dist unchanged after npm run build; DoD 1-3 verified by the 'newest answered save speaks for its row' tests and the typed-days test in both browsers; browser-only change, exercised through the e2e suites, no separate manual run"
hunt-verdict: "pass: bughunt done at adf71c7e, 0 change, 1 pre-existing (note)"
review-verdict: "send-back: DoD 1 and 3 - the refusal of an older save appears although the newest save went through, when the newest was answered while another repository was shown"
review-round: 2
review-verdict-gaps: |-
  blocker: DoD 1 and 3 - an older refusal still appears after the newest save went through, when that newest answer arrived while another repository was shown (SettingsPage.svelte write(), the early return on !answer leaves told[k] behind); reproduced in a browser at adf71c7e
  note: elsewhere: SettingsPage.svelte - Saved is one line for the whole page and is not taken back when a newer save is refused, so both can stand together; there before this change
review-check: |-
  1. Run jaira web and open Settings.
  2. Change Notes language twice, quickly. The second choice stays, Saved is shown at the top, and no red text stands under the row.
  The order of late answers cannot be produced by hand; the browser tests 'the newest answered save speaks for its row' cover it.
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
