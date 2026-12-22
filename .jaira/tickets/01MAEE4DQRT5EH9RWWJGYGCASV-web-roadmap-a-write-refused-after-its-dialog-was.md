---
id: 01MAEE4DQRT5EH9RWWJGYGCASV
title: "Web roadmap: a write refused after its dialog was closed is reported nowhere"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: Whoever closes a roadmap dialog while its change is still being saved is told when the server refuses it.
context: |-
  What is wrong: close a roadmap dialog while its request is out, and a refusal from the server shows no text anywhere. The person takes the change for done.
  Where: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte remove(); by reading also pick(), and create/edit through MilestoneForm.svelte.
  Seen: Remove from roadmap, Remove, Escape while the request is out, server answers 409: no message on the page.
  Older than 7JB5TH (blame 1a38b1dd2), found by its bug hunt and reproduced in a browser on the build before that ticket.
  The page already has a notice line for messages without a dialog; the refusal could go there when the same repo is still shown.
definition-of-done: "a refusal of create, edit, connect or remove whose dialog was closed shows its text on the page while the same repo is shown; browser test"
tags:
  - web
blocked-by: []
related: []
follows: 01MADC2JRHJ4TFZV2W4T7JB5TH
commits: []
created-at: 2026-12-22T08:33:20Z
updated-at: 2026-12-22T13:42:46Z
updated-by: Kinan
claimed-by: DZQ75T-1165988
claimed-at: 2026-12-22T10:07:50Z
outcome-what: "Refusals are keyed by action and milestone ID instead of the shown label."
outcome-why: "After a rename the same change sent again had another key, so its old refusal stayed."
outcome-resolves: "Browser test with a rename in between passes in Chromium and Firefox; full run 116/116 other tests in both, npm test 476/476."
review-summary: "must fix: RoadmapPage.svelte pick() keys a refusal connect/<id> without the predecessor, so a refused connect after a is dropped when the same milestone is connected after c; put plus.after into the key and plus.where into the text, with a browser test"
round: 4
back-from: critique
back-by: lane
back-count: 1
review-gaps: "none to cut (read at ab54c23f). Considered and left: dialogWrite replaces three copies of the same turn check; refused beside notice and the not-queued lines, because each ends differently."
test-verdict: "pass: 65265fbc, clean clone: go vet ok, go test -race 42 packages ok, npm test 477/477, npm run build leaves dist unchanged, e2e 118/118 Chromium and Firefox. DoD 1-4 verified (e2e refused-dialog tests). Browser probe with a real server refusal after Escape: line on the page, stays through another write, not shown on repo two. Page change only, no new write."
hunt-verdict: "fail: bughunt done at 65265fbc, 1 change: an older refusal stays although a newer send of the same edit landed (definition of done 3)"
---

# Web roadmap: a write refused after its dialog was closed is reported nowhere

## Definition of Done

- [x] a refusal of create, edit, connect or remove whose dialog was closed shows its text on the page while the same repo is shown; browser test
  proof: core/web/ui/e2e/move.e2e.ts: 'a create|edit|connect|remove refused after its dialog was closed is told on the page'
- [x] npm test and npm run e2e green; dist rebuilt; release note line added
  proof: npm test 471/471, e2e 103/103 Chromium and Firefox; dist rebuilt; core/release/notes/YGCASV.md
- [x] the refusal on the page stays when another write succeeds meanwhile, until it is dismissed, the same change is sent again or another repo is shown; it never appears in a dialog opened since; browser test
  proof: e2e: 'a refusal on the page outlives another write ...', 'a refused change sent again after a rename ends its line'
- [x] a refusal whose dialog is still open shows in that dialog only, as before; browser test
  proof: core/web/ui/e2e/move.e2e.ts: 'a create|edit|connect|remove refused with its dialog open is told in the dialog only'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] RoadmapPage.svelte, state: add `let refused = $state<Record<string, string>>({})` below `notice`, comment "refusals whose dialog was closed, by the change they are about". Reset it with `refused = {}` in the effect that runs on another repo, beside `notice = ""`. Leave `notice` for push failures, colour refusals and [+] refusals as it is. Import `message` from @/shared/lib/message.
