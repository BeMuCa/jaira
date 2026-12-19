---
id: 01MA7DX3Y8982Z8Q9RF91N76JV
title: Web hub learns repos and remotes that appear after jaira web started
status: done
ready: true
creator: Kinan
goal: "A long-running jaira web serves a board started from a temp-dir or linked-worktree checkout by a second 'jaira web', and picks up a git remote added after it started, without a restart."
context: "Two gaps a running 'jaira web' (one hub on 127.0.0.1:4747, from HQD6AT) has today; both were found by the HQD6AT bughunt/testing and left out of that ticket on purpose.\n1) Second 'jaira web' from a board in $TMPDIR or from a linked git worktree prints 'already running' and opens the browser, but the running hub never serves that board.\n   Why: the second process only registers its repo via project.Remember (core/project/project.go:104-111). Remember skips temp-dir boards and maps a worktree to its main checkout. The hub's repo list (Hub.Roots, internal/cli/web.go:131) comes from project.Load, so it never sees the exact root.\n   Started first instead, the same directory IS served (the hub serves its own start root directly).\n   Ruled out in HQD6AT: a quick fix. Needs a loopback endpoint on the hub that adds a root, behind the same Host/Origin + application/json guard (core/web/web.go guard), plus an event so open pages see the new repo.\n2) A remote added after 'jaira web' started (git remote add + jaira.remote) is not picked up: epic writes from the page answer 500 'epics live on git refs...' until restart, while the CLI works at once.\n   Why: each repo's ref syncer is built once at open in newWebSource (internal/cli/web_source.go) via newRefSyncer (internal/cli/refs.go); nothing rebuilds it.\n   Fix direction: rebuild the syncer (and start the per-repo fetch loop) when the remote setting appears, e.g. on the hub's 2 s rescan."
definition-of-done: "a second 'jaira web' started in a temp-dir board or a linked worktree, while a first one runs, leads to that exact root being listed in /api/repos and served; the add path is loopback-only and refused without the Host/Origin/application-json guard; test in core/web or internal/cli"
tags:
  - web
blocked-by: []
related: []
follows: 01MA7A9ACFNYZQ75VJNHHQD6AT
commits:
  - 1c7920ff0eca806a9fb9f383a356c16db6f6ae25
  - 8c4d4398b58a5879aabc07a3f3dcee33755b8c54
  - c90065f8bf97ac599737de98244b1cb7c06a4e37
  - e6b478008d66d1b18a986de2e304db166ee166c2
