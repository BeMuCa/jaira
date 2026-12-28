---
id: 01MADC2JRHJ4TFZV2W4T7JB5TH
title: "Web roadmap page shows the previous repo's milestones after a late write answer"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: A write answer on the web roadmap page is applied only to the repo it was sent for.
context: |-
  After switching repos, the roadmap page can show the other repo's milestones until the next live change.
  Where: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte, the write at about line 91 applies its answer without checking the shown repo; reading++ above it also discards the new repo's own read. activatePlus (about line 111) has the same gap, read from the code only.
  Seen: two repos, POST .../colour stalled, 'Next colour' in repo one, switch to repo two: address says repo2, page shows repo1's milestones.
  Older than 8BKBNK (blame 1a38b1dd), found by its bug hunt.
definition-of-done: "A write answer for a repo or board no longer shown changes nothing on screen, for every write of the roadmap page; a node or browser check covers the colour write and activatePlus"
tags:
  - web
blocked-by: []
related: []
follows: 01MA7AB4MYB8N2TQ1GMJ8BKBNK
commits:
  - 717f903d6165d621257dda5a8fcb946514fa56b1
  - 2ac30444cf403b40e4c5992d78b0de56dd75e842
  - 4e9f25c58a7ad9617cdfc654c10f9e3f362c09c0
  - e510804449ac0ace884e1acbba930436c87dca42
  - e11249cf9a19893cce3131b1dfca41ee71342f74
  - 6517b0ef7f84b29a3b365b8e089d5067121178df
  - f69cec7cfb48893c6bb7acc1ce8e3073d79ec7bd
created-at: 2026-12-21T22:38:08Z
updated-at: 2026-12-22T14:24:08Z
updated-by: Kinan
claimed-by: DZQ75T-941437
claimed-at: 2026-12-22T08:12:41Z
outcome-what: "RoadmapPage.svelte reads and writes through createShown; a repo switch resets selection, drawer, notice and dialog; a 'turn' counter keeps a late answer or refusal away from a dialog asked for since. 15 browser tests, dist, release note."
outcome-why: "A write or [+] answer arriving after a repo switch showed the previous repository's milestones, dialog or message."
outcome-resolves: "Late answers for a repo no longer shown change nothing; dialogs and drawer close on a switch; every write and activatePlus covered by browser tests that failed on the old page. npm test, e2e on both browsers, go vet and go test -race pass."
review-summary: "The roadmap page now reads and writes through the same helper as the Settings page (shared/lib/shown.ts). Switching repos empties the graph at once, closes an open dialog and the drawer, and clears the message line. An answer or refusal of a change sent for the repo left behind changes nothing on screen; the shown repo is only read again. A second counter, turn, moves whenever a dialog is opened, asked for or closed, so a late answer cannot close, fill or replace a dialog opened since, also when the person went to the other repo and came back."
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: core/web/ui/src/shared/lib/shown.ts:51 - a change refused after a switch to another repo is said nowhere, Next colour included; definition of done 1 asks for exactly that
  note: elsewhere: RoadmapPage.svelte:177 - a change refused after its dialog was closed in the same repo is reported nowhere, there before this change (YGCASV)
test-verdict: "pass: npm test 462/462, build with no dist diff, go build/vet and go test ./... -race rc=0 (42 packages), e2e 72/72 on Chromium and Firefox with a fresh binary; check-ticket-commits red on 6e724f62 only (known); DoD 1-3 verified in tree and tests: all five writes and activatePlus covered; notice clearing on a switch has no committed test, checked with a scratch browser test (Chromium, passed); server code unchanged"
hunt-verdict: "pass: bughunt done at 4e9f25c5, 0 change, 1 pre-existing (write refused after its dialog closed is reported nowhere; note for the person)"
review-verdict: "accept: all three definition-of-done items hold in code and browser tests for all five writes and the [+]; no defect of this change found"
review-round: 2
review-verdict-gaps: |-
  note: limit: core/web/ui/src/shared/lib/shown.ts:51 - a change refused after a switch to another repo is said nowhere, Next colour included; definition of done 1 asks for exactly that
  note: elsewhere: RoadmapPage.svelte:177 - a change refused after its dialog was closed in the same repo is reported nowhere, there before this change (YGCASV)
review-check: |-
  1. Start the page of this build with jaira web in a repository that has a board, with a second repository listed under Repositories in the left bar. Use boards you may change: these steps save real values. Both need a milestone on the roadmap.
  2. Click Roadmap in the left bar, then click a milestone. A drawer opens beside the graph.
  3. Press F12, open Network, set throttling to '3G'.
  4. Click 'Next colour' and at once click the other repository on the left. Its roadmap comes; the first repository's milestones, drawer and messages do not come back, also not after ten seconds.
  5. Go back to the first repository, click a milestone, click Edit, then Save, and at once press the browser's Back button. The dialog closes; the page you land on stays as it is when the late answer arrives.
  6. Set throttling back to 'No throttling'.
