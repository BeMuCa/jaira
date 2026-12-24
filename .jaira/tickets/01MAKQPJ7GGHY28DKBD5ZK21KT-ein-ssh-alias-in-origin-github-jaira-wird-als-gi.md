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
commits:
  - 95dd519edfd22fa4f9b2d9595386622649b1c0b1
  - baa6a79aed82d2f0f98cc4cd267fcb4d6d269f4c
  - 369d73e730b3bd9a893dd23ab4a639113f479538
created-at: 2026-12-24T09:56:44Z
updated-at: 2026-12-24T18:48:47Z
updated-by: Sascha
claimed-by: NVV6MG-1760849
claimed-at: 2026-12-24T17:02:01Z
outcome-what: "New 'jaira roles forge' (core/pr/forge.go) says which forge origin is on and the address gh/glab take; it resolves a ~/.ssh/config alias with ssh -G. jaira pr, reap.sh, land.sh, the cockpit and jaira-role-pr use it instead of matching the URL themselves."
outcome-why: "With origin github-jaira:... reap.sh never cleaned up and the cockpit could not check pull requests: the alias names no forge, and gh/glab cannot reach it."
outcome-resolves: "Aliases of github.com, ssh.github.com and GitLab hosts are recognised without jaira.forge, which still wins; without ssh or on an unknown host the old message stays. Hunt findings of rounds 1 and 2 fixed, each with a test."
review-summary: none
review-gaps: |-
  nothing to remove: the cockpit's own forgeOf, parseRemote and ghRepoOf went with the change; server.sh url_id compares two remotes by name and is another question
  round 2: nothing to remove in the fix
  round 3: nothing to remove in the fix
test-verdict: "pass on own passes, see hunt"
hunt-verdict: "fail: bughunt done at 369d73e73, 2 change (1 blocker)"
round: 4
back-from: testing
back-by: lane
back-count: "0"
---

# Ein ssh-Alias in origin (github-jaira:...) wird als GitHub oder GitLab erkannt

## Definition of Done

- [x] Mit einem ssh-Alias auf github.com, ssh.github.com oder einen GitLab-Host erkennen reap.sh, Cockpit und PR-Rolle die Forge ohne jaira.forge; Test je Stelle
  proof: core/pr/forge_test.go TestForgeOf; core/role/forge_test.go TestReapLooksUpAnSSHAlias, TestReapTellsGlabTheProjectBehindAnSSHAlias, TestPRRoleAsksJairaForTheForge; cockpit board.test.ts 'origin behind an ssh alias', 'a GitLab of its own behind an ssh alias'