created-at: 2026-12-19T15:14:40Z
updated-at: 2026-12-19T20:04:25Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-767738
claimed-at: 2026-12-19T18:45:50Z
outcome-what: "POST /api/repos on the web hub (core/web/hub.go handleAddRepo): serves a root the project list cannot carry, in memory, behind the write guard plus a loopback-peer check, 64 KiB cap, 400/413/422 edges; Reconcile has its own mutex. A second 'jaira web' now POSTs its exact root (internal/cli/web.go addRoot) and says to restart an older running one. A remote added or removed while running is noticed by one stat of the clone's git config per rescan (webSource.remoteMoved) and the repo handle is reopened new-before-old (Hub.reopen). Release note, spec D5 and API row, tests in core/web and internal/cli."
outcome-why: "Two gaps of the one-hub jaira web left out of HQD6AT: a second jaira web from a temp-dir board or linked worktree opened the browser at a hub that never served that board, and a remote added after start left epic writes answering 500 until restart."
outcome-resolves: "DoD 1-6: added root listed and served, guard and edges tested under -race; old hub gets a restart hint and the browser; remote add/remove picked up within one rescan, no 503 during the swap. Checked concurrency (rescan mutex, addMu, sticky reopen vs watcher Scan), error paths (open failure on add removes the root, failed reopen keeps the old handle), unusual input (relative, empty, huge, wrong type, duplicate, vanished dir), permissions (Host/Origin/json guard, loopback peer). go vet and go test -race ./... green."
review-summary: "Full review of feat/hqd6at..04af4c8b (4 commits). The hub gains POST /api/repos (core/web/hub.go handleAddRepo): behind the existing Host/Origin/application-json guard plus a loopback check on the peer address, a 64 KiB body cap, it takes an absolute directory, keeps it in an in-memory 'added' list, runs Reconcile and answers 200 with the repo entry; a relative path or bad JSON is 400, an oversize body 413, a non-board or a path inside another board (Handle.Root from openWebRepo differs) is 422 and the root is forgotten again. Reconcile now holds its own mutex so the POST and the 2 s loop cannot drop each other's entries, and drops an added root whose directory is gone. A second 'jaira web' (internal/cli/web.go reuseOrFail/addRoot) POSTs its exact board root before opening the browser; an older hub answering 404/405 gets a 'restart it' line and exit 0. For remotes, webSource.Scan stats the clone's shared git config (size+mtime) once per scan; when it moved, a sticky Reopen flag makes the hub open a fresh handle first and swap it in under the entry lock (Hub.reopen), then stop the old fetch loop and watcher, so the new remote (or its removal) takes effect without a restart. Release note core/release/notes/1N76JV.md has two one-line entries; spec D5 and API row updated."
round: 4
back-from: testing
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: POST /api/repos trusts any loopback peer, which on a multi-user host includes other local users: they can make the hub open, watch and serve a directory they own. git's safe.directory check stops git hooks/config from running as the hub user, so no code execution was found, but the pre-process note says there is no new exposure, and that is not quite true. Fix would be a new rule, e.g. refuse a root not owned by the hub's uid (core/web/hub.go handleAddRepo)
  note: limit: the added list has no upper bound and lasts as long as the hub. Each added board gets its own store, watcher and fetch loop, so a local client looping POSTs can grow the hub without limit. Loopback only
  note: limit: any write to the shared .git/config (git push -u, checkout --track) triggers a full reopen of that repo, not only a remote change. This is a cost, not a wrong result; the hunt noted it too
  note: limit: jaira.remote set only in a per-worktree config (config.worktree) or only in settings.json moves no shared git config and is seen only after a restart; web_source.go remoteMoved documents the settings.json case
  note: elsewhere: Close racing a POST-driven Reconcile or a reopen can start a watcher/fetch loop after Close stopped the entry (core/web/hub.go reopen/attach); the process exits right after Close, as the hunt says
test-verdict: "pass: vet and go test -race ./... green at 04af4c8b; real run ok - hub lists second board, POST inside a board refused 422, epic write succeeds within a rescan after a remote is added; every DoD item verified"
hunt-verdict: "pass: bughunt: done at 04af4c8b, 0 findings, round-1 change finding confirmed fixed"
review-verdict: "accept: DoD 1-6 met in the diff and its tests (TestSecondWebAddsItsOwnRootToTheRunningHub, TestHubAdd*, TestHubReopensARepoWhoseScanAsksForIt, TestWebHubPicksUpARemoteAddedAndRemovedWhileRunning); go vet and go test -race ./core/web and -run 'Web|Hub' ./internal/cli green at 04af4c8b; no blocker, notes for the person"
review-round: 4
review-verdict-gaps: |-
  note: edge: POST /api/repos trusts any loopback peer, which on a multi-user host includes other local users: they can make the hub open, watch and serve a directory they own. git's safe.directory check stops git hooks/config from running as the hub user, so no code execution was found, but the pre-process note says there is no new exposure, and that is not quite true. Fix would be a new rule, e.g. refuse a root not owned by the hub's uid (core/web/hub.go handleAddRepo)
  note: limit: the added list has no upper bound and lasts as long as the hub. Each added board gets its own store, watcher and fetch loop, so a local client looping POSTs can grow the hub without limit. Loopback only
  note: limit: any write to the shared .git/config (git push -u, checkout --track) triggers a full reopen of that repo, not only a remote change. This is a cost, not a wrong result; the hunt noted it too
  note: limit: jaira.remote set only in a per-worktree config (config.worktree) or only in settings.json moves no shared git config and is seen only after a restart; web_source.go remoteMoved documents the settings.json case
  note: elsewhere: Close racing a POST-driven Reconcile or a reopen can start a watcher/fetch loop after Close stopped the entry (core/web/hub.go reopen/attach); the process exits right after Close, as the hunt says
