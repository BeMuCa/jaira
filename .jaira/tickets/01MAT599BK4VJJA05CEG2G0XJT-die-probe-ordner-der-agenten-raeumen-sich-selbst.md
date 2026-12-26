---
id: 01MAT599BK4VJJA05CEG2G0XJT
title: "Die Probe-Ordner der Agenten raeumen sich selbst weg, statt /tmp zu fuellen"
status: critique
ready: true
creator: Sascha
goal: "Kein Rechner laeuft voll, weil Worker und Bughunts ihre Probe-Repos und Test-Builds liegen lassen."
context: |-
  Am 26.12.2026 war /tmp auf dem Server voll: 26 MB von 7,9 GB frei, eine RAM-Disk. Tests aller Projekte koennen dann mit 'no space left on device' scheitern.
  Darin lagen rund 350 Arbeitsordner von Claude-Sessions unter /tmp/claude-<uid>/s, mit Probe-Repos, Kopien der Quellen und Test-Builds zu 20 bis 60 MB.
  Heute raeumt niemand auf: reap.sh entfernt Tab, Worktree und Branch, aber nicht den Arbeitsordner.
  Uebergangsloesung auf dem Server, nicht in jaira: ~/.local/bin/tmp-tidy mit einem systemd-Timer. Es schiebt Ordner nach 24 h ohne Aenderung nach ~/.cache/tmp-old und loescht sie dort nach 14 Tagen; Ordner lebender Prozesse und fremder Benutzer bleiben.
  Wunsch von Alex am 26.12.2026: etwas Automatisches.
definition-of-done: "Rollen worker, bughunt, tester und lane sagen: am Ende eigene Probe-Repos und Builds loeschen, grosse Proben nicht nach /tmp legen, wenn das eine RAM-Disk ist"
tags:
  - roles
blocked-by: []
related: []
commits: []
created-at: 2026-12-26T21:49:35Z
updated-at: 2026-12-26T23:08:30Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-232934
claimed-at: 2026-12-26T22:01:59Z
executed-by: opus-5-6 medium
outcome-what: "reap.sh deletes the scratch folders (/tmp/claude-<uid>) of the Claude Code sessions started in a merged ticket's worktree, once the worktree is gone; one still in use stays and the next round comes back to it. spawn.sh says 'little room for probes' under 1 GB free. Worker, lane, bughunt and tester roles delete their own probes and keep big ones off a RAM disk."
outcome-why: "On 2026-12-26 such leftovers filled /tmp on the server and nothing cleared them. The transcript is the only place that ties a scratch folder's number to a worktree."
outcome-resolves: "The leftovers go with the ticket instead of piling up. Checked: concurrency (live session, open file, cwd, command line, environment, container), error paths (failed removal keeps the records), input (links, foreign paths, two paths with one encoded name, quoted keys), permissions (own folders only)."
review-summary: none
review-gaps: "none removed; folded the two process scans of scratch_used into one filter before the commit; left the 'Probes and test builds' text in four roles, because each role file is installed and read on its own"
test-verdict: "pass: go vet, wintrap, shipped manifest, TestReap*, TestSpawn*, TestWorker*, TestCloseTab*, TestServer*, TestBusy* green (exit 0); DoD 1-4 verified in the tree; a failed removal is said, keeps the records and is finished next round; two reap rounds at once end clean; on this machine the read-only lookup found this session's folders as used and those of ended sessions as free; whole suite: not run yet"
hunt-verdict: "fail: a round that stops after the worktree is gone forgets the branch name; every ticket not on feat/<id> then waits for good"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Die Probe-Ordner der Agenten raeumen sich selbst weg, statt /tmp zu fuellen

## Definition of Done

- [x] Rollen worker, bughunt, tester und lane sagen: am Ende eigene Probe-Repos und Builds loeschen, grosse Proben nicht nach /tmp legen, wenn das eine RAM-Disk ist
  proof: section 'Probes and test builds' in core/role/builtin/jaira-worker, jaira-role-lane and jaira-role-tester SKILL.md, 'Clear away what you tried it with' in jaira-role-bughunt/SKILL.md
