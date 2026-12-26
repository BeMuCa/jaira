---
id: 01MAKXYTGRBH51XAH0DYXP80GG
title: Eine umbenannte Test-Binary startet sich selbst immer wieder und ueberlastet den Rechner
status: done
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
commits:
  - 83b15fe31a8a964b205dc7c2c7861edb6b1685c7
created-at: 2026-12-24T11:46:06Z
updated-at: 2026-12-24T23:21:06Z
updated-by: Sascha
claimed-by: NVV6MG-3478233
claimed-at: 2026-12-24T17:54:34Z
outcome-what: "bgrun and selfupdate ask testing.Testing() instead of looking for '.test' in the file name; both isTestBinary copies are gone; a test runs a renamed test binary and a go build binary and looks for the background process"
outcome-why: "a test binary built with 'go test -c -o' under another name started its own suite again without end"
outcome-resolves: "DoD 1-3. Checked: concurrency - nothing shared is added; error paths - unchanged; unusual input - any file name; permissions - do not apply. No release note: a user of jaira sees no difference"
review-summary: "The two places that start jaira again in the background (Spawn in core/bgrun, SpawnRefresh in core/selfupdate) used to recognise a Go test binary by a file name ending in .test. They now ask testing.Testing(), a mark the Go linker puts into every test build, so a test binary built under any name starts nothing, and a binary from 'go build' starts its background runs as before. Both name checks and their old test are gone. A new test builds a small probe three times (test build named cli.race3, test build named probe.test, normal build) and looks in its process group for a background process. Run in this review: with the old code both cli.race3 cases fail, with the new code all six pass."
review-gaps: |-
  note: limit: the new test does not run on Windows (process groups); go vet for Windows is clean and testing.Testing() is not platform-specific
  note: elsewhere: core/selfupdate/selfupdate.go:86 - http://localhost:80@evil.example passes as a loopback release address, there before this change, ticket DMGV6E
  note: elsewhere: core/bgrun/bgrun.go:104 and core/selfupdate/cache.go:95 - commands started together can each start a background run, and a stamp in the future stops the runs, there before this change, ticket EFVG49
test-verdict: "pass: at 83b15fe31 build (linux, windows), vet, wintrap, role check, and bgrun + selfupdate with -race all RC=0; whole suite not run, on the teamlead's rule for this server, CI runs it. DoD 1-3 verified in the tree, 1 was red before. Release build: 'jaira next' starts its release check; with an unreachable proxy the check itself exits 1 with an error. The change writes nothing, so no two writers. Not run on Windows: the new test is unix only"
hunt-verdict: "pass: bughunt done at 83b15fe31, 0 change, 3 pre-existing, filed as DMGV6E and EFVG49"
review-verdict: "accept: all three definition-of-done items hold, the test is red on the old code and green on the new; no blocker"
review-round: 1
review-verdict-gaps: |-
  note: limit: the new test does not run on Windows (process groups); go vet for Windows is clean and testing.Testing() is not platform-specific
  note: elsewhere: core/selfupdate/selfupdate.go:86 - http://localhost:80@evil.example passes as a loopback release address, there before this change, ticket DMGV6E
  note: elsewhere: core/bgrun/bgrun.go:104 and core/selfupdate/cache.go:95 - commands started together can each start a background run, and a stamp in the future stops the runs, there before this change, ticket EFVG49
