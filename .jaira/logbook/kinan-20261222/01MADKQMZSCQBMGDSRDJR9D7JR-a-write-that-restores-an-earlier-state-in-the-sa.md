---
id: 01MADKQMZSCQBMGDSRDJR9D7JR
title: A write that restores an earlier state in the same second is refused although it landed
status: done
ready: true
creator: Kinan
assignee: "Kinan"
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
commits:
  - 855f3fd5c7e450beb9396cd2add1a5444df28c9b
  - 905f405e61da9011ae5ad385925d8216fb4ffc7e
  - 0d825d58f1aede39c360240b1c3d29f6a618972c
  - 390a0b1b41097d0667252715b4e660451ef3188a
  - 265ff93605dc5cf5dee7a0fca406c57645bbc93d
  - adf71c7e9098de64f88d1c42b3b7228cf1d97b85
created-at: 2026-12-22T00:51:59Z
updated-at: 2026-12-22T16:34:33Z
updated-by: Kinan
claimed-by: DZQ75T-858943
claimed-at: 2026-12-22T14:58:59Z
outcome-what: "refTicket returns the commit it read; isStale and hadBefore search only that commit's history (gitref.HadAt), so CheckFresh, pull, detached and Ahead judge a file against the ref state they read."
outcome-why: "Another process sending the queued write between the read and the history search made the file look old: exit 3 although it landed, and pull put the earlier state back."
outcome-resolves: "DoD 1: CLI test, three writes in one second. DoD 2: two race tests with a held git call, red before, green after. Checked concurrency (send between read and search), error paths (unreadable ref leases nothing, as before), CRLF lookup kept."
review-summary: "jaira judges whether a ticket file is old by looking at the ticket's shared history. It used to read the current state first and search the history a moment later, so when another jaira process sent the change in between, the file looked old: exit 3 although it had landed, and pull wrote the earlier state back. Now one commit is read and only that commit's history is searched, for every place that asks. Pull also takes the ticket lock before it reads and replaces the file. The original report (three writes in one second) was already gone on the base; a test keeps it that way."
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: the original three-writes case was already fixed before this branch by WTHAEG; what this ticket fixes is a write or a pull that meets another jaira process while it is sending
  note: elsewhere: 0Q8VWN (filed by this review) - jaira pull still throws away an edit made by hand in a file that really is older than the shared state. Same on the base
test-verdict: "pass: at 49807f82: gofmt, vet, go test -race ./... (two groups), npm test 477/477, build leaves dist unchanged, e2e Chromium 123/123 and Firefox 123/123, commit check red on 6e724f62 only; DoD tests ran in the full suite; hand passes from earlier heads"
hunt-verdict: "pass: bughunt done at 49807f82, 0 change blockers open; older findings filed (A5N81Q, BP933M, E041AR, K5M5X2, QW6F9B, XB6RBA, YWVG42), accepted edges named in the notes for signoff"
review-verdict: "accept: both definition-of-done items are met; file, commit and history now come from one look, and pull replaces the file only under the lock"
review-round: 2
review-verdict-gaps: |-
  note: limit: the original three-writes case was already fixed before this branch by WTHAEG; what this ticket fixes is a write or a pull that meets another jaira process while it is sending
  note: elsewhere: 0Q8VWN (filed by this review) - jaira pull still throws away an edit made by hand in a file that really is older than the shared state. Same on the base