review-check: |-
  Setup (one terminal, in the repo root on branch feat/1n76jv):
  1. CGO_ENABLED=0 go build -o .ai/jaira ./cmd/jaira ; export J=$PWD/.ai/jaira
  2. export HOME=/tmp/jr/home JAIRA_HOME=/tmp/jr/jh ; mkdir -p $HOME $JAIRA_HOME
  3. mkdir -p /tmp/jr/a && cd /tmp/jr/a && git init -q && $J init && $J create "ticket of A" --goal g --context c --dod d
  4. In terminal 1 (same exports): cd /tmp/jr/a && $J web --port 18779 --no-open  -> prints the address and keeps running
  Second board in a temp dir (DoD 1, 5):
  5. Terminal 2 (same exports): mkdir -p /tmp/jr/b && cd /tmp/jr/b && git init -q && $J init && $J create "ticket of B" --goal g --context c --dod d
  6. $J web --port 18779 --no-open  -> prints "already running at http://127.0.0.1:18779/" and exits 0 with no error line
  7. curl -s http://127.0.0.1:18779/api/repos  -> two entries, one with root /tmp/jr/b
  8. Open http://127.0.0.1:18779/ in a browser and switch to b  -> "ticket of B" is on the board, without restarting terminal 1
  Linked worktree (DoD 1):
  9. cd /tmp/jr/a && git add -A && git commit -qm init && git worktree add -q /tmp/jr/wt && cd /tmp/jr/wt && $J web --port 18779 --no-open ; curl -s http://127.0.0.1:18779/api/repos  -> an entry with root /tmp/jr/wt
  Endpoint edges (DoD 1, 4):
  10. curl -s -X POST -H 'Content-Type: text/plain' -d '{"root":"/tmp/jr/b"}' http://127.0.0.1:18779/api/repos -w ' %{http_code}\n'  -> 415
  11. same with -H 'Content-Type: application/json' -H 'Origin: https://evil.example'  -> 403
  12. -H 'Content-Type: application/json' -d '{"root":"rel/path"}'  -> 400 ; -d '{"root":"/tmp"}'  -> 422 "not a jaira board", and /api/repos does not list /tmp
  13. -d '{"root":"/tmp/jr/a/.jaira"}'  -> 422 "inside the board at /tmp/jr/a"; /api/repos count unchanged
  14. rm -rf /tmp/jr/b ; wait 3 s ; curl -s .../api/repos  -> /tmp/jr/b is gone
  Remote added while running (DoD 2, 6):
  15. In the page, board a, create an epic  -> refused ("epics live on git refs..."), as before
  16. git init -q --bare /tmp/jr/remote.git && cd /tmp/jr/a && git remote add origin /tmp/jr/remote.git && git config jaira.remote origin ; wait 3 s
  17. Create the epic again in the page  -> succeeds; terminal 1 log shows "repo a (...): reopened"; git ls-remote /tmp/jr/remote.git shows refs/jaira/epics/...
  18. git remote remove origin ; wait 3 s ; an epic write in the page is refused again
  Old hub (DoD 5): no hand path without an older binary; covered by TestSecondWebAddsItsOwnRootToTheRunningHub (old-hub case) in internal/cli/web_hub_test.go
  Tests: docker run --rm -v "$PWD":/src -w /src golang:1.27 go test -race ./core/web ./internal/cli  -> ok
---

# Web hub learns repos and remotes that appear after jaira web started

## Definition of Done

