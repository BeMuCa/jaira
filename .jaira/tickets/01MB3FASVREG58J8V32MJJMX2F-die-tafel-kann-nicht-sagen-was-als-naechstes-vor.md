---
id: 01MB3FASVREG58J8V32MJJMX2F
title: "Die Tafel kann nicht sagen, was als naechstes vorgeschlagen werden soll"
status: in-progress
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
updated-at: 2026-12-31T00:43:47Z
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
review-gaps: "removed: a dead Rejected check (List drops rejected tickets) and an extra ticket.Decode; kept: suggestLock as its own helper, the sort both of the list rows and of the printed table (two output paths)"
hunt-verdict: "fail: the limit of 5 can be exceeded by bringing a finished or rejected ticket back; list honours the mark across lanes; --append breaks it"
test-verdict: "pass: build, affected tests green, sixth refused, two writers: one refused (rc 3), broken ticket file does not block"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Die Tafel kann nicht sagen, was als naechstes vorgeschlagen werden soll

## Definition of Done

- [x] Ein Teamlead kann per CLI erfragen, welches Ticket als naechstes vorzuschlagen ist, und die Antwort beruht auf mehr als dem Alter
  proof: jaira next: internal/cli/flow.go:690; TestSuggestMarkOrdersAndIsLimited
- [x] jaira next und jaira list beruecksichtigen das Ergebnis; Angefangenes wird weiterhin zuerst fertiggemacht
  proof: internal/cli/flow.go sortByProgress (precedence, unworked, mark); internal/cli/tickets.go:678
- [x] die gewaehlte Mechanik macht sichtbar oder verhindert, dass sie durch Ueberbenutzung wertlos wird
  proof: internal/cli/suggest.go checkSuggestRoom: the sixth is refused; TestSuggestMarkOrdersAndIsLimited
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/JJMX2F.md
- [x] A mark 'suggest next' on a ticket, at most 5 at once, the sixth is refused and names the five; next/list prefer marked ones among tickets equally far along (decision person 2026-12-30)
  proof: internal/cli/suggest.go:54; TestSuggestMarkOrdersAndIsLimited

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
- **2026-12-31 00:35 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-31 00:36 · Sascha** — waiting: bug hunt (agent a3bbfe8ccee823469) since 00:36
- **2026-12-31 00:43 · Sascha** — bughunt: change: blocker: internal/cli/suggest.go:44-55 - class: the limit of 5 is checked only by "jaira set suggest=true", while the count excludes finished and rejected tickets that keep the mark, so any way back to open exceeds it unchecked (move out of done; jaira restore of a rejected or filed ticket; checkSuggestRoom also ignores the lane of the ticket being marked, so marking a finished one is refused at 5); example: 5 marked, one set to done, a sixth marked, the done one moved to in-progress -> 6 open marked; reject, mark another, restore -> again above 5; ran: scratch board without remote (done set by hand in the file), jaira move <id> --to in-progress (exit 0) and jaira restore .jaira/archive/<file> (exit 0), 6 open marked each time
- **2026-12-31 00:43 · Sascha** — bughunt: change: internal/cli/tickets.go:595 - class: the mark is honoured without regard to the lane of the ticket; example: "jaira list --json" sorts every marked ticket ahead of all others, a finished or backlog one before in-progress work, although the release note says "ahead of tickets equally far along"; a finished ticket also keeps "[suggest]" in the Done group of list (tickets.go:677, 694) and "suggested next" in show (tickets.go:912) after it has freed its place; ran: marked ticket with status done -> first element of list --json, listed with [suggest] under Done
- **2026-12-31 00:43 · Sascha** — bughunt: change: internal/cli/setfields.go:268 - class: --append glues old value and new before the closed-set check; example: "jaira set <id> suggest= --append" on a marked ticket prints Updated, exit 0, and the mark stays; "suggest=true --append" on a marked ticket is refused with got "true\ntrue" (exit 2); ran: both commands on a scratch board
- **2026-12-31 00:43 · Sascha** — hunt report: 3 findings, all change (1 blocker), notes on JJMX2F | read: the diff of all listed files, suggest.go and its test, and the paths around the hunks (fieldChange, set, list, next/sortByProgress, store list/mutate/lock); the large files were not read end to end | checked: 10 parallel marks on one tree and on two worktrees of a shared board gave exactly 5; not checked: the TUI and jaira web ordering, two clones syncing, the existing tests were not run
- **2026-12-31 00:43 · Sascha** — bughunt: done at 23ff314d9 - first hunt, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/JJMX2F.md core/ticket/schema.go core/validate/validate.go docs/COMMANDS.md internal/cli/flow.go internal/cli/setfields.go internal/cli/suggest.go internal/cli/suggest_test.go internal/cli/tickets.go
- **2026-12-31 00:43 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