review-check: |-
  1. In a terminal, go to the checkout of branch feat/xp80gg
  2. Run: go test -count=1 -v ./core/bgrun -run TestATestBinaryStartsNothingWhateverItsName
  3. You should see six PASS lines: cli.race3 and probe.test start nothing, jaira (the normal build) does start its background run
  4. Run: grep -rn isTestBinary --include=*.go core internal
  5. You should see no output: the check by file name is gone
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
- **2026-12-24 17:08 · Sascha** — critique: read the diff as a whole. A shared helper around testing.Testing() would only forward, so both places call it directly. The probe under testdata is needed: only a separately linked binary can show the difference.
- **2026-12-24 17:09 · Sascha** — waiting: bug hunt (background agent) and the race run (background tasks) since 17:09
- **2026-12-24 17:28 · Sascha** — bughunt: pre-existing: core/selfupdate/selfupdate.go:86 - class: the host of a release override is cut at the first colon, so a URL with user info passes as loopback; example: JAIRA_RELEASE_API=http://localhost:80@evil.example/x is honoured though its host is evil.example, over plain http (JAIRA_RELEASE_DOWNLOADS uses the same check, and checksums.txt comes from there too); the other way round http://[::1]:8080 is refused; blame: 0782f6e35f 7ed6823471 (before the ticket); ran: scratch test of apiBase() against url.Parse
- **2026-12-24 17:28 · Sascha** — bughunt: pre-existing: core/bgrun/bgrun.go:120 - class: due check and stamp are two steps without a lock, also in core/selfupdate/cache.go:182-195 (PollCache); example: commands started together all see the old stamp and each starts its own background run; blame: d879a7a240 and 88cc626e1a (before the ticket); ran: scratch test of Due+Write, 8 goroutines on one stamp, more than one would start in 30 of 200 rounds; PollCache by reading
- **2026-12-24 17:28 · Sascha** — bughunt: pre-existing: core/bgrun/bgrun.go:108 - class: a stamp in the future counts as fresh, also in core/selfupdate/cache.go:105 (Stale); example: a stamp written while the clock was 1000 hours ahead stops the fetch, the snapshot and the release check without a word until that time is reached; blame: d879a7a240 and 88cc626e1a (before the ticket); ran: scratch test, Due() and Stale() both false
- **2026-12-24 17:28 · Sascha** — hunt report: 3 findings, 0 change, 3 pre-existing, all as notes here | read whole: core/bgrun with its probe, core/selfupdate non-test files; tests only in part; also the callers in refsync, snapshot, mergedriver.go, web.go | ran: go vet (linux, windows) and the new test 5 times, exit 0; not run on windows, where nothing tests the guard. Not blind: the hunter saw the whole ticket text before the hunt rules were loaded
- **2026-12-24 17:28 · Sascha** — bughunt: done at 83b15fe31 - 3 findings (0 change, 3 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/bgrun/bgrun.go core/bgrun/spawn_unix_test.go core/bgrun/testdata/probe/main.go core/bgrun/testdata/probe/main_test.go core/selfupdate/cache.go core/selfupdate/override_test.go
- **2026-12-24 17:30 · Sascha** — Hunt sorted: no change finding. Filed DMGV6E (release address with user info) and EFVG49 (double start, stamp in the future); both other subjects than this goal.
- **2026-12-24 17:43 · Sascha** — waiting: review lane (fresh agent, run-lane.sh) since 17:43
- **2026-12-24 17:54 · Sascha** — waiting: review - red run on the old code confirmed (cli.race3/bgrun and cli.race3/selfupdate fail); go test of bgrun and selfupdate on the new code, then go vet linux and windows, queued in heavy (background task) since 17:54
- **2026-12-24 18:07 · Sascha** — review: done at 83b15fe31
- **2026-12-24 18:08 · Sascha** — report: a Go test binary starts no background run of jaira under any file name (testing.Testing() in bgrun and selfupdate, test on the real process) | signoff, context 145k of 1000k, cache warm 60 min after the last answer | open: acceptance by a person; DMGV6E and EFVG49 filed as follow-ups; the ticket file's last state is uncommitted and goes with the logbook commit
- **2026-12-24 23:19 · Sascha** — answer (Alex 2026-12-24, about 23:10 UTC): bring the tickets to signoff, accept them yourself when there are no findings, then open the pull request and merge it, I allow it without me; after that make the release. Accepted by the teamlead on this word: no blocker and no open edge, only limits and points of other tickets.
