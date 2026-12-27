---
id: 01MATF134C8BDF9YPMRZ6WAKAA
title: "Web board: accept, give back or answer a ticket that is only on its ref, without a terminal"
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: "Kinan can decide every ticket that waits for a person from the web board alone, wherever its file lies; the page never sends them to 'jaira pull'."
context: |-
  Open a ticket in signoff on the web board whose file is not in this checkout: the panel says "Read only: the ticket is on its ref, not on your disk. 'jaira pull XXXXXX' brings it here." and, below it, "waiting on your sign-off". There is no Accept button.
  Reported by Kinan on 2026-12-27: they do not want to use the terminal for this.
  It is the normal case, not a rare one: a ticket is worked in its own worktree, so the checkout that jaira web serves often has no file for it.
  Cause: in core/web/ui/src/features/edit-ticket/model/places.json the place 'ref' has no 'move', and signsOff and asks in places.ts require it. On the server a move goes through core/move.Move, which needs a ticket file.
  A file older than its ref (place 'behind') has the same gap.
  Known: the cockpit solved this for its own Accept in M7WX00JXRK922S029Q76ERHH (logbook as-20261122) with 'jaira pull', the decision, then removing the pulled copy. Its limit: pull refuses a ticket that somebody else is assigned to.
  Known: refsync.Syncer.Rewrite changes a ticket on its ref and writes no file; reject and assign (RN34DW, core/edit/assign.go) use it already. Which of the two ways to take is for pre-process.
definition-of-done: "In the web board, Accept and Give back work on a ticket in signoff that is only on its ref, with no 'jaira pull' before it; covered by a Go test and an e2e test"
tags:
  - web
blocked-by: []
related: []
commits:
  - 0db1471802c8da8b6aa86936aebbb7459552ffbd
created-at: 2026-12-27T00:39:53Z
updated-at: 2026-12-27T04:28:12Z
updated-by: Kinan
claimed-by: DZQ75T-2658443
claimed-at: 2026-12-27T04:21:23Z
outcome-what: "Web board decides tickets on their ref (ref-only or file behind) via edit.Write/refsync.Rewrite and move.Request.Write/Check. Round 2: a move, answer or reject that names no version on a ticket with no current file is 409 and writes nothing, so a bulk move takes no such ticket; reject checks the version after the fetch (refsync.Reject); dead Reload dropped; the queued-write refusal no longer sends the person to a terminal. Merged feat/rn34dw and feat/web-board, dist rebuilt."
outcome-why: "The panel told the person to run 'jaira pull' before they could decide; round 1 let a press land on a state the page never showed."
outcome-resolves: "Accept, Give back and answer work on ref-only and behind tickets with no file written and assignee unchanged; a press on a state the person did not see is refused, keeps the text, and the next press lands (TestWebDecisionWithoutAVersionOnATicketThatWentStale, e2e meanwhile ref/file). Checked: concurrency (version on the written ticket, lease), error paths, input, permissions. On 0db147180: npm test 521/521, full e2e 265/265, Go ticket/refsync/edit/move/lane/web/internal cli/tui and tests-always ok, go vet ok."
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  Folded: the hook-log script of TestWebMoveFiresTheMoveHook and the new hookLog helper were the same thing, now one helper; the hand-made updated-at surgery in newDecidable is one regexp; the gate case overwrote its own expected text, now it is stated once; a needless alias in rewrite_test.go; four lines of error handling in inOwnTree that dropped the error anyway. No behaviour changed, no dead production code found.
  Left on purpose: inOwnTree (web_move.go) repeats the few lines of edit.DeriveCommits and of the fallback to the served checkout, because it looks the worktree up per ticket and the lane trim after a move stamps other tickets with it; EnterDoorway beside FileLane, because an "only" filter there also changes which problems are reported; Move and moveThrough write the step order twice (critique: staging of a refused file move); edit.Write and move.Request.Write stay for 7BHXAN and 58SY0H; Rewrite reads the ref twice, which is nothing beside its fetch and push.
---

# Web board: accept, give back or answer a ticket that is only on its ref, without a terminal

## Definition of Done

- [x] In the web board, Accept and Give back work on a ticket in signoff that is only on its ref, with no 'jaira pull' before it; covered by a Go test and an e2e test
  proof: internal/cli/web_ref_decide_test.go TestWebDecidesATicketWithoutACurrentFile; e2e 'accept, give back and answer a ticket that lies ref'