- [x] a second 'jaira web' started in a temp-dir board or a linked worktree, while a first one runs, leads to that exact root being listed in /api/repos and served; the add path is loopback-only and refused without the Host/Origin/application-json guard; test in core/web or internal/cli
  proof: TestSecondWebAddsItsOwnRootToTheRunningHub (internal/cli/web_hub_test.go), TestHubAddsARootTheProjectListDoesNotKnow, guard cases in TestHubAddRefusesWhatTheGuardOrTheBodyForbids (core/web/hub_test.go); handler core/web/hub.go handleAddRepo
- [x] after 'git remote add' + jaira.remote on a repo the hub already serves, an epic write through /api/repos/{repo}/... succeeds within one rescan without restarting jaira web; test
  proof: TestWebHubPicksUpARemoteAddedAndRemovedWhileRunning (internal/cli/web_hub_test.go)
- [x] core/release/notes/<TICKET>.md has a line for each user-visible change; go test ./... -race green
  proof: core/release/notes/1N76JV.md; go test ./... -race green in docker golang:1.27
- [x] POST /api/repos edges: a relative path or malformed body answers 400, a body over 64 KiB is refused, a root that is not a jaira board answers 422 and is neither kept nor listed; a repeated or already-listed root adds nothing; an added root whose directory is gone is dropped on the next rescan; concurrent adds beside the rescan never lose or duplicate a repo (test under -race)
  proof: TestHubAddRefusesWhatTheGuardOrTheBodyForbids, TestHubAddsARootTheProjectListDoesNotKnow, TestHubDropsAnAddedRootWhoseDirectoryIsGone, TestHubConcurrentAddsBesideTheRescanKeepEveryRoot (core/web/hub_test.go, -race)
- [x] a running hub that predates the endpoint (404/405 on POST) still gets the browser opened; the second 'jaira web' says the running one must be restarted to serve this repository and exits 0
  proof: TestSecondWebAddsItsOwnRootToTheRunningHub old-hub case; reuseOrFail/addRoot internal/cli/web.go
- [x] remote pick-up: the rescan's check costs one stat of the git config per repository, no git process; the new handle is opened before the old one is stopped, so no request answers 503 during the swap; a removed remote is picked up the same way (epic writes refuse again, fetch loop stops)
  proof: webSource.remoteMoved (internal/cli/web_source.go: one fileSig stat, no git process), Hub.reopen (core/web/hub.go: Open before detach, swap under e.mu), TestHubReopensARepoWhoseScanAsksForIt (no non-200 during swap), TestWebHubPicksUpARemoteAddedAndRemovedWhileRunning (add and remove)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/web/hub.go: serialise Reconcile with a mutex of its own, so a POST-triggered reconcile and the 2 s loop cannot drop each other's entries
- [x] core/web/hub.go: Hub keeps an in-memory list of added roots; Reconcile appends them after Roots() (deduped by project.Canonical) and drops one whose directory no longer stats
- [x] core/web/hub.go: POST /api/repos {"root":abs path} behind guard plus an explicit loopback RemoteAddr check and http.MaxBytesReader(64 KiB); add root, Reconcile, answer 200 RepoInfo; on open error take it out again, Reconcile, answer 422; relative path 400. Reconcile's existing 'repos' event tells /api/events listeners
- [x] core/web/hub_test.go: tests for the endpoint (added + listed + repos event, 415 text/plain, 403 foreign Origin/Host, 400 relative, 422 not kept, idempotent, vanished dir dropped, concurrent adds under -race)
- [x] internal/cli/web.go reuseOrFail: when started in a board, POST the exact startRoot before opening the browser; 404/405 from an older hub -> message 'restart the running jaira web to serve this repository', exit 0; other failure -> warning, still open browser. Update the command's Long text (second jaira web adds this repository to the running one)
- [x] internal/cli/web_hub_test.go: a running hub + reuseOrFail from a board in t.TempDir() and from a 'git worktree add' checkout lists that exact root in /api/repos and serves its board; old-hub fallback case
- [x] core/web/hub.go: Scanned gets Reopen bool; openEntry on Reopen opens a fresh handle via Open, swaps it in under e.mu (handle, api, fetch loop, watcher), then stops the old one; an Open failure keeps the old handle and logs
- [x] internal/cli/web_source.go: newWebSource records <ticket.CommonGitDir(root)>/config mtime+size; Scan stats it and, only when it moved, re-resolves settings.Load().RemoteFor(root) and a fresh refsync Usable(); a remote name or usable-ness different from w.y's sets Reopen
- [x] internal/cli test: board with no remote served by the hub -> epic write 500 ErrNoRefs; git init --bare + git remote add + git config jaira.remote; hub.Reconcile(); same write 200 and srv Fetch set; then git remote remove -> after Reconcile writes refuse again
- [x] docs/superpowers/specs/2026-12-19-web-board-design.md: D5 (second jaira web registers its root) and the API table row for POST /api/repos
- [x] core/release/notes/1N76JV.md: one line per change (second jaira web serves temp-dir/worktree boards; remote added while running is picked up without restart)
- [x] docker go vet + go test ./... -race green; tick DoD with proofs