- [x] jaira.forge gewinnt weiter; ohne ssh oder bei unbekanntem Host bleibt die heutige Meldung; Test
  proof: TestForgeOf cases 'alias, jaira.forge the other', 'no ssh', 'unknown host'; TestReapLooksUpAnSSHAlias (kept: cannot tell the forge from origin; jaira.forge gitlab wins)
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/ZK21KT.md
- [x] One place decides the forge: 'jaira roles forge'; jaira pr, reap.sh, land.sh, the cockpit and jaira-role-pr use it, and gh/glab get the real address instead of an alias (a name with a dot counts as the host's own, unless github.com or gitlab.com is behind it or it is <real host>-suffix)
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
- **2026-12-24 18:04 · Sascha** — waiting: bug hunt (background agent) since 18:04; own passes run
- **2026-12-24 18:08 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:261-264,294,455 - class: a GitLab fork whose origin is an ssh alias; -R/fullPath now name origin itself, the fork, and forked_from_project is never read, but the merge request lives on the parent; example: origin gl:me/app.git, upstream git@gitlab.example.com:team/app.git, jaira.forge gitlab: a merged ticket stays "waiting ... has no merged pull request" for good. Before the change glab was left to pick the remote upstream and the ticket was reaped, so this is a regression; ran: old and new reap.sh --dry-run on that repository with a stub glab that answers for the parent only (old: would remove, new: waiting; new call carries -R https://gitlab.example.com/me/app); that glab prefers upstream is from the help text of reap.sh, not tried on a live GitLab
- **2026-12-24 18:08 · Sascha** — bughunt: change: blocker: core/pr/forge.go:114 - class: an ssh alias is handed to gh/glab as the address although ssh -G named the real host. (a) any alias with "gitlab" and a dot in its name is taken for a GitLab own name; example: git@gitlab.example.com-work:g/p.git and git@gitlab.work:g/p.git, both HostName gitlab.example.com, give repo = the alias, host empty, while the alias gl is rewritten. (b) a real host that names no forge, with jaira.forge set; example: ghe-work:team/app.git, HostName ghe.example.com, jaira.forge github gives repo ghe-work/team/app, host ghe-work (failed before the change too); ran: jaira roles forge --json with a made-up ssh config, exit 0 each time
- **2026-12-24 18:08 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1444-1449 - class: the cockpit beside a jaira without "roles forge"; MIN_JAIRA (board.ts:1035) still allows 0.3.7 and the mod installs on its own from the marketplace. An older jaira prints the help of "roles" and exits 0, not 2 as the test "jaira roles forge fails" assumes, so originOf gives undefined = no forge; example: origin on github.com with jaira 0.6.16: Accept says the repository needs an origin on GitHub or GitLab and opens no pull request, askPullRequest answers false (none) instead of unknown; ran: jaira 0.6.16 roles forge --json (help text, exit 0), the rest read
- **2026-12-24 18:08 · Sascha** — bughunt: change: core/role/builtin/jaira-teamlead/scripts/land.sh:66-76 - class: a GitHub Enterprise origin now passes the GitHub check, but host is never read and every later gh call gets owner/repo without it (gh pr view, checks, merge, and the merge line for the person); example: jaira.forge github, origin git@ghe.example.com:team/app.git: gh asks its default host, github.com where it is signed in there, for team/app - before, land.sh stopped with "origin is not on GitHub"; the headRefName check and --match-head-commit keep a wrong merge away; read
- **2026-12-24 18:08 · Sascha** — bughunt: change: internal/cli/roles.go:183-187 with reap.sh:258,484 - class: --default is checked before it is needed and not lower-cased as jaira.forge is; reap.sh passes the raw jaira.forge of the board. Example: board jaira.forge "GitHub" (accepted for the board itself), a further repository of .jaira/repos on github.com: exit 2, reap.sh hides it and every ticket is kept with "cannot tell the forge from origin"; ran: jaira roles forge --json --default GitHub on git@github.com:me/j.git (exit 2), the reap.sh part read
- **2026-12-24 18:08 · Sascha** — bughunt: pre-existing: core/pr/forge.go:71 - class: the forge is looked for in the whole URL, path included, not in the host; example: git@gitlab.com:group/github.com-mirror.git is github, repo gitlab.com/group/github.com-mirror; an unknown host with gitlab in the path is gitlab; the same switch stood in forgeOf of core/pr/pr.go and in reap.sh before 95dd519ed (git show 95dd519ed~1:core/pr/pr.go); ran: jaira roles forge --json
- **2026-12-24 18:09 · Sascha** — hunt report: 6 findings, 5 change (3 blocker), 1 pre-existing, all notes on ZK21KT | read whole: core/pr/forge.go, remote.go, pr.go, reap.sh, land.sh, roles forge command; read in part: gitlab.go, cockpit board.ts and register.tsx (the forge and pull request parts), jaira-role-pr SKILL.md, internal/cli/roles.go, the test files (diff) | not checked: a live GitLab or GitHub Enterprise, macOS and Windows ssh; the hunter had opened the ticket text before reading the role, so not fully blind
- **2026-12-24 18:09 · Sascha** — bughunt: done at 95dd519ed - 6 findings (5 change, 1 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/pr/forge.go core/pr/forge_test.go core/pr/pr.go core/pr/remote.go core/release/notes/ZK21KT.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/scripts/land.sh core/role/forge_test.go core/role/pr_round_test.go core/role/reap_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/roles.go
- **2026-12-24 18:11 · Sascha** — fixed after hunt 1: an alias is what cannot be a host's own name (core/pr/forge.go aliasOf); reap.sh asks a GitLab fork's parent; an older jaira is named, not read as 'no forge'; land.sh refuses GitHub Enterprise again; --default in any case and only looked at when needed. Limit kept: a dotted alias that itself says gitlab (gitlab.work) cannot be told from a GitLab's own name whose ssh goes elsewhere; it is recognised as GitLab, but glab gets it as written. MIN_JAIRA stays 0.3.7: raising it would warn everyone over one button. Pre-existing left for the person: the forge is searched in the whole URL, path included; tightening it could break a host that is found by its path today.
- **2026-12-24 18:11 · Sascha** — waiting: tests of the fix in the heavy queue (own background run) since 18:11
- **2026-12-24 18:18 · Sascha** — waiting: bug hunt round 2 (background agent) since 18:18
- **2026-12-24 18:24 · Sascha** — bughunt: change: blocker: core/pr/forge.go:94-106 (aliasOf) - class: a host's own name that works today is taken for an alias, and gh/glab get the machine ssh is sent to, where they have no login. (a) strings.HasPrefix(r.Host, host) is also true for a short internal HostName, not only for <real host>-work; examples: git@gitlab.example.com:g/p.git with HostName gitlab gives https://gitlab/g/p, host gitlab; git@ghe.example.com:t/a.git with HostName ghe and jaira.forge github gives ghe/t/a, host ghe. (b) set is only jaira.forge, not --default, so the last case fires where the caller already named the forge; example: a further repository of .jaira/repos, git@code.example.com:g/p.git with HostName gitlab-ssh.internal, --default gitlab gives https://gitlab-ssh.internal/g/p, while jaira.forge gitlab keeps the name. (c) a real one-label host, gitlab:g/p.git with HostName gitlab-ssh.internal, is rewritten as well; that one looks just like an alias and cannot be told apart by name. Before the ticket reap.sh left host and project to glab in all three; ran: jaira roles forge --json built from HEAD with a stub ssh on PATH, exit 0 each time; that glab/gh then fail is read, not tried on a live host
- **2026-12-24 18:24 · Sascha** — hunt report: 1 finding, 1 change (blocker), a note on ZK21KT | read whole: hooks/texts.ts only as a skim of its first lines and the changed line, the output was cut; read as a diff since 95dd519ed: forge.go, forge_test.go, reap.sh, land.sh, roles.go, register.tsx, board.test.ts, core/role/forge_test.go | not checked: a live GitLab or GitHub Enterprise, real ssh (a stub was used), the test suite was not run; the hunter had opened the ticket text before reading the role, so not blind
- **2026-12-24 18:24 · Sascha** — bughunt: done at baa6a79ae - 1 finding (1 change, 0 pre-existing) in 6 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/pr/forge.go core/pr/forge_test.go core/pr/pr.go core/pr/remote.go core/release/notes/ZK21KT.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/scripts/land.sh core/role/forge_test.go core/role/pr_round_test.go core/role/reap_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/roles.go
- **2026-12-24 18:26 · Sascha** — fixed after hunt 2: a HostName without a dot is a machine, never a forge's name, and a caller's --default counts as told. Accepted limit (c): one-label 'gitlab:g/p.git' with HostName gitlab-ssh.internal is taken for an alias - 'Host gitlab' in ~/.ssh/config is the usual way to write one, and by name the two cannot be told apart.
- **2026-12-24 18:27 · Sascha** — waiting: bug hunt round 3 (background agent) since 18:27
- **2026-12-24 18:47 · Sascha** — bughunt: change: blocker: core/pr/forge.go:41,107 (told = fallback != "") - class: any --default, also one that contradicts the host ssh names or is no forge at all, switches the alias lookup off; the fallback then beats what origin says, against its own help ("the answer where neither jaira.forge nor origin names one"). Hits an alias with a dot that names no forge. Example: git@code.example.com:g/p.git, HostName gitlab.example.com: without --default gitlab, with --default github it is github, repo and host code.example.com; with --default gitea exit 3 no_forge. Reached from reap.sh:497 (read_forge "$boardforge"): a GitHub board with such a further repository in .jaira/repos asks gh and keeps every ticket. Only a fallback equal to the forge ssh names says nothing new and may keep the name. Came with 369d73e73, at 95dd519ed --default github still gave gitlab; ran: jaira roles forge --json built from HEAD and from 95dd519ed, stub ssh on PATH; the reap.sh part read
- **2026-12-24 18:47 · Sascha** — bughunt: change: core/pr/forge.go:102 - class: an alias whose HostName has no dot is never looked up, so a GitLab under a one-label intranet name is not recognised behind an alias. Example: work:g/p.git, HostName gitlab: exit 3 no_forge; with jaira.forge gitlab the address stays work:g/p.git with an empty host, which glab cannot reach. Not marked a blocker: it stops with the old message and names no wrong forge. The guard is needed only where the written host has a dot (gitlab.example.com with HostName gitlab); an alias without one has no name of its own to protect. Came with 369d73e73, at 95dd519ed it gave https://gitlab/g/p; ran: jaira roles forge --json built from HEAD and from 95dd519ed, stub ssh on PATH; that glab fails is read
- **2026-12-24 18:47 · Sascha** — hunt report: 2 findings, 2 change (1 blocker), notes on ZK21KT | read as a diff since baa6a79ae: forge.go, forge_test.go; no other file changed since | not checked: a live GitLab or GitHub Enterprise, real ssh (a stub was used), the test suite was not run; the hunter had opened the whole ticket before reading the role, so not blind
- **2026-12-24 18:47 · Sascha** — bughunt: done at 369d73e73 - 2 findings (2 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/pr/forge.go core/pr/forge_test.go core/pr/pr.go core/pr/remote.go core/release/notes/ZK21KT.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/scripts/land.sh core/role/forge_test.go core/role/pr_round_test.go core/role/reap_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/roles.go
- **2026-12-24 18:48 · Sascha** — decision (worker 2026-12-24): the rule that swaps the address of a host with a dot which names no forge goes, and with it the 'told' switch. All three rounds of findings came from guessing whether such a name is an alias. A name with a dot now counts as the host's own: the forge ssh -G names is still recognised, the address stays as written. Only github.com/gitlab.com behind it, a name without a dot, and <real host>-suffix are rewritten.
