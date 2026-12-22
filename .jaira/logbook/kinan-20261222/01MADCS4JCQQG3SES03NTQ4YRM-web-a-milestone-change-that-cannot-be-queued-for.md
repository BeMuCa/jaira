---
id: 01MADCS4JCQQG3SES03NTQ4YRM
title: "Web: a milestone change that cannot be queued for the remote is reported as saved"
status: done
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
commits:
  - 1493c1a85e211345ea78153a8fca1edc81d785d0
  - 92a8e1497f7823334dd47c6824253a7a567ca8f7
  - 84beab9ca9334f38802cfe3ebeaac3bf44ea31d7
  - d5efd53a105459a65583ab45b28a41d659db4860
  - ce9b4bfdc2d0ef14f92aa684e406440f2ce95f44
  - f69cec7cfb48893c6bb7acc1ce8e3073d79ec7bd
  - 3f4b63a99824865fb055048a16e53ffe71ec81ca
created-at: 2026-12-21T22:50:27Z
updated-at: 2026-12-22T14:24:16Z
updated-by: Kinan
claimed-by: DZQ75T-951767
claimed-at: 2026-12-22T10:01:33Z
outcome-what: "Answers carry not_queued; the ticket panel keeps that warning per ticket and milestone with a Dismiss button, apart from the failed-push notice; dist rebuilt, spec and release note updated."
outcome-why: "A warning that a change was not queued vanished at the next write that went through, though nothing resends the first one."
outcome-resolves: "DoD 5: notices.test.ts and the e2e case in move.e2e.ts; Go tables check not_queued. Checked: concurrency (warnings keyed per repo, ticket and milestone, writes of a ticket run in line), error paths (refused write leaves warnings alone), input (not_queued absent, alone, joined), permissions unchanged."
review-summary: "When a milestone change made on the web board is saved but cannot be queued for the remote, the server still answers 200, and now adds push_error with the milestone's name, the cause and what to do. This covers all six milestone writes: a ticket's milestones, and create, edit, connect, colour and unplace on the roadmap. The same text also stands alone in not_queued, because the next push does not cure it. The ticket panel keeps one warning per ticket and milestone, each with a Dismiss button. It goes only on Dismiss or when a write of that milestone on that ticket is answered without the warning. A failed push has its own notice, cleared as before. Full review of the change against origin/feat/web-board at 027e7524; the umbrella merge after the last hunt touches only the built page files, and a fresh build gives the same files."
review-gaps: |-
  note: edge: core/web/ui/src/features/edit-ticket/model/store.svelte.ts:27 clears the warning after a write that changed nothing (add a ticket the file already lists): the server queues nothing and answers without not_queued. Repeated here with the API; in the browser it needs a page that is out of date. Fix: the server has to say that nothing was written, a new rule
  note: limit: a warning can outlast its cause when another ticket's write of the same milestone is queued and sends the whole file; Dismiss ends it
  note: elsewhere: core/milestone/roadmap.go:173 a rename that was not queued goes unmentioned when the rest of the same edit is refused; there before this change, new ticket
  note: elsewhere: core/milestone/write.go lockAndMigrate: a later write can undo an unqueued one before any fetch, when the file equals an older state of its ref; there before this change, new ticket
test-verdict: "pass: 87684229: vet, go test -race all packages RC=0, npm test 451/451, dist identical, e2e 56/56 Chromium and Firefox; DoD 1-5 verified; real browser on a broken queue: two warnings name both milestones, survive writes elsewhere, Dismiss removes them, a redo after repair and fetch ends one, push-only notice as before, no text twice; parallel writes: each answer keeps its own warning"
hunt-verdict: "pass: bughunt done at 87684229, 1 change finding, not a blocker (no-op milestone write clears the warning; note for review), 0 pre-existing"
review-verdict: "accept: all five criteria hold at 027e7524, in the code, in the tests (Go with -race, UI 470, browser 78 each in Chromium and Firefox) and on a running jaira web; no blocker"
review-round: 2
review-check: |-
  1. In this repository, build the program: docker run --rm -u $(id -u):$(id -g) -v "$PWD":/w -v /tmp:/out -w /w -e HOME=/tmp -e GOCACHE=/tmp/c -e GOPATH=/tmp/g golang:1.27 go build -buildvcs=false -o /out/jaira-try ./cmd/jaira ; J=/tmp/jaira-try
  2. Make a throwaway board: export JAIRA_HOME=$(mktemp -d) JAIRA_NO_UPDATE_CHECK=1; cd $(mktemp -d); git init -q --bare r.git; git init -q -b master w; cd w; git remote add origin ../r.git; git commit -q --allow-empty -m i; git push -q -u origin master; $J init; $J share; git add -A; git commit -qm board; git push -q
  3. $J create Demo --goal g --context c --dod one ; $J milestone create a ; $J milestone create b ; $J fetch
  4. Break the milestone queue: Q=$(find $JAIRA_HOME -name milestone-ids); rmdir $Q; touch $Q
  5. Run in the same terminal: $J web --port 4811 & (it goes on in the background)
  6. Open http://127.0.0.1:4811/ and the ticket Demo, click Change milestones, tick a. A red line says: milestone "a" was written here but could not be queued for the remote, then the cause and what to do, with a Dismiss button.
  7. Tick b. Now two such lines stand there, one for a and one for b. A separate line "Saved here, not pushed yet" names the failed push.
  8. Add a note to the ticket. Both lines for a and b are still there.
  9. Click Dismiss on b. Only the line for a is left.
  10. In the same terminal run: rm $Q; $J fetch. Do not reload the page. After a moment a and b are unticked, as the text warned.
  11. Tick a. Its red line goes, and a stays ticked after another $J fetch.
