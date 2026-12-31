---
id: 01MB3J4Y4RK2K4TB2HTRBKXBXJ
title: Ready commands quote names for POSIX shells only
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "A command jaira prints for pasting is safe in PowerShell and cmd.exe too, or carries no name from the shared people list"
context: "Names on the people list are written by anyone who may push. TrustCommand/quote() in core/inbox/box.go, unheldText in core/inbox/trust.go and shellWord in internal/cli/name.go quote them for POSIX shells only. In PowerShell a curly or straight quote in a name can end the string and run what follows; jaira supports Windows (scripts/install.ps1). Found by the secrets hunt of JK3WXB; older than that change."
definition-of-done: "A name with quotes, ; & $ cannot run anything when the printed command is pasted into PowerShell or cmd.exe; test"
tags: []
blocked-by: []
related: []
follows: 01MB2W5XW33A1TP6K822JK3WXB
commits: []
created-at: 2026-12-30T13:27:34Z
updated-at: 2026-12-30T19:45:55Z
updated-by: Sascha
claimed-by: NVV6MG-2289935
claimed-at: 2026-12-30T19:33:11Z
outcome-what: "Pasted commands quote names with double quotes, or print NAME where no quoting is safe in all shells"
outcome-why: Single quotes do not protect in PowerShell or cmd.exe
outcome-resolves: inbox.Arg is used by every command that carries a name from the people list
executed-by: sonnet-5-6 medium
review-summary: "Commands jaira prints for pasting (trust a key, read messages, whoami, git show of an inbox ref) now wrap the name in double quotes through one function, inbox.Arg. A name holding a double quote (straight or curly), $, backtick, %, ! or backslash is not put in at all: the command shows <name>, which the reader fills in. The same two commits also strip control characters from ticket texts in show, next, list, resume and the notification hook (GR4D7T)."
review-gaps: |-
  note: limit: PowerShell and cmd.exe behaviour follows from their quoting rules and is tested in sh only; DoD 2 is for a person
  note: limit: in sh and cmd.exe <name> is a redirect; a trust command pasted with it runs, without any name, only if a file called name lies in the current folder
  note: elsewhere: core/hook/hook.go:66-69 cleans with inbox.Clean, which also drops ZWJ and ZWNJ that the print filter keeps (GR4D7T, bughunt note there)
test-verdict: "pass: core/inbox, core/hook, internal/wintrap, installed-files test, internal/cli subset (-run Show|Pasted|ControlCharacters|Inbox|Msg|People|Whoami|Name|Resume|List|Next|Lane|Hook|Web|Claim) rc=0; PowerShell/cmd.exe not tried (no such shell here); whole suite not run"
round: 3
back-from: review
back-by: lane
back-count: 1
hunt-verdict: "pass: bughunt done at c20e1a17d; first round 3 change (fixed, checked), 2 pre-existing notes; fix check 0 change, 1 pre-existing"
review-verdict: "accept: DoD 1 is met, every command carrying a people-list name goes through inbox.Arg; no blocker. DoD 2 stays open for the person; the whole suite has not run yet."
review-round: 2
review-verdict-gaps: |-
  note: limit: PowerShell and cmd.exe behaviour follows from their quoting rules and is tested in sh only; DoD 2 is for a person
  note: limit: in sh and cmd.exe <name> is a redirect; a trust command pasted with it runs, without any name, only if a file called name lies in the current folder
  note: elsewhere: core/hook/hook.go:66-69 cleans with inbox.Clean, which also drops ZWJ and ZWNJ that the print filter keeps (GR4D7T, bughunt note there)
review-check: |-
  1. cd ~/projects/.worktrees/jaira-gr4d7t && GOOS=windows GOARCH=amd64 jaira queue run --as build -- go build -o ~/jaira-bkx.exe ./cmd/jaira  (the file ~/jaira-bkx.exe appears)
  2. Copy jaira-bkx.exe to a Windows computer and open PowerShell in its folder (the prompt shows that folder).
  3. Paste: .\jaira-bkx.exe people trust -- "x'; calc & y" 0000-0000  (only jaira answers, with an error; no calculator opens)
  4. In cmd.exe, same folder, paste: jaira-bkx.exe people trust -- "x'; calc & y" 0000-0000  (only jaira answers; no calculator opens)
  5. In both, paste: jaira-bkx.exe people trust -- <name> 0000-0000  (in PowerShell write .\ in front; the shell reports an error and jaira does not run)
---

# Ready commands quote names for POSIX shells only

## Definition of Done

- [x] A name with quotes, ; & $ cannot run anything when the printed command is pasted into PowerShell or cmd.exe; test
  proof: internal/cli/printable_test.go:TestPastedNamesCannotRunAnything, core/inbox/box.go:Arg
