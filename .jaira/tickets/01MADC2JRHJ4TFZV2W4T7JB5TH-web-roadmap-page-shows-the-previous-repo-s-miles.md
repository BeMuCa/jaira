---
id: 01MADC2JRHJ4TFZV2W4T7JB5TH
title: "Web roadmap page shows the previous repo's milestones after a late write answer"
status: critique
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
commits: []
created-at: 2026-12-21T22:38:08Z
updated-at: 2026-12-22T08:09:59Z
updated-by: Kinan
claimed-by: DZQ75T-3771844
claimed-at: 2026-12-22T07:25:49Z
outcome-what: "RoadmapPage.svelte reads and writes through createShown; a repo switch resets selection, drawer, notice and dialog; a 'turn' counter keeps a late answer or refusal away from a dialog asked for since. 15 browser tests, dist, release note."
outcome-why: "A write or [+] answer arriving after a repo switch showed the previous repository's milestones, dialog or message."
outcome-resolves: "Late answers for a repo no longer shown change nothing; dialogs and drawer close on a switch; every write and activatePlus covered by browser tests that failed on the old page. npm test, e2e on both browsers, go vet and go test -race pass."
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
