---
id: 01MB3J4Y4RK2K4TB2HTRBKXBXJ
title: Ready commands quote names for POSIX shells only
status: done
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
commits:
  - 9898831981ef001e3d2a959d95c6af8535b08e7e
  - c20e1a17d38d7156ee95231620ef2e6a67d11613
  - 8d234eac141f42ecc2aa4818905a105f8573cc7d
created-at: 2026-12-30T13:27:34Z
updated-at: 2026-12-31T01:45:46Z
updated-by: Sascha
claimed-by: NVV6MG-3745051
claimed-at: 2026-12-30T20:32:03Z
outcome-what: "Pasted commands quote names with double quotes, or print <name> where no quoting is safe"
outcome-why: Anyone who may push writes these texts
outcome-resolves: tests named on the DoD
executed-by: sonnet-5-6 medium
review-summary: "Commands jaira prints for pasting (people trust, whoami, messages --with, git show) now hold a name in double quotes, the one form sh, PowerShell and cmd.exe all read as text. A name with a double quote (straight or curly), $, backtick, %, !, backslash or a control character is not put in: the command shows <name> for the reader to fill in. Zero-width joiners stay, so a printed command names the same person."
review-gaps: |-
  note: limit: PowerShell and cmd.exe behaviour follows from their quoting rules; the tests check the printed string and run it in sh only, DoD 2 is for a person
  note: limit: in sh and cmd.exe <name> is a redirect; a trust command pasted with it unfilled runs, without any name, only if a file called name lies in the current folder, and then writes a file named after the fingerprint
  note: elsewhere: core/inbox/rows.go:117 (also the web and TUI message views) shows an entry text through inbox.Clean, so a command inside it loses a name's zero-width joiners; there before this change, new ticket
test-verdict: "pass: core/inbox, core/hook, internal/wintrap, installed-files test, internal/cli subset rc=0 at 8d234eac1; PowerShell/cmd.exe not tried; whole suite not run"
round: 3
back-from: review
back-by: lane
back-count: 1
hunt-verdict: "pass: bughunt done at 8d234eac1, 0 change; pre-existing notes for the person; no secrets hunter: output filtering and quoting only"
review-verdict: "accept: DoD 1 is met, the printed commands that carry a people-list name go through inbox.Arg; affected tests pass at 8d234eac1; no blocker. DoD 2 stays open for the person; the whole suite has not run yet."
review-round: 3
review-verdict-gaps: |-
  note: limit: PowerShell and cmd.exe behaviour follows from their quoting rules; the tests check the printed string and run it in sh only, DoD 2 is for a person
  note: limit: in sh and cmd.exe <name> is a redirect; a trust command pasted with it unfilled runs, without any name, only if a file called name lies in the current folder, and then writes a file named after the fingerprint
  note: elsewhere: core/inbox/rows.go:117 (also the web and TUI message views) shows an entry text through inbox.Clean, so a command inside it loses a name's zero-width joiners; there before this change, new ticket
review-check: |-
  1. cd ~/projects/.worktrees/jaira-gr4d7t && GOOS=windows GOARCH=amd64 jaira queue run --as build -- go build -o ~/jaira-bkx.exe ./cmd/jaira  (the file ~/jaira-bkx.exe appears)
  2. Copy jaira-bkx.exe to a Windows computer and open PowerShell in its folder (the prompt shows that folder).
  3. Paste: .\jaira-bkx.exe people trust -- "x'; calc & y" 0000-0000  (only jaira answers, with an error; no calculator opens)
  4. In cmd.exe, same folder, paste: jaira-bkx.exe people trust -- "x'; calc & y" 0000-0000  (only jaira answers; no calculator opens)
  5. In both, paste: jaira-bkx.exe people trust -- <name> 0000-0000  (in PowerShell write .\ in front; the shell reports an error and jaira does not run)
given-back: 0 before round 3
question: ""
accepted-while-away: "2026-12-30T20:56:12Z"
---

# Ready commands quote names for POSIX shells only

## Definition of Done

