---
id: 01MADG762HBTK7ZHRQTBPPS4GF
title: "jaira fetch does not send queued writes, although a refusal says it does"
status: done
ready: true
creator: Kinan
assignee: "Kinan"
goal: A person told to send a waiting write has a command that sends it
context: |-
  'jaira fetch' only reads refs; it never sends what waits in the outbox.
  The refusal of 'jaira reject' for a ticket on its ref says the opposite: "send it first ('jaira fetch' sends what is queued)" (core/refsync/refsync.go, Syncer.Reject). Following it changes nothing.
  Cause: internal/cli/fetch.go calls refs.Incoming(), which does not call Flush. flushRefs (internal/cli/refs.go) runs only after a command that itself wrote something.
  So a write queued offline, or merged after a refusal, waits until the next jaira command that writes, or the board's timer.
  Found by reading the code while planning WTHAEG, not by running it.
  Open point: 'jaira fetch' also runs detached in the background, where nobody reads its messages. A send from there must not hide a merge or a held ticket.
definition-of-done: "A typed 'jaira fetch' sends what is queued and reports it like any other command, shown by a test with a write queued offline"
tags:
  - cli
  - concurrency
blocked-by: []
related: []
follows: 01MADEW6A7KMXTPCCFFFWTHAEG
commits:
  - 0c5e89cd8b7db26745992062bc58d427d60523b6
  - b8daf92e9e737d71205c923855dc03ea37bb8be4
  - 927015b75e54960e35013afaa26b1f9df60b2900
  - 265ff93605dc5cf5dee7a0fca406c57645bbc93d
  - adf71c7e9098de64f88d1c42b3b7228cf1d97b85
created-at: 2026-12-21T23:50:33Z
updated-at: 2026-12-22T16:34:41Z
updated-by: Kinan
claimed-by: DZQ75T-858943
claimed-at: 2026-12-22T14:59:04Z
outcome-what: "A typed 'jaira fetch' now sends what waits (Syncer.SendWaiting, one flush after the command), reports merged and held tickets, and says on stderr when the remote was not reached; texts that tell a person to send name 'jaira fetch'."
outcome-why: "fetch never flushed because flushRefs only runs when the process queued something, although the reject refusal told people to run it."
outcome-resolves: "DoD 1-6: tests in internal/cli/fetchsend_test.go, red before (queued note not sent, reject refused again, no lines), green after; background fetch unchanged; exit code unchanged. Checked: concurrency (same single flush as any writing command), error paths (flush error returns before the unreached line; offline covered), input (milestone entries count in N, as webPush), permissions (none new). gofmt, go vet, go test -race ./... green."
review-summary: "A 'jaira fetch' typed by a person now also sends what is waiting, in the one send that follows every command, so a merged or held ticket is reported once and in the usual words. If the remote cannot be reached while something waits, it says so on stderr with the number of waiting changes; the exit code stays 0. The automatic background fetch still sends no ticket and says nothing. The texts that tell a person to send something now name 'jaira fetch'. Run by me with the built program: offline note, typed fetch, background fetch, back online."
review-gaps: |-
  note: limit: the background fetch never sends a ticket. A change made offline goes out with your next writing command, a typed jaira fetch, or an open board
  note: limit: while any ticket or epic waits, or a ticket is held, the background fetch also keeps back milestones it would otherwise send. The help says so; a typed fetch sends them
  note: limit: offline, jaira fetch exits 0 and prints "no tickets on refs yet" on a clone without refs, beside the new line that the remote was not reached. A script has to read stderr
