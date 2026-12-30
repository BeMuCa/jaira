---
id: 01MAYY5W8QY2FQPEAEN9M9JEDZ
title: "Lieferung: Tickets, die zusammen getestet, abgenommen und gemergt werden, tragen ein Feld"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Am Ticket steht, mit wem es zusammen ausgeliefert wird, und jeder sieht es."
context: |-
  Wunsch von Alex am 2026-12-28: der Teamlead sagt, welche Tickets zusammen gehen; dann laufen auch Tests, Abnahme und Pull Request zusammen, um Maschine und Zeit zu sparen.
  Was es heute gibt, sagt etwas anderes: blocked-by = wartet auf ein anderes; related = hat damit zu tun, ohne Folge; follows = daraus entstanden; Milestone und Epic = Thema, nicht Auslieferung.
  Es fehlt: 'geht zusammen raus'. Beispiel: CFN1YW und MRBFRQ duerfen nur zusammen auf master; heute steht das nur in Notizen und im Kopf des Teamleads.
  Vorschlag: ein Feld ships-with mit dem Namen der Lieferung, auf jedem ihrer Tickets gleich, statt Verweisen von Ticket zu Ticket, die auseinanderlaufen.
definition-of-done: "'jaira ship create <name> <id>...', 'add', 'rm', 'ls' und 'show' setzen und zeigen das Feld; ein Ticket ist in hoechstens einer Lieferung; Test"
tags:
  - core
blocked-by: []
related:
  - 01MAY96P52Z13MG9ZBH18TC0RA
  - 01MAY8X26VZYCYV52FXF52P4MZ
commits: []
created-at: 2026-12-28T18:21:36Z
updated-at: 2026-12-30T09:44:36Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T07:11:12Z"
claimed-by: NVV6MG-1678767
claimed-at: 2026-12-30T07:11:35Z
executed-by: sonnet-5-6 medium
outcome-what: "Frontmatter field ships-with (one shipment per ticket), 'jaira ship create/add/rm/ls/show', shipment with 'done of total' on board, show, list --json and web; hunt over a shipment reads all members' commits and mirrors hunt notes; teamlead role says what goes together; COMMANDS.md, README, release note."
outcome-why: "Tickets that are tested, accepted and merged together had no place on the board saying so, so each was hunted and accepted alone."
outcome-resolves: "DoD 1-6 ticked with proofs: one scalar field means two clones lose nothing and a ticket is in one shipment by construction; 'ship rm' takes out blocked-by dependents. Checked concurrency (two clones), error paths (refusal other shipment, exit 3), unusual input (names normalised like tags, rejected tickets not counted), permissions (no new writes outside the ticket store). Whole suite: not run (tests: affected)."
review-summary: "core/worker/worker.go Records: stable sort, the started ticket stays first"
round: 4
back-from: critique
back-by: lane
back-count: 1
review-gaps: "optimize: the web reads shipments only when a ticket is in one (was a board index on every page load); dropped three redundant empty-name checks and one unused variable in HuntPlan. Left: shipmentsOf/idsOf/shortHandles have no existing twin; rest of the diff reuses tag.Normalize, link.Index.Satisfied and the hunt plan."
test-verdict: "fail: bug hunt found 5 blockers in this change"
hunt-verdict: "fail: bughunt done at 7d1447986, 7 change findings, 5 blockers"
---

# Lieferung: Tickets, die zusammen getestet, abgenommen und gemergt werden, tragen ein Feld

## Definition of Done

- [x] 'jaira ship create <name> <id>...', 'add', 'rm', 'ls' und 'show' setzen und zeigen das Feld; ein Ticket ist in hoechstens einer Lieferung; Test
  proof: internal/cli/ship.go:16; TestShipCommandsAndATicketIsInOneShipment (internal/cli/ship_test.go:19)
- [x] Board, 'jaira show', 'list --json' und Web zeigen die Lieferung und wie viele ihrer Tickets fertig sind (2 von 3)
  proof: board: internal/tui/view.go card flag and detail 'ships with'; show/list --json: internal/cli/tickets.go (ships_with, shipment), asserted in ship_test.go:19; web: internal/cli/web_source.go webShipment + BoardCard/TicketCard/TicketDetails.svelte, npm run check and test green
- [x] Zwei Clones, die gleichzeitig Tickets hinzufuegen, verlieren keines; Test
  proof: TestTwoClonesAddingToAShipmentLoseNone (internal/cli/ship_test.go:88)