- [x] Answering an open question in the human lane works on a ref-only ticket in the same way
  proof: internal/cli/web_ref_decide_test.go TestWebDecidesATicketWithoutACurrentFile (ref/answer, ref/answer stays); e2e same
- [x] The same decisions work on a ticket whose file here is older than its ref, and no unsent change in that file is lost
  proof: internal/cli/web_ref_decide_test.go TestWebDecidesATicketWithoutACurrentFile (behind/*), TestWebDecisionLeavesALostOrQueuedWriteAlone
- [x] The same gates apply as for a ticket on disk: a move that is refused there is refused here with the same reason, and nothing is written
  proof: core/move/move.go moveThrough runs the same judge/apply; internal/cli/web_ref_decide_test.go TestWebDecisionThatCannotBeWrittenWritesNothing/*/gate
- [x] After the decision, accepted or refused, the served checkout has no new ticket file, and the assignee is unchanged, also when it is somebody else
  proof: internal/cli/web_ref_decide_test.go untouched(), assignee rotated ada/grace/nobody
- [x] When the remote cannot be reached, or somebody else changed the ticket meanwhile, the page says so, writes nothing and keeps the typed text
  proof: internal/cli/web_ref_decide_test.go TestWebDecisionThatCannotBeWrittenWritesNothing (written meanwhile, offline); e2e 'a decision on a ticket another clone wrote meanwhile keeps the text'
- [x] The panel of a waiting ref-only ticket no longer tells the person to run 'jaira pull' in order to decide
  proof: core/web/ui/src/features/edit-ticket/model/places.ts readOnly; places.test.ts; e2e open() asserts no 'jaira pull' in the panel
- [x] Release note, and the design spec's lines on read-only tickets, say what now works
  proof: core/release/notes/6WAKAA.md; docs/superpowers/specs/2026-12-19-web-board-design.md
- [x] Accept takes the commits from the worktree the ticket was worked in: a ref-only ticket whose commits are on its own branch, not in the served checkout, is accepted and gets its commit list; without such a worktree the refusal names the branch. Covered by a Go test
  proof: internal/cli/web_ref_decide_test.go TestWebAcceptReadsTheTicketsOwnWorktree
- [x] The old file of a behind ticket is byte for byte unchanged after a decision, also when it holds a hand edit, an uncommitted change or a write that lost a race; a write still queued here refuses the decision and says so
  proof: internal/cli/web_ref_decide_test.go untouched() with hand edit, TestWebDecisionLeavesALostOrQueuedWriteAlone; core/refsync/rewrite_test.go
- [x] Every write on a ref does what the same write on a file does: home directory hidden as ~, handover fields ended and assigned-by set on a new assignee, updated-by stamped; one table test over file and ref
  proof: core/refsync/rewrite_test.go TestRewriteTakesARefOnlyAndABehindTicket, TestRewriteEndsTheLastHandover
- [x] Two writers and half failures: a write of another clone between showing and pressing answers 409; push denied, offline and ref gone write nothing; a decision whose answer was lost, pressed again, writes no second note and moves nothing twice
  proof: internal/cli/web_ref_decide_test.go TestWebDecidesATicketWithoutACurrentFile (pressed again), TestWebDecisionThatCannotBeWrittenWritesNothing
- [x] Text input of Give back and answer: empty, CRLF, NUL refused, umlauts and quotes, several lines, very long; the same result on a file and on a ref
  proof: internal/cli/web_ref_decide_test.go TestWebDecisionTextOnAFileAndOnARef
- [x] Permissions: a colleague's ticket in signoff or human can be decided and stays theirs, elsewhere the not_owner refusal stands; through --allow-host the move and note routes still answer 403
  proof: internal/cli/web_ref_decide_test.go TestWebMoveOfAColleaguesRefTicketIsStillRefused; core/web/web_test.go TestAllowHostReadsAndNeverWrites
- [x] The hook and the plugin event fire once for a decision on a ref, and not for a refused one
  proof: internal/cli/web_ref_decide_test.go TestWebDecidesATicketWithoutACurrentFile (move.Moved and hookLog)
- [x] acceptance rule: refusing a decision the person has to press again is better than deciding on a state they did not see
  proof: version checked inside the write (MoveInput.Version), e2e meanwhile test; web_move.go unseen()

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/ticket: pull the bookkeeping of one write out of Store.write into one function (run the change, end a handover and set assigned-by when the assignee changed, hide the home directory, stamp updated-at and updated-by). Store.write and refsync.Syncer.Rewrite both call it. Test: a note with an absolute home path is stored with ~ on a ref too
- [x] core/refsync Rewrite: also take a ticket whose file here is older than its ref (isStale, asked after the fetch) and leave that file byte for byte as it is; keep refusing a current file and a queued write (ErrUnsent). The returned ticket says where it lies (ReadOnly, or Path with BehindRef). Tests: ref only, behind, behind after a lost race, current file, pending write
- [x] core/edit: new Write(store, syncer, id, ifVersion, change), the one write path for 7BHXAN and 58SY0H: file current = Store.Mutate, ref only or behind (Store.Newest) = Syncer.Rewrite; it refuses a rejected ticket and a stale version inside the write and words the errors with refWriteErr. Move Assign onto it and let the web note use it; the CLI note stays as it is. Fix the refWriteErr text "lives only on its ref" for a behind file
- [x] core/move: Request gets Write (func(id, change), nil = the file as today) and Check (run beside CheckFrom inside the write). With Write set, From, question, staged fields, gate, derived commits and the change all run on the ticket the write hands over, in one callback; a refusal leaves the callback with an error, so nothing is written, and comes back as Refused. Split judge and apply into functions both ways share; the file way keeps its order and its tests unchanged
- [x] internal/cli/web_move.go: load the shown state (Store.Newest), and for ref only or behind pass edit.Write as Write, no ClaimOnPull, and a gate environment whose DeriveCommits, CommitsElsewhere and Hunt read the ticket's own worktree (worktrees and ticketsTree in web_waiting.go, with its ticket file there), else the served checkout. MoveInput and NoteInput take an optional version, checked inside the write; AddNote goes through edit.Write. Map every refusal to 409, no remote to its message
- [x] core/ticket FileLane and TrimLane: the lane rule after the move leaves a ref-only or behind ticket alone, with no trim_error about "jaira pull"; a chosen File away still names a behind ticket. Tests with a doorway lane and a capped lane
- [x] Go tests, table over {ref only, behind} x {accept, give back, answer and move, answer that stays}: ref written, no new file, old file unchanged, assignee kept when it is mine, a colleague's or empty, hook and plugin event once with from_lane; and over {gate refusal, changed meanwhile, push denied, offline, ref gone, rejected}: ref unmoved, message and status
- [x] places.json: move and note for ref and behind, assignee for behind; TestWebPlacesTableMatchesTheAPI moves to a lane the ticket is not in. drafts.ts lets the assignee save on a behind ticket. The Move button and dragging stay off (7BHXAN): Foot.svelte takes its reason from readOnly()
- [x] actions.svelte.ts: accept, giveBack and both answer ways send version for a ref or behind ticket, read inside the queued job from the ticket the page holds then, so an assignee saved by the same click does not refuse the Accept; a 409 keeps the text and the next press uses the refreshed ticket
- [x] places.ts: the line for ref and behind says what works here (decide, note, assignee) and what is read only, without "jaira pull"; places.test.ts
- [x] e2e in core/web/ui/e2e/move.e2e.ts with a bare remote: accept, give back and answer a ref-only ticket, a behind one, and one changed by another clone meanwhile (text kept, second press lands); no ticket file appears in the served checkout
- [x] core/release/notes/6WAKAA.md; design spec: POST move and notes rows (ref, version), the intro line "a ticket on its ref only 409", the decision box line
- [x] npm run build and commit core/web/ui/dist; npm test, npm run e2e, Go tests of core/ticket, core/refsync, core/edit, core/move, core/lane, core/web, internal/cli, internal/tui and the two commands of .jaira/tests-always (Go in docker, see the env note)

## Progress
- **2026-12-27 00:42 · Kinan** — env: no Go on this machine. Run Go in docker: docker run --rm -u $(id -u):$(id -g) -v ~:/home/rukawa -e HOME=/home/rukawa/.cache/jaira-go-home -e GOFLAGS=-buildvcs=false -w <this worktree> golang:1.27 go test <packages>. Node and npm are local; the page is core/web/ui, its built dist is committed. TestReapLooksUpAnSSHAlias and TestReapTellsGlabTheProjectBehindAnSSHAlias also fail on clean master.
- **2026-12-27 00:42 · Kinan** — decisions (Kinan, 2026-12-27): (1) in the end every panel action must work on a ref-only ticket. This ticket does Accept, Give back and answering, and builds the shared write path so that 7BHXAN (drag, move, claim) and 58SY0H (fields, checklist, notes, tags, archive, delete) can reuse it. (2) A ticket assigned to a colleague may be decided too, and stays assigned to them. The branch starts from feat/rn34dw, because it builds on core/edit/assign.go.
- **2026-12-27 00:47 · Kinan** — decision (pre-process): the shared write path is refsync.Syncer.Rewrite behind a new edit.Write, not pull + decide + remove the copy.
Why: pull refuses a ticket of a colleague (Kinan wants those decided too) and puts an assignee on one without; the copy has to be removed on every way out, and its hunt found two ways it stays behind; for a behind ticket pull overwrites the file. Rewrite is one fetch, one check, one push under the lease of what was read: it lands whole or not at all.
Cost: move.Move must judge and write inside the callback of the write. That is a split of one function, not a second set of rules.
- **2026-12-27 00:47 · Kinan** — how move.Move behaves without a file:
- gates: the same CheckAdvance, on the ticket as fetched. Blockers come from the local refs, as today.
- a refused move writes nothing. On a file it keeps the typed question, reason or outcome; on a ref the page keeps the text.
- Give back note, given-back record, round, approval, closing the question: pure changes of the document, unchanged.
- commits: derived from git, no file needed. HEAD of the served checkout does not reach the branch of a ticket worked elsewhere, so done would refuse nearly every such Accept with needs_commits. Read them in the own worktree of the ticket, as the cockpit does (ticketsTree). No worktree and commits not reachable: the refusal stands and names the branch.
- claim on pull: off. DoD 5 wants the assignee unchanged, an empty one too.
- lane rule after the move: files only (filesInLane). In a doorway lane (logbook-on-entry) a ref-only ticket stays in the lane until a checkout with its file files it; the board here has no such lane.
- plugin event and hook: carry id, lane and from_lane, no file needed; path is empty.
- journal: with a remote it is read off the refs (journal.ReadRefs), RecordLane does nothing there.
- **2026-12-27 00:47 · Kinan** — the ticket file in its own worktree after a decision: nobody touches it, it is behind its ref at once (worktrees share the local refs). The next jaira write there is refused as stale and names jaira pull. Tried on a scratch board with two clones:
- a queued, unsent note there: merged into the decision with the next send, nothing lost, our version kept in outbox/refused.
- a hand edit in the file that no jaira command wrote: jaira pull overwrites it and keeps no copy. Pre-existing, the same after any write of a teammate; not made worse here and not part of this ticket.
The outbox is per working tree, so an unsent write in the own worktree does not stop the decision in the served checkout.
- **2026-12-27 00:47 · Kinan** — where decisions are offered: the ticket panel (Decide.svelte, keys a) through POST move and POST notes. /waiting decides only by phone: POST /api/decisions stores a signed decision, the cockpit carries it out and pulls first (ticketHere); the list holds only my own tickets, so the pull limit does not bite. No change there. POST /api/changes takes assign only.
Found in the code: Rewrite skips what Store.write does (hideHome, handover fields, assigned-by), so an assignee set on a ref by RN34DW lacks assigned-by. Plan step 1 fixes it for both.
For 7BHXAN and 58SY0H: move and note reach a ref through the API after this ticket, bulk moves too (one network trip per ticket under w.mu); the note box and, on a behind ticket, the assignee are open on the page. Archive and delete need more than edit.Write: they take the ref down or file it.
- **2026-12-27 01:03 · Kinan** — in-progress, where the plan was bent: (a) edit.Write does NOT check the lane set (Writable): the web note is taken on an unknown-lane ticket today (places.json), so Assign keeps that check itself. (b) The version check and guardOutcome ride in move.Request.Check, so a file and a ref are judged the same; on a ref the web also pins From to the shown lane when a client names none. (c) Doorway skip is Store.EnterDoorway, not FileLane: 'jaira logbook --all' keeps naming a behind file. (d) ref Release and Reject do not go through ticket.Amend: they have no file write to mirror (Reject already hides home in StampRejection). (e) The old e2e 'behind file keeps the note until the pull' now lands on the ref: the bulk route writes it (plan step 8 note). (f) The page reloads the ticket on a 409, else the version stays old for ever.
- **2026-12-27 01:43 · Kinan** — in-progress: a queued write makes Ahead call the file NOT behind, so the page shows the file and Store.Mutate would write on it although the ref moved. New refsync.Overtaken; web move and answer refuse that with 409 (DoD 10). The CLI and a plain note still write and merge as before.
- **2026-12-27 02:51 · Kinan** — critique round 1:
1. BLOCKER internal/cli/web_move.go:217 (moveOne, onRef): a move with no version is written onto a ref state the page never showed (breaks DoD 12 and 16). Pin nothing, refuse instead: onRef and in.Version == "" answers 409 "changed since the page read it; read it again", before move.Move. Same rule in internal/cli/web_write.go AddNote when n.Answers is set and the ticket has no current file; a plain note stays as it is.
2. internal/cli/web_move.go:314 (MoveMany): the bulk route now writes behind and ref-only tickets with no version at all. That is 7BHXAN's work and unsafe here; finding 1 refuses them again. Put the e2e 'a retry on a file older than its ref' back to a refusal that keeps the note; 7BHXAN adds a version per ticket beside from and shown.
3. internal/cli/web_move.go:199 and :220: Reload is dead, since Check is always set and move.Move then never calls it. Drop the field here and the nil assignment.
4. internal/cli/web_move.go:90 (unseen) and core/release/notes/6WAKAA.md last line: both send the person to a terminal for 'jaira fetch', though the refused request itself sends the queued write. Say that it is being sent and to read the ticket and press again.
How 1 was shown (scratch copy, Go test, both cases answered 409 on the parent commit 23291b0d1 and 200 with the ref written on eed69fe77): (a) the page shows a signoff ticket with a current file, so held() in actions.svelte.ts sends no version; grace writes a note 'do NOT accept this'; the background fetch makes the file old; Accept without version lands on done. (b) ref-only ticket, grace writes a note, no fetch here; POST tickets/move or /move without version: the fetch inside Rewrite brings the note and the move lands on it. Add both as Go tests. No page change is needed for (a): the server knows that the file it would have written is old.
Read and let stand: move.Move and moveThrough share check, asked, stage, judge, apply and landed; only the order of the steps is written twice, and the persisted staging of a refused file move is the reason (note 00:47). Rewrite: one lease from read to push, a refusal in the callback writes nothing, old file untouched. If the push landed but the answer or the local ref update failed, the page says it failed; the next press is refused by version or lane, so nothing is written twice. Overtaken outside edit.Write is right, because fields and plain notes merge (note 01:43). edit.Write fits 58SY0H's fields, checklist, notes and tags (each already is one change function under Mutate); archive and delete need their own way (note 00:47). EnterDoorway is needed, as FileLane has to keep naming a behind file. Commits from the ticket's own worktree: same choice as the cockpit.
For 7BHXAN: ClaimOnPull is off for every move on a ref, not only for decisions, so dragging an unassigned card needs that split.
- **2026-12-27 03:08 · Kinan** — round 2 (critique): four findings fixed. Rule: a decision with no version on a ticket with no current file is 409 - move (bulk too), note with answers, and reject on a ref (sibling found, was written unchecked; now version required and checked after the fetch in refsync.Reject). Not changed: PATCH assignee and a plain note on a ref (no decisions); phone /api/decisions is carried out by the cockpit through the CLI after a pull; a decision on a CURRENT file still takes no version (from+shown only), as before this ticket.
- **2026-12-27 04:20 · Kinan** — critique round 2: no findings.
- Round 1, all four answered in d6ab102ed: moveOne refuses a move on a ref without a version, AddNote does so for an answer (Path is "" only on a ticket read off its ref); the bulk route falls under the same check and its e2e keeps the note until the pull; Reload is gone; the queued-write refusal and the release note say to read and press again.
- Reject: the page has one caller (Ask.svelte -> actions.svelte.ts reject), it sends held() like the other decisions. The check runs in refsync.Reject after the fetch, before anything is stamped, and the lease covers the push. CLI and terminal board pass no check and behave as before. Release note line is clear, and rightly marked as one to act on.
- Let stand: a decision on a current file takes no version. Right for this ticket: its subject is a ticket with no current file, the file route is unchanged from before it, and from, shown and answers still guard lane and question. Known limit: a note or field written by another session between showing and pressing, or by a clone whose push was not fetched here yet, does not refuse a decision on a current file. Closing it means the page sends the version always, also after its own queued saves; that is a ticket of its own.
- Merges: assign.go keeps edit.Write and takes CleanLine from RN34DW; places.ts and places.json agree; dist is identical to a fresh build of HEAD.
- Ran: go test ./internal/cli -run "TestWeb(Decision|Reject|Places|Bulk|Move|Assign|Search)" ok. No e2e run in this lane.
- **2026-12-27 04:28 · Kinan** — optimize: only small cleanups, almost all in tests. Ran: go test ./internal/cli -run TestWeb, ./core/refsync -run Rewrite, ./internal/wintrap, and the core/role check, all ok. The page did not change, so no dist build and no e2e run.
