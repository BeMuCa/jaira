---
id: 01MB3FASVREG58J8V32MJJMX2F
title: "Die Tafel kann nicht sagen, was als naechstes vorgeschlagen werden soll"
status: optimize
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein Teamlead kann jaira fragen, welches Ticket vorzuschlagen ist, wenn Haende frei werden, und bekommt eine Antwort, die nicht bloss 'das aelteste' lautet"
context: |-
  Unter frischen, gleich weit gekommenen Tickets gewinnt heute das aelteste (sortByProgress, internal/cli/flow.go). Ein Prioritaetsfeld gibt es nicht; blocked-by und follows meinen anderes.
  Offen, vom Menschen zu entscheiden (Mechanik):
  1) (empfohlen) binaeres Kennzeichen 'suggest' am Ticket, von jaira auf 5 begrenzt; das sechste wird abgelehnt und nennt die fuenf.
  2) dasselbe ohne Grenze, nur die Anzahl wird gezeigt.
  3) eine geordnete Liste in eigener Datei im Repo, geteilt ueber git.
  Warum keine Skala hoch/mittel/niedrig: nach Wochen ist alles hoch. Nicht Teil davon: Angefangenes zuerst bleibt.
  War Teil 3AASF5 des Sammeltickets FPR3Z9 und wurde dort herausgenommen.
definition-of-done: "Ein Teamlead kann per CLI erfragen, welches Ticket als naechstes vorzuschlagen ist, und die Antwort beruht auf mehr als dem Alter"
tags:
  - cli
blocked-by: []
related: []
follows: 01MB2W3TMA85KDKAKYQDFPR3Z9
commits: []
created-at: 2026-12-30T12:38:21Z
updated-at: 2026-12-31T00:30:43Z
question: ""
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-31T00:00:08Z"
claimed-by: NVV6MG-795709
claimed-at: 2026-12-31T00:00:22Z
executed-by: sonnet-5-6 medium
outcome-what: "New ticket field suggest: 'jaira set <id> suggest=true'; next and list put marked tickets ahead of those equally far along; a sixth mark is refused and names the five."
outcome-why: Among fresh tickets only age decided what to propose next.
outcome-resolves: "DoD 1-5: next/list use the mark, started work stays first, limit of 5 keeps it meaningful, release note written."
review-summary: none
---

# Die Tafel kann nicht sagen, was als naechstes vorgeschlagen werden soll

## Definition of Done

- [x] Ein Teamlead kann per CLI erfragen, welches Ticket als naechstes vorzuschlagen ist, und die Antwort beruht auf mehr als dem Alter
  proof: jaira next: internal/cli/flow.go:690; TestSuggestMarkOrdersAndIsLimited
- [x] jaira next und jaira list beruecksichtigen das Ergebnis; Angefangenes wird weiterhin zuerst fertiggemacht
  proof: internal/cli/flow.go sortByProgress (precedence, then unworked, then mark); internal/cli/tickets.go:678
- [x] die gewaehlte Mechanik macht sichtbar oder verhindert, dass sie durch Ueberbenutzung wertlos wird
  proof: internal/cli/suggest.go checkSuggestRoom: the sixth is refused; TestSuggestMarkOrdersAndIsLimited
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/JJMX2F.md
- [x] A mark 'suggest next' on a ticket, at most 5 at once, the sixth is refused and names the five; next/list prefer marked ones among tickets equally far along (decision person 2026-12-30)
  proof: internal/cli/suggest.go:50; TestSuggestMarkOrdersAndIsLimited

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 13:11 · Sascha** — answer (the person, 2026-12-30): a mark on the ticket, at most 5; a sixth is refused.
- **2026-12-30 13:22 · Sascha** — Entscheidung der Person vom 2026-12-30 (steht als answer-Notiz auf FPR3Z9, 13:11): Kennzeichen am Ticket, hoechstens 5; das sechste wird abgelehnt.
- **2026-12-30 23:59 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-31 00:00 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-31 00:12 · Sascha** — waiting: go test cli/ticket/validate (background bm4bvcd51) since 00:12
- **2026-12-31 00:13 · Sascha** — waiting: full internal/cli package run (background bys0eci3s; first run hit go's 10 min timeout under load) since 00:13
- **2026-12-31 00:30 · Sascha** — decisions (worker, none needed a person): set with 'jaira set <id> suggest=true' (like stop-after-fix), no new command; counted over all boards of the repo, terminal and rejected tickets free their place; in next the mark ranks after lane and 'still owes the lane output', before age. TUI and web show nothing of it (not asked). Two clones can exceed 5 before a sync; no server can stop that.
- **2026-12-31 00:30 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:30 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:30 · Sascha** — critique: none; the extra ticket.Decode in the suggest branch is left to optimize.