---

# Web roadmap page shows the previous repo's milestones after a late write answer

## Definition of Done

- [x] A write answer for a repo or board no longer shown changes nothing on screen, for every write of the roadmap page; a node or browser check covers the colour write and activatePlus
  proof: e2e/move.e2e.ts 'a late colour answer|refusal ...' and 'a late [+] answer|refusal of a repo left behind opens nothing', 70/70 Chromium and Firefox; RoadmapPage.svelte write() via createShown. Board: the page has no board prop and /api/repos/<repo>/roadmap takes none
- [x] npm test and npm run e2e green; dist rebuilt and a release note line added
  proof: npm test 442/442, npm run e2e 70/70 Chromium and Firefox, npm run build leaves dist unchanged, core/release/notes/7JB5TH.md
- [x] a repo switch closes an open roadmap dialog and drawer and clears the notice; the late answer or refusal of a dialog that is gone never closes, fills or opens another one; browser test
  proof: e2e/move.e2e.ts 'a repo switch closes the <create|edit|connect|remove> dialog ...', 'a late answer|refusal leaves the dialog opened after coming back as it is', 'a late [+] answer does not replace a form opened meanwhile'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Start after CF12T1 is committed: core/web/ui/src/shared/lib/shown.ts (createShown) is the only repo check this ticket uses; the counter in step 6 is about dialogs, not repos. If createShown does not fit, change shown.ts and its test, not the page
- [x] Browser tests in core/web/ui/e2e/move.e2e.ts (red), beside the CF12T1 one and with its repoTwo(), a milestone placed in each repo: 'Next colour' stalled in repo one, switch, let through: repo two's milestone stays and repo one's never shows; the same with a refusal: no notice; a [+] whose GET roadmap/connectable is stalled, answered and refused: no dialog and no notice on repo two
- [x] Browser test (red) for the writes with a dialog, as one table over create, edit, connect and remove: send, stall, switch by browser back/forward: the dialog closes; let through: nothing on repo two changes. One case more for repo one, two, one: a dialog opened after coming back stays open with its text when the old answer arrives
- [x] RoadmapPage.svelte: replace reading, reload() and the body of write() by createShown(fetchRoadmap, ...). Its state callback calls take(d) for data, sets data to null for none, and sets loadError. The effect on refresh and repo calls shown.load(repo). write() sets notice from push_error only when the answer is not null
- [x] RoadmapPage.svelte: an effect on repo alone, placed before the reading one, resets sel to { kind: 'bubble', id: '' }, detail, notice and calls close(), so no dialog, drawer or notice of the previous repo stays
- [x] RoadmapPage.svelte: one counter 'turn', raised by close(), openEdit(), askRemove() and the start of activatePlus(). activatePlus() returns after its await, in both the answer and the error path, when turn moved. submit(), pick() and remove() take turn before the write and set sel, dialogError or close() only when it is unchanged. The n key needs no change: it opens the form only at stage 'choose'
- [x] Release note core/release/notes/7JB5TH.md, one line: on the web roadmap a late answer no longer shows the previous repository's milestones, opens its dialog or leaves its message after a repository switch
- [x] Rebuild dist from source (npm run build in core/web/ui), then npm test, a fresh binary, npm run e2e and go test ./... -race; one commit fix(7JB5TH) with sources, dist, note and ticket file

