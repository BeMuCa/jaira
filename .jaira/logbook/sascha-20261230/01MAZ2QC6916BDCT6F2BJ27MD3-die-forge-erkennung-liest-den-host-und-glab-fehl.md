---
id: 01MAZ2QC6916BDCT6F2BJ27MD3
title: "Die Forge-Erkennung liest den Host, und glab-Fehler nennen ihren Grund"
status: done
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
  - 8214b97cf278d0a6d87e129b6e7bd35b0baecb0a
  - 6a1d749bcb5efba6a9f9c888241ca697d2b2cb8b
  - 6a34f848d4d17f7cfcc006a96361faaf811c35f0
created-at: 2026-12-28T19:41:04Z
updated-at: 2026-12-30T12:33:39Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-966682
claimed-at: 2026-12-30T06:35:29Z
outcome-what: "namedBy reads only the host; glab's reason is taken from under ERROR, without colours, cut at 300; a URL parse error is not shown"
outcome-why: "a path or user name picked the forge, glab failures read 'glab: ERROR', and the joined text could carry a password or a whole HTML page"
outcome-resolves: "DoD 1: TestForgeOf; DoD 2: TestClassifyNamesTheReason"
executed-by: sonnet-5-6 medium
review-summary: "Delta review from 8214b97cf: the only change since is that the release note line asking to set git config jaira.forge now starts '- ! ', so jaira update and the TUI highlight it. The ticket as shipped: the forge is picked from the host of origin only; a failing glab call shows the reason under its ERROR line, without colours, cut at 300 characters; an address glab cannot parse is not shown."
review-gaps: |-
  note: edge: core/pr/pr.go reason() - glab messages other than a parse error that quote origin are now shown: a password with a raw / (oauth2:12/SECRET@) or a helper-form origin x::https://oauth2:TOKEN@ puts the secret into the error text; git can use neither without extra help; fix: drop the userinfo from the address ForgeOf hands on
  note: elsewhere: internal/cli/roles.go:240 and core/pr/gitlab.go:169,184 - an origin with a token is printed by jaira roles forge, put on glab argv and into an error message, there before this change; new ticket
  note: elsewhere: core/pr/forge.go:63 - a GitLab scp origin with a user other than git is handed to glab unchanged and read as a project path on its default host, there before this change; new ticket
  note: elsewhere: core/pr/pr.go signedOut - a sign-in phrase wrapped over two lines of glab's box is missed, so no 'run: glab auth login', there before this change; new ticket
test-verdict: "pass (round 5): only the release note's marker changed; core/release and wintrap ok; whole suite: not run yet"
round: 5
back-from: review
back-by: lane
back-count: 1
hunt-verdict: "pass: stop-after-fix, no hunt in round 5 (release note only); closing and secrets hunts at 8214b97cf stand"
review-verdict: "accept: the one fix-now of the previous review is closed; both criteria are covered by tests, no blocker. core/pr, core/release, internal/wintrap and core/role shipped-versions green on 6a1d749bc; the whole suite was not run."
review-round: 5
review-verdict-gaps: |-
  note: edge: core/pr/pr.go reason() - glab messages other than a parse error that quote origin are now shown: a password with a raw / (oauth2:12/SECRET@) or a helper-form origin x::https://oauth2:TOKEN@ puts the secret into the error text; git can use neither without extra help; fix: drop the userinfo from the address ForgeOf hands on
  note: elsewhere: internal/cli/roles.go:240 and core/pr/gitlab.go:169,184 - an origin with a token is printed by jaira roles forge, put on glab argv and into an error message, there before this change; new ticket
  note: elsewhere: core/pr/forge.go:63 - a GitLab scp origin with a user other than git is handed to glab unchanged and read as a project path on its default host, there before this change; new ticket
  note: elsewhere: core/pr/pr.go signedOut - a sign-in phrase wrapped over two lines of glab's box is missed, so no 'run: glab auth login', there before this change; new ticket
