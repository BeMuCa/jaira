---
id: 01MAEG7P97A1WV91ESCPXKW1VW
title: A create that fails after writing the file makes a second ticket on retry
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "Saving a follow-up again after a failed create makes one ticket, not two."
context: |-
  In the terminal board, a follow-up whose first save fails late is on the board twice after the second save.
  edit.Create in core/edit/create.go writes the ticket file first. Then it records the write for the remote and derives readiness. If one of these fails it returns an error and no ticket.
  saveFollowUp in internal/tui/followup.go then does not know the id, and the next save creates another ticket.
  Run on 2026-12-22 with a recorder that fails on the first or on the second write: two new tickets each time. Older than H7EMA0.
  Fix direction: return the created ticket together with the error, and let the callers (terminal board, CLI, web) decide.
definition-of-done: "a create that fails after the file was written, followed by a second save of the same draft, leaves exactly one new ticket; test with a recorder that fails once"
tags:
  - tui
blocked-by: []
related: []
follows: 01MADB7FA6APBMRBR0H6H7EMA0
commits: []
created-at: 2026-12-22T09:10:04Z
updated-at: 2026-12-22T10:35:50Z
updated-by: Kinan
claimed-by: DZQ75T-2050530
claimed-at: 2026-12-22T10:20:54Z
outcome-what: edit.Create hands back the written ticket beside the error. The terminal board opens it and says what failed; sync-tasks keeps it in its task map; the store create reads the ticket back before writing the file.
outcome-why: "A create that failed after writing the file returned no ticket, so saving or syncing again made a second one."
outcome-resolves: "Command and web answer as before, pinned by tests green before and after. Late failures in the board open one ticket, and a second sync run finds the first."
---

# A create that fails after writing the file makes a second ticket on retry

## Definition of Done

- [x] a create that fails after the file was written, followed by a second save of the same draft, leaves exactly one new ticket; test with a recorder that fails once
  proof: internal/tui/latecreate_test.go TestFollowUpThatFailsLateIsOneTicket
- [x] After a create that failed after writing the file, text the person typed is on the ticket or still on screen; test
  proof: TestFollowUpThatFailsLateIsOneTicket: typed goal and question are on the ticket
- [x] CLI create, web create and sync-tasks answer a create that failed after writing the file as they do today: same exit code, same answer; a test each, or the existing one named in the proof
  proof: internal/cli/latecreate_test.go TestCreateThatFailsLateIsNoSuccess (command, web) and TestSyncTasksThatFailsLateIsNoSuccess, green before and after the change
- [x] edit.Create returns a ticket exactly when its file is on the disk, beside the error when a later step failed; one table test over the three late failures (recording, readiness, tag list) and one refusal with no file and no ticket
  proof: core/edit/latecreate_test.go TestCreateReturnsTheTicketItWroteBesideTheError
- [x] the store create leaves no file behind when the new ticket cannot be read back; test
  proof: core/edit/latecreate_test.go TestStoreCreateLeavesNoUnreadableFile
- [x] the plain 'new ticket' prompt and the follow-up from the sign-off open the written ticket with the warning as well; a test each
  proof: internal/tui/latecreate_test.go TestPromptAndSignOffThatFailLateOpenTheTicket
- [x] a second sync-tasks run after a late failure finds the ticket of the first run instead of making another; test
  proof: internal/cli/latecreate_test.go TestSyncTasksDoesNotWriteATicketTwice
- [x] acceptance rule: showing a ticket that exists with a warning is better than an error that hides it; the CLI and the web never call it a success
  proof: tui: the message says the ticket is written but what failed; cli and web keep their error (TestCreateThatFailsLateIsNoSuccess)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] ORDER: the same worker, after the H7EMA0 commit is made and green; one commit of its own
