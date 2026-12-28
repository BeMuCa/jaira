---
id: 01MADB7FA6APBMRBR0H6H7EMA0
title: "TUI follow-up: saving again after a failed save drops the edits made in between"
status: done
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
commits:
  - 7351fdc946af850cc81d0057ce0a7d1013ffbc83
  - 3a88aaa82630961697b083a6166a5b3f68dd4511
  - 26ee752be42fa591ebcdc6c153ee3999c2cd2baa
  - 3bcbc0e3c39c96be141de5f55dba0ea83b55920a
  - 6e5c07e4cff04cf072c0c0268543f91ae372ee18
  - a61456ca6d5f30c7646c8982bfcb1355aa25eaf8
  - 0536ad042839920c1a59ce0832c2dd915c7be292
created-at: 2026-12-21T22:23:20Z
updated-at: 2026-12-22T14:25:06Z
updated-by: Kinan
claimed-by: DZQ75T-508338
claimed-at: 2026-12-22T11:00:41Z
outcome-what: "A follow-up in the terminal board is saved in one write: edit.Create takes question, mode and waiting-on. The second write and its retry code are gone, and the draft closes before the board is read again."
outcome-why: "A retry had to guess whether a value on the new ticket came from the failed write or from another session, and it guessed wrong."
outcome-resolves: "A failed save writes nothing and keeps the draft; a refused mode leaves no ticket; a failed reload after the write leaves one ticket open. A create that fails after writing the file is XKW1VW."
review-summary: "A follow-up written in the terminal board is now saved in one write. Question, mode and waiting-on used to be added in a second write after the ticket existed; when that failed, the next save could lose edits or overwrite another session's text. Now edit.Create takes all three with the other fields, checks them before any file exists, and the whole retry machinery is gone. If the save is refused, nothing is written, the message shows over the editor, and esc leads back to the draft with everything typed. Once the ticket is written the draft closes at once, so a later save cannot make a second one, even when reading the board again fails. Tried in the running board: a wrong mode was refused, the draft stayed, and the corrected save made one ticket."
review-gaps: |-
  note: limit: definition-of-done items 3 to 6 are marked dropped; they described the second write and its retry, which no longer exist (teamlead decision 2026-12-22 in the notes)
  note: elsewhere: internal/tui/followup.go renderSplit - pressing e on a saved follow-up in the two-pane view edits without showing the editor; older, filed as A38VPF
  note: elsewhere: internal/tui/edit.go:93 - on an existing ticket ctrl+s hides a refused save and drops the text; older, filed as XDKS0M
round: 5
back-from: optimize
back-by: lane
back-count: 1
test-verdict: "pass: Head 84e39066: build, gofmt, go vet, go test -race of all packages, npm test 470/470, e2e Chromium and Firefox 78/78 pass; check-ticket-commits is red on 6e724f62 only. DoD 1, 2, 7, 8, 9 verified by the named tests in internal/tui and core/edit, all green; items 3 to 6 are dropped by the teamlead's one-write decision. Terminal board behaviour checked through its tests only. A follow-up is one write, so no second writer can be overwritten."
hunt-verdict: "pass: bughunt done at 84e39066, 0 change, 0 pre-existing in the last fix; older findings from earlier rounds are HKV7KM, XDKS0M and A38VPF"
review-verdict: "accept: every criterion that still applies holds; nothing typed is lost and one save makes one ticket"
review-round: 5
review-check: |-
  1. In a scratch folder run: git init && jaira init && jaira create "Source"
  2. Run: jaira - pick this board, press Enter, then Enter on the ticket Source.
  3. Press n. The follow-up opens on the right, with the cursor in goal. Type: my goal
  4. Press Tab six times until the arrow is at mode. Type: wrong
  5. Press ctrl+s. You should see a message that mode is "conversational" or empty. The editor is still behind it.
  6. Press esc. You are back in the editor; "wrong" and "my goal" are still there.
  7. Delete "wrong", type: conversational - and press ctrl+s.
  8. The follow-up is open on the right with your goal. Leave the board and run: jaira list - there are exactly two tickets.
review-verdict-gaps: |-
  note: limit: definition-of-done items 3 to 6 are marked dropped; they described the second write and its retry, which no longer exist (teamlead decision 2026-12-22 in the notes)
  note: elsewhere: internal/tui/followup.go renderSplit - pressing e on a saved follow-up in the two-pane view edits without showing the editor; older, filed as A38VPF
  note: elsewhere: internal/tui/edit.go:93 - on an existing ticket ctrl+s hides a refused save and drops the text; older, filed as XDKS0M
---

# TUI follow-up: saving again after a failed save drops the edits made in between

## Definition of Done