- [x] Die Teamlead-Rolle sagt, wann Tickets zusammen gehen: gleiche Dateien, eines ohne das andere kaputt, oder mehrere kleine; nie mehr als 5, nie Riskantes mit Harmlosem; der Grund steht als Notiz
  proof: core/role/builtin/jaira-teamlead/SKILL.md:407 '## What goes together'
- [x] Ein Ticket, das haengt oder zurueckkommt, nimmt der Teamlead heraus, die anderen gehen weiter, ausser sie brauchen es (blocked-by); Test
  proof: core/ship/ship.go Dependents; TestShipRmTakesOutWhatNeedsTheTicket (internal/cli/ship_test.go:66)
- [x] docs/COMMANDS.md, core/release/notes/<ID>.md
  proof: docs/COMMANDS.md 'jaira ship' rows; core/release/notes/M9JEDZ.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 07:10 · Sascha** — Teamlead 2026-12-30: one worker carries M9JEDZ and DQTME4 together in the worktree jaira-m9jedz, one branch; each ticket keeps its own checklist and lanes, commits name both ids, 'jaira export <id>' for the second ticket file. Bughunt and review may read the common diff once and are noted on both. Subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 07:38 · Sascha** — waiting: affected tests (background) since 07:38
- **2026-12-30 08:59 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 08:59 · Sascha** — decision (worker 2026-12-30): a shipment is one scalar field 'ships-with' on each ticket, no list file: two clones lose nothing and a ticket is in one shipment by construction. 'At most 5' is a rule of the teamlead role, not enforced. 'ship rm' also takes out the open members blocked-by the removed one. 'jaira hunt <member>' reads the union of the members' commits; hunt notes are mirrored onto the other open members, so the gate is unchanged.
- **2026-12-30 09:00 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:01 · Sascha** — critique: (1) internal/cli/ship.go writeShip checks the lane while writing, so a read-only ticket late in the list leaves a half-written shipment, and the lane sentence sits on shipFree's comment - check all before the first write. (2) internal/cli/workers.go groups the tickets before the room check, so 'no room, exit 3, nothing made' leaves them shipped - group after --check, before the claim.
- **2026-12-30 09:01 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:02 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:02 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:05 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:11 · Sascha** — waiting: bug hunt (background agent) since 09:11
- **2026-12-30 09:15 · Sascha** — bughunt: change: blocker: core/gitrepo/git.go:407 with internal/cli/resume.go:59 - class: a hunt's closing line is copied to shipment members whose code it never read, and the gate narrows the staleness check to the files that line lists (huntedSpecs), so their unread code passes; example: ship A+B, commit a.go for A, note A 'bughunt: done at X ... files: a.go', commit new b.go as feat(B) -> B shows bughunt state ok although 'jaira hunt B' says read whole: b.go. Same for a member whose code sits on another branch: HuntPlan (CommitsForTicket reads HEAD only) lists none of it, the copied line lands on it anyway, and after the merge only A's files are checked. Without the shipment B had no hunt and was refused; ran: scratch board, jaira show B --brief --json -> bughunt {at: X, state: ok}
- **2026-12-30 09:15 · Sascha** — bughunt: change: blocker: internal/cli/workers_continue.go:792 - class: restarting a group worker does not carry the record's also tickets (startOpts gets none, spawn.sh writes a new record without also=); example: the person gives the FIRST ticket back after the cache window -> the group worker is stopped, a new one starts for that ticket alone, the others have no worker and nothing says so; ran: scratch board + fake herdr, record also=B, jaira worker continue A -> tab close t1, new record has no also=
- **2026-12-30 09:15 · Sascha** — bughunt: change: blocker: internal/cli/workers_continue.go:40 - class: a worker record is matched by its first ticket only (r.Handle()), its also tickets are invisible - also workers_continue.go:444 (other clones) and :1045 (continueAfterMove: give-back of B resumes nobody where there is one computer), workers_remote.go:860 and what is published to other computers, workers.go:765-777 (ls title/state/question), spawn.sh:509 ticket_done and reap.sh:434 ticket_of; examples: 'jaira worker continue B' (cold group worker) closes the group worker's tab and starts a new one for B alone on a new branch feat/<b> without the group's work; 'jaira worker ls' shows nothing of B, and a question open on B reads as state idle; ran: scratch board + fake herdr, both (ls/continue); the other places read
- **2026-12-30 09:15 · Sascha** — bughunt: change: blocker: internal/cli/workers.go:313 - class: the guards against a second agent on one ticket are taken for the first ticket only: start claim (workers.go:280/287, spawn.sh:369), noOtherClone (:309), and the also loop ignores f.err so a starter that does not answer counts as gone; examples: 'worker start C B & worker start B' at the same moment opens two tabs, both on B; with the earlier agent of B not answering, 'worker start B' is refused but 'worker start C B' starts; ran: both on a scratch board with fake herdr (two 'tab create', and record also=B while the starter failed)
- **2026-12-30 09:15 · Sascha** — bughunt: change: blocker: internal/cli/ship.go:374 - class: a new group takes the first ticket's handle as name without looking whether a shipment of that name exists, so tickets join a foreign shipment unasked; example: group A B (name a), 'ship rm a A', group A C -> A and C land in B's shipment (shows 3 tickets), B's hunts and notes now mix with theirs; ran: jaira ship group / ship rm on a scratch board
- **2026-12-30 09:15 · Sascha** — bughunt: change: internal/cli/resume.go:64 - class: the note is copied to members one by one after the first write, a failure leaves it on some and the retry appends it again on the ones that have it; example: one member's file behind its ref or unwritable -> 'noted on A, but not on B', running it again puts a second 'bughunt: done' closing line on A, which readHunts counts as another reading toward MaxHuntReads=4; read
- **2026-12-30 09:15 · Sascha** — bughunt: change: internal/cli/workers.go:328 - class: tickets are put into a shipment before the last refusals of a start, so they stay grouped with no worker; example: claimForStart at :332 refuses 'runs_elsewhere' after groupForStart ran; spawn.sh:621 likewise groups before the branch / worktree-setup / git worktree add failures; read
- **2026-12-30 09:15 · Sascha** — hunt report: 7 findings, all change (5 blockers), as notes on M9JEDZ | read: core/ship, internal/cli/ship.go, workers.go and workers_continue.go (the parts on records and start), core/worker, hunt.go, spawn.sh, close-tab.sh, reap.sh in parts, the role texts as diff; other listed files (web, TUI, schema, docs, tests) as diff only, not whole | not checked: the built web bundle index-DC_02WGy.js against its sources, the deleted old bundle, --on / another computer (read only); the commit subject lines were already in my session context at start, I read no ticket
- **2026-12-30 09:15 · Sascha** — bughunt: done at 7d1447986 - first hunt, 7 findings (7 change, 5 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/gitrepo/hunt.go core/release/notes/DQTME4.md core/release/notes/M9JEDZ.md core/role/builtin/jaira-dispatcher/scripts/close-tab.sh core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-role-bughunt/SKILL.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/closetab_test.go core/role/reap_test.go core/role/worker_test.go core/ship/ship.go core/shipped/shipped.sha256 core/ticket/schema.go core/web/ui/dist/assets/index-DC_02WGy.js core/web/ui/dist/index.html core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/entities/ticket/ui/TicketCard.svelte core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/web.go core/worker/worker.go docs/COMMANDS.md internal/cli/flow.go internal/cli/follows_test.go internal/cli/hunt.go internal/cli/resume.go internal/cli/root.go internal/cli/setfields.go internal/cli/ship.go internal/cli/ship_test.go internal/cli/tickets.go internal/cli/web_source.go internal/cli/workers.go internal/tui/model.go internal/tui/view.go
- **2026-12-30 09:16 · Sascha** — testing: bug hunt 7d1447986, 7 change findings (see the bughunt notes on M9JEDZ). Fix at the cause: worker.Records gives one record per ticket a worker carries (so every matcher sees them all); guards and restart take all of them; spawn.sh --also goes through 'jaira worker start'; a closing line is copied only to a member whose code it lists; notes to members are idempotent and written first; a new group never takes an existing shipment's name; grouping is undone when the start fails.
- **2026-12-30 09:16 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:19 · Sascha** — waiting: core/role tests (background) since 09:19
- **2026-12-30 09:44 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:44 · Sascha** — critique: core/worker/worker.go Records sorts per-ticket copies with an unstable sort, so the record a pane is found under need not be the ticket it was started on - use SortStableFunc.
- **2026-12-30 09:44 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
