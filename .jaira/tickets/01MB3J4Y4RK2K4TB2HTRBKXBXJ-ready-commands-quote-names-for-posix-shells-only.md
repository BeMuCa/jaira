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
updated-at: 2026-12-30T19:16:44Z
updated-by: Sascha
claimed-by: NVV6MG-1852277
claimed-at: 2026-12-30T19:00:55Z
outcome-what: "Pasted commands quote names with double quotes, or print NAME where no quoting is safe in all shells"
outcome-why: Single quotes do not protect in PowerShell or cmd.exe
outcome-resolves: inbox.Arg is used by every command that carries a name from the people list
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
test-verdict: "pass: go test ./core/inbox ./core/hook ./internal/wintrap, core/role installed-files test, internal/cli -run Show|Pasted|Inbox|Msg|People|Whoami|Name|Resume|List|Next|Lane|Hook|Web all rc=0; scratch board: title with ESC/BEL prints as plain text in show and list, unknown id exits 5; change writes nothing to the store; whole suite not run; seen by a person (PowerShell/cmd.exe) left open"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
