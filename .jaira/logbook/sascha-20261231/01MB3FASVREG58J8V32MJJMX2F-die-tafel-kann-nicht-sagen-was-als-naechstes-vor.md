---
id: 01MB3FASVREG58J8V32MJJMX2F
title: "Die Tafel kann nicht sagen, was als naechstes vorgeschlagen werden soll"
status: done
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
commits:
  - 8edacdcaa919d2e75235bc479f50a0f22657a8b2
  - 23ff314d9782c480784161425471c17fb6d7cde3
  - 607ef19ff2ca93b52cd34a89019ede29a3d17add
  - 6bd3e0990742ff7bcb0e0a1454fec4873500ef2a
  - 98c7e2fe3be5e9f7a5dd982cf7b594c08b7b08c7
  - 81f271e2d59d499f231816243567d3b80393a00d
  - c554868ac3df5773addf688bf0a1365f5bbee3aa
created-at: 2026-12-30T12:38:21Z
updated-at: 2026-12-31T02:33:01Z
question: ""
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-31T00:00:08Z"
claimed-by: NVV6MG-2436852
claimed-at: 2026-12-31T01:58:06Z
executed-by: sonnet-5-6 medium
outcome-what: "New ticket field suggest: 'jaira set <id> suggest=true'; next and list put marked tickets ahead of those equally far along; a sixth mark is refused and names the five."
outcome-why: Among fresh tickets only age decided what to propose next.
outcome-resolves: "DoD 1-5: next/list use the mark, started work stays first, limit of 5 keeps it meaningful, release note written."
review-summary: "Delta review from 98c7e2fe3 (7 lines): a ticket template can no longer preset the suggest mark, so new tickets cannot exceed the limit of 5. As a whole the change adds 'jaira set <id> suggest=true' for at most 5 open tickets; a sixth is refused and names the five; next and list put marked tickets first among those in the same lane; finishing, rejecting or restoring takes the mark off."
review-gaps: |-
  note: limit: two clones that write the same ticket before a sync can exceed 5 (mark vs. finish/reject merge; restore judges the file, not a newer mark on the ref) - teamlead decision 2026-12-31: known limit
  note: limit: a status changed by hand edit or merge can leave a mark on a finished ticket
  note: limit: TUI and web neither show the mark nor order by it; the criteria ask for next and list only
hunt-verdict: "pass: stop-after-fix, no hunt in round after review; earlier hunts done at 98c7e2fe3"
test-verdict: "pass: template and suggest tests green after the fix-now change (stop-after-fix)"
round: 5
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: all five criteria are met; the fix-now edge is closed (managedField, with a test line); no blocker. Touched tests green; the whole suite was not run (tests: affected)."
review-round: 5
review-verdict-gaps: |-
  note: limit: two clones that write the same ticket before a sync can exceed 5 (mark vs. finish/reject merge; restore judges the file, not a newer mark on the ref) - teamlead decision 2026-12-31: known limit
  note: limit: a status changed by hand edit or merge can leave a mark on a finished ticket
  note: limit: TUI and web neither show the mark nor order by it; the criteria ask for next and list only
review-check: |-
  1. cd ~/projects/.worktrees/jaira-jjmx2f && go build -o /tmp/jj ./cmd/jaira && git init -q /tmp/jj-board && cd /tmp/jj-board && /tmp/jj init && for i in 1 2 3 4 5 6; do /tmp/jj create t$i --goal g --context c --dod d --assignee me; done && /tmp/jj list   (you see six tickets t1..t6)
  2. /tmp/jj set <handle of t6> suggest=true && /tmp/jj list   (t6 is first and shows [suggest])
  3. /tmp/jj next   (it names t6, not the oldest t1)
  4. run "/tmp/jj set <handle> suggest=true" for t1, t2, t3, t4   (each says Updated)
  5. /tmp/jj set <handle of t5> suggest=true   (refused; the five marked tickets are named)
  6. /tmp/jj set <handle of t6> suggest=   then repeat step 5   (now it says Updated)