- [x] reap.sh raeumt den Arbeitsordner der Worker-Session mit weg, sobald ihr Ticket gemergt ist, und nur den; ein Ordner, den ein lebender Prozess nutzt, bleibt; Test
  proof: scratch_of/scratch_used in jaira-dispatcher/scripts/reap.sh; TestReapRemovesTheScratchFoldersOfTheTicketsSessions, TestReapKeepsTheScratchOfAnUnmergedTicket, TestReapKeepsAScratchFolderInUse, TestReapComesBackToAScratchFolderItCouldNotRemove, TestReapFindsTheScratchFolderInAnyLocale
- [x] Ist der Platz fuer Proben knapp, sagt jaira es beim Start eines Workers in einer Zeile; Test
  proof: spawn.sh, 'little room for probes'; TestSpawnSaysWhenThereIsLittleRoomForProbes
- [x] Release-Notiz unter core/release/notes/<ID>.md
  proof: core/release/notes/2G0XJT.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-26 22:02 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-26 22:05 · Sascha** — decided from the code: a session's folders are found through its transcript (~/.claude/projects/<worktree path with - for every other character>/<session>.jsonl): its first cwd must be the worktree, its scratchpadDirectory names /tmp/claude-<uid>/s/<number>. Checked on 548 transcripts here: first cwd always fits the folder name, no scratch folder belongs to two sessions. A folder in use keeps the branch and the records, so the next reap round comes back to it. Scarce = under 1 GiB free where Claude Code keeps session folders; said on stderr by spawn.sh for worker and dispatch. Big probes go to ~/.cache/jaira-probes/<ID>.
