---
id: 01MAEXH76KKSQDAVPJYF8YD0P2
title: "Web: a ticket write whose later step fails is answered as failed although it is saved"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "The page says a ticket write is saved when it is saved, whichever later step failed."
context: |-
  Adding a tag in the web board can answer 500 although the tag is on the ticket.
  Seen on 65265fbc: with .jaira/tags unreadable (a directory in its place), POST /tickets/{id}/tags answers 500 and the tag is written.
  Where: SetTags, AddItems, SetItem and PatchTicket in internal/cli/web_write.go, over core/edit/tags.go (tag.Register runs after the ticket write) and AddItems in core/edit.
  By reading only: when AddItems fails after its write, pressing the button again adds the items a second time.
  T6WC9A solved this for a failed queueing, and for create for every later step (it answers 200 with a warning). Use the same way: lateRecorder.warn in internal/cli/web_late.go.
  Rare: it needs a broken .jaira/tags or a failed lock. Older than T6WC9A.
definition-of-done: "tag, add items, tick item and patch answer 200 with the warning when the ticket was written and a later step failed, and an error when nothing was written; Go test for each"
tags:
  - web
blocked-by: []
related: []
follows: 01MAEAH58VPDAJEHSXT6T6WC9A
commits:
  - 2ed0f5af4bcad63141d100e271bbcc614845b5b4
  - 1b018ff3b8ee606c59f942b1a0a90efff0a2157e
created-at: 2026-12-22T13:02:28Z
updated-at: 2026-12-22T16:35:31Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:42:22Z
outcome-what: "Patch, SetBody, Checklist and AddItems set ready inside their one write (setReady); Tag returns the TagResult beside a tag-list error and the web SetTags answers 200 with a warning. Release note added."
outcome-why: "A later step that failed after the ticket was written was answered as a failure, and pressing again added items twice."
outcome-resolves: "DoD 1-4: tag is warned, items/tick/patch have no later step left; tests in core/edit/oncewrite_test.go and internal/cli/web_late_test.go. Checked: go vet, gofmt, -race on core/edit, move, milestone, web, internal/cli; full suite not run yet."
review-summary: "Patching a ticket, replacing its body, editing a checklist item and adding items now write the file once, with the ready flag in the same write. No second write is left that could fail after the text was saved, so an error means nothing was written and pressing again is safe. Tagging still writes two files, the ticket and the tag list. When only the tag list fails, the web board now answers that the tags are saved and adds a warning that says what to fix; before, it answered with an error."
review-gaps: |-
  note: limit: jaira tag still ends with an error when only the tag list failed, although the tag is on the ticket; the goal is about the page and the notes leave the command as it is
  note: elsewhere: internal/cli/sync.go:370 - the ready flag is judged on the ticket as it was before the empty goal was filled in, so it can stay false until the next edit; there before this change
  note: elsewhere: internal/cli/web_config.go - a lane write whose later reload fails is answered as failed although the file is written; lane files, not tickets, there before this change
test-verdict: "pass: gates at adf71c7e green: go test -race -p 2 ./... 42 packages ok RC=0; e2e 136/136 Chromium and 136/136 Firefox; npm test 478/478; go vet, gofmt, windows cross vet+build clean; dist unchanged after npm run build; DoD 1-4 verified (named Go tests run green); scratch board over HTTP: tags dir gives 200 with not_queued, tag once, clean after repair; 20 rounds of two parallel item adds, all 40 present once; read-only tickets dir 500 and file unchanged; 'jaira tag' still exits 1 on a written tag (note)"
hunt-verdict: "pass: bughunt done at adf71c7e, 0 change, 1 pre-existing (note)"
review-verdict: "accept: all four definition-of-done items hold, also with the store.go of the merged base; the focused Go tests ran green again at adf71c7e; no defect found"
review-round: 1
review-verdict-gaps: |-
  note: limit: jaira tag still ends with an error when only the tag list failed, although the tag is on the ticket; the goal is about the page and the notes leave the command as it is
  note: elsewhere: internal/cli/sync.go:370 - the ready flag is judged on the ticket as it was before the empty goal was filled in, so it can stay false until the next edit; there before this change
  note: elsewhere: internal/cli/web_config.go - a lane write whose later reload fails is answered as failed although the file is written; lane files, not tickets, there before this change
review-check: |-
  1. In a scratch board, move .jaira/tags away if it is there, then run: mkdir .jaira/tags
  2. Run jaira web, open a ticket and add the tag ui. The tag is on the ticket, and a warning says it has its tags but a later step failed.
  3. Run: rmdir .jaira/tags, and put the old file back.
  4. Take the tag off and add it again. No warning this time, and .jaira/tags names ui.
---

# Web: a ticket write whose later step fails is answered as failed although it is saved

