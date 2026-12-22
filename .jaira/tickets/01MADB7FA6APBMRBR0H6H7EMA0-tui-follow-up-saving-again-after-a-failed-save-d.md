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
updated-at: 2026-12-22T10:09:39Z
updated-by: Kinan
claimed-by: DZQ75T-1151139
claimed-at: 2026-12-22T10:07:22Z
outcome-what: "The draft remembers what the create wrote; every save then writes the fields that differ, in one write. A message raised in the editor closes back to the editor. createFrom and setExtras are gone."
outcome-why: "A second save after a failed write wrote only three fields, closed the draft and kept the old title without a word."
outcome-resolves: "Tests make the second write fail, change fields and save again; another writer's field survives and an emptied field ends up empty."
review-summary: none
review-gaps: "none left. Commit 3a88aaa8 removes ctrlS and uses the existing save helper. Left alone: the older tests in followup_test.go that spell out the ctrl+s key are not part of this change."
round: 3
back-from: testing
back-by: lane
back-count: 1
test-verdict: "fail: a retry save erases a question, mode or waiting-on value somebody else wrote meanwhile (DoD 4 not met)"
hunt-verdict: "fail: bughunt done at 30ff8d05, 1 change (blocker: internal/tui/followup.go:236), 3 pre-existing (HKV7KM, XDKS0M, A38VPF)"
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
  proof: followup_retry_test.go TestFollowUpRetryOfFieldsCreateDoesNotWrite and TestFollowUpRetryKeepsAnotherWritersField; followup.go writeRest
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
- **2026-12-22 09:58 · Kinan** — bughunt: change: blocker: internal/tui/followup.go:236 - A second save after a failed one can erase what somebody else wrote. It happens to the question, mode and waiting-on fields when the person left them empty: the draft has no record of them, sees a difference to the ticket and writes the empty value. Example: the first save fails, another session sets a question on the new ticket, ctrl+s again: the question is gone. Ran a temporary terminal board test (removed afterwards): question on disk after the retry was empty.
- **2026-12-22 09:58 · Kinan** — bughunt: pre-existing: internal/tui/followup.go:86 - If the new ticket file is written but the step after it fails (recording it for the remote, or working out whether it is ready), the draft does not learn that the ticket exists. ctrl+s then creates a second copy. Ran a temporary test with the first record failing: 1 ticket after the failed save, 2 after the retry.
- **2026-12-22 09:58 · Kinan** — bughunt: pre-existing: internal/tui/followup.go:264 - In the two-pane view after a follow-up is saved, pressing e starts editing but the editor is not drawn: the right pane still shows the ticket, so the person types and saves without seeing anything. Affects terminals wide and tall enough for two panes. Ran a temporary test at 140x40: editing was on, no editor and no typed text on screen.
- **2026-12-22 09:58 · Kinan** — bughunt: pre-existing: internal/tui/edit.go:90 - When ctrl+s on an existing ticket is refused, no message appears and the typed value is lost: the view switches straight back to the ticket and covers the message. Example: mode set to 'conversatonal', or a title emptied. With tab instead of ctrl+s the message shows but the typed value is still gone. Ran a temporary test: message held but not shown.
- **2026-12-22 09:58 · Kinan** — hunt report: 4 findings, 1 brought in by this branch, noted above | read whole: internal/tui/followup.go, internal/tui/signoff.go; edit.go, modal.go, model.go and view.go read around the save, message and drawing paths | not checked: model.go, view.go and modal.go were not read whole
- **2026-12-22 09:58 · Kinan** — bughunt: done at 30ff8d05 - 4 findings (1 change, 3 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: internal/tui/followup.go internal/tui/signoff.go
- **2026-12-22 09:59 · Kinan** — Line correction for the hunt notes above: the hidden editor is at internal/tui/followup.go:278 to 281 (not 264); the silent refused save is at internal/tui/edit.go:93 (not 90).
- **2026-12-22 09:59 · Kinan** — bughunt: done at 30ff8d05 - 4 findings (1 change, 3 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: internal/tui/followup.go internal/tui/signoff.go
- **2026-12-22 10:06 · Kinan** — testing: class: a field the create does not write has no record of what was written, so a retry writes the draft value over the disk even when the person never changed it; example: first save fails, another session sets a question on the new ticket, ctrl+s again: the question is empty (the hunter ran this as a temporary test); fix: after the create, record for every editable field what the new ticket holds (the empty ones too), so only changed or doubtful fields are written; test over question, mode and waiting-on with another writer in between. The full suite is green otherwise.