- [x] After a failed save of a follow-up nothing the person typed is lost without a word: every field is on the ticket after the next save, or the draft stays open and says what was not written; test that makes the save fail once
  proof: internal/tui/followup_retry_test.go TestFollowUpSaveThatFailsKeepsTheDraft and TestFollowUpIsSavedInOneWrite
- [x] after a failed save, closing the message leads back to the draft in the editor, with everything typed still there; driven by real key presses in the test
  proof: TestFollowUpSaveThatFailsKeepsTheDraft presses esc and finds the editor with what was typed
- [-] the message after a failed second write names the ticket that already exists and says that its last changes are not written yet
  proof: there is no second write any more; XKW1VW covers a create that fails after the file exists
- [-] the retry writes only fields the draft changed or whose write is in doubt: a change somebody else made to another field of the new ticket survives; test
  proof: teamlead decision 2026-12-22: one write, no retry merge
- [-] a field emptied again before the retry is empty on the ticket, also when the failed write had in fact reached the file; test
  proof: teamlead decision 2026-12-22: one write, no retry merge
- [-] acceptance rule: when both sides changed the same field, the text the person just saved wins, as in the normal field editor
  proof: teamlead decision 2026-12-22: one write, no retry merge
- [x] Title, goal, context, body, assignee, tier, question, mode and waiting-on of a follow-up are on the ticket after one single write; test that counts the writes that carry them
  proof: TestFollowUpIsSavedInOneWrite: two records, the ticket with every value and its readiness
- [x] A question, mode or waiting-on value that is refused leaves no ticket behind and the draft open with the message; test
  proof: TestFollowUpWithARefusedModeWritesNoTicket; core/edit/edit_test.go TestCreateWritesQuestionModeAndWaitingOn
- [x] Once the ticket is written the draft is closed for good: when only reading the board again fails, the new ticket is open with the message, and no further save can make a second one; test
  proof: TestFollowUpIsClosedOnceWrittenEvenIfTheReloadFails

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [-] failing test in internal/tui/followup_test.go: m.store.Recorder is a fake that also has CheckFresh. CheckFresh runs before a write, once for the readiness write of the create and once for setExtras; failing the second call makes setExtras fail once with nothing written. Then change title, goal, context, assignee and tier, press ctrl+s, expect one ticket with all new values
  proof: teamlead decision 2026-12-22: the follow-up is one write, there is no second write and no merge on a retry; replaced by the items below
- [-] second failing case: the fake's Record fails on its third call. The extra fields are then in the file although an error came back. Empty the question before the retry and expect it empty
  proof: teamlead decision 2026-12-22: the follow-up is one write, there is no second write and no merge on a retry; replaced by the items below
- [x] internal/tui/model.go, notify: add modeEdit to the modes a message returns to, and a case modeEdit in underlying in modal.go so the editor stays visible behind the message. Today the message leads to the board and the draft cannot be reached
- [-] internal/tui/followup.go: the draft remembers the field values the create wrote. The second write goes over editableFields: skip a field whose remembered value equals the draft; for a field without a remembered value skip it when the ticket on disk already holds the draft's value; write all others in one edit.Set. Forget the remembered value of every field in that write before it starts, so a failed write leaves them in doubt
  proof: teamlead decision 2026-12-22: the follow-up is one write, there is no second write and no merge on a retry; replaced by the items below
- [-] this one write replaces setExtras on the first save and on every retry. createFrom is then only used by the sign-off follow-up, whose fields never hold question, mode or waiting-on: let it call createOnly and delete createFrom and setExtras
  proof: teamlead decision 2026-12-22: the follow-up is one write, there is no second write and no merge on a retry; replaced by the items below
- [-] message of a failed second write: the new ticket's id, that its last changes are not written, the reason, and ctrl+s to try again
  proof: teamlead decision 2026-12-22: the follow-up is one write, there is no second write and no merge on a retry; replaced by the items below
- [-] tests for the remaining edges: another process changes the goal between the two saves while the draft changes only the title; the new ticket is gone from the board at the retry (draft stays open, no second ticket); an emptied title is refused and the draft stays open
  proof: teamlead decision 2026-12-22: the follow-up is one write, there is no second write and no merge on a retry; replaced by the items below
- [-] release note core/release/notes/H7EMA0.md, one line; gofmt, vet, go test -race ./internal/tui/; commit code, note and ticket file together
  proof: teamlead decision 2026-12-22: the follow-up is one write, there is no second write and no merge on a retry; replaced by the items below