stop-after-fix: "true"
given-back: 0 before round 5
accepted-while-away: "2026-12-31T02:04:21Z"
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
- **2026-12-31 01:23 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-31 01:24 · Sascha** — waiting: fourth bug hunt reading (agent) and cli test run since 01:24
- **2026-12-31 01:26 · Sascha** — hunt report: 0 findings | read as a diff since 6bd3e0990 (archive.go, setfields.go, suggest.go, suggest_test.go) with the functions around each hunk, RestoreFrom/unreject and Mutate; ran TestSuggest and a shared scratch board (limit, archive/restore, combined board and mark sets, mark on the ticket ref) | the view from a second clone not checked (scratch clone had no board); restore of a renamed file only by the test; I saw no ticket text, but the launcher context carried the worker start line with the id
- **2026-12-31 01:26 · Sascha** — bughunt: done at 98c7e2fe3 - fix check, 0 findings (0 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/move/move.go core/release/notes/JJMX2F.md core/ticket/schema.go core/ticket/store.go core/validate/validate.go docs/COMMANDS.md internal/cli/archive.go internal/cli/flow.go internal/cli/setfields.go internal/cli/suggest.go internal/cli/suggest_test.go internal/cli/tickets.go
- **2026-12-31 01:26 · Sascha** — waiting: closing bug hunt (agent) and cli test run since 01:26
- **2026-12-31 01:30 · Sascha** — bughunt: change: blocker: core/move/move.go:269 - class: the mark is given up only by the write that finishes (or rejects) the ticket, so a mark made concurrently elsewhere survives the three-way merge (core/merge/merge.go mergeScalar; same for core/ticket/store.go:763 StampRejection and internal/cli/setfields.go:223); example: clone B moves T to done while offline, clone A sets suggest=true on T, B sends: T is done with suggest=true on both, shown as [suggest] under Done; A then marks 5 others (all accepted) and reopens T: 6 open marked tickets; ran: scratch build, two clones and a bare remote (done lane without its commit/DoD gates); limit: needs two writers on the same ticket before a sync
- **2026-12-31 01:30 · Sascha** — bughunt: change: blocker: internal/cli/suggest.go:112 - class: restore judges the restored FILE, not the ticket's newest state, so a mark that is only on the ref stays; example: A archives T, B (T still on its board) sets suggest=true, A does not see it in list and marks 5 others, then 'jaira restore <file>' (exit 0): 6 open marked tickets, against the release note's 'a restored ticket gives its mark up'; ran: scratch build, two clones and a bare remote; limit: needs a second writer marking an archived ticket
- **2026-12-31 01:30 · Sascha** — hunt report: 2 findings, both change and blocker, both reproduced; notes on JJMX2F | read: the whole diff of core and internal, suggest.go and suggest_test.go whole, the functions around each hunk and their callers (setfields fieldChange, Store.Mutate/RestoreFrom/List, move, next/list, web SetAssignee, merge scalar rule) rather than every large file line by line | not checked: the same restore case between two worktrees of one clone, and the merge case through the git merge driver (read only); no test suite run, only a scratch build
- **2026-12-31 01:31 · Sascha** — bughunt: done at 98c7e2fe3 - closing hunt, 2 findings (2 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/move/move.go core/release/notes/JJMX2F.md core/ticket/schema.go core/ticket/store.go core/validate/validate.go docs/COMMANDS.md internal/cli/archive.go internal/cli/flow.go internal/cli/setfields.go internal/cli/suggest.go internal/cli/suggest_test.go internal/cli/tickets.go
- **2026-12-31 01:31 · Sascha** — limit of four readings. Open blockers (both from the closing hunt at 98c7e2fe3): (1) mark set in clone B while clone A finishes/rejects the ticket survives the merge; (2) 'restore' judges the restored file, so a mark that is only on the ref stays. Not a wrong DoD and not a loop on my own edits: both need two offline writers, which git-only sync cannot prevent. Options: 1 (recommended) keep as a known limit, nothing changes; 2 one more correction for (2) only (a few lines in internal/cli/suggest.go: ask the ticket's newest state, not the file), (1) stays a limit; 3 drop the limit of 5 (needs the person, DoD 5 is their decision).
- **2026-12-31 01:31 · Sascha** — decision (teamlead 2026-12-31): hunt: known limit. More than 5 marks only when two clones write the same ticket before a sync; a git-synced board has no central count. No further reading; go on to review.
- **2026-12-31 01:32 · Sascha** — waiting: cli test run on 98c7e2fe3 (bq4lsbu0b) since 01:32
- **2026-12-31 01:52 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-31 01:52 · Sascha** — waiting: fresh review lane agent since 01:52
- **2026-12-31 01:58 · Sascha** — review: done at 98c7e2fe3
- **2026-12-31 01:58 · Sascha** — review: fix-now: add ticket.FieldSuggest to managedField (internal/cli/tickets.go:444) and a test line: a .jaira/template.md with 'suggest: true' currently creates marked tickets past the limit of 5
- **2026-12-31 01:58 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-31 01:59 · Sascha** — review fix-now closed: template cannot preset suggest (managedField). Lean round: stop-after-fix set by the worker.
- **2026-12-31 01:59 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-31 02:00 · Sascha** — waiting: second fresh review agent since 02:00
- **2026-12-31 02:00 · Sascha** — waiting: second fresh review agent (tab JJMX2F jaira-role-lane, started despite hc send timeout) since 02:00
- **2026-12-31 02:03 · Sascha** — review: done at 81f271e2d
- **2026-12-31 02:03 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-31 02:04 · Sascha** — report: 'jaira set <id> suggest=true' marks a ticket, next/list put it first among equally far ones, at most 5 | signoff, context 228k of 1000k, cache warm 60 min | open: acceptance; known limit (two clones can exceed 5, teamlead decision); whole suite: not run yet
jaira: JJMX2F todo -> signoff · branch: feat/jjmx2f · commits: 8edacdcaa..81f271e2d (6) · gates: ok · notes: 3 · verdict: accept: all five criteria met, no blocker; whole suite not run
- **2026-12-31 02:04 · Sascha** — accepted by the teamlead, the person was away
- **2026-12-31 02:04 · Sascha** — teamlead 2026-12-31: accepted with the last hunt at 98c7e2fe3; the 4-line fix 81f271e2d after it (template cannot preset the mark) was read by the review only, not by a hunt.
