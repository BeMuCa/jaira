---
id: 01MAES9EF1DJ043BNRGMKK1RZX
title: Removing a milestone names only the first milestone that could not be queued
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: Whoever removes a milestone from the roadmap is told every milestone whose change could not be queued for the remote.
context: |-
  What is wrong: removing a milestone also rewrites the milestones that came after it, but only the first one that could not be queued is reported.
  Example: a is removed, b and c came after it, and the queue cannot be written. The message names a. The new places of b and c are only on this disk and the next fetch overwrites them; nobody was told.
  Where: core/milestone/write.go saveAll() keeps the first *RecordError and drops the rest. EditAll() in the same file does the same.
  Who sees it: the web roadmap (Remove from roadmap), the terminal roadmap (x) and 'jaira milestone set --no-roadmap', because all three end in milestone.Edit.
  Found by reading in the critique of 63W0N2, not reproduced. Older than that ticket, which only keeps the one message on screen longer.
definition-of-done: "removing a milestone whose own ref and whose successors' refs cannot be queued names every one of them, on the web page and in the command; Go test"
tags:
  - web
  - cli
blocked-by: []
related: []
follows: 01MAEF979NTMF1WFWACH63W0N2
commits: []
created-at: 2026-12-22T11:48:19Z
updated-at: 2026-12-22T15:40:37Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:42:29Z
outcome-what: "A second and later unqueued milestone of one write is added to the first RecordError's Err by name (saveAll and EditAll). Release note added."
outcome-why: Only the first of several milestones that could not be queued was reported.
outcome-resolves: "DoD 1 and 3 by the three new tests; DoD 2 open until the full suite runs on the merged state. Focused -race on core/edit, move, milestone, web, internal/cli is green."
---

# Removing a milestone names only the first milestone that could not be queued

## Definition of Done

- [x] removing a milestone whose own ref and whose successors' refs cannot be queued names every one of them, on the web page and in the command; Go test
  proof: TestRecordErrorNamesEveryMilestoneNotQueued, TestSetNoRoadmapNamesEveryMilestoneNotQueued, TestWebRemovalNamesEveryMilestoneNotQueued
- [ ] a removal where everything was queued says nothing new; go test ./... -race green; release note line added
- [x] the terminal roadmap (x) names every one of them too, with no change in internal/tui: a core/milestone Go test builds its text the way recordOnly does, from Name and Err of the one *RecordError, and finds every name
  proof: TestRecordErrorNamesEveryMilestoneNotQueued (core/milestone/write_test.go), Name and Err as recordOnly prints them; no edit under internal/tui

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/milestone/write.go: one *RecordError tells of every milestone, so no reader changes. New method func (e *RecordError) also(o *RecordError) { e.Err = fmt.Errorf("%w; nor could milestone %q: %w", e.Err, o.Name, o.Err) }. Name stays the first milestone. Say in the comment at RecordError: Err also holds the later milestones of the same write, by name, because every reader prints Name and Err.
- [x] core/milestone/write.go saveAll(): the second and later *RecordError go into the first with also() instead of being dropped. EditAll(): the same; take the *RecordError that errors.As found (re). Hold the first in a var of type *RecordError and return a plain nil when there is none, never the typed nil pointer as error. A failed save still stops both and is returned alone. Correct both comments ('the first ref failure comes back').
- [x] Check by reading that nothing else needs a change: warnIfRecordOnly (internal/cli/milestones.go) prints Warning() and, with --json, Name and Err; recordOnly (internal/tui/layer.go) prints Name and Err; msDone (internal/cli/web_late.go) drops the error, because lateRecorder has noted each milestone itself. No edit under internal/tui.
- [x] Core test, core/milestone/write_test.go beside TestEditTakingAMilestoneOutClosesTheChain: a, then b and c after a, fakeRec{err: ...}. Edit a with Unplace: Warning() names a, b and c; so does fmt.Sprintf("%q %v", re.Name, re.Err), which is what the terminal prints; all three files are saved; errors.Is finds the recorder's error. EditAll over two milestones with the failing recorder: both named. With no recorder error both return an error that == nil. One milestone alone: Warning() reads as before.
- [x] Command test, internal/cli/milestones_test.go beside the --no-roadmap test: twoBoards, create a, b --after a, c --after a. First a removal that is queued: stderrOf(...) (flusherr_test.go) holds no 'could not be queued'. Place it again (set b --after a, set c --after a, set a --after ''), breakQueue(t, dir, "milestone-ids") (web_write_test.go), 'milestone set a --no-roadmap': exit 0 and stderr names a, b and c; with --json the one line has milestone a and an error that names b and c. Web test, web_write_test.go, at the end of TestWebMilestoneAnswerNamesWhatWasQueued or beside it: a removal with the whole folder broken by breakQueue: unqueued has all three IDs, not_queued each name once.
- [ ] core/release/notes/KK1RZX.md, one line: when taking a milestone off the roadmap warns that it could not be queued, fix the cause and look at every milestone the message names, not only the one removed. Then go vet and go test ./... -race.

## Progress
- **2026-12-22 14:48 · Kinan** — Scope freeze by Kinan (2026-12-22, via the teamlead): no new change in internal/tui on this branch; a test there that breaks through a shared function may be adapted. If the terminal roadmap needs its own change to name every milestone, stop and ask.
- **2026-12-22 14:49 · Kinan** — Planned. What I found: the web page already names every one. lateRecorder.RecordMilestone (internal/cli/web_late.go) notes each milestone as it is recorded, before saveAll drops the rest. The ticket context is wrong there. It gets a test, no change.
Wrong today: the command (warnIfRecordOnly) and the terminal roadmap (recordOnly). Both take the first *RecordError.
Why errors.Join and not a list field on RecordError: every errors.As in the code keeps working, and RecordErrors is the one new thing to read.
Same pattern elsewhere, not part of a removal, left: core/milestone/migrate.go Migrate and core/refsync publishUnsent keep the first failure only (a fetch, which tries again); refsync is not ours. If a file save fails half way (disk full), that error is shown alone and the milestones not queued before it are not named; mixing them would let a real failure pass as a warning.
JSON on stderr: one line per milestone, as reportTwins and reportConflicts do, so a reader of today's shape still works.
- **2026-12-22 14:50 · Kinan** — Plan rewritten; the first note's choice of errors.Join and RecordErrors no longer holds. Kinan froze internal/tui on this branch, so the terminal roadmap has to name every milestone without a change of its own.
It can: recordOnly prints Name and Err of the one *RecordError it finds. If Err also tells of the later milestones, all readers name them at once, the command too. It reads: milestone "a" was written here but could not be queued for the remote: <cause>; nor could milestone "b": <cause>.
Cost: --json on stderr stays one line whose milestone is the removed one; the others stand in error as text. A small terminal window may cut a very long message at its end.
Still true from the first note: the web page already names every one and gets only a test; Migrate and publishUnsent keep the first failure and are left.
- **2026-12-22 15:40 · Kinan** — Old code fails the core and command tests (only the first name); the web test passes there too, the page already named all three. DoD 2 and plan step 6 wait for the full suite, run after the coordinator merges the base. Migrate and refsync's milestone catch-up still report only the first of several: older, not this ticket, loses no data beyond what the next fetch already warns of here.