## Definition of Done

- [x] tag, add items, tick item and patch answer 200 with the warning when the ticket was written and a later step failed, and an error when nothing was written; Go test for each
  proof: TestWebTagWithABrokenTagListIsSavedWithAWarning, TestWebItemAndPatchWritesAreOneStep (internal/cli/web_late_test.go)
- [x] pressing again after such an answer adds no item twice; Go test
  proof: TestWebTagWithABrokenTagListIsSavedWithAWarning (tag once), TestWebItemAndPatchWritesAreOneStep (n=1, AddItems again holds it once)
- [x] release note line in core/release/notes/<ID>.md
  proof: core/release/notes/8YD0P2.md:1
- [x] add items, tick item, patch and replacing the body write the file once: the ready flag is in the same write, so no step is left that can fail after it; Go test counts one recorded write each, checks that ready flips both ways, and that a failed write leaves the file as it was byte for byte
  proof: TestEditsWriteTheTicketOnce, TestOneWriteFlipsReadyBothWays (core/edit/oncewrite_test.go)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/edit/set.go: take the later step away instead of reporting it. New helper setReady(t *ticket.Ticket) error: now, err := ticket.Decode(t.Doc(), t.Path); on err return it; return ticket.SetReady(t.Doc(), gate.Ready(now)). Decode again, because t still holds the fields and checklists from before the edit. Call it as the last line of the Mutate callback in Patch (also on the reviewWritten path, after keepVerdictGaps) and SetBody, and in core/edit/checklist.go in Checklist and AddItems. Then delete refreshOwn and the refreshReady calls there: Checklist, AddItems and SetBody return s.Mutate(...) directly, Patch uses its t. refreshReady stays for Create alone; correct its comment. core/move/move.go and internal/cli/sync.go already set ready inside their one write.
- [x] core/edit/tags.go Tag(): when tag.Register fails after the write, return &TagResult{Ticket: t, Lanes: lanes, Notes: notes} beside the error, and say in the comment, in the words Create uses: a TagResult beside an error means the tags are on the ticket and only the tag list failed. Before the write it stays nil. The command (internal/cli/tags.go) looks at err first and still fails: leave it, as T6WC9A left 'jaira create'.
- [x] internal/cli/web_write.go SetTags: res, err := edit.Tag(...); res == nil: return webErr(err). err != nil: w.late.warn(res.Ticket.ID, fmt.Sprintf("%s has its tags, but a later step failed: %v. Fix that, then take the added tag off and put it on again: that puts it into the tag list.", ticket.Handle(res.Ticket.ID), err)). Then return w.saved(nil). Same shape as CreateTicket above it. AddItems, SetItem and PatchTicket need no change: an error there now means nothing was written.
- [x] Go tests, new file core/edit/oncewrite_test.go, using failingWrite of latecreate_test.go. Table over Set goal, Patch with body, Checklist text, AddItems, SetBody: with a plain failingWrite{} exactly 1 record; with recordAt 0 and checkAt 2 the write succeeds and the second check never comes (this fails on the old code); with checkAt 1 an error and the file unchanged byte for byte, and for AddItems the same call again holds the item exactly once. Ready: a ticket with goal, context, assignee and no definition of done goes false to true on AddItems, and back to false when Set empties the goal.
- [x] Go tests in internal/cli/web_late_test.go. (1) tag, over HTTP, lateBoard + hubOver + blockTags of latecreate_test.go: POST /{id}/tags {"add":["ui"]} is 200, not_queued holds the handle and 'a later step failed', push_error starts with it, the tag is on the ticket; the same press again is 200 and the tag is there once; with the folder removed, remove and add the tag: 200, no not_queued, .jaira/tags names ui. A refused name is 400 and writes nothing. (2) items, tick, patch: newWebSource(dir), src.s.Recorder = a small struct that embeds *lateRecorder and overrides CheckFresh to fail on the n-th call. n=2: AddItems, SetItem, PatchTicket answer no failure (nil or *web.RecordedError) and the change is on disk. n=1: an error, the file unchanged, and AddItems pressed again leaves the item once.
- [x] core/release/notes/8YD0P2.md, one line: when the web board says a ticket has its tags but a later step failed, do not add the tag a second time, fix what it names (usually .jaira/tags) and take the tag off and on; the API answers 200 with that text in not_queued where it was 500. Then go vet and go test ./... -race.

## Progress
- **2026-12-22 14:49 · Kinan** — Planned. The later step of three of the four writes is the ready flag: core/edit writes the file, then writes it a second time for 'ready' (refreshReady, refreshOwn). If the second write fails, the page hears 'failed' although the text is saved, and pressing again adds the item twice.
Chosen: put the flag into the first write. Then an error always means nothing was written, and pressing again is right. A warning would have been the other way; it keeps a step that can fail and needs a 'written' result from three functions.
So definition of done 1 is met for add items, tick and patch by there being no later step; the tests make the second step fail and show it no longer exists.
Tag keeps two files (.jaira/tags beside the ticket), so there the warning is right. Registering the tag first is no way out: a broken .jaira/tags would then stop tagging altogether.
core/edit/file.go and core/ticket/store.go are not needed.

