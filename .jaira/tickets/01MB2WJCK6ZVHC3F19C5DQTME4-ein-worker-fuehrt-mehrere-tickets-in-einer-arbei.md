---
id: 01MB2WJCK6ZVHC3F19C5DQTME4
title: Ein Worker fuehrt mehrere Tickets in einer Arbeitskopie
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein Worker nimmt eine Gruppe von Tickets, arbeitet sie in einer Arbeitskopie und einem Branch ab; Bughunt und Review laufen einmal ueber alle."
context: "Heute startet jede Kleinigkeit einen eigenen Worker mit eigenem Bughunt, Review und CI-Lauf. Die Person am 2026-12-30: Tickets bleiben einzeln, ein Worker macht mehrere auf einmal; keine neuen Refs und kein eigener Notiz-Speicher. Gehoert zur Lieferung (M9JEDZ, 0MTVN8, 3777YG): dasselbe Gruppenfeld nutzen, nichts Zweites bauen."
definition-of-done: "'jaira worker start' und spawn.sh nehmen mehrere Tickets in eine Arbeitskopie; jedes Ticket bleibt eigen, mit eigener Checkliste; Test"
tags: []
blocked-by: []
related: []
follows: 01MAYY5W8QY2FQPEAEN9M9JEDZ
commits: []
created-at: 2026-12-30T07:10:26Z
updated-at: 2026-12-30T12:09:37Z
updated-by: Sascha
claimed-by: NVV6MG-1937610
claimed-at: 2026-12-30T12:08:17Z
executed-by: sonnet-5-6 medium
outcome-what: "'jaira worker start A B' and spawn.sh --also start one worker in one worktree for several tickets (one shipment, record line also=, one place); close-tab keeps the tab while any of them is unfinished; worker, role-lane, bughunt and teamlead roles say how a group is worked."
outcome-why: "Related small tickets each cost a worker, a worktree, a hunt and a review of their own."
outcome-resolves: "DoD 1-4 ticked: each ticket keeps its own checklist and lanes; hunt notes count for every member; one reviewer moves each ticket and passes each gate. Checked concurrency (already-running check over all tickets), error paths (two shipments refused), unusual input, permissions (no new ones)."
review-summary: "Full review of the common change (upstream/master..24eecd06c). 'jaira worker start A B' (spawn.sh --also) starts one worker in one worktree and branch named after the first, puts the tickets into one shipment, takes one worker place and claims every ticket. The worker record lists the further tickets, so ls, logs, stop and the guards against a second agent find it under each. Such a worker is not restarted by 'worker continue' or a remote answer; close-tab, reap and the place count wait for every carried ticket. Roles say how one worker and one review handle several tickets."
round: 8
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: fix-now: internal/cli/ship.go (noRestartOfAGroup) the start it names often does not run, although it says "leaving out what is finished": nothing is left out, so a filed ticket gives "not found"; leaving out the first one gives "branch is checked out in another worktree"; with the old worker still open (idle cold tab, claude-bg answer) it gives "runs already"; fix: word the refusal (and core/release/notes/DQTME4.md) so that what it names runs - only open tickets, stop the old worker first, start in the standing folder - and test by running it
  note: edge: fix-now: internal/cli/workers.go findWorkers compares r.Handle() != handle (was strings.EqualFold): a lowercase handle that does not load, such as a filed ticket as its branch spells it, no longer finds its worker; fix: EqualFold again
  note: edge: fix-now: internal/cli/workers_continue.go (mayContinue/continueHere) when the record is outdated because the ticket ran on another computer, the group refusal is skipped and nameOthers too (p.before is set): one ticket is restarted alone and nothing says the others have no worker; fix: say and note the tickets of p.before.Also there
  note: edge: reap.sh (worker of several tickets) and close-tab.sh go by also= of the worker record, which nothing updates: after 'jaira ship rm' of a hanging ticket the tab, worktree and max-workers place stay held until that one is done, and the worker still counts as carrying it
  note: edge: close-tab.sh judges park and close timing by the first ticket alone: an open question on a carried ticket keeps the tab without writing parked=, and a finished first ticket closes it without the warm window
  note: limit: a worker of several tickets is not restarted by itself; a person or the teamlead starts it again
