---
id: 01MAZN7BB5AGJK131NKVH52JTE
title: Der Bughunt uebersieht Code aus geloesten Merge-Konflikten und einen offenen Blocker am Tor
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Was nach der letzten Jagd entstand oder offen blieb, haelt das Tor vor signoff auf."
context: |-
  Vier Raender aus dem Review von ESGK5H, die ersten zwei sind nachgestellt:
  1. core/gitrepo/hunt.go HuntPlan (rev-list --no-merges): Code, der erst beim Loesen eines Merge-Konflikts entstand, gilt als gelesen.
  2. core/gate/gate.go huntAgainstMove: findet die Abschlussjagd einen Blocker und niemand behebt ihn, laesst das Tor nach signoff durch. Nur hunt-verdict und die Rollen halten ihn auf.
  3. hunt.go readHunts: stirbt ein Jaeger zwischen Blocker-Notiz und Schlusszeile, zaehlt der behobene Blocker fuer die naechste saubere Jagd.
  4. hunt.go decisionByAgent: Agenten werden an einer Namensliste erkannt; 'jaira-role-lane' oder 'testing' heben die Grenze auf.
  Dazu aus PX0WQ0: ein Pfad mit Leerzeichen in der Schlusszeile gilt als zwei unbekannte Dateien.
definition-of-done: "Merges des Tickets, deren Datei von beiden Eltern abweicht, zaehlen fuer die Jagd und fuer das Tor; Test"
tags:
  - core
blocked-by: []
related: []
follows: 01MAY9HGH2NHQPDDJY8PESGK5H
commits: []
created-at: 2026-12-29T01:04:21Z
updated-at: 2026-12-30T00:28:11Z
updated-by: Sascha
claimed-by: NVV6MG-449928
claimed-at: 2026-12-29T23:12:16Z
executed-by: sonnet-5-6 medium
outcome-what: "HuntPlan and HuntCoverage count what a merge resolution wrote; the gate refuses an open blocker (open_blocker); a closing line with 0 blockers ignores a dead hunter's note; only teamlead or a person's name lifts the four-reading limit; spaces in file names are escaped in the closing line"
outcome-why: four edges from the ESGK5H review and one from PX0WQ0 let unread code or an open blocker reach signoff
outcome-resolves: what was written after the last hunt or stayed open now stops the move to signoff
review-summary: none
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: none
hunt-verdict: "fail: git log --diff-merges=dense-combined is unknown before git 2.31, the gate would refuse every ticket"
test-verdict: "fail: bughunt blocker core/gitrepo/git.go:411"
---

# Der Bughunt uebersieht Code aus geloesten Merge-Konflikten und einen offenen Blocker am Tor

## Definition of Done

- [x] Merges des Tickets, deren Datei von beiden Eltern abweicht, zaehlen fuer die Jagd und fuer das Tor; Test
  proof: core/gitrepo/hunt_edges_test.go TestHuntSeesMergeResolution
- [x] Ein offener Blocker der letzten Jagd verweigert signoff; Test
  proof: core/gate/bughunt_test.go 'blocker open'; core/gate/gate.go CodeOpenBlocker
- [x] Eine Blocker-Notiz ohne Schlusszeile faerbt die naechste saubere Jagd nicht; Test
  proof: core/gitrepo/hunt_edges_test.go TestReadHunts
- [x] Nur Teamlead oder Person hebt die Grenze auf, ohne Liste von Agentennamen; Test
  proof: core/gitrepo/hunt_edges_test.go TestLiftsLimit
