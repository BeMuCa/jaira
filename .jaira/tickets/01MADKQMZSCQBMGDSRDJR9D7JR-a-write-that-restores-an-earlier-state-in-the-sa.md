---
id: 01MADKQMZSCQBMGDSRDJR9D7JR
title: A write that restores an earlier state in the same second is refused although it landed
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "A CLI write that lands exits 0, also when it brings the ticket back to a state it had earlier in the same second"
context: |-
  jaira set exits 3 'the ticket file here is older than its ref', but the change IS written to the file and the ref. A caller that believes the exit code retries or reports a failure that did not happen.
  Reproduced 5 of 5 on 9b8c73e0, CLI only, after 'jaira pull': within one second run 'jaira set <id> goal=g', then 'jaira set <id> tags=ui', then 'jaira set <id> tags='. The third exits 3; tags are empty afterwards.
  Also seen 3 of 8 in the browser: save in the new-ticket form, then at once 'jaira set <id> tags='.
  Likely cause (from reading, not traced): isStale in core/refsync/refsync.go calls a file stale on an equal updated-at when the ref has carried those bytes before.
  Related, opposite direction: J4GSJ9.
definition-of-done: "A test with three writes in one second whose last restores an earlier state: exit 0 and the ref holds it"
tags: []
blocked-by: []
related: []
follows: 01MA7AC9XJVA2EWBB890YWGZM3
commits: []
created-at: 2026-12-22T00:51:59Z
updated-at: 2026-12-22T10:27:27Z
updated-by: Kinan
claimed-by: DZQ75T-1385882
claimed-at: 2026-12-22T10:12:07Z
outcome-what: "refTicket returns the commit it read; isStale and hadBefore search only that commit's history (gitref.HadAt), so CheckFresh, pull, detached and Ahead judge a file against the ref state they read."
outcome-why: "Another process sending the queued write between the read and the history search made the file look old: exit 3 although it landed, and pull put the earlier state back."
outcome-resolves: "DoD 1: CLI test, three writes in one second. DoD 2: two race tests with a held git call, red before, green after. Checked concurrency (send between read and search), error paths (unreadable ref leases nothing, as before), CRLF lookup kept."
---

# A write that restores an earlier state in the same second is refused although it landed

## Definition of Done

- [x] A test with three writes in one second whose last restores an earlier state: exit 0 and the ref holds it
  proof: internal/cli/restoredstate_test.go TestAWriteThatRestoresAnEarlierStateInTheSameSecondLands
- [x] A write or pull that meets another process's send of the same ticket is neither refused as stale nor put back to the earlier state
  proof: core/refsync/flushrace_test.go TestAWriteMeetingAnotherFlushIsNotStale, TestAPullMeetingAFlushKeepsTheSentWrite

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] After the J4GSJ9 commit. Failing test first, core/refsync/flushrace_test.go TestAWriteMeetingAnotherFlushIsNotStale: three writes in one second, the last restoring the first's value; a git wrapper on PATH holds the third's next CheckFresh right after it read the ref, a second Syncer flushes, then it goes on. Expect no error and the ref holding the restored value. Fails today with 'older than its ref', and still fails with only the J4GSJ9 commit.
- [x] Failing test, same file, TestAPullMeetingAFlushKeepsTheSentWrite: the same hold inside Syncer.Pull. Expect the file unchanged. Today pull overwrites the just sent write with the state it read before.
- [x] Test in internal/cli: set goal=g, tags=ui, tags= in one second, flushRefs after each as in production, last one exit 0 and the ref with empty tags. Green on this base (WTHAEG fixed that form); it pins the definition of done. Retry the round if the second turned.
- [x] core/gitref/gitref.go: HadAt(sha, content), sharing had(). core/refsync/refsync.go: refTicket also returns the commit it read; isStale and hadBefore take that commit and search its history only, not the ref as it is by now; cache key is id, file digest, commit. Callers: CheckFresh (drop the separate SHA read as lease source, keep its error), refresh, detached, Ahead (the cached hash).
- [x] Write core/release/notes/R9D7JR.md, one line: '- Trust the exit code of a ticket write made while another jaira process is sending: it no longer exits 3 as older than its ref although it landed, and jaira pull no longer puts the earlier state back into the file.'
- [x] go vet and go test ./... in the container, gofmt on the changed files, then commit 2: fix(R9D7JR): code, tests, note and this ticket file

## Progress
- **2026-12-22 09:27 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50. One worktree (feat/j4gsj9, base origin/feat/web-board 6517b0ef) carries J4GSJ9, R9D7JR, PPS4GF, MKQ650 in this order; at least one commit per ticket. Workers are subagents of the dispatcher.
- **2026-12-22 09:49 · Kinan** — Traced (pre-process). The form in the context is already fixed on this base: 4 of 5 rounds exit 3 on 9b8c73e0, 0 of 5 on 6517b0ef (WTHAEG, detached() accepts the queued bytes).
What is still open, reproduced here with a held git call: CheckFresh reads the ref, another process (web server, second CLI) sends the queued write, CheckFresh then finds the queue empty and hadBefore searches the ref as it is NOW. The file is in it, as its tip, so the file counts as old: exit 3 although it landed. It needs no restored state, any write can meet it.
Same cause in Syncer.refresh: 'jaira pull' then overwrites the file with the state it read before the send. The remote keeps the right one.
Fix: search the history of the commit that was read. The restored-state half (Box.Past knows the bytes) goes away with J4GSJ9, where no two writes share a stamp; that commit comes first.
- **2026-12-22 10:27 · Kinan** — CatchUpMilestones also asks the live ref (MilestoneHad) but checks the queue first under the milestone lock, so no send can put the file's bytes there meanwhile: left alone. The git wrapper in flushrace_test.go holds the first 'git show' after arming, which is refTicket in CheckFresh and in refresh.
