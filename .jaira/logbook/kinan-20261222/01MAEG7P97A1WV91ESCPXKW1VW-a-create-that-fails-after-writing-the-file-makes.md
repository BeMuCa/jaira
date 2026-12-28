---
id: 01MAEG7P97A1WV91ESCPXKW1VW
title: A create that fails after writing the file makes a second ticket on retry
status: done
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
commits:
  - a5d131d8ce600fd51dda0820272ddb7fa09713f1
  - 84e39066cf69928447f1fb3dd1a1638e989ed482
  - a61456ca6d5f30c7646c8982bfcb1355aa25eaf8
  - 0536ad042839920c1a59ce0832c2dd915c7be292
created-at: 2026-12-22T09:10:04Z
updated-at: 2026-12-22T14:25:24Z
updated-by: Kinan
claimed-by: DZQ75T-3054855
claimed-at: 2026-12-22T10:40:50Z
outcome-what: edit.Create hands back the written ticket beside the error. The terminal board opens it and says what failed; sync-tasks keeps it in its task map; the store create reads the ticket back before writing the file.
outcome-why: "A create that failed after writing the file returned no ticket, so saving or syncing again made a second one."
outcome-resolves: "Command and web answer as before, pinned by tests green before and after. Late failures in the board open one ticket, and a second sync run finds the first."
review-summary: "Creating a ticket can fail after its file is already written, for example when the change cannot be recorded for the remote. Until now the caller got only an error, so saving again made a second ticket. edit.Create now hands back the written ticket beside the error. The terminal board opens that ticket and says that it is written and what failed; this covers the follow-up, the follow-up from the sign-off and the new-ticket prompt. 'jaira sync-tasks' remembers the ticket, so the next run finds it. 'jaira create' and the web still answer with the same error as before. The store also checks that a new ticket can be read before it writes the file. Closing a saved follow-up puts the cursor back on its source ticket. Tried with the built program and a blocked recording folder: one ticket in the board with the typed goal, and the second sync run created none. The one-line titles of HFZQ85 and the delete refusal of FZBPD2 still hold."
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: the message about a ticket that was written has the heading REFUSED, like every error in the terminal board; the text below it is right
  note: elsewhere: internal/tui/model.go:2272 - leaving a saved follow-up by deleting it with X keeps the two-pane view, so the next ticket opens beside the old one; reject and accept look the same by reading; older, found by the bug hunt, new ticket
  note: elsewhere: internal/cli/tickets.go:252 - jaira create prints no id after such a failure, so running it again makes a second ticket; older, filed as 203HNH, and T6WC9A covers the web
  note: elsewhere: internal/cli/sync.go - a sync that stops on another error forgets tickets it already created; older, filed as 0FBH6V
  note: elsewhere: HKV7KM describes the same fault as this ticket; a person can reject it as a duplicate
test-verdict: "pass: Head 84e39066: build, gofmt, go vet, go test -race of all packages, npm test 470/470, e2e Chromium and Firefox 78/78 pass; check-ticket-commits is red on 6e724f62 only. DoD 1-8 verified by the named tests. Tried with the built binary: a create whose record fails exits 1 with empty output and one file; after a failed sync-tasks the second run creates nothing and the board shows one ticket. Terminal board behaviour checked through its tests only."
hunt-verdict: "pass: bughunt done at 84e39066, 0 change, 1 pre-existing (filed as FYW1R9); older findings from the round at a5d131d8 are 203HNH and 0FBH6V"
review-verdict: "accept: all eight criteria hold; a late failure leaves one ticket, and command and web never call it a success"
review-round: 2
review-check: |-
  The failure has to be forced, so this uses a scratch board with a remote. Use a bash shell.
  1. Run: mkdir /tmp/late && cd /tmp/late && git init --bare remote.git && git init board && cd board
  2. Run: git remote add origin ../remote.git && git commit --allow-empty -m start && git push origin HEAD
  3. Run: export JAIRA_HOME=/tmp/late/home && jaira init && jaira share && jaira create "Source"
  4. Run: ls -d /tmp/late/home/state/*/outbox - this is the recording folder; go on with its path as OUT, for example OUT=$(ls -d /tmp/late/home/state/*/outbox)
  5. Run: mv $OUT/tickets $OUT/tickets.off; touch $OUT/tickets - recording now fails.
  6. Run: echo '{"tasks":[{"id":"1","subject":"late task"}]}' | jaira sync-tasks - you should see "the write was not recorded for the remote".
  7. Run: jaira - pick this board, open "late task", press n, type a goal, press ctrl+s. You should see "<handle> is written, but:" and the reason.
  8. Press esc. The new ticket is open with your goal. Press ctrl+s again: nothing new is made. Leave the board.
  9. Run: rm $OUT/tickets; mv $OUT/tickets.off $OUT/tickets
  10. Run the command of step 6 again. You should see "0 created". Run: ls .jaira/tickets - one "late task" and one follow-up of it.