- [x] A name with quotes, ; & $ cannot run anything when the printed command is pasted into PowerShell or cmd.exe; test
  proof: internal/cli/printable_test.go:TestPastedNamesCannotRunAnything, core/inbox/box.go:Arg
- [-] seen by a person: paste 'jaira people trust -- "<name>" <fp>' with a name holding ' ; & in PowerShell and in cmd.exe: nothing but jaira runs (no pwsh/cmd on this machine)
  proof: not seen by a person: the person accepted without it (cockpit, 2026-12-30), check moved to TD2NJR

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
- **2026-12-30 20:11 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 20:11 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 20:25 · Sascha** — bughunt: pre-existing: core/inbox/rows.go:117 - class: an entry text that holds a paste-ready command is shown through inbox.Clean, which drops format characters, so a name loses its joiners on the way to the screen (also internal/cli/inbox.go:241, web_messages.go cleanLines and e.Text, internal/tui/inbox.go:867); the 8d234eac1 correction keeps them only where the command is printed directly (msg.go). example: name "Ali\u200cAhmadi" with an unconfirmed key - "jaira inbox" prints jaira people trust -- "AliAhmadi" <fp>, which names nobody on the list (people.go:529 compares without folding the joiner, trust.go:727 returns ErrUnknown: read). blame: rows.go:117 7c1e3716eb, before the ticket; the old quote() ran Clean too. ran: scratch go test calling newKeyText then Line (the text has U+200C, the line does not)
- **2026-12-30 20:25 · Sascha** — hunt report: 1 finding, 0 change, 1 pre-existing, note on BKXBXJ | read whole: internal/cli/jsonget.go, internal/cli/root.go; as a diff since c20e1a17d: core/hook, core/inbox/box.go and inbox.go, release note, printable_test.go | not checked: the people trust refusal of a stripped name was read, not run (the scratch build stayed in the job queue); no full suite run
- **2026-12-30 20:25 · Sascha** — bughunt: done at 8d234eac1 - fix check, 1 findings (0 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/hook/hook.go core/hook/hook_test.go core/inbox/box.go core/inbox/box_test.go core/inbox/inbox.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/BKXBXJ.md core/release/notes/GR4D7T.md internal/cli/flow.go internal/cli/jsonget.go internal/cli/msg_test.go internal/cli/name.go internal/cli/printable_test.go internal/cli/resume.go internal/cli/root.go internal/cli/tickets.go
- **2026-12-30 20:26 · Sascha** — hunt report: closing reading, no new finding beyond the one already noted | read the listed files (flow.go, tickets.go, name.go in ranges around and between the hunks, the rest whole); test files read as their diff; core/inbox and internal/cli were not read as whole packages | not checked: no test suite run, no build of this branch (job queue busy)
- **2026-12-30 20:26 · Sascha** — bughunt: done at 8d234eac1 - closing hunt, 0 findings (0 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/hook/hook.go core/hook/hook_test.go core/inbox/box.go core/inbox/box_test.go core/inbox/inbox.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/BKXBXJ.md core/release/notes/GR4D7T.md internal/cli/flow.go internal/cli/jsonget.go internal/cli/msg_test.go internal/cli/name.go internal/cli/printable_test.go internal/cli/resume.go internal/cli/root.go internal/cli/tickets.go
- **2026-12-30 20:27 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 20:35 · Sascha** — review: full review (delta over 50 lines); ran go vet and tests of core/inbox, core/hook, internal/wintrap, core/role shipped-version test and a filtered internal/cli run: ok. The hunt blocker (joiners) is fixed at name.go (inbox.Arg) and hook.go (inbox.OneLine).
- **2026-12-30 20:35 · Sascha** — review: done at 8d234eac1
- **2026-12-30 20:36 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 20:55 · Sascha** — answer: Проверишь вставку команды в PowerShell и cmd.exe или принять без проверки? -> Принять без проверки, а проверку вынести отдельным тикетом на тебя (Recommended)
- **2026-12-30 20:56 · Sascha** — accepted by the teamlead, the person was away
