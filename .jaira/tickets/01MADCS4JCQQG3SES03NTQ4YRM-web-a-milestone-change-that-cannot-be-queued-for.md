---
id: 01MADCS4JCQQG3SES03NTQ4YRM
title: "Web: a milestone change that cannot be queued for the remote is reported as saved"
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: "When a milestone change made in the web board will not reach the other clones, the page says so."
context: |-
  Putting a ticket into a milestone in the web board can look saved although teammates never get it.
  The change is written to the local file. If queueing it for the remote fails, the answer is still 200 without push_error, so the page shows no 'not pushed yet'.
  Where: internal/cli/web_write.go:181. A comment there says the push reports the failure; it does not: publishUnsent (core/refsync/refsync.go:610) skips a milestone that already has a ref. The change goes out only with a later write of the same milestone.
  Older than 7VBM68 (commit 56b37844). Found by its bug hunt on 2026-12-21 by reading; it was not run. First step: reproduce it with a queue that cannot be written.
definition-of-done: "A milestone change whose queueing fails answers with push_error, and the panel shows it; a Go test makes the queueing fail"
tags:
  - web
blocked-by: []
related: []
follows: 01MA7AC5ZATBSKW5YFWB7VBM68
commits: []
created-at: 2026-12-21T22:50:27Z
updated-at: 2026-12-22T08:07:47Z
updated-by: Kinan
claimed-by: DZQ75T-605472
claimed-at: 2026-12-22T08:03:41Z
outcome-what: "Milestone writes of the web board that cannot be queued now answer 200 with push_error (milestone, cause, what to do): web.NotQueuedError from msDone, joined with a push failure in writesWith and roadmapWrite."
outcome-why: They answered 200 silently; no push sends an unqueued change and the next fetch overwrites it.
outcome-resolves: "DoD 1-4 proven by Go tests in internal/cli and core/web and one e2e case. Checked: concurrency (error stays local to the request, -race), error paths (refusals keep status, both texts), unusual input (create returns the id beside the error), permissions (nothing new trusted)."
review-summary: none
review-gaps: "Removed: the second RecordError check in CreateMilestone (a nil milestone already says nothing was written), a one-use variable in SetMilestones, a separate PushError assignment in roadmapWrite; rewrapped its comment. Left: msErr beside webErr (webErr also serves tickets, where these milestone errors do not occur), RecordError.Warning reused as it is. No dead code, no hot path."
---

# Web: a milestone change that cannot be queued for the remote is reported as saved

## Definition of Done

- [x] A milestone change whose queueing fails answers with push_error, and the panel shows it; a Go test makes the queueing fail
  proof: TestWebReportsAMilestoneThatCouldNotBeQueued (internal/cli/web_write_test.go, queue broken); e2e 'a milestone write that was not queued is shown in the panel' passed in Chromium and Firefox
- [x] The queued-later path is checked: the change reaches a second clone without another write to that milestone, or the message says what to do
  proof: TestWebUnqueuedMilestoneWriteReachesTheOtherCloneAsAdvised: change gone after ada's fetch, repeated add reaches grace, new milestone reaches grace without another write; message says so (internal/cli/web_roadmap.go msDone)
- [x] Every milestone write of the page reports it: SetMilestones and the roadmap's create, edit, connect, colour and unplace answer 200 with push_error naming the milestone, the cause and what to do; create still answers the new milestone's id; one table test over all six
  proof: TestWebReportsAMilestoneThatCouldNotBeQueued: rows add, remove, create (id set), edit, connect, colour, unplace
