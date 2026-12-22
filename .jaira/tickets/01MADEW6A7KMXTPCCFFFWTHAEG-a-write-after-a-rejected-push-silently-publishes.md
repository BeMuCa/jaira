---
id: 01MADEW6A7KMXTPCCFFFWTHAEG
title: "A write after a rejected push silently publishes over the teammate's change"
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: "After a ticket push is rejected, no later write publishes over what the teammate wrote without saying so first"
context: |-
  A teammate's change to a ticket disappears from the remote, without a warning. CLI and web panel alike.
  Steps, one remote, two clones A and B, both hold the ticket:
  1. B: jaira set <id> context=TEAM  (reaches the remote)
  2. A, not fetched: jaira set <id> goal=X  -> 'was not sent: ada wrote it first ... your file is unchanged'
  3. A: jaira set <id> goal=Y  -> no message. The ticket ref now has goal=Y and A's old context. TEAM is only in the ref's history.
  In the web panel step 2 shows 'Saved here, not pushed yet: ... moved since it was read'; step 3 clears the notice.
  'behind ref' does not appear: A's file has the newer updated-at.
  Seen 2026-12-22 by running it, testing 7VBM68 at 8d8be12c. core/refsync, core/gitref and core/outbox are unchanged by 7VBM68, so it is older.
  Likely place: core/refsync/refsync.go Flush. A rejected ticket is only reported (winner); milestones are merged (mergeRefused), epics rebased (rebaseEpic), tickets neither.
definition-of-done: "After a rejected ticket push, the next write either merges the teammate's fields or is refused naming them; a two-clone test shows the teammate's field still on the ref"
tags:
  - cli
  - concurrency
blocked-by: []
related: []
follows: 01MA7AC5ZATBSKW5YFWB7VBM68
commits: []
created-at: 2026-12-21T23:27:05Z
updated-at: 2026-12-22T00:55:34Z
updated-by: Kinan
claimed-by: DZQ75T-570246
claimed-at: 2026-12-22T00:45:33Z
question: ""
outcome-what: "A refused ticket push is merged into the teammate's version and queued again, held on a double edit until 'jaira resolve'. A file that does not continue the queued write (checkout, reset, old buffer, missing) is refused and 'jaira pull' puts the queued write back; hand-removed conflict marks, dropped values and 'resolve --take-theirs' on external are handled."
outcome-why: "A later write could put old fields silently over a teammate's change, and a held ticket with a reverted or missing file could not be got out."
outcome-resolves: "State table file x entry x ref: teammate text stays on the remote and pull is always a way out (core/refsync/ticketstates_test.go); findings 3 to 5 in internal/cli/ticketmerge_test.go. Checked: concurrency (restore under the ticket lock), error paths (no file write or settle on failure), CRLF, permissions unchanged. Not checked by a person: status line (DoD 10)."
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "Fixed: the 'move the file aside and pull again' hint of 'jaira pull' (it brings the queued write back, not the ref's state); the refusal now says the next write sends it merged, checked by running. Release note no longer says pull refuses. Folded: the 'remember what we moved on from' filter (3 callers) into outbox.Remember, which writes nothing when nothing is new; doubled CRLF restore in mergeRefusedTicket; two hand-written parses into parseTicket; unused entry parameter of restore; second wording of the held message in outbox.Flush (TicketLine is the only one). Left: rejectedAdvice's ticket text (now reached only without a store, harmless, has a test); separate SHA and Read in CheckFresh (a fetch in between then errs to the older lease, which is the safe side); every guard, error path and test."
---

# A write after a rejected push silently publishes over the teammate's change

## Definition of Done

- [x] After a rejected ticket push, the next write either merges the teammate's fields or is refused naming them; a two-clone test shows the teammate's field still on the ref
  proof: core/refsync/ticketmerge_test.go:TestAWriteAfterARejectedPushKeepsTheTeammatesField; internal/cli/ticketmerge_test.go:TestASecondSetAfterARejectedPushKeepsTheTeammatesField
