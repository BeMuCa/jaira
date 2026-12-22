---
id: 01MADCS4JCQQG3SES03NTQ4YRM
title: "Web: a milestone change that cannot be queued for the remote is reported as saved"
status: critique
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
updated-at: 2026-12-22T08:55:01Z
updated-by: Kinan
claimed-by: DZQ75T-2040320
claimed-at: 2026-12-22T08:49:05Z
outcome-what: "Answers carry not_queued; the ticket panel keeps that warning per ticket and milestone with a Dismiss button, apart from the failed-push notice; dist rebuilt, spec and release note updated."
outcome-why: "A warning that a change was not queued vanished at the next write that went through, though nothing resends the first one."
outcome-resolves: "DoD 5: notices.test.ts and the e2e case in move.e2e.ts; Go tables check not_queued. Checked: concurrency (warnings keyed per repo, ticket and milestone, writes of a ticket run in line), error paths (refused write leaves warnings alone), input (not_queued absent, alone, joined), permissions unchanged."
review-summary: "A milestone change made on the web page is saved in a file and then queued for the remote. When the queueing failed, the page used to answer as if all was well, and the next fetch silently undid the change. Now the answer stays 200 but carries push_error: which milestone, the cause, and \"wait for the next fetch, make it again if it is gone\". This holds for putting a ticket in or out of a milestone and for create, edit, connect, colour and unplace on the roadmap. The error travels with its own request, so two requests cannot swap texts, and it is joined to a failed push by \"; \". Refusals keep 400, 404 and 409. The change itself is not sent later; the text says so."
review-gaps: |-
  note: edge: the warning does not last until the person can act on it: notices.ts:3-6 drops it on the next clean write of any ticket in the repository, and replaces it when a second pick on the same ticket fails too; run on a scratch board, two failed picks, both gone after the fetch, only the last one named. Needs a rule for when it ends (keep it apart from push failures, collect per milestone); accepted as a known limit before the work, and best done once for both pages
  note: elsewhere: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:92 (file of feat/cf12t1) replaces its notice on every write in the same way; same fix, new ticket
  note: edge: one write of several milestone files names only the first that was not queued (core/milestone/write.go:183 EditAll, :447 saveAll). The page reaches it by unplacing a milestone with successors; repeating the whole action restores all when all failed. Fix: carry every name in the RecordError, which also changes the CLI and terminal text
  note: elsewhere: core/milestone/roadmap.go:173 a rename that was not queued goes unmentioned when the rest of the same edit is refused; there before this change, new ticket
  note: elsewhere: core/milestone/write.go lockAndMigrate: a later write can undo an unqueued one before any fetch, when the file equals an older state of its ref; there before this change, new ticket
test-verdict: "pass: at 84beab9c go vet and go test -race -count=1 RC=0 (42 ok), npm test 449/449, dist rebuilt identical, e2e 56/56 Chromium and Firefox; DoD 1-4 checked; real jaira web with queue broken: add, remove, create, edit, connect, colour, unplace answer 200 + push_error, 404/409 unchanged, after repair + fetch the change is gone and making it again reaches the second clone, a new milestone arrives without repeat; parallel healthy writes both land; parallel unqueued removes can undo one (older catch-up, noted)"
hunt-verdict: "pass: bughunt done at 84beab9c, 2 marked change (accepted limit; API-only under-report; both noted, neither a blocker), 1 pre-existing (note for the person)"
review-verdict: "accept: all four criteria hold in the code, in go test -race and on a running jaira web; no blocker. The warning can disappear before the person acts on it, that is the note to read first"
review-round: 1
review-check: |-
  1. In this repository: docker run --rm -u $(id -u):$(id -g) -v "$PWD":/w -v /tmp:/out -w /w -e HOME=/tmp -e GOCACHE=/tmp/c -e GOPATH=/tmp/g golang:1.27 go build -buildvcs=false -o /out/jaira-try ./cmd/jaira ; J=/tmp/jaira-try
  2. Make a throwaway board: export JAIRA_HOME=$(mktemp -d) JAIRA_NO_UPDATE_CHECK=1; cd $(mktemp -d); git init -q --bare r.git; git init -q -b master w; cd w; git remote add origin ../r.git; git commit -q --allow-empty -m i; git push -q -u origin master; $J init; $J share; git add -A; git commit -qm board; git push -q
  3. $J create Demo --goal g --context c --dod one ; $J milestone create a ; $J milestone create b ; $J fetch
  4. Break the milestone queue: Q=$(find $JAIRA_HOME -name milestone-ids); rmdir $Q; touch $Q
  5. $J web --port 4811 . Open the ticket Demo, click Change milestones, tick a. You should see a red line: Saved here, not pushed yet: milestone "a" was written here but could not be queued for the remote, then the cause and what to do.
  6. Tick b. The line now names b only; a is no longer mentioned. That is the first open note: decide whether you accept it.
  7. On the Roadmap page create a milestone. A notice with the same advice names it.
  8. In a second terminal with the same JAIRA_HOME: rm $Q; $J fetch. Reload the page: a and b are unticked again, as the text warned. Tick a: no red line, and it stays after the next fetch.
