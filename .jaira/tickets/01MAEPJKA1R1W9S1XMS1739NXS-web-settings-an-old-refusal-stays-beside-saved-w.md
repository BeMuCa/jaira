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
updated-at: 2026-12-22T15:34:07Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:42:08Z
outcome-what: "Web Settings: saves are numbered per row and only an answer newer than the last one told sets the row's error or 'Saved' (tell() in SettingsPage.svelte); a days value the page refuses counts as an attempt."
outcome-why: "A late refusal of an older save stayed under the row after the newest save had gone through, so nobody could tell whether the choice was saved."
outcome-resolves: "DoD 1 and 3 by browser tests for the four answer orders and the typed-value case, all red without the change; DoD 2 after the full e2e run."
review-summary: |-
  BLOCKER core/web/ui/src/pages/settings/ui/SettingsPage.svelte next()/tell(): the counters are per row, not per repository. A save in repository B silences the refusal of the newest save of the same row in repository A. Count per `${repo}/${row}`, as refusals.send does.
  note: core/web/ui/src/pages/settings/ui/SettingsPage.svelte saveDays(): 5 is being saved, abc + Enter is refused by the page, then a valid 7 is typed: a late refusal of 5 is told nowhere. Accepted by the plan (a value the page refuses is an attempt).
round: 2
back-from: critique
back-by: lane
back-count: 1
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
