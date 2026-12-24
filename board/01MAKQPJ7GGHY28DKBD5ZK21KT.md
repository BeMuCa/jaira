---
id: 01MAKQPJ7GGHY28DKBD5ZK21KT
title: "Ein ssh-Alias in origin (github-jaira:...) wird als GitHub oder GitLab erkannt"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "reap.sh, das Cockpit und die PR-Rolle arbeiten auch dort, wo origin ueber einen Host-Alias aus ~/.ssh/config geht, ohne eine Einstellung von Hand."
context: |-
  Am 2026-12-24 auf einem frisch eingerichteten Server: origin ist 'github-jaira:<konto>/jaira.git', ein Alias in ~/.ssh/config fuer einen Deploy-Key (HostName ssh.github.com).
  reap.sh meldet dann fuer jedes Ticket 'kept ...: cannot tell the forge from origin' und raeumt nie auf: Tabs, Worktrees und Branches bleiben liegen, je Worker rund 300 MB.
  Umgangen mit 'git config jaira.forge github'. Wer jaira neu installiert, weiss das nicht.
  Stellen: core/role/builtin/jaira-dispatcher/scripts/reap.sh (um 244-256, 449, 657), forgeOf/forgeRepo im Cockpit (core/mod/builtin/jaira-cockpit/hooks), pr-round.sh der PR-Rolle; alle sollen dieselbe Regel haben.
  Bekannt: 'ssh -G <alias>' nennt den echten Hostnamen ohne Verbindung; ssh.github.com und altssh.gitlab.com sind die Hosts fuer Port 443. jaira.forge gewinnt weiter.
definition-of-done: "Mit einem ssh-Alias auf github.com, ssh.github.com oder einen GitLab-Host erkennen reap.sh, Cockpit und PR-Rolle die Forge ohne jaira.forge; Test je Stelle"
tags:
  - cli
  - cockpit
blocked-by: []
related: []
commits: []
created-at: 2026-12-24T09:56:44Z
updated-at: 2026-12-24T09:56:44Z
---

# Ein ssh-Alias in origin (github-jaira:...) wird als GitHub oder GitLab erkannt

## Definition of Done

- [ ] Mit einem ssh-Alias auf github.com, ssh.github.com oder einen GitLab-Host erkennen reap.sh, Cockpit und PR-Rolle die Forge ohne jaira.forge; Test je Stelle
- [ ] jaira.forge gewinnt weiter; ohne ssh oder bei unbekanntem Host bleibt die heutige Meldung; Test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

