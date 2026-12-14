---
id: 01M5ZJ5128A90Z67PZ2YHPFD7D
title: jaira create --milestone legt das Ticket gleich in einen Milestone
status: testing
ready: true
creator: BeMuCa
goal: "jaira create nimmt --milestone <name> an und traegt das neue Ticket in die Milestone-Datei ein, wie jaira milestone add es taete; ein unbekannter Name wird mit Exit 3 abgelehnt und nennt jaira milestone ls."
context: |-
  Was schief ist: jaira create hat kein --milestone (jaira create --help, 27.10.2026); wer ein Ticket in einen Milestone will, braucht einen zweiten Aufruf jaira milestone add und muss sich die ID merken (Feedback L321/L330/O20).
  Heute: milestone add funktioniert; create kennt --tag, --parent, --follows, --board, aber keinen Milestone.
  Beim Filen von 15 Tickets am 27.10. hiess das 15 create plus ein add mit 15 IDs - geht, aber jeder Agent-Brief muss es erklaeren.
  Nicht gewollt: Milestone anlegen aus create heraus; der Name muss existieren.
definition-of-done: "jaira create <titel> --milestone <name> traegt das Ticket in <name>-<ID>.md ein; jaira milestone ls zaehlt es"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-10-27T20:52:10Z
updated-at: 2026-12-14T00:08:36Z
assignee: BeMuCa
updated-by: Berk
claimed-by: fix-HPFD7D
claimed-at: 2026-12-14T00:04:58Z
outcome-what: "in the rare race where the milestone is renamed meanwhile, the create --json milestone_error now carries the reworded cause, not the refusal advising 'milestone create'"
outcome-why: "that advice would have started a second milestone; the human-readable warning was already right, the JSON was not"
outcome-resolves: msErr = cause; test TestCreateWithMilestoneLostMeanwhileAdvisesNoMilestoneCreate
review-summary: "none — round 3 (1dc56e4c7) only rewords the post-create warning; the shape from rounds 1-2 stands (see the critique summaries before). The repeated reason check is optimize's to fold."
review-gaps: "Folded the reason check repeated in create's warning and createMilestoneRefusal into noSuchMilestone (internal/cli/milestones.go), dropping the errors import it had added to tickets.go. Nothing else removed: editMilestone has three callers, msErr two readers."
test-verdict: "fail (third testing round): gates gofmt/vet/build green at bdb300cb5 (go test not run, house rule); DoD 1-4 verified in the tree and on scratch boards; parallel creates all land; every non-zero exit wrote nothing; hunt round 3 found one non-blocking wording edge in --json"
hunt-verdict: "fail: 1 change finding, not a blocker: with --json the lost-milestone warning's error and milestone_error still carry the raw refusal text advising 'jaira milestone create <name>'"
round: 4
back-from: human
back-by: person
back-count: 1
question: "Testing would send HPFD7D back a third time (rule: a person decides). Round-3 hunt finding, not a blocker: in the rare race where the milestone is renamed between create's check and its write, the --json warning field 'error' and payload 'milestone_error' still carry the raw refusal ('jaira milestone create <name> starts it'); text mode already says '\"m\" was renamed or removed meanwhile'. Options: (1, recommended) one more round: put the same reworded cause into the JSON fields (one-line change, msErr = cause), then critique/optimize/testing and review; (2) accept as is - it is advice text on a race path, exit code and ticket state are right - and go on to review; (3) drop the warning detail entirely and keep only 'error' = reason code. Losses of the loop so far: rounds 2 and 3 were each one-wording fix of the round before."
---

# jaira create --milestone legt das Ticket gleich in einen Milestone

## Definition of Done

- [x] jaira create <titel> --milestone <name> traegt das Ticket in <name>-<ID>.md ein; jaira milestone ls zaehlt es
  proof: internal/cli/tickets.go:426 (editMilestone, the write extracted from milestone add); TestCreateWithMilestonePutsTheTicketInOrRefusesWholly; scratch board: 'CTJVBM added to "q4"', milestone ls shows q4 3 ticket(s)
