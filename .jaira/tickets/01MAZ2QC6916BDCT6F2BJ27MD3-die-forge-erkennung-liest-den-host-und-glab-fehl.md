---
id: 01MAZ2QC6916BDCT6F2BJ27MD3
title: "Die Forge-Erkennung liest den Host, und glab-Fehler nennen ihren Grund"
status: in-progress
ready: true
creator: Sascha
goal: "jaira erkennt GitHub oder GitLab am Host von origin, und eine Fehlermeldung von glab nennt den Grund"
context: |-
  jaira haelt manche GitLab-Repos fuer GitHub und umgekehrt.
  core/pr/forge.go namedBy sucht 'github.com' und 'gitlab' in der ganzen Adresse von origin, auch im Pfad und im Benutzernamen.
  Beispiel: https://gitlab.com/mirror/github.com-tools.git gilt als github, https://gitlab-bot:x@bitbucket.org/o/r.git als gitlab.
  Folge: gh wird nach einem GitLab-Projekt gefragt; mit .jaira/tests ci gilt still 'affected'. Umweg heute: git config jaira.forge gitlab.
  Zweitens: core/pr/pr.go classify behaelt nur die erste Zeile von stderr. glab 1.114 beginnt jeden Fehler mit der Zeile 'ERROR', also steht nur 'glab: ERROR' da statt '404 Not Found'.
  Beides gab es vor 8TC0RA; gefunden bei der Fehlersuche dort am 2026-12-28.
definition-of-done: "namedBy entscheidet nach dem Host, nicht nach Pfad oder Benutzername; Test mit den Adressen aus dem Kontext"
tags:
  - cli
  - ci
blocked-by: []
related: []
follows: 01MAY96P52Z13MG9ZBH18TC0RA
commits:
  - cc00ea5c8b077247f567db9ada863747f167b83f
created-at: 2026-12-28T19:41:04Z
updated-at: 2026-12-30T06:00:30Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-4188830
claimed-at: 2026-12-30T05:39:10Z
outcome-what: "namedBy reads only the host; classify joins glab's lines under ERROR"
outcome-why: "a path or user name picked the forge, and glab failures read just 'glab: ERROR'"
outcome-resolves: "DoD 1: TestForgeOf rows with the context's addresses; DoD 2: TestClassifyNamesTheReason. Checked: no concurrency, errors of boxed/plain/one-line, odd input (local path, user info), no permissions change"
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
test-verdict: "pass: core/pr (-race), core/settings, wintrap, role check green, vet ok; DoD 1-2 verified with the built binary: GitLab URL with github.com in path -> gitlab, gitlab-bot@bitbucket -> exit 3, fake boxed glab error -> reason shown, exit 1; change writes nothing, so no two-writers pass; whole suite: not run yet"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Die Forge-Erkennung liest den Host, und glab-Fehler nennen ihren Grund

## Definition of Done

- [x] namedBy entscheidet nach dem Host, nicht nach Pfad oder Benutzername; Test mit den Adressen aus dem Kontext
  proof: core/pr/forge.go namedBy(host); TestForgeOf rows 'github.com in the path of a GitLab', 'gitlab in the user name'
- [x] Ein Fehler von glab, der mit der Zeile 'ERROR' beginnt, nennt den Grund (z. B. 404 Not Found); Test
  proof: core/pr/pr.go reason(); TestClassifyNamesTheReason

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 05:38 · Sascha** — Teamlead 2026-12-30 (Alex away, limit short): subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 05:40 · Sascha** — namedBy takes the host (parseRemote), not the URL; an origin that names no owner/repo names no forge. glab 1.114 boxed error reproduced with 1.141 'glab repo view': reason() joins the lines under ERROR.
- **2026-12-30 05:41 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 05:41 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:41 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:41 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:46 · Sascha** — waiting: bug hunt (subagent) since 05:46
- **2026-12-30 05:48 · Sascha** — bughunt: change: blocker: core/pr/pr.go:199 (reason) - class: the whole boxed glab text is now passed on unfiltered, so whatever glab echoes reaches the screen, CI log or agent transcript, credentials included; example: origin http://oauth2:SECRET%zzPW@gitlab.example.com/g/p.git (git itself authenticates with it) - glab repo view answers: parse "https://oauth2:SECRET%zzPW@.../g/p.git": invalid URL escape, and jaira now prints that line; before the change it printed only "glab: ERROR". Narrow: needs a credential in origin with an unescaped % or space that glab cannot parse (valid URLs are not echoed with the password). ForgeOf already strips the userinfo from its own error for this reason. ran: glab 1.141.0 repo view with such URLs; git ls-remote against a local server (sends the %zz password)
- **2026-12-30 05:48 · Sascha** — bughunt: change: core/pr/pr.go:200 - class: the glab box is recognised only when the first stderr line is exactly "ERROR" after TrimSpace, so anything before or around that word hides the reason; examples: (1) CLICOLOR_FORCE=1 in the environment - the line carries ANSI codes and the message is just "glab: <escape codes>ERROR"; (2) a "! ..." warning before the box (GITLAB_TOKEN set, host not configured) - only the warning is returned, "connection refused" is lost, and its words "auth login" make it "not signed in" (the warning case printed the same before the change). ran: captured glab 1.141.0 stderr fed to classify via go test -overlay
- **2026-12-30 05:48 · Sascha** — bughunt: change: core/pr/pr.go:203-209 - class: all lines after ERROR are joined without any length limit; example: a proxy or SSO page answering 403 with HTML - glab says "failed to parse unknown error format: <whole page>", and jaira puts all of it on one line (8226 characters for a 200-line page) into the error that jaira pr, roles and the cockpit show. ran: local server with an HTML 403, stderr fed to classify
- **2026-12-30 05:48 · Sascha** — hunt report: 3 findings, all change (1 blocker), notes on J27MD3 | read whole: core/pr/forge.go, pr.go, remote.go, state.go, forge_test.go, the release note; pr_test.go in parts | not checked: real gitlab.com or a signed-in instance (glab probed only against a local server), Windows. Before running jaira hunt nothing of the ticket was read; a later grep printed a few lines of this ticket file (title, one context line about the forge and git config jaira.forge, one dod proof line).
- **2026-12-30 05:49 · Sascha** — bughunt: done at cc00ea5c8 - first hunt, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/pr/forge.go core/pr/forge_test.go core/pr/pr.go core/pr/pr_test.go core/release/notes/J27MD3.md
- **2026-12-30 06:00 · Sascha** — waiting: test run in the jaira queue (background task byj8fhxtp) since 06:00
