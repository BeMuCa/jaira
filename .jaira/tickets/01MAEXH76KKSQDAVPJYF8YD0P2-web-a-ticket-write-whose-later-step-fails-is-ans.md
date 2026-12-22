---
id: 01MAEXH76KKSQDAVPJYF8YD0P2
title: "Web: a ticket write whose later step fails is answered as failed although it is saved"
status: critique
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
commits: []
created-at: 2026-12-22T13:02:28Z
updated-at: 2026-12-22T15:35:21Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:42:22Z
outcome-what: "Patch, SetBody, Checklist and AddItems set ready inside their one write (setReady); Tag returns the TagResult beside a tag-list error and the web SetTags answers 200 with a warning. Release note added."
outcome-why: "A later step that failed after the ticket was written was answered as a failure, and pressing again added items twice."
outcome-resolves: "DoD 1-4: tag is warned, items/tick/patch have no later step left; tests in core/edit/oncewrite_test.go and internal/cli/web_late_test.go. Checked: go vet, gofmt, -race on core/edit, move, milestone, web, internal/cli; full suite not run yet."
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
- [ ] core/release/notes/8YD0P2.md, one line: when the web board says a ticket has its tags but a later step failed, do not add the tag a second time, fix what it names (usually .jaira/tags) and take the tag off and on; the API answers 200 with that text in not_queued where it was 500. Then go vet and go test ./... -race.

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
