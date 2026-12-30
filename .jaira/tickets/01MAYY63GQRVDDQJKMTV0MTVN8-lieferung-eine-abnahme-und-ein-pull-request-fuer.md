---
id: 01MAYY63GQRVDDQJKMTV0MTVN8
title: "Lieferung: eine Abnahme und ein Pull Request fuer alle ihre Tickets, auch im Cockpit"
status: optimize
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
updated-at: 2026-12-30T20:34:43Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T19:00:07Z"
claimed-by: NVV6MG-1838849
claimed-at: 2026-12-30T19:00:23Z
outcome-what: "New 'jaira ship branch' (merge commits, no squash, conflict names both tickets) and 'ship accept'; cockpit shows 'N of M accepted', opens one PR for a shipment after its last Accept, has Accept all, takes a given-back ticket out; PR/teamlead role text, docs, release note."
outcome-why: Accept started one PR per ticket although a shipment leaves together.
outcome-resolves: DoD 1-6 ticked with tests; the web page has no Accept all button (its Execute runs through the same cockpit path).
executed-by: sonnet-5-6 medium
review-summary: none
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
