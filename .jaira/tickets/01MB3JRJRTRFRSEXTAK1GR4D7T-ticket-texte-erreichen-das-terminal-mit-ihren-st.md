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
updated-at: 2026-12-30T19:45:33Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T19:00:34Z"
claimed-by: NVV6MG-2292372
claimed-at: 2026-12-30T19:33:14Z
outcome-what: "Ticket texts lose control characters where jaira prints them and in the hook's environment."
outcome-why: "Anyone who may push could steer a teammate's terminal with a title"
outcome-resolves: show/next/list/resume filter their writer; hook.Run cleans JAIRA_TITLE and friends; tests named on the DoD
executed-by: sonnet-5-6 medium
review-summary: "show, next, list, resume and the text form of show --for-lane now drop control and bidi characters where they print; commit diffs in for-lane are left raw on purpose; the notification hook gets title, status, assignee and actor cleaned. The same commits carry BKXBXJ (pasted commands put a name in double quotes or <name>). Full review of 989883198 and c20e1a17d; no blocker."
review-gaps: |-
  note: edge: fix-now: core/hook/hook.go:65 - JAIRA_TICKET=ev.ID stays raw; a frontmatter id holding ESC reaches the script (probed) and the example prints it when the title is empty - clean it too and add it to the test
  note: edge: fix-now: core/hook/hook.go:66-69 - inbox.Clean also drops ZWJ, ZWNJ and soft hyphen, so a script comparing JAIRA_ASSIGNEE/ACTOR no longer matches and joined emoji fall apart - use inbox.Printable with line breaks turned into spaces and adjust the test
  note: edge: fix-now: internal/cli/root.go:469 emit and jsonget.go:108 compactJSON - show --json and --brief (list --json too) write DEL, C1 such as U+009B, and bidi marks raw (probed; ESC is escaped) - write them as \u00XX, same parsed value
  note: limit: show --for-lane passes commit diffs through unfiltered so the reviewer sees what a change adds
  note: elsewhere: claim, dod, links, fetch and other commands, stderr warnings and file paths (claim.go:217, resume.go:200, root.go:420), TUI and web print ticket texts unfiltered - new ticket
  note: elsewhere: a line break in a title or assignee forges extra output rows in list and show (tickets.go printTable/printDetail), there before this change
test-verdict: "pass: core/inbox, core/hook, internal/wintrap, installed-files test, internal/cli subset (-run Show|Pasted|ControlCharacters|Inbox|Msg|People|Whoami|Name|Resume|List|Next|Lane|Hook|Web|Claim) rc=0; PowerShell/cmd.exe not tried (no such shell here); whole suite not run"
hunt-verdict: "pass: bughunt done at c20e1a17d; first 3 change fixed, fix check 0 change, closing 1 change edge (hook drops ZWJ/ZWNJ), no blocker; 5 pre-existing/edge notes for the person; no secrets hunter: output filtering and quoting only"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: show and the example hook no longer pass escape sequences from ticket texts, tests named; no blocker, three small fix-now edges"
review-round: 2
review-verdict-gaps: |-
  note: edge: fix-now: core/hook/hook.go:65 - JAIRA_TICKET=ev.ID stays raw; a frontmatter id holding ESC reaches the script (probed) and the example prints it when the title is empty - clean it too and add it to the test
  note: edge: fix-now: core/hook/hook.go:66-69 - inbox.Clean also drops ZWJ, ZWNJ and soft hyphen, so a script comparing JAIRA_ASSIGNEE/ACTOR no longer matches and joined emoji fall apart - use inbox.Printable with line breaks turned into spaces and adjust the test
  note: edge: fix-now: internal/cli/root.go:469 emit and jsonget.go:108 compactJSON - show --json and --brief (list --json too) write DEL, C1 such as U+009B, and bidi marks raw (probed; ESC is escaped) - write them as \u00XX, same parsed value
  note: limit: show --for-lane passes commit diffs through unfiltered so the reviewer sees what a change adds
  note: elsewhere: claim, dod, links, fetch and other commands, stderr warnings and file paths (claim.go:217, resume.go:200, root.go:420), TUI and web print ticket texts unfiltered - new ticket
  note: elsewhere: a line break in a title or assignee forges extra output rows in list and show (tickets.go printTable/printDetail), there before this change
