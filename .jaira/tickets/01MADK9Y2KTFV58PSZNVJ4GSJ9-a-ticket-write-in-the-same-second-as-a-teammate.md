---
id: 01MADK9Y2KTFV58PSZNVJ4GSJ9
title: "A ticket write in the same second as a teammate's change can still overwrite it"
status: critique
ready: true
creator: Kinan
assignee: "Kinan"
goal: "A write whose file never contained the ref's current state is merged or refused, also when both carry the same updated-at second"
context: |-
  A teammate's field can vanish from the remote without a word, but only when three things meet.
  1. Your ticket file is sent (nothing queued) and differs from the ref in bytes the ref never carried: edited by hand, or an old copy from another worktree.
  2. A teammate changed the ticket after that, and their updated-at is exactly the same second as your file's. That needs a clock running behind by just that much.
  3. Their change was fetched here before your next 'jaira set'.
  Then CheckFresh in core/refsync/refsync.go takes the file as current, the write leases the ref as it is now, and the push replaces their text.
  One second earlier or later is safe: an older ref makes the push merge or hold, a newer ref refuses the write.
  Found in the second critique of WTHAEG, with throwaway tests (hand edit and second worktree, stamp equal).
  Ruled out: treating every unknown file with an equal stamp as 'base unknown'. A plain hand edit followed by 'jaira set' looks the same and would be held every time.
definition-of-done: "Two-clone test: hand-edited sent file, teammate's change with the same updated-at fetched, then a set: the teammate's field stays on the remote"
tags:
  - concurrency
blocked-by: []
related: []
follows: 01MADEW6A7KMXTPCCFFFWTHAEG
commits: []
created-at: 2026-12-22T00:44:29Z
updated-at: 2026-12-22T12:40:10Z
updated-by: Kinan
claimed-by: DZQ75T-702581
claimed-at: 2026-12-22T12:40:05Z
question: ""
outcome-what: "A ticket write that replaces a queued delete is leased on the state its file was built on, not on the delete's; a table test covers every pair of queued and new entry (write, delete, filing)."
outcome-why: "A restored file written after a delete could be put over a teammate's fetched change."
outcome-resolves: "DoD 6: TestNoPairOfQueuedAndNewEntryLosesTheTeammate, 270 rows, 260 pass, 10 skipped (QW6F9B, older). gofmt, go vet, go test -race ./... green."
review-summary: "round after the hunt (968fdc49): the delete itself is right, it leases the ref as last seen. One blocker: a write queued on top of that delete inherits its lease, so a file of unknown base goes over a teammate's fetched change (core/outbox/outbox.go queueKind, core/refsync/refsync.go CheckFresh). Two-condition fix in the note."
round: 5
back-from: critique
back-by: lane
back-count: 1
review-gaps: "refsync.go: refTicket and CheckFresh read and parsed a ticket at a commit each on their own, both now call ticketAt; the single look for existence and content stays. Tests: failGit uses the shared git wrapper, fm sets updated-at too and replaces three hand-written copies. Left: 'ref == nil' clearing the lease in CheckFresh matters only when a queued write is sent between check and record, a guard; the second SHA read before builtOn; gitref.batch and States have one caller each beside ReadMany but no equal elsewhere. No behaviour change; mutants for NoBase, the single read, builtOn and the merge by whole second go red."
test-verdict: "pass: at 927015b7: core/outbox, core/refsync, internal/cli -race green (full vet and race suite reported green by the dispatcher); built binary: offline hand edit of updated-by, note, delete --force, fetch removes the ref; with a teammate's write between, their change stays and 'not taken off the board' is true; e2e green at 927015b7 (Chromium 78/78, Firefox 78/78); DoD and function passes from 9c041827; edge noted: 0.6.13 write in the same second exits 3 though it landed"
hunt-verdict: "fail: bughunt done at 9c041827, 1 change blocker (a delete inherits a no-base lease and is never sent)"
---

# A ticket write in the same second as a teammate's change can still overwrite it

## Definition of Done

