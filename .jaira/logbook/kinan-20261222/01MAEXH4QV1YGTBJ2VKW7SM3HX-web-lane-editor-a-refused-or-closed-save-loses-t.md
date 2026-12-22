---
id: 01MAEXH4QV1YGTBJ2VKW7SM3HX
title: "Web lane editor: a refused or closed save loses text or is told nowhere"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "Whatever is typed in the lane editor survives a refused save, and every refusal is shown."
context: |-
  The lane editor on the web Settings page can throw typed text away, or say nothing when a save failed.
  Where: core/web/ui/src/widgets/lane-editor/ui/LaneEditor.svelte, save(), reloadFile() and the Close button.
  1. Every 409 is taken for 'the file changed on disk'. Change the id in an open lane file and save: the server refuses, and the 'Reload from disk' it offers throws the typed text away. For a new lane whose id exists the same button does nothing.
  2. Press Save, then Close while the save is out. When it goes through, the closed file opens again. When it is refused, the message is kept where no form shows it, so the person takes it for saved.
  Found by reading in the bug hunt of 0Z7V07, not seen in a browser. Older than that branch.
definition-of-done: "'Reload from disk' is offered only when the file did change on disk; another refusal shows its reason and keeps the typed text; browser test for an edit and for a new lane"
tags:
  - web
blocked-by: []
related: []
follows: 01MAEAJ11SE2RQ4AN06D0Z7V07
commits:
  - a63e2d273b337aebce2130a0c0577be007f7f426
  - 7067b7ee1e92b9d67b5cf2d083e86bfa8e8cdbab
  - adf71c7e9098de64f88d1c42b3b7228cf1d97b85
  - 1b018ff3b8ee606c59f942b1a0a90efff0a2157e
created-at: 2026-12-22T13:02:26Z
updated-at: 2026-12-22T16:35:02Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:41:54Z
outcome-what: "Lane editor: the server marks only the changed-on-disk 409 with stale: true and Reload from disk shows for that one alone. A save refused after Close or a repo switch, and a lane action refused after switching away and back, is named in a red line, with Open again for a save. The roadmap's refusal lines moved to shared/lib/refusals.svelte.ts, used by both pages. A file closed while its save lands stays closed."
outcome-why: "Typed lane text was thrown away by a Reload offered for any 409, a closed file opened again, and refusals arriving with no form open were dropped."
outcome-resolves: "DoD 1-5, each proven by browser tests in core/web/ui/e2e/move.e2e.ts and the Go test of the 409 answers. Checked: concurrency (newest send per key decides), error paths (every write refusal ends under the file, in msg or in a line), unusual input (moved id, taken id), permissions (no new input trusted)."
review-summary: "The server now marks one kind of refused lane save, the file changed on disk, with stale: true. Only then does the lane editor offer 'Reload from disk'. Any other refusal shows its reason under the text and leaves the text alone. A file closed while its save is out stays closed. A refusal that arrives after Close, or after switching to another repository and back, stands as a red line on the page; for a file save the line has 'Open again', which brings back the typed text and the reason. The red-line code was taken out of the roadmap page into one shared file that both pages use; the roadmap behaves as before."
review-gaps: |-
  note: limit: a lane save or action refused while another repository is shown is told nowhere, also not on coming back, and the typed text is gone; the goal sentence promises more, the definition of done and the notes accept this
  note: limit: switching the repository clears a red line that still offers Open again, and its text with it (LaneEditor.svelte, refusals.clear() in the repo effect)
  note: elsewhere: LaneEditor.svelte act() and save() - a refusal answered after the Settings page was left is told nowhere, there before this change
  note: elsewhere: LaneEditor.svelte act() and save() - a lane write that landed with a warning (message_error, such as a catalogue copy that failed) says nothing after a switch away and back, there before this change
  note: elsewhere: internal/cli/web_config.go SaveLaneFile - the version check and the write are guarded per repository only, so two repositories saving the same per-user lane file within milliseconds can overwrite each other; by reading, not reproduced, there before this change
