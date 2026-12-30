---
id: 01MB271VQCJADE0AW0MWPK12K2
title: "Ein Ticket auf dem Board uebergeben, mit einer Nachricht an den Empfaenger"
status: testing
ready: true
creator: Berk
goal: "Wer ein Ticket an jemanden abgibt, kann das direkt auf dem Board tun und einen Satz dazu schreiben, den der Empfaenger bei der Uebergabe liest."
context: |-
  Berk am 30.12.2026 zum Abschnitt HANDED TO YOU: wie uebergibt man von Hand, und man soll eine Nachricht anhaengen koennen.
  Heute: 'jaira handover <id> <person> --message <text>' kann beides, uebergibt aber immer den ausgecheckten Branch und geht nur im Terminal. Auf dem Board kann man nur das Feld assignee aendern (e), ohne Nachricht.
definition-of-done: "Eine Taste im Ticket und auf der Karte oeffnet ein Fenster: Person aus der Personenliste waehlen, Nachricht (optional), uebergeben oder abbrechen; Test"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T00:54:25Z
updated-at: 2026-12-30T11:26:49Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
claimed-by: 98KPD2-worker
claimed-at: 2026-12-30T10:24:07Z
outcome-what: "H hands a ticket over and T takes one, on a card and in the open ticket, each with an optional message; 'jaira handover --no-branch', 'jaira take --message' and 'jaira pull --steal --message' do it on the command line. The other person reads the message under HANDED TO YOU or TAKEN OVER, and it stays on the ticket."
outcome-why: "A ticket could be handed over only in a terminal and only with the branch, and whoever lost a ticket was never told why."
outcome-resolves: "Each item names its test. Checked myself: concurrency (a ticket that changed hands while the message was typed is left alone; every write under the ticket's lock), error paths (what was typed stays under a refusal), unusual input (line breaks, no people, 26 people in a low window, nobody to tell), permissions (the owner check of Mutate and Pull holds for all new paths; home directories are taken out of the message)."
executed-by: opus-5-6 low
review-summary: none
review-gaps: unexported handMessage. The window of a question and of a handover share askWindow; CLI and board share Store.HandOver and Store.TakeOver.
round: 4
back-from: testing
back-by: lane
back-count: 3
---

# Ein Ticket auf dem Board uebergeben, mit einer Nachricht an den Empfaenger

## Definition of Done

- [x] Eine Taste im Ticket und auf der Karte oeffnet ein Fenster: Person aus der Personenliste waehlen, Nachricht (optional), uebergeben oder abbrechen; Test
  proof: internal/tui/hand_test.go TestHandingATicketOverOnTheBoard, TestHandingOverCanBeCancelled
- [x] Der Empfaenger sieht die Nachricht unter HANDED TO YOU und am Ticket; Test
  proof: internal/tui/hand_test.go TestHandingATicketOverOnTheBoard; internal/cli/handover_test.go TestHandoverWithoutABranch (inbox and show)
- [x] Eine Uebergabe ohne Branch geht auch auf der Kommandozeile mit Nachricht; Test
  proof: internal/cli/handover_test.go TestHandoverWithoutABranch
- [x] Agenten kennen den Befehl: die Rolle jaira sagt, wann man uebergibt und dass eine Nachricht dazugehoert
  proof: core/role/jaira/SKILL.md section Handing a ticket to somebody, and taking one over
- [x] Release-Notiz in core/release/notes/<HANDLE>.md; Hilfe (?) stimmt
  proof: core/release/notes/PK12K2.md; internal/tui/helpmarks_test.go; internal/tui/view.go Change things
