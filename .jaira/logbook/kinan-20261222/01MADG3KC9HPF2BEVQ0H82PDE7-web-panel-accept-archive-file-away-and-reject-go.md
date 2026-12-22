---
id: 01MADG3KC9HPF2BEVQ0H82PDE7
title: "Web panel: Accept, Archive, File away and Reject go ahead while text on the ticket is unsaved"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "A ticket is never accepted, filed or rejected from the web panel while text typed on it is still unsaved"
context: |-
  Accept, Archive, File away and Reject in the web panel do not check for unsaved text.
  When it happens: a save before the press was refused, or the 'changed elsewhere' question is still open. The text stays on screen as unsaved, but the ticket is accepted or filed without it.
  Where: core/web/ui/src/features/edit-ticket/ui/Actions.svelte:89, drafts.ts:234.
  Found by the review of 7VBM68, which Kinan accepted on 2026-12-22 with this open. The review recommends stopping the buttons; it needs no server change.
definition-of-done: "With unsaved text on the ticket the four actions stop and say 'you have unsaved text' until it is saved or discarded; a test covers it"
tags:
  - web
blocked-by: []
related: []
follows: 01MA7AC5ZATBSKW5YFWB7VBM68
commits:
  - 758444e5bb68f6c1b241450c0542eab533c8a0af
  - 6d2fb76979f3b70eca9d55123d199429af46b287
  - dfe0253fb5268c79ff39a9e0b83282596b753166
  - be470ee63b67f18a937c9056a0e3a7a7f0e3b753
  - a9900cf3d1569787e2100747b2be9c6e7cb1d6db
created-at: 2026-12-21T23:48:36Z
updated-at: 2026-12-22T07:22:18Z
updated-by: Kinan
claimed-by: DZQ75T-3256260
claimed-at: 2026-12-22T03:31:04Z
outcome-what: "Accept, File away, Archive and Reject check for unsaved text inside the ticket's write queue and stop with 'you have unsaved text'; the unit test now covers an open 'changed elsewhere' conflict too"
outcome-why: "A refused save or an open 'changed elsewhere' question left text on screen while the ticket was accepted or filed without it"
outcome-resolves: Unsaved text stops all four until saved or discarded; a save that succeeds lets the press go on; without unsaved text they work as before
review-summary: "Delta review from dfe0253f, read at be470ee6. New since then: six lines in one unit test, drafts.test.ts, and no product code. The test now also opens a 'changed elsewhere' question and checks that closing the ticket is refused until it is answered; it fails when the check is made to ignore such a question. That answers the one fix-now finding of the review before. What the whole change does: Accept, File away, Archive and Reject in the web panel look for text typed on the ticket that the server does not have yet, and stop with 'you have unsaved text' when there is any. The look happens inside the ticket's line of writes, not at the press: pressing a button also saves the field just left, so a save that succeeds lets the press go on, and one that is refused or ends in 'changed elsewhere' stops it. Reject does not count its own reason as unsaved. Saving or discarding the text frees the buttons. It is one check in drafts.ts used by all four; no Go code changed."
review-gaps: |-
  note: edge: at be470ee6 a new note or item holding only spaces counts as unsaved text, but its box looks empty, its button is off and it has no Discard; the person must delete the spaces. Ignoring blank added text would be a new rule in requireSaved (core/web/ui/src/features/edit-ticket/model/drafts.ts)
  note: limit: the refusal stays beside the button until that button is pressed again; Restore, Delete and moves on the board do not check for unsaved text
  note: elsewhere: Archive, File away and Reject take a ticket off the board without the ticket lock (core/ticket/store.go:414, 466, 582), there before this change; filed as MKQ650