review-check: |-
  1. Take a throwaway ticket on a board with a remote.
  2. Run in one line: jaira set <id> goal=g; jaira set <id> tags=ui; jaira set <id> tags= ; echo $?
  3. The last line is 0 and jaira show <id> lists no tags.
  The meeting with a second process cannot be timed by hand; go test ./core/refsync -run 'TestAWriteMeetingAnotherFlushIsNotStale|TestAPullMeetingAFlushKeepsTheSentWrite' covers it.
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
- **2026-12-22 11:04 · Kinan** — critique round 1 of 855f3fd5 (read at 905f405e). Judging against the commit that was read is right, and both race tests are real: searching the live ref again turns them red. Findings:
BLOCKER (definition of done 2, 'nor put back to the earlier state'; the release note promises it too): core/refsync/refsync.go refresh reads file and ref without the ticket's lock and then overwrites the file. Run: the file is behind its ref; 'jaira pull' has read the ref; another process pulls, sets a goal and sends; the first pull then writes the earlier state over that file. The remote keeps the goal; the next write here exits 3 as older than its ref. Also so on 6517b0ef. Fix: take Store.Lock(id) after the fetch and load the file under it, as restore does. With that the case is green. MKQ650 has exactly this lock uncommitted in this worktree: do not write it twice, add the race test here and let the fix arrive with whichever commits first.
EDGE 1: core/refsync/refsync.go CheckFresh, builtOn(t, sha). A hand edit on a waiting write whose send lands between the read of the ref and the look at the queue: the state it was built on is not in the history of the old commit, so nothing is leased and the person's own write is held ('body, goal changed on both sides') though nobody else wrote. 6517b0ef holds goal in that case. Fix: search builtOn from the ref as it is now; updated-at and updated-by name the state, so a later ref cannot match wrongly. Tried: sent, and all of core/refsync green.
EDGE 2: core/refsync/refsync.go hadBefore: with the commit taken out of the cache key no test fails. In a long-running board or web a cached 'not carried before' would then outlive the ref's next move. Add a test: same Syncer, a file asked about before and after the ref moves past it.
Other callers looked at, left alone: mergeBase and 'later' in ticketmerge.go ask the live ref, which is right there; CatchUpMilestones as your note says.
- **2026-12-22 11:22 · Kinan** — Round 2: the refresh race is closed by MKQ650's lock; TestAPullDoesNotWriteAnEarlierStateOverALaterWrite is red with the lock removed (scratch copy). builtOn now searches from the ref as it is by then. The cache-key test is red without the commit in the key.
- **2026-12-22 11:28 · Kinan** — critique round 2 of 0d825d58: no findings. Searching from the ref as it is by then also holds when a teammate writes on top of the send before the search: nothing held, the remote has both texts, fetched here or not (2f7672f0 holds the unfetched case). Oldest state with the same updated-at and updated-by, so J4GSJ9's rule is unchanged. The pull race test is red without the lock, the cache test red without the commit in the key. The blocker in the same function belongs to J4GSJ9 (663c4423).
- **2026-12-22 11:57 · Kinan** — hunt report: no finding; one joint hunt with J4GSJ9, PPS4GF, MKQ650 | read whole: core/refsync/refsync.go and ticketmerge.go, core/gitref/gitref.go, core/merge/merge.go, core/edit/set.go and file.go, core/ticket/trim.go, internal/cli/fetch.go, refs.go and web_board.go, moves.ts; in part: core/ticket/store.go (write, lock, off-board and lookup paths), schema.go and internal/cli/tickets.go (changed hunks only), core/outbox/outbox.go and core/refsync/schedule.go (callees) | not read: test files of the change, README.md and docs/COMMANDS.md beyond the PPS4GF hunks, core/refsync/epic.go; no race run under parallel load; concurrency, error paths, input, permissions checked for what was read
- **2026-12-22 11:57 · Kinan** — bughunt: done at 9c041827 - 0 findings (0 change, 0 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/refsync/refsync.go core/gitref/gitref.go core/release/notes/R9D7JR.md
- **2026-12-22 12:16 · Kinan** — bughunt: done at 927015b7 - nothing to read, no code of this ticket changed since 9c041827; files: core/refsync/refsync.go core/gitref/gitref.go core/release/notes/R9D7JR.md
- **2026-12-22 12:41 · Kinan** — bughunt: done at df045519 - nothing to read, no code of this ticket changed since 9c041827; files: core/refsync/refsync.go core/gitref/gitref.go core/release/notes/R9D7JR.md
- **2026-12-22 14:24 · Kinan** — bughunt: done at 5e76db70 - no finding, follow-up hunt: no code of this ticket changed since 9c041827; files: core/refsync/refsync.go core/gitref/gitref.go core/release/notes/R9D7JR.md
- **2026-12-22 14:49 · Kinan** — bughunt: done at 49807f82 - 0 findings (0 change), follow-up hunt: no code of this ticket changed since 5e76db70 (49807f82 is R0FRJ0's texts only); 5e76db70's findings were pre-existing; concurrency, error paths, input, permissions checked; files: core/refsync/refsync.go core/gitref/gitref.go core/release/notes/R9D7JR.md
- **2026-12-22 15:04 · Kinan** — review: done at 49807f82
- **2026-12-22 15:13 · Kinan** — bughunt: done at fa0d8548 - 0 findings (0 change), follow-up hunt: no code of this ticket changed since 49807f82 (fa0d8548 is texts only); concurrency, error paths, input, permissions checked; files: core/refsync/refsync.go core/gitref/gitref.go core/release/notes/R9D7JR.md
- **2026-12-22 15:31 · Kinan** — report: all code pushed at fa0d8548, contains umbrella bd43c45c; gates on it: vet, go test -race ./..., npm test 477/477, e2e 123/123 on Chromium and on Firefox, dist unchanged; hunt closed at fa0d8548 | signoff, context 342k of 1000k, cache warm 60 min after the last answer | open: Kinan's signoff, limits per ticket are in review-gaps
- **2026-12-22 16:34 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