- [x] Unchanged: a refused write (400, 404, 409) keeps its status and error, a write that is queued has no push_error, a push that fails as well shows both texts, and two writes at once never get each other's push_error
  proof: TestNotQueuedWritesAnswerWithPushError (core/web/roadmap_test.go, also -race): refusal 409, queued no push_error, both texts joined, 40 concurrent requests; 404/409 rows in TestWebReportsAMilestoneThatCouldNotBeQueued

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Go test first, red: internal/cli/web_write_test.go, two boards, the queue broken as the note describes. SetMilestones add and remove, and a table over POST /milestones, PATCH, /connect, /colour, /unplace: 200, the change in the file, push_error with the milestone's name and the advice, id set on create
- [x] core/web/write.go: add a NotQueuedError{Err error} type (the write stands, only its ref could not be queued) beside Writer, and one small helper that takes it out of a write's error and joins it with pushNow's error by '; '. No interface signature changes. Not through webSource.push or a field on webSource: pushes run outside w.mu, so another request could take the error
- [x] Use the helper in both answer paths: Hub.writesWith (core/web/write.go, take it out BEFORE written() reads the ticket, which returns nothing on an error) and Hub.roadmapWrite (core/web/roadmap.go). moveMany writes no milestone and stays. The sync record stays as it is: its text says 'queued, retried', which is false here
- [x] internal/cli/web_roadmap.go: msDone returns web.NotQueuedError instead of nil, text = RecordError.Warning() plus 'Fix that and wait for the next fetch: if the change is gone then, make it again.' Its callers EditMilestone, ConnectMilestone, NextColour, Unplace need nothing more; CreateMilestone must return ms.ID beside this error. RecordError.Warning() itself stays, the CLI and TUI print it
- [x] internal/cli/web_write.go: SetMilestones returns msDone(err) for a RecordError instead of nil. Correct the two comments that say the push reports it (SetMilestones, msDone) and say in the Writer and Roadmap interface comments that NotQueuedError means written
- [x] core/web tests with the fakes: NotQueuedError alone, together with a failing Push (both texts), and a refusal, on a ticket route and a roadmap route
- [x] Definition-of-done item 2 as a Go test: after the failed add repair the queue, fetch on ada (change gone), add again, fetch on grace (she has it); a new milestone reaches grace after ada's fetch without another write
- [x] Panel: no UI code change and no dist rebuild. The answer goes post() -> landed() -> notePush() -> noticeOf() -> TicketPanel.svelte:171 ('Saved here, not pushed yet: ...'); the roadmap shows it as notice (RoadmapPage.svelte:92). Prove it with an e2e case in core/web/ui/e2e/move.e2e.ts: stub POST **/milestones with the ticket plus push_error, pick a milestone in the panel, expect the text
- [x] Write core/release/notes/TQ4YRM.md (one line, as an instruction) and one sentence at push_error in docs/superpowers/specs/2026-12-19-web-board-design.md; run go vet and go test for core/web, core/milestone, internal/cli

## Progress
- **2026-12-22 07:25 · Kinan** — parent session: orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead); branch feat/tq4yrm carries TQ4YRM, G3FG8F, 17AV52 in this order, base origin/feat/web-board 9c6cc3f4
- **2026-12-22 07:30 · Kinan** — Reproduced on 9c6cc3f4 (after WTHAEG): the finding stands, and it is worse than the context says.
Run: a throwaway Go test in internal/cli (deleted), twoBoards + hubOver, a milestone that already has its ref, the queue made unwritable.
1. POST /tickets/{id}/milestones {"add":["round"]} answers 200 without push_error. The ticket is in ada's milestone file.
2. The change never reaches the second clone. Neither a repaired queue plus another ticket's write nor repeating the same add sends it: the add changes no byte, so nothing is queued.
3. ada's own next fetch (the page runs one every minute) writes the ref's version over the file: the change is gone on ada's disk too, without a word. Making it again after that fetch works and reaches grace.
4. Same silence, 200 without push_error, on every roadmap write: create, PATCH, connect, colour, unplace (all through msDone, internal/cli/web_roadmap.go).
5. A new milestone, which has no ref yet, is the one good case: publishUnsent queues it on the next fetch and grace gets it.
WTHAEG changed what happens to a rejected push; this write never gets into the queue, so it does not help here.
- **2026-12-22 07:30 · Kinan** — How to make the queue fail in the real test: create a DIRECTORY at the entry's own path, <outbox.At(s).Dir>/milestone-ids/<milestone ID>.json. The rename onto it fails at once, also as root, and outbox List skips directories, so the push itself stays silent as in real life. os.Remove repairs it. Do not use a directory at outbox/.lock (5 s wait per write, broken as stale after about 30 s) or chmod (no effect as root).
Core of the throwaway test:
  ada, grace := twoBoards(t); t.Setenv("JAIRA_USER", "ada"); b := hubOver(t, ada); id := b.create("One")
  runAndSend(t, ada, "milestone", "create", "round")
  s, _ := ticket.At(ada); entry := filepath.Join(outbox.At(s).Dir, "milestone-ids", mid+".json"); os.MkdirAll(entry, 0o755)
  b.call("POST", "/"+id+"/milestones", {"add":["round"]})   // today: 200, no push_error, ticket in the file
  os.Remove(entry); runAndSend(t, ada, "fetch", "--send-milestones-only")   // the ticket is gone from ada's file
  the same POST again; runAndSend(t, grace, "fetch")   // now grace has it