- [x] tests for today's answers first, green before the change: with a plain file where the outbox keeps its tickets, 'jaira create' and 'jaira sync-tasks' print nothing on stdout and return the uncoded 'was not recorded for the remote' error, POST tickets in the web answers 500 with it; the same for create and web with .jaira/tags being a folder and a tag given. They must pass unchanged at the end
- [x] core/ticket/store.go, Create: decode the new document before WriteAtomic instead of after it, and say in the comment that a returned ticket means the file is written, also beside an error. Nothing else in that file; feat/j4gsj9 works on it too
- [x] core/edit/create.go: once Store.Create returned a ticket, every later return hands back the Created with it. Recording failed: return at once, as today. Readiness failed: keep the newest ticket there is, since refreshReady gives none when the lock fails. Tag list failed: return with the error. Comment on Create: an error always means not a success, a Created beside it means the file exists
- [x] internal/tui: createOnly hands the ticket on beside the error. One helper for the three callers (saveFollowUp, followUp in signoff.go, createTicket in model.go) opens a written ticket: detail first, then reload and load, then one message with the ticket's id, that it is written, and what failed. The follow-up lands in the detail view, the other two in the field editor as today. No ticket returned: the refusal as today
- [x] internal/cli/sync.go, new ticket: when Store.Create returns a ticket beside the error, remember it in the task map and save the map, then return the same error. The digest is not stored, so the next run goes over the list again
- [x] tests in internal/tui with a fake that fails the first Record, then the second Record, then the second write's CheckFresh: ctrl+s, one ticket with everything typed on it, message names it, esc leads to that ticket, ctrl+s or n makes no copy of the draft. The same first failure for the prompt and the sign-off follow-up
- [x] leave tickets.go and web_write.go alone: both return on the error before they look at the ticket. Release note core/release/notes/XKW1VW.md, one line. gofmt, vet, go test -race ./core/ticket/ ./core/edit/ ./internal/tui/, then ./internal/cli/; commit code, note and ticket file together

## Progress
- **2026-12-22 10:14 · Kinan** — Teamlead decision, 2026-12-22: worked on feat/2x6dmr beside H7EMA0, own commit, own release note. Conditions: a ticket returned beside an error must never be read as success by another caller of edit.Create or the store create (CLI, web, sync-tasks): exit codes and answers stay as today, each with a test or an existing one named. internal/cli/web_write.go is not touched (feat/0z7v07 works on it for T6WC9A). core/ticket/store.go is also changed by feat/j4gsj9: keep the change in the store create small.
- **2026-12-22 10:18 · Kinan** — All callers, looked at on 26ee752b:
edit.Create: 'jaira create' (internal/cli/tickets.go), the web (web_write.go CreateTicket), the terminal board's follow-up, sign-off follow-up and new-ticket prompt. The first two return on the error before touching the result, so a ticket beside the error changes nothing for them.
Store.Create: edit.Create and sync-tasks. No other caller outside tests. It already returns the ticket beside a recording error; edit.Create throws it away.
Run in a copy outside the worktree on 2026-12-22: with the outbox blocked, create and sync-tasks print nothing on stdout and return an uncoded error, the web answers 500, and each leaves one ticket file behind. The same for create and web when the tag list cannot be read.
A second sync-tasks run with the same task then leaves a second ticket. That is this ticket's fault in another place, so it is fixed here with the task map; the answer stays the same.
The store create writes the file before it checks that it can be read. Run: with a broken field it returned no ticket and left an unreadable file. Checking first removes that case.
A failing WriteAtomic leaves no new file: the rename is its last step.
Why not go on after a failed recording: the answer has to stay an error anyway. The next change to the ticket records the whole file again. Until then its readiness flag can read false.
New-ticket prompt: decided to treat it the same, since the typed title is on the ticket. A refusal that wrote nothing still loses the typed title there; that is older and not part of this.
A retried 'jaira create' or a second press in the web still makes a second ticket, because their answers must stay. T6WC9A changes the web answer; a ticket beside the error is what it needs.
HKV7KM in the backlog describes the same fault as this ticket. It can be rejected as a duplicate by a person.