## Progress
- **2026-12-19 18:11 · Kinan** — decision (person, 2026-12-19): branch feat/1n76jv starts from feat/hqd6at, so it builds on that unaccepted ticket's code; if that ticket is sent back, rebase this branch.
- **2026-12-19 18:14 · Kinan** — pre-process: why the plan looks like this.
- Gap 1 class: any root the hub cannot learn from project.Load (Remember skips temp dirs, maps worktrees to main). Fix = in-memory added roots via POST /api/repos, not a registry change: the registry is shared by every jaira and should stay as is. Added roots die with the hub; a restarted hub learns them again from the next second 'jaira web'.
- Reconcile must get its own mutex: today only the loop calls it, a POST handler would race it and its drop pass would delete the just-added entry.
- Guard (core/web/web.go:335) already covers every non-GET (Host loopback, Origin, application/json); the endpoint adds a RemoteAddr loopback check as defence in depth. Permissions: no new exposure, the hub already serves all its user's repos to any local loopback client.
- The page (core/web/ui/src) does not use /api/events or /api/repos today, so Reconcile's existing 'repos' event is enough; no UI change.
- Gap 2 root cause is wider than the context says: refsync.Syncer.Usable() caches in a sync.Once (core/refsync/refsync.go:118), and openWebRepo (internal/cli/web_board.go:25) sets Server.Fetch/Push only when usable at open, and the hub starts the fetch loop only then. So rebuilding the syncer alone is not enough: the whole handle is reopened (Scanned.Reopen), new one opened before the old is stopped.
- Trigger is the git common config's mtime+size (git remote add and git config jaira.remote both write it): RemoteFor+Usable cost 4 git processes, too much every 2 s per repo. Known limit: changing only settings.json's machine-wide remote while remotes already exist is not seen until restart; out of scope.
- blocker-rule and stop-after-fix left at defaults; no 'seen by a person' item: nothing a terminal draws changes and the browser-open path is unchanged.
- **2026-12-19 18:22 · Kinan** — in-progress: decisions the code does not show. (1) Reopen is sticky in webSource (w.reopen): the file watcher also calls Scan, and a non-sticky flag would be eaten by it and never reach the hub. (2) The probe uses refsync.New directly, not newRefSyncer, because newRefSyncer rewires s.Recorder/s.Source of the live store. (3) cfgSig is taken before the syncer reads the remote, so a remote added in between still counts as a change. (4) POST /api/repos adds a root first and removes it again on open error, so a bad root shows in /api/repos for the length of one Open and a 'repos' event fires; a root already in h.order is never added to h.added. (5) Dead end avoided: the test's Fetch goes through fetchInChild = the test binary with -C, which exits at flag parsing; the test only reads last_fetch, not its error.
- **2026-12-19 18:25 · Kinan** — critique (round 1): internal/cli/web_source.go:93 remoteMoved re-resolves the remote and probes Usable() on a second syncer, which is exactly what the reopen it triggers does again in newWebSource/openWebRepo (web_board.go:25), so a real change pays the git processes twice and the probe needs its own comment about not using newRefSyncer; probe==nil can never hold (refsync.New never returns nil). Simpler shape: a moved cfgSig sets w.reopen=true and returns it; drop the probe, the settings/refsync imports and the comparison. An unrelated config write (rare: branch tracking, merge driver install) then costs one store reload, which is what Open costs anyway. Left standing: add-then-forget with a second Reconcile in handleAddRepo (in-progress note 4, a bad root is listed for one Open); loopbackPeer beside the guard (pre-process note, defence in depth); a normal repo landing in h.added when the POST beats the rescan that reads Remember is harmless, Reconcile dedups by seen.
- **2026-12-19 18:29 · Kinan** — critique (round 2): round-1 finding resolved by 8c4d4398 — internal/cli/web_source.go:90 remoteMoved is now one stat that sets the sticky reopen; the probe, settings import and comparison are gone, the reopen resolves the remote. DoD 6 (one stat, no git process; removed remote picked up the same way) still holds. Left standing as in round 1: add-then-forget in handleAddRepo, loopbackPeer beside the guard, normal repo in h.added. Nothing new.
- **2026-12-19 18:30 · Kinan** — optimize: core/web/hub.go loopbackPeer (hub.go:629-638) duplicates loopbackHost in core/web/web.go:358. For r.RemoteAddr ('ip:port') both give the same answer: SplitHostPort, ParseIP, IsLoopback; 'localhost' never appears in a RemoteAddr. Delete loopbackPeer and call loopbackHost(r.RemoteAddr) in handleAddRepo. No test names loopbackPeer.
- **2026-12-19 18:30 · Kinan** — optimize: handleAddRepo (core/web/hub.go ~606) rebuilds RepoInfo{Key,Name,Root,Open,Error} from a repoEntry, the same literal handleRepos builds (hub.go ~514). Add one method on repoEntry, e.g. info() RepoInfo (caller holds e.mu), and use it in both. The 'not opened' fallback stays in handleAddRepo.
- **2026-12-19 18:38 · Kinan** — bughunt: change: core/web/hub.go:581 - class: POST /api/repos keeps any directory inside a board under its own key, because handleAddRepo keys the entry on the posted path while Open (newWebSource -> ticket.Discover) walks up to the board root; one board is then served twice, with a second store, syncer, fetch loop and watcher, and listed under the subdirectory's name. Example: hub serving <b>, POST {"root":"<b>/.jaira"} and {"root":"<b>/.jaira/tickets"} both answer 200, and /api/repos lists main, .jaira and tickets, all open:1. Not reachable from the CLI, which posts s.Root (the Discover result); only a hand-made request does it. Not a blocker. ran: scratch test TestHuntSubdirDuplicate in a copy of the tree (go test -run TestHuntSubdirDuplicate ./internal/cli/, 3 entries listed)
- **2026-12-19 18:38 · Kinan** — hunt report: 1 finding, 1 change (not a blocker), 0 pre-existing; note on 1N76JV | read whole: core/web/hub.go, internal/cli/web.go, internal/cli/web_source.go, internal/cli/web_board.go (Scan, openWebRepo), plus core/watch, guard/loopbackHost/Server.Loop/pushNow in core/web/web.go, outbox locking; tests and spec read for intent only; go test -race -count=3 ./core/web and -count=2 -run 'Web|Hub' ./internal/cli pass | not checked: how often .git/config moves in agent-heavy clones (git push -u, checkout --track write it) and so how often a reopen restarts the fetch loop - a cost, not a wrong result; Close racing a POST-driven Reconcile can leak a watcher, but the process exits right after Close
- **2026-12-19 18:38 · Kinan** — bughunt: done at c90065f8 - 1 finding (1 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/1N76JV.md core/web/hub.go core/web/hub_test.go docs/superpowers/specs/2026-12-19-web-board-design.md internal/cli/web.go internal/cli/web_board.go internal/cli/web_hub_test.go internal/cli/web_source.go
- **2026-12-19 18:39 · Kinan** — testing: tests and real run pass. Sent back for the hunt's change finding: handleAddRepo (core/web/hub.go:581) keys the entry on the posted path while Open walks up to the board root, so POST {root:<board>/.jaira} lists the same board again. Fix: key on the Discover result (or refuse a root that is not a board root).
- **2026-12-19 18:44 · Kinan** — in-progress (testing send-back): POST /api/repos now refuses (422) a path whose opened board resolves to another root, naming that root, instead of listing one board twice. Handle.Root (set by openWebRepo from the Discover result) carries the resolved root; test TestHubAddRefusesAPathInsideAServedBoard. Refuse chosen over re-keying: the CLI already posts the Discover root, so no caller changes.
- **2026-12-19 18:45 · Kinan** — critique (round 3): judged 04af4c8b only. Refuse-with-422 over re-keying is the right shape: Handle.Root is set at the one place that knows the Discover result (internal/cli/web_board.go openWebRepo), handleAddRepo compares it under e.mu and reuses the existing add-then-forget path (in-progress note 4, left standing rounds 1-2), so a refused subdir costs one Open like any bad root. No caller changes since the CLI already posts the Discover root. Settled points untouched: loopbackHost reuse, e.info(), remoteMoved stat, normal repo in h.added. Nothing new.
- **2026-12-19 18:45 · Kinan** — optimize (round on 04af4c8b): nothing to remove. Considered and left: resolved==root reset outside the lock (3-line nit); Handle.Root empty only in fakes. Opening a full handle (fetch loop, watcher) for a path that is then refused is a cost only on a refused POST, not a hot path.
- **2026-12-19 18:47 · Kinan** — hunt report: 0 findings since c90065f8; the earlier change finding (core/web/hub.go handleAddRepo serving a path inside a board twice) is fixed - ran: scratch test against openWebRepo in a copy of the tree, POST <b>/.jaira, <b>/.jaira/tickets, <other>/.jaira and <symlink-to-b>/.jaira all answer 422, <b>/, the symlink and <other> answer 200, /api/repos lists 2 entries; go vet and go test -race ./core/web/ and -run 'Web|Hub' ./internal/cli/ pass | read as a diff since c90065f8: core/web/hub.go core/web/hub_test.go internal/cli/web_board.go; no file new to the change | not checked: that the refused subdirectory's briefly opened handle stops its fetch loop and watcher (read: Reconcile drops it and calls e.stop, not observed at runtime)
- **2026-12-19 18:47 · Kinan** — bughunt: done at 04af4c8b - 0 findings in 3 modules, follow-up hunt since c90065f8 (its 1 change finding confirmed fixed); concurrency, error paths, input, permissions checked; files: core/release/notes/1N76JV.md core/web/hub.go core/web/hub_test.go docs/superpowers/specs/2026-12-19-web-board-design.md internal/cli/web.go internal/cli/web_board.go internal/cli/web_hub_test.go internal/cli/web_source.go
- **2026-12-19 18:49 · Kinan** — testing round 2 on 04af4c8b: go vet and go test -race ./... pass; real run (CGO_ENABLED=0 .ai/jaira, hub on 18779 from board A): second jaira web from B and C listed them; POST of A/.jaira, A/.jaira/tickets, B/sub/deep, symlink/sub answer 422 'inside the board at <root>', board roots and a symlink to one answer 200, /api/repos stays 3 entries; remote added to A with jaira.remote, epic POST failed before, answered 200 within 3s after and refs/jaira/epics/e1 landed on the bare remote. Hunt: 0 findings at 04af4c8b, earlier finding confirmed fixed.
- **2026-12-19 18:53 · Kinan** — review: done at 04af4c8b
- **2026-12-19 18:54 · Kinan** — report: hub adds a second jaira web's exact root (POST /api/repos, loopback+guard, 422 inside a board) and reopens a repo when its git config moves, so a new remote works without restart | signoff, pushed origin/feat/1n76jv 1c7920ff..e6b47800 (4), gates ok | review notes for the person: loopback trusts other local users, unbounded added list, any .git/config write reopens, worktree-only jaira.remote needs restart, Close race