- **2026-12-22 07:30 · Kinan** — Decision for definition-of-done item 2: the message says what to do; the change is not sent later by itself.
Why: to send it later, the fetch would have to tell an unqueued change from an old copy or a hand edit by its bytes alone, and the wrong guess puts an old file over a teammate's newer ref (KWQCYZ). docs/COMMANDS.md ('jaira fetch') already names the overwrite of an unsent milestone file a known limit. Keeping the change in the server's memory instead would lose it on restart and race with the fetch.
The advice has to be 'after the next fetch, make it again if it is gone': repeating it before the fetch does nothing (see the reproduction), and a new milestone needs no repeat.
Known limit, accepted: a later write whose push goes through clears the panel's notice (notePush), as it does for every push_error. The answer to the write itself always shows it.
Not the same fault: a ticket write whose queueing fails answers 500, loud, although the ticket was saved. An epic write answers its error and has written nothing.
- **2026-12-22 07:38 · Kinan** — Differs from plan: (1) a directory at <id>.json cannot break create (ID unknown before), so the test puts a dangling symlink at outbox/milestone-ids: fails every milestone queueing, push stays silent. (2) SetMilestones has no own ErrNotExist case any more, just msDone(err): a queue failure with ENOENT would have read as 404; msErr already maps ErrNotExist to 404. (3) Seen, unchanged: EditFields drops a rename's RecordError when the rest of the form is then refused (the refusal keeps its status, DoD 4).
- **2026-12-22 08:03 · Kinan** — critique: no finding. Checked by running, not only by reading.
Rename whose queueing fails while the rest of the same edit is refused: definition-of-done item 3 is met as written. Item 4 rules that case (a refusal keeps its status and error), the page shows the error and reads the roadmap again, and roadmapWrite already leaves out a failed push on a refusal in the same way. core/milestone/roadmap.go EditFields is unchanged by this ticket.
Unknown milestone: 404 on every route (add, remove, a mixed add which writes nothing, edit, connect, unknown predecessor, colour, unplace, create after an unknown one). Dropping the own os.ErrNotExist case in SetMilestones lost nothing: msErr has it. One status changed: two files with one milestone ID (TwinFilesError) now answer 409 on SetMilestones, before 500.
Rename and goal in one edit with a broken queue: both stay in the file, push_error is there.
Let stand, not blocking: (1) saving the same change again before the next fetch writes nothing and answers 200 without push_error; the message tells the person to wait for the fetch. (2) core/web/ui/src/features/edit-ticket/model/notices.ts:5 clears every notice of the repository after any clean write, on the reasoning that a push sends everything; that is not true for an unqueued milestone, so its message can go while the change is still unsent. The person has been shown it once.
