---
id: 01MAFNAXWPT0W1Q194SSJMDM7T
title: "Web board: write the service files and the first-paint theme script independently of Kanzo"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "The parts of the web board that read closest to Kanzo's source are jaira's own text, so jaira stays plain MIT."
context: |-
  Three small parts of feat/web-board read close to Kanzo (AGPL-3.0), while jaira is MIT.
  Where: core/service/service.go (the macOS plist and the Windows task XML), core/web/ui/index.html (the script that sets the theme before the first paint), core/web/ui/public/sw.js (two event listeners).
  What triggered it: a text comparison of both repositories on 2026-12-22, asked for by Kinan. Longest shared run: 76 tokens, in the plist.
  Already known: most of the overlap is the file format Apple and Microsoft prescribe. No shared icons, images or palette, and no other longer match in core/web/ui.
  Limit: those formats fix the element names, so some equal lines always remain. Whoever does this ticket has seen both sources, so this is a rewrite, not a clean-room build.
definition-of-done: "The plist and the task XML are built from Go data, not from an XML text template, and every existing test in core/service passes"
tags:
  - web
blocked-by: []
related: []
commits:
  - b46daddc05dd3500ea8c6c96f5acb0543774cc96
  - 9198cd003f6b46ed3af52e304fd0a846e7393288
  - 19d0f04811001daee21f91fb7a6d1a461d93645d
created-at: 2026-12-22T19:58:28Z
updated-at: 2026-12-22T21:09:38Z
updated-by: Kinan
claimed-by: DZQ75T-3435294
claimed-at: 2026-12-22T19:59:01Z
outcome-what: "core/service builds the launchd plist and the Windows task XML from Go data through encoding/xml; index.html states the theme rule of theme.ts in its own words, with a test that holds the two together; sw.js has no listeners; dist rebuilt"
outcome-why: These parts read close to Kanzo (AGPL-3.0) and jaira is MIT
outcome-resolves: "What still matches Kanzo there is only what Apple, Microsoft, systemd and HTML prescribe; the installed service files mean the same as before"
review-summary: "The macOS launchd file and the Windows task file are now filled from Go values and written by Go's XML encoder; before, they were text templates with values pasted in. Content is the same as before: command, port, environment, restart rule, log path. The web, --no-open and --port arguments now stand in one place for all three systems. The script in index.html that sets the theme before the first paint is written anew with the same rule as theme.ts, and a test runs it against theme.ts. The service worker sw.js lost its two listeners and is now only a comment; the browser still registers and activates it. The built files in dist match the sources. This was a delta review from b46daddc: since then only two test files changed. They now check the start, restart, time limit and battery settings of the service files and the name of the theme attribute, which closes both findings of the first review."
review-gaps: |-
  note: edge: the plist test checks the values but not the names of the keys ProgramArguments, EnvironmentVariables and StandardErrorPath, and no test checks RestartSec=5 in the systemd unit: misspelling one of those names or dropping that line still passes go test ./core/service; the shipped names and the line are right today; fix: assert them in core/service/service_test.go
  note: limit: the plist and the task XML were compared as XML with the old output and are equal in content, but were not loaded by a real launchd or Task Scheduler; there is no macOS or Windows machine here
  note: elsewhere: core/service/service.go sdQuote - a $ or a quote in the path of the binary gives a unit systemd cannot start, there before this change, ticket 77RRBS
  note: elsewhere: core/service/service.go Uninstall - drops the error of the stop command and reports success, there before this change, ticket CJ74SP
