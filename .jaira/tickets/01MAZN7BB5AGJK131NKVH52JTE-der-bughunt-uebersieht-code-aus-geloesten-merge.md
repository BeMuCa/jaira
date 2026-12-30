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
updated-at: 2026-12-30T00:20:53Z
updated-by: Sascha
claimed-by: NVV6MG-449928
claimed-at: 2026-12-29T23:12:16Z
executed-by: sonnet-5-6 medium
outcome-what: "HuntPlan and HuntCoverage count what a merge resolution wrote; the gate refuses an open blocker (open_blocker); a closing line with 0 blockers ignores a dead hunter's note; only teamlead or a person's name lifts the four-reading limit; spaces in file names are escaped in the closing line"
outcome-why: four edges from the ESGK5H review and one from PX0WQ0 let unread code or an open blocker reach signoff
outcome-resolves: what was written after the last hunt or stayed open now stops the move to signoff
review-summary: |-
  core/gitrepo/hunt.go newestHunt: r.persons(t) reads the people ref on every LastHunt call (list, web) - pass it as a func and call it only for a decision the teamlead did not sign
  core/gitrepo/hunt.go Hunt.Open: a new JSON field nobody asked for - json:"-"
  core/release/notes/H52JTE.md: say that a clean auto-merge of a file both sides touched counts too
round: 2
back-from: critique
back-by: lane
back-count: 1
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
