---
id: 01MB2W24NAPKFR4D7RFT13AAMN
title: "Sammel: Rechte und Absicherung (Vollmacht, Human-Gates, Dateinamen)"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Kein Agent kommt an einer Grenze der Person vorbei, und nichts Fremdes landet ungeprueft in einer Zeile zum Kopieren."
context: |
  Zusammengelegt am 2026-12-30 auf Wunsch der Person: was zusammen gemacht werden kann, wird zusammen gemacht (ein Worker, ein Review, ein PR).
  Jeder Teil unten war ein eigenes Ticket; die Punkte der Checkliste tragen seine Nummer.

  ## Q6F93S - Vollmacht: archive und delete nehmen kein fremdes Ticket weg
  Ziel: Unter Vollmacht nimmt auch archive/delete kein Ticket einer anderen Person vom Board.
  Aus dem Review von 33PRAH: internal/cli/archive.go und delete.go rufen nie MayReassign. Mit Vollmacht kann ein Agent per archive oder delete --force das Ticket einer anderen Person wegnehmen.

  ## QF2V5C - bug hunt: Dateinamen in der Abschlusszeile sicher ausgeben
  Ziel: Die Abschlusszeile, die ein Jaeger kopiert, ist auch bei ungewoehnlichen Dateinamen unbedenklich.
  Aus dem Review von H52JTE, Note 'elsewhere' zu internal/cli/hunt.go:72: Dateinamen stehen unveraendert in der Zeile. Zuerst dort nachlesen.

  ## VW1WB1 - requires-human-exit gates can be skipped past, and --force leaves them
  Ziel: A lane with requires-human-exit stops an agent both ways: it cannot be jumped over by moving from an earlier lane to a later one, and --force does not take a ticket out of it.
  Found on the video project's board 'video' (ticket FP1S7A there, follow-up RTZHP0), 2026-10-17.
  What is wrong:
  - requires-human-exit only refuses a forward move OUT of the gate lane (core/gate/gate.go:394). A ticket in an earlier lane can move to any later lane past the gate: on a copy of that board, 'jaira move <id> --to voice' from build exits 0, skipping draft-approval and voice-approval; script → build skips script-approval.
  - The skip check (core/gate/gate.go:433, OutputOwed) only looks at output-produces of the lane being left. A gate lane is non-agentic and produces nothing, so passing it is never refused.
  - 'jaira move --force' overrides the requires-human-exit refusal like any other ('Overrode 1 gate refusal(s)').
  Why it matters: the gate in front of a paid step (ElevenLabs voice) is the reason the board exists; today it holds only for a ticket that actually enters it.
  Ruled out: nothing changed in the video project's lanes can fix this; the board only words it as a rule in a skill.
definition-of-done: "[Q6F93S] archive und delete lehnen unter Vollmacht fremde Tickets ab; Test"
tags:
  - gates
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T07:01:34Z
updated-at: 2026-12-30T10:05:33Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T07:17:03Z"
claimed-by: NVV6MG-1841117
claimed-at: 2026-12-30T07:17:19Z
outcome-what: archive/delete ask the mandate; hunt closing line encodes shell characters; agents can neither --force out of nor walk past a requires-human-exit lane
outcome-why: "an agent must not get past a person's limit"
outcome-resolves: "Q6F93S, QF2V5C, VW1WB1"
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
---

# Sammel: Rechte und Absicherung (Vollmacht, Human-Gates, Dateinamen)

## Definition of Done

- [x] [Q6F93S] archive und delete lehnen unter Vollmacht fremde Tickets ab; Test
  proof: internal/cli/archive.go, delete.go MayReassign; TestOnly... mandate_test.go 'Archiving and deleting'
- [x] [QF2V5C] Dateinamen in der Zeile werden gesaeubert oder zitiert; Test
  proof: core/gitrepo/hunt.go JoinHuntFiles; TestHuntFileNamesCannotRunInAShell
- [x] [VW1WB1] A forward move that passes over a requires-human-exit lane without entering it is refused for a non-interactive caller, with a message naming the gate
  proof: core/gate/gate.go passedHumanLanes; TestHumanExitLaneIsNotWalkedPast
- [x] [VW1WB1] --force does not override the requires-human-exit refusal for a non-interactive caller, or the decision not to is written down with its reason
  proof: core/gate/gate.go Violations.Holds; TestOnlyTheMandateMarksATicket