test-verdict: "pass: gates at adf71c7e green: go test -race -p 2 ./... 42 packages ok RC=0; e2e 136/136 Chromium and 136/136 Firefox; npm test 478/478; go vet, gofmt, windows cross vet+build clean; dist unchanged after npm run build; DoD 1-5 verified (named browser and Go tests run green); HTTP on a scratch board: stale lane save 409 with stale true, id change, taken id and existing id 409 without it, file unchanged by refusals, 20 rounds of two same-version saves each gave one 200 and one 409 stale; proof line numbers stale (note)"
hunt-verdict: "pass: bughunt done at adf71c7e, 1 change (edge, no blocker: a repo switch drops the 'Open again' line), 2 pre-existing (notes, one a millisecond window between two repos saving the same per-user lane file)"
review-verdict: "accept: all five definition-of-done items hold; the lane editor browser tests ran green again on a fresh build of adf71c7e; no blocker"
review-round: 1
review-verdict-gaps: |-
  note: limit: a lane save or action refused while another repository is shown is told nowhere, also not on coming back, and the typed text is gone; the goal sentence promises more, the definition of done and the notes accept this
  note: limit: switching the repository clears a red line that still offers Open again, and its text with it (LaneEditor.svelte, refusals.clear() in the repo effect)
  note: elsewhere: LaneEditor.svelte act() and save() - a refusal answered after the Settings page was left is told nowhere, there before this change
  note: elsewhere: LaneEditor.svelte act() and save() - a lane write that landed with a warning (message_error, such as a catalogue copy that failed) says nothing after a switch away and back, there before this change
  note: elsewhere: internal/cli/web_config.go SaveLaneFile - the version check and the write are guarded per repository only, so two repositories saving the same per-user lane file within milliseconds can overwrite each other; by reading, not reproduced, there before this change
review-check: |-
  1. Run jaira web, open Settings, go down to Lanes and press Edit on the first lane.
  2. Change its id: line to something-else and press Save. A red text says the lane keeps its id, your text is still there, and there is no Reload from disk button.
  3. Put the id back. Change the same file in another editor and save it there.
  4. Press Save in the browser. The red text says the file changed since you opened it, and Reload from disk is there now.
  5. Press Reload from disk. The text from the other editor is shown.
  Close during a running save is too fast to hit by hand; the browser tests 'Close while a save is out keeps the file closed' cover it.
---

# Web lane editor: a refused or closed save loses text or is told nowhere

## Definition of Done

- [x] 'Reload from disk' is offered only when the file did change on disk; another refusal shows its reason and keeps the typed text; browser test for an edit and for a new lane
  proof: core/web/ui/e2e/move.e2e.ts:1734 'Reload from disk stands only beside a file that changed on disk', core/web/ui/e2e/move.e2e.ts:1755 'a new lane with an id the board has keeps its text'; internal/cli/web_config_test.go TestWebLaneFileSaveRefusalsLeaveTheFileAlone, TestWebNewLaneRules
- [x] Close while a save is out keeps the file closed, and a refusal that arrives after it is shown on the page; browser test
  proof: core/web/ui/e2e/move.e2e.ts:1767 'Close while a save is out keeps the file closed' (landed and refused)
- [x] npm test and npm run e2e green; dist rebuilt from source; release note line in core/release/notes/<ID>.md
  proof: npm test 478/478; npm run e2e 129/129 Chromium and Firefox; dist rebuilt; core/release/notes/7SM3HX.md
- [x] a lane action or a lane file save that is refused after a switch to another repository and back is named on the page; while the other repository is shown nothing appears there; browser test
  proof: core/web/ui/e2e/move.e2e.ts:1794 'a move|save refused after a switch away and back is named on the page'; silence on the other repo: 'a late move|Save refusal of a repo left behind changes nothing in the lane editor'