- [x] Auch beim Uebernehmen (jaira take, jaira pull --steal und auf dem Board) kann man optional schreiben, warum; die bisher zustaendige Person sieht den Text unter TAKEN OVER und am Ticket; Test
  proof: internal/cli/handover_test.go TestTakingATicketTellsTheHolderWhy; internal/tui/hand_test.go TestTakingATicketOverOnTheBoard

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 01:14 · Berk** — Berk am 30.12.2026: auch beim Uebernehmen eines Tickets soll man optional einen Kommentar hinterlassen, warum.
- **2026-12-30 10:24 · Berk** — decision (worker 2026-12-30): H hands over, T takes, on the card and in the open ticket (h is 'lane left' in the compact view, t the tag legend). The board pushes no branch, since that would block it on the network; 'jaira handover' does. One field, handover-message, holds what was said at the last change of hands in either direction. A message with nobody to read it is not written, and jaira says so. On a board without a remote both keys refuse, as 'jaira handover' and 'jaira take' do.
- **2026-12-30 10:47 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 10:49 · Berk** — waiting: bug hunt (subagent) since 11:49
- **2026-12-30 10:53 · Berk** — bughunt: change: blocker: core/ticket/handover.go:81 (take) and :26 via internal/tui/hand.go:143 (H) - class: a message that starts with a YAML block indicator is written bare by needsQuoting/encodeScalar (core/ticket/frontmatter.go:705-733), so the whole write is refused with "frontmatter is not valid YAML" and nothing changes; example: a message "-", "- tests still red" or "? why" (the quoted forms ": x", "|", "#" work). The new ways in are take --message, pull --steal --message and the H/T window; handover --message and create --goal "- a" hit the same encoder before this ticket, so a fix in encodeScalar covers all. ran: two clones on a bare remote, jaira take <id> --message "- a" and jaira handover <id> bob --no-branch --message "- tests red" (refused)
- **2026-12-30 10:53 · Berk** — bughunt: change: blocker: internal/cli/pull.go:95 with core/refsync/refsync.go:2501 - class: pull --steal --message on a ticket that already has a file here goes to refresh(), which takes nothing over, so TakenFrom is empty: the message is dropped, exit 0, and stderr says "the message was not written: this took the ticket from nobody" although somebody else holds it and still does afterwards; example: bob holds the ticket, alice has its file, alice runs jaira pull <id> --steal --message "need it" and then show still says assignee bob. That --steal does not take a ticket with a file here is older than the ticket (jaira take does work); the lost message and the false reason are new. Same wrong reason at internal/cli/handover.go (take of a ref-only ticket you already hold says "nobody held the ticket"; read only). ran: two clones, as in the example
- **2026-12-30 10:53 · Berk** — bughunt: change: internal/cli/handover.go:62 - class: --no-branch accepts an empty person and removes the assignee; example: jaira handover <id> "" --no-branch (an unset shell variable) prints "Handed X to , without a branch.", exit 0, the ticket has no owner and the note reads "alice handed this ticket to". The branch form did the same before this ticket. ran: two clones, then show has no assignee row
- **2026-12-30 10:53 · Berk** — hunt report: 3 findings (3 change, 2 blockers), notes on PK12K2 | read whole: handover.go, cli/handover.go, pull.go, tui hand.go, settle.go, signoff.go, modal.go; read as diff plus the functions around it: refsync.go, store.go, schema.go, tickets.go, model.go, view.go, the tests, docs, roles (the large files were not read whole) | not checked: no test run; the H/T window was only read, not driven in a terminal; T writes on the last fetched refs (no fetch first, unlike jaira take) and was not raced
- **2026-12-30 10:53 · Berk** — bughunt: done at af9cc769d - first hunt, 3 findings (3 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md core/refsync/refsync.go core/release/notes/PK12K2.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/handover.go core/ticket/schema.go core/ticket/store.go docs/COMMANDS.md internal/cli/handover.go internal/cli/handover_test.go internal/cli/pull.go internal/cli/tickets.go internal/tui/diffpane_test.go internal/tui/hand.go internal/tui/hand_test.go internal/tui/helpmarks_test.go internal/tui/modal.go internal/tui/model.go internal/tui/settle.go internal/tui/signoff.go internal/tui/view.go
- **2026-12-30 10:53 · Berk** — testing: all three findings go back to be fixed
- **2026-12-30 11:07 · Berk** — bughunt: change: blocker: internal/cli/pull.go:97 - class: the new --steal check reads the holder from the local state, which after refresh can be this clone's own unsent write and not what the remote holds; example: grace takes the ticket, ada (not fetched) runs 'jaira set <id> goal=x' while the remote is unreachable, then online 'jaira pull --steal <id> --message m': exit 0, 'the message was not written: the ticket was taken from nobody' + 'was behind its ref and is up to date now' (was/now identical), ada's next show and grace both say assignee grace - not taken, message gone. ran: real binary, two clones, bare remote with set-url to a missing path for the set. 'jaira take' has the same hole at handover.go:168-177 (older code)
- **2026-12-30 11:07 · Berk** — bughunt: change: internal/cli/pull.go:97-102 - class: a ticket rejected on its ref, file still here: --steal now goes on into TakeOver, which refuses; example: grace takes and rejects, ada 'jaira pull --steal <id>' fails with 'ticket: rejected, and off the board (...)' and prints nothing about the file refresh had just brought up, so the hint 'delete this file and pull again' that plain 'pull' prints is lost (without a local file, --steal takes the ticket and takes the rejection off). ran: scratch test in a copy of internal/cli, two clones
- **2026-12-30 11:07 · Berk** — bughunt: change: internal/cli/pull.go:97 and handover.go:128-132 - class: nothing to take over still reports 'taken from nobody'; examples: (1) unassigned ticket with its file here: 'pull --steal <id> --message m' leaves it unassigned (--steal claims only from another person) and says 'the ticket was taken from nobody'; (2) 'take <id> --message m' or 'pull --steal' on a ticket already yours says the same, though nothing was taken. ran: scratch test (1); read (2)
- **2026-12-30 11:07 · Berk** — bughunt: pre-existing: core/ticket/frontmatter.go:718-737 - class: a value with a tab and none of the quoted characters is written bare, and reading it drops the tab (list items too); example: 'jaira set <id> goal=<col1 TAB col2>' stores the tab on the ref, 'jaira show' says col1col2. blame: needsQuoting lines older than the ticket (06a0bc87, 5111da0d). ran: real binary; fuzz over SetScalar/SetList/NewDoc, tab was the only loss beyond a value that is only a line break
- **2026-12-30 11:07 · Berk** — bughunt: pre-existing: core/refsync/refsync.go:2490 and internal/cli/handover.go:179 - class: a ticket somebody moved to done and filed with 'jaira logbook' keeps its ref and can be taken over without a word that it is filed; example: grace moves to done + logbook, ada 'jaira pull --steal <id>' or 'jaira take <id>': exit 0, assignee ada on the ref, grace's copy stays in the logbook naming grace. ran: scratch test, with and without ada's file and with take; same without a local file, so older than this change
- **2026-12-30 11:07 · Berk** — hunt report: 5 findings (3 change, 1 blocker; 2 pre-existing), notes on PK12K2 | read whole: core/ticket/frontmatter.go, frontmatter_test.go; as diff with callers: handover.go, pull.go, handover_test.go, release note, plus refsync pull/refresh and Store.Mutate/TakeOver around them | not checked: did not run the ticket's own test suite; Windows/CRLF behaviour read only; the blank-name refusal was checked for ' ' and '' only
- **2026-12-30 11:07 · Berk** — bughunt: done at 98aedd6df - fix check, 5 findings (3 change, 1 of them blockers, 2 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md core/refsync/refsync.go core/release/notes/PK12K2.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/frontmatter.go core/ticket/frontmatter_test.go core/ticket/handover.go core/ticket/schema.go core/ticket/store.go docs/COMMANDS.md internal/cli/handover.go internal/cli/handover_test.go internal/cli/pull.go internal/cli/tickets.go internal/tui/diffpane_test.go internal/tui/hand.go internal/tui/hand_test.go internal/tui/helpmarks_test.go internal/tui/modal.go internal/tui/model.go internal/tui/settle.go internal/tui/signoff.go internal/tui/view.go
- **2026-12-30 11:08 · Berk** — testing: the three findings of this change go back; root of the class: take and pull --steal each judged the holder from local state. One function for both now, which asks the ref as the remote has it. The two older ones (a tab is lost in a bare value; a ticket filed in a logbook can be taken without a word) stay notes.
- **2026-12-30 11:17 · Berk** — bughunt: change: blocker: internal/cli/handover.go:140 - class: takeHere judges from a local file that an unsent write keeps behind the remote, and refuses only for a different, non-empty holder; every other remote change goes through. Example A: the holder releases, this clone has an unsent 'set context=...', then 'take' or 'pull --steal' exits 0 with 'taken over from grace' and the take is refused on send (assignee empty on both clones afterwards). Example B: the holder rejects the ticket, same unsent write, then 'take' and 'pull --steal' exit 0 ('is yours') and the rejected ticket is sent with the taker as assignee, off the board. Same pattern at internal/tui/hand.go:147, which calls TakeOver with no holder check at all (read only). ran: scratch test in a copy (handOverSetup; grace take, ada fetch, grace release|reject, ada set unsent, ada take|pull --steal, fetch), all 4 reproduce
- **2026-12-30 11:17 · Berk** — bughunt: change: internal/cli/pull.go:103 - class: a --steal that attempts no take falls through to lines written for other outcomes. Example: file here, holder grace rejects, 'pull --steal <id> --message x' exits 0 and prints 'the message was not written: nobody else held the ticket' although grace holds it (also reachable for RefGone, read only); run a second time it prints only that line and 'is already here', with nothing saying it is rejected or not taken (up to 98aedd6df this path was refused with 'rejected, and off the board', as 'take' still is). ran: scratch test in a copy, both runs
- **2026-12-30 11:17 · Berk** — hunt report: 2 findings, 2 change (1 blocker), 0 pre-existing, notes on PK12K2 | read as a diff since 98aedd6df: refsync.go, frontmatter.go, frontmatter_test.go, handover.go, handover_test.go, pull.go, with their callers and callees; no module read whole this round | not run: the TUI take path and the RefGone message (read only), the full test suite; probed and fine: unsent write with unchanged holder, tab and other control characters round-trip
- **2026-12-30 11:17 · Berk** — bughunt: done at 95ddb0d06 - fix check, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md core/refsync/refsync.go core/release/notes/PK12K2.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/frontmatter.go core/ticket/frontmatter_test.go core/ticket/handover.go core/ticket/schema.go core/ticket/store.go docs/COMMANDS.md internal/cli/handover.go internal/cli/handover_test.go internal/cli/pull.go internal/cli/tickets.go internal/tui/diffpane_test.go internal/tui/hand.go internal/tui/hand_test.go internal/tui/helpmarks_test.go internal/tui/modal.go internal/tui/model.go internal/tui/settle.go internal/tui/signoff.go internal/tui/view.go
- **2026-12-30 11:18 · Berk** — testing: finding 1 of the third hunt is the same kind of fault as in the second: 'pull --steal' of a ticket whose file is here judges the holder from this clone's state while a write waits unsent. It goes back; the correction takes that path out instead of adding a check. The count of returns stays as it is.
- **2026-12-30 11:24 · Berk** — waiting: closing hunt over the whole change (subagent) since 12:24. 'jaira hunt' says 0 readings so far although three were made (af9cc769d, 98aedd6df, 95ddb0d06); counted by hand this is the fourth and last.
- **2026-12-30 11:26 · Berk** — bughunt: change: internal/cli/handover.go:177-179 (and :130-132) - class: take states a reason for dropping --message that it has not checked against the remote; example: ada's file holds a write made offline, grace took the ticket meanwhile, 'jaira take <id> --message "need it"' prints 'already yours' + 'the message was not written: there was nobody to tell', exit 0, while the remote names grace. Edge, not a blocker: the wrong 'already yours' itself is older (next note); ran: two scratch clones with a bare remote moved away for the offline 'set'
- **2026-12-30 11:26 · Berk** — bughunt: change: internal/cli/pull.go:69-76 - class: the file_here refusal names 'jaira take' as the way without looking at the ticket's state; example: ticket rejected on its ref with the file here, 'jaira pull --steal <id> --message x' exits 2 'take it over with jaira take', and that take exits 3 'rejected, and off the board' without saying the way back (plain 'jaira pull <id>' says it: delete the file and pull again). Edge, not a blocker: nothing is written or lost; ran: two scratch clones
- **2026-12-30 11:26 · Berk** — bughunt: pre-existing: internal/cli/handover.go:171-183 with core/refsync/refsync.go refresh - class: take judges the holder from a file that holds an unsent write; example: that file names me while grace took the ticket -> 'already yours', exit 0, not taken; file names a third person -> 'taken over from eve', exit 0, then stderr 'was not sent: grace wrote it first' and the takeover and its message go only into outbox/refused; blame: 7711062636, ed1fd67ab3, 24a87925ec (before the ticket); ran: both variants in scratch clones