- [x] The web panel does not clear the not-pushed notice while the teammate's change is still missing from the local ticket
  proof: internal/cli/ticketmerge_test.go:TestWebKeepsPushErrorWhileATicketIsHeld
- [x] A rejected ticket push is merged with the teammate's version in Flush and queued again; when both sides changed the same text field or the body, nothing is sent until jaira resolve settles it, and the message and web notice name the fields (decision teamlead 2026-12-22)
  proof: core/refsync/ticketmerge_test.go:TestAFieldBothChangedIsHeldUntilResolved, TestABodyBothChangedIsHeldWithBoth
- [x] No ticket write leases on a ref state its file never contained: a fetch without a flush (background fetch, web hub, TUI timer) between two writes, or during one, ends in a merge or a refusal; tested with a teammate clock running behind
  proof: core/refsync/ticketmerge_test.go:TestAFetchDuringAWriteDoesNotMoveTheLease, TestATeammatesSlowClockDoesNotMakeAnOldFileCurrent
- [x] Merge base is right when the remote moved several commits, when the file came by git pull before the ref was fetched, and when no common state is known (then differing text is a conflict, never a silent pick)
  proof: core/refsync/ticketmerge_test.go:TestTheMergeBaseIsRightAfterSeveralCommits, TestAFileThatCameByGitPullMergesClean, TestADivergedFileIsNotPushedOverTheRef
- [x] A held ticket stays unsent through later writes, survives the ref moving again and a killed flush, and 'jaira resolve' (--take-ours and --take-theirs, body included) releases it; no state where resolve and pull both refuse
  proof: core/refsync/ticketmerge_test.go:TestAFieldBothChangedIsHeldUntilResolved, TestAKilledFlushMergesAgainToTheSameFile; internal/cli/ticketmerge_test.go:TestAHeldTicketGoesOutOnlyAfterResolve (ours and theirs); core/merge/merge_test.go:TestTheirBodyIsParkedByteForByte
- [x] Covered by tests: delete, logged/archived ticket, ref gone, ref rejected by a teammate, no file on this branch, hand-edited file, changed title, CRLF file, two flushes at once, unparseable side (nothing written, entry kept)
  proof: core/refsync/ticketmerge_test.go (delete, filed, ref gone, refused without move, no file, CRLF, title, two flushes, unreadable side); hand edit: core/refsync/ticketmerge_test.go:TestADivergedFileIsNotPushedOverTheRef
- [x] Every caller of Flush (CLI, create, web, TUI) says when a ticket was merged or held and names the fields; no report is swallowed
  proof: internal/cli/refs.go:warnReport and fileOnRefOnly; internal/cli/web.go:webPush; internal/tui/refs.go:fetchRefs; wording core/refsync/ticketmerge.go:TicketLine
- [x] Acceptance rule: holding a ticket back needlessly is better than losing either side's text
  proof: core/refsync/ticketmerge.go:mergeRefusedTicket (every error path leaves file and entry); core/outbox/outbox.go:openConflicts holds
