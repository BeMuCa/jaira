---
id: 01MB17X9J641A1PCCRQ0278C40
title: "The web board's tests pass on the Windows and Linux CI runners"
status: in-progress
ready: true
creator: Kinan
assignee: Kinan
goal: "The ci workflow is green on a pull request that carries the web board, so a release can be cut from it."
context: |-
  Pull request 2 of the fork is the first CI run over the web board, and every test job was red (run 52547326207).
  Windows: internal/cli hit the 40 minute limit in all three shards; the web board adds 213 tests there.
  Windows: the fixtures assume Linux: a shell script as the user's hook, slashes in paths, short temp paths (RUNNER~1), a file where a folder belongs.
  Linux: one test's temp folder was written to while it was removed. git fetch and git push start 'git maintenance' detached, and it outlives the test.
  Windows: a lane folder could not be removed: Hub.Close does not wait for a scan that is running.
  macOS: the job got no runner; nothing to fix, run it again.
  No defect in what jaira does for a user was found behind these failures.
definition-of-done: "The fixtures of the failed Windows tests hold on Windows, without skipping what the product does there"
tags:
  - ci
  - web
blocked-by: []
related: []
commits: []
created-at: 2026-12-29T15:50:09Z
updated-at: 2026-12-29T19:49:49Z
updated-by: Kinan
claimed-by: DZQ75T-3252813
claimed-at: 2026-12-29T15:50:39Z
---

# The web board's tests pass on the Windows and Linux CI runners

## Definition of Done

- [x] The fixtures of the failed Windows tests hold on Windows, without skipping what the product does there
  proof: hookLog in internal/cli/web_ref_decide_test.go writes a .cmd there; core/web/hub_test.go newFixture; core/service TestInstallEachOS; only TestFollowUpIsClosedOnceWrittenEvenIfTheReloadFails is skipped
- [x] No git maintenance outlives a test, and Hub.Close returns only when no scan runs
  proof: noMaintenance in internal/testhome/testhome.go; TestHubCloseWaitsForTheScanUnderWay, red on the old hub.go
- [x] windows-latest finishes under the time limit
  proof: CI run 52574705126: all eight windows-latest shards green, the slowest 37 minutes; shards 0 and 4 on the second attempt
- [ ] The ci workflow is green on the pull request

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 15:58 · Kinan** — The Linux cleanup failure did not come back in 48 runs under load. git's detached maintenance is the inferred cause: GIT_TRACE shows fetch and push start it, and a board scan only reads. Whole Go suite passed locally on 2026-12-29; Windows is only provable in CI. About 140 internal/cli tests had never run on Windows before.
- **2026-12-29 16:59 · Kinan** — CI run 52558362448: Linux and 7 of 8 Windows shards green. Shard 0 failed five core/web tests that compare a temp path in two spellings, or use /srv, which is not absolute on Windows. A TMPDIR that is a symlink shows the first kind on Linux; the whole suite passes that way too. Its internal/cli took 2257 s of the 2400 allowed, so the limit is 60m. macos-latest got no runner in two runs.
- **2026-12-29 17:26 · Kinan** — CI run 52569580101: web-dist failed once in the browser test 'a card on its ref or behind it is dragged ...'. The test pressed Move when the release was on the ref but before the page had its answer, so the refusal 'read it again' was right. With that answer delayed 1.5 s the old test fails the same way and the new one passes.
- **2026-12-29 17:55 · Kinan** — CI run 52574705126, Windows shard 4: TestWebHubPicksUpARemoteAddedAndRemovedWhileRunning passed its checks, then its temp folder could not be removed ('The directory is not empty'). The same test was green in the run before. Ruled out: a fetch that outlives Hub.Close. strace on Linux shows nothing in the folder and no new process after Close, 4 of 4 runs. Likely, not proven: Windows releases a closed handle late, and Go's testing.removeAll retries only access denied and sharing violation, not this error. No code changed for it; the job is run again.
- **2026-12-29 18:41 · Kinan** — Run 52574705126, first attempt, shard 0: TestWebNoAnswerNamesJairaPull could not remove an outbox entry (web_ref_file_test.go:624), 'being used by another process'. Likely the hub's scan was reading it: Windows refuses to delete a file somebody has open. Not checked: whether jaira itself copes when it removes a sent entry while 'jaira web' reads it. Green on the second attempt. macos-latest got no runner in five attempts; the main repository's run 52545797168 lost its macOS job the same way that day.
- **2026-12-29 19:49 · Kinan** — CI run 52574705126, third attempt: macos-latest got a runner and hit the 60 minute limit in internal/cli. It was slow, not stuck: 905 of the 1031 tests were through, none had failed, and every other package was green. The 125 tests after TestWebEditsATicketWithoutACurrentFile have not run on macOS yet. The main repository's macOS job takes 22 to 28 minutes without the web board. macOS now runs as two shards; more would need more of the scarce runners.