## Progress
- **2026-12-22 07:25 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send --to term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50)
- **2026-12-22 07:30 · Kinan** — pre-process: each place on RoadmapPage where something can arrive late, using createShown from CF12T1 (its note has the sketch).
Colour, create, edit, connect, remove answer after a switch: write() returns null; no data, sel, notice or close, and the new repo's own read is not cancelled.
Refusal after a switch, or a switch during the read after a refusal: write() returns null instead of throwing; no notice, no dialogError.
Read on open or on a live change: dropped by load(). New: the graph is emptied at the switch, so repo one's milestones never stand under repo two's address.
activatePlus answer or error: not a write, so 'turn' guards it. That also stops a late answer from replacing a form opened meanwhile, or an older [+] from replacing a newer one.
Dialogs across a switch: the modal blocks clicks but not browser back/forward. The switch closes them; a form sent to repo two with repo one's milestone id would be wrong.
Why 'turn' beside the repo check: repo one, two, one. The answer then belongs to the shown repo and is applied, but its dialog is gone and close() would take away another one. Same with Escape and a new dialog in one repo.
Two quick colour steps: the older answer after the newer is dropped, then the page reads again.
Board: the page has no board prop and /api/repos/<repo>/roadmap takes none; every board of a repo shows the same roadmap, so a board switch leaves nothing stale. Say this as the proof for 'or board'.
Input classes: an empty roadmap (sel settles on nothing, as today), a write refused halfway (a rename landed: read again, as today), two writers (live read). Encoding, Windows, permissions: untouched, the server does not change.
Browser tests go into e2e/move.e2e.ts: npm run e2e names that one file and its server and page setup is not exported. Place them last before 'no page error', because the second repo stays in the running server.
- **2026-12-22 08:09 · Kinan** — Deviations from the plan: activatePlus() now returns whether it opened its dialog and the n key uses that (a returned-early n would otherwise open the form on a newer [+]). repoTwo() in e2e/move.e2e.ts now takes repo one's key from /api/repos: read off the address it was repo two after an earlier test, so a switch switched nothing. roadmaps() unplaces earlier rounds' milestones: Firefox cannot scroll to targets in a wide SVG. Concurrency, error path (refusal, late refusal), empty roadmap checked; server and permissions untouched.
- **2026-12-22 08:13 · Kinan** — critique, round 1, on 717f903d: three small fixes, no change of behaviour. Commit them as fix(7JB5TH).
1. core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:95 casts the answer with 'as Written | null', because write() in core/web/ui/src/shared/lib/shown.ts:42 forgets the type it was given. Change shown.ts to 'async write<W extends T>(fn: () => Promise<W>): Promise<W | null>' and its 'let data: T' to 'let data: W'; then drop the cast and its brackets on line 95. SettingsPage needs no change.
2. core/web/ui/e2e/move.e2e.ts, test 'a settings answer of a repo left behind is dropped, and the switch empties the page' (lines 1079-1102): builds two request gates by hand (gate, readGate, holdReads, page.route, answered), the job of holdBack() further down in the same file. Move holdBack() above that test and use it twice: holdBack('PATCH', /\/settings$/) before the save, holdBack('GET', /\/settings$/) right before the model is picked. Release the GET after the check that the page is empty, the PATCH once #set-days is back. Keep every assertion.
3. core/release/notes/7JB5TH.md: 'no longer shows ..., opens its dialog or leaves its message' can be read as if it now opens the dialog. Replace the line with: - Switch repositories on the web roadmap while a change is still being saved: the page now shows only the new repository, closes an open dialog and drawer, and drops the late answer.
Judged and let stand, do not change: the turn counter in RoadmapPage.svelte. It is needed beside the repo check (repo one, two, one; Escape and then another dialog; a late [+] over an open form), and one number is its simplest form. The two effects stay two: one runs on a repo switch only, the other on every live change. The browser table of four writes, each answered and refused, is what definition of done 1 and 3 ask for.
After the fix: npm test, npm run check if there is one, npm run build (types only, dist should not change), npm run e2e.
- **2026-12-22 08:22 · Kinan** — critique and optimize, round 2, on 4e9f25c5: all three findings of round 1 are fixed as written, nothing new.
shown.write returns the type it was given and the cast in RoadmapPage.svelte is gone. The settings browser test uses holdBack() twice with every assertion kept; the GET gate lets the PATCH fall through to its own gate. The release note is the agreed line.
Merge 2ac30444: RoadmapPage, SettingsPage and shown.ts are untouched by it. live.ts now reads again on every open of the event stream, so the roadmap may read once more; an older read is dropped by shown.load, so nothing changes on screen.
Not run here: tests, build and e2e, that is testing's part.
- **2026-12-22 08:26 · Kinan** — bughunt: pre-existing: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:177 - class: a write refused after its dialog was closed is reported nowhere, so the person takes it for done; also pick() :156 and create/edit through MilestoneForm.svelte:35 (the form is gone), those by reading. Example: Remove from roadmap, Remove, Escape while the request is out, server answers 409: no text anywhere on the page. blame: the catch is 1a38b1dd2 (before the ticket); the turn check of 717f903d6 on the same line only changes where the lost text went. ran: scratch playwright script, same result in the build before the ticket
- **2026-12-22 08:26 · Kinan** — hunt report: 1 finding, pre-existing, note on 7JB5TH; 5 more on CF12T1, one a blocker in the shared shown.ts/SettingsPage.svelte | modules read whole: SettingsPage.svelte, features/edit-settings (index, api, types, settings.ts), RoadmapPage.svelte, edit-milestone MilestoneForm and ConnectPicker, shown.ts with its test, live.ts, App.svelte wiring in part, internal/cli/web_config.go settings part; e2e/move.e2e.ts only the settings and roadmap tests; dist not read, only run. Live rereads while a colour or create write is out: tried in Chromium, nothing wrong | not checked: Firefox, the test suites (testing's part), LaneEditor.svelte. Not a blind hunt: the hunter had printed both tickets in full before reading the rule against it; every finding was confirmed on the code or in the browser
- **2026-12-22 08:26 · Kinan** — bughunt: done at 4e9f25c5 - 1 finding (0 change, 1 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/7JB5TH.md core/web/ui/dist/assets/index-71dv6kiU.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/shared/lib/shown.ts
- **2026-12-22 08:33 · Kinan** — dispatcher: the review waits. CF12T1 went back from testing (hunt blocker in the shared shown.ts); its fix changes shown.ts, so this ticket gets a new hunt line and its fresh review on the head after that fix. Testing also found that no committed test covers 'a repo switch clears the notice' (definition of done 3); it is added in the same round.
- **2026-12-22 08:50 · Kinan** — hunt report: 0 findings on 7JB5TH; one on CF12T1 (shown.ts:51) also reaches Next colour on the roadmap page | read as a diff since 4e9f25c5: shown.ts and its test, e2e; RoadmapPage.svelte is unchanged since and was followed only through its writes; settings.ts and SettingsPage.svelte belong to CF12T1 and were hunted there | ran in chromium: refused remove with the reread held, colour write landing after a repo switch, refused edit and resubmit, refused colour while a form is open: all right; not checked: Firefox, the test suite
- **2026-12-22 08:50 · Kinan** — bughunt: done at e5108044 - 0 findings (0 change, 0 pre-existing) in 11 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/7JB5TH.md core/web/ui/dist/assets/index-2YDn6Sm-.js core/web/ui/dist/assets/index-71dv6kiU.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/edit-settings/index.ts core/web/ui/src/features/edit-settings/model/settings.test.ts core/web/ui/src/features/edit-settings/model/settings.ts core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/pages/settings/ui/SettingsPage.svelte core/web/ui/src/shared/lib/shown.test.ts core/web/ui/src/shared/lib/shown.ts
- **2026-12-22 08:53 · Kinan** — testing: gates at e5108044: npm test 468/468, build with no dist diff, go build/vet and go test ./... -race rc=0 (42 packages), e2e 74/74 on Chromium and Firefox with a fresh binary; check-ticket-commits red on 6e724f62 only (known); bughunt done at e5108044, 0 findings.
- **2026-12-22 08:56 · Kinan** — review: done at e5108044 - read RoadmapPage.svelte, shown.ts and the edit-milestone dialogs whole; the CF12T1 fix-now round touches SettingsPage.svelte only, nothing here
- **2026-12-22 09:13 · Kinan** — hunt report: 0 findings on 7JB5TH; what the shared hunt found is in the settings page and is noted on CF12T1 | read whole: SettingsPage.svelte, edit-settings/model/settings.ts, shared/lib/shown.ts; read as a diff since e5108044: move.e2e.ts; RoadmapPage.svelte has no change since then; the committed dist is identical to a fresh vite build of e11249cf | not checked: Firefox; the test suite was not run, another agent has it
- **2026-12-22 09:13 · Kinan** — bughunt: done at e11249cf - 0 findings (0 change, 0 pre-existing) in 12 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/7JB5TH.md core/web/ui/dist/assets/index-2YDn6Sm-.js core/web/ui/dist/assets/index-71dv6kiU.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/edit-settings/index.ts core/web/ui/src/features/edit-settings/model/settings.test.ts core/web/ui/src/features/edit-settings/model/settings.ts core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/pages/settings/ui/SettingsPage.svelte core/web/ui/src/shared/lib/shown.test.ts core/web/ui/src/shared/lib/shown.ts
- **2026-12-22 09:23 · Kinan** — testing: gates at e11249cf: npm test 468/468, build with no dist diff, go build/vet and go test ./... -race rc=0 (42 packages), e2e 77/77 on Chromium and Firefox with a fresh binary; check-ticket-commits red on 6e724f62 only (known); bughunt done at e11249cf, 0 findings.
- **2026-12-22 09:25 · Kinan** — report: web roadmap drops late answers after a repo switch and closes dialog, drawer and notice; uses shown.ts from CF12T1 | signoff, gates and hunt at e11249cf, context 184k of 1000k, cache warm 60 min | open: nothing; follow-up YGCASV
- **2026-12-22 14:24 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
