---
id: 01MADW5QG4RKDSWF8RVQMKQ650
title: "Archive, File away and Reject move a ticket off the board without the ticket lock"
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: "A write that runs beside archive, logbook, reject or delete is either kept or refused: a ticket never ends up both on the board and in the archive, and only a ticket still in the terminal lane is filed"
context: |-
  Archiving or filing a ticket while another session writes it can leave it in two places or file unfinished work.
  Seen at 6d2fb769 on a scratch board: 'jaira note <id> x & jaira archive <id> & wait' left the ticket on the board AND in the archive (1 of 60).
  'jaira logbook <id>' beside 'jaira move <id> --to todo --force' filed a ticket whose status was todo (2 of 50).
  Cause: core/ticket/store.go Archive (line 414), Reject (466), Delete without a version (543) and Logbook (582) check the ticket, then move the file without the ticket lock. core/edit/file.go Logbook checks the terminal lane once and never again.
  The web panel's Archive, File away and Reject reach the same functions.
  Delete was read, not reproduced. Older than Z5WFVA and 82PDE7; found by their bug hunt.
definition-of-done: "Archive, logbook, reject and delete check and move the ticket under the ticket lock; logbook checks the terminal lane inside it; a test runs a parallel write against each and finds the ticket in one place only"
tags:
  - concurrency
blocked-by: []
related: []
follows: 01MADG3KC9HPF2BEVQ0H82PDE7
commits: []
created-at: 2026-12-22T03:19:29Z
updated-at: 2026-12-22T11:52:56Z
updated-by: Kinan
claimed-by: DZQ75T-1884202
claimed-at: 2026-12-22T11:32:41Z
outcome-what: "Archive, logbook, reject and delete check and move the ticket under its lock (Store.hold); logbook and sweeps re-check the lane inside it; the stale-file refresh of pull reads under it"
outcome-why: "They moved or removed a file without the lock every write holds, so a parallel write left a ticket on the board and in the archive, or filed unfinished work"
outcome-resolves: "A parallel write is now kept or refused as not_found: one place only; sweeps and logbook leave a ticket that left the lane; pull does not write a filed ticket back. Race tests fail before and pass after"
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "Tests only. behind_test.go: the two pull tests share pullWhileHeld; offboard_race_test.go: one-shot hook as an atomic flag, filed as a bool, the extra write operation without copying a row. Left: the three small recorders in ticket and edit tests, each does another thing in another package; the after-done check in both edit.Logbook and Store.Logbook, sweeps reach only the second; the lookup by id after the wait in hold. Mutants for early unlock, prefix lookup, no second lookup and pull without lock go red."
---

# Archive, File away and Reject move a ticket off the board without the ticket lock

## Definition of Done

- [x] Archive, logbook, reject and delete check and move the ticket under the ticket lock; logbook checks the terminal lane inside it; a test runs a parallel write against each and finds the ticket in one place only
  proof: core/ticket/store.go hold() in Archive/Reject/Delete/Logbook; core/ticket/offboard_race_test.go TestAWriteBeforeLeavingTheBoard; core/edit/logbook_race_test.go TestLogbookChecksTheLaneAsItFiles
- [x] A write that waited for the lock finds the ticket gone, is refused as not found (ticket.ErrNotFound, exit code of not_found) and does not write the file again; shown for archive, logbook and reject, and for a write that comes before delete
  proof: TestAWriteWhileLeavingTheBoard (archive, logbook, reject); TestAWriteBeforeLeavingTheBoard/delete; store.go hold() maps a missing file to ErrNotFound
- [x] 'jaira logbook --all', a lane that files on entry and a lane cap leave a ticket on the board that left the lane after the list was read; shown by a test
  proof: core/ticket/trim_test.go TestASweepLeavesATicketThatLeftTheLane (FileLane serves logbook --all and lane on entry, TrimLane the cap)
- [x] 'jaira pull' of a file older than its ref does not write the ticket back beside an archive; shown by a test
  proof: core/refsync/behind_test.go TestAPullDoesNotWriteBackAFiledTicket