- [x] RoadmapPage.svelte, add `dialogWrite(what: string, fn: () => Promise<Written>): Promise<Written | null>` right after close() and labelOf(): keep `const mine = turn`, `delete refused[what]`, then try { const w = await write(fn); return mine === turn ? w : null } catch (e) { if (mine === turn) throw e; refused[what] = message(e); return null }. Comment: null means there is no dialog left to act on; a refusal is thrown only while its dialog is open. When another repo is shown, shown.write() already answers null, so nothing is noted then.
- [x] RoadmapPage.svelte, submit(): replace write() by dialogWrite() with what = `Create ${f.name}` or `Edit ${labelOf(id)}`; `if (!w) return;`, then select and close() as now. Drop its own `mine`. MilestoneForm.svelte does not change: it still shows what submit() throws.
- [x] RoadmapPage.svelte, pick(id) and remove(): use dialogWrite() with what = `Connect ${label}` and `Remove ${labelOf(id)}`; act (select, close()) only when it returned an answer; catch sets dialogError without a turn check. For pick take the label from plus.choices.find((c) => c.id === id)?.label ?? labelOf(id). Drop their own `mine`. Compute what before the await, because a label can change.
- [x] RoadmapPage.svelte, markup between loadError and notice: {#each Object.entries(refused) as [what, why] (what)} <div class="mark error" role="alert">{what} failed: {why} <button class="dismiss" onclick={() => delete refused[what]}>Dismiss</button></div> {/each}. Style .dismiss like .more in TicketPanel.svelte (font: inherit, no background, 1px var(--line) border, small padding). Use a div, not p.mark: existing tests read p.mark for the notice line.
- [x] core/web/ui/e2e/move.e2e.ts, untouched(): read `.mark` instead of `p.mark`, so the repo switch tests also prove that no refusal shows on the other repo. Add a helper `const refusals = () => page.locator(".mark.error")`.
- [x] e2e, loop over WRITES: test `a ${name} refused after its dialog was closed is told on the page`: roadmaps(), holdBack(method, path, true), send(m), press Escape, wait until modal().count() is 0, release(); refusals() has one entry that contains "failed: refused" and the name of the milestone (new-<a> for create, b for connect, a for edit and remove). Then Dismiss removes it.
- [x] e2e, loop over WRITES: test `a ${name} refused with its dialog open is told in the dialog only`: the same without Escape; modal().getByRole("alert") reads "refused" and refusals() is empty.
- [x] e2e, test "a refusal on the page outlives another write and goes when the change is sent again": remove refused after Escape as above; press Next colour in the drawer and wait for its answer: the refusal is still there. page.unrouteAll(), then Remove again and confirm: the refusal is gone and the dialog is closed.
- [x] e2e, existing test "a late refusal leaves the dialog opened after coming back as it is": also assert that the page then shows the refusal once, for the refuse case; the modal still has no alert.
- [x] Write core/release/notes/YGCASV.md, one line: - On the web roadmap, read the red line above the graph after you close a dialog while its change is still being saved: a change the server refuses is now named there until you dismiss it or make it again.
- [x] Run npm test and npm run build in core/web/ui, build the Go binary with the new dist, run npm run e2e with JAIRA_BIN in Chromium and in Firefox (JAIRA_E2E_BROWSER=firefox). Commit sources, dist, test, note and ticket file together as fix(YGCASV).

## Progress
- **2026-12-22 10:13 · Kinan** — Planning, shared by YGCASV and 63W0N2 (YGCASV first).
The notice area of RoadmapPage.svelte gets three kinds, because they end differently:
1. notice (exists): push failures, colour and [+] refusals. The next write replaces it.
2. refused (YGCASV, page state): a refusal whose dialog is gone. Ends by Dismiss, by sending the same change again, or by a repo switch.
3. not-queued warnings (63W0N2, the store of features/edit-ticket). End by Dismiss or a queued write of that milestone.
Why not put the refusal into notice, as the ticket context suggests: write() empties notice on every success, so a second write finishing just after would erase the refusal unseen.
Why turn tells that the dialog is closed: close() moves it, and Escape runs close() through the dialog close event.
Pressing Remove or Connect twice makes no false refusal: core/milestone Unplace and Connect accept the repeat, and MilestoneForm disables its button.
Left as it is: a refusal that arrives after a repo switch, or after the roadmap page was left, is dropped. 7JB5TH decided that for the switch, and the definition of done covers only the shown repo.
createShown.write is used by its present contract only: null after a repo switch, throws a refusal. If FXDNZS or AD3K6D changes shown.ts, check these two.
- **2026-12-22 11:48 · Kinan** — critique at 338c4c6f, round 1, must fix (definition of done 3, 'goes when the same change is sent again'): core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:134,140,179,188,211 keys a refusal by its shown text, which holds the label. Rename the milestone in between and the same change sent again has another key: Remove a refused after Escape, Edit a to a2, Remove a2 goes through, and 'Remove a failed' stays. Key it by what was asked and the milestone's ID (remove/<id>, edit/<id>, connect/<id>, create/<name>) and keep the text beside the reason as the value. Add a browser test with that rename. Let stand: three kinds of notice, because they end differently (planning note); colour and [+] refusals stay in notice; a refusal after a repo switch or after leaving the page is dropped (planning note); refusals in the edit-ticket store are not reused, they belong to a ticket's buttons.
- **2026-12-22 12:25 · Kinan** — Critique round 1 fixed: a refusal is keyed by what was asked and the milestone ID (create/<name>, edit/<id>, connect/<id>, remove/<id>); the shown text is the value. Test: 'a refused change sent again after a rename ends its line'.
- **2026-12-22 12:39 · Kinan** — critique at ab54c23f, round 2: the finding of round 1 is fixed. A refusal is keyed by action and milestone ID, its text is only the value, and the browser test renames in between. No new finding.
- **2026-12-22 13:00 · Kinan** — bughunt: change: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:119-129 - class: a refusal line is cleared only when the same ask is sent, not when a later send of it succeeds; example: save milestone edit (slow push), close the dialog, save it again with a corrected name before the first answer: the first refusal arrives after the second send, and 'Edit X failed' stays on the page although the second one landed. Narrow timing, not a blocker. read.
- **2026-12-22 13:00 · Kinan** — hunt report: 1 finding (1 change, not a blocker), note on YGCASV | read whole: RoadmapPage.svelte | not checked: test files, e2e, spec doc and release notes not read; no browser run, UI timing findings are by reading
- **2026-12-22 13:01 · Kinan** — bughunt: done at 65265fbc - 1 finding (1 change, 0 pre-existing), first hunt; concurrency, error paths, input, permissions checked; files: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte
- **2026-12-22 13:08 · Kinan** — Dispatcher: the bughunt change note is fixed in the round T6WC9A needs anyway. The newest send of a change decides: a refusal of an older send of the same key is dropped when a newer send of it has started. Browser test: edit, close, edit again with another name, answer the first with a refusal after the second was sent; no 'Edit X failed' stays once the second landed, and a refusal of the second still shows.
- **2026-12-22 13:20 · Kinan** — Bughunt change note fixed: dialogWrite counts sends per repo and key; a refusal of an older send is dropped. Test: 'a refusal of an older send is dropped, and the newer one lands / is refused too'.
- **2026-12-22 13:21 · Kinan** — critique at 14c52ae4, must fix (definition of done 1 and 3): core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte, pick(), key connect/<id>. The key leaves out where the milestone is connected. Connect on a placed milestone adds an arrow and keeps the others (core/milestone/roadmap.go Connect), so 'connect b after a' and 'connect b after c' are two changes, not one sent twice.
Failure: at the [+] after a pick b, press Escape while it is saved, at the [+] after c pick b. The first is refused after the second was sent: since 14c52ae4 that refusal is dropped, the second one lands, and nobody is told that the arrow from a is missing. If the first refusal came earlier, the second send already deleted its line; that part is older and came from the key this lane proposed in round 1.
Fix: put the predecessors into the key, connect/<id>/<plus.after joined>, and the place into the text (plus.where), so that two such lines can be told apart. Browser test: two connects of one milestone at two [+], the first refused after the second was sent, its line shows and stays when the second lands.
Checked and fine: a refusal of the newest send is always shown, on the page or in its open dialog; the counter is kept per repository, so a switch and back neither drops the newest refusal nor mixes two checkouts; create, edit and remove keys name one change each (an edit sends all its fields). No suite was run, the failure is by reading.
- **2026-12-22 13:21 · Kinan** — bughunt: change: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:120-131 - class: 'a newer send under the same key' is taken to replace the older one, though it may carry a different change; example: rename a milestone, close the dialog, reopen it (the old name is in the form) and save only a new goal before the first answer: the refusal of the rename is now dropped and nothing says the rename did not happen (same for connect/<id> with another predecessor). Needs two sends within one request's time. Not a blocker. read.
- **2026-12-22 13:21 · Kinan** — hunt report: 1 finding (1 change, not a blocker), note on YGCASV; the first-round finding is fixed for every key (edit, connect, remove, create of the same name) | read as a diff since 65265fbc: RoadmapPage.svelte, core/web/roadmap.go | not checked: no browser run, the added e2e test was not run
- **2026-12-22 13:22 · Kinan** — bughunt: done at 14c52ae4 - 1 finding (1 change, 0 pre-existing), follow-up hunt of the diff since 65265fbc; concurrency, error paths, input, permissions checked; files: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/roadmap.go
- **2026-12-22 13:42 · Kinan** — Rule for refusal lines, replacing the dispatcher note of 13:08 where they differ: the key is the action, the milestone ID and everything the request sends (edit: name, goal, after; connect: the place; create: name, goal, after; remove: the ID alone). Only the same change sent again clears or replaces its line; the per-key send counter stays for overlapping sends of the same change. Reason: a newer send may carry a different change (rename, then a goal-only save from a form that still shows the old name), and one line too many is better than a change that failed in silence (definition of done 3). The shown text names the place, or the fields that differ from what the form showed. Checks: npm 477/477, e2e 123/123 Firefox and Chromium (first Chromium run had one 8 s load timeout in the setup helper repoTwo, rerun clean).
