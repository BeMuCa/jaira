---
id: 01MB3J4Y4RK2K4TB2HTRBKXBXJ
title: Ready commands quote names for POSIX shells only
status: backlog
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
updated-at: 2026-12-30T19:00:55Z
updated-by: Sascha
claimed-by: NVV6MG-1852277
claimed-at: 2026-12-30T19:00:55Z
---

# Ready commands quote names for POSIX shells only

## Definition of Done

- [ ] A name with quotes, ; & $ cannot run anything when the printed command is pasted into PowerShell or cmd.exe; test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 19:00 · Sascha** — Teamlead: carried by the worker of GR4D7T, branch feat/gr4d7t.