- [x] the text of a save refused after Close is not lost: its line has 'Open again', which shows the file with the typed text and the reason; browser test
  proof: core/web/ui/e2e/move.e2e.ts:1767 and :1794, Open again shows the typed text and the reason

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Server says which 409 means 'changed on disk'. core/web/web.go: beside ErrConflict add ErrStale = fmt.Errorf("%w", ErrConflict) (same text, still ErrConflict, so the status stays 409); writeError builds a map[string]any and adds "stale": true when errors.Is(err, ErrStale). internal/cli/web_config.go SaveLaneFile: only the 'the lane file changed since you opened it' refusal wraps web.ErrStale instead of web.ErrConflict. Say 'refused 409 with stale: true' in the comments at LaneFile in core/web/config.go. Touch no other 409.
- [x] Go test in internal/cli/web_config_test.go, TestWebLaneFileSaveRefusalsLeaveTheFileAlone: ans["stale"] is true for the old version (both places) and absent for the two moved ids; and for POST /lane-editor/new with the id of a lane on the board (409) it is absent.
- [x] core/web/ui/src/shared/api/http.ts: HttpError gets a third field stale (constructor parameter, default false), request() passes body.stale === true. One test in http.test.ts: a 409 with stale:true rejects with { status: 409, stale: true }, one without it with stale false.
- [x] Move the refusal lines of YGCASV out of core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte into the new file core/web/ui/src/shared/lib/refusals.svelte.ts, export createRefusals(). State: lines = $state<Record<string, { what: string; why: string; again?: () => void }>>({}) and asked, a plain Record<string, number>. It returns: a getter lines; clear() empties lines and leaves asked; dismiss(key) deletes the line; send(key) raises asked[key], deletes lines[key] and returns tell(what, why, again?), which sets lines[key] only while its number is still asked[key]. Move the comment that explains the rule along with it. RoadmapPage uses it: dialogWrite calls const tell = refusals.send(`${repo}/${key}`) where it raised the counter and deleted the line, and tell(what, message(e)) where it set refused[key]; the switch effect calls refusals.clear(); the each block reads refusals.lines and dismiss(key). Nothing on the roadmap may behave differently: its e2e tests stay unedited and green.
- [x] core/web/ui/src/widgets/lane-editor/ui/LaneEditor.svelte: const refusals = createRefusals(); clear() in the repo effect. Show the lines directly above the msg line: <p class="error" role="alert">{what} failed: {why}</p> with a Dismiss button and, when again is set, an 'Open again' button (disabled while edit is open or busy) that calls again() and dismiss(key).
- [x] core/web/ui/src/widgets/lane-editor/ui/LaneEditor.svelte act(): new first parameter what, a text that names the whole change, also used as key (`${repo}/${what}`): 'Move <id> left|right', 'Publish <id>', 'Refresh <id>', 'Remove <id>', 'Add <id>', 'Adopt <folder>/<id>', and 'Adopt <folder>/<id> over yours' for overwrite. All seven call sites. const tell = refusals.send(key) before the request; in catch: mine === visit sets msg as today, else tell(what, message). shown.write returns null and throws nothing while another repo is shown, so nothing extra is needed for that case.
- [x] core/web/ui/src/widgets/lane-editor/ui/LaneEditor.svelte save(): key `${repo}/save/${cur.mode}/${cur.id}/${cur.content}`, what 'Save <id>' or 'Create a new lane'; tell = refusals.send(key). On success keep onwrite() and the msg line, but set edit only while edit === cur (it is null after Close). In catch read const st = err instanceof HttpError && err.stale; if edit === cur: editError and stale = st as today; else tell(what, why, () => { edit = cur; editError = why; stale = st; }). Drop the 'mine !== visit' return from catch only: a switch sets edit to null, so edit === cur already covers it. Leave the finally as it is. Close stays edit = null. Correct the comment at 'let visit': it moves on a repo change and when the page is left, not on Close.
- [x] core/web/ui/e2e/move.e2e.ts, after 'a move still out when the repo is left is shown on coming back'. The existing 'Reload answer' case answers the PUT with { error: 'changed' }: add stale: true there, or its Reload button never shows. New tests: (1) 'Reload from disk stands only beside a file that changed on disk': edit the first lane, change its id line, Save: alert holds 'keeps its id', no Reload button, the textarea still holds the typed text; put the id back, change the file through the API from another tab (GET file, PUT with its version, like moveElsewhere), Save: alert and Reload button. (2) 'a new lane with an id the board has keeps its text': New lane…, a valid lane text with an existing id, Create: alert 'already part of this board', no Reload button, text kept. (3) Close while a save is out, once landed and once refused (holdBack, refuse true): #lane-file stays absent; landed: 'saved <id>' is shown; refused: 'Save <id> failed: refused' is shown, 'Open again' brings the typed text back, Save without the route lands and the line is gone. (4) for a move and for a save: hold it, toTwo, toOne, refuse it: the line is on the page. Put every changed lane file and order back at the end of the test: all tests share one repository.
- [x] core/release/notes/7SM3HX.md, one line, an instruction: read the red line in the lane editor after closing a lane file that is still being saved; Open again brings the text back; Reload from disk now stands only beside a file that did change on disk. Then npm test, npm run build (dist from source), go build with the new dist, npm run e2e in Chromium and Firefox, go test ./core/web ./internal/cli.