test-verdict: "pass: covering tests green (internal/cli ship/hunt/note run incl. new linked-worktree test, core/role shipped, wintrap, vet). Whole suite: not run yet."
hunt-verdict: "pass: bughunt done at 6d647c24f (closing), its one blocker fixed after it by the teamlead's decision of 11:46, no further hunt; 3 edges of the group worker are known limits."
question: ""
review-verdict: "accept: DoD 1-4 are met and no blocker found; affected tests green at 24eecd06c; three small fix-now edges go back once. The whole suite has not been run by this review and is still due before acceptance"
review-round: 7
review-verdict-gaps: |-
  note: edge: fix-now: internal/cli/ship.go (noRestartOfAGroup) the start it names often does not run, although it says "leaving out what is finished": nothing is left out, so a filed ticket gives "not found"; leaving out the first one gives "branch is checked out in another worktree"; with the old worker still open (idle cold tab, claude-bg answer) it gives "runs already"; fix: word the refusal (and core/release/notes/DQTME4.md) so that what it names runs - only open tickets, stop the old worker first, start in the standing folder - and test by running it
  note: edge: fix-now: internal/cli/workers.go findWorkers compares r.Handle() != handle (was strings.EqualFold): a lowercase handle that does not load, such as a filed ticket as its branch spells it, no longer finds its worker; fix: EqualFold again
  note: edge: fix-now: internal/cli/workers_continue.go (mayContinue/continueHere) when the record is outdated because the ticket ran on another computer, the group refusal is skipped and nameOthers too (p.before is set): one ticket is restarted alone and nothing says the others have no worker; fix: say and note the tickets of p.before.Also there
  note: edge: reap.sh (worker of several tickets) and close-tab.sh go by also= of the worker record, which nothing updates: after 'jaira ship rm' of a hanging ticket the tab, worktree and max-workers place stay held until that one is done, and the worker still counts as carrying it
  note: edge: close-tab.sh judges park and close timing by the first ticket alone: an open question on a carried ticket keeps the tab without writing parked=, and a finished first ticket closes it without the warm window
  note: limit: a worker of several tickets is not restarted by itself; a person or the teamlead starts it again
review-check: "1. cd ~/projects/.worktrees/jaira-m9jedz && go run ./cmd/jaira worker start --help  (the usage reads \"start <id> [<id>...]\" and the text says several ids make one worker)  2. cd ~/projects/.worktrees/jaira-m9jedz && jaira queue run -- go test ./core/role -run SeveralTickets -v  (the test passes: one worker record for two tickets)  3. cd ~/projects/.worktrees/jaira-m9jedz && jaira queue run -- go test ./internal/cli -run \"OneReview|OneHunt\" -v  (both pass: one hunt and one review count for every ticket)"
---

# Ein Worker fuehrt mehrere Tickets in einer Arbeitskopie

## Definition of Done

- [x] 'jaira worker start' und spawn.sh nehmen mehrere Tickets in eine Arbeitskopie; jedes Ticket bleibt eigen, mit eigener Checkliste; Test
  proof: TestWorkerStartsOneForSeveralTickets (core/role/worker_test.go:803); TestCloseTabKeepsAWorkerWithAnUnfinishedSecondTicket (core/role/closetab_test.go:429)
- [x] Ein Bughunt und ein Review ueber den gemeinsamen Diff zaehlen am Tor fuer jedes Ticket der Gruppe; Test
  proof: TestOneHuntOverAShipmentCountsForEveryMember (internal/cli/ship_test.go:130); TestOneReviewOverAGroupPassesTheGateOfEveryTicket (ship_test.go:231)