- [ ] seen by a person: the board's status line after a background fetch merged one ticket and holds another, in a normal-width terminal

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Failing tests first, core/refsync/ticketmerge_test.go (twoSides, writes through Mutate): (a) the ticket's own three steps, (b) grace moves the ref by three commits before ada flushes, (c) both change goal, (d) both change the body, (e) background Fetch between ada's file read and Record, (f) delete, filed ticket, ref gone, ref unchanged but push refused
- [x] core/merge/merge.go: park their body in conflict-theirs-body like every other conflict (drop the 'body' continue); merge merge-conflicts itself three-way (kept if both have it or one side added it) and union the new names into it, so a second merge never orphans an open conflict; export the ticket's board lookup (mergeBoard in internal/cli/mergedriver.go) so refsync uses the same one. Tests: body survives byte for byte, CRLF, one-sided resolve
- [x] internal/cli/mergedriver.go resolve: 'body' reads Doc.Body() and --take-theirs writes it with SetBody (today it would write a frontmatter key named body); remove merge-conflicts and the parked keys instead of leaving them empty. Update the help text and README 'Concurrency'
- [x] core/outbox: Entry gets 'base' (json, omitempty): the file's bytes before the first unsent write, kept like Lease when a newer write supersedes, cleared by settle and Replace. New queue method that takes it; Queue keeps its signature. A refused ticket OpWrite stays queued like a milestone; a refused OpDelete is settled as today
- [x] core/outbox Flush: new Outcome 'held': a ticket OpWrite whose content lists merge-conflicts is not sent, stays queued and is reported with an Err naming the fields and 'jaira resolve <handle>'. No held flag anywhere: every later write keeps merge-conflicts in the file, so it stays held; resolve removes it and its own write releases the entry. OpDelete is never held
- [x] core/refsync CheckFresh/Record: CheckFresh remembers per id (mutex) the ref SHA and the file bytes it approved; Record leases that SHA, not whatever the local ref is by then - current ref only when its content equals those bytes or nothing was remembered. File newer than the ref, no entry queued, not a state the ref ever had: lease empty, so the push is refused and merged instead of overwriting (covers boards the old build left diverged)
- [x] core/refsync isStale: a file that is an earlier state of the ref is stale whatever the clocks say (hadBefore, today only on a tie). CheckFresh lets a write pass while an entry is queued and the file is not older than that entry: the entry's own lease guards it. Without this a held ticket whose ref moves again is refused by both resolve (stale) and pull (unsent). Pull of a ticket without a file here refuses with ErrUnsent while an entry is queued
- [x] core/refsync mergeRefusedTicket, called from Flush: outside any lock, refetch once if the local ref still equals the refused lease; still equal = the remote refused for another reason, report failed, keep queued. Then under Store.Lock(<id>) re-read the entry; gone or leased elsewhere = another flush handled it. Base: Entry.base if the ref's history has it, else the content at the lease commit (new gitref.ReadAt(id, sha)), else empty. Never ReadParent: it is one commit back only
- [x] Same function, sides and writing: ours = the file on the board or filed away when its updated-at is not older than the entry's, else the entry's content. merge.Merge with the board's lanes, line endings normalised for the merge and ours kept in the result. Write the file first, then Box.Replace leased on the winner's SHA, so a crash in between merges again to the same result. Same path always, no rename on a changed title (Mutate resolves the path before it locks). No file: only requeue, except on a conflict, where the file is written to .jaira/tickets so resolve can reach it. Result equal to theirs: write it, settle, report sent. Any error: file untouched, entry stays, reported
- [x] Report: Merged, Fields (conflicts) and Notes (scalars where the newer side won, without updated-by) for tickets. Ref gone: settle as today, but say the ticket was taken off the board. Refused delete: say the ticket stays with their change
- [x] Callers, all four: flushRefs (text + --json outcome merged/held with fields and notes), fileOnRefOnly (prints the reports of OTHER tickets, today it swallows them), webPush in internal/cli/web.go (joins every unsent report instead of the first, so the held ticket's fields are always in push_error), tui fetchRefs/announceMilestones (handle for a ticket, not the full id; held named). Filed ticket held: the line names restore, resolve, logbook. core/web and its UI stay untouched (checked at a09dd15c): notePush shows push_error and clears only when a push of the repository succeeds, which a held entry never allows; the write's answer is taken before the push, and loader.ts put() reads the ticket again, so the merged text appears
- [x] CLI two-clone tests in internal/cli: set/set/set as in the context, conflict then 'jaira set' then resolve --take-ours and --take-theirs then send; web test: push_error stays while held, clears only after resolve; adapt TestARejectedWriteNamesWhoWasQuicker (its 'file untouched' claim is the old behaviour)
- [x] core/release/notes/WTHAEG.md: merged on refusal; held until 'jaira resolve', also for conflicts a git merge left; body conflicts keep both sides; new outcome values in --json. gofmt own files, go vet, go test -race for core/... and internal/...

## Progress
- **2026-12-21 23:33 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send --to ...)
- **2026-12-21 23:33 · Kinan** — Two decisions are open before planning. Both concern core/refsync Flush, when a ticket push is rejected because a teammate wrote first. The definition of done allows "merge" as well as "refuse".

