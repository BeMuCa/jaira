---
id: 01MAYY5W8QY2FQPEAEN9M9JEDZ
title: "Lieferung: Tickets, die zusammen getestet, abgenommen und gemergt werden, tragen ein Feld"
status: optimize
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
updated-at: 2026-12-30T09:05:31Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T07:11:12Z"
claimed-by: NVV6MG-1678767
claimed-at: 2026-12-30T07:11:35Z
executed-by: sonnet-5-6 medium
outcome-what: "Frontmatter field ships-with (one shipment per ticket), 'jaira ship create/add/rm/ls/show', shipment with 'done of total' on board, show, list --json and web; hunt over a shipment reads all members' commits and mirrors hunt notes; teamlead role says what goes together; COMMANDS.md, README, release note."
outcome-why: "Tickets that are tested, accepted and merged together had no place on the board saying so, so each was hunted and accepted alone."
outcome-resolves: "DoD 1-6 ticked with proofs: one scalar field means two clones lose nothing and a ticket is in one shipment by construction; 'ship rm' takes out blocked-by dependents. Checked concurrency (two clones), error paths (refusal other shipment, exit 3), unusual input (names normalised like tags, rejected tickets not counted), permissions (no new writes outside the ticket store). Whole suite: not run (tests: affected)."
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "optimize: the web reads shipments only when a ticket is in one (was a board index on every page load); dropped three redundant empty-name checks and one unused variable in HuntPlan. Left: shipmentsOf/idsOf/shortHandles have no existing twin; rest of the diff reuses tag.Normalize, link.Index.Satisfied and the hunt plan."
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