review-verdict-gaps: |-
  note: edge: the warning does not last until the person can act on it: notices.ts:3-6 drops it on the next clean write of any ticket in the repository, and replaces it when a second pick on the same ticket fails too; run on a scratch board, two failed picks, both gone after the fetch, only the last one named. Needs a rule for when it ends (keep it apart from push failures, collect per milestone); accepted as a known limit before the work, and best done once for both pages
  note: elsewhere: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:92 (file of feat/cf12t1) replaces its notice on every write in the same way; same fix, new ticket
  note: edge: one write of several milestone files names only the first that was not queued (core/milestone/write.go:183 EditAll, :447 saveAll). The page reaches it by unplacing a milestone with successors; repeating the whole action restores all when all failed. Fix: carry every name in the RecordError, which also changes the CLI and terminal text
  note: elsewhere: core/milestone/roadmap.go:173 a rename that was not queued goes unmentioned when the rest of the same edit is refused; there before this change, new ticket
  note: elsewhere: core/milestone/write.go lockAndMigrate: a later write can undo an unqueued one before any fetch, when the file equals an older state of its ref; there before this change, new ticket
round: 2
back-from: signoff
back-by: person
back-count: 1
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
- [x] Ticket panel: a 'could not be queued' warning stays through other successful writes and through a second failed one, until the person dismisses it or a write of the same milestone on that ticket goes through; a failed-push notice is cleared as before; tested in notices.test.ts
  proof: notices.test.ts 'a not-queued warning outlives other writes'; e2e 'stays in the panel until dismissed' (chromium, firefox)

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
- **2026-12-22 08:22 · Kinan** — bughunt: change: blocker: core/web/ui/src/features/edit-ticket/model/notices.ts:7 - class: the 'could not be queued' warning is treated like a failed push and cleared by any later success, although nothing sends that write later; example: a milestone add on ticket A cannot be queued, the next successful write of any ticket in the repo (no push_error) deletes A's notice before the person has redone the add. Second place: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:92 (file of feat/cf12t1) replaces its notice on the next roadmap write, e.g. Next colour. notices.ts is older code (cleared by design for push failures); the input reaching it is new with this ticket; read.
- **2026-12-22 08:22 · Kinan** — bughunt: change: blocker: core/milestone/write.go:183 - class: a write of several milestone files reports only the first one that could not be queued; also saveAll (write.go:447, unplace with successors); example: POST tickets/{id}/milestones {"add":["renamed","other"]} with a broken queue answers push_error naming only "renamed"; after fixing the queue and one fetch both adds are gone, and the message never named "other". Unclear mark: the first-error rule (56b37844) and the loss are older, the message that under-reports is new (internal/cli/web_roadmap.go:48). Reach is narrow: the page sends one name per click, only an API caller sends several. ran: scratch test on a copy, go test ./internal/cli -run TestHuntUnqueued
- **2026-12-22 08:22 · Kinan** — bughunt: pre-existing: core/milestone/roadmap.go:173 - class: an earlier RecordError is dropped when a later step fails; example: EditFields renames (ref not queued), the following Edit is refused (loop added by another writer between the two locks, or a failed save), the caller gets only the refusal and never hears the rename was not queued; blame: 1a38b1dd (before the ticket); read.
- **2026-12-22 08:22 · Kinan** — hunt report: 3 findings (2 change, both blocker; 1 pre-existing), notes on TQ4YRM | read whole: core/web/write.go, core/web/roadmap.go, internal/cli/web_write.go, internal/cli/web_roadmap.go (plus core/milestone write.go and roadmap.go they call); read as diff only: roadmap_test.go, web_write_test.go, move.e2e.ts, spec doc, release note | not checked: browser behaviour of the two notices (read only, no e2e run); core/milestone rest of package not read.
- **2026-12-22 08:22 · Kinan** — bughunt: done at 84beab9c - 3 findings (2 change, 1 pre-existing) in 8 files, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/TQ4YRM.md core/web/roadmap.go core/web/roadmap_test.go core/web/ui/e2e/move.e2e.ts core/web/write.go docs/superpowers/specs/2026-12-19-web-board-design.md internal/cli/web_roadmap.go internal/cli/web_write.go internal/cli/web_write_test.go
- **2026-12-22 08:30 · Kinan** — testing: note: pre-existing, same subject, for the person (run on this head, scratch board): a later milestone write can undo an unqueued one before any fetch. Queue broken, remove A2 then remove A1: the file lists A2 again. Cause: the catch-up in core/milestone/write.go lockAndMigrate takes bytes equal to an older ref version for a stale copy (untouched by this branch). Both answers carried push_error, and the advised check after the next fetch still finds it. Seen too: two parallel healthy writes, one answered 'the remote was not reached; 1 change(s) wait to be sent'; both reached the second clone.
- **2026-12-22 08:30 · Kinan** — testing: note: edge: hunter's two 'change: blocker' notes counted as not blocking. (1) notices.ts clearing the warning on a later clean write is the known limit accepted in pre-process (07:30) and by critique; the answer to the write itself shows it. (2) Several milestones in one write naming only the first: the page sends one name per click; 'make it again' redoes the whole request, so following it recovers all. Fix if wanted: join the names in EditAll/saveAll. The pre-existing EditFields note stays for the person.
- **2026-12-22 08:38 · Kinan** — review: judged the two contested hunt findings. (1) Notice cleared by a later write: not a blocker, criterion 1 (answer carries push_error, panel shows it) holds; but it is wider than the hunt said, a second pick on the same ticket is enough. Follow-up for both pages: needs a rule for when the warning ends, and RoadmapPage.svelte belongs to feat/cf12t1. (2) Several milestones in one write, first named only: note. Repeating the whole action restores all; also reachable from the page by unplacing a milestone with successors. No ticket filed: the lane prompt leaves that to the person.
- **2026-12-22 08:38 · Kinan** — review: done at 84beab9c
- **2026-12-22 08:40 · Kinan** — decision (teamlead 2026-12-22): (1) the hunt finding on core/web/ui/src/features/edit-ticket/model/notices.ts:7 is fixed in this ticket, in one more round. A 'could not be queued' warning is not cured by another write that goes through, because nothing resends the first one and the next fetch removes the change. It stays until the person dismisses it or the same write succeeds. A failed-push notice keeps today's rule. Test in notices.test.ts. RoadmapPage.svelte:92 belongs to feat/cf12t1: same fix here if that branch is in the umbrella by then, else a follow-up ticket. (2) limit: several milestones in one write name only the first not queued (core/milestone/write.go:183): left as it is.
- **2026-12-22 08:40 · Kinan** — correction to the decision note, point (2) (teamlead 2026-12-22): the limit stays, but not only an API caller reaches it. The roadmap page does too, by unplacing a milestone with successors (core/milestone/write.go:447 saveAll); then only the first milestone that could not be queued is named. Repeating the whole action restores all when all failed.
- **2026-12-22 08:54 · Kinan** — Round 2: the answer carries not_queued beside push_error (ticket and roadmap routes). Panel keys warnings by ticket and milestone; the milestone is the one Pickers sent, so no id comes back from the server. A second unqueued write of the same milestone replaces its own text (same file, same advice); another milestone adds one. Roadmap page follow-up: 63W0N2.