Every other web write, read for this:
- note, claim, release, archive, delete: one write, nothing after it.
- reject, logbook: stamp first, then file away. A failed filing is an error, rightly; pressing again repeats nothing.
- milestones of a ticket: the second file can fail after the first was written; add and remove twice change nothing.
- restore: reads the ticket after moving it. Only a file that vanishes in between hits it. file.go, not ours.
- all of them: core/web/write.go answers 500 when the ticket cannot be read back for the answer (readErr). That needs the ticket or the lanes to vanish between write and read; pressing again then fails too, so nothing is doubled. Left.
- **2026-12-22 15:35 · Kinan** — Old code fails: TestEditsWriteTheTicketOnce (2 records, 2 checks), both web tests (500 on tag, 'err = late' on items/patch). TestOneWriteFlipsReadyBothWays passes on old code too, it guards behaviour; it needs an explicit Body because the template's placeholder DoD box already counts as filled. Plan step 6 stays open: full suite runs once after the coordinator merges the base.
- **2026-12-22 15:37 · Kinan** — critique: nothing to change. Checked:
- callers of Patch, Set, SetBody, Checklist, AddItems in internal/cli and internal/tui: each looks at the error first and uses the returned ticket, so none sees a changed result. core/move and internal/cli/sync.go call none of them and already set ready in their own one write.
- ready cannot go stale: setReady decodes the edited text again and is the last step of the write; Mutate decodes once more for the answer, so the item counts are the new ones.
- tag: one warning, through lateRecorder.warn, same shape as CreateTicket; a remove alone never reaches the tag list; the push still runs beside the warning.
- the new tests run on the old source: TestEditsWriteTheTicketOnce, TestWebTagWithABrokenTagListIsSavedWithAWarning and TestWebItemAndPatchWritesAreOneStep fail, all pass on 2ed0f5af.
Left, on the planning note of 14:49: 'jaira tag' still exits with an error when only the tag list failed, though the tag is on the ticket.
- **2026-12-22 15:42 · Kinan** — optimize: seen by reading, older than this branch, not fixed: internal/cli/sync.go:370 calls gate.Ready(t) in the write that seeds an empty goal, but t still holds the old, empty goal there (the reason setReady decodes again). So the stored ready flag can stay false until the next edit. The lists and the gate compute readiness fresh.
- **2026-12-22 15:46 · Kinan** — bughunt: pre-existing: internal/cli/web_config.go (changed/editor, after every lane write) - class: a web write whose later step fails is answered as failed although it landed (sibling of this ticket, lane writes not ticket writes); example: .jaira/shared unreadable or lane.Load failing after NewLane: 500, the file is there, the retry says it exists already. ran: read
- **2026-12-22 15:46 · Kinan** — hunt report: 1 finding, pre-existing | read whole: web/config.go web.go http.ts refusals.svelte.ts shown.ts LaneEditor RoadmapPage SettingsPage draft.svelte.ts draft.ts edit/{checklist,set,tags,file}.go cli/{web_write,web_config,web_late}.go milestone/write.go | not read: test and e2e files, built ui/dist; nothing executed, all findings are by reading
- **2026-12-22 15:46 · Kinan** — bughunt: done at adf71c7e - 1 finding (0 change, 1 pre-existing), first hunt; concurrency, error paths, input, permissions checked; files: core/edit/checklist.go core/edit/oncewrite_test.go core/edit/set.go core/edit/tags.go core/release/notes/8YD0P2.md internal/cli/web_late_test.go internal/cli/web_write.go
- **2026-12-22 15:59 · Kinan** — testing: note: edge: class: the command reports failure for a write that landed; example: with .jaira/tags a directory, 'jaira tag <id> cli' exits 1 ('read .../.jaira/tags: is a directory') and the ticket carries 'cli'; fix, if wanted: print the tags-are-on warning and exit 0, as the web does. Planned that way (note 15:37), not this goal (the page). Not a blocker.
- **2026-12-22 16:04 · Kinan** — review: done at adf71c7e
- **2026-12-22 16:07 · Kinan** — bughunt: done at ece19097 - nothing of this ticket changed since adf71c7e; files: core/edit/checklist.go core/edit/oncewrite_test.go core/edit/set.go core/edit/tags.go core/release/notes/8YD0P2.md internal/cli/web_late_test.go internal/cli/web_write.go
- **2026-12-22 16:35 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
