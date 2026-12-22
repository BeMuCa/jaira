---
id: 01MADB7FA6APBMRBR0H6H7EMA0
title: "TUI follow-up: saving again after a failed save drops the edits made in between"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: A follow-up draft saved a second time in the TUI writes every field as it stands then
context: |-
  In the TUI, a retried follow-up save loses edits, without a message.
  internal/tui/followup.go, saveFollowUp: the first save creates the ticket, then writes question, mode and waiting-on (setExtras).
  If setExtras fails (lock, disk error), d.created is already set.
  The person changes title or context and presses ctrl+s again: createOnly is skipped, only the three extra fields are written, the draft closes, the old title stays.
  Found by the bug hunt of 7VBM68 by reading the code; not reproduced by running. Older than 7VBM68 (blame 619a2e01).
definition-of-done: "After a failed second write, a changed title, goal, context or body is on the ticket after the next save, or the draft stays open and says what was not written; test that makes setExtras fail once"
tags:
  - tui
blocked-by: []
related: []
follows: 01MA7AC5ZATBSKW5YFWB7VBM68
commits: []
created-at: 2026-12-21T22:23:20Z
updated-at: 2026-12-22T09:53:11Z
updated-by: Kinan
claimed-by: DZQ75T-288929
claimed-at: 2026-12-22T09:51:32Z
outcome-what: "The draft remembers what the create wrote; every save then writes the fields that differ, in one write. A message raised in the editor closes back to the editor. createFrom and setExtras are gone."
outcome-why: "A second save after a failed write wrote only three fields, closed the draft and kept the old title without a word."
outcome-resolves: "Tests make the second write fail, change fields and save again; another writer's field survives and an emptied field ends up empty."
review-summary: none
review-gaps: |-
  1. internal/tui/followup_retry_test.go: delete ctrlS and call m.key(save()). save in edit_test.go of the same package is already the ctrl+s key press.
  Nothing else to remove. Left alone: createFrom and setExtras are gone with no caller left; the older tests in followup_test.go that spell out the ctrl+s key are not part of this change.
round: 2
back-from: optimize
back-by: lane
back-count: 1
---

# TUI follow-up: saving again after a failed save drops the edits made in between

## Definition of Done

- [x] After a failed second write, a changed title, goal, context or body is on the ticket after the next save, or the draft stays open and says what was not written; test that makes setExtras fail once
  proof: internal/tui/followup_retry_test.go TestFollowUpRetryWritesWhatTheDraftHoldsNow
- [x] after a failed save, closing the message leads back to the draft in the editor, with everything typed still there; driven by real key presses in the test
  proof: followup_retry_test.go failedSave presses esc and lands in the editor with the typed goal
- [x] the message after a failed second write names the ticket that already exists and says that its last changes are not written yet
  proof: failedSave checks the message for the handle and 'not written'; followup.go saveFollowUp
- [x] the retry writes only fields the draft changed or whose write is in doubt: a change somebody else made to another field of the new ticket survives; test
  proof: TestFollowUpRetryKeepsAnotherWritersField
- [x] a field emptied again before the retry is empty on the ticket, also when the failed write had in fact reached the file; test
  proof: TestFollowUpRetryEmptiesAFieldTheFailedWriteReached
- [x] acceptance rule: when both sides changed the same field, the text the person just saved wins, as in the normal field editor
  proof: TestFollowUpRetryKeepsAnotherWritersField: the retyped title wins

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] failing test in internal/tui/followup_test.go: m.store.Recorder is a fake that also has CheckFresh. CheckFresh runs before a write, once for the readiness write of the create and once for setExtras; failing the second call makes setExtras fail once with nothing written. Then change title, goal, context, assignee and tier, press ctrl+s, expect one ticket with all new values
- [x] second failing case: the fake's Record fails on its third call. The extra fields are then in the file although an error came back. Empty the question before the retry and expect it empty
- [x] internal/tui/model.go, notify: add modeEdit to the modes a message returns to, and a case modeEdit in underlying in modal.go so the editor stays visible behind the message. Today the message leads to the board and the draft cannot be reached
- [x] internal/tui/followup.go: the draft remembers the field values the create wrote. The second write goes over editableFields: skip a field whose remembered value equals the draft; for a field without a remembered value skip it when the ticket on disk already holds the draft's value; write all others in one edit.Set. Forget the remembered value of every field in that write before it starts, so a failed write leaves them in doubt
- [x] this one write replaces setExtras on the first save and on every retry. createFrom is then only used by the sign-off follow-up, whose fields never hold question, mode or waiting-on: let it call createOnly and delete createFrom and setExtras
- [x] message of a failed second write: the new ticket's id, that its last changes are not written, the reason, and ctrl+s to try again
- [x] tests for the remaining edges: another process changes the goal between the two saves while the draft changes only the title; the new ticket is gone from the board at the retry (draft stays open, no second ticket); an emptied title is refused and the draft stays open
- [x] release note core/release/notes/H7EMA0.md, one line; gofmt, vet, go test -race ./internal/tui/; commit code, note and ticket file together

## Progress
- **2026-12-22 09:11 · Kinan** — Reproduced with a throwaway test on 2026-12-22 (deleted again): the extra-field write fails, title and goal are changed, ctrl+s again. The draft closes, one new ticket, the old title and an empty goal are on it.
New finding: with real keys it is worse. notify does not know the editor, so closing the error message leads to the board. The draft is kept in memory but no key leads back to it. That has to be fixed here, else a second save is not possible.
What the draft holds: title, goal, context, assignee, tier, question, mode, waiting-on, and follows. The create writes all but question, mode and waiting-on. Tags, blocked-by and epic are not in the draft. Body and definition of done are set when the draft opens and cannot be edited in it, so the retry does not write the body; the heading in the body keeps the first title, as it does for every title edit.
Why no version check on the retry: a changed ticket would then refuse every further save and the person could only throw the draft away. Writing only the changed fields keeps other people's work.
Why the doubt rule: a write can reach the file and still return an error, when recording it for the remote fails.
Follow-up filed as XKW1VW, not part of this ticket: when the create itself fails after writing the file, a second save makes a second ticket.
- **2026-12-22 09:32 · Kinan** — The draft body cannot be edited, so only the fields can change between saves. A side effect of letting a message return to the editor: a field write refused on tab in an existing ticket now returns to the editor, not the board. A create that fails after writing the file is a separate, older fault and has its own follow-up ticket.
- **2026-12-22 09:50 · Kinan** — optimize: sent back. 1. internal/tui/followup_retry_test.go: delete ctrlS and call m.key(save()). save in edit_test.go of the same package is already the ctrl+s key press.
Nothing else to remove. Left alone: createFrom and setExtras are gone with no caller left; the older tests in followup_test.go that spell out the ctrl+s key are not part of this change.
