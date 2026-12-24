---
id: 01MAKXYTGRBH51XAH0DYXP80GG
title: Eine umbenannte Test-Binary startet sich selbst immer wieder und ueberlastet den Rechner
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Go-Test-Binary startet nie einen Hintergrundlauf von jaira, egal wie sie heisst."
context: |-
  Am 2026-12-24 brachten ueber 100 verwaiste Prozesse einen Server mit 4 Kernen auf Last 142 und 5 GB Speicher.
  Ursache: core/bgrun/bgrun.go und core/selfupdate/cache.go erkennen eine Test-Binary nur am Namen '*.test' (isTestBinary). Ein Agent baute internal/cli mit 'go test -c -race -o cli.race3'. Der Schutz griff nicht: jeder Hintergrundstart ('fetch --background', 'snapshot', 'self upgrade --check') fuehrte die ganze Suite noch einmal aus, und die startete die naechsten.
  JAIRA_NO_FETCH=1 und Geschwister halten das nicht auf, jeder Schalter stoppt nur seine eigene Art.
  Gestoppt von Hand mit pkill.
definition-of-done: "Ein Test baut eine Test-Binary mit anderem Namen (go test -c -o x) und zeigt, dass kein Hintergrundlauf startet; vor der Aenderung rot"
tags:
  - cli
  - concurrency
blocked-by: []
related: []
commits: []
created-at: 2026-12-24T11:46:06Z
updated-at: 2026-12-24T17:08:27Z
updated-by: Sascha
claimed-by: NVV6MG-495089
claimed-at: 2026-12-24T16:29:54Z
outcome-what: "bgrun and selfupdate ask testing.Testing() instead of looking for '.test' in the file name; both isTestBinary copies are gone; a test runs a renamed test binary and a go build binary and looks for the background process"
outcome-why: "a test binary built with 'go test -c -o' under another name started its own suite again without end"
outcome-resolves: "DoD 1-3. Checked: concurrency - nothing shared is added; error paths - unchanged; unusual input - any file name; permissions - do not apply. No release note: a user of jaira sees no difference"
---

# Eine umbenannte Test-Binary startet sich selbst immer wieder und ueberlastet den Rechner

## Definition of Done

- [x] Ein Test baut eine Test-Binary mit anderem Namen (go test -c -o x) und zeigt, dass kein Hintergrundlauf startet; vor der Aenderung rot
  proof: core/bgrun/spawn_unix_test.go:TestATestBinaryStartsNothingWhateverItsName, cases cli.race3/*; red before the change
- [x] bgrun und selfupdate benutzen dieselbe eine Pruefung; die fertige jaira-Binary startet ihre Hintergrundlaeufe weiter; Test
  proof: testing.Testing() in core/bgrun/bgrun.go Spawn and core/selfupdate/cache.go SpawnRefresh; core/bgrun/spawn_unix_test.go:TestATestBinaryStartsNothingWhateverItsName, cases jaira/* (go build)
- [x] every place that starts its own binary with a command a test binary would ignore asks the same check: bgrun and selfupdate, no others
  proof: core/bgrun/bgrun.go Spawn, core/selfupdate/cache.go SpawnRefresh; web.go starts '<exe> -C', which a test binary refuses

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] red test: a probe built once with go test -c -o and once with go build, run in its own process group
- [x] replace isTestBinary by testing.Testing() in all three places
- [x] run the touched packages, wintrap and TestEveryInstalledFileIsAShippedVersion

## Progress
- **2026-12-24 16:29 · Sascha** — teamlead 2026-12-24, rules on this server: on upstream/master, alone, small. feat/5nkcf2 changes core/bgrun too (one background fetch per repository) and is in review: read that diff first and keep your change apart from it. The test that builds a renamed test binary must not leave processes behind when it is red: kill its process group. Only tests of what the change touches plus internal/wintrap and core/role TestEveryInstalledFileIsAShippedVersion; no whole suite. Push to origin (the fork) after every commit, never to upstream; no pull request. Small runs through 'heavy --small', heavy ones through 'heavy'; TMPDIR=$HOME/.cache/go-tmp. Leave jaira-web (7420), jaira-web-preview (7421), ~/.cache/jaira-preview and ~/.jaira alone. Never install into ~/.local/bin.
- **2026-12-24 16:30 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 16:31 · Sascha** — No open decision. Check = testing.Testing() from the standard library: the linker sets it in every 'go test' build (-c -o included), 'go build' leaves it false. Rejected: flag.Lookup("test.v") (depends on when flags are registered) and more name patterns. Third place that starts its own binary: internal/cli/web.go fetchInChild, same fault, fixed here too. mergedriver.go only writes the path into git config, starts nothing. feat/5nkcf2 changes the first line of Spawn and the Task struct; this change stays at the os.Executable line and the end of the file.
- **2026-12-24 16:41 · Sascha** — waiting: red run of TestATestBinaryStartsNothingWhateverItsName, queued in heavy (background task) since 16:41
- **2026-12-24 16:42 · Sascha** — Correction to the first note: web.go fetchInChild is NOT the same fault and stays unchanged. It starts '<exe> -C <root> fetch ...'; a test binary stops at the unknown flag -C with exit 2 and runs no suite. bgrun and selfupdate pass plain words first (fetch, snapshot, self), which a test binary ignores, so it runs everything.
- **2026-12-24 16:43 · Sascha** — waiting: go test of bgrun, selfupdate, wintrap and the role check, queued in heavy (background task) since 16:43
- **2026-12-24 16:43 · Sascha** — Red run before the change: cli.race3/bgrun and cli.race3/selfupdate 'started a background run: true, want false'; probe.test and the go build binary passed.
- **2026-12-24 16:50 · Sascha** — waiting: second go test run, queued in heavy (background task) since 16:50
- **2026-12-24 16:50 · Sascha** — Removed TestSpawnRefreshDoesNothingFromATestBinary: it tested the name rule that is gone, and its call to SpawnRefresh only checked for a nil error. TestATestBinaryStartsNothingWhateverItsName looks at the real process instead.
- **2026-12-24 17:08 · Sascha** — Checked by hand with the release build (-X main.version=0.6.16, empty JAIRA_HOME): 'jaira next' started its release check, seen as a CONNECT at a local proxy. A dev build never checks, so a try with one shows nothing.