- [x] Two-clone test: hand-edited sent file, teammate's change with the same updated-at fetched, then a set: the teammate's field stays on the remote
  proof: core/refsync/samestamp_test.go TestAnEqualStampNeverPutsAnOldFileOverTheRef/hand-edit/*/fetched
- [x] Same test with the old file in a second worktree of the clone
  proof: core/refsync/samestamp_test.go TestAnEqualStampNeverPutsAnOldFileOverTheRef/worktree/*/fetched
- [x] A plain hand edit followed by 'jaira set' with no teammate change is still sent without being held; the only exception is the one in item 8
  proof: core/refsync/samestamp_test.go TestAHandEditOnTheCurrentStateIsSent
- [x] Every jaira write moves updated-at forward, also several in one second (by a fraction of a second, whole seconds otherwise) and behind a clock up to one hour ahead; no other time in the file gets a fraction
  proof: core/ticket/touch_test.go TestEveryWriteMovesUpdatedAtForward; core/ticket/schema.go Touch, FormatStamp
- [x] Missing or unreadable updated-at, CRLF files, a fresh clone and a second worktree need no stored state and lose no teammate's text (nostamp, ticketstates and ticketmerge tests stay green unchanged)
  proof: nostamp, ticketstates, ticketmerge tests green unchanged under go test -race ./...; no stored state added
- [x] Acceptance rule: holding or refusing a write that was fine is better than putting a file over a ref state it was not built on
  proof: core/refsync/refsync.go builtOn: oldest matching state, no match leases no ref
- [x] After a burst of writes in one second a teammate with a correct clock writes the same field a moment later, once on the fetched state and once on an unfetched one: their write is neither dropped nor taken for the older one; shown by a test
  proof: core/refsync/samestamp_test.go TestAWriteAfterABurstIsNotTakenForTheOlderOne (fetched and unfetched, same and next second); core/merge/merge.go theirsIsNewer
- [x] On a history written by jaira 0.6.13 a plain hand edit without a teammate change is sent, except an edit of the same prose field that differs between two states 0.6.13 wrote in one second: that is held with a message naming 'jaira resolve'; a test for the sent case and one for the exception
  proof: core/refsync/samestamp_test.go TestAHandEditOnASharedStampHistoryIsSent, TestAHandEditOfTheDifferingProseOnASharedStampHistoryIsHeld
- [x] No reader of updated-at compares stamps as text or fails on a fraction: Go, core/web/ui, cockpit mod, role scripts; a test for the order of 09:55:47Z and 09:55:47.001Z. Only the merge ignores the fraction on purpose when it asks which of two copies is newer
  proof: core/ticket/touch_test.go TestAStampWithAFractionIsLaterThanTheWholeSecond; UI and cockpit use Date.parse, collect.py takes the date prefix
- [x] Mixed builds: this build writes a fraction, 0.6.13 writes the same ticket a second or more later, then this build again: nothing is dropped; shown by a test
  proof: core/refsync/samestamp_test.go TestAWriteAfterAnOlderBuildDropsNothing; run by hand with installed jaira 0.6.13
- [ ] Which lease a queued entry takes over from the one it replaces is one rule, stated in one comment, and a table test covers every pair of queued and new entry (write, delete, move off the board; same and different updated-by; same second and later): no row loses a teammate's text

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Failing test first, core/refsync/samestamp_test.go TestAnEqualStampNeverPutsAnOldFileOverTheRef: table hand edit / second worktree (worktreeOf, needs one git commit first) / unsent copy from another worktree, times teammate's updated-by same or 'grace', times fetched or not; the teammate's write goes through onRef with the stamp unchanged. Expect TEAM on the remote, own edit there too unless held. Today the fetched rows report 'sent' and TEAM is gone. Leave out the row unsent copy + same updated-by (known limit, see note).
- [x] Failing test, core/ticket (beside the Mutate tests) TestEveryWriteMovesUpdatedAtForward: three Mutates in one second have three rising stamps; a last stamp up to one hour ahead gives last+1s; more than one hour ahead, missing or unreadable gives now. Fails today: the three stamps are equal.
- [x] Guard tests in samestamp_test.go, green today and to stay green: plain hand edit, and a hand edit of a field that two sent writes set in the same second, are sent unmerged and unheld, fetched or not. The second one is held as soon as the lookup exists without the Touch change.
- [x] core/ticket/schema.go Touch: whole seconds; where now is not after the stamp the document holds and that is less than one hour ahead, write that stamp plus one second. All stamping writers pass through it (Mutate, Pull, Release, Reject). Leave the merge's own stamp in ticketmerge.go alone.
- [x] core/gitref/gitref.go: States(id, sha), all states behind one commit, oldest first (rev-list, then one cat-file --batch); share the batch parser with ReadMany instead of copying it.
- [x] core/refsync/refsync.go: builtOn(t, sha), the oldest state with the file's updated-at AND updated-by; '' for no stamp, no match or an error. CheckFresh leases it for a file that is not the ref's bytes and has nothing queued, in place of the equal-stamp condition; rewrite the CheckFresh comment to the new rule.
- [x] Write core/release/notes/J4GSJ9.md, each one line: '- Expect a hand edit made on a ticket a teammate changed in the same second to be merged with their change or held, never put over it.' and '- Expect updated-at to run a few seconds ahead of the clock after several writes in one second: every write now moves it forward by at least one second.'
- [x] go vet and go test ./... in the container, gofmt on the changed files, then commit 1: fix(J4GSJ9): code, tests, note and this ticket file

