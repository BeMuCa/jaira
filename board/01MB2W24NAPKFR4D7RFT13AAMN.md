---
id: 01MB2W24NAPKFR4D7RFT13AAMN
title: "Sammel: Rechte und Absicherung (Vollmacht, Human-Gates, Dateinamen)"
status: done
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
commits:
  - 12cb26397c6c68414db848f8a420f4f812eded4a
  - a03f94d0cad6bbfb33addc704a379915540bd830
  - 215036ff52126341ce68c1f86881b0708da63c50
  - eeedb7cc6712c7440f94d2c2bcff8e56d8a22113
  - 078171b9cd78631b030c9c03a3de1e0b0ebbb616
  - 7718266cded6e6740d6c5ca3db122600185298cf
  - d0794f51cd1e3900b35509cf3f70d5a62793fbb9
  - 80404eefe990b8223a52f95726a3110a8a7ff0e7
created-at: 2026-12-30T07:01:34Z
updated-at: 2026-12-30T12:34:11Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T11:25:46Z"
claimed-by: NVV6MG-1472457
claimed-at: 2026-12-30T11:57:19Z
outcome-what: archive/delete ask the mandate; hunt closing line encodes shell characters; agents can neither --force out of nor walk past a requires-human-exit lane
outcome-why: "an agent must not get past a person's limit"
outcome-resolves: "Q6F93S, QF2V5C, VW1WB1"
executed-by: sonnet-5-6 medium
review-summary: "Full review of the branch at d0794f51c. jaira move now refuses an agent that skips past a person's checkpoint (signoff) without entering it; --force no longer helps an agent there, except that with the person away and the mandate on it accepts that person's own ticket from signoff into done and records it as accepted by the teamlead. archive and delete ask the same owner rule as reject under the mandate. The bug hunt's closing line writes shell characters in file names as %XX. jaira set refuses parked-from and field names that could write a second frontmatter line. Role texts, docs and release note follow."
review-gaps: |-
  note: edge: core/gate/gate.go passedHumanLanes counts only checkpoints on the ticket's current path, so on a custom lane or board an agent can take one off it (jaira dod --option <name> --todo, or jaira set board=<board without it>) and move past; needs a rule for who may change that
  note: edge: under the mandate an agent's --force accepts a ticket even with an unmet definition of done, an open question or a review blocker (Violations.Holds passes all once ByMandate), while the move without --force refuses these; documented in the teamlead role, decide whether --force should ask them too
  note: elsewhere: internal/tui/model.go:2960 and :2992 - the board TUI archives and deletes without asking the mandate (there before this change); new ticket
  note: elsewhere: internal/cli/reject.go:78 asks the mandate owner rule before the write, not again under the lock (there before this change); new ticket
  note: limit: the refusal and the role texts say the mandate opens a checkpoint to --force, though it only accepts from signoff into done; docs/COMMANDS.md does not say that --force skips the checks it lists as still asked
  note: limit: a person whose command is piped or runs inside an agent session counts as an agent; the refusal says how to run it
hunt-verdict: "pass: bughunt done at d0794f51c, 0 blockers, 2 wording change notes left for review and the person; the one blocker of 7718266cd is fixed in d0794f51c and read (teamlead decision on the limit)"
test-verdict: "pass: mandate change: gate, move, shipped, wintrap, cli mandate/signoff tests, role shipped/skill green (RC=0); 'neither, each alone, both, somebody else's ticket, parking' covered by TestForceOpensSignoffOnlyUnderTheMandate; whole suite: not run yet"
review-verdict: "accept: the diff meets all seven definition-of-done items and I found no blocker; targeted tests pass (core gate, move, gitrepo, ticket, role version check, wintrap, filtered internal/cli). The whole suite has not been run."
review-round: 3
review-verdict-gaps: |-
  note: edge: core/gate/gate.go passedHumanLanes counts only checkpoints on the ticket's current path, so on a custom lane or board an agent can take one off it (jaira dod --option <name> --todo, or jaira set board=<board without it>) and move past; needs a rule for who may change that
  note: edge: under the mandate an agent's --force accepts a ticket even with an unmet definition of done, an open question or a review blocker (Violations.Holds passes all once ByMandate), while the move without --force refuses these; documented in the teamlead role, decide whether --force should ask them too
  note: elsewhere: internal/tui/model.go:2960 and :2992 - the board TUI archives and deletes without asking the mandate (there before this change); new ticket
  note: elsewhere: internal/cli/reject.go:78 asks the mandate owner rule before the write, not again under the lock (there before this change); new ticket
  note: limit: the refusal and the role texts say the mandate opens a checkpoint to --force, though it only accepts from signoff into done; docs/COMMANDS.md does not say that --force skips the checks it lists as still asked
  note: limit: a person whose command is piped or runs inside an agent session counts as an agent; the refusal says how to run it
