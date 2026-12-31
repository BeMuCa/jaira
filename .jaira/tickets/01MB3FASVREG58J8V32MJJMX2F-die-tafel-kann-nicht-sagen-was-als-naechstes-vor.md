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
updated-at: 2026-12-31T01:20:28Z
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
review-gaps: "round 3: fix is 2 small call sites and one helper, nothing to remove"
hunt-verdict: "fail: a set call that changes board and suggest checks stale fields; restore looks the ticket up by file name"
test-verdict: "pass: affected tests green, restore of a rejected ticket leaves 5 marked"
round: 4
back-from: testing
back-by: lane
back-count: "0"
---

# Die Tafel kann nicht sagen, was als naechstes vorgeschlagen werden soll

## Definition of Done

- [x] Ein Teamlead kann per CLI erfragen, welches Ticket als naechstes vorzuschlagen ist, und die Antwort beruht auf mehr als dem Alter
  proof: jaira next: internal/cli/flow.go:690; TestSuggestMarkOrdersAndIsLimited
- [x] jaira next und jaira list beruecksichtigen das Ergebnis; Angefangenes wird weiterhin zuerst fertiggemacht
  proof: internal/cli/flow.go sortByProgress; internal/cli/suggest.go:80 markedFirst, internal/cli/tickets.go:678
- [x] die gewaehlte Mechanik macht sichtbar oder verhindert, dass sie durch Ueberbenutzung wertlos wird
  proof: internal/cli/suggest.go:58; core/move/move.go:270 and core/ticket/store.go:763; TestSuggestMarkOrdersAndIsLimited
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/JJMX2F.md
- [x] A mark 'suggest next' on a ticket, at most 5 at once, the sixth is refused and names the five; next/list prefer marked ones among tickets equally far along (decision person 2026-12-30)
  proof: internal/cli/suggest.go:58; TestSuggestMarkOrdersAndIsLimited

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
- **2026-12-31 00:45 · Sascha** — fix after hunt: cause removed, not guarded: the mark is taken off when a ticket is finished (core/move) or rejected (StampRejection), so no way back can exceed 5; marking a finished ticket is refused; --append sets the value. Left: a hand-edited or merged status can still carry a mark.
- **2026-12-31 00:45 · Sascha** — waiting: go test cli/move/ticket (background bbziq5pjb) since 00:45
- **2026-12-31 01:07 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-31 01:08 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-31 01:08 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-31 01:09 · Sascha** — waiting: bug hunt fix check (agent a3f311ffe1f952f05) since 01:09
- **2026-12-31 01:10 · Sascha** — bughunt: change: blocker: core/ticket/store.go:1214 - class: a marked open ticket leaves the count without giving up the mark and comes back unchecked, so more than 5 open tickets carry it; restore (also internal/cli/suggest.go:55 is never asked) and, read only, 'set board=' into a board whose same lane is terminal and back (internal/cli/setfields.go:216); only finish and reject remove the mark; example: 5 marked, archive one, mark a sixth, restore the archived one - 'jaira list' shows 6 [suggest]; ran: jaira set x5 suggest=true, jaira archive, jaira set <6th> suggest=true, jaira restore <file>, jaira list (6 marks, exit 0)
- **2026-12-31 01:10 · Sascha** — hunt report: 1 finding, 1 change (blocker), note on JJMX2F | read whole: core/move/move.go, core/ticket/store.go (lines 100-520 and the filing/listing parts; header and lock code too); as diff since 23ff314d9: the other six files | not checked: two clones merging a finish against a concurrent mark (documented sync limit), only the Suggest tests of internal/cli were run
- **2026-12-31 01:10 · Sascha** — bughunt: done at 607ef19ff - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/move/move.go core/release/notes/JJMX2F.md core/ticket/schema.go core/ticket/store.go core/validate/validate.go docs/COMMANDS.md internal/cli/flow.go internal/cli/setfields.go internal/cli/suggest.go internal/cli/suggest_test.go internal/cli/tickets.go
- **2026-12-31 01:11 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-31 01:14 · Sascha** — second fix: the other ways back to open (restore from archive or logbook, board change landing in a terminal lane) take the mark off too. Ways into/out of 'open': move, reject, restore, board change, delete (no way back) - all covered; hand edits and merges stay.
- **2026-12-31 01:14 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-31 01:14 · Sascha** — waiting: full cli test run (b99ghzls2) and bug hunt fix check (agent) since 01:14
- **2026-12-31 01:19 · Sascha** — bughunt: change: blocker: internal/cli/setfields.go:289-294 (with 222-226 and suggest.go:40,83-89) - class: checks in one 'set' call read the decoded fields (t.Status, t.Board, t.Suggest) that an earlier assignment of the same call has already changed in the document; example: 'jaira set <id> board=short suggest=true', where board short ends in the ticket's lane, marks a finished ticket (exit 0, while the two calls apart are refused with exit 3); on an already marked ticket the board branch removes the mark and suggest=true puts it back without any room check (t.Suggest still true), five others can then be marked, and 'set <id> board=' gives 6 open marks; ran: probe repo with binary of 6bd3e0990 (6 tickets showing suggest true)
- **2026-12-31 01:19 · Sascha** — bughunt: change: blocker: internal/cli/archive.go:162-165 (dropSuggest, suggest.go:99-101) - class: the restored file is looked up again by the id guessed from its file name instead of being read at dst, and every ticket is looked up, marked or not; example: an archived or logged ticket file renamed by hand (note.md) - 'jaira restore note.md' moves it back and then exits 5 'is back on the board, but its suggest mark could not be taken off: ticket: not found: note', also with no mark (exit 0 before this change); a name whose first part is a prefix or suffix of another ticket's id would take that ticket's mark instead (read); ran: jaira archive <id>; mv .jaira/archive/<file> .jaira/archive/note.md; jaira restore note.md (exit 5)
- **2026-12-31 01:19 · Sascha** — hunt report: 2 findings, both change and blocker, notes on JJMX2F | read whole: internal/cli/archive.go; as a diff: suggest.go, setfields.go, suggest_test.go, COMMANDS.md, release note, plus restore/load/mutate in core/ticket/store.go | not checked: restore on a board shared over a remote (ref newer than file, push failing), by reading only; no test run, probes used a built binary; nothing of the ticket was read
- **2026-12-31 01:19 · Sascha** — bughunt: done at 6bd3e0990 - fix check, 2 findings (2 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/move/move.go core/release/notes/JJMX2F.md core/ticket/schema.go core/ticket/store.go core/validate/validate.go docs/COMMANDS.md internal/cli/archive.go internal/cli/flow.go internal/cli/setfields.go internal/cli/suggest.go internal/cli/suggest_test.go internal/cli/tickets.go
- **2026-12-31 01:20 · Sascha** — decision (worker 2026-12-31): third send-back from testing. Both blockers are mistakes in how my code reads a ticket, not the limit design: (1) the suggest branch reads the decoded struct, stale after an earlier assignment of the same call (my optimize round introduced it) -> read the document as it now stands; (2) restore guesses the id from the file name -> read the restored file itself and act only when it carries the mark. The limit stays as the person decided (DoD 5 not weakened).
- **2026-12-31 01:20 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