test-verdict: "pass: at 49807f82: gofmt, vet, go test -race ./... (two groups), npm test 477/477, build leaves dist unchanged, e2e Chromium 123/123 and Firefox 123/123, commit check red on 6e724f62 only; built binary: offline note queued, typed fetch reports not reached, background sends nothing, typed fetch sends, merged and held reported, reject refusal names 'jaira fetch'; missing remote exit 1"
hunt-verdict: "pass: bughunt done at 49807f82, 0 change blockers open; older findings filed (A5N81Q, BP933M, E041AR, K5M5X2, QW6F9B, XB6RBA, YWVG42), accepted edges named in the notes for signoff"
review-verdict: "accept: all six definition-of-done items are met; sending, silence of the background fetch and the offline line seen in my own run"
review-round: 1
review-verdict-gaps: |-
  note: limit: the background fetch never sends a ticket. A change made offline goes out with your next writing command, a typed jaira fetch, or an open board
  note: limit: while any ticket or epic waits, or a ticket is held, the background fetch also keeps back milestones it would otherwise send. The help says so; a typed fetch sends them
  note: limit: offline, jaira fetch exits 0 and prints "no tickets on refs yet" on a clone without refs, beside the new line that the remote was not reached. A script has to read stderr
review-check: |-
  1. Turn the network off. Run: jaira note <id> "offline test" on a throwaway ticket.
  2. Run: jaira fetch. You see "the remote was not reached; 1 change(s) wait to be sent" (more if more was waiting).
  3. Turn the network on. Run: jaira fetch. No such line now.
  4. In a second clone run jaira fetch and jaira show <id>: the note is there.
---

# jaira fetch does not send queued writes, although a refusal says it does

## Definition of Done

- [x] A typed 'jaira fetch' sends what is queued and reports it like any other command, shown by a test with a write queued offline
  proof: internal/cli/fetch.go SendWaiting call; TestTypedFetchSendsWhatWaits
- [x] The refusal text in Syncer.Reject names a command that really sends
  proof: core/refsync Syncer.Reject text now true; TestRejectRefusalNamesACommandThatSends
- [x] The background fetch ('--send-milestones-only', spawned after a command and by 'jaira web') still sends no ticket write: the write stays queued and unreported, and the next typed fetch sends and reports it; shown by a test
  proof: TestBackgroundFetchSendsNoTicket (internal/cli/fetchsend_test.go)
- [x] A typed fetch reports a merged and a held ticket on stderr in the words every other command uses (Report.TicketLine), once per run; shown by a test
  proof: TestTypedFetchReportsAMergeAndAHeldTicket (internal/cli/fetchsend_test.go)
- [x] Every text that tells a person to send a waiting write names a command that sends it: Syncer.Reject, Syncer.Release, the unsent and epic lines in internal/cli/refs.go, README.md, docs/COMMANDS.md and the help of 'jaira fetch'
  proof: refsync.go Release, refs.go unsent/epic lines, README.md, docs/COMMANDS.md, fetch help; Reject unchanged and true
- [x] A typed fetch that cannot reach the remote while a write waits says on stderr that the remote was not reached and how many changes wait; shown by a test
  proof: internal/cli/refs.go flushRefs; TestTypedFetchSaysTheRemoteWasNotReached

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Failing test, new file internal/cli/fetchsend_test.go, TestTypedFetchSendsWhatWaits: cloneWithRemotes, pull a ticket, 'note' inside offline(), then runAndSend(fetch). Expect: outbox empty and remoteTicket holds the note. Red today: flushRefs returns early because this process queued nothing (refs.Dirty() is false), so the note stays queued
- [x] Failing test, same file, TestRejectRefusalNamesACommandThatSends: a pulled ticket with an unsent note and its file removed; 'reject' is refused and names 'jaira fetch'; run that; the same reject then succeeds. Red today: the second reject is refused with the same words
- [x] Failing test, same file, TestTypedFetchReportsAMergeAndAHeldTicket: a second clone writes the ref first, once another field, once the same field; the typed fetch prints TicketLine for each on stderr, each once. Red today: nothing is sent and nothing printed
- [x] Guard test, same file, TestBackgroundFetchSendsNoTicket: the args of refsync.FetchTask against the same waiting note; the ref is unchanged, the entry still queued, stderr empty. Green today and has to stay green: it pins the decision that only a typed fetch sends
- [x] core/refsync/refsync.go, beside Dirty: a one-line method SendWaiting that sets y.dirty, so the one flush after the command runs. Not a direct Flush inside fetch: together with afterCommand that would flush twice and report a held ticket twice
- [x] internal/cli/fetch.go: after refs.Incoming() succeeded, call refs.SendWaiting() unless g.milestonesOnly. flushRefs, SpawnFetch, FetchTask and web.go fetchInChild stay as they are: both background callers already pass --send-milestones-only
- [x] Texts: say in the 'jaira fetch' help, docs/COMMANDS.md (fetch row) and README.md (offline writing) that a typed fetch sends and the background one does not; refs.go 'goes out with your next command' (ticket and epic) becomes 'goes out with the next command that writes, or with jaira fetch'; Release's 'send or resolve it first' names 'jaira fetch'; Reject's text stays, it is true now
- [x] core/release/notes/PPS4GF.md, one line starting '- ': run 'jaira fetch' to send a write that is still waiting; what was merged or held is reported on stderr; the automatic background fetch still sends no ticket
- [x] gofmt the changed files, go vet, tests of internal/cli and core/refsync, then one commit 'fix(PPS4GF): ...' with code, note and ticket file