## Progress
- **2026-12-22 03:10 · Kinan** — From WTHAEG (teamlead decision 2026-12-22: stays a ticket of its own). The bug hunter of WTHAEG rated this a blocker at b5ddfd56: silent data loss, core/refsync/refsync.go CheckFresh leases the current ref for a file with the ref's exact stamp. Reproduced by them: hand edit in ada's file, grace writes context=TEAM in the same second, ada fetches, ada sets external=ADA: reported sent, TEAM gone from the remote. Without the fetch the same case merges correctly.
Why holding every such file is no option: a plain hand edit keeps the old updated-at, so it also has the ref's stamp and other bytes. Ticket files must stay hand-editable.
What a fix has to tell apart, both with equal stamps and bytes that differ from the ref:
1. file = the current ref plus a hand edit -> send, nothing held
2. file = an older ref state plus a hand edit, and the ref has moved since -> merge or refuse
Neither stamp nor bytes can say which. It needs to know which ref state the file was last in step with. Idea, not checked: remember that ref commit per ticket when jaira writes, pulls or sends the file, and lease that one instead of the current ref.
- **2026-12-22 09:26 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50. One worktree (feat/j4gsj9, base origin/feat/web-board 6517b0ef) carries J4GSJ9, R9D7JR, PPS4GF, MKQ650 in this order; at least one commit per ticket. Workers are subagents of the dispatcher.
- **2026-12-22 09:48 · Kinan** — Plan reasoning (pre-process). One rule for J4GSJ9 and R9D7JR: a stamp names one ref state, and a file is judged against the one ref commit that was read.
1. Every jaira write moves updated-at forward by at least a second. A hand edit keeps updated-at and updated-by, so these two say which ref state it was built on.
2. A file that is not the ref's bytes leases the OLDEST ref state with its stamp and updated-by; none means no lease. The push is then refused and merged from the right base. Oldest, because older jaira builds left several states with one stamp.
Why not the remembered ref commit per ticket (the idea above): a second worktree's files come from git checkout, so it has no record exactly there; a checkout or reset that puts an older file back makes the record wrong; it adds a write that can be lost in a crash. The rule here needs no new file, field or state.
Why a limit of one hour: a clock or typo far in the future (2999) would otherwise stay on the ticket forever. Beyond it the write takes the real time, as today.
Checked with a prototype in a scratch copy, not in this branch: all existing core and internal tests stay green; hand edit and second worktree merge clean.
KNOWN LIMIT: a file copied from another worktree while that write is still unsent, and a write by the SAME person (or both without updated-by) with the very same stamp from a third place: still overwrites. Nothing in the file tells the two apart. By a different person it is held.
- **2026-12-22 09:49 · Kinan** — Decision (dispatcher): updated-at may run some seconds ahead of the clock after a burst of writes; it is no new field and the release note says so. The known limit (copy of another worktree's unsent write, same updated-by, same second) is accepted for this ticket. No stored state.
- **2026-12-22 09:49 · Kinan** — Teamlead accepted the plan and the known limit. FOR SIGNOFF, known limit: if a file is a copy of another worktree's UNSENT write, and the same person (or nobody, no updated-by) wrote the ref from a third place in the very same second, that write is still overwritten; nothing in the file tells the two apart. By a different person it is held.
- **2026-12-22 09:55 · Kinan** — STOPPED before commit 1; code and tests are uncommitted in this worktree (schema.go, gitref.go, refsync.go, samestamp_test.go, touch_test.go). Planned tests green; the two new proofs fail (core/refsync/samestamp_test.go).
A) TestAWriteAfterABurst.../unfetched: ada's 10 writes push updated-at about 9s ahead; grace writes assignee later, unfetched; the merge takes ada's value as newer, grace's is dropped with only a note. Caused by the new Touch.
B) TestAHandEditOnASharedStampHistory/changed-field: two states with one stamp differ in goal only, hand edit of goal on the newest: held. Such a file is byte-identical to the same edit on the older state, so no stateless rule can send it without breaking DoD 6.
Options: 1 (recommended) A: Touch writes milliseconds and bumps by 1ms instead of 1s (prototype: A green, all other refsync tests green, reverted; merge.go and ticketmerge.go FormatTime would still drop the fraction, to be handled). B: accept one hold for a prose field on a 0.6.13 history and reword DoD 8. 2: keep whole seconds and accept A as a second known limit.
- **2026-12-22 09:56 · Kinan** — J4GSJ9: both proofs you asked for fail with the accepted plan. Two decisions; nothing is committed, R9D7JR waits behind this one.

