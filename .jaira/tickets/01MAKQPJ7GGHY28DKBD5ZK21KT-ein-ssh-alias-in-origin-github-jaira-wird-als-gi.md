---
id: 01MAKQPJ7GGHY28DKBD5ZK21KT
title: "Ein ssh-Alias in origin (github-jaira:...) wird als GitHub oder GitLab erkannt"
status: in-progress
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
updated-at: 2026-12-24T18:03:12Z
updated-by: Sascha
claimed-by: NVV6MG-1760849
claimed-at: 2026-12-24T17:02:01Z
---

# Ein ssh-Alias in origin (github-jaira:...) wird als GitHub oder GitLab erkannt

## Definition of Done

- [x] Mit einem ssh-Alias auf github.com, ssh.github.com oder einen GitLab-Host erkennen reap.sh, Cockpit und PR-Rolle die Forge ohne jaira.forge; Test je Stelle
  proof: core/pr/forge_test.go TestForgeOf; core/role/forge_test.go TestReapLooksUpAnSSHAlias, TestReapTellsGlabTheProjectBehindAnSSHAlias, TestPRRoleAsksJairaForTheForge; cockpit board.test.ts 'origin behind an ssh alias', 'a GitLab of its own behind an ssh alias'
- [x] jaira.forge gewinnt weiter; ohne ssh oder bei unbekanntem Host bleibt die heutige Meldung; Test
  proof: TestForgeOf cases 'alias, jaira.forge the other', 'no ssh', 'unknown host'; TestReapLooksUpAnSSHAlias (kept: cannot tell the forge from origin; jaira.forge gitlab wins)
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/ZK21KT.md
- [x] One place decides the forge: 'jaira roles forge'; jaira pr, reap.sh, land.sh, the cockpit and jaira-role-pr use it, and gh/glab get the real address, never the alias
  proof: core/pr/forge.go ForgeOf, internal/cli/roles.go newRolesForgeCmd; callers: core/pr/pr.go connect, reap.sh read_forge, land.sh, cockpit register.tsx forgeRepo, jaira-role-pr SKILL.md
- [x] Acceptance rule: a host that works today keeps its address (github.com, GitHub Enterprise, a GitLab under its own name); only a host that is no forge by itself, or an alias of one, is rewritten
  proof: TestForgeOf cases 'a GitLab whose ssh goes elsewhere keeps its name', 'GitHub Enterprise', 'github.com asks no ssh'; core/pr/remote_test.go TestReadGitHubEnterprise

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] one Go function settles forge, address and host of origin (core/pr/forge.go), 'jaira roles forge' prints it
- [x] reap.sh, land.sh, cockpit and jaira-role-pr ask that command instead of matching the URL
- [x] glab gets host and project named where origin is an alias
- [x] tests with a made-up ssh config; docs, release note, shipped hashes

## Progress
- **2026-12-24 17:01 · Sascha** — teamlead 2026-12-24, rules on this server: on upstream/master, alone, small. The cockpit shows the same fault after an Accept: 'pull requests not checked (gh repo view: error connecting to github-jaira)': cover it too, one place decides the forge. Test with a made-up ssh alias in a throwaway ssh config, never read or change the real ~/.ssh. Only tests of what the change touches plus internal/wintrap and core/role TestEveryInstalledFileIsAShippedVersion; no whole suite. feat/dprt1v, feat/wctrbp and feat/6z68hg change role scripts and texts too: keep apart from their lines. Push to origin (the fork) after every commit, never to upstream; no pull request. Small runs through 'heavy --small', heavy ones through 'heavy'; TMPDIR=$HOME/.cache/go-tmp. Leave jaira-web (7420), jaira-web-preview (7421), ~/.cache/jaira-preview and ~/.jaira alone. Never install into ~/.local/bin.
- **2026-12-24 17:02 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 17:17 · Sascha** — Decided: the rule lives in the binary (core/pr/forge.go) and scripts ask 'jaira roles forge'; a copy of ssh -G in bash, TypeScript and Go would be three rules again. Found out: neither gh repo view <alias url> nor glab (1.141, any command) looks an ssh alias up, so knowing the forge is not enough - the address has to be rewritten to https://<real host>/<path>; for glab also -R/--hostname. That is also the cockpit's 'error connecting to github-jaira', with jaira.forge set or not. land.sh had the same *github.com* match, so it is in too. Limit: core.sshCommand / GIT_SSH_COMMAND with a config of its own is not read, only plain ssh.
- **2026-12-24 17:17 · Sascha** — waiting: test runs in the heavy queue (own background run) since 17:17