review-verdict-gaps: |-
  note: edge: core/web/ui/src/features/edit-ticket/model/store.svelte.ts:27 clears the warning after a write that changed nothing (add a ticket the file already lists): the server queues nothing and answers without not_queued. Repeated here with the API; in the browser it needs a page that is out of date. Fix: the server has to say that nothing was written, a new rule
  note: limit: a warning can outlast its cause when another ticket's write of the same milestone is queued and sends the whole file; Dismiss ends it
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
- **2026-12-22 08:58 · Kinan** — critique round 2: no finding on d5efd53a. When a warning ends: only by Dismiss, or by a write of the same milestone on the same ticket that answers without not_queued. Tags, notes, epics, a refused write, another repository and the same milestone from another ticket leave it. Another ticket's queued write does send the whole file, so the first warning can then be out of date; it stays until dismissed, which is the safe side. Delete is refused while a milestone holds the ticket. Keys use the milestone ID, so a rename changes nothing. A failed push at the same time shows its own text once, in the other notice.
Limit, let stand: an add of a ticket the file already lists changes no bytes (core/milestone/write.go editLocked), so it queues nothing and answers clean, and that would clear the warning. The picker sends the opposite of what it shows, so it takes a list that is out of date to get there.
tsc --noEmit: two errors, create-ticket/model/draft.svelte.ts:14 and vite.config.ts:1. Both files are unchanged against origin/feat/web-board, so older than this branch.
- **2026-12-22 09:15 · Kinan** — limit (critique round 3): a not-queued warning can outlive its cause when a write of another ticket queues the same milestone file; Dismiss ends it.
- **2026-12-22 09:26 · Kinan** — bughunt: change: core/web/ui/src/features/edit-ticket/model/store.svelte.ts:21 (noteQueue call) with core/milestone/write.go:206-208 - class: 'the write went through' is taken to mean 'it was queued', but a no-op milestone write returns nil without RecordMilestone and answers 200 with no not_queued, which clears the warning; example: an unqueued add, then a second add of the same ticket (stale checkbox or second tab before the board reloads, or a repeat API call) drops the warning while the ref is still not queued; not a blocker: needs a stale page; read
- **2026-12-22 09:26 · Kinan** — hunt report: 1 finding (1 change, not a blocker), note on TQ4YRM | follow-up hunt, diff 84beab9c..87684229 only, with the call paths around it; new files (notices.ts, store.svelte.ts, TicketPanel etc.) read as diff plus surrounding code | not run: e2e, node and go test suites; the no-op case is from reading, its scratch test did not finish compiling on a loaded host
- **2026-12-22 09:26 · Kinan** — bughunt: done at 87684229 - 1 finding (1 change, 0 pre-existing) in 19 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/TQ4YRM.md core/web/roadmap.go core/web/roadmap_test.go core/web/ui/dist/assets/index-DhvhHzBB.js core/web/ui/dist/assets/index-gtIQHnH7.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/edit-ticket/api/write.ts core/web/ui/src/features/edit-ticket/index.ts core/web/ui/src/features/edit-ticket/model/notices.test.ts core/web/ui/src/features/edit-ticket/model/notices.ts core/web/ui/src/features/edit-ticket/model/store.svelte.ts core/web/ui/src/features/edit-ticket/ui/Pickers.svelte core/web/ui/src/widgets/ticket-panel/ui/TicketPanel.svelte core/web/write.go docs/superpowers/specs/2026-12-19-web-board-design.md internal/cli/web_roadmap.go internal/cli/web_write.go internal/cli/web_write_test.go
- **2026-12-22 09:28 · Kinan** — hunt addendum: the no-op finding is now confirmed by a run (scratch go test on milestone.EditAll with a failing Recorder: first add returns 'boom', repeat add returns nil, no further RecordMilestone call)
- **2026-12-22 09:28 · Kinan** — bughunt: done at 87684229 - 1 finding (1 change, 0 pre-existing) in 19 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/TQ4YRM.md core/web/roadmap.go core/web/roadmap_test.go core/web/ui/dist/assets/index-DhvhHzBB.js core/web/ui/dist/assets/index-gtIQHnH7.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/edit-ticket/api/write.ts core/web/ui/src/features/edit-ticket/index.ts core/web/ui/src/features/edit-ticket/model/notices.test.ts core/web/ui/src/features/edit-ticket/model/notices.ts core/web/ui/src/features/edit-ticket/model/store.svelte.ts core/web/ui/src/features/edit-ticket/ui/Pickers.svelte core/web/ui/src/widgets/ticket-panel/ui/TicketPanel.svelte core/web/write.go docs/superpowers/specs/2026-12-19-web-board-design.md internal/cli/web_roadmap.go internal/cli/web_write.go internal/cli/web_write_test.go
- **2026-12-22 09:35 · Kinan** — testing: note: edge: hunter's no-op finding, seen in the browser: right after an outside 'jaira fetch' Chromium clicked a milestone box that had not refreshed yet; the page sent a no-op remove and the warning cleared (4 of 5 scripted runs, no wait). Needs a stale page; not a blocker. Also: with the queue broken, two parallel removes sometimes leave one locally listed; both answers warn, and the base binary (origin/feat/web-board) does the same without warning, so older.
- **2026-12-22 10:04 · Kinan** — review: done at 027e7524
- **2026-12-22 10:05 · Kinan** — report: milestone writes that cannot be queued answer with push_error and not_queued, the ticket panel keeps the warning until Dismiss or a new write of that milestone | signoff, context unknown | open: follow-ups T6WC9A, 63W0N2 (roadmap page), limits in review-gaps; merge is the teamlead's
- **2026-12-22 14:24 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