- [x] Pfade mit Leerzeichen ueberstehen die Schlusszeile; Test
  proof: core/gitrepo/hunt_edges_test.go TestHuntFilesWithSpaces
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/H52JTE.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 23:11 · Sascha** — Teamlead 2026-12-29 (Alex away, usage limit short): Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-29 23:14 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 23:14 · Sascha** — decisions (worker 2026-12-29), settled from the code and the DoD: (1) merges count as the DoD says - files differing from every parent, so a clean auto-merge of a file both sides touched counts too (not --remerge-diff). (2) Gate refuses an open blocker only while the hunt still reads ok; an agent's decision at the four-reading limit does not lift it. (3) A closing line saying 0 blockers drops earlier blocker notes, unless a 'secrets hunt:' line with blockers confirms them. (4) The limit is lifted only by a signature starting with 'teamlead' or with a name of a person (board's people list, ticket assignee or creator). (5) A space in a file name is written backslash-space in the closing line.
- **2026-12-29 23:42 · Sascha** — waiting: queued test run (shipped, lane, role, release) since 23:42
- **2026-12-30 00:20 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:20 · Sascha** — critique: core/gitrepo/hunt.go newestHunt: r.persons(t) reads the people ref on every LastHunt call (list, web) - pass it as a func and call it only for a decision the teamlead did not sign
core/gitrepo/hunt.go Hunt.Open: a new JSON field nobody asked for - json:"-"
core/release/notes/H52JTE.md: say that a clean auto-merge of a file both sides touched counts too
- **2026-12-30 00:20 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:21 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:21 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:21 · Sascha** — waiting: bug hunt agent and test run since 00:21
- **2026-12-30 00:26 · Sascha** — bughunt: change: blocker: core/gitrepo/git.go:411 - class: an option newer git only knows, on the path the signoff gate takes; example: "git log --diff-merges=dense-combined" exits 128 "unrecognized argument" on git before 2.31 (Ubuntu 20.04 has 2.25), HuntCoverage returns an error, newestHunt reads it as unknown, so every ticket with a finished hunt is refused with hunt_uncommitted although nothing is uncommitted. "--cc" is the same mode and works there; ran: docker alpine/git:v2.26.2 and v2.24.3 (--diff-merges=dense-combined rc=128, --cc rc=0)
- **2026-12-30 00:26 · Sascha** — bughunt: change: core/gitrepo/hunt.go:101 - class: a blocker note counts only once a closing line follows it (l.found is now set at the closing line, before it was set at the note); example: notes [clean closing line, "bughunt: change: blocker: ..."] (a hunter that died, no next hunt) or [secrets blocker, closing line with 0 blockers, "secrets hunt: done ... 1 of them a blocker"] give open=false found=false, so the gate asks neither for a correction nor for a closing hunt. Needs a hunt at the same HEAD or hunters out of the prescribed order, so not marked blocker; ran: scratch test on readHunts (both cases printed false false)
- **2026-12-30 00:26 · Sascha** — hunt report: 2 findings, both change (1 blocker), notes on H52JTE | read whole: core/gitrepo/hunt.go, internal/cli/hunt.go, hunt_edges_test.go, core/gate/bughunt_test.go, the changed rules and their callers in gate.go and git.go (HuntCoverage, codeOf callers, people.Parse, CommitsForTicket); lane prompt and release note around the changed lines | not checked: race detector and whole suite not run (tests of gitrepo, gate, shipped, release, lane pass); gate.go outside the hunt rules only skimmed; huntplan_test.go and the .gz not read line by line; I saw two commit subjects and the branch name from the session start context, nothing else of the ticket
- **2026-12-30 00:26 · Sascha** — bughunt: done at 01f762a97 - first hunt, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .jaira/lanes/testing.md core/gate/bughunt_test.go core/gate/gate.go core/gitrepo/git.go core/gitrepo/hunt.go core/gitrepo/hunt_edges_test.go core/gitrepo/huntplan_test.go core/lane/builtin/27-testing.md core/release/notes/H52JTE.md core/shipped/lanes/testing.85fc47f4145aa653.md.gz core/shipped/shipped.sha256 internal/cli/hunt.go
- **2026-12-30 00:28 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:28 · Sascha** — worker: second hunter finding (core/gitrepo/hunt.go:101, a blocker note with no closing line after it no longer counts) is no blocker and stays a note for acceptance