test-verdict: "pass: at be470ee6 go vet RC=0, go test -race -count=1 RC=0 (47 packages), npm test 429/429, e2e 53/53 Chromium and 53/53 Firefox; DoD 1-2 verified (Actions.svelte:33,:128; e2e 'with unsent text Accept, Reject, File away and Archive stop'); new conflict assertion fails when requireSaved ignores conflict drafts (drafts.test.ts:584); refused save stops Accept (e2e); the change writes nothing itself, so no two-writer run"
hunt-verdict: "pass: bughunt done at be470ee6, 0 change, 0 pre-existing this round; round-1 archive-without-lock note (store.go:414) stays for the person"
review-verdict: "accept: both criteria are met at be470ee6, no blocker; the missing 'changed elsewhere' test is there and fails without the check"
review-round: 2
review-check: "1. In a terminal, in /home/rukawa/orca/workspaces/jaira/z5wfva (head be470ee6), build the program:\n   mkdir -p /tmp/jaira-82pde7/repo && docker run --rm -u $(id -u):$(id -g) -e HOME=/tmp -e GOCACHE=/c/build -e GOMODCACHE=/c/mod -e CGO_ENABLED=0 -v ~/.cache/jaira-go:/c -v $PWD:/src:ro -v /tmp/jaira-82pde7:/out -w /src golang:1.27 go build -buildvcs=false -o /out/jaira ./cmd/jaira\n2. Make a throwaway board with three tickets in signoff:\n   export JAIRA_HOME=/tmp/jaira-82pde7/home PATH=/tmp/jaira-82pde7:$PATH; cd /tmp/jaira-82pde7/repo; git init -q; git config user.name me; git config user.email me@example.invalid; git commit -q --allow-empty -m init; jaira init\n   for n in one two three; do id=$(jaira create \"try $n\" --goal g --context c --dod d --assignee me --json | jq -r .id); jaira move $id --to in-progress; jaira dod $id 1 --done --proof x; git commit -q --allow-empty -m \"feat(${id: -6}): x\"; jaira move $id --to signoff --what w --why y --resolves r; echo \"try $n = ${id: -6}\"; done\n   You see three lines like \"try one = 6MYE81\". Those are the ids used below.\n3. Start the page: jaira web --port 4599 &   and open http://127.0.0.1:4599/ . You see the three tickets in signoff.\n4. Click 'try one'. In its panel type 'hello' into the New note box and do not send it.\n5. Press Accept, then Archive. Each time 'you have unsaved text' appears under the buttons, and the ticket stays in signoff.\n6. Type 'duplicate' into 'Reason to reject' and press Reject. You see 'Not saved: you have unsaved text', and the ticket stays.\n7. Empty the note box and the reason box. Press Accept. The ticket moves to done.\n8. Type 'again' into New note and press File away. It stops with the same message. Empty the box and press File away again. The ticket leaves the board.\n9. Click 'try three'. In the terminal run: (sleep 15; jaira set <id of try three> goal=theirs) &\n10. Back in the browser, within those 15 seconds, change the Goal to 'mine' and keep the cursor in the box. Wait until the 15 seconds are over, then press Accept.\n11. The panel says 'Goal was changed elsewhere' and 'you have unsaved text'. The ticket stays in signoff.\n12. Press 'Use theirs', then Accept. The ticket moves to done.\n13. Click 'try two', change its Goal to 'kept' and press Accept straight from the box. It moves to done, and its Goal reads 'kept'.\n14. Stop the page: pkill -f 'jaira web --port 4599'"
review-verdict-gaps: |-
  note: edge: at be470ee6 a new note or item holding only spaces counts as unsaved text, but its box looks empty, its button is off and it has no Discard; the person must delete the spaces. Ignoring blank added text would be a new rule in requireSaved (core/web/ui/src/features/edit-ticket/model/drafts.ts)
  note: limit: the refusal stays beside the button until that button is pressed again; Restore, Delete and moves on the board do not check for unsaved text
  note: elsewhere: Archive, File away and Reject take a ticket off the board without the ticket lock (core/ticket/store.go:414, 466, 582), there before this change; filed as MKQ650
round: 2
back-from: review
back-by: lane
back-count: 1
---

# Web panel: Accept, Archive, File away and Reject go ahead while text on the ticket is unsaved

## Definition of Done

- [x] With unsaved text on the ticket the four actions stop and say 'you have unsaved text' until it is saved or discarded; a test covers it
  proof: drafts.requireSaved in the ticket's write queue (Actions.svelte close + Reject send); unit test 'a write that closes the ticket...' in drafts.test.ts (refused save, open conflict, unsent reason); e2e 'with unsent text...', 'the save a press starts is waited for...'