- [x] No path takes the lock of one ticket twice: the full suites of core and internal pass without 'timed out waiting for lock'
  proof: go test -race ./... (core group and the rest) green, no 'timed out waiting for lock' in the output

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Failing test, new file core/ticket/offboard_race_test.go, TestAWriteBeforeLeavingTheBoard for archive, logbook, reject, delete: a real Mutate holds the lock inside its fn, starts the operation there and waits until it returned or 1 s passed, then writes. Expect: no file on the board, one filed (none after delete). Red today for archive, logbook, delete: the operation ignores the lock, Mutate then creates the file again. Reject is green here, its own Mutate waits
- [x] Failing test, same file, TestAWriteWhileLeavingTheBoard for archive, logbook, reject: a test Recorder with CheckFresh starts a parallel Mutate at the moment the operation has checked and not yet moved (for reject: once the ticket carries the rejection), fails if that moment never came. Expect: one place, writer refused with ErrNotFound. Red today for all three: file on the board and filed away
- [x] Failing test, core/ticket/trim_test.go: FileLane whose prepare moves the ticket to todo, and TrimLane over two tickets where RecordFiled of the first moves the second. Expect: the moved ticket stays, no error. Red today: it is filed with status todo
- [x] Failing test, core/edit/logbook_race_test.go: a test Recorder puts status todo into the file when StampCommits records, so after edit.Logbook's own check. Expect: refusal not_terminal, ticket on the board. Red today: filed with status todo
- [x] Failing test, core/refsync/behind_test.go: the test holds the ticket lock, starts Pull of a stale file, moves the file into the archive, releases. Expect: Pull refused, no file on the board. Red today: Pull writes without waiting
- [x] core/ticket/store.go: split Mutate into hold (resolve, lock, read again; a file gone by then is ErrNotFound) and write (CheckFresh, fn, touch, write, record). Behaviour of Mutate stays, except the clearer refusal
- [x] core/ticket/store.go: Archive, Logbook, Delete and Reject start with hold and keep the lock until the move is recorded. Reject stamps and archives under one lock through an unexported archive(t); it must not call Mutate or Archive. onlyOnRef goes: hold refuses a ref-only ticket with the same error
- [x] Logbook and Delete take a check func(*Ticket) error that runs under the lock (nil: none). core/ticket/trim.go passes 'still in this lane' and skips a ticket that left; tests that call Store.Logbook or Store.Delete pass nil
- [x] core/edit/file.go: move Logbook's terminal-lane and after-done checks into one function, called before the stamp and again as the check of Store.Logbook. Delete passes its version comparison as the check and drops its own s.Lock: kept, it would wait for itself until the 5 s timeout
- [x] core/refsync/refsync.go refresh: after the fetch take Store.Lock(id), then read the file by its path, not through Store.Load, which falls back to the ref; a missing file is ErrNotFound
- [x] core/release/notes/MKQ650.md, one line starting '- ': run the command again on the filed ticket after 'jaira restore' when a write is refused as not found because another session archived, filed, rejected or deleted the ticket meanwhile; 'jaira logbook' refuses a ticket that left the terminal lane meanwhile
- [x] gofmt the changed files, go vet ./..., tests of core and internal, the new race tests also with -race -count=20, then one commit 'fix(MKQ650): ...' with code, note and ticket file