Question 1: What happens to a ticket write the remote rejected?
  1. Merge at once in Flush (Recommended). core/merge, the resolver the git merge driver already uses, merges the write with the teammate's version. The result goes into the file and is queued again, leased on their version. Milestones already work this way (mergeRefused). CLI, TUI and web all get it; the person does nothing in the normal case.
  2. Refuse the next write and name the teammate's fields. Nothing is merged unasked, but every rejected push stops the person, and 'jaira pull' refuses today while an unsent write exists, so it needs a new way out as well.

Question 2 (only with 1.1): What if both changed the same text field (title, goal, context, ...) or both changed the body (checklist, notes)?
  1. Hold it back (Recommended). Fields only one side changed are merged into the local file, but nothing is sent while a conflict is open. Message and web notice name the fields. The person settles them with the existing 'jaira resolve', then it goes out. The ref keeps the teammate's version until then. The body needs a small addition: core/merge does not keep the teammate's body today, only their frontmatter fields.
  2. The teammate's value wins, as with milestones. It goes out without waiting, and the local value is only named in the message, so the person has to type it in again.
  3. Send it with both values in it (merge-conflicts plus conflict-theirs-<field>). Nothing waits, but the teammate then sees an open conflict on their board, and a body conflict would still lose their body.
- **2026-12-21 23:43 · Kinan** — decision (teamlead 2026-12-22, Kinan asked for autonomous work): question 1 option 1 - merge at once in Flush with core/merge, as milestones do, because all writers get it and the normal case stops nobody. Question 2 option 1 - same field or body changed on both sides: hold it back, name the fields, settle with jaira resolve, because neither side's text may be lost silently.
- **2026-12-21 23:49 · Kinan** — teamlead 2026-12-22: merge origin/feat/web-board (a09dd15c or newer) before signoff, no acceptance page needed; the teamlead merges and deletes the branch. Branch fast-forwarded to a09dd15c before any code.
- **2026-12-21 23:50 · Kinan** — pre-process, why the plan looks like this.
Class of fault: a write leased on a ref state its file never contained. The dropped refusal is one way in. Others: Record reads the local ref after the write, so a fetch during a write moves the lease; a teammate clock running behind makes an old file look current; boards the old build already left diverged.
Held needs no flag: the content's merge-conflicts list is the state, resolve clears it. Consequence, wanted: a conflict left by a git merge is now held too, until now it was published.
Entry.base exists because of 'git pull' without 'jaira fetch': file is newer than the local ref, lease is an old commit, and merging from there reports conflicts nobody made.
CheckFresh with an entry queued: found by reading, today such a ticket is refused by set (stale) AND by pull (unsent). A hold would make that common.
Merged writes are queued, not resent in the same flush: same as milestones, per the decision.
Not text fields for core/merge (review-summary, test-verdict, ...): newer side wins as in git merges; the dropped value is named in the message (Notes). Making them conflicts would also change every git merge.
Body: two people each adding a note is a conflict, per the decision. Checked: a body survives SetScalar/Scalar unchanged (indents, trailing spaces, '---' lines); only a body of one bare newline becomes empty.
Known limits, left: jaira delete does not check freshness (a person types the handle); Logbook/Archive do not take the ticket lock, the same small window Mutate has today. Permissions: nothing new, git decides who may push.
- **2026-12-21 23:51 · Kinan** — pre-process: plan re-checked at a09dd15c (7VBM68 merged in). core/refsync, outbox, gitref, merge and webPush unchanged. A merge during the push changes the file, so a page write made on the version from before it gets 409; drafts.ts reads again and retries, no change needed. A conflict settled in the terminal leaves the page's notice up until that repository's next push from the page.
- **2026-12-22 00:15 · Kinan** — in-progress: plan followed. Kept the plan's 'file strictly newer than ref, never on it, nothing queued -> lease empty' rule: it makes a write by a tool that bypasses the recorder (or a failed Record) end held with base unknown. That is a needless hold, not a loss. TestWebAnswersWhatTheWriteLeftNotWhatCameAfter had such a writer; it now queues like real writers. Added beyond plan: Release refuses while a write is queued (else: file gone, resolve and pull both refuse). Known, left: two flushes at once can fail on git's ref lock during fetch (older behaviour), next send retries.
- **2026-12-22 00:16 · Kinan** — teamlead 2026-12-22, for the testing lane: the definition-of-done item about the TUI status line does not wait for a person. Prove it with a Go test on the rendered status line, or the real board in tmux against two clones with the pane text captured (one ticket merged, one held). Tick it only with that proof; if neither works, leave it open and say so. Testing also reruns the full go test -race ./... on the head.
- **2026-12-22 00:19 · Kinan** — critique: whole diff read once, 5 findings, each reproduced with throwaway tests (removed again). Shape is right: merge in Flush beside the milestone path, merge-conflicts as the only held state, no simpler form found.

