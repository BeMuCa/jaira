---
id: 01MAYY63GQRVDDQJKMTV0MTVN8
title: "Lieferung: eine Abnahme und ein Pull Request fuer alle ihre Tickets, auch im Cockpit"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: Eine Lieferung wird einmal abgenommen und kommt in einem Pull Request.
context: |-
  Wunsch von Alex am 2026-12-28: der Teamlead sagt, welche Tickets zusammen gehen; dann laufen auch Tests, Abnahme und Pull Request zusammen, um Maschine und Zeit zu sparen.
  Heute startet Accept im Cockpit fuer jedes Ticket einen eigenen Tab <ID>/pr und einen eigenen Pull Request.
  'jaira roles pr-gate' kann schon einen Branch mit mehreren Tickets pruefen, und jaira-role-acceptance nimmt mehrere IDs. Es fehlt, dass Cockpit und PR-Rolle die Lieferung kennen.
definition-of-done: "Accept auf ein Ticket einer Lieferung nimmt es ab und oeffnet noch keinen Pull Request; das Cockpit zeigt '2 von 3 abgenommen'; mit dem letzten entsteht genau einer; Test"
tags:
  - cockpit
blocked-by:
  - 01MAYY5W8QY2FQPEAEN9M9JEDZ
related: []
commits: []
created-at: 2026-12-28T18:21:43Z
updated-at: 2026-12-30T20:58:24Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T19:00:07Z"
claimed-by: NVV6MG-1838849
claimed-at: 2026-12-30T19:00:23Z
outcome-what: "New 'jaira ship branch' (merge commits, no squash, conflict names both tickets) and 'ship accept'; cockpit shows 'N of M accepted', opens one PR for a shipment after its last Accept, has Accept all, takes a given-back ticket out; PR/teamlead role text, docs, release note."
outcome-why: Accept started one PR per ticket although a shipment leaves together.
outcome-resolves: DoD 1-6 ticked with tests; the web page has no Accept all button (its Execute runs through the same cockpit path).
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: "none"
test-verdict: "pass: build, wintrap, shipped, gitrepo, role shipped-versions, cli Ship/PRGate tests RC=0; cockpit blocks green; missing base exit 2, unknown ship exit 5, two parallel ship branch: one refused with lock error"
hunt-verdict: "fail: fix round found 1 blocker (second ship branch run drops a member)"
round: 3
back-from: testing
back-by: lane
back-count: 2
---

# Lieferung: eine Abnahme und ein Pull Request fuer alle ihre Tickets, auch im Cockpit

## Definition of Done

- [x] Accept auf ein Ticket einer Lieferung nimmt es ab und oeffnet noch keinen Pull Request; das Cockpit zeigt '2 von 3 abgenommen'; mit dem letzten entsteht genau einer; Test
  proof: board.test.ts 'a shipment > accepting one of two opens no pull request' and 'with the last one accepted ... one pull request starts'
- [x] 'Accept all' nimmt die ganze Lieferung ab, nachdem es jedes Ticket mit Titel und offenen Hinweisen genannt hat; Test
  proof: board.test.ts 'Accept all names every ticket first and accepts on the second press'; ship_deliver_test.go TestShipAcceptNamesEveryTicketBeforeItMoves
- [x] Die Branches werden in einem Branch vereint, ohne squash: jeder Commit behaelt Autor und Ticket-ID; ein Konflikt nennt die beiden Tickets und geht an den Worker; Test
  proof: ship_deliver_test.go TestShipBranchMergesTheMembersWithoutSquash, TestShipBranchConflictNamesBothTickets; board.test.ts 'branches that do not merge go to the worker'
- [x] Der Pull Request nennt jedes Ticket mit einem Absatz; kommt eines zurueck, gehen die anderen weiter; Test
  proof: paragraph per ticket: core/role/builtin/jaira-role-pr/SKILL.md 'A shipment leaves on one branch' (role text, no test reads it); come back: board.test.ts 'a ticket given back leaves the shipment', TestShipBranchMergesTheMembersWithoutSquash (ship rm)