test-verdict: "pass: round 2 changes tests only; go test ./core/service and npm test (496) green; nine broken variants of service.go and one of index.html each fail them; full suite, -race and e2e were green at b46daddc, shipped code unchanged since; not installed on a real macOS or Windows machine"
hunt-verdict: "pass: 0 findings at 9198cd00; two older faults in core/service are 77RRBS and CJ74SP"
review-verdict: "accept: all five definition-of-done items hold, both findings of the first review are closed, no blocker"
review-round: 2
review-verdict-gaps: |-
  note: edge: the plist test checks the values but not the names of the keys ProgramArguments, EnvironmentVariables and StandardErrorPath, and no test checks RestartSec=5 in the systemd unit: misspelling one of those names or dropping that line still passes go test ./core/service; the shipped names and the line are right today; fix: assert them in core/service/service_test.go
  note: limit: the plist and the task XML were compared as XML with the old output and are equal in content, but were not loaded by a real launchd or Task Scheduler; there is no macOS or Windows machine here
  note: elsewhere: core/service/service.go sdQuote - a $ or a quote in the path of the binary gives a unit systemd cannot start, there before this change, ticket 77RRBS
  note: elsewhere: core/service/service.go Uninstall - drops the error of the stop command and reports success, there before this change, ticket CJ74SP
review-check: |-
  1. cd /home/rukawa/orca/workspaces/jaira/jmdm7t
  2. Build the binary (Go runs in a container): mkdir -p /tmp/jmdm7t-check && docker run --rm -u $(id -u):$(id -g) -e HOME=/tmp -e CGO_ENABLED=0 -v "$PWD":/s -v /tmp/jmdm7t-check:/out -v $HOME/go/pkg/mod:/go/pkg/mod -w /s golang:1.27 go build -buildvcs=false -o /out/jaira ./cmd/jaira - it ends without an error.
  3. Run /tmp/jmdm7t-check/jaira web --no-open --port 4799 - it prints http://127.0.0.1:4799/ and keeps running.
  4. Open http://127.0.0.1:4799/ in Chrome, open Settings and pick the dark theme - the page turns dark.
  5. Press F5 several times - the page stays dark, with no white flash.
  6. Pick the light theme and press F5 - the page stays light, with no dark flash.
  7. Open http://127.0.0.1:4799/sw.js - you see four comment lines and no addEventListener.
  8. Press Ctrl-C in the terminal - the board stops.
  9. The service files have no safe check by hand: installing would replace the service on this machine. go test ./core/service covers them. A real install on macOS or Windows is untested.
round: 2
back-from: review
back-by: lane
back-count: 1
---

# Web board: write the service files and the first-paint theme script independently of Kanzo

## Definition of Done

- [x] The plist and the task XML are built from Go data, not from an XML text template, and every existing test in core/service passes
  proof: core/service/service.go putPlist, Plist, taskDef, TaskXML; go test ./core/service passes with service_test.go unchanged
- [x] The installed service behaves as before: same command, port, environment, restart rule and log path on each system
  proof: old and new plist, task XML and unit parsed and compared for one spec with special characters, with and without environment and user: equal; not installed on a real macOS or Windows machine
- [x] index.html picks the first-paint theme by the same rule as shared/lib/theme.ts, for a saved, an unknown, a missing and an unreadable choice
  proof: src/shared/lib/theme.test.ts 'the first-paint script of index.html picks the theme theme.ts picks'
- [x] sw.js carries no listener the board does not need
  proof: core/web/ui/public/sw.js holds a comment only; core/web/web_test.go TestServesInstallFiles and e2e pass