## Progress
- **2026-12-22 09:27 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50. One worktree (feat/j4gsj9, base origin/feat/web-board 6517b0ef) carries J4GSJ9, R9D7JR, PPS4GF, MKQ650 in this order; at least one commit per ticket. Workers are subagents of the dispatcher.
- **2026-12-22 09:41 · Kinan** — Planning. The class: a ticket file is moved or removed by code that read it without the lock every write holds.
The lock is a file made with O_EXCL, so it is not reentrant: taken twice by one call it waits 5 s and fails.
Where that would happen once Archive, Logbook, Reject and Delete lock themselves: Store.Reject (calls Mutate, then Archive; safe one after the other, not nested) and edit.Delete with a version (holds s.Lock while calling Store.Delete, used by the web). No other caller holds the ticket lock: edit.Archive, edit.Logbook, edit.Reject and FileLane's prepare call StampCommits, which has released it again; move.Move settles the lane after its Mutate; the merge of a refused write (refsync/ticketmerge.go) and Syncer.restore lock but call none of the four; CLI restore and milestone filing hold the milestone lock, another name.
Why one lock for the whole Reject: between two locks a timeout or an archive of the same name would leave a rejected ticket in tickets/, which no board lists.
Why the check is a parameter and not a second method: whoever files a ticket has to say what must still hold, or it does not compile.
The lock name stays the one from the file name, as Mutate and refsync use it.
Checked in a scratch copy of 6517b0ef: the store, FileLane, edit.Logbook and Pull tests fail as described, the store ones in 3 of 3 runs. TrimLane was not run. A prototype of this plan passes them and the suites of core/ticket, edit, refsync, move, link, web, lane, internal/cli and internal/tui.
The waits in the tests are upper limits: a slow machine can hide the old fault, it cannot fail the fixed code.
Other branches: feat/2x6dmr changes only the text of the 'referenced' refusal in edit.Delete, a few lines above. internal/cli/web_card_test.go (feat/tq4yrm) needs ', nil' in two Store.Logbook calls.
- **2026-12-22 09:42 · Kinan** — Decision (dispatcher): the lock around the stale-file refresh of 'jaira pull' stays in this ticket, because its goal (never both on the board and in the archive) is broken without it. Release, restore and placing on a ref stay in 83CTAD. Before building: take in origin/feat/web-board if feat/2x6dmr is in it.
- **2026-12-22 11:03 · Kinan** — Built as planned. Decided: a writer that waits while a pull renames the file (title changed on the ref) also gets 'not found' (a raw ENOENT before); running it again works. A sweep still runs prepare (commit stamp) on a ticket that left the lane before it is refused the move, and a ticket gone meanwhile is reported as before. The refsync test must not receive from its channel twice: the first version hung on the unfixed code.
- **2026-12-22 11:09 · Kinan** — Critique finding, confirmed by two tests and fixed: a write or pull that waited behind a title rename read the old path and said 'not found'. Store.hold and refsync refresh now look the file up again under the lock, files only. Replaces what the earlier note says about that case.
- **2026-12-22 11:23 · Kinan** — critique round 1 of 1534b81d and 2f7672f0. Store.hold with check and move under one lock is the right shape. One blocker, one edge.
BLOCKER: core/ticket/store.go hold, the second lookup (2f7672f0). It calls resolve(id) with the id taken from the file NAME. A ticket file may be named by hand; resolve then takes that name part as a prefix or suffix and can match another ticket. Run: ticket A lies in 1-fix.md, ticket B has an id ending in 1. 'delete A' waits for the lock, A is archived meanwhile, and B is deleted, with no error. Archive moves B away and a write goes into B the same way. 1534b81d alone answers not found. Fix: remember the id the file declares (idOf(path) before the lock) and look that one up exactly in idIndex, never by prefix. Tried: all three cases answer not found, core/ticket and core/edit green, the rename test included.
EDGE: core/ticket/offboard_race_test.go says delete has no moment to stop at. It has one now, the check argument. If Delete gives its lock back right after taking it, no test fails. Add delete to TestAWriteWhileLeavingTheBoard with the write started from check.
Checked, let stand:
- No ticket lock is taken twice: a build that panics on any ticket-lock timeout ran core/ticket, edit, refsync, move, lane, web, snapshot, internal/cli and tui without one.
- No network under the lock: pull and the merge of a refused write fetch before it. Under it only local git calls (freshness, record), as in every write before.
- Process killed: between move and record the file is filed and the ref keeps its last sent state; between Reject's write and its move a rejected file stays in tickets/, as before, with a shorter window.
- Refused writer: CLI not_found, web 404, TUI shows the text. Reject on a ref-only ticket now says so instead of 'not found', like archive; the callers send such a ticket to the ref path before.
- Mutants red: archive, logbook, reject giving the lock back early, no lane check in the sweeps, no second check in logbook, no version check in delete, no second lookup. Pull giving the lock back early stays green; the race test R9D7JR owes covers that.
- A sweep that stamps commits on a ticket that left the lane: not this ticket's. The goal is about where the file ends up, your note of 11:03 names it, and the stamp adds only true commits and a new updated-at.
- Syncer.restore is 83CTAD.
- **2026-12-22 11:32 · Kinan** — Round 2: hold remembers the id the file declares and looks exactly that up after waiting. refsync's refresh uses localPath, an exact file-name id match, so it cannot take another ticket. The delete row of TestAWriteWhileLeavingTheBoard is red when Delete gives the lock back early. Seen, not changed, older: for a hand-named file hold's callers still record the file-name fragment as the ref id.
- **2026-12-22 11:42 · Kinan** — critique round 2 of aded576a: no findings. The lookup after the wait is exact and takes the declared id, so the name part can no longer match another ticket; the three cases of round 1 answer 'not found'. Delete is now in the test with the check as its moment.
Odd files, run: a file left without a readable id is refused with 'missing required field "id"'. Two files declaring one id: when the first leaves, the second is used, as any later command would. A file renamed by hand to its full name meanwhile is found.
Not a finding, older than this branch: if a person puts another ticket under the very same hand-given file name while a command waits, the command acts on that one. Names jaira gives carry the full id, so it needs two renames by hand within the wait. Comparing t.ID with the declared id after LoadFile would refuse it.
The ref named after the file name's fragment is real on 6517b0ef and filed as its own ticket following this one.