review-check: |-
  1. cd ~/projects/.worktrees/jaira-13aamn && go build -o /tmp/j13 ./cmd/jaira && d=$(mktemp -d) && cd "$d" && git init -q && /tmp/j13 init && /tmp/j13 create demo   (in a terminal of your own; note the six-character id it prints)
  2. CLAUDECODE=1 /tmp/j13 move <id> --to done --force   -> refused; the list includes "this move goes past lane \"signoff\""
  3. /tmp/j13 move <id> --to signoff --force   -> "<id> -> signoff"
  4. CLAUDECODE=1 /tmp/j13 move <id> --to done --force   -> refused: "lane \"signoff\" is a human checkpoint"
  5. /tmp/j13 move <id> --to done --force   -> moved to done, with a list of overridden refusals
round: 3
back-from: signoff
back-by: person
back-count: "0"
stop-after-fix: ""
given-back: 1 before round 3
question: ""
accepted-while-away: "2026-12-30T12:16:23Z"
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
- [x] [VW1WB1] An agent may accept out of a requires-human-exit lane (--force) only while the person is away AND has switched the mandate on; otherwise it works up to signoff. Test both cases and each one alone; release note and roles say so (decision Alex 2026-12-30)
  proof: core/gate/gate.go Violations.Holds/ByMandate; TestForceOpensSignoffOnlyUnderTheMandate (neither, each alone, both, others' ticket); release note and roles changed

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
- **2026-12-30 10:16 · Sascha** — bughunt: change: blocker (from the secrets hunter's reply, its own note did not land on the ticket): the field-name check in Doc refused keys carried over from a file, so merge-driver failed on a hand-written 'external ref'. Fixed: the check sits in fieldChange.
- **2026-12-30 10:16 · Sascha** — testing: note: edge: the board TUI archives and deletes without asking the mandate (pre-existing, internal/tui/model.go:2960,2992).
- **2026-12-30 10:16 · Sascha** — waiting: fix-check hunter (sonnet) since 10:16
- **2026-12-30 10:22 · Sascha** — bughunt: change: internal/cli/setfields.go:131 - class: the plain-name rule for new fields does not ask what the board's lanes declare, so a custom lane whose output-produces names a field with a space, "/" or a decomposed accent can no longer be filled by jaira set (the lane file still loads without a warning; a later lane that input-requires the field then refuses the move, gate.go:995 - read); example: jaira set <id> "customer impact=x" on a ticket without that key is exit 2; ran: probe build of eeedb7cc6, set "customer impact=x" (rc=2) and a decomposed-umlaut name (rc=2). Not a blocker: needs a custom lane with such a name, no shipped lane has one.
- **2026-12-30 10:22 · Sascha** — hunt report: 1 finding (1 change, 0 blockers), note on 13AAMN | read whole: core/ticket/frontmatter.go, core/ticket/fieldname_test.go; as a diff since a03f94d0c: gate.go, 13AAMN.md, store.go, archive.go, mandate_test.go, setfields.go; probes: line breaks and quotes in names and values did not write approved or parked-from | not run: the Go test suite
- **2026-12-30 10:22 · Sascha** — bughunt: done at eeedb7cc6 - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md README.md core/gate/gate.go core/gate/humanexit_test.go core/gitrepo/hunt.go core/gitrepo/huntnames_test.go core/move/approved_test.go core/move/move.go core/move/move_test.go core/release/notes/13AAMN.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/fieldname_test.go core/ticket/frontmatter.go core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md docs/PHONE.md internal/cli/archive.go internal/cli/commitsfrom_test.go internal/cli/delete.go internal/cli/donecommits_test.go internal/cli/export_test.go internal/cli/flow.go internal/cli/holdcap_test.go internal/cli/inboxderived_test.go internal/cli/leftbehind_test.go internal/cli/loopbrake_test.go internal/cli/mandate_test.go internal/cli/receiptlane_test.go internal/cli/setfields.go internal/cli/stalefile_test.go internal/cli/updatelift_test.go internal/cli/web.go internal/cli/workers_continue_test.go internal/cli/workers_overview_test.go
- **2026-12-30 10:22 · Sascha** — waiting: secrets hunter ahead of the closing hunt, since 10:22
- **2026-12-30 10:25 · Sascha** — bughunt: change: core/gate/gate.go:689 - class: a person's checkpoint is judged by path membership that an agent can edit, so unticking takes it off the path; example: custom lane 'approve' with requires-human-exit and requires-option: approval, a person ticks the option, the agent runs 'jaira dod <id> --option approval --todo' and then moves past it with --force. Not marked blocker: no built-in lane and no lane of this repo is both optional and a checkpoint. ran: scratch repo with CLAUDECODE=1, move --to signoff --force --dry-run refused while ticked, allowed after the untick
- **2026-12-30 10:25 · Sascha** — bughunt: pre-existing: internal/cli/setfields.go:207-228 - class: the gate reads the checkpoints of the board the ticket is on now, and an agent may switch the board, so a checkpoint the other board lacks is gone ('--force does not change that' does not hold against it); example: custom requires-human-exit lane 'approve' on the default board, agent runs 'jaira boards create side --description x' and 'jaira set <id> board=side', then walks past; a ticket already sitting in 'approve' lands in side's first lane. Built-in signoff survives, a new board has it too. blame: the board switch is older than the ticket, and before it an agent could walk past without switching. ran: scratch repo with CLAUDECODE=1: move --to signoff --force exit 3 on default, after set board=side the dry run says allowed (exit 0)
- **2026-12-30 10:25 · Sascha** — hunt report: secrets hunt, 2 findings (1 change, 1 pre-existing), both as notes on 13AAMN | read: the change as a diff over 12cb26397..eeedb7cc6 plus the functions it touches (gate, move, set, delete, archive, hunt names, person detection); tests and docs not read whole | not checked: an agent that forges its environment or a terminal (stated limit), lanes other than custom ones for the two findings. Not fully blind: a grep for JAIRA_PRESSED_BY_PERSON also printed one decision note of this ticket and two old bughunt notes from the logbook
- **2026-12-30 10:25 · Sascha** — secrets hunt: done at eeedb7cc6 - 2 findings (1 change, 0 of them blockers, 1 pre-existing); all 12 questions answered
- **2026-12-30 10:26 · Sascha** — waiting: closing hunt (sonnet) and the full internal/cli run, since 10:26
- **2026-12-30 10:35 · Sascha** — bughunt: change: core/gate/gate.go:665-671 - class: the refusal of a person's checkpoint does not name what to do for the one who is already a person; example: a person at a real terminal, no agent variables, runs jaira move <id> --to done without --force and is told that --force does not change that and to run it at a terminal of their own, while adding --force is exactly what lets it through; ran: scratch board, script -qec "jaira move <id> --to done" (refused with this text), same with --force (moved to done)
- **2026-12-30 10:35 · Sascha** — bughunt: change: core/role/builtin/jaira-role-signoff/SKILL.md:188-209 - class: a role hands the person a move --force line without saying it must run in a terminal of their own (core/role/jaira/SKILL.md and jaira-role-acceptance were updated, this one was not; build.py:160 prints "the person runs this line" likewise); example: the person pastes the accept line with "!" into the Claude session and is refused, exit 3, where it went through before this change; read (refusal on agent variables confirmed by run)
- **2026-12-30 10:35 · Sascha** — bughunt: pre-existing: internal/cli/setfields.go:204-219 - class: the checkpoint is judged against the lanes of the board the ticket is on, and an agent may change the board; example: ticket in signoff, another board without signoff: set board=side (ticket goes to backlog), move --to done --force (exit 0), set board=default, and it stays in done with approved empty; needs a board whose lanes hold no checkpoint (I removed signoff.md from a second board); blame: c1f6137da (before the ticket); ran: that sequence on a scratch board with CLAUDECODE=1
- **2026-12-30 10:35 · Sascha** — hunt report: 3 findings (2 change, 0 blockers; 1 pre-existing), as notes on 13AAMN | read: the source diff of the four commits, the gate, move, hunt-file and CLI paths around it; test and doc diffs as diffs only; not every listed file or whole package line by line | not run: the test suite, the cockpit Accept end to end (read only: it blanks the agent variables)
- **2026-12-30 10:35 · Sascha** — bughunt: done at eeedb7cc6 - closing hunt, 3 findings (2 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md README.md core/gate/gate.go core/gate/humanexit_test.go core/gitrepo/hunt.go core/gitrepo/huntnames_test.go core/move/approved_test.go core/move/move.go core/move/move_test.go core/release/notes/13AAMN.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/fieldname_test.go core/ticket/frontmatter.go core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md docs/PHONE.md internal/cli/archive.go internal/cli/commitsfrom_test.go internal/cli/delete.go internal/cli/donecommits_test.go internal/cli/export_test.go internal/cli/flow.go internal/cli/holdcap_test.go internal/cli/inboxderived_test.go internal/cli/leftbehind_test.go internal/cli/loopbrake_test.go internal/cli/mandate_test.go internal/cli/receiptlane_test.go internal/cli/setfields.go internal/cli/stalefile_test.go internal/cli/updatelift_test.go internal/cli/web.go internal/cli/workers_continue_test.go internal/cli/workers_overview_test.go
- **2026-12-30 10:36 · Sascha** — waiting: full internal/cli run before test-verdict, since 10:36
- **2026-12-30 10:37 · Sascha** — testing: passed at eeedb7cc6; open notes for acceptance: refusal text lacks '--force at a terminal' hint, signoff role text lacks 'run in your own terminal', board switch / optional checkpoint can take a gate off the path, TUI archive/delete and reject race (pre-existing).
- **2026-12-30 10:37 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:37 · Sascha** — waiting: fresh review agent (sonnet) since 10:37
- **2026-12-30 10:43 · Sascha** — review: done at eeedb7cc6
- **2026-12-30 10:44 · Sascha** — review: fix-now: (1) gate.go needsHuman refusal tells a person '--force does not change that' - name --force for the person; (2) jaira-role-signoff SKILL.md accept line and acceptance build.py:160: say it runs in a terminal of their own (plus shipped.sha256); (3) frontmatter.go fieldName: allow inner space, '/', combining marks (\p{M}), with a test
- **2026-12-30 10:44 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:44 · Sascha** — set stop-after-fix=true: three fix-now edges, under 50 lines; the field-name pattern validates typed input, it parses nothing.
- **2026-12-30 10:49 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:49 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:49 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:49 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:50 · Sascha** — waiting: second fresh review agent (delta, sonnet) since 10:49
- **2026-12-30 11:12 · Sascha** — review: done at 078171b9c
- **2026-12-30 11:12 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 11:13 · Sascha** — report: archive/delete ask the mandate, hunt line encodes shell characters, agents cannot --force out of or walk past a requires-human-exit lane (also: field names checked in jaira set); pushed to origin, no PR | signoff, context 300k of 1000k, cache warm 60 min | person accepts; agent '--force after a spoken yes' no longer works (terminal, cockpit or jaira web); whole suite not run yet; no acceptance page made (steps are in review-check); edges: optional checkpoint or board switch takes a gate off the path, TUI archive/delete and reject race, 28NMRX, 94VN6R
- **2026-12-30 11:25 · Sascha** — decision: ии должен принимать поэтому сделать через мандат если я отошел и дал мандат то он может принимать и работать сам если я отошел и не дел то он видет только до сингофф
- **2026-12-30 11:25 · Sascha** — Given back from signoff: Alex's answer - agents accept only while the person is away and the mandate is on. Do the added DoD item, then on as usual.
- **2026-12-30 11:38 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 11:38 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 11:38 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 11:38 · Sascha** — waiting: fix-check hunter on the mandate change (sonnet) since 11:38
- **2026-12-30 11:41 · Sascha** — bughunt: change: blocker: core/move/move.go:208-209 (with core/gate/gate.go:539-541) - class: a forced exit from a person's checkpoint under the mandate is recorded as acceptance wherever it goes, not only into the terminal lane (the non-force path asks gate.Accepts; the force path does not) - parking, or any other forward non-terminal lane, and a checkpoint before the work on a custom board; example: under the mandate 'jaira move <id> --to blocked --reason x --force' from signoff leaves status blocked with accepted-while-away set, the accepted note on the ticket, and 'jaira back' lists it under 'Accepted for you by the teamlead' though nothing was accepted; ran: probe test in a copy of HEAD (inSignoff + leaves(true,true,true) + callAs an agent), move exit 0, printed 'Accepted for the person'
- **2026-12-30 11:41 · Sascha** — hunt report: 1 finding (change, blocker), note on 13AAMN | read whole: build.py, jaira-role-signoff SKILL.md, jaira-teamlead SKILL.md; read as a diff since eeedb7cc6: all other listed files, with move.go, gate.go (needsHuman, passedHumanLanes, mandateOwes, Holds), flow.go and setfields.go around the hunks | not checked: the full test suite was not run; custom boards with a second checkpoint read, not run
- **2026-12-30 11:42 · Sascha** — bughunt: done at 7718266cd - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md README.md core/gate/gate.go core/gate/humanexit_test.go core/gitrepo/hunt.go core/gitrepo/huntnames_test.go core/move/approved_test.go core/move/move.go core/move/move_test.go core/release/notes/13AAMN.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/builtin/jaira-role-acceptance/build.py core/role/builtin/jaira-role-signoff/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/fieldname_test.go core/ticket/frontmatter.go core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md docs/PHONE.md internal/cli/archive.go internal/cli/commitsfrom_test.go internal/cli/delete.go internal/cli/donecommits_test.go internal/cli/export_test.go internal/cli/flow.go internal/cli/holdcap_test.go internal/cli/inboxderived_test.go internal/cli/leftbehind_test.go internal/cli/loopbrake_test.go internal/cli/mandate_test.go internal/cli/receiptlane_test.go internal/cli/setfields.go internal/cli/stalefile_test.go internal/cli/updatelift_test.go internal/cli/web.go internal/cli/workers_continue_test.go internal/cli/workers_overview_test.go
- **2026-12-30 11:43 · Sascha** — limit of four readings: blocker 'forced exit under the mandate marked as accepted even when parking' - already corrected in d0794f51c (--force under the mandate accepts into done only; test added; gate, move, cli mandate tests green), not yet read by a hunter. 1) (recommended) allow one fix check of d0794f51c, then fresh review  2) keep it unread as a known limit and go to the fresh review, which reads the delta anyway. I committed the correction before asking jaira hunt, so it was started without the decision the limit asks for.
- **2026-12-30 11:44 · Sascha** — needs you: teamlead decision on the hunt limit for 13AAMN (question on the ticket)
- **2026-12-30 11:44 · Sascha** — decision (teamlead 2026-12-30): hunt: option 1 - one fix check of d0794f51c (it concerns acceptance rights), then the fresh review.
- **2026-12-30 11:44 · Sascha** — waiting: fix-check hunter on d0794f51c (sonnet) since 11:44
- **2026-12-30 11:56 · Sascha** — bughunt: change: core/gate/gate.go:778 (needsHuman message) - class: texts still say the mandate lets an agent --force "out of a checkpoint/signoff", though since this fix it only accepts from the acceptance lane into the terminal lane; example: with the mandate on, `jaira move <id> --to blocked --reason r --force` from signoff is refused with "opens it only while the person is away with mandate on" - which is the case already. Same wording: core/role/jaira/SKILL.md:390-393 and .claude/skills/jaira/SKILL.md:390-393, docs/AGENTS.md:233-235, core/role/builtin/jaira-role-acceptance/SKILL.md:229-230 (its next lane need not be terminal), jaira-role-signoff/SKILL.md:202-203, jaira-teamlead/SKILL.md:219. Not a blocker (the refusal is right); read
- **2026-12-30 11:56 · Sascha** — bughunt: change: docs/COMMANDS.md:95 - class: the mandate text lists checks as "Still asked" without saying that --force skips them; example: under the mandate `jaira move <id> --to done --force` accepts a ticket with an open question, an unmet definition of done or a review blocker (Violations.Holds passes everything once the checkpoint is ByMandate; flow.go sets no ByMandate with --force, so mandateOwes never runs). The behaviour is stated as such in jaira-teamlead/SKILL.md:219-220; COMMANDS.md does not say it. Not a blocker; read
- **2026-12-30 11:56 · Sascha** — hunt report: 2 findings, both change, neither a blocker, notes on 13AAMN | read as a diff since 7718266cd: README.md, core/gate/gate.go, release note, docs/COMMANDS.md, internal/cli/mandate_test.go, plus around them Accepts/CheckAdvance/Holds, core/move/move.go, the move dry run in internal/cli/flow.go | nothing left unchecked; the findings are from reading, the filtered tests of internal/cli, core/gate, core/move pass
- **2026-12-30 11:56 · Sascha** — bughunt: done at d0794f51c - fix check, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md README.md core/gate/gate.go core/gate/humanexit_test.go core/gitrepo/hunt.go core/gitrepo/huntnames_test.go core/move/approved_test.go core/move/move.go core/move/move_test.go core/release/notes/13AAMN.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/builtin/jaira-role-acceptance/build.py core/role/builtin/jaira-role-signoff/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/fieldname_test.go core/ticket/frontmatter.go core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md docs/PHONE.md internal/cli/archive.go internal/cli/commitsfrom_test.go internal/cli/delete.go internal/cli/donecommits_test.go internal/cli/export_test.go internal/cli/flow.go internal/cli/holdcap_test.go internal/cli/inboxderived_test.go internal/cli/leftbehind_test.go internal/cli/loopbrake_test.go internal/cli/mandate_test.go internal/cli/receiptlane_test.go internal/cli/setfields.go internal/cli/stalefile_test.go internal/cli/updatelift_test.go internal/cli/web.go internal/cli/workers_continue_test.go internal/cli/workers_overview_test.go
- **2026-12-30 11:57 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 11:57 · Sascha** — waiting: fresh review agent (delta, sonnet) since 11:57
- **2026-12-30 12:14 · Sascha** — review: done at d0794f51c
- **2026-12-30 12:15 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:15 · Sascha** — report: DoD 7 done - an agent's --force accepts (signoff to done) only while the person is away with mandate on; pushed to origin, no PR | signoff, context over 400k of 1000k, cache warm 60 min | person accepts; open: a custom optional lane or board switch takes a checkpoint off the path; under the mandate --force skips DoD/question/review checks; two role/COMMANDS wordings; whole suite not run; NN43F9, 28NMRX, 94VN6R filed
- **2026-12-30 12:15 · Sascha** — Teamlead: accepted under the person's mandate (2026-12-30). Under the mandate --force still overrides open DoD/question/blocker, as it did before this change: left so.
- **2026-12-30 12:16 · Sascha** — accepted by the teamlead, the person was away
