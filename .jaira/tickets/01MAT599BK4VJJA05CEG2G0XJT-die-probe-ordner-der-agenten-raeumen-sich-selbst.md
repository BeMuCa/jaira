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
updated-at: 2026-12-27T00:35:20Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-3363322
claimed-at: 2026-12-27T00:12:53Z
executed-by: opus-5-6 medium
outcome-what: "reap.sh deletes the scratch folders (/tmp/claude-<uid>) of the Claude Code sessions started in a merged ticket's worktree, once the worktree is gone, whatever its path: letters of any script, emoji, over 200 characters; one still in use stays and the next round comes back to it. spawn.sh says 'little room for probes' under 1 GB free, also where the filesystem's name holds spaces. Worker, lane, bughunt and tester roles delete their own probes and keep big ones off a RAM disk."
outcome-why: "On 2026-12-26 such leftovers filled /tmp on the server and nothing cleared them. The transcript is the only place that ties a scratch folder's number to a worktree."
outcome-resolves: "The leftovers go with the ticket instead of piling up. Checked: concurrency (live session, open file, cwd, command line, environment, container), error paths (failed removal keeps the records), input (links, foreign paths, two paths with one encoded or cut name, quoted keys, emoji, long paths, df names with spaces), permissions (own folders only)."
review-summary: "none"
review-gaps: "delta after review 1: nothing removed; searched core, internal and scripts for another reader of df, of Claude Code's transcripts and of its folder names: none, reap.sh and spawn.sh are the only places"
test-verdict: "fail: runs broken off for the hunt's finding; vet, wintrap and core/shipped were green, reap and spawn tests run again after the fix"
hunt-verdict: "fail: fixed scratch numbers in reap_scratch_test.go make two test runs at once fail each other"
round: 5
back-from: testing
back-by: lane
back-count: 1
review-verdict: "accept: all four criteria are met and no blocker was found; two small edges go back once as fix-now. The affected tests are green (Reap, Spawn, Server, wintrap, shipped versions); the whole suite is still to run before the last acceptance"
review-round: 2
review-verdict-gaps: |-
  note: edge: fix-now: reap.sh:689 scratch_of misses the transcripts of a worktree whose path holds a character outside the BMP (Claude Code writes two dashes, enc one) or encodes to more than 200 characters (cut to 200 plus -<hash>): scratch folders stay for good and the records go without a word. Fix: two dashes for a 4-byte character, look also in "${enc:0:200}"-* when longer, and take the folder name from the transcript found; the first-cwd check already guards against a foreign one
  note: edge: fix-now: spawn.sh:564 reads the free space as field 4 of df, so a filesystem name with a space (C:/Users/First Last/..., //nas/My Share) shifts the columns and the used space is taken for the free one: 476 GB free and 878 MB used warns of 878 MB, and a full disk says nothing. Fix: match the three numbers before the percent sign, with a test case beside the others
  note: limit: scratch folders of sessions started in the main checkout, or in a worktree reap.sh does not remove, stay; ~/.cache/jaira-probes is never cleared by jaira, the roles tell each agent to delete its own
  note: elsewhere: reap.sh:452, new ticket: a .jaira/worktree-teardown that removes the worktree itself and then fails, or a worktree removed by hand, leaves a round that guesses the branch as feat/<id>; one named otherwise waits for good. There before this change
review-check: "1. cd ~/projects/.worktrees/jaira-2g0xjt && core/role/builtin/jaira-dispatcher/scripts/reap.sh --dry-run  2. every ticket not merged yet is printed as \"waiting\", and no \"would remove\" line names its folders; nothing is deleted  3. run the same command again once a ticket is merged and done: beside its worktree it prints \"would remove /tmp/claude-<uid>/...\" for that ticket only  4. go test ./core/role -run LittleRoom -v covers the warning about little room, since it needs a full /tmp: every case prints PASS"
stop-after-fix: ""
---

# Die Probe-Ordner der Agenten raeumen sich selbst weg, statt /tmp zu fuellen

## Definition of Done

- [x] Rollen worker, bughunt, tester und lane sagen: am Ende eigene Probe-Repos und Builds loeschen, grosse Proben nicht nach /tmp legen, wenn das eine RAM-Disk ist
  proof: section 'Probes and test builds' in core/role/builtin/jaira-worker, jaira-role-lane and jaira-role-tester SKILL.md, 'Clear away what you tried it with' in jaira-role-bughunt/SKILL.md
- [x] reap.sh raeumt den Arbeitsordner der Worker-Session mit weg, sobald ihr Ticket gemergt ist, und nur den; ein Ordner, den ein lebender Prozess nutzt, bleibt; Test
  proof: scratch_of/scratch_used in jaira-dispatcher/scripts/reap.sh; TestReapRemovesTheScratchFoldersOfTheTicketsSessions, TestReapKeepsTheScratchOfAnUnmergedTicket, TestReapKeepsAScratchFolderInUse, TestReapComesBackToAScratchFolderItCouldNotRemove, TestReapFindsTheScratchFolderOfAnyPath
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
- **2026-12-26 23:08 · Sascha** — critique round 2, read against the diff since f91628ce7: recording the branch in reap.sh rather than in spawn.sh is right, a branch can be renamed or switched after the start and HEAD at removal is the true one; the encoding fix sits in the one place that needs it. No finding.
- **2026-12-26 23:08 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 23:09 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 23:09 · Sascha** — waiting: bug hunt over the committed state (background agent) since 23:09
- **2026-12-26 23:09 · Sascha** — hunt report: no new finding; the 2 notes of the hunt at f91628ce7 (1 change, an edge; 1 pre-existing) hold unchanged for 271da8574, reap.sh:689 and reap.sh:452 | that hunt read the then uncommitted diff; the 7 files committed in 271da8574 have the same blob ids as in that diff, so nothing differs and nothing was read again | not checked: macOS; tests were run on the uncommitted tree with the same content, not repeated on the commit
- **2026-12-26 23:09 · Sascha** — bughunt: done at 271da8574 - 2 findings (1 change, 1 pre-existing), both already noted, 0 new, in 7 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/2G0XJT.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-dispatcher/scripts/server.sh core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-role-bughunt/SKILL.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/reap_scratch_test.go core/shipped/shipped.sha256
- **2026-12-26 23:10 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 23:10 · Sascha** — waiting: review (new agent) since 23:10
- **2026-12-27 00:12 · Sascha** — review: tests at 271da8574, in four parts: new scratch and LittleRoom tests, other TestReap, TestSpawn, TestServer all ok; wintrap, core/shipped, core/release ok. A first run of all in one hit go's 10 minute limit on a loaded machine, no test failed. scratch_of and scratch_used tried read-only on this live worktree: both sessions' four folders found, all reported in use.
- **2026-12-27 00:12 · Sascha** — review: done at 271da8574
- **2026-12-27 00:12 · Sascha** — review: fix-now: (1) note: edge: fix-now: reap.sh:689 scratch_of misses the transcripts of a worktree whose path holds a character outside the BMP (Claude Code writes two dashes, enc one) or encodes to more than 200 characters (cut to 200 plus -<hash>): scratch folders stay for good and the records go without a word. Fix: two dashes for a 4-byte character, look also in "${enc:0:200}"-* when longer, and take the folder name from the transcript found; the first-cwd check already guards against a foreign one (2) note: edge: fix-now: spawn.sh:564 reads the free space as field 4 of df, so a filesystem name with a space (C:/Users/First Last/..., //nas/My Share) shifts the columns and the used space is taken for the free one: 476 GB free and 878 MB used warns of 878 MB, and a full disk says nothing. Fix: match the three numbers before the percent sign, with a test case beside the others
- **2026-12-27 00:12 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 00:13 · Sascha** — worker: stop-after-fix set for the round after review 1: two fix-now edges, under 50 lines, no lock and no parser
- **2026-12-27 00:19 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 00:19 · Sascha** — worker: stop-after-fix cleared again: the fix is over 50 lines with its tests and changes how df's output is read, a parser; the round runs in full, with a hunt over the delta
- **2026-12-27 00:20 · Sascha** — critique (delta 271da8574..45063635f): core/role/builtin/jaira-dispatcher/scripts/reap.sh scratch_of: replacing the function's own arguments (set -- ... ; for f in "${@:2}") only to choose between two globs; enc holds nothing but letters, digits and dashes, so turn it into the pattern itself ("${enc:0:200}-*" when longer) and keep the one loop. The df pattern in spawn.sh and the test tables stand.
- **2026-12-27 00:20 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 00:22 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 00:22 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 00:22 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 00:23 · Sascha** — waiting: bug hunt over the delta and the TestReap/TestSpawn runs (background agent, queue) since 00:23
- **2026-12-27 00:30 · Sascha** — bughunt: change: blocker: core/role/reap_scratch_test.go:72 - class: fixed scratch folder numbers, also at 81, 86, 127, 185, 274, 327, 329, while scratch_used in reap.sh compares only the end of a path (/claude-<uid>/s/<number>) with every process of the machine; so two runs of the tests at once see each other's processes and fail with 'is still in use' though the code is right (a false failed gate, hence blocker; real sessions have numbers of their own, reap.sh itself is not wrong here). Example: another TestReap run was going on this machine, and TestReapRemovesTheScratchFoldersOfTheTicketsSessions failed on 100000000001; in a later run TestReapKeepsAScratchFolderInUse/command_line and /open_file failed on 30000000000x (2 of 3 runs red). A number drawn per run and rig avoids it; ran: bash -c 'sleep 170; :' x /elsewhere/claude-1001/s/100000000001 beside go test ./core/role -run TestReapRemovesTheScratchFolders: fails; blame: f91628ce7
- **2026-12-27 00:30 · Sascha** — hunt report: 1 finding, change, blocker by the gate rule, as a note on 2G0XJT; it is in the tests, none in the shipped scripts | read whole: none; read as a diff since 271da8574: reap.sh, spawn.sh, reap_scratch_test.go, shipped.sha256; the other 7 files have no diff | checked against claude 2.1.358: folder names of 200 and 201 characters and of a letter with a combining accent fit scratch_of | not checked: macOS (BSD sed, df); the whole suite was not run, only the scratch and LittleRoom tests and core/shipped. Not blind: the whole ticket was printed before the role was read
- **2026-12-27 00:30 · Sascha** — bughunt: done at ca6158133 - 1 finding (1 change, 0 pre-existing) in 11 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/2G0XJT.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-dispatcher/scripts/server.sh core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-role-bughunt/SKILL.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/reap_scratch_test.go core/shipped/shipped.sha256
- **2026-12-27 00:31 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 00:35 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