- **2026-12-26 22:21 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 22:22 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 22:22 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 22:33 · Sascha** — waiting: bug hunt (background agent) since 22:33
- **2026-12-26 22:33 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:942 (failed=1 after the worktree is gone), with scan_ticket's fallback branch name - class: a round that stops between 'worktree remove' and 'branch -D' comes back without the worktree the branch name was read from, and guesses <prefix>/<id>; every ticket whose branch is not that (spawn.sh --branch, a slug other than the handle, another JAIRA_BRANCH_PREFIX in the later run) then waits for good; the same after 'removing <folder> failed' two lines below; example: branch fix/other merged, scratch folder in use in round 1: 'removed <worktree>', 'kept AB12CD: ... still in use'; process ended, round 2: 'waiting AB12CD: feat/ab12cd has no merged pull request', scratch folder, branch and both records stay, no later round helps. The pane record holds no branch; ran: scratch Go test on the reap rig, two rounds, branch renamed to fix/other (left=true, records=2), the control on feat/ab12cd is cleared in round 2
- **2026-12-26 22:33 · Sascha** — bughunt: change: core/role/builtin/jaira-role-bughunt/SKILL.md:110, also jaira-role-tester, jaira-role-lane and jaira-worker 'Probes and test builds' - class: agents that work one ticket at the same time are all sent to one folder, ~/.cache/jaira-probes/<ID>, and each is told to delete what it made by its path; example: the testing lane's tests run with TMPDIR there while the hunt beside them ends and deletes ~/.cache/jaira-probes/<ID>: the test build loses its files and fails for no fault of the code; a folder per agent (mktemp -d below it) avoids it; read
- **2026-12-26 22:33 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh scratch_of (enc=sed 's/[^A-Za-z0-9]/-/g') - class: a path with a non-ASCII letter under a non-UTF-8 locale (cron, a systemd unit, ssh without LANG): sed counts bytes, Claude Code characters, so no transcript is found; nothing is said and the records go, so the folders stay for good; example: worktree under .../größe/ with LC_ALL=C gives gr----e instead of gr--e; ran: scratch Go test on the reap rig, LC_ALL=C.UTF-8 removes the folder, LC_ALL=C leaves it with records=0 and exit 0
- **2026-12-26 22:33 · Sascha** — hunt report: 3 findings, all change, 1 blocker, as notes on 2G0XJT | read: reap.sh, spawn.sh (but for parts of the worker-limit and prompt code), server.sh, busy.sh, reap_scratch_test.go; the five SKILL.md files as this change's diff only, jaira-worker also around it | not checked: macOS (lsof path); whether Claude Code shortens the folder name of a very long path, which scratch_of would then miss; the full test suite was not run. This hunt was not blind: I printed the whole ticket file before reading the role, so goal, outcome and notes were known
- **2026-12-26 22:33 · Sascha** — bughunt: done at f91628ce7 - 3 findings (3 change, 0 pre-existing) in 11 files, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/2G0XJT.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-dispatcher/scripts/server.sh core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-role-bughunt/SKILL.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/reap_scratch_test.go core/shipped/shipped.sha256
- **2026-12-26 22:34 · Sascha** — testing: the three change findings of the hunt at f91628ce7 go back; also riding along: a test for a removal that fails and for two rounds at once, tried in a throwaway worktree (green). Known limit: a worktree path so long that Claude Code shortens its folder name is not found, its folders stay.
- **2026-12-26 22:34 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 23:07 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:689 - class: worktree paths whose transcript folder Claude Code names differently than enc does, so scratch_of finds no transcript, the scratch folders stay for good and the round still deletes branch and records without a word. Two shapes: (1) a character outside the BMP is two dashes in Claude Code (one per UTF-16 unit), one dash here; (2) an encoded path over 200 characters is cut to 200 plus '-<hash>' there, not here. Examples: worktree 'a🚀b' is filed as a--b, reap.sh looks in a-b; a 219-character path is filed as 200 characters plus '-hs1uoz'. Leak only, nothing wrong is deleted; ran: claude 2.1.358 with its own CLAUDE_CONFIG_DIR in both directories (folder names read off projects/), and for (1) a scratch test on the reap rig: worktree, branch and records gone, both scratch folders left
- **2026-12-26 23:07 · Sascha** — bughunt: pre-existing: core/role/builtin/jaira-dispatcher/scripts/reap.sh:452 - class: the worktree is gone before the round that finishes the job, and nothing recorded its branch, so the branch is guessed as feat/<id>; the new branch= line (913-917) is written only after the teardown and does not cover it. Example: a .jaira/worktree-teardown removes the worktree itself and then exits 3 (or times out), branch fix/other: the next round asks the forge about feat/ab12cd, never about fix/other, so branch, records and scratch folders stay. A worktree removed by hand is the same class (read). blame: guess and teardown loop are older than the ticket's commits, and the same teardown failure ended there before; ran: scratch test on the reap rig, two rounds: 'asking github about feat/ab12cd failed', 2 records and fix/other left
- **2026-12-26 23:07 · Sascha** — hunt report: 2 findings, 1 of them change (an edge, no blocker), both as notes on 2G0XJT | read whole: none; read as a diff since f91628ce7: reap.sh, the worker, lane, tester and bughunt SKILL.md, reap_scratch_test.go, shipped.sha256; server.sh, spawn.sh, jaira-teamlead SKILL.md and the release note have no diff | not checked: macOS (BSD tr/sed, perl lock), no such machine here; the 200-character case was run against Claude Code only, not through reap.sh
- **2026-12-26 23:07 · Sascha** — bughunt: done at f91628ce7 - 2 findings (1 change, 1 pre-existing) in 7 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/2G0XJT.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-dispatcher/scripts/server.sh core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-role-bughunt/SKILL.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/reap_scratch_test.go core/shipped/shipped.sha256
- **2026-12-26 23:08 · Sascha** — round 2: reap.sh writes the branch into the pane records before the worktree goes and reads it back when a later round finds no worktree. Transcript folder name is worked out in bytes, not by locale. Each agent makes its own probe folder with mktemp. Order of this round, for the reviewer: tests and hunt 2 ran on the uncommitted fix, before critique and optimize; the commit holds that state unchanged.
- **2026-12-26 23:08 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