review-verdict-gaps: |-
  note: limit: the message about a ticket that was written has the heading REFUSED, like every error in the terminal board; the text below it is right
  note: elsewhere: internal/tui/model.go:2272 - leaving a saved follow-up by deleting it with X keeps the two-pane view, so the next ticket opens beside the old one; reject and accept look the same by reading; older, found by the bug hunt, new ticket
  note: elsewhere: internal/cli/tickets.go:252 - jaira create prints no id after such a failure, so running it again makes a second ticket; older, filed as 203HNH, and T6WC9A covers the web
  note: elsewhere: internal/cli/sync.go - a sync that stops on another error forgets tickets it already created; older, filed as 0FBH6V
  note: elsewhere: HKV7KM describes the same fault as this ticket; a person can reject it as a duplicate
---

# A create that fails after writing the file makes a second ticket on retry

## Definition of Done

- [x] a create that fails after the file was written, followed by a second save of the same draft, leaves exactly one new ticket; test with a recorder that fails once
  proof: internal/tui/latecreate_test.go TestFollowUpThatFailsLateIsOneTicket
- [x] After a create that failed after writing the file, text the person typed is on the ticket or still on screen; test
  proof: TestFollowUpThatFailsLateIsOneTicket: typed goal and question are on the ticket
- [x] CLI create, web create and sync-tasks answer a create that failed after writing the file as they do today: same exit code, same answer; a test each, or the existing one named in the proof
  proof: internal/cli/latecreate_test.go TestCreateThatFailsLateIsNoSuccess (command, web) and TestSyncTasksDoesNotWriteATicketTwice; the answers were pinned green before the change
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
- **2026-12-22 10:38 · Kinan** — bughunt: pre-existing: internal/cli/tickets.go:252 - class: a caller drops the ticket that edit.Create hands back beside the error, so nothing says it exists and doing it again makes a second one; example: 'jaira create x' on a board with a remote whose outbox cannot be written exits with 'the write was not recorded for the remote' and no id, and the second run leaves two tickets. The same happens when the readiness write or the tag list fails. EDH4T7 says XKW1VW covers create, and T6WC9A covers only the web create (internal/cli/web_write.go:72). blame: the return is older than the XKW1VW commit; ran: temporary Go test running create twice with a plain file at outbox/tickets (2 tickets).
- **2026-12-22 10:39 · Kinan** — bughunt: pre-existing: internal/cli/sync.go:217 - class: sync-tasks saves its task map only at the end, so any failure after a create in the same run forgets that ticket and the next run writes it again; the same early returns are at sync.go:204 when Create returns no ticket and sync.go:228 for blocked-by; example: a payload with a new task followed by a renamed mapped task whose ticket lock is held: the run fails with 'timed out waiting for lock' after writing the new ticket, and the next run creates it a second time. blame: 8081e7daf, before the ticket; ran: temporary Go test (2 tickets after the failed run, 3 after the next).
- **2026-12-22 10:39 · Kinan** — hunt report: 2 findings, 0 change, 2 pre-existing, both as notes on XKW1VW | first hunt: core/edit/create.go, internal/tui/followup.go, signoff.go and internal/cli/latecreate_test.go, core/edit/latecreate_test.go read whole; core/ticket/store.go, internal/tui/model.go and internal/cli/sync.go read only around create, reload, notify and the sync command | not checked: the rest of those three large files and internal/tui/latecreate_test.go past its first 60 lines; no full package tests run because of machine load.
- **2026-12-22 10:39 · Kinan** — bughunt: done at a5d131d8 - 2 findings (0 change, 2 pre-existing) in 9 files, first hunt; concurrency, error paths, input, permissions checked; files: core/edit/create.go core/edit/latecreate_test.go core/release/notes/XKW1VW.md core/ticket/store.go internal/cli/latecreate_test.go internal/cli/sync.go internal/tui/followup.go internal/tui/latecreate_test.go internal/tui/model.go internal/tui/signoff.go
- **2026-12-22 10:40 · Kinan** — critique: one finding. internal/tui/followup.go:99 openWritten now puts the board cursor on the new follow-up, also when it is saved in the two-pane view. esc then leads back to the ticket it was written for, but closeFollowUp leaves the cursor on the follow-up, and the key m moves the card under the cursor: the wrong ticket is moved. Before this commit the cursor stayed on the source. In closeFollowUp add m.selectByID(f.src.ID) after m.detail = f.src, with a test.
How to see it: open a ticket, n, type a title, ctrl+s, esc, then m and a lane. The follow-up moves, not the ticket on screen. Shown on 2026-12-22 with a throwaway test in a copy outside the worktree; with the one line added it passes.
Test to add: after ctrl+s and esc the ticket on screen is also the one m moves.
Checked and fine: the only callers of edit.Create are 'jaira create', the web and three places in the terminal board, and of the store create edit.Create and sync-tasks. The command and the web return on the error before they touch the ticket; web_write.go is unchanged. The change in core/ticket/store.go only checks before it writes, and a failing write leaves no file. A trial merge with feat/j4gsj9 (0c5e89cd) and with feat/0z7v07, written to no branch, has no conflict. In the copy the tests of core/ticket, core/edit and internal/tui and the create and sync tests of internal/cli pass.
- **2026-12-22 10:45 · Kinan** — blockTags keeps its unread return value: it shares the table type with blockOutbox, whose path the sync test needs.
- **2026-12-22 10:47 · Kinan** — bughunt: pre-existing: internal/tui/model.go:2272 - The two-pane follow-up view is not cleared when another key leaves the detail view. Class: every exit from the detail view that sets the board mode without clearing m.follow. Deleting with X is the confirmed example; reject (model.go:2352 and 2377) and accept (signoff.go:203) look the same by reading. Example: save a follow-up, delete it with X, open an unrelated ticket. It is drawn beside the old source ticket, and esc shows the old source instead of the board. Since this branch esc also moves the cursor there (followup.go:127). openDetail (model.go:1859) never resets the split. Blame: the exits are older than these tickets. Ran: a temporary test in internal/tui with the X key, the split stayed set and esc showed the old source.
- **2026-12-22 10:47 · Kinan** — hunt report: 1 finding, 0 change, noted on XKW1VW | read as a diff since a5d131d8: core/edit/create.go, internal/tui/followup.go and their callers, internal/cli/latecreate_test.go, internal/tui/followup_retry_test.go | reject and accept leaving the split open were read, not run. When the source card is hidden from the board, m still acts on another card; that is VHPKBJ and was not repeated.
- **2026-12-22 10:47 · Kinan** — bughunt: done at 84e39066 - 1 finding (0 change, 1 pre-existing), follow-up hunt; concurrency, error paths, input, permissions checked; files: core/edit/create.go core/edit/latecreate_test.go core/release/notes/XKW1VW.md core/ticket/store.go internal/cli/latecreate_test.go internal/cli/sync.go internal/tui/followup.go internal/tui/followup_retry_test.go internal/tui/latecreate_test.go internal/tui/model.go internal/tui/signoff.go
- **2026-12-22 11:01 · Kinan** — review: done at 84e39066
- **2026-12-22 11:02 · Kinan** — report: fixed, reviewed and accepted on feat/2x6dmr, head 84e39066 | signoff, context unknown | open: nothing for this ticket; Kinan accepts it with the whole umbrella
- **2026-12-22 14:25 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