review-check: "1. cd ~/projects/.worktrees/jaira-gr4d7t && go build -o /tmp/jgr ./cmd/jaira && h=$(mktemp -d) && j(){ HOME=$h JAIRA_USER=probe /tmp/jgr \"$@\"; } && cd $h && git init -q && j init && j create $'a\\e[31mRED\\e[0m' --goal g --context c --dod d  -> the ticket is created, note its short id  2. j list  -> the title reads a[31mRED[0m, nothing is red  3. j show <id>  -> the same plain text in the heading and the title line, nothing red  4. j move <id> --to todo && j next  -> the same plain text"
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
- **2026-12-30 19:27 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:27 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:27 · Sascha** — waiting: bug hunt of the correction (subagent) since 19:27
- **2026-12-30 19:29 · Sascha** — bughunt: pre-existing: internal/cli/claim.go:217 - class: text others wrote (claimed-by, assignee, title, checklist item, proof, question) is written to the terminal around printable(); also claim.go:190, checklist.go:222,294,349, fetch.go:428,432,455, epics.go:516, reject.go:117,206, delete.go:77,101, pull.go:126, release.go:79, logbook.go:337, links.go:86, tickets.go:306, ship.go:369, workers.go:763, workers_overview.go:87; example: a ticket with claimed-by and assignee holding ESC]0;x BEL, then 'jaira claim' prints both raw on stderr - the same staleClaimLine that 'next' now filters; blame: 60274ac465, 24a87925ec, 72daaee720 (before the ticket); ran: claim and 'dod 1 --done' on a probe board | cat -v (claim.go and checklist.go confirmed, the other places read)
- **2026-12-30 19:29 · Sascha** — hunt report: 1 finding, pre-existing, note on GR4D7T; none from the change | read as a diff since 989883198 with its surroundings: core/inbox/box.go, box_test.go, internal/cli/flow.go, printable_test.go, BKXBXJ.md; core/inbox tests and the printable/per-lane/for-lane cli tests pass | not checked: the <name> placeholder in PowerShell and cmd.exe (none here), the full cli suite; commit diffs in 'show --for-lane' stay unfiltered on purpose per the code comment, not reported; I saw the subject lines of the two ticket commits in the session's git status, no other ticket text
- **2026-12-30 19:29 · Sascha** — bughunt: done at c20e1a17d - fix check, 1 findings (0 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/hook/hook.go core/hook/hook_test.go core/inbox/box.go core/inbox/box_test.go core/inbox/inbox.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/BKXBXJ.md core/release/notes/GR4D7T.md internal/cli/flow.go internal/cli/msg_test.go internal/cli/name.go internal/cli/printable_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 19:29 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:30 · Sascha** — waiting: closing bug hunt (subagent) since 19:30
- **2026-12-30 19:32 · Sascha** — bughunt: change: core/hook/hook.go:66-69 - class: the hook cleans ticket texts with inbox.Clean, which also drops every format character (ZWJ, ZWNJ, soft hyphen), while the print filter inbox.Printable keeps them on purpose; example: an assignee written with U+200C reaches JAIRA_ASSIGNEE / JAIRA_ACTOR without it, so a script comparing the name no longer matches, and a joined emoji in JAIRA_TITLE falls apart. Edge, not a blocker. read
- **2026-12-30 19:32 · Sascha** — bughunt: pre-existing: internal/cli/resume.go:200 - class: repository-controlled text in warnings and paths bypasses the printable writer; also internal/cli/root.go:420 and :425 (stderr warnings of the board commands), internal/cli/tickets.go 'off the board: %s' in show; example: a ticket file whose name or broken frontmatter holds ESC ]0;x BEL reaches the terminal raw from 'jaira list' and 'jaira resume', and a filed ticket with ESC in its file name does from 'jaira show'. The new note core/release/notes/GR4D7T.md says these commands print without control characters. blame: b6bac688, 29a6fbb8, ebe43056 (all before the ticket); ran: probe board with such files, 'jaira list|resume|show <id> 2>&1 | cat -v' shows ^[]0;...^G
- **2026-12-30 19:32 · Sascha** — bughunt: pre-existing: internal/cli/root.go:469 (emit) and internal/cli/jsonget.go:108 (compactJSON) - class: encoding/json escapes only bytes below 0x20, so DEL, C1 (U+0080-U+009F) and bidi marks leave --json and --brief raw; example: a title with U+009B 2J is printed as that C1 byte pair by 'jaira show <id> --json' and '--brief', which a terminal that honours C1 reads as CSI. ran: grep for U+009B in both outputs (1 hit each)
- **2026-12-30 19:32 · Sascha** — hunt report: 3 findings (1 change, edge; 2 pre-existing) as notes on GR4D7T | read whole: all listed files (tickets.go, flow.go, box.go, trust.go, inbox.go, name.go, resume.go, hook.go, hook_test.go, box_test.go, ownline_test.go, msg_test.go, printable_test.go, both release notes) | not checked: no test suite run; Arg not tried under PowerShell or cmd.exe; diffs in 'show --for-lane' stay unfiltered by a stated decision in the code; a grep of mine printed a few lines of the ticket file (outcome-resolves, one decision note about unfiltered TUI/web/one-line outputs)
- **2026-12-30 19:32 · Sascha** — bughunt: done at c20e1a17d - closing hunt, 3 findings (1 change, 0 of them blockers, 2 pre-existing); concurrency, error paths, input, permissions checked; files: core/hook/hook.go core/hook/hook_test.go core/inbox/box.go core/inbox/box_test.go core/inbox/inbox.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/BKXBXJ.md core/release/notes/GR4D7T.md internal/cli/flow.go internal/cli/msg_test.go internal/cli/name.go internal/cli/printable_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 19:32 · Sascha** — waiting: review agents for GR4D7T and BKXBXJ since 19:32
- **2026-12-30 19:38 · Sascha** — waiting: review agent of GR4D7T before the joiner fix (BKXBXJ hunt blocker) since 19:38
- **2026-12-30 19:45 · Sascha** — review: tests - I re-ran only core/hook (ok at c20e1a17d); the queue was full, inbox and cli tests rest on the testing lane. JSON and hook-id gaps probed with a built binary.
- **2026-12-30 19:45 · Sascha** — review: done at c20e1a17d
- **2026-12-30 19:45 · Sascha** — review: fix-now: (1) core/hook/hook.go:65 clean JAIRA_TICKET; (2) hook.go:66-69 keep format characters (inbox.Printable, line breaks to spaces); (3) --json/--brief output (root.go emit, jsonget.go compactJSON): escape DEL, C1 and bidi marks as \u00XX. Verdict stays accept.
- **2026-12-30 19:45 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