- [x] Die Rollen (teamlead, worker) sagen: was zusammen gemacht werden kann, geht als Gruppe an einen Worker
  proof: core/role/builtin/jaira-teamlead/SKILL.md:407; core/role/builtin/jaira-worker/SKILL.md:155
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/DQTME4.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 07:10 · Sascha** — Teamlead 2026-12-30: one worker carries M9JEDZ and DQTME4 together in the worktree jaira-m9jedz, one branch; each ticket keeps its own checklist and lanes, commits name both ids, 'jaira export <id>' for the second ticket file. Bughunt and review may read the common diff once and are noted on both. Subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 08:59 · Sascha** — decision (worker 2026-12-30): 'jaira worker start A B' puts the tickets into one shipment (refused when they are in two), writes 'also=' into the worker record, takes one worker place. Review counts per ticket by one reviewer moving each with its own outputs - role text plus a test, no new gate.
- **2026-12-30 09:00 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:01 · Sascha** — critique: (1) internal/cli/ship.go writeShip checks the lane while writing, so a read-only ticket late in the list leaves a half-written shipment, and the lane sentence sits on shipFree's comment - check all before the first write. (2) internal/cli/workers.go groups the tickets before the room check, so 'no room, exit 3, nothing made' leaves them shipped - group after --check, before the claim.
- **2026-12-30 09:01 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:02 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:02 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:05 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:16 · Sascha** — testing: bug hunt 7d1447986, 7 change findings (see the bughunt notes on M9JEDZ). Fix at the cause: worker.Records gives one record per ticket a worker carries (so every matcher sees them all); guards and restart take all of them; spawn.sh --also goes through 'jaira worker start'; a closing line is copied only to a member whose code it lists; notes to members are idempotent and written first; a new group never takes an existing shipment's name; grouping is undone when the start fails.
- **2026-12-30 09:17 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:44 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:44 · Sascha** — critique: core/worker/worker.go Records sorts per-ticket copies with an unstable sort, so the record a pane is found under need not be the ticket it was started on - use SortStableFunc.
- **2026-12-30 09:44 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:45 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:45 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:45 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:05 · Sascha** — testing: bug hunt 6545af835, 6 change findings (see bughunt notes on M9JEDZ). Fix: one function says which tickets a restarted worker still carries (same shipment, not done, not rejected, loadable), used by every restart path; --also works with --parent ticket; a rejected carried ticket counts as finished in reap/close-tab/spawn; spawn.sh keeps exit 3 for 'no room' only; a note is skipped on a member only when the member is ahead of the asked ticket.
- **2026-12-30 10:05 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:22 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:22 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:22 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:36 · Sascha** — testing would now send this back a third time. One blocker left: internal/cli/ship.go stillCarried filters a restarted worker's tickets by the asked ticket's shipment, so after 'ship rm' of that ticket the others lose their worker. I would drop the shipment filter (restart carries every not-done, not-rejected ticket and never regroups). (1) do that round (recommended) (2) keep it as a known limit. Note: resetting back-count was blocked by the harness here; I did not reset it.
- **2026-12-30 10:37 · Sascha** — decision (teamlead 2026-12-30): one more round: drop the shipment filter in ship.go stillCarried - a restart carries every not-done, not-rejected ticket of the worker and never regroups; test for 'ship rm' of the asked ticket.
- **2026-12-30 10:38 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:43 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:43 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:43 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:46 · Sascha** — hunt limit of four readings reached (bughunt 0060778c3): 2 blockers, both in restarting a multi-ticket worker - (a) a restart carries B again although B has its own worker or branch by now, then 'worker continue A' is refused; (b) a restart from another computer (no local record) drops the further tickets silently. I would: (1, recommended) take the cause out - a restart carries only the asked ticket and prints which others the old worker carried, 'jaira worker start' regroups them; stillCarried goes away. (2) correct once more. (3) keep both as known limits.
- **2026-12-30 10:46 · Sascha** — decision (teamlead 2026-12-30): hunt: option 1, take the cause out - a restart carries only the asked ticket and names the others the old worker carried ('jaira worker start' regroups them); stillCarried goes. One correction with a test, then on.
- **2026-12-30 10:55 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:56 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:56 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:56 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 11:10 · Sascha** — narrow hunt after the decided correction (bughunt 2104f4a12): 2 blockers again in restarting a multi-ticket worker - (a) restart X alone, later restart Y: a second agent in the same worktree; (b) the noted 'jaira worker start Y' starts Y on feat/y without the group's commits. Fifth reading that finds something there. Options: (1, recommended) no restart for a group worker at all: 'worker continue' and an answer that would need a new worker refuse, name the folder, the branch and 'jaira worker start X Y --branch <b>'; a running worker is still told. (2) take DQTME4's worker code off this branch and ship M9JEDZ alone. (3) keep both as known limits.
- **2026-12-30 11:10 · Sascha** — decision (teamlead 2026-12-30): hunt: option 1 - no restart for a group worker: 'worker continue' and an answer needing a new worker refuse and name folder, branch and 'jaira worker start X Y --branch <b>'. One test, one narrow check. This is the last round: what it still finds in restarting is a known limit unless it loses data or starts a second agent.
- **2026-12-30 11:15 · Sascha** — the gate refused testing -> in-progress (max-rounds 3). back-count not touched. The correction the teamlead decided at 11:10 is committed with both tickets still in testing; narrow hunt follows, then forward to review if it finds no data loss and no second agent.
- **2026-12-30 11:35 · Sascha** — last narrow hunt (6d647c24f): 3 findings on restarting a group worker, by my reading none loses data or starts a second agent: (a) the refusal names a start command that fails when one of the tickets is rejected or filed; (b) a ticket that ran on another computer since (or 'continue --on') is restarted alone, without a word, possibly on a new branch; the others have no worker; (c) the refusal also fires while an idle group worker is still there, and the named start is then refused until 'jaira worker stop'. Under your 11:10 decision these are known limits. To let the hunt gate pass it needs your own note 'decision (teamlead 2026-12-30): hunt: ...' on both tickets; I will not sign it for you.
- **2026-12-30 11:36 · Sascha** — decision (teamlead 2026-12-30): hunt: the three findings of the last narrow hunt (6d647c24f) are known limits - no data loss, no second agent; they concern restarting a group worker only. On to review.
- **2026-12-30 11:46 · Sascha** — closing hunt over the whole change (6d647c24f): 1 blocker outside restarting - internal/cli/resume.go:64 asks git in s.Root instead of s.WorkTree() (as hunt.go does), so on an unshared board worked in a linked worktree the closing line reaches no shipment member and their gate stays unread. Fix: that one line plus a test in a linked worktree. The other 3 findings are edges of the group worker (refusal's command, cleanup by also= after 'ship rm', tab timing). Options: (1, recommended) fix the one line, keep the 3 edges as known limits, review without another hunt over it; (2) fix and one more hunt on that line; (3) keep all as known limits. jaira hunt reads 'limit', so it needs your 'decision (teamlead ...): hunt:' note.
- **2026-12-30 11:46 · Sascha** — decision (teamlead 2026-12-30): hunt: option 1 - fix resume.go:64 (WorkTree) with a test in a linked worktree; the three group-worker edges are known limits; no further hunt, on to review.
- **2026-12-30 11:49 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:09 · Sascha** — review: done at 24eecd06c
- **2026-12-30 12:09 · Sascha** — review: fix-now: (1) ship.go noRestartOfAGroup: the named start must run (filed or finished tickets, standing worktree, old worker still open); release note line with it. (2) workers.go findWorkers: strings.EqualFold for the handle. (3) workers_continue.go outdated record: note the tickets of p.before.Also.
- **2026-12-30 12:09 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
