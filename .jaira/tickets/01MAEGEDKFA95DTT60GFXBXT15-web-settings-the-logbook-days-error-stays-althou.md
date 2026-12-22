---
id: 01MAEGEDKFA95DTT60GFXBXT15
title: "Web Settings: the logbook-days error stays although the value is valid again"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: The error under the logbook-days field on the web Settings page disappears as soon as the value in it is valid again.
context: |-
  What is wrong: type abc into Logbook on the board, press Enter, then type the saved number back. The message 'A number of days, 0 to 9999' and the red state stay under a valid value.
  Save is disabled then, because the value equals the saved one, so the message cannot be cleared by saving. Only another days value or a repo switch clears it.
  Where: core/web/ui/src/pages/settings/ui/SettingsPage.svelte saveDays() sets errors.days; typing never clears it.
  Older than CF12T1 (blame 8f934035b), found by its bug hunt and reproduced in a browser.
definition-of-done: typing a valid value into logbook days clears its error and aria-invalid; browser test
tags:
  - web
blocked-by: []
related: []
follows: 01MAD5QC7QA7YAADA2KMCF12T1
commits: []
created-at: 2026-12-22T09:13:45Z
updated-at: 2026-12-22T15:28:20Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:42:01Z
outcome-what: "Web Settings: typing a valid number of days clears the error and aria-invalid under the field (typeDays in SettingsPage.svelte), checked with parseDays, the same check Save uses."
outcome-why: "The error stayed under a valid value, and Save was disabled when the value equalled the saved one, so nothing could clear it."
outcome-resolves: "DoD 1 and 3 by the browser test 'a valid number of days ends the error under it' (red on bd43c45c); DoD 2 after the full e2e run."
---

# Web Settings: the logbook-days error stays although the value is valid again

## Definition of Done

- [x] typing a valid value into logbook days clears its error and aria-invalid; browser test
  proof: core/web/ui/e2e/move.e2e.ts 'a valid number of days ends the error under it'; SettingsPage.svelte typeDays()
- [x] npm test and npm run e2e green; dist rebuilt; release note line added
  proof: npm test 478/478; npm run e2e 135/135 Chromium and Firefox; dist rebuilt from source; core/release/notes/XBXT15.md
- [x] an invalid value typed after the error keeps it (0 to 9999, whole days: empty, abc, -1, 1.5, 10000 stay invalid; 0, 9999 and ' 7 ' are valid)
  proof: core/web/ui/e2e/move.e2e.ts 'a valid number of days ends the error under it': empty, ab, -1, 1.5, 10000 keep it; saved, 0, 9999, ' 7 ' end it

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/web/ui/src/pages/settings/ui/SettingsPage.svelte, the oninput of #set-days: after days = ... and putBack() add one rule: if parseDays(e.currentTarget.value) has no 'error', errors.days = ''. parseDays is the check saveDays() uses; add no second one. Move the handler into a function typeDays(v: string) beside toggle(). aria-invalid and aria-describedby already follow errors.days. Do not show an error while typing: only Save does.
- [x] core/web/ui/e2e/move.e2e.ts, beside 'days and a box put back show what is saved elsewhere since': test 'a valid number of days ends the error under it': read the saved value, fill 'abc', Enter, #err-days is there and aria-invalid is 'true'; fill 'ab': still there; fill the saved value: #err-days gone, aria-invalid 'false', Save disabled. Same once more with 10000 and then an unsaved valid value.
- [x] core/release/notes/XBXT15.md, one line; npm test, npm run build, go build, npm run e2e in both browsers.

## Progress
- **2026-12-22 14:49 · Kinan** — Planned. The rule is: a valid value typed ends the message, whichever message it is, a refusal of the server included. A refusal is about the value that was sent; the person has changed it by then.
Order: work this before 739NXS. This ticket touches only the typing side (oninput). 739NXS then changes saveDays() and write(). The two do not touch the same lines.
core/web/ui/src/shared/lib/shown.ts is not involved: it orders the data of the page, not the messages under the rows.
