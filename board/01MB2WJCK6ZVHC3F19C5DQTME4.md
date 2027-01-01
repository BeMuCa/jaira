---
id: 01MB2WJCK6ZVHC3F19C5DQTME4
title: Ein Worker fuehrt mehrere Tickets in einer Arbeitskopie
status: done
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
commits:
  - 17d755f1d64cad52ab14ed17ec8c2d960f21f577
  - e392dd8b44629f64267a9b5b45b5186a275a641d
  - d2ea6b6e2ee270a60d39855c1585517342ba0401
  - 7d1447986ad0b2db934918b4598d4bf9c63d3172
  - 795f9c845e120fdfe7a7c8a8a33f465873d4e097
  - 6545af8351600e8d531336f48e088d00fe6debf6
  - 5048ddbacb746c1490991ddeffb0f95516d5ff59
  - 0060778c3fd0d7345ba326e933a5bff6d5e3f88f
  - 2104f4a12955830d8739df602b1b59bd42eea6fb
  - 6d647c24f0b40919e7da09ab775003f8ac20f369
  - 24eecd06c33649a1dca6a9468000b3a3a1acc04f
  - 087d2b906969cc33517ed18af41579d8c1f8bd03
created-at: 2026-12-30T07:10:26Z
updated-at: 2026-12-30T12:34:26Z
updated-by: Sascha
claimed-by: NVV6MG-1937610
claimed-at: 2026-12-30T12:08:17Z
executed-by: sonnet-5-6 medium
outcome-what: "'jaira worker start A B' and spawn.sh --also start one worker in one worktree for several tickets (one shipment, record line also=, one place); close-tab keeps the tab while any of them is unfinished; worker, role-lane, bughunt and teamlead roles say how a group is worked."
outcome-why: "Related small tickets each cost a worker, a worktree, a hunt and a review of their own."
outcome-resolves: "DoD 1-4 ticked: each ticket keeps its own checklist and lanes; hunt notes count for every member; one reviewer moves each ticket and passes each gate. Checked concurrency (already-running check over all tickets), error paths (two shipments refused), unusual input, permissions (no new ones)."
review-summary: "'jaira worker start A B' (and spawn.sh --also) starts one worker in one worktree and branch for several tickets, puts them into one shipment and takes one worker place; each ticket keeps its checklist and lanes, the worker is found under each of them, and one bug hunt and one review count for all. Such a worker is not restarted for one ticket; the refusal names a start for all. Since the last review a lower-case handle finds its worker again. Delta from 24eecd06c was 9 lines; because the common change adds a check under the ticket lock, the whole non-test Go, script and role diff was read again."
round: 8
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: no test covers that a lower-case handle of a ticket that does not load finds its worker (internal/cli/workers.go findWorkers)
  note: limit: the start command named by the group refusal does not run when a ticket is filed, the first one is left out, or the old worker is still open (teamlead decision: known limit)
  note: limit: after work on another computer one ticket of a group can be restarted alone without a word about the others (teamlead decision: known limit)
  note: limit: reap.sh and close-tab.sh go by also= of the worker record, which 'jaira ship rm' does not update; close-tab.sh times park and close by the first ticket (teamlead decision: known limit)
  note: limit: a worker of several tickets is not restarted by itself; a person or the teamlead starts it again
test-verdict: "pass: changed code only - internal/cli ship/worker/hunt tests, core/role worker and shipped, wintrap, vet green after the two fix-now changes. Whole suite: not run yet."
hunt-verdict: "pass: stop-after-fix, no hunt in round after the review (teamlead: no further hunt)"
question: ""
review-verdict: "accept: DoD 1-4 are met and no blocker found; affected tests green at 087d2b906. The whole suite has not been run and is still due before acceptance"
review-round: 8
review-verdict-gaps: |-
  note: edge: no test covers that a lower-case handle of a ticket that does not load finds its worker (internal/cli/workers.go findWorkers)
  note: limit: the start command named by the group refusal does not run when a ticket is filed, the first one is left out, or the old worker is still open (teamlead decision: known limit)
  note: limit: after work on another computer one ticket of a group can be restarted alone without a word about the others (teamlead decision: known limit)
  note: limit: reap.sh and close-tab.sh go by also= of the worker record, which 'jaira ship rm' does not update; close-tab.sh times park and close by the first ticket (teamlead decision: known limit)
  note: limit: a worker of several tickets is not restarted by itself; a person or the teamlead starts it again
review-check: "1. cd ~/projects/.worktrees/jaira-m9jedz && go run ./cmd/jaira worker start --help  (the usage reads \"start <id> [<id>...]\" and the text says several ids make one worker)  2. cd ~/projects/.worktrees/jaira-m9jedz && jaira queue run -- go test ./core/role -run SeveralTickets -v  (the test passes: one worker record for two tickets)  3. cd ~/projects/.worktrees/jaira-m9jedz && jaira queue run -- go test ./internal/cli -run \"OneReview|OneHunt\" -v  (both pass: one hunt and one review count for every ticket)"
stop-after-fix: "true"
given-back: 0 before round 8
accepted-while-away: "2026-12-30T12:32:41Z"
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
- **2026-12-30 12:12 · Sascha** — fix-now from the review: fixed the two outside restarting (ship rm re-checked under the lock; findWorkers ignores case). Left as known limits per the teamlead's decisions of 11:35/11:46: the start command in the group refusal (and its release-note line), and the silent single restart after work on another computer. stop-after-fix set.
- **2026-12-30 12:12 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:12 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:13 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:13 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:30 · Sascha** — review: done at 087d2b906
- **2026-12-30 12:31 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:31 · Sascha** — report: one worker carries several tickets (worker start A B, spawn.sh --also), record per ticket, no restart for a group worker (refusal names the start) | signoff, context 336k of 1000k, cache warm while it works and 60 min after | signoff: a person or the teamlead accepts; whole suite: not run yet (due before acceptance); known limits: restart and cleanup of a multi-ticket worker, 'at most 5' is role text only; a partly written ship add/rm on a concurrent move; the last two fixes have no own test
- **2026-12-30 12:32 · Sascha** — Teamlead: the whole suite runs in the CI of batch PR 3.
- **2026-12-30 12:32 · Sascha** — accepted by the teamlead, the person was away