## Progress
- **2026-12-22 09:27 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50. One worktree (feat/j4gsj9, base origin/feat/web-board 6517b0ef) carries J4GSJ9, R9D7JR, PPS4GF, MKQ650 in this order; at least one commit per ticket. Workers are subagents of the dispatcher.
- **2026-12-22 09:40 · Kinan** — Planning. How a background fetch is told from a typed one: the hidden flag --send-milestones-only (g.milestonesOnly). core/refsync/schedule.go FetchTask and internal/cli/web.go fetchInChild both pass it, nothing else in the repository spawns 'jaira fetch'. So no new flag is needed. The board (internal/tui/refs.go) and the web timer call Flush themselves and are not touched.
Checked in a scratch copy of 6517b0ef: a note written offline is still queued after a typed fetch, and the reject that names 'jaira fetch' is refused again after it. With SendWaiting both work.
Order matters: the mark comes after Incoming succeeded. With a remote git cannot open, fetch fails with that error anyway and a second attempt would only repeat it.
Found, not decided: with the remote unreachable (connection refused) 'jaira fetch' prints 'no tickets on refs yet' and exits 0, and Flush says nothing. The write stays queued, but nobody is told. Reported to the teamlead.
- **2026-12-22 09:42 · Kinan** — Decision (dispatcher, follows from the goal): a typed 'jaira fetch' that did not reach the remote while writes wait says so with one line on stderr, in the wording webPush already uses ('the remote was not reached; N change(s) wait to be sent'). The background fetch stays silent. Exit code unchanged.
- **2026-12-22 10:36 · Kinan** — Added to the plan for DoD 6: Syncer.SendAsked, read by flushRefs. Offline, Flush returns no reports and no error, so the line needs to know a person asked; kept on the per-command Syncer, not a global. A held entry plus an unreachable remote gives the count line (no report comes back then).
- **2026-12-22 10:55 · Kinan** — critique of 0c5e89cd: no findings. Checked: two flags stay two, because dirty is also set by a command that wrote and that one stays silent offline; a merge and a held ticket are said once (one flush, no second one inside fetch); an unreachable remote with nothing waiting says nothing, plain and --json (own test); both background callers (schedule.go FetchTask, web.go fetchInChild) pass --send-milestones-only, nothing else spawns fetch; the --json line goes to stderr. Its tests and my two are green.
For optimize, comments only: internal/cli/refs.go says above flushRefs 'It sends nothing ... unless this process actually queued something' and above afterCommand 'The flush only runs when this process actually wrote something'. Both leave out a typed fetch now.
- **2026-12-22 11:57 · Kinan** — bughunt: change: internal/cli/refs.go:310 (onlyMilestonesWait, used by flushRefs) - class: any waiting ticket or epic entry stops the background fetch from sending the milestones it queued itself (a held ticket stops it until resolved); before this change that fetch flushed everything; example: a milestone file with no ref plus one note written offline, then online 'jaira fetch --send-milestones-only' twice reports milestones_published once and the remote gets no milestone ref, without the waiting ticket it does. It goes out with the next writing command or a typed fetch, so an edge; the help text 'the automatic background fetch sends milestones only' is wrong in that state. Confirmed by running the CLI in a scratch clone.
- **2026-12-22 11:57 · Kinan** — hunt report: 1 finding, 1 change (edge), as a note on PPS4GF; one joint hunt with J4GSJ9, R9D7JR, MKQ650 | read whole: core/refsync/refsync.go and ticketmerge.go, core/gitref/gitref.go, core/merge/merge.go, core/edit/set.go and file.go, core/ticket/trim.go, internal/cli/fetch.go, refs.go and web_board.go, moves.ts; in part: core/ticket/store.go (write, lock, off-board and lookup paths), schema.go and internal/cli/tickets.go (changed hunks only), core/outbox/outbox.go and core/refsync/schedule.go (callees) | not read: test files of the change, README.md and docs/COMMANDS.md beyond the PPS4GF hunks, core/refsync/epic.go; no race run under parallel load; concurrency, error paths, input, permissions checked for what was read
- **2026-12-22 11:58 · Kinan** — bughunt: done at 9c041827 - 1 finding (1 change, 0 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/refsync/refsync.go internal/cli/fetch.go internal/cli/refs.go core/release/notes/PPS4GF.md
- **2026-12-22 12:16 · Kinan** — hunt report: no new finding; the edge from 9c041827 is now documented as behaviour (help and docs/COMMANDS.md match onlyMilestonesWait), the code is unchanged | diff 9c041827..927015b7 for internal/cli/fetch.go and docs/COMMANDS.md | not re-run: the milestone scenario, since no code on its path changed
- **2026-12-22 12:16 · Kinan** — bughunt: done at 927015b7 - 0 findings (0 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/refsync/refsync.go internal/cli/fetch.go internal/cli/refs.go core/release/notes/PPS4GF.md docs/COMMANDS.md core/outbox/outbox.go
- **2026-12-22 12:41 · Kinan** — bughunt: done at df045519 - nothing to read, no code of this ticket changed since 9c041827 (text only); files: core/refsync/refsync.go internal/cli/fetch.go internal/cli/refs.go core/release/notes/PPS4GF.md docs/COMMANDS.md core/outbox/outbox.go
- **2026-12-22 14:24 · Kinan** — bughunt: done at 5e76db70 - no finding, follow-up hunt: nothing of this ticket's code changed that was read for it; files: core/refsync/refsync.go internal/cli/fetch.go internal/cli/refs.go core/release/notes/PPS4GF.md docs/COMMANDS.md core/outbox/outbox.go
- **2026-12-22 14:49 · Kinan** — bughunt: done at 49807f82 - 0 findings (0 change), follow-up hunt: no code of this ticket changed since 5e76db70 (49807f82 is R0FRJ0's texts only); 5e76db70's findings were pre-existing; concurrency, error paths, input, permissions checked; files: core/refsync/refsync.go internal/cli/fetch.go internal/cli/refs.go core/release/notes/PPS4GF.md docs/COMMANDS.md core/outbox/outbox.go
- **2026-12-22 15:04 · Kinan** — review: done at 49807f82
- **2026-12-22 15:14 · Kinan** — bughunt: done at fa0d8548 - 0 findings (0 change), follow-up hunt: no code of this ticket changed since 49807f82 (fa0d8548 is texts only); concurrency, error paths, input, permissions checked; files: core/refsync/refsync.go internal/cli/fetch.go internal/cli/refs.go core/release/notes/PPS4GF.md docs/COMMANDS.md core/outbox/outbox.go
- **2026-12-22 15:31 · Kinan** — report: all code pushed at fa0d8548, contains umbrella bd43c45c; gates on it: vet, go test -race ./..., npm test 477/477, e2e 123/123 on Chromium and on Firefox, dist unchanged; hunt closed at fa0d8548 | signoff, context 342k of 1000k, cache warm 60 min after the last answer | open: Kinan's signoff, limits per ticket are in review-gaps
- **2026-12-22 16:34 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