review-check: "1. cd ~/projects/.worktrees/jaira-j27md3 && go build -o ~/jaira-j27md3 ./cmd/jaira && git init -q ~/j27md3-try && cd ~/j27md3-try && git remote add origin https://gitlab.com/mirror/github.com-tools.git && ~/jaira-j27md3 roles forge -> prints a line starting with gitlab  2. git remote set-url origin https://gitlab-bot:x@bitbucket.org/o/r.git && ~/jaira-j27md3 roles forge -> says neither GitHub nor GitLab, and x is not shown  3. cd ~/projects/.worktrees/jaira-j27md3 && go test ./core/pr -run TestClassifyNamesTheReason -> ok (glab errors name the reason; seeing it by hand needs a live GitLab)  4. rm -rf ~/j27md3-try ~/jaira-j27md3 -> both are gone"
stop-after-fix: "true"
given-back: 0 before round 5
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
- **2026-12-30 06:19 · Sascha** — waiting: bug hunt, third fix check (subagent) since 06:19
- **2026-12-30 06:20 · Sascha** — bughunt: change: core/pr/pr.go:206 - class: an address glab parses as a different host is not a 'parse' error, so glab's request URL with the rest of the password in its path is shown; example: origin https://oauth2:12/SECRET@host/g/r.git (or oauth2:/SECRET) prints 'Get "https://oauth2:12/api/v4/projects/SECRET@...'; edge, not a blocker: needs a raw / in the password, and git cannot use that origin either; ran: glab 1.141.0 repo view <that url>, offline
- **2026-12-30 06:20 · Sascha** — hunt report: 1 finding, 1 change (edge, no blocker), as a note on J27MD3 | read as a diff since cbd0d603f: core/pr/pr.go, core/pr/pr_test.go, with classify/reason and their callers; glab and gh error echoes probed offline; go test ./core/pr ok | not checked: error forms of other glab or gh versions, and answers from a live forge
- **2026-12-30 06:20 · Sascha** — bughunt: done at 8214b97cf - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/pr/forge.go core/pr/forge_test.go core/pr/pr.go core/pr/pr_test.go core/release/notes/J27MD3.md
- **2026-12-30 06:21 · Sascha** — testing: note: edge: password with a raw / after digits or nothing (oauth2:12/SECRET@) is parsed by glab as another host and shows the rest in the request URL; git cannot use such an origin either; fix would be stripping userinfo from what ForgeOf hands glab
- **2026-12-30 06:21 · Sascha** — waiting: secrets-only closing hunt (subagent) since 06:21
- **2026-12-30 06:25 · Sascha** — bughunt: change: core/pr/pr.go:200-212 - class: reason() withholds only messages containing parse ", so any other glab message that quotes origin is now shown whole (up to 300 chars), where the old first line was just ERROR; example: origin in remote-helper form x::https://oauth2:<token>@gitlab.example.test/g/p.git - glab reads the whole string as a project path and the error prints ...api/v4/projects/x::https:%2F%2Foauth2:<token>@... on screen. Not marked blocker: it needs a helper prefix plus a token in origin, and git cannot fetch that without a git-remote-x helper; the plain https/ssh/scp/uppercase forms tried do not leak with glab 1.141.0. ran: built jaira, jaira pr main with a fake token and a dead proxy (exit 1, fake token in the message)
- **2026-12-30 06:25 · Sascha** — bughunt: pre-existing: internal/cli/roles.go:240 - class: the origin URL is passed on with its userinfo, also core/pr/gitlab.go:169 (on glab argv, readable in ps) and core/pr/gitlab.go:184 (in an error message); example: origin https://oauth2:<token>@gitlab.com/g/p.git makes jaira roles forge print the token; blame: 95dd519 and 696778f/907d80c (before the ticket); ran: jaira roles forge with a fake token (exit 0, token printed)
- **2026-12-30 06:25 · Sascha** — hunt report: 2 findings as notes here (1 change, not a blocker; 1 pre-existing) | read whole: core/pr/forge.go, core/pr/pr.go, the release note; followed into gitlab.go, cache.go, remote.go, roles.go; read as diff only: forge_test.go, pr_test.go (fake strings only) | not checked: gh error texts against a live gh (its first-line handling is unchanged apart from the 300-char cut), other glab versions than 1.141.0. Two probes reached gitlab.com anonymously with fake strings only, before a dead proxy was set.
- **2026-12-30 06:25 · Sascha** — secrets hunt: done at 8214b97cf - 2 findings (1 change, 0 of them a blocker, 1 pre-existing); all 12 questions answered
- **2026-12-30 06:26 · Sascha** — waiting: closing bug hunt (subagent) since 06:26
- **2026-12-30 06:28 · Sascha** — bughunt: change: core/release/notes/J27MD3.md:1 - class: a release-note line that demands an action is not marked "- ! ", so jaira update and the TUI do not highlight it; example: the first line says "set git config jaira.forge github|gitlab" for a remote whose path or user name used to decide the forge; not a blocker; read
- **2026-12-30 06:28 · Sascha** — bughunt: pre-existing: core/pr/pr.go:172 (matched at :188) - class: sign-in words are matched against the raw boxed glab output, which wraps and pads at a fixed width, so a phrase split over two lines is missed; example: stderr holds "...: 401 {message: 401" on one line and "Unauthorized}." on the next, classify returns a plain glab error instead of ErrAuth, so no "run: glab auth login" and the watch does not treat it as signed out; blame: 907d80cdb8 (before the ticket); ran: glab 1.141.0 repo view giving that output, then classify() on the captured stderr via go test -overlay (errors.Is ErrAuth = false)
- **2026-12-30 06:28 · Sascha** — bughunt: pre-existing: core/pr/forge.go:56-71 - class: an scp origin whose user is not git is handed to glab unchanged, and glab reads it as a project path on its default host instead of a URL; example: gitlab@gitlab.example.com:g/p.git (a self-hosted GitLab with its own ssh user) makes glab ask the default host for project "gitlab@gitlab.example.com:g/p.git", so jaira pr fails and the host and path go to that other server; GitHub has ghRepo for this, GitLab has nothing; blame: forge.go lines are older than the ticket; ran: GITLAB_HOST=127.0.0.1:1 glab repo view gitlab@gitlab.invalid:g/p.git -F json (request URL /api/v4/projects/gitlab@gitlab%2Einvalid:g%2Fp%2Egit)
- **2026-12-30 06:29 · Sascha** — hunt report: 3 findings as notes on J27MD3 (1 change, not a blocker; 2 pre-existing) | read whole: core/pr/forge.go, pr.go, gitlab.go, github.go, remote.go, forge_test.go, pr_test.go, the release note; callers of ForgeOf read in part | not checked: the go test suite was not run as a whole, gh error wording was not tried against the real gh, the other files of core/pr were not read; one glab probe sent a request with made-up credentials to gitlab.com
- **2026-12-30 06:29 · Sascha** — bughunt: done at 8214b97cf - closing hunt, 3 findings (1 change, 0 of them blockers, 2 pre-existing); concurrency, error paths, input, permissions checked; files: core/pr/forge.go core/pr/forge_test.go core/pr/pr.go core/pr/pr_test.go core/release/notes/J27MD3.md
- **2026-12-30 06:29 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:29 · Sascha** — waiting: review agent (run-lane.sh) since 06:29
- **2026-12-30 06:32 · Sascha** — review: done at 8214b97cf
- **2026-12-30 06:32 · Sascha** — review: fix-now: core/release/notes/J27MD3.md line 1 must start '- ! ' instead of '- ' (it asks the reader to set git config jaira.forge)
- **2026-12-30 06:32 · Sascha** — worked: review on sonnet-5-6 medium
- **2026-12-30 06:33 · Sascha** — set stop-after-fix: the review's only fix-now is the '- ! ' marker on the release note
- **2026-12-30 06:34 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:34 · Sascha** — waiting: second review agent since 06:34
- **2026-12-30 06:46 · Sascha** — waiting: covering tests in the jaira queue (background task bussnewpx)
- **2026-12-30 07:15 · Sascha** — review: done at 6a1d749bc
- **2026-12-30 07:16 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 07:16 · Sascha** — Accepted from signoff: Alex 'можешь все принять' / 'ты сделаешь сам все' (2026-12-30). Head after the hunted commit changes the release note only.
- **2026-12-30 07:16 · Sascha** — report: forge from origin's host, glab errors name their reason, pushed to origin feat/j27md3 | done, context 163k of 1000k, cache warm 60 min | whole suite: not run yet; 4 review notes (1 edge, 3 elsewhere), bundle them, not one ticket each; no acceptance page