- [x] Tickets ohne Lieferung laufen wie heute; Terminal, Cockpit und Web verhalten sich gleich; Test
  proof: board.test.ts 'after Accept' and all other blocks green in 4 chunks (973 pass); web Execute runs through the cockpit's accept path; no Accept all button on the web page
- [x] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md
  proof: core/release/notes/0MTVN8.md; go test ./core/shipped and TestEveryInstalledFileIsAShippedVersion ok
- [ ] seen by a person: cockpit band on two shipped tickets: the 'name: N of M accepted' mark fits the row, 'Accept all' first lists tickets with notes, second press accepts

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 18:59 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 19:00 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 19:02 · Sascha** — plan: (1) core/gitrepo/combine.go + 'jaira ship branch <name> --base' merges member branches (merge commits, merge-tree, no checkout) into jaira-ship-<name>; conflict names both tickets. (2) 'jaira ship accept <name> [--yes]' lists title+open notes, moves each via move's own gates. (3) cockpit: decideStep uses the shipment's branch only when all members arrived, says 'N of M accepted'; Accept all button; give back takes the ticket out of the shipment (DoD 'come back, others go on'); conflict -> ticket's worker. (4) PR role text, docs, note, shipped.sha256. Web: Execute runs through the cockpit, so same behaviour; no Accept-all button on the web page (would need a new signed phone message) - reported as edge.
- **2026-12-30 19:31 · Sascha** — waiting: claude plugin test of the cockpit (background shell) since 19:31
- **2026-12-30 19:47 · Sascha** — waiting: cockpit test chunks (bezhgufhr) and core/role go tests (bhcl24mrz), background shells, since 19:47
- **2026-12-30 20:34 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 20:34 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 20:35 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 20:37 · Sascha** — waiting: bug hunter (background agent) since 20:37
- **2026-12-30 20:38 · Sascha** — bughunt: change: blocker: core/gitrepo/combine.go:158-165 - class: any commit subject in a member branch that names a non-member ticket makes the branch Combine itself just wrote count as a stranger, so it is never reused; example: feat/a holds 'fix(ZZZ999): follow-up', three 'jaira ship branch s1 --base main' runs write jaira-ship-s1, -2, -3 (a new branch and pull request per run); same for stacked branches and logbook commits of other tickets; ran: scratch repo, 3 runs, 3 branches
- **2026-12-30 20:38 · Sascha** — bughunt: change: blocker: core/gitrepo/combine.go:192-199 and 216-231 - class: a member branch is picked by where it lives, not by which copy is newer: a stale local branch beats origin (and among remotes the first by name), unlike Base(); example: worker pushed 'fix(B): after review' to origin/feat/b, local feat/b is one commit behind: 'jaira ship branch' exits 0 and the fix is not in jaira-ship-s1; ran: scratch repo with update-ref refs/remotes/origin/feat/b
- **2026-12-30 20:38 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1874-1879 - class: a check that can never fire: the line before it already returns when !w.acceptEnds, and waitsForAnswer is false whenever acceptEnds, so 'asks a question' is unreachable; example: a signoff ticket with question= set is accepted by Accept all (--force) and the confirm list (title + notes only) never shows the question; 'jaira ship accept' (internal/cli/ship_deliver.go:123-135) does not print it either; read (board.ts:1631)
- **2026-12-30 20:38 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/board.ts:916-919 - class: the worktree of a combined branch passes as a ticket's own, because shipments are named after the first handle (groupTickets, ship.go) and newWorktreeFor gives <repo>-jaira-ship-<handle>, which ends with -<handle>; ticketsTree even prefers it (1 branch segment against 2 for feat/x); example: pr lane created that worktree, the first ticket is then given back or accepted: ownTreeFor/branchesFor return jaira-ship-<handle>, so the worker or the move runs on the combined branch; only holdersOf filters jaira-ship-; read
- **2026-12-30 20:38 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1836-1837 (combineShip) - class: 'without' from 'jaira ship branch' is dropped, and Combine returns success with members missing; example: B's only commit is 'feat(A, B): ...' on a branch not named after B (combine.go:209 takes single-handle subjects only) or B's branch was never fetched: the CLI says 'No branch holds commits of B', the cockpit opens the pull request without B's work and says nothing; read
- **2026-12-30 20:38 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1845-1849 and 1822-1833 - class: a failed or timed-out read is taken as 'ships alone'; example: 'jaira show <id> --json' exceeds 30s or exits non-zero in shipOf: decideStep takes the single-ticket path and opens a pull request for one member while others are not accepted; in leaveShip the same failure leaves a given-back ticket in the shipment with no message; read
- **2026-12-30 20:38 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:3511-3514 - class: leaveShip decides from boardAtom after the move, which a refresh may already have rewritten; example: the 60s tick (register.tsx:4770) runs refreshBoard while moveTo is pushing: the ticket is no longer in view in its old lane, 'ship rm' is skipped silently and the shipment keeps waiting for the returned ticket; read
- **2026-12-30 20:38 · Sascha** — bughunt: change: internal/cli/ship_deliver.go:133-156 - class: --json is ignored by ship accept: plain list lines go to stdout, and with --yes one move JSON document per ticket follows them; example: 'jaira ship accept s1 --json' prints a text table, exit 0; ran: scratch repo
- **2026-12-30 20:38 · Sascha** — hunt report: 8 findings (8 change, 6 blockers), notes on 0MTVN8 | read whole: ship.go, ship_deliver.go and test, combine.go, branchdiff.go, core/ship; cockpit (board.ts, register.tsx, texts, words) and roles read as diff plus the functions it calls, not whole | not checked: cockpit findings are by reading only, no mod tests run; register.tsx and board.ts were not read whole
- **2026-12-30 20:38 · Sascha** — bughunt: done at 344725a29 - first hunt, 8 findings (8 change, 6 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitrepo/branchdiff.go core/gitrepo/combine.go core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/words.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/words.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/0MTVN8.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/ship.go internal/cli/ship_deliver.go internal/cli/ship_deliver_test.go
- **2026-12-30 20:39 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 20:49 · Sascha** — fixed all 8 bughunt findings: stranger = handles only on the combined branch; newer remote copy wins, diverged refuses; question blocks Accept all and ship accept; jaira-ship worktree is nobody's own; member without commits holds the PR; unread shipment holds; acceptance read before the move; ship accept --json one document. Cockpit green: 975 board (4 chunks) + 471 others.
- **2026-12-30 20:49 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 20:50 · Sascha** — waiting: bug hunter, fix round (background agent) since 20:50
- **2026-12-30 20:51 · Sascha** — bughunt: change: blocker: core/gitrepo/combine.go:213-257 - class: memberBranch's commit fallback takes exactly one commit, the newest naming the handle, and the commit Combine itself writes ('chore(<handle>): merge <branch> into jaira-ship-<name>') is such a commit; its only holders are filtered out, so it returns '' instead of going on to older commits (the loop before bfbb32e19 did go on). Same pattern where a combined branch was merged into another member's branch: the handle resolves to that member's branch and the own branch's later state is lost when the chore commit is newer. example: A on feat/<a>, B on fix-second (not named after it): first 'jaira ship branch s1' gives jaira-ship-s1 with both, a second run over a second later gives {branch: feat/<a>, merged: false, without: [B]}, exit 0 - a PR opened from that lacks B; the cockpit refuses with 'no branch holds commits of B' for good. ran: scratch go test on shipRig calling 'ship branch' twice after sleeping 1.1s (second answer as above)
- **2026-12-30 20:52 · Sascha** — bughunt: change: internal/cli/ship_deliver.go:154 and core/mod/builtin/jaira-cockpit/hooks/register.tsx:1883 - class: Accept all treats any non-empty question field as open, but jaira move never clears the field, so a question asked and answered in an earlier lane still counts; example: a ticket moved to human with --question, then on to signoff without 'jaira set <id> question=': 'jaira move <id> --to done' by a person goes through, 'jaira ship accept <name> --yes' refuses 'asks a question' and only suggests 'ship rm'. Not a blocker (refusal with a workaround); read
- **2026-12-30 20:52 · Sascha** — hunt report: 2 findings (2 change, 1 blocker, 0 pre-existing), notes on 0MTVN8 | read as a diff since 344725a29: combine.go, ship_deliver.go and its test, cockpit board.ts, register.tsx, texts.ts, board.test.ts, shipped.sha256, with the functions around each hunk | not run: the cockpit vitest tests and the full Go suite
- **2026-12-30 20:52 · Sascha** — bughunt: done at bfbb32e19 - fix check, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitrepo/branchdiff.go core/gitrepo/combine.go core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/words.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/words.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/0MTVN8.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/ship.go internal/cli/ship_deliver.go internal/cli/ship_deliver_test.go
- **2026-12-30 20:55 · Sascha** — waiting: bug hunter, third reading (background agent) since 20:55
- **2026-12-30 20:56 · Sascha** — bughunt: change: core/gitrepo/combine.go:249 - class: for a member whose branch is not named after it, a commit of its that another member's branch also holds (merged in or stacked on) makes the lookup refuse, although only its own branch is its own; example: fix-first (A) and fix-second (B) conflict, the worker of B merges fix-first into fix-second as the ship_conflict message says, and the next "jaira ship branch" fails with "A is on several branches" (exit 1), the same for B stacked on fix-first. Not a blocker in my judgement: loud refusal that names the remedy, and only for branches not named feat/<id>; ran: scratch repo, two ship branch runs around that merge (run1 rc=3, run2 rc=1)
- **2026-12-30 20:56 · Sascha** — bughunt: change: core/gitrepo/combine.go:214 - class: with --no-merges, a member named only in merge subjects of a branch not named after it is no longer found; example: unnamed commits merged into fix-second by "git merge --no-ff -m feat(B): the work" give "without":["B"] and branch fix-first. Not a blocker: every commit is meant to name the id, and the cockpit refuses a shipment with a member without a branch; ran: jaira ship branch s1 --base main --json in a scratch repo (rc=0, without=[B])
- **2026-12-30 20:56 · Sascha** — hunt report: 2 findings, both change, neither a blocker, both as notes on 0MTVN8 | read as a diff since bfbb32e19: combine.go, register.tsx, shipped.sha256, ship_deliver.go, ship_deliver_test.go, with memberBranch and its helpers (branchdiff.go, HandlesInSubjects) and combinedStart around it; the new "jaira set <id> question=" hint was run and clears the question | not run: the Go and mod test suites, and the cockpit message was read only, not tried in a session
- **2026-12-30 20:56 · Sascha** — bughunt: done at de7bc9f07 - fix check, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitrepo/branchdiff.go core/gitrepo/combine.go core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/words.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/words.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/0MTVN8.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/ship.go internal/cli/ship_deliver.go internal/cli/ship_deliver_test.go
- **2026-12-30 20:56 · Sascha** — waiting: secrets-only hunter before the closing hunt (background agent) since 20:56
- **2026-12-30 20:58 · Sascha** — bughunt: change: blocker: core/gitrepo/combine.go:193 (memberBranch, also newest) - class: 'jaira ship branch' guesses which branch is a member's, silently, among all local AND every remote's branches, and the guess is merged into the branch that gets pushed for the pull request; a branch named after the handle wins by committerdate (two local ones: no refusal, unlike the cockpit's single-ticket path, which answers 'ambiguous'), a remote-only named one beats the local branch whose commits name the ticket, and any remote's same-named copy that is ahead replaces the local one; example 1: feat/<h> with the work and a newer local backup/<h> holding private.env -> backup/<h> merged, private.env published, feat/<h>'s work missing, exit 0; example 2: work on local 'mywork' plus a fetched third remote's contrib/try/<h> -> the stranger's commit merged instead of the work, exit 0; ran: both in a scratch repository with a binary built from HEAD (git ls-tree jaira-ship-s showed private.env resp. stranger.txt)
- **2026-12-30 20:58 · Sascha** — hunt report: 1 finding (change, blocker), noted on 0MTVN8 | secrets only: ship_deliver.go, ship.go, combine.go, branchdiff.go read whole; cockpit hooks and role skills read as the change's diff plus the callers of the new lines | not checked: the cockpit was not run, so Accept all and the conflict message typed into a worker pane were read only; the two cockpit test files and shipped.sha256 carry nothing for this subject and were not read
- **2026-12-30 20:58 · Sascha** — secrets hunt: done at de7bc9f07 - 1 finding (1 change, 1 of them a blocker); all 12 questions answered
