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
  - ebc31d0f7dd5aa643a04044113670befc918cc2a
  - cbd0d603fefcba0d83202610f8b8b2479cdd219a
created-at: 2026-12-28T19:41:04Z
updated-at: 2026-12-30T06:17:39Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-4188830
claimed-at: 2026-12-30T05:39:10Z
outcome-what: "namedBy reads only the host; glab's reason is taken from under ERROR, without userinfo or colours, cut at 300"
outcome-why: "a path or user name picked the forge, glab failures read 'glab: ERROR', and the joined text could carry a password or a whole HTML page"
outcome-resolves: "DoD 1: TestForgeOf; DoD 2: TestClassifyNamesTheReason"
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
test-verdict: "pass (round 3): core/pr, wintrap, role check ok; DoD 1-2 covered by TestForgeOf and TestClassifyNamesTheReason; whole suite: not run yet"
round: 4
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
- **2026-12-30 06:00 · Sascha** — hunt findings 1-3 fixed in reason(): userinfo dropped, colours stripped, ERROR line searched anywhere, cut at 300 runes
- **2026-12-30 06:05 · Sascha** — waiting: bug hunt, fix check (subagent) since 06:05
- **2026-12-30 06:06 · Sascha** — bughunt: change: blocker: core/pr/pr.go:217 - class: the userinfo filter stops at a double quote, so a URL whose userinfo holds one is shown unredacted (glab echoes it escaped as \"); example: origin https://oauth2:se"cr@gitlab.invalid/g/r.git, glab 1.141.0 rejects it and jaira reports: glab: parse "https://oauth2:se\"cr@gitlab.invalid/g/r.git": net/url: invalid userinfo - password in full; ran: go test calling pr.Read on a scratch repo with that origin (real glab)
- **2026-12-30 06:06 · Sascha** — bughunt: change: core/pr/pr.go:217 - class: the greedy userinfo filter runs from any :// to the last @ before the next double quote, also in unquoted prose, and eats the host, path and status; example: 'GET https://gitlab.com/api/v4/projects/g%2Fr/merge_requests: 403 {message: ask admin@corp.com}' is shown as 'GET https://corp.com}'; garbles error text only; ran: go test calling reason() on that string
- **2026-12-30 06:06 · Sascha** — hunt report: 2 findings (2 change, 1 blocker), notes on J27MD3 | read as a diff since the last round: core/pr/pr.go, core/pr/pr_test.go, with the callers in pr.go, gitlab.go, forge.go; go test ./core/pr passed | not checked: how glab formats HTTP API errors (no signed-in glab), gh error formats
- **2026-12-30 06:06 · Sascha** — bughunt: done at ebc31d0f7 - fix check, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/pr/forge.go core/pr/forge_test.go core/pr/pr.go core/pr/pr_test.go core/release/notes/J27MD3.md
- **2026-12-30 06:07 · Sascha** — waiting: bug hunt, second fix check (subagent) since 06:07
- **2026-12-30 06:16 · Sascha** — bughunt: change: blocker: core/pr/pr.go:206,219 - class: only the userinfo of a URL is redacted, but the parse error echoed from glab repeats parts of the password elsewhere (the quoted port after the URL), or cuts the URL before the @ so nothing matches; example: origin https://oauth2:SECRET/x@host/g/p.git with jaira.forge=gitlab gives stderr box [parse "https://oauth2:SECRET/x@host/g/p.git": invalid port ":SECRET" after host.] and jaira shows ... invalid port ":SECRET" after host; with SEC#RET the message is parse "https://oauth2:SEC": invalid port ":SEC" (nothing redacted); same for SEC?RET in the tail. Needs a password with an unencoded / ? or #, the unparsable case this pattern is for. gitlab.go:169 passes the raw origin to glab repo view. Lines 189 and 192 both go through reason(). ran: glab 1.141.0 repo view <url> -F json (stderr as quoted); go run of the pattern over url.Parse errors (output shows :SECRET and :SEC unredacted)
- **2026-12-30 06:16 · Sascha** — hunt report: 1 finding (change, blocker), note above | read as a diff since the last round: core/pr/pr.go core/pr/pr_test.go, plus the callers of reason and the glab repo view path in gitlab.go | not checked: jaira pr end to end (build waited in the shared queue, stopped it); no tool found that echoes an unquoted userinfo with a space or slash, so not reported
- **2026-12-30 06:16 · Sascha** — bughunt: done at cbd0d603f - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/pr/forge.go core/pr/forge_test.go core/pr/pr.go core/pr/pr_test.go core/release/notes/J27MD3.md
- **2026-12-30 06:17 · Sascha** — decision (worker 2026-12-30): the userinfo regex goes, and a glab message that is a URL parse error (parse "...) is not shown at all. All three hunt blockers come from patching pieces of the password out of a text that repeats it in places of its own choosing; this change is what made that text visible, so it takes it back whole. Valid URLs are not echoed with their password (hunt 1).