- [x] Without unsaved text the four actions work as before
  proof: e2e 'Reject and Archive go through...', the Accept and File away halves of 'with unsent text...'; 53/53 e2e in chromium and firefox

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 02:56 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send --to). Worked together with the other of Z5WFVA/82PDE7 on branch feat/z5wfva, umbrella feat/web-board.
- **2026-12-22 02:57 · Kinan** — Settled from the code by the dispatcher: pressing a button blurs the text field, and that queues a save. So the check belongs in the ticket's write queue, directly before the action is sent, not only at the press: a save that succeeds lets the action go on, one that is refused or ends in 'changed elsewhere' stops it. Every draft on the ticket counts as unsaved text, except the reject reason that Reject itself sends.
- **2026-12-22 03:07 · Kinan** — Message stays beside the button until that button is pressed again, like every other refusal there. Reject shows it as 'Not saved: you have unsaved text' (the NewText failure line). Restore and Delete are not checked; drag, drop and the m picker on the board are not either, the ticket names only the four panel buttons.
- **2026-12-22 03:08 · Kinan** — critique, first pass, whole diff of 758444e5 read: no findings. The check sits in the ticket's write queue as the 02:57 note settles, and is one function in drafts.ts used by all four buttons. Traced: a refused save and an open 'changed elsewhere' question keep their draft, so they stop the press; a save that lands drops it, so the press goes on. An Accept queued behind a follow-up save runs after that form's drafts are cleared. Drafts without a box of their own are listed with a Discard button (Unsaved.svelte), so nobody gets stuck. Left alone on the 03:07 note: the refusal stays until the button is pressed again; Restore, Delete and moves on the board are not checked. drafts.test.ts 31/31; a fresh build is identical to the committed dist.
- **2026-12-22 03:12 · Kinan** — optimize: read together with afaca543. Only e2e/move.e2e.ts changed; a fresh npm run build gives the committed dist unchanged. npm test 429/429, npm run e2e 53/53 in chromium and in firefox.
- **2026-12-22 03:15 · Kinan** — bughunt: pre-existing: core/ticket/store.go:414 (Archive) - class: a ticket is checked and then moved off the board without the ticket lock, also Logbook (store.go:582), Reject (store.go:466, ends in Archive) and Delete without a version; the panel's Archive, File away and Reject reach the same functions. Example 1: a write that lands during the move recreates the file, so the ticket is on the board AND in the archive; ran in a scratch board: 'jaira note <id> x & jaira archive <id> & wait' (both places 1/60). Example 2: core/edit/file.go Logbook checks the terminal lane before the commit stamp and never again, so a ticket another process moves out of done meanwhile is filed with status todo; ran: 'jaira logbook <id>' beside 'jaira move <id> --to todo --force' with 0-100ms delay (filed while todo 2/50). blame: b4be15cd, e8bbe2de and others, none names Z5WFVA or 82PDE7.
- **2026-12-22 03:15 · Kinan** — hunt report: one combined hunt of Z5WFVA and 82PDE7: 1 finding, 0 change, 1 pre-existing (noted on 82PDE7) | read whole: core/web/ui/src/features/edit-ticket (components, model, api), TicketPanel.svelte, internal/cli/web_write.go, web_move.go, web_panel.go, core/web/write.go, written.go, core/move/move.go, core/edit/file.go, and the Archive/Reject/Logbook/Delete/Restore parts of core/ticket/store.go; diff only: e2e/move.e2e.ts | not done: no test suite or e2e run (another agent runs them), dist bundle not rebuilt or compared, drafts.test.ts not read as a whole; the hunter saw the ticket text and notes at the start, so this was not a fully blind read
- **2026-12-22 03:15 · Kinan** — bughunt: done at 6d2fb769 - 1 findings (0 change, 1 pre-existing) across both tickets, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/82PDE7.md core/web/ui/dist/assets/index-ChqH7gzc.js core/web/ui/dist/assets/index-DzlIBrVf.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/edit-ticket/model/drafts.test.ts core/web/ui/src/features/edit-ticket/model/drafts.ts core/web/ui/src/features/edit-ticket/ui/Actions.svelte
- **2026-12-22 03:19 · Kinan** — testing: note: edge: committed browser tests cover a refused save only for Accept and the 'changed elsewhere' question for none of the four; a throwaway matrix covered all eight at 6d2fb769 in both browsers, all stop, plus Write mine then Accept and an unsaved follow-up draft. The pre-existing lock race from the hunt is filed as MKQ650.
- **2026-12-22 03:26 · Kinan** — Umbrella 128b7c75 (WTHAEG) merged as dfe0253f, no conflicts, dist rebuilt and unchanged. Gates on dfe0253f: go vet clean; go test -race ./... rc 0, 42 packages ok; npm test 429/429; e2e 53/53 Chromium, 53/53 Firefox. Ticket-commit check red on 6e724f62 only. The hunt read 6d2fb769; by the teamlead's word no new hunt, as the merge had no conflict and does not touch core/web.
- **2026-12-22 03:29 · Kinan** — review: ran at dfe0253f in a scratch copy: all four buttons against a refused save and an open 'changed elsewhere' question, then discarded and pressed again; Accept with the mouse held 120 ms straight from the Goal box, panel at 1400 and 4200 px: 12/12 in Chromium and in Firefox.
- **2026-12-22 03:29 · Kinan** — review: done at dfe0253f
- **2026-12-22 03:29 · Kinan** — review: fix-now: one unit test, no product change, dist stays as it is. In core/web/ui/src/features/edit-ticket/model/drafts.test.ts, test 'a write that closes the ticket goes ahead after the save before it, not after a refused one', after s.d.discard('r', 'T1', 'field/goal') add: s.type('mine', 'new goal'); s.other({ goal: 'theirs' }); await s.save(); assert.equal(s.goal()?.status, 'conflict'); await assert.rejects(close(), /you have unsaved text/); await s.d.resolve('r', 'T1', 'field/goal', 'theirs'); Tried in a scratch copy: green as the code is, red when requireSaved ignores conflict drafts.
- **2026-12-22 03:31 · Kinan** — critique and optimize in one pass, round 2, only the fix since dfe0253f read (be470ee6, 6 lines in drafts.test.ts): no findings, no edit. It is the test the 03:29 review note asked for, word for word; no other test covers requireSaved with an open 'changed elsewhere' question. npm test 429/429.
- **2026-12-22 03:32 · Kinan** — hunt report: 0 new findings (0 change), so no bughunt notes this round | follow-up hunt: nothing read whole; only the diff since 6d2fb769 of the listed files was read, which is 6 lines in drafts.test.ts (drafts.ts and Actions.svelte unchanged, read again for context); node --test drafts.test.ts 31/31, and a mutant ignoring conflict drafts in requireSaved fails the new assertion | not run: browser e2e and Go tests, no file they cover changed in these commits of the ticket
- **2026-12-22 03:32 · Kinan** — bughunt: done at be470ee6 - 0 findings (0 change, 0 pre-existing) in 1 changed module, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/82PDE7.md core/web/ui/dist/assets/index-ChqH7gzc.js core/web/ui/dist/assets/index-DzlIBrVf.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/edit-ticket/model/drafts.test.ts core/web/ui/src/features/edit-ticket/model/drafts.ts core/web/ui/src/features/edit-ticket/ui/Actions.svelte
- **2026-12-22 03:39 · Kinan** — review: delta since dfe0253f read (6 lines, drafts.test.ts). drafts.test.ts 31/31; in a scratch copy with requireSaved ignoring conflict drafts it fails at line 584. Steps 1-3 of review-check run at be470ee6 in a scratch folder: build, three tickets in signoff, page answers 200; the browser steps were not clicked again, no product code changed since they were.
- **2026-12-22 03:39 · Kinan** — review: done at be470ee6
- **2026-12-22 03:39 · Kinan** — report: Accept, Archive, File away and Reject stop with 'you have unsaved text'; reviewed at be470ee6 | signoff, context 146k of 1000k, cache warm 60 min after the last answer | open: Kinan's signoff; a spaces-only note blocks the buttons (edge); lock race filed as MKQ650
- **2026-12-22 07:22 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets"); moved to done with --force on that word.
