---
id: 01MB3JRJRTRFRSEXTAK1GR4D7T
title: Ticket-Texte erreichen das Terminal mit ihren Steuerzeichen
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein Titel oder Text eines Tickets kann das Terminal dessen, der ihn anzeigt, nicht steuern"
context: "Wer auf die Tafel pushen darf, kann in einen Titel Escape-Folgen schreiben. 'jaira show' (internal/cli/tickets.go printDetail) und das Beispiel-Hook-Skript (core/hook/example/notify.sh, printf nach /dev/tty) geben sie roh aus. Geprueft: ein Titel mit ESC ]0;...BEL kommt durch. Aelter als FPR3Z9, gefunden vom Bughunt dort."
definition-of-done: jaira show und das Beispiel-Hook geben Steuerzeichen aus Ticket-Feldern nicht roh aus; Test
tags:
  - cli
blocked-by: []
related: []
follows: 01MB2W3TMA85KDKAKYQDFPR3Z9
commits: []
created-at: 2026-12-30T13:38:18Z
updated-at: 2026-12-30T19:16:37Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T19:00:34Z"
claimed-by: NVV6MG-1849418
claimed-at: 2026-12-30T19:00:49Z
outcome-what: "Ticket texts lose control characters where jaira prints them and in the hook's environment."
outcome-why: "Anyone who may push could steer a teammate's terminal with a title"
outcome-resolves: show/next/list/resume filter their writer; hook.Run cleans JAIRA_TITLE and friends; tests named on the DoD
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
test-verdict: "fail: see hunt"
hunt-verdict: "fail: next --per-lane and the stale-claim warning print raw"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Ticket-Texte erreichen das Terminal mit ihren Steuerzeichen

## Definition of Done

- [x] jaira show und das Beispiel-Hook geben Steuerzeichen aus Ticket-Feldern nicht roh aus; Test
  proof: internal/cli/printable_test.go:TestShowPrintsNoControlCharacters, core/hook/hook_test.go:TestTheScriptGetsNoControlCharacters

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 19:00 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR. Carry BKXBXJ along in the same worktree and branch (both small, terminal text): its own checklist and lanes, commits name both ids, 'jaira export BKXBXJ' for its ticket file.
- **2026-12-30 19:11 · Sascha** — decision: jaira drops control chars where it prints (show, next, list, resume, show --for-lane text) and in hook.Run's env, so saved copies of the example hook are covered without editing them. Edge, not done: TUI, web and the other commands' one-line outputs print titles unfiltered.
- **2026-12-30 19:12 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:12 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:13 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:14 · Sascha** — waiting: bug hunt (subagent, covers GR4D7T and BKXBXJ) since 19:14
- **2026-12-30 19:15 · Sascha** — bughunt: change: blocker: internal/cli/flow.go:641 - class: print path of a command this change claims to clean that writes around printable(); places: next --per-lane prints e.first.Title to raw stdout (flow.go:634-642), and next (both forms) prints the claimed-by of a stale claim raw on stderr (flow.go:664 via claim.go:64,66); example: title or claimed-by holding ESC ]0;...BEL ESC[2J reaches the terminal byte for byte. Marked change although blame on these lines is older than the commit: core/release/notes/GR4D7T.md, written by the change, says next prints ticket texts without control characters, and that is false here. ran: jaira next --per-lane | cat -v (shows ^[]0;OWNED^G); jaira next with an expired claim 2>&1 | cat -v (shows ^[]0;CLAIM^G)
- **2026-12-30 19:15 · Sascha** — bughunt: change: internal/cli/name.go:358 - class: a printed command holds the placeholder NAME, nothing says to fill it in, and run unchanged it succeeds; places: name.go:358 (nudge for an agent: "on yes run: jaira whoami --set NAME - on no: jaira whoami --here NAME"), core/inbox/trust.go:462 (whoami --set NAME); example: a name with $ ` % ! \ or a double quote (DOMAIN\user, Yahoo!) - the person says yes, the command is run as printed and they are now called NAME on every board. ran: jaira whoami --set NAME (exit 0, "jaira calls you NAME on every board of this computer")
- **2026-12-30 19:15 · Sascha** — bughunt: change: internal/cli/flow.go:1023 - class: the control-character filter also covers file content, not only ticket texts; example: plain "jaira show <id> --for-lane review" passes the diff (flow.go:1084,1090) through it, so a change of CRLF to LF shows identical -/+ lines, and a CR, ESC or bidi character that a commit adds to a source file is invisible to the reviewer. --json is unaffected. read
- **2026-12-30 19:15 · Sascha** — bughunt: pre-existing: internal/cli/links.go:86 - class: commands outside show/next/list/resume print ticket texts others wrote to the terminal raw; places: links.go:86, fetch.go:428,432,455, pull.go:126, release.go:79, epics.go:516, ship.go:369, reject.go:117,206, delete.go:77,101, archive.go:105, logbook.go:337, core/gate/gate.go:1189 (title in a move refusal); example: title with ESC ]0;...BEL; blame: links.go ebe4305637 (before the ticket); ran: jaira links <id> | cat -v (^[]0;OWNED^G); the other places: read
- **2026-12-30 19:16 · Sascha** — bughunt: pre-existing: internal/cli/tickets.go:699 - class: a single-line field (title, assignee) may hold a line break, which printable() and the code before it keep, so it forges further output lines; places: list, show, next, resume headers; example: title "real\n  ZZZZZZ     forged row" shows as a second ticket row; blame: the Fprintf line is older than the ticket commit and the newline passed before it too; ran: jaira list
- **2026-12-30 19:16 · Sascha** — hunt report: 5 findings (3 change, 1 of them a blocker; 2 pre-existing), all as notes on GR4D7T | read whole: core/hook, core/inbox box.go, inbox.go, trust.go, internal/cli resume.go, name.go, the listed parts of flow.go and tickets.go (show, list, create, set, next, move, for-lane, detail and table printing); read as diff only: hook_test.go, box_test.go, ownline_test.go, msg_test.go | not checked: the Arg quoting in a real PowerShell or cmd.exe (none here), the other core/inbox files the change does not touch, the test suite was not run
- **2026-12-30 19:16 · Sascha** — bughunt: done at 989883198 - first hunt, 5 findings (3 change, 1 of them blockers, 2 pre-existing); concurrency, error paths, input, permissions checked; files: core/hook/hook.go core/hook/hook_test.go core/inbox/box.go core/inbox/box_test.go core/inbox/inbox.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/BKXBXJ.md core/release/notes/GR4D7T.md internal/cli/flow.go internal/cli/msg_test.go internal/cli/name.go internal/cli/printable_test.go internal/cli/resume.go internal/cli/tickets.go
