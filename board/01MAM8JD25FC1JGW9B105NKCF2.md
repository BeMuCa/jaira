---
id: 01MAM8JD25FC1JGW9B105NKCF2
title: "jaira fetch startet git 1775-mal: 25 Sekunden und die halbe Last eines Servers"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein Hintergrund-Abgleich kostet auf einem Board mit 300 Tickets unter 3 Sekunden und startet eine feste, kleine Zahl von git-Prozessen, egal wie viele Tickets es gibt."
context: |-
  Gemessen am 2026-12-24 mit GIT_TRACE2_EVENT auf dem jaira-Board (293 Ticket-Refs, Last rund 16 auf 4 Kernen, jaira 0.6.16): 'jaira fetch --json' lief 25,3 s, davon 14 s Rechenzeit. Der eigentliche 'git fetch' brauchte 1,1 s.
  1775 git-Prozesse: 665x 'rev-parse --verify --quiet', je 234x 'show refs/jaira/people:people', 'config user.name' und 'config user.email', 46x ls-tree. Also die Identitaet einmal je Ticket statt einmal je Lauf.
  Zum Vergleich: 'jaira list --json' startet 15.
  Folge: jede Session, jeder Cockpit und jaira web starten diesen Abgleich im Hintergrund, oft mehrere zugleich; 37 % der CPU war Systemzeit. Dadurch warteten kleine Testlaeufe ueber 20 Minuten auf Last unter 10, und die Handy-Seite reagierte langsam.
definition-of-done: "Die Identitaet wird je Lauf hoechstens einmal gelesen, Refs in einem Aufruf (for-each-ref oder cat-file --batch) statt je Ticket; Test zaehlt die git-Prozesse: bei 10 und bei 300 Tickets gleich viele, wenn sich nichts geaendert hat"
tags:
  - concurrency
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-24T14:51:33Z
updated-at: 2026-12-24T14:56:24Z
updated-by: Sascha
claimed-by: NVV6MG-1753477
claimed-at: 2026-12-24T14:52:55Z
---

# jaira fetch startet git 1775-mal: 25 Sekunden und die halbe Last eines Servers

## Definition of Done

- [ ] Die Identitaet wird je Lauf hoechstens einmal gelesen, Refs in einem Aufruf (for-each-ref oder cat-file --batch) statt je Ticket; Test zaehlt die git-Prozesse: bei 10 und bei 300 Tickets gleich viele, wenn sich nichts geaendert hat
- [ ] Laeuft fuer ein Repository schon ein Hintergrund-Abgleich, startet kein zweiter, auch nicht aus einem anderen Worktree oder von jaira web; Test
- [ ] Gemessen auf dem jaira-Board vorher und nachher, als Notiz; unter 3 s ohne fremde Last
- [ ] Das Ergebnis bleibt gleich: Ankuenfte, Konflikte und Ausgang wie zuvor, die bestehenden Tests von refsync bleiben unveraendert gruen
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-24 14:52 · Sascha** — teamlead 2026-12-24, rules on this server: on upstream/master, alone; this one is urgent, it loads the server for everybody. Measure with GIT_TRACE2_EVENT=<file> and JAIRA_NO_FETCH=1 JAIRA_NO_SNAPSHOT=1 JAIRA_NO_UPDATE_CHECK=1 'jaira fetch --json'; the N+1 looks like identity per ticket and rev-parse per ref (core/gitref/gitref.go:265, 400, 731, 740). Smallest change that keeps every result the same; no new cache on disk. Push to origin (the fork) after every commit, never to upstream; no pull request. Only tests of what the change touches, small runs through 'heavy --small', heavy ones through 'heavy'; TMPDIR=$HOME/.cache/go-tmp; never a test binary built under another name (XP80GG). Leave jaira-web (7420), jaira-web-preview (7421), ~/.cache/jaira-preview and ~/.jaira alone. Never install into ~/.local/bin.
- **2026-12-24 14:53 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 14:56 · Sascha** — Before (jaira 0.6.16, 294 ticket refs, load 10-13): 16.6 s wall, 7.2 s user + 5.6 s sys, 1785 git processes. Three N+1s, not one: Incoming (rev-parse + show per ticket, identity x3 per assigned ticket), Stranded (rev-parse for each of ~300 filed-away tickets), IncomingMilestones (rev-parse + ls-tree + show per milestone). Decision: single flight is an OS file lock (flock / LockFileEx) in the per-repository state directory, not store.LockFile - that one is broken after 30 s, and a fetch on a loaded machine runs longer. git children do not inherit it, and it goes with the process.