DECISION 1: how updated-at moves forward when one second sees several writes.
Whole seconds run ahead of the clock: after 10 quick writes by Ada, Grace's later unfetched change of the same field (assignee) is taken for the older one and dropped, with a note. The old code does not do that.
1. (Recommended) Add a fraction only when it is needed: the first write in a second stays 09:55:47Z, the next is 09:55:47.001Z. Stamps never run ahead by a noticeable amount and files look as today outside bursts. A person can see the fraction in a ticket file after a burst. Checked: installed 0.6.13 reads such a stamp and writes whole seconds again.
2. Always write milliseconds. Same safety, but every ticket file changes its look at its next write.
3. Keep whole seconds running ahead and accept the dropped field as a second known limit.
4. Do not touch updated-at. Then a hand edit of a field that two of your own writes changed in the same second is held, also in the future, and R9D7JR needs its own answer for a restored state.

DECISION 2: histories written by 0.6.13, two ref states with the same stamp and person.
A plain hand edit is sent, except in one case: it edits the very prose field (goal, context) that differs between those two states. That one is held and needs 'jaira resolve'. The file is byte for byte the same as an edit made on the older state, so nothing in it can tell the two apart.
1. (Recommended) Accept that hold, reword the definition-of-done item, and name it at signoff. New writes get distinct stamps, so it ends with the first write by the new build.
2. Remember per worktree, inside the git directory, which ref commit a file was last in step with. Covers most of these cases, but a second worktree has no record, and a checkout can make the record wrong; more code on the write path.

