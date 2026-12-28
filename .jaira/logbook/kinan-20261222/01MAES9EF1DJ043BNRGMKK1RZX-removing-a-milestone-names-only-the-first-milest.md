---
id: 01MAES9EF1DJ043BNRGMKK1RZX
title: Removing a milestone names only the first milestone that could not be queued
status: done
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
commits:
  - bf2b0fd2546be808666bd260a33898acca8017ca
  - 1b018ff3b8ee606c59f942b1a0a90efff0a2157e
created-at: 2026-12-22T11:48:19Z
updated-at: 2026-12-22T16:35:39Z
updated-by: Kinan
claimed-by: DZQ75T-199544
claimed-at: 2026-12-22T14:42:29Z
outcome-what: "A second and later unqueued milestone of one write is added to the first RecordError's Err by name (saveAll and EditAll). Release note added."
outcome-why: Only the first of several milestones that could not be queued was reported.
outcome-resolves: "DoD 1 and 3 by the three new tests; DoD 2 open until the full suite runs on the merged state. Focused -race on core/edit, move, milestone, web, internal/cli is green."
review-summary: "Taking a milestone off the roadmap also rewrites the milestones that came after it. When their changes cannot be queued for the remote, the one warning now names all of them, each with its cause, instead of only the first. The command and the terminal roadmap print that same warning, so neither needed a change; the web page already named every one and now has a test. When everything is queued, nothing is said."
review-gaps: |-
  note: elsewhere: core/milestone/migrate.go:209 and core/refsync/refsync.go:676 - these two paths still name only the first milestone that could not be queued; there before this change, not a removal
  note: elsewhere: core/milestone/write.go saveAll() and EditAll() - when a later file cannot be saved, only that error is told and the milestones not queued before it are not named; there before this change
test-verdict: "pass: gates at adf71c7e green: go test -race -p 2 ./... 42 packages ok RC=0; e2e 136/136 Chromium and 136/136 Firefox; npm test 478/478; go vet, gofmt, windows cross vet+build clean; dist unchanged after npm run build; DoD 1-3 verified, item 2 ticked after the green suite; scratch board: queued removal of a says nothing, broken queue names a, b and c in text and in --json (milestone a, error names b and c), exit 0; web removal by TestWebRemovalNamesEveryMilestoneNotQueued; no commit of the ticket touches internal/tui"
hunt-verdict: "pass: bughunt done at adf71c7e, 0 change, 1 pre-existing (note)"
review-verdict: "accept: all three definition-of-done items hold; the focused Go tests ran green again at adf71c7e; no defect found"
review-round: 1
review-verdict-gaps: |-
  note: elsewhere: core/milestone/migrate.go:209 and core/refsync/refsync.go:676 - these two paths still name only the first milestone that could not be queued; there before this change, not a removal
  note: elsewhere: core/milestone/write.go saveAll() and EditAll() - when a later file cannot be saved, only that error is told and the milestones not queued before it are not named; there before this change
review-check: "Nothing is needed in the app: the message appears only when the queue on disk cannot be written, which is not a normal state. go test ./internal/cli -run 'TestSetNoRoadmapNamesEveryMilestoneNotQueued|TestWebRemovalNamesEveryMilestoneNotQueued' covers the command and the web page, TestRecordErrorNamesEveryMilestoneNotQueued in core/milestone the terminal text."
---

# Removing a milestone names only the first milestone that could not be queued

## Definition of Done

- [x] removing a milestone whose own ref and whose successors' refs cannot be queued names every one of them, on the web page and in the command; Go test
  proof: TestRecordErrorNamesEveryMilestoneNotQueued, TestSetNoRoadmapNamesEveryMilestoneNotQueued, TestWebRemovalNamesEveryMilestoneNotQueued
- [x] a removal where everything was queued says nothing new; go test ./... -race green; release note line added
  proof: go test -race -p 2 -count=1 ./... RC=0, 42 packages ok at adf71c7e; TestSetNoRoadmapNamesEveryMilestoneNotQueued (a queued removal says nothing); core/release/notes/KK1RZX.md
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
- [x] core/release/notes/KK1RZX.md, one line: when taking a milestone off the roadmap warns that it could not be queued, fix the cause and look at every milestone the message names, not only the one removed. Then go vet and go test ./... -race.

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
- **2026-12-22 15:41 · Kinan** — critique: nothing to change in bf2b0fd2. Checked:
- readers of the error: the command text (Warning), its --json (milestone holds the first name, error the others), recordOnly in internal/tui/layer.go (Name and Err, in a message that wraps) and the web page (one text per milestone from lateRecorder, the joined error is dropped by msDone) all name every milestone. No edit in internal/tui.
- no typed nil: saveAll and EditAll return a plain nil when recErr is nil. No shared error is changed: saveAndRecord makes a new RecordError per milestone, also() changes only the first one of that write.
- a failed save returns at once in both loops, before the record error.
- three milestones with one cause: the cause is repeated behind each name. Long, but clear, and right when the causes differ.
- old write.go under the new tests: the core and command tests fail, the web test passes, as the note of 15:40 says.
Definition of done 2 is still open: full suite with -race on the merged state.
- **2026-12-22 15:46 · Kinan** — bughunt: pre-existing: core/milestone/migrate.go:209-213 and core/refsync/refsync.go:676-680 - class: of several milestones that could not be queued only the first is named (same class as this ticket, on the migrate and publish-unsent paths). ran: read
- **2026-12-22 15:46 · Kinan** — bughunt: pre-existing: core/milestone/write.go (EditAll loop 'return err', saveAll 'return err') - class: a later file that cannot be saved drops the not-queued reports already collected; the web answer (web_late.go msDone/saved) drops them too. example: add to two milestones, ref write fails for the first, file save fails for the second: only the save error is told. ran: read
- **2026-12-22 15:46 · Kinan** — hunt report: 2 findings, pre-existing | read whole: web/config.go web.go http.ts refusals.svelte.ts shown.ts LaneEditor RoadmapPage SettingsPage draft.svelte.ts draft.ts edit/{checklist,set,tags,file}.go cli/{web_write,web_config,web_late}.go milestone/write.go | not read: test and e2e files, built ui/dist; nothing executed, all findings are by reading
- **2026-12-22 15:46 · Kinan** — bughunt: done at adf71c7e - 2 findings (0 change, 2 pre-existing), first hunt; concurrency, error paths, input, permissions checked; files: core/milestone/write.go core/milestone/write_test.go core/release/notes/KK1RZX.md internal/cli/milestones_test.go internal/cli/web_write_test.go
- **2026-12-22 16:04 · Kinan** — review: done at adf71c7e
- **2026-12-22 16:07 · Kinan** — bughunt: done at ece19097 - nothing of this ticket changed since adf71c7e; files: core/milestone/write.go core/milestone/write_test.go core/release/notes/KK1RZX.md internal/cli/milestones_test.go internal/cli/web_write_test.go
- **2026-12-22 16:35 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