- [x] [VW1WB1] Tests cover both cases
  proof: core/gate/humanexit_test.go TestHumanExitLaneIsNotWalkedPast (skip and --force)
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/13AAMN.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 07:16 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 07:17 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 07:21 · Sascha** — decision (worker 2026-12-30): VW1WB1 as the ticket context says it: --force opens neither the exit of a requires-human-exit lane nor the walk past it for an agent. Person = terminal, board (ByPerson/Interactive), cockpit/web (JAIRA_PRESSED_BY_PERSON). Consequence: the documented 'agent accepts on the person's spoken word with --force' (skill jaira, role acceptance/signoff, docs/AGENTS.md) ends; those texts are changed with it.
- **2026-12-30 07:33 · Sascha** — waiting: queued test runs (cli+tui, shipped+role+release) since 07:33
- **2026-12-30 07:34 · Sascha** — waiting: queued test runs (internal/cli+tui; core/role again, first run hit the 10m go timeout under load) since 07:34
- **2026-12-30 07:44 · Sascha** — waiting: queued runs internal/cli (-timeout 40m) and core/role; first cli run hit the 10m default timeout without a shown FAIL, since 07:44
- **2026-12-30 09:08 · Sascha** — waiting: queued rerun of the internal/cli tests that walked past signoff as an agent (now run as the person), since 09:08
- **2026-12-30 09:10 · Sascha** — waiting: queued gate/move tests and the cli rerun after splitting ForAgent from ByPerson, since 09:10
- **2026-12-30 09:13 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:13 · Sascha** — critique: nothing to send back. Left as is, outside this DoD: 'jaira hunt' still prints file lists (not the closing line) raw; 'jaira create --lane' and 'set board=' were not looked at as ways past a checkpoint.
- **2026-12-30 09:14 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:14 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:15 · Sascha** — waiting: bug hunter (sonnet) and the queued test run of the testing lane, since 09:15
- **2026-12-30 09:19 · Sascha** — bughunt: change: blocker: core/gate/gate.go:675 - class: the new person-checkpoint guard decides from ticket state an agent can write with plain commands; example: "jaira move X --to blocked --reason x; jaira set X parked-from=done; jaira move X --to done" (gates met) takes a ticket that never entered signoff to done, exit 0, no --force. parked-from is not refused in fieldChange (internal/cli/setfields.go:165-190, where status/approved/accepted-away are) and is read by CameTo (core/lane/shortpath.go:110), which also feeds shortPathOwes and mayLeaveShortPath. Same pattern, read only: the guard takes its lane set and path from "jaira set X board=<a board without that lane>" and from "jaira dod X --option <name> --todo" for a checkpoint lane with requires-option. ran: the three commands in a scratch repo with CLAUDECODE=1 (exit 0, status done, approved [])
- **2026-12-30 09:19 · Sascha** — bughunt: change: internal/cli/flow.go:269 (core/gate/gate.go:700) - class: a person at their own terminal counts as an agent when stdin or stdout is not the terminal (atATerminal needs both, flow.go:1216), and --force no longer helps; example: "jaira move X --to done --force | tail -1" or "> log" is refused as a human checkpoint, telling the person to do what they just did. Old docs that still say any program may "jaira move --force": docs/PHONE.md:242,257 and the web help text internal/cli/web.go:199. ran: no, read
- **2026-12-30 09:19 · Sascha** — bughunt: change: internal/cli/archive.go:83 - class: check-then-act, the holder is asked on the state loaded before the write and not again on the one that goes (delete passes it into s.Delete, archive does not); example: another session reassigns the ticket to somebody else between the MayReassign and s.Archive (StampCommits, which asks git, lies between), and under the mandate the agent archives it anyway. ran: no, read
- **2026-12-30 09:19 · Sascha** — hunt report: 3 findings (3 change, 1 blocker), notes on 13AAMN | read around every hunk: core/gate (gate.go), core/move/move.go, core/gitrepo/hunt.go, the changed internal/cli commands and their guards, role/docs diff | not read line by line: the changed test files, the rest of the internal/cli and gitrepo packages, shipped.sha256 not recomputed, no test suite run; board/option variants of finding 1 and findings 2-3 not reproduced
- **2026-12-30 09:19 · Sascha** — bughunt: done at 12cb26397 - first hunt, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md README.md core/gate/gate.go core/gate/humanexit_test.go core/gitrepo/hunt.go core/gitrepo/huntnames_test.go core/move/approved_test.go core/move/move.go core/move/move_test.go core/release/notes/13AAMN.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 docs/AGENTS.md docs/COMMANDS.md internal/cli/archive.go internal/cli/commitsfrom_test.go internal/cli/delete.go internal/cli/donecommits_test.go internal/cli/export_test.go internal/cli/flow.go internal/cli/holdcap_test.go internal/cli/inboxderived_test.go internal/cli/leftbehind_test.go internal/cli/loopbrake_test.go internal/cli/mandate_test.go internal/cli/receiptlane_test.go internal/cli/stalefile_test.go internal/cli/updatelift_test.go internal/cli/workers_continue_test.go internal/cli/workers_overview_test.go
- **2026-12-30 09:20 · Sascha** — testing: note: edge: checkpoint path follows the ticket's board and options; 'jaira set <id> board=<board without that lane>' or unticking a checkpoint lane's requires-option takes it off the path. Not closed here.
- **2026-12-30 09:20 · Sascha** — waiting: the queued testing run, then commit of the three hunt fixes, since 09:20
- **2026-12-30 09:42 · Sascha** — waiting: fix-check bug hunter (sonnet) since 09:42
- **2026-12-30 09:44 · Sascha** — bughunt: change: blocker: internal/cli/setfields.go:126-144 (written by core/ticket/frontmatter.go:372) - class: the field name given to jaira set is neither validated nor encoded, and every guard (approved, parked-from, status, id, accepted_while_away) compares the whole string, so a name holding a newline writes any frontmatter line the ticket does not have yet; example: as an agent, jaira set <id> with the one argument "approved: [signoff by probe]<newline>zz=1", then jaira move <id> --to done moves a ticket from in-progress past signoff, exit 0 - the new checkpoint of gate.go:688 and the new parked-from guard fall to it. Marked change although the key handling is older than the ticket (blame c1f6137, so requires-approval could be forged before too): the gate and guard it defeats are this change. An existing key cannot be overwritten this way (duplicate key, refused). ran: probe board, set exit 0, move exit 0, status: done
- **2026-12-30 09:44 · Sascha** — bughunt: change: core/gate/gate.go:662-664 - class: the refusal names only the terminal as what makes a command a person's, but byPerson (internal/cli/mandate.go:94, name.go:175) also refuses with JAIRA_SESSION_ID, CLAUDE_SESSION_ID or CLAUDECODE set; example: a person at a real terminal whose shell inherited CLAUDECODE is told to run it at a terminal without a pipe, which they are doing; read
- **2026-12-30 09:44 · Sascha** — bughunt: pre-existing: internal/cli/reject.go:78 - class: the mandate holder check is asked on the state read before the write and not again under the lock (the archive/delete fault, still open here); example: the ticket is handed to somebody else between reject.go:63 and s.Reject at :104 and an agent's reject --force still files it away; blame: 0cf9eec8 (before the ticket); read
- **2026-12-30 09:45 · Sascha** — bughunt: pre-existing: internal/cli/web.go:263 - class: signal.Notify on SIGHUP re-enables a signal the parent had ignored; example: nohup jaira web still stops when its terminal closes; blame: b755555 (before the ticket); ran: trap "" HUP; jaira web --no-open; kill -HUP (process gone, log: stopped by signal hangup)
- **2026-12-30 09:45 · Sascha** — hunt report: 4 findings, 2 change (1 blocker), 2 pre-existing, all as notes on 13AAMN | read whole: core/ticket/store.go, docs/PHONE.md, internal/cli/setfields.go, internal/cli/web.go; read as a diff: core/gate/gate.go, core/release/notes/13AAMN.md, internal/cli/archive.go, internal/cli/mandate_test.go; concurrency, error paths, input, permissions checked | not checked: the test suite was not run; the reject race was not reproduced; Windows paths not run
- **2026-12-30 09:45 · Sascha** — bughunt: done at a03f94d0c - fix check, 4 findings (2 change, 1 of them blockers, 2 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md README.md core/gate/gate.go core/gate/humanexit_test.go core/gitrepo/hunt.go core/gitrepo/huntnames_test.go core/move/approved_test.go core/move/move.go core/move/move_test.go core/release/notes/13AAMN.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md docs/PHONE.md internal/cli/archive.go internal/cli/commitsfrom_test.go internal/cli/delete.go internal/cli/donecommits_test.go internal/cli/export_test.go internal/cli/flow.go internal/cli/holdcap_test.go internal/cli/inboxderived_test.go internal/cli/leftbehind_test.go internal/cli/loopbrake_test.go internal/cli/mandate_test.go internal/cli/receiptlane_test.go internal/cli/setfields.go internal/cli/stalefile_test.go internal/cli/updatelift_test.go internal/cli/web.go internal/cli/workers_continue_test.go internal/cli/workers_overview_test.go
- **2026-12-30 10:00 · Sascha** — waiting: queued core/refsync tests after the hunt fixes, since 10:00
- **2026-12-30 10:01 · Sascha** — waiting: secrets hunter before the closing hunt, and the full internal/cli run, since 10:01
- **2026-12-30 10:01 · Sascha** — testing: note: edge: internal/cli/reject.go:78 (pre-existing) asks the mandate holder before the write, not again under the lock.
- **2026-12-30 10:05 · Sascha** — bughunt: pre-existing: internal/tui/model.go:2992 and :2960 - class: the board TUI archives and deletes without asking MayReassign, so the mandate refusal of `jaira archive`/`delete` does not cover that route; example: whoever drives the TUI (an agent through tmux) takes a teammate's ticket off the board while the mandate is on; blame: a672c2eefa, 60274ac465 (before the ticket); read, not run
- **2026-12-30 10:05 · Sascha** — hunt report: 2 findings (1 change, 1 of them a blocker, 1 pre-existing), notes on 13AAMN | read whole: core/ticket/frontmatter.go; as a diff since a03f94d0c: core/gate/gate.go, core/release/notes/13AAMN.md, core/ticket/store.go, internal/cli/archive.go, internal/cli/mandate_test.go; followed into setfields.go, merge.go, mergedriver.go, hidehome.go; `jaira set` with hostile names and values wrote no extra field | secrets only: questions 1-6, 11, 12: the correction adds no file, mode, secret, payload, destination, committed set or path; 7: ArchiveIf asks the same check as before, TUI route above; 8-10: no changed failure default or rights | not run: go test, the TUI route
- **2026-12-30 10:05 · Sascha** — secrets hunt: done at 215036ff5 - 2 findings (1 change, 1 of them a blocker); all 12 questions answered