Please answer with two numbers.
- **2026-12-22 09:56 · Kinan** — TEAMLEAD DECISIONS 2026-12-22.
1. updated-at keeps whole seconds and gets a fraction only when needed: 09:55:47Z, then 09:55:47.001Z, .002Z. Reason: whole seconds running ahead made a teammate's later unfetched change of the same field look older and it was dropped; a fraction does not run ahead noticeably. 0.6.13 reads it (checked on a scratch board) and writes whole seconds again. Conditions: (a) no reader of updated-at (Go, core/web/ui, cockpit mod, role scripts in Python, jq, shell) compares stamps as text or parses whole seconds only; '09:55:47.001Z' sorts before '09:55:47Z'. (b) mixed test with 0.6.13. (c) only updated-at gets a fraction. (d) release note says it.
2. The one hold on a 0.6.13 history is accepted. Reason: the file is byte for byte what the same edit on the older state would give, so nothing in it tells the two apart; it ends with the first write by the new build.
FOR SIGNOFF: name this hold beside the known limit of the unsent copy.
- **2026-12-22 10:05 · Kinan** — STOPPED before commit 1, decided rule implemented, uncommitted. One row fails: TestAWriteAfterABurst.../unfetched/same-second. Grace's stamp comes from her older file, so it lands below Ada's .00N in the same second, and merge.go takes Ada's assignee as newer (0.6.13 behaviour: tie, ours wins). Candidate fix, tried and reverted: core/merge/merge.go theirsIsNewer := theirTime.Truncate(time.Second).After(ourTime.Truncate(time.Second)) -- then refsync, ticket, merge, edit, web, internal/... all green. It compares recency by whole second, which DoD item 9 words against. Manual mixed run with installed 0.6.13 done on a scratch board: fraction, 0.6.13 whole second, fraction again, nothing dropped.
- **2026-12-22 10:05 · Kinan** — Decision (dispatcher, follows from item 7 and today's behaviour): the merge compares which side is newer by whole second, a tie goes to the sender as in 0.6.13. Reason: the fraction counts writes on one copy, it is no clock time, so between two copies it says nothing about who wrote later. The stamp the merge writes keeps the fraction. Item 9 names this one exception.
- **2026-12-22 11:03 · Kinan** — critique round 1 of 0f328a2e (read at 905f405e). The design stands: oldest state with the same updated-at and updated-by, a fraction only when needed, merge by whole second. No blocker, no case found that loses text beyond the accepted known limit. Three edges to repair:
1. core/release/notes/J4GSJ9.md:3 names only 'a goal or context'. The body is held too: two notes 0.6.13 wrote in one second, then a hand edit of the body, gives 'held: body changed on both sides' (run). Write 'a goal, a context or the body'.
2. Two places that must keep the fraction have no test; with FormatTime put back, the web, show and list tests stay green: internal/cli/web_board.go:278 (page fingerprint: a second write in one second would not refresh the page) and internal/cli/tickets.go nonZero (updated_at in --json). One assertion each.
3. Comments that are no longer true: core/refsync/refsync.go isStale 'the stamp has second resolution'; core/web/ui/src/features/move-ticket/model/moves.ts:68 'updated_at has whole seconds'.
Not for this ticket: an empty lease puts a ticket deleted on the remote back. Older than this branch, filed as QW6F9B. This branch widens it to a file whose updated-by alone differs, and to a history that cannot be read.
Checked, let stand: the new history lookup runs only for a write to a hand-edited file (2 more git processes); 'jaira list' and 'next' run 30 git processes before and after, 31 tickets, 10 hand-edited. Mutants killed: newest instead of oldest, no updated-by check, no match leasing the current ref, merge comparing the fraction, both merge stamps, Touch not moving forward.
- **2026-12-22 11:04 · Kinan** — Dispatcher, for this round, beside the critique's findings: QW6F9B says J4GSJ9 made one old defect wider. On 6517b0ef a write was refused when only updated-by differs, or when reading the ref's history fails; since 0f328a2e it queues an empty lease and can put a ticket deleted on the remote back. A regression of this branch is fixed on this branch: both cases must again end in 'not sent' (merge or hold while the ref exists), with a test that fails on 0f328a2e. The older part (updated-at itself changed or removed) stays in QW6F9B unless the very same line settles it; then say so on QW6F9B.
- **2026-12-22 11:22 · Kinan** — Round 2: an unknown base on an existing ref is now the lease gitref.NoBase (refused without a push; merged while the ref exists, 'gone' once removed, also for a delete that inherits it). This one line also covers QW6F9B's changed and removed updated-at (core/refsync/goneref_test.go). An older binary reading a queued no-base entry fails to send it and keeps it queued. dist rebuilt from source in a scratch copy: unchanged.
- **2026-12-22 11:28 · Kinan** — critique round 2 of 663c4423 (read at 0d825d58).
BLOCKER, new with this commit, breaks definition of done 6 ('better held than put over a ref state it was not built on'): core/refsync/refsync.go CheckFresh. 'exists' comes from y.Repo.SHA, the content and sha from y.refTicket after it. When a fetch brings the ticket's ref in between, exists is false and sha is the ref as it is now, so builtOn is skipped and the write leases the current ref.
Run: the clone has the ticket file with a hand edit and no ref yet (a clone before its first fetch). A teammate changed the context in the same second. 'set goal' has asked for the ref, the background fetch brings it, the write goes on: 'sent', and the teammate's context is gone from the remote. 5 of 5 on 0d825d58. On 2f7672f0 the same case is refused and merged, because the condition there was sha != "".
Smallest fix, tried: after refTicket, exists = exists || sha != "". The case is green with it, and so are the other tests of core/refsync and core/gitref. Add the case as a test; the probe is TestProbeRefArrivesBetweenReads in ~/.cache/jaira-go/crit.x8sd/r2/core/refsync/zz_probe_test.go (hold the first git call that names the ref, fetch, release).
Holds: other updated-by, unreadable history, unreadable ref, changed and removed updated-at each end in 'was not sent: the ticket was taken off the board; your file is unchanged' (red on 2f7672f0). A ticket that never had a ref is still sent, also with a hand edit. Three plain hand edits in a row go out without a merge. NoBase itself never reaches a push. Archiving such a ticket: held while the ref exists, not sent once it is removed. Both fraction assertions are red with FormatTime put back.
- **2026-12-22 11:32 · Kinan** — Round 3: CheckFresh takes existence and content from one rev-parse (ReadAt of that commit), so a fetch in between can only lead to a refused push; the second, later look for builtOn stays. TestARefArrivingDuringAWriteIsNotOverwritten red on 0d825d58.
- **2026-12-22 11:42 · Kinan** — critique round 3 of abdde155 (read at aded576a): no findings, the blocker is closed for the whole write and not only at the one spot. Test: each git call of one write to a hand-edited file was held in turn, and meanwhile the ref arrived, moved in the same second, moved a second later, had the waiting write sent, had it sent and a teammate's change on top, or was removed. 57 cases: the teammate's text is always on the remote, the own text too unless it is held or refused as stale, a removed ref never comes back. The same sweep on 0d825d58 is red at exactly one place, the known one.
Other places that ask for the ref twice, let stand: Record reads the commit before the content, so a move in between leaves an older lease and a refused push, never an overwrite; the merge of a refused write takes content and lease from one read; the view that merges file and ref reads the parent separately, which only affects what is shown. The probe is ~/.cache/jaira-go/crit.x8sd/r3/core/refsync/zz_sweep_test.go.
- **2026-12-22 11:57 · Kinan** — bughunt: change: blocker: core/gitref/gitref.go:581 (with core/outbox/outbox.go:231 and core/refsync/refsync.go:228) - class: a delete inherits the queued write's 'no-base' lease, which never matches and has no merge path, so it can never be sent; example: offline, a ticket file whose stamp matches no state of its ref (updated-by edited by hand, or a file from a teammate's unpushed state), then 'jaira note', then 'jaira delete <id> --force' (exit 0, 'is gone'); back online the send says 'was not taken off the board: someone else wrote it first' although nobody wrote it, drops the entry, and the ticket is back on every board without the offline note. Confirmed by running the CLI in a scratch clone with an unreachable remote URL, then 'jaira fetch'. The same steps on the build before 0f328a2e delete the ref. Without the hand edit the delete works on both.
- **2026-12-22 11:57 · Kinan** — hunt report: 1 finding, 1 change (blocker), as a note on J4GSJ9; one joint hunt with R9D7JR, PPS4GF, MKQ650 | read whole: core/refsync/refsync.go and ticketmerge.go, core/gitref/gitref.go, core/merge/merge.go, core/edit/set.go and file.go, core/ticket/trim.go, internal/cli/fetch.go, refs.go and web_board.go, moves.ts; in part: core/ticket/store.go (write, lock, off-board and lookup paths), schema.go and internal/cli/tickets.go (changed hunks only), core/outbox/outbox.go and core/refsync/schedule.go (callees) | not read: test files of the change, README.md and docs/COMMANDS.md beyond the PPS4GF hunks, core/refsync/epic.go; no race run under parallel load; concurrency, error paths, input, permissions checked for what was read
- **2026-12-22 11:57 · Kinan** — bughunt: done at 9c041827 - 1 finding (1 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/refsync/refsync.go core/refsync/ticketmerge.go core/gitref/gitref.go core/merge/merge.go core/edit/set.go internal/cli/web_board.go core/web/ui/src/features/move-ticket/model/moves.ts core/release/notes/J4GSJ9.md
- **2026-12-22 12:01 · Kinan** — FOR SIGNOFF: after an edit jaira cannot place in the ticket's history (e.g. updated-by changed by hand) with an unsent note, a following archive, logbook or reject is held with 'body changed on both sides' although nobody else wrote; 'jaira resolve' settles it, nothing is lost.
- **2026-12-22 12:06 · Kinan** — testing: note: edge (from this change, outside DoD 10's 'a second or more later'): jaira 0.6.13 'set' in the same second as a write of this build exits 3 'older than its ref' although its text IS on the ref and in its file; a second later exit 0, old-after-old exit 0. Nothing lost. Reproduce: new build 'set goal', old build 'pull' then 'set context' in that second.
- **2026-12-22 12:06 · Kinan** — testing: note: older behaviour, not a finding of this change: after the stale refusal (exit 3) of a hand-edited file, the suggested 'jaira pull' replaces the file and drops the unsent hand edit.
- **2026-12-22 12:14 · Kinan** — Repair after the hunt: 968fdc49 lets a delete keep its own lease instead of an unknown base; tests in core/refsync/nobase_test.go. Never shipped, so no release note line. The tester's 'note' and 'delete' race (delete stays queued) fails the same way on 6517b0ef: filed as E041AR, not fixed here. Gates on 927015b7: gofmt clean, vet ok, 42 packages -race.
- **2026-12-22 12:16 · Kinan** — bughunt: change: core/refsync/ticketmerge.go mergeBase (with refsync.go CheckFresh, gitref.NoBase) - class: a write with an unknown base is merged from an empty base, so it is held on differing text although nobody else wrote; example: edit updated-by by hand on a pulled ticket, 'jaira note', the send says 'held, not sent: body changed on both sides' and waits for 'jaira resolve'; the same after 'jaira archive' offline, with the ticket already filed away. Not a blocker: nothing is lost or overwritten and resolve settles it, it reads as the designed refusal. Confirmed by running the CLI in a scratch clone at 927015b7.
- **2026-12-22 12:16 · Kinan** — bughunt: pre-existing: core/refsync/refsync.go:222 (RecordDelete) - class: a delete of a ticket with no local ref returns without touching its queued write, so the next send creates the deleted ticket; example: offline 'jaira create', 'jaira delete <id> --force' (exit 0), back online the next writing command or 'jaira fetch' puts it on the remote and it shows as a card again; same on the build before 0f328a2e; ran: the CLI in a scratch clone.
- **2026-12-22 12:16 · Kinan** — hunt report: blocker from 9c041827 is gone (offline delete after a hand edit deletes the ref, also after two queued writes; a teammate's later write still refuses the delete and keeps theirs); 1 new change edge and 1 pre-existing, as notes on J4GSJ9 | diff 9c041827..927015b7, core/outbox/outbox.go and core/ticket/store.go now read whole | not read: core/refsync/nobase_test.go and other tests; no test suite, no parallel load
- **2026-12-22 12:16 · Kinan** — bughunt: done at 927015b7 - 2 findings (1 change, 1 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/refsync/refsync.go core/refsync/ticketmerge.go core/gitref/gitref.go core/merge/merge.go core/edit/set.go internal/cli/web_board.go core/web/ui/src/features/move-ticket/model/moves.ts core/release/notes/J4GSJ9.md core/outbox/outbox.go core/ticket/store.go
- **2026-12-22 12:16 · Kinan** — Decision (dispatcher) on the hunt's change edge at 927015b7: accepted, no send-back. Editing updated-by by hand makes the file match no state of the ref; 6517b0ef refused such a write, now it is held and 'jaira resolve' settles it. Nothing is lost, and item 6 says holding is better than putting a file over a state it was not built on. FOR SIGNOFF: the message says 'changed on both sides' although nobody else wrote.
- **2026-12-22 12:23 · Kinan** — critique of 968fdc49 (read at 927015b7).
BLOCKER, breaks definition of done 6: a write after a queued delete is leased on the delete's state, not on the state the file was built on. The teammate's fetched text is gone from the remote, nothing is held.
Run: hand edit with another updated-by, a note (unknown base), a teammate's change of the context in the same second is fetched, 'delete', the file comes back (git checkout), a set, send. On 6517b0ef and 9c041827 the text survives; since 968fdc49 it is lost, because the unknown base no longer travels through the delete.
Without the note first the same loss is older: red on 6517b0ef, 9c041827 and 927015b7. It is this ticket's own fault class, and one fix closes both.
Causes: core/refsync/refsync.go CheckFresh skips builtOn when anything is queued, a delete too; core/outbox/outbox.go queueKind gives a write the lease of the delete it replaces.
Smallest fix, tried: (1) in CheckFresh, !(queued && e.Op == outbox.OpWrite) in place of !queued; (2) in queueKind, a ticket write that replaces a delete keeps its own lease. All 12 cases green with it, also the 57-case sweep and all of core/refsync, core/outbox and core/edit. Test to take over: TestZZWriteAfterDelete in ~/.cache/jaira-go/crit.x8sd/zz3_test.go; two rows are enough, same second with and without the note first.
Holds: the delete never removes a change this clone has not fetched (refused, 'someone else wrote it first', dropped, the ticket stays). A change already fetched goes with it, as with any delete that has nothing queued. The waiting note goes with the deleted ticket, as with any delete after a note. A delete after a merge leases the merged state. A flush already under way with the old note leaves the newer delete alone.
For optimize: in core/refsync/nobase_test.go the three 'unchanged' rows of TestFilingAfterAWriteOfUnknownBaseKeepsTheTeammate assert nothing about the outcome, and the whole test is green without 968fdc49. Drop those rows, or assert 'held'.
E041AR is older: two overlapping Box.Flush calls leave the delete queued on 6517b0ef as well.
- **2026-12-22 12:24 · Kinan** — J4GSJ9: critique has sent it back for the third time in all (not in a row: round 3 passed). My stop rule says I ask before another round. Nothing else is open: R9D7JR, PPS4GF and MKQ650 wait for the review, and testing, hunt and browser tests are green at 927015b7.

Finding, verbatim: "a write queued after that delete can now overwrite a teammate's change": a file hand-edited with another updated-by, then a note; a teammate's change of the same second is fetched; the ticket is deleted and its file comes back by git checkout; then set and send: the teammate's text is gone from the remote. New since 968fdc49; without the note the same loss is there on 6517b0ef too.

Which kind of loop: it converges. The findings get rarer in use and smaller (one line, one line, two conditions), but each came from the repair before it, all at one spot: which lease a queued entry takes over from the one it replaces.

Yes or no:
1. (Recommended) Yes, one more round: two conditions (CheckFresh treats a queued delete as 'no write waiting'; a ticket write that replaces a delete keeps its own lease). Already tried: 12 variants, the 57-case sweep, core/refsync, core/outbox and core/edit green. With it a table test over every pair of queued entry and new entry, so the spot is closed as a whole. If critique finds something there again, I stop for good.
2. No: accept it as a known limit, note it for signoff, go on to the review.
- **2026-12-22 12:24 · Kinan** — TEAMLEAD DECISION 2026-12-22: one more repair round, yes. It is a loss of a teammate's text that this branch introduced and the repair is tried. Part of the round: a table test over every pair of queued entry and new entry (write, delete, move off the board; same and different updated-by; same second and later), and one comment at that spot stating which lease wins. Critique reads the table for missing rows. If it then finds another loss there that this branch introduced: stop, ask the teamlead with the option to take the last repair out; a loss already on 6517b0ef becomes a follow-up.
- **2026-12-22 12:40 · Kinan** — Repair of the critique blocker: a ticket write over a queued delete keeps its own lease (outbox.queueKind, rule in the comment there), and CheckFresh runs builtOn unless a write is queued. One change to the tried fix: not when that lease is empty, else a ref removed after the delete was queued came back (8 table rows). Table: core/refsync/nobase_test.go TestNoPairOfQueuedAndNewEntryLosesTheTeammate, 270 rows, 10 skipped: ref removed and fetched before anything was queued, red on 6517b0ef too, the open question of QW6F9B.