- [x] ORDER: one worker does both tickets, H7EMA0 first with its own commit, then XKW1VW with its own commit. Each commit is green by itself
- [x] failing tests first. core/edit: a Spec with question, mode and waiting-on puts all three on the ticket; a control character in question or waiting-on, or an unknown mode, is refused and no file exists (one table); a Spec without them writes no new line into the file. internal/tui: all nine values are in the bytes of the first Record call and there are exactly two writes, the ticket and its readiness
- [x] core/edit/create.go: Spec gets Question, Mode and BlockedReason. Create checks them beside the other texts, before anything is written: CleanText for question and waiting-on (they keep their line breaks), CheckMode for mode, whose returned form is stored. Put them into fields; empty ones are left out of the file as today
- [x] internal/tui/followup.go: createOnly passes the three through Spec and loses its own checks. Delete writeRest, noteLeft and the draft's created, base and left
- [x] saveFollowUp: create refused, then message and draft stay as they are. Ticket returned, then first drop the draft and open that ticket in the detail view, only after that reload and load. A failure there is a message over the open ticket. This order must be in this commit: without 'created', a draft left open by a failed reload would make a second ticket
- [x] internal/tui/followup_retry_test.go: delete the retry-merge tests and what only they use. Keep one test by real keys: the save fails once with nothing written (a plain file where the tickets folder belongs, then put back), esc leads to the editor with everything typed, title, goal and question are changed, ctrl+s gives exactly one ticket with the last values. Add: refused mode keeps the draft and writes no ticket; a failed reload after the create (a plain file where the milestones folder belongs) leaves the ticket open and one ticket
- [x] keep as they are: modeEdit in notify (model.go) and in underlying (modal.go), and the sign-off follow-up calling createOnly
- [x] core/release/notes/H7EMA0.md: replace the line, the retry it describes was never released. gofmt, vet, go test -race ./core/edit/ ./internal/tui/, then ./internal/cli/; commit code, note and ticket file together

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
- **2026-12-22 10:11 · Kinan** — bughunt: change: blocker: internal/tui/followup.go:244 - What goes wrong: base is set once, at the create, and never moves to what a later write put on the ticket. Class: a value that already landed is still treated as not written. Example 1: the person types a question, the failed write reaches the file, another session then sets the question, and ctrl+s writes the person's old value over the newer one. Example 2: the write succeeds but the reload or load after it fails (followup.go:104 and 108), the person empties the question, and ctrl+s leaves the old question on the ticket and closes the draft as if saved. Confirmed by a temporary test run with go.sh test -run TestHunt ./internal/tui/ : example 1 ended with question mine instead of theirs-later, example 2 (.jaira/tags made a folder for one save) ended with question mine instead of empty.
- **2026-12-22 10:11 · Kinan** — bughunt: change: blocker: internal/tui/followup.go:268 - What goes wrong: noteLeft records any difference read back after a failed write as something this write left there, also when another session made it. Class: another writer's value is taken for our own and later overwritten. Example: the goal is changed to mine2 and saved, the write fails while another session sets the goal to theirs, the person changes the goal back to what it was at the create, and ctrl+s writes that over theirs. Confirmed by a temporary test run with go.sh test -run TestHuntTheirsDuring ./internal/tui/ : left held goal theirs after the failed save and the next save ended with mine instead of theirs.
- **2026-12-22 10:11 · Kinan** — hunt report: 2 findings, both change, on H7EMA0 as notes | read as a diff: internal/tui/followup.go internal/tui/followup_retry_test.go, with edit.Set, Store.Mutate and reload as far as writeRest leans on them | not checked: how often a real second session lands inside a failing write; other files of the ticket's commits were not read, the task limited this round to the fix since the last hunt
- **2026-12-22 10:11 · Kinan** — bughunt: done at 26ee752b - 2 findings (2 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: internal/tui/followup.go internal/tui/followup_retry_test.go internal/tui/signoff.go
- **2026-12-22 10:13 · Kinan** — Question to the teamlead, 2026-12-22, after the second hunt: 1. write a follow-up in one write (question, mode and waiting-on go into edit.Spec) and fix XKW1VW with it (recommended); 2. one write only, XKW1VW stays a follow-up; 3. keep the retry merge and fix the two cases found. Reason: the merge cannot know whose value it finds on the ticket.
- **2026-12-22 10:13 · Kinan** — Teamlead decision, 2026-12-22: a follow-up is written in one write. question, mode and waiting-on go into edit.Spec, the second write, its retry and the remembering of values (writeRest, noteLeft, base, left) go away. Reason: two hunt rounds found that a retry must guess whether a value on the ticket came from the failed write or from another session, and it guesses wrong. With one write there is nothing to guess. XKW1VW (create fails after the file is written) is fixed beside it as its own ticket on this branch, with its own commit and release note. Items 4, 5 and 6 described the retry and are replaced.
- **2026-12-22 10:13 · Kinan** — critique: two findings, the same two the bug hunt noted at 10:11. 1. internal/tui/followup.go:251 records what a write left only when it failed. When the write works but the reload after it fails, the draft stays open and a field emptied again is not written: the old text stays and the draft closes as saved (definition-of-done item 5). 2. internal/tui/followup.go:268 noteLeft takes any difference as its own, so text another session writes during a failing save is later overwritten (item 4). Instead: drop left and noteLeft and keep only base. After every edit.Set, worked or failed, read the ticket back and set base to the draft value for each field that now holds it. Write a field when it differs from the ticket and from base.
Why this shape: base is then the last state both sides knew, so 'the person changed it' always means changed since the last text that reached the ticket. One remembered value per field is enough.
Details: compare the read-back text in the form edit.Set stores it (an assignee under the jaira name, a line break in title, assignee and tier as a space), but keep the draft's own text in base. When the ticket cannot be read back, leave base alone, so nothing typed counts as saved.
What it means where another session writes after our text had reached the file: a field the person did not touch since keeps the other text; a field the person changed or emptied since takes the person's text (item 6).
Tried on 2026-12-22 in a copy outside the worktree: 88 combinations over all eight fields (reached the file or not, another session wrote or not, draft unchanged, changed or put back), both failing cases above and all existing follow-up tests pass with it. With the code of 26ee752b both cases fail.
Tests to add: write works and the reload fails (.jaira/tags is a folder for one save), then the question is emptied; another session writes during the failing save, then the field is put back; our text reached the file, another session changes it, ctrl+s without a further change.
- **2026-12-22 10:18 · Kinan** — Plan brought up to date on 2026-12-22 for the one-write decision. The critique's proposal to keep only base is dropped with it.
What goes: writeRest, noteLeft, created, base, left and their tests. What stays: the message leads back to the editor, and createFrom and setExtras stay deleted.
Danger found while planning: 'created' also protected the case where the create works and only reading the board again fails. The draft then stays open today. Without 'created' the next ctrl+s would make a second ticket, so the draft must close before the reload.
A create that fails after the file was written still makes a second ticket after this commit, as before this branch. XKW1VW closes that in the next commit.
CLI and web do not fill the three new Spec fields, so their tickets are the same bytes as before. A board template still supplies them where no body is given.
- **2026-12-22 10:39 · Kinan** — hunt report: 0 findings | follow-up hunt since 26ee752b: internal/tui/followup.go and core/edit/create.go read whole, signoff.go and model.go around the changed calls, modal.go whole | not checked: core/edit/edit_test.go and internal/tui/followup_retry_test.go were not read for defects, and no tests were run for this ticket.
- **2026-12-22 10:39 · Kinan** — bughunt: done at a5d131d8 - 0 findings (0 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/edit/create.go core/edit/edit_test.go core/release/notes/H7EMA0.md internal/tui/followup.go internal/tui/followup_retry_test.go internal/tui/modal.go internal/tui/model.go internal/tui/signoff.go
- **2026-12-22 10:41 · Kinan** — optimize: sent back. 1. core/edit/create.go, Create: delete the loop that copies question, mode and waiting-on into fields only when they are not empty. Put the three straight into the fields map beside the tier, as goal, context and tier already are. ticket.NewDoc leaves out empty fields, and a board template still fills an empty one, so the files stay the same. TestCreateWritesQuestionModeAndWaitingOn already checks that an empty one writes no line.
Nothing else to remove. Checked: writeRest, noteLeft, created, base and left are gone with no reference in the code. The message case for the editor in model.go and modal.go is still needed. Items marked as superseded match the teamlead decision.
- **2026-12-22 10:47 · Kinan** — hunt report: 0 findings | read as a diff since a5d131d8: core/edit/create.go with its callers (command, web and terminal board), internal/tui/followup.go. Empty question, mode and waiting-on are still not written to the file, and a board template still fills them as before | no test was run for that, it was read in create.go and schema.go.
- **2026-12-22 10:47 · Kinan** — bughunt: done at 84e39066 - 0 findings (0 change, 0 pre-existing), follow-up hunt; concurrency, error paths, input, permissions checked; files: core/edit/create.go core/edit/edit_test.go core/release/notes/H7EMA0.md internal/tui/followup.go internal/tui/followup_retry_test.go internal/tui/modal.go internal/tui/model.go internal/tui/signoff.go
- **2026-12-22 11:01 · Kinan** — review: done at 84e39066
- **2026-12-22 11:02 · Kinan** — report: fixed, reviewed and accepted on feat/2x6dmr, head 84e39066 | signoff, context unknown | open: nothing for this ticket; Kinan accepts it with the whole umbrella
- **2026-12-22 14:25 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
