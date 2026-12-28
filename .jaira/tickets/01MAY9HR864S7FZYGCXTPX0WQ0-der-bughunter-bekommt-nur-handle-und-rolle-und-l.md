---
id: 01MAY9HR864S7FZYGCXTPX0WQ0
title: Der Bughunter bekommt nur Handle und Rolle und liest das Ticket nicht vorher
status: critique
ready: true
creator: alex
assignee: alex
goal: Der Jaeger sieht den Code mit frischen Augen.
context: "Rueckmeldung eines anderen Teamleads vom 2026-12-28: der Jaeger liest oft das ganze Ticket, bevor seine Rolle es ihm verbietet, und sagt danach selbst, seine Augen seien nicht frisch. Eine Textsuche findet so eine Bemerkung in bis zu 58 Tickets (nicht alle gelesen)."
definition-of-done: "Die Startzeile in testing-Lane, Worker-, Dispatcher- und Teamlead-Rolle nennt nur Handle und Rolle"
tags:
  - roles
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T12:21:05Z
updated-at: 2026-12-28T21:42:20Z
updated-by: Sascha
claimed-by: NVV6MG-327740
claimed-at: 2026-12-28T19:53:08Z
outcome-what: "Die Startzeile fuer den Jaeger nennt nur Handle und Rolle; die Rolle beginnt mit 'jaira hunt <id>', das Dateien, Commits und Blocker-Regel zeigt und Titel, Ziel, Kontext und Notizen weglaesst."
outcome-why: "Der Jaeger las oft das ganze Ticket, bevor seine Rolle es ihm verbot."
outcome-resolves: Der Jaeger beginnt am Code und kennt die Absicht der Aenderung nicht.
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "none: codeOf replaces the file listing HuntCheck had of its own; the plan's own grep is gone"
test-verdict: "pass: go test core/lane, core/shipped, core/gate, core/move, core/gitrepo, core/role (zwei Haelften) und internal/cli (Hunt, Documented, Brief, Loop, Note) gruen; shipped-history --check und check-ticket-commits gruen; vet gruen; 'jaira hunt' an ESGK5H, PX0WQ0 und sechs alten Tickets gelaufen; ganze Suite: not run yet"
hunt-verdict: "fail: bughunt done at d0f2f4597, 1 blocker (see ESGK5H)"
round: 3
back-from: testing
back-by: lane
back-count: 2
---

# Der Bughunter bekommt nur Handle und Rolle und liest das Ticket nicht vorher

## Definition of Done

- [x] Die Startzeile in testing-Lane, Worker-, Dispatcher- und Teamlead-Rolle nennt nur Handle und Rolle
  proof: Startzeile 'jaira-role-bughunt for <id>. Read that skill first and nothing before it' in core/lane/builtin/27-testing.md, jaira-worker, jaira-dispatcher, jaira-teamlead SKILL.md
- [x] Die Rolle sagt als Erstes, womit der Jaeger beginnt; er bekommt Dateien und Commits ueber einen Befehl, der Ziel, Kontext und Notizen nicht zeigt; Test
  proof: jaira-role-bughunt SKILL.md beginnt mit 'jaira hunt <id>'; internal/cli/hunt.go; TestHuntShowsTheChangeAndNotTheTicket
- [x] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md
  proof: core/shipped/shipped.sha256 und core/shipped/lanes: scripts/shipped-history.sh --check gruen, go test core/shipped core/lane core/role gruen; core/release/notes/PX0WQ0.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 20:46 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 20:47 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 20:47 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 21:02 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 21:16 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 21:17 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 21:17 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 21:30 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 21:42 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