- [ ] seen by a person: paste 'jaira people trust -- "<name>" <fp>' with a name holding ' ; & in PowerShell and in cmd.exe: nothing but jaira runs (no pwsh/cmd on this machine)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 19:00 · Sascha** — Teamlead: carried by the worker of GR4D7T, branch feat/gr4d7t.
- **2026-12-30 19:12 · Sascha** — decision: one command for sh, PowerShell and cmd.exe: name in double quotes; a name holding " curly doubles $ ` % ! or \ is left out as NAME. No PowerShell/cmd here: tested in sh and by rule only.
- **2026-12-30 19:12 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:13 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:13 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:27 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:27 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:30 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 19:32 · Sascha** — bughunt: covered by GR4D7T's three hunts, same branch and commits (9898831..c20e1a17d); findings are noted there.
- **2026-12-30 19:34 · Sascha** — review: done at c20e1a17d
- **2026-12-30 19:37 · Sascha** — bughunt: change: blocker: core/inbox/box.go:545 and core/hook/hook.go:66-69 - class: inbox.Clean (drops every format character, U+200C/U+200D included, which core/people lets in names) used on a value that is data, not only display; places: internal/cli/name.go:358 (new through Arg, was shellWord of the raw name), JAIRA_TITLE/STATUS/ASSIGNEE/ACTOR of the hook (were raw); also box.go:464/531/536, trust.go:463 (cleaned before this change too). example: a Persian name "Ali<U+200C>Ahmadi" on this computer, another on the board: the nudge prints jaira whoami --set "AliAhmadi", and running it renames the person to the name without the joiner; a hook comparing JAIRA_ASSIGNEE with that name no longer matches, emoji joined with U+200D fall apart in JAIRA_TITLE; ran: probe board, CLAUDECODE=1 jaira next, then the printed command (~/.jaira/name then holds AliAhmadi without U+200C); hook half: read
- **2026-12-30 19:37 · Sascha** — bughunt: pre-existing: internal/cli/tickets.go show --brief and every --json - class: ticket text leaves with DEL, C1 (U+009B) and bidi marks raw, JSON escapes only below U+0020; also the 'off the board: <path>' line of show is not filtered; core/release/notes/GR4D7T.md says show/next/list/resume print without control characters without saying --json/--brief are excluded; example: title with U+009B; ran: jaira show <id> --brief | cat -v (M-BM-^[ and ^? present); blame: lines older than the ticket
- **2026-12-30 19:37 · Sascha** — bughunt: pre-existing: internal/cli/pull.go:126 - class: commands other than show/next/list/resume print another user's title unfiltered to the terminal; also delete.go:77 (the confirm prompt) and :101, release.go:79, reject.go:117/206, logbook.go:337, archive.go:105, links.go:86, epics.go:516; example: title with U+009B; ran: jaira pull <id> | cat -v (raw bytes present); blame: 8bfff13 pull.go, 1c8884f delete.go (before the ticket)
- **2026-12-30 19:37 · Sascha** — hunt report: 3 findings on BKXBXJ (1 change, a blocker; 2 pre-existing) | read whole: all files of jaira hunt except the tests and core/inbox, where box.go, inbox.go, trust.go were read only as the diff and its callers; hook.go, tickets.go, flow.go, resume.go, name.go whole | not checked: PowerShell and cmd.exe behaviour of the quoting (no such shell here), tests not run
- **2026-12-30 19:37 · Sascha** — bughunt: done at c20e1a17d - first hunt, 3 findings (1 change, 1 of them blockers, 2 pre-existing); concurrency, error paths, input, permissions checked; files: core/hook/hook.go core/hook/hook_test.go core/inbox/box.go core/inbox/box_test.go core/inbox/inbox.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/BKXBXJ.md core/release/notes/GR4D7T.md internal/cli/flow.go internal/cli/msg_test.go internal/cli/name.go internal/cli/printable_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 19:37 · Sascha** — hunt report: correction to the change finding: core/inbox/trust.go:463 is not reached by such a name (hidden() returns earlier at trust.go:459); box.go trust commands also still work (Confirm matches the cleaned name); the affected places are name.go:358, hook.go:66-69 and box.go:464 (messages --with, as before this change)
- **2026-12-30 19:37 · Sascha** — hunt report: 3 findings on BKXBXJ (1 change, a blocker; 2 pre-existing) | read whole: core/hook/hook.go, core/inbox box.go trust.go inbox.go, internal/cli flow.go tickets.go resume.go name.go; the listed test files only as the diff | not checked: PowerShell and cmd.exe behaviour of the quoting (no such shell here), tests not run, other files of core/inbox not read
- **2026-12-30 19:37 · Sascha** — bughunt: done at c20e1a17d - first hunt, 3 findings (1 change, 1 of them blockers, 2 pre-existing); concurrency, error paths, input, permissions checked; files: core/hook/hook.go core/hook/hook_test.go core/inbox/box.go core/inbox/box_test.go core/inbox/inbox.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/BKXBXJ.md core/release/notes/GR4D7T.md internal/cli/flow.go internal/cli/msg_test.go internal/cli/name.go internal/cli/printable_test.go internal/cli/resume.go internal/cli/tickets.go
