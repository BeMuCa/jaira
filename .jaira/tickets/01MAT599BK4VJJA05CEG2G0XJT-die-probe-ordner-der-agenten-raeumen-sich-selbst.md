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
updated-at: 2026-12-26T22:21:59Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-232934
claimed-at: 2026-12-26T22:01:59Z
executed-by: opus-5-6 medium
outcome-what: "reap.sh deletes the scratch folders (/tmp/claude-<uid>) of the Claude Code sessions started in a merged ticket's worktree, once the worktree is gone; one still in use stays and the next round comes back to it. spawn.sh says 'little room for probes' under 1 GB free. Worker, lane, bughunt and tester roles delete their own probes and keep big ones off a RAM disk."
outcome-why: "On 2026-12-26 such leftovers filled /tmp on the server and nothing cleared them. The transcript is the only place that ties a scratch folder's number to a worktree."
outcome-resolves: "The leftovers go with the ticket instead of piling up. Checked: concurrency (live session, open file, cwd, command line, environment, container), error paths (failed removal keeps the records), input (links, foreign paths, two paths with one encoded name, quoted keys), permissions (own folders only)."
---

# Die Probe-Ordner der Agenten raeumen sich selbst weg, statt /tmp zu fuellen

## Definition of Done

- [x] Rollen worker, bughunt, tester und lane sagen: am Ende eigene Probe-Repos und Builds loeschen, grosse Proben nicht nach /tmp legen, wenn das eine RAM-Disk ist
  proof: section 'Probes and test builds' in core/role/builtin/jaira-worker, jaira-role-lane and jaira-role-tester SKILL.md, 'Clear away what you tried it with' in jaira-role-bughunt/SKILL.md
- [x] reap.sh raeumt den Arbeitsordner der Worker-Session mit weg, sobald ihr Ticket gemergt ist, und nur den; ein Ordner, den ein lebender Prozess nutzt, bleibt; Test
  proof: scratch_of/scratch_used in jaira-dispatcher/scripts/reap.sh; TestReapRemovesTheScratchFoldersOfTheTicketsSessions, TestReapKeepsTheScratchOfAnUnmergedTicket, TestReapKeepsAScratchFolderInUse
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