1) BLOCKER, teammate's text lost silently. ada writes goal=X, push refused, merged with TEAM. Her file goes back to the state before the merge. Next 'jaira set' is sent; TEAM is off the remote. Three ways in, all reproduced:
   a. merged entry still queued: file and entry have the same updated-at (merge keeps the newest stamp), so CheckFresh reads it as guarded and the write inherits the entry's lease on the winner
   b. merged entry already sent: file and ref have the same stamp, the file was never on the ref, so isStale says current
   c. held ticket, ada wrote last: the write replaces the held entry without its merge-conflicts, so the hold is gone and THEIRS too
   Fix, both halves needed: (i) mergeRefusedTicket gives the result an updated-at later than both sides and not before now (max of now and newest+1s), only when the merge changed ours, so a repeated merge after a kill stays identical; result equal to theirs keeps theirs. (ii) CheckFresh: a write is queued and the file is older than it -> StaleError. Today that case falls through to isStale against the ref, passes when the teammate's stamp is older, and still inherits the lease. Tests for a, b, c, with the teammate writing BEFORE ada.
2) BLOCKER, stuck. Held ticket, file reverted or missing (branch switch, reset): set = stale, pull = unsent, resolve = no conflicts / not found. Nothing gets it out. (ii) above sends more people here, so fix together: when a write is queued and the file is missing or older than it, 'jaira pull' writes the queued content to the file (nothing is lost, it is the newest local state) and says so; then resolve works. Not for a ticket filed away here: there keep the refusal and name 'jaira restore'. Stale message and pull message must name the way that works.
3) Hand-edited conflict: resolve prints 'Edit <path> directly'. Doing so changes no entry; every flush says held, resolve says no conflicts. When the file has none and the queued write still lists some, resolve records the file (an empty Mutate is enough) and says it is released.
4) Swallowed report (DoD 8). ada review-verdict=ADA, later grace =GRACE: result equals theirs, outcome sent, Notes filled, TicketLine ''. Return a line for Sent with Notes; CLI and TUI print it, fileOnRefOnly also for other tickets. Not as web push_error: it was not 'not pushed'.
5) external: the parked value is the whole entry line, take-theirs uses SetScalar. Old code, but holding now makes resolve the normal way out and sends the broken value. SetEntry for that field, one test.