## Progress
- **2026-12-22 14:43 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50. One dispatcher and one worktree (feat/7sm3hx, base bd43c45c) for 7SM3HX, XBXT15, 739NXS, 6ZEWGE, 8YD0P2, KK1RZX, in that order.
- **2026-12-22 14:48 · Kinan** — Planned. Decisions and why:
- 'File changed on disk' is told by a flag, "stale": true, in the 409 answer. SaveLaneFile answers 409 for three things today (old version, id of another lane, id changed) and NewLane for two. Matching text breaks on the next rewording. Status 412 would also do, but the API and its tests promise 409.
- Refusal lines: one rule, YGCASV's, moved to shared/lib/refusals.svelte.ts and used by both pages. The key names everything the request sends, so only the same change sent again ends a line (its note of 13:42).
- The open point of 0Z7V07 (refused after switching away and back) falls out of the same fix and is a definition-of-done item now. While the other repo is shown it stays silent: that is definition of done 1 of 0Z7V07.
- 'Open again' is added because the goal says typed text survives a refused save, and Close would otherwise throw it away.
Left as it is, same limit as YGCASV: a refusal that arrives while another repo is shown, or after the Settings page was left, is told nowhere.
Seen, not touched: Edit or New lane pressed while another file is open replaces its unsaved text without asking.
Edges: two saves at once cannot happen (busy), except after a switch and back; empty and over-large text are 400 and keep the text; CRLF is untouched; permissions do not apply (loopback page).
- **2026-12-22 15:12 · Kinan** — New browser tests: 6/6 green on the new binary, 6/6 red on a binary built from bd43c45c. Scope presses to the lane editor in e2e: the settings above have a Save of their own. Not fixed, seen by reading: leaving the Settings page unmounts the editor, so a refusal arriving after that is still not told (older than the branch); Reload pressed and then Save before it answers ends with the save told as a line with Open again.
- **2026-12-22 15:31 · Kinan** — critique: no blocker, on to optimize. For optimize, wording only: core/release/notes/7SM3HX.md must say 'or switch repositories and come back while a change is still being saved'. Today it promises a red line after every switch, but an answer that arrives while the other repository is shown is told nowhere.
Left alone, standing on the planning note of 14:48 and the plan's 'same limit as YGCASV': that silence, and that a repo switch clears a line with Open again.
Checked by reading: Open again while busy, with another file open, after a switch and back, text typed after Save was pressed, the changed-on-disk flag on reopen. No text lost in these.
- **2026-12-22 15:31 · Kinan** — Accepted limit, for the person at signoff: a lane file save that is refused while another repository is shown is told nowhere and its text is gone, and switching the repository clears a line that still offers 'Open again'. Same limit as YGCASV; switching with an open editor drops its text on master too. Not fixed here.
- **2026-12-22 15:32 · Kinan** — Correction to the note before: not master (the web lane editor does not exist there) but bd43c45c, the base of this branch, already closes an open editor and drops its text on a repository switch (LaneEditor.svelte:42 there).
- **2026-12-22 15:46 · Kinan** — bughunt: change: core/web/ui/src/widgets/lane-editor/ui/LaneEditor.svelte:52 (refusals.clear in the repo effect), also shared/lib/shown.ts:48 - edge, not a blocker. class: the typed text kept for a refused save lives only while its repo stays shown; example: close the file while Save is out, the red line with 'Open again' appears, switch to another repo and back: line and text are gone. Second case, as the release note words it ('and come back'): answered while another repo is shown and never switched back, nothing is said (shown.write answers null). ran: read
- **2026-12-22 15:46 · Kinan** — bughunt: pre-existing: core/web/ui/src/widgets/lane-editor/ui/LaneEditor.svelte:75 and :149, also pages/roadmap/ui/RoadmapPage.svelte:128 - class: a refusal answered after its page was left is told into the destroyed component's state, so nobody sees it; example: Save a lane file the server refuses, leave Settings before the answer: nothing is said, on return the file is unchanged. Silent before the change too; the comment at LaneEditor.svelte:33 says page-gone refusals are covered, which they are not. ran: read (App.svelte renders SettingsPage only while route.view is settings)
- **2026-12-22 15:46 · Kinan** — bughunt: pre-existing: internal/cli/web_config.go (SaveLaneFile: version check, then WriteAtomic) - DATA LOSS class, narrow window: read-check-write of a lane file in the per-user catalogue is guarded by w.mu only, which is per repository; no file lock as PatchSettings takes for the default board. example: two tabs on two repos save the same built-in override within milliseconds, both pass the version check, the second overwrites the first with no stale refusal. ran: read
- **2026-12-22 15:46 · Kinan** — hunt report: 3 findings, 1 change (edge), 2 pre-existing (one data-loss class) | read whole: web/config.go web.go http.ts refusals.svelte.ts shown.ts LaneEditor RoadmapPage SettingsPage draft.svelte.ts draft.ts edit/{checklist,set,tags,file}.go cli/{web_write,web_config,web_late}.go milestone/write.go | not read: test and e2e files, built ui/dist; nothing executed, all findings are by reading
- **2026-12-22 15:46 · Kinan** — bughunt: done at adf71c7e - 3 findings (1 change, 2 pre-existing), first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/7SM3HX.md core/web/config.go core/web/ui/dist/assets/index-BhGIXITi.js core/web/ui/dist/assets/index-mD6jx7Jc.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/shared/api/http.test.ts core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/lib/refusals.svelte.ts core/web/ui/src/widgets/lane-editor/ui/LaneEditor.svelte core/web/web.go internal/cli/web_config.go internal/cli/web_config_test.go
- **2026-12-22 15:59 · Kinan** — testing: note: edge: class: proof lines that name line numbers go stale with a base merge; example: DoD proofs cite move.e2e.ts:1734/1755/1767/1794, the tests stand at 1836/1857/1869/1896 at adf71c7e (all found by name and green); fix: cite test names only. Not a blocker.
- **2026-12-22 16:04 · Kinan** — review: done at adf71c7e
- **2026-12-22 16:07 · Kinan** — bughunt: done at ece19097 - nothing of this ticket changed since adf71c7e (of its files only ui/dist and 739NXS's new test in e2e/move.e2e.ts differ); files: core/release/notes/7SM3HX.md core/web/config.go core/web/ui/dist/assets/index-BhGIXITi.js core/web/ui/dist/assets/index-mD6jx7Jc.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/shared/api/http.test.ts core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/lib/refusals.svelte.ts core/web/ui/src/widgets/lane-editor/ui/LaneEditor.svelte core/web/web.go internal/cli/web_config.go internal/cli/web_config_test.go
- **2026-12-22 16:21 · Kinan** — report: six tickets 7SM3HX, XBXT15, 739NXS, 6ZEWGE, 8YD0P2, KK1RZX built on feat/7sm3hx, head ece19097, contains umbrella 265ff936 | all in signoff, context 191k of 1000k, cache warm 60 min after the last answer | open: nothing blocks; limit: a lane save refused while another repository is shown loses its text silently, see review-gaps
- **2026-12-22 16:34 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