- [x] Ein unbekannter Name wird mit Exit 3 abgelehnt; ein Name, den zwei Dateien tragen, wie bei milestone add
  proof: internal/cli/tickets.go:307 pre-check before s.Create + internal/cli/milestones.go createMilestoneRefusal (no_such_milestone -> exit 3); ambiguous/filed keep add's exit-3 refusals; TestCreateWithMilestonePutsTheTicketInOrRefusesWholly; scratch: 'nope' exit 3, 'dup' exit 3 naming both forms, filed exit 3, no ticket written
- [x] Die Hilfe von create und der Agent-Block nennen --milestone
  proof: internal/cli/tickets.go:221 (Long) and the --milestone flag line; core/board/announce.go:78, CLAUDE.md and AGENTS.md carry the same lines (checked against 'jaira update' output on a copy)
- [x] Release-Notiz in core/release/notes/<ID>.md
  proof: core/release/notes/HPFD7D.md:1

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-23 01:11 · BeMuCa** — Open decisions counted before the plan: none for the person. Settled: (1) exit code for an unknown name is 3 (ExitValidation) as the DoD says, although 'milestone add' answers the same case with 5 (ExitNotFound, no_such_milestone) - create re-codes only that one refusal, same message; (2) the milestone is checked BEFORE the ticket file is written, with the same milestone.Edit path and a no-op edit, so a refused create writes nothing; (3) the add itself goes through the helper extracted from editMembers (milestone add), no second write path.
- **2026-11-23 01:14 · BeMuCa** — Four categories checked in in-progress: concurrency - check and add both run under milestone.Edit's lock; a milestone removed between them is reported after the create with the handle and the add line to run. Error paths - that post-create failure now runs after tags/plugins so the ticket is complete. Unusual input - bad name exit 2 via milestoneKey, empty --milestone is no flag, name-ID and ID forms work (manual). Permissions - nothing new trusted. go test NOT run (house rule); test compiled via go vet.
- **2026-11-23 01:16 · BeMuCa** — bughunt: change: blocker: internal/cli/tickets.go:419-426 (with createMilestoneRefusal, internal/cli/milestones.go:522) - class: a failure after the ticket is written returns the same exit code and reason as the refusal before anything is written; the --help text says exit 3 means nothing was written, so a caller that branches on the code (or on --json error.reason) cannot tell a refused create from a created one, and a retry files a duplicate. --json also gives no ticket id field, only the id inside the message. example: the milestone is renamed, filed or deleted between the check at tickets.go:300 and the add at :420; the ticket stands on disk and create exits 3, reason no_such_milestone. ran: scratch board without remote, 60x 'jaira create rN --milestone m' while another loop ran 'jaira milestone rename m n; rename n m' 150 times: 25 of 60 printed 'created XXXXXX, but it is in no milestone' with exit 3, and 47 ticket files were on disk afterwards. Reason for blocker: wrong result - the exit code contract the help states is broken. Needs a concurrent rename/logbook, so weigh it against that.
- **2026-11-23 01:16 · BeMuCa** — bughunt: change: internal/cli/tickets.go:295 - class: an explicitly given --milestone whose value is empty or only whitespace is dropped without a word; example: --milestone "  " (or an unset shell variable, --milestone "$M") creates the ticket in no milestone and exits 0, while every other name that is not a milestone refuses with exit 3. ran: jaira create a --milestone '  ' on a scratch board (exit 0, ticket written, no milestone). Not a blocker.
- **2026-11-23 01:16 · BeMuCa** — bughunt: done at 2a27f8afd - 2 findings (2 change, 1 of them blocker; 0 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/board/announce.go core/release/notes/HPFD7D.md internal/cli/milestones.go internal/cli/milestones_test.go internal/cli/tickets.go
- **2026-11-23 01:17 · BeMuCa** — Round 2 fix for both bughunt findings: (1) a milestone that goes away between check and add is now a stderr warning (warnRef, JSON: ticket/milestone/error) plus milestone_error in the --json payload, and create exits 0 - the ticket is written, and a non-zero code would make a retry file it twice. Chosen over a distinct non-zero code because the create did succeed and a caller must not repeat it. (2) --milestone is checked when the flag is Changed, so a blank value goes through milestoneKey and refuses with exit 2 (bad_milestone), as 'milestone add ""' does, nothing written.
- **2026-11-23 01:18 · BeMuCa** — Round 2 verified on a scratch board: 40 creates --milestone m against 100 rename m<->n loops: 35 exit 0 (35 ticket files), 5 exit 3 with no file, 6 of the 35 warned 'was created but is in no milestone' (29 in milestone) - every non-zero exit wrote nothing. Blank --milestone '  ' and '' exit 2, no file.
- **2026-11-23 01:20 · BeMuCa** — bughunt: change: internal/cli/tickets.go:433 (help text :224) - class: the remedy in the 'created but is in no milestone' warning names the milestone by the name the user typed, which by construction no longer resolves in every case that reaches this path (renamed, filed, removed), so the command it tells you to run always fails; example: create --milestone r1 while r1 is renamed to r3 -> warning says run 'jaira milestone add r1 <id>' -> that exits 5 and its own message then suggests 'jaira milestone create r1', which starts a second milestone under the old name (what the comment at tickets.go:291-295 says create must not invite); not a blocker - the ticket stands, exit 0 is consistent and milestone_error is set; ran: 40 creates against a rename loop on a scratch board (29 in milestone, 6 exit 0 + milestone_error + stderr warning, 5 exit 3 with no ticket - all consistent), then 'milestone rename r1 r3; milestone add r1 <id>' (exit 5)
- **2026-11-23 01:20 · BeMuCa** — bughunt: done at a7310e36b - 1 finding (1 change, not a blocker; 0 pre-existing) in 2 modules, follow-up hunt since 2a27f8afd (diff of internal/cli/tickets.go and internal/cli/milestones_test.go, with editMilestone/editRefusal/milestone.Edit/saveAll/warnRef followed); concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/board/announce.go core/release/notes/HPFD7D.md internal/cli/milestones.go internal/cli/milestones_test.go internal/cli/tickets.go
- **2026-11-23 01:21 · BeMuCa** — Round 3 fix for the round-2 hunt finding: the warning no longer tells the reader to 'milestone add' the vanished name, nor repeats the refusal's 'milestone create <name>' advice: for no_such_milestone it says '"m" was renamed or removed meanwhile', otherwise it quotes the refusal (filed, ambiguous after a rename); then 'jaira milestone ls' and 'jaira milestone add <name> <id>'. The full refusal stays in the JSON warning and milestone_error. Verified: 40 creates vs rename loop, 17 warnings, all in the new wording. The round-2 hunt notes were written locally only (ref said HPFD7D was written first by the worker); they ride in this commit's ticket file.
- **2026-11-23 01:23 · BeMuCa** — bughunt: change: internal/cli/tickets.go:435-442 - class: the lost-milestone warning is reworded only for text output; with --json the stderr warning's "error" and the payload's "milestone_error" (tickets.go:435, :455) still carry editRefusal's raw no_such_milestone text, whose advice 'jaira milestone create <name> starts it' is exactly the second-milestone hazard the new comment at :431-434 says it avoids - so an agent, the main --json reader, is still told to create it; example: create --milestone m1 --json racing 'milestone rename m1 m2' gives exit 0 and {"error":"no milestone \"m1\" on this board — 'jaira milestone ls' lists them, 'jaira milestone create m1' starts it",...}; ran: 30 creates against a rename loop on a scratch board (4 warnings with that text in --json, text mode shows the new wording); not a blocker (advice, no wrong result)
- **2026-11-23 01:23 · BeMuCa** — bughunt: done at bdb300cb5 - 1 finding (1 change, not a blocker; 0 pre-existing) in 2 modules, follow-up hunt since a7310e36b (diff of internal/cli/tickets.go and internal/cli/milestones.go, with editMilestone/editRefusal/warnRef followed); concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/board/announce.go core/release/notes/HPFD7D.md internal/cli/milestones.go internal/cli/milestones_test.go internal/cli/tickets.go
- **2026-12-14 00:01 · Berk** — Berk 14.12.2026 im Chat (accept all): Option 1, eng. Nur die eine Zeile (msErr = cause), damit --json im Rename-Rennen nicht mehr 'milestone create' raet; danach direkt testing und review, kein neuer critique/optimize-Durchlauf.