Looked at and left:
- file newer than the ref, base unknown -> held: rare, not ordinary use. 'git pull' then 'jaira set' before a fetch merges clean, because Flush fetches first and Repo.Had finds the file's bytes. A file produced by the git merge driver was byte-equal to the ref's version in the linear case. Left: hand-edited updated-at, a tool bypassing the recorder, a teammate who pushed the file by git before the ref was sent. A needless hold there is what DoD 9 accepts.
- the outbox is per working tree, so worktrees do not overwrite each other's entries.
- putOnRef records without CheckFresh, but only runs when no ref exists.
- two flushes at once failing on git's ref lock: accepted in the in-progress note.
- **2026-12-22 00:31 · Kinan** — in-progress round 2 (critique's 5 fixed). Stamps cannot tell a reverted file from a current one (same second, teammate clocks), so: outbox/past/<id> keeps digests of file states this clone moved past (Box.Remember), and a queued write is inherited only by a file that continues it (refsync detached). A merged result is stamped newer than both sides, which covers old editor buffers jaira never saw. 'pull' restores the queued write and keeps the replaced file in state/replaced/. States covered: core/refsync/ticketstates_test.go. Known limit, left: a hand edit on a sent file while a teammate with a slow clock wrote after it still leases the current ref (no queued entry, stamps cannot order them; isStale rule unchanged from before this ticket).
- **2026-12-22 00:39 · Kinan** — teamlead 2026-12-22: umbrella head is c0cb7f9b, merged in by the dispatcher before testing. The hunt closing line must name the branch head; a later umbrella merge without conflicts outside dist needs no new hunt. Commit the ticket file only with code (bash scripts/check-ticket-commits.sh origin/master HEAD); at signoff its last state stays uncommitted, the teamlead takes it along in the merge commit.
- **2026-12-22 00:44 · Kinan** — critique round 2: no finding that needs a round. All five findings of round 1 are closed, checked as a class with throwaway tests (scratch copy, removed again): the state matrix file x entry again with the teammate's stamp one hour behind and equal, each with and without outbox/past. go test core/refsync, outbox, merge, internal/cli green.

Known limit, DoD 4: accepted, and it is smaller than the round 2 note says. A slow teammate clock alone loses nothing: the ref is then older than the file, the write gets no lease, the push is refused and merged or held (hand edit and second worktree both tested). It overwrites only when both stamps are the same second AND the file was never on the ref AND the change was fetched before the write. The simple fix (no lease on any equal stamp) would hold every plain hand edit. Follow-up: J4GSJ9.

What the round added:
- outbox/past/<id>: per working tree, 500 digests (32 KB) per ticket, not removed when a ticket is filed away. Small enough. Lost, or in another worktree: the newer stamp on merged results, the ref's history and the lease rule still protect; only the equal-second case above is left.
- newer stamp on merged results: right place, needed exactly where past does not know the file.
- pull puts the queued write back: right place, keeps the replaced file. Killed second merge: nothing lost.

For the optimize lane, one line to correct: internal/cli/pull.go, the ErrUnsent case says 'to take the ref's state instead, move the file aside and pull again'. Since this ticket that puts the queued write back, not the ref's state. Drop that half sentence; the error before it already names the state.

Left, no round:
- held ticket whose file cannot be parsed (git conflict markers typed in): set, resolve and pull fail until the file is repaired or moved aside; pull then restores it.
- 'resolve --take-theirs' after only the merge-conflicts list was removed by hand: takes the file as it is, says so, and the conflict-theirs-<field> line stays in the ticket.
- **2026-12-22 00:55 · Kinan** — optimize: hint checked with a throwaway two-clone test. File moved aside + pull = queued write back; 'jaira set' after the refusal = sent, merged, both fields on the remote. 'jaira fetch' does not send queued writes, although jaira reject says so: already PPS4GF, so the new pull text says 'your next write' and not fetch. go test -race green: core/refsync, outbox, merge, gitref, internal/cli, internal/tui; vet and gofmt clean.