- [x] core/web/ui/dist is what the sources build, and go test ./... and npm test pass
  proof: npm run build leaves dist as committed; go test ./... 42 packages ok; npm test 496 pass; e2e 144 pass in Chromium and in Firefox

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 20:09 · Kinan** — bughunt: pre-existing: core/service/service.go:349 - class: characters systemd does not accept or unescape in the executable path of ExecStart are escaped as if they were in an argument, and Validate (line 80) does not refuse them, so the unit written cannot start; examples: "$" becomes "$$", which systemd does not collapse in the program path, so it looks for a directory literally named "a$$b"; a double or single quote gives "Executable path contains special characters" and a unit that is not loaded. TestUnitQuotesExecutableAndEnvironment pins the "$$" and the quote output as right. blame: f3cc304e (before the ticket); line 358, which calls it, was rewritten by this ticket, but its output is byte-identical to the old code (compared both versions). ran: systemd-analyze --user verify on a scratch unit, systemd 257 ("Command .../a$$b/jaira is not executable", while a single "$" passes)
- **2026-12-22 20:09 · Kinan** — bughunt: pre-existing: core/service/service.go:295 - class: Uninstall drops the error of the command that stops the service and then reports success, also at 297 (launchctl bootout); example: "systemctl --user disable --now" fails because the shell has no user bus (XDG_RUNTIME_DIR unset, as under su or cron): the unit file is deleted, the command prints "service stopped and removed", the board keeps running and the enable symlink stays, and a second --uninstall-service says "no service is installed", so it cannot be repaired by running it again. blame: f3cc304e (before the ticket). ran: scratch go test with a Runner that always fails: Uninstall returned (true, nil) with the file gone, the second call (false, nil); "systemctl --user is-active" without XDG_RUNTIME_DIR exits 1 with "Failed to connect to user scope bus"
- **2026-12-22 20:09 · Kinan** — hunt report: 2 findings, 0 of them change, both as notes on JMDM7T | read whole: core/service (service.go, service_test.go), core/web/ui index.html, sw.js, theme.test.ts, both dist copies; also their neighbours theme.ts, install.svelte.ts and the callers in internal/cli/web_service.go; old and new Unit, Plist and TaskXML compared over 24 inputs, no difference in content found | not checked: real launchd and Task Scheduler (no macOS or Windows here) - whether launchd takes <true></true> as it took <true/> (Python plistlib does), and whether launchctl bootstrap right after bootout can fail while the old process is still ending; the page and service worker were not run in a browser
- **2026-12-22 20:09 · Kinan** — bughunt: done at b46daddc - 2 findings (0 change, 2 pre-existing) in 4 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/service/service.go core/web/ui/dist/index.html core/web/ui/dist/sw.js core/web/ui/index.html core/web/ui/public/sw.js core/web/ui/src/shared/lib/theme.test.ts
- **2026-12-22 20:15 · Kinan** — review: done at b46daddc
- **2026-12-22 20:15 · Kinan** — review: fix-now: 1. no test pins what the rewritten plist and task XML carry beyond command, log path and user: with KeepAlive removed, RunAtLoad or the logon trigger set to false, RestartOnFailure at 0 or ExecutionTimeLimit removed, go test ./core/service still passes; fix: assert these keys in TestPlistRoundTripsHostileStrings and TestTaskXMLQuotesTheCommandLine (core/service/service_test.go) 2. the first-paint test ignores the attribute name (setAttribute: (_, v)), so writing data-thme instead of data-theme in core/web/ui/index.html passes all 496 tests and the light flash comes back; fix: record a value only when the name is data-theme (core/web/ui/src/shared/lib/theme.test.ts)
- **2026-12-22 20:16 · Kinan** — round 2, tests only: service_test.go now asserts every plist and task XML key that sets a start, restart, limit or right; theme.test.ts records the value only under data-theme. Nine broken variants of service.go and one of index.html each fail the tests now. dist and the shipped code are unchanged since b46daddc.
- **2026-12-22 20:17 · Kinan** — hunt report: 0 findings, 0 of them change | read as a diff since b46daddc: core/service/service_test.go, core/web/ui/src/shared/lib/theme.test.ts (tests only; no shipped file changed, no new file); go test ./core/service passes, the theme test passes under node --test, and on a scratch copy five broken variants of service.go and one of index.html each fail them | not checked: real launchd and Task Scheduler (no macOS or Windows here); the full test suites and the e2e were not run in this round; the hunter saw the ticket text by accident through jaira show, so this round was not blind to its story
- **2026-12-22 20:17 · Kinan** — bughunt: done at 9198cd00 - 0 findings (0 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/service/service.go core/service/service_test.go core/web/ui/dist/index.html core/web/ui/dist/sw.js core/web/ui/index.html core/web/ui/public/sw.js core/web/ui/src/shared/lib/theme.test.ts
- **2026-12-22 20:18 · Kinan** — review: done at 9198cd00
- **2026-12-22 20:32 · Kinan** — accepted by Kinan on 2026-12-22 in the session ('move them to done'); the agent carried out the move with --force on that instruction
