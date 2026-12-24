---
id: 01MAKPMBPGZG0MQ15F96DPRT1V
title: Alle Teamleads auf einem Rechner teilen sich eine Worker-Grenze und eine Schlange fuer schwere Tests
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Mehrere Teamleads arbeiten auf einem Rechner an verschiedenen Repos, ohne ihn zu ueberlasten und ohne sich Nachrichten ueber Last zu schreiben."
context: |-
  Am 2026-12-24 liefen auf einem Server mit 4 Kernen zwei Teamleads fuer zwei Repos: Last 36, zwei volle Testlaeufe nebeneinander, internal/cli brach nach 20 Minuten ab, Tests scheiterten nur an der Zeit.
  Heute regeln das die Teamleads von Hand: rund zehn Nachrichten, eine selbst gemachte Datei ~/.cache/heavy-tests.lock mit flock und eine abgesprochene Zahl von Workern. Ein Teamlead, der die Absprache nicht kennt, haelt sie nicht ein.
  Entschieden von Alex am 2026-12-24:
  - Ein Teamlead je Projekt bleibt; geteilt wird nur der Rechner. Kein gemeinsamer Teamlead: er liest mehr Kontext je Nachricht und das Cockpit kennt nur ein Repo.
  - jaira regelt die Last selbst, ohne Modell. Kein Dienst und kein Scheduler, nur Dateien und Sperren unter ~/.jaira.
  - Kommt in 0.7.0, wenn es rechtzeitig fertig ist, sonst in das Release danach.
  Was es gibt: server.sh zaehlt offene Worker schon gegen 'max-workers', aber nur fuer Starts von einem anderen Rechner (server.sh, 'no room'); 05CSWX (Berk, signoff, nicht in master) lehnt Starts bei zu wenig Speicher ab; 4N1B66 (signoff) laesst die volle Suite nur einmal vor dem PR laufen.
  Achtung: 05CSWX aendert dieselbe Stelle in spawn.sh und belegt Exit 3 dort und Exit 6 in run-lane.sh; dieselben Codes und Texte weiterfuehren, nicht neue erfinden.
definition-of-done: "Eine Einstellung in ~/.jaira/settings.json begrenzt die offenen Worker des Rechners ueber alle Repos; ist sie erreicht, startet spawn.sh keinen neuen und nennt, wer die Plaetze belegt; ohne die Einstellung bleibt alles wie heute; Test mit zwei Repos"
tags:
  - concurrency
  - cli
blocked-by: []
related:
  - 01M5ZJ4WRN0FRAKQCCB805CSWX
  - 01M5MNX3NGYBHKCQ2YBQ4N1B66
commits: []
created-at: 2026-12-24T09:38:03Z
updated-at: 2026-12-24T10:18:59Z
updated-by: Sascha
claimed-by: NVV6MG-3792223
claimed-at: 2026-12-24T09:38:45Z
outcome-what: "max-workers in ~/.jaira/settings.json limits the tickets with an open agent over all repositories; spawn.sh refuses with exit 3 'no room' (run-lane.sh 6) and names the holders. 'jaira queue run <command>' runs heavy commands one at a time, 'jaira queue [--json]' shows the line. reap.sh closes a worker's tab whose question waited longer than the cache window. Role texts, docs and release note follow. Checked: concurrency (4 starts for the last place, 6 queued commands), error paths (failed start, mute Herdr, kill of waiter and holder), input (bad setting, missing command), permissions (entries 0600)."
outcome-why: Two teamleads overloaded a 4-core server and had to agree on load by message.
outcome-resolves: "Teamleads on one machine share its load through files and locks under ~/.jaira, without messages."
review-summary: none
review-gaps: "Folded the 'nobody ahead' case into queue.Acquire (was checked twice). Left: spawn.sh now has three flock/perl blocks (claim, port offset, worker places); they differ in wait time and message, and folding them would touch two locks this ticket does not change."
---

# Alle Teamleads auf einem Rechner teilen sich eine Worker-Grenze und eine Schlange fuer schwere Tests

## Definition of Done

- [x] Eine Einstellung in ~/.jaira/settings.json begrenzt die offenen Worker des Rechners ueber alle Repos; ist sie erreicht, startet spawn.sh keinen neuen und nennt, wer die Plaetze belegt; ohne die Einstellung bleibt alles wie heute; Test mit zwei Repos
  proof: core/settings/settings.go WorkerLimit; core/role/builtin/jaira-dispatcher/scripts/spawn.sh take_place; TestWorkerLimitCountsAllRepositories, TestWorkerLimitSetting (core/role/workerlimit_test.go)
- [x] Zwei gleichzeitige Starts koennen nicht beide den letzten Platz nehmen; ein beendeter oder abgestuerzter Worker gibt seinen Platz frei; Test
  proof: TestWorkerLimitLastPlaceGoesToOne (4 starts at once, one tab), TestWorkerLimitCountsAllRepositories (claude gone / tab closed), TestWorkerLimitFailedStartHoldsNoPlace
- [x] Ein Befehl fuehrt ein schweres Kommando in der gemeinsamen Schlange aus: eins zur Zeit ueber alle Repos, mit niedriger Prioritaet, Ausgabe und Exit-Code des Kommandos unveraendert; Test
  proof: core/queue/queue.go Acquire, internal/cli/queue.go runQueued; TestQueueRunsOneAtATimeOverAllRepositories, TestQueueRunIsTransparent, TestQueueRunsAtLowPriority
- [x] Stirbt der Halter oder wird er abgebrochen, ist die Schlange frei, ohne dass jemand aufraeumt; Test
  proof: TestQueueShowsTheLineAndForgetsTheDead (kill of a waiting and of the running one)
- [x] Man sieht, wer die Schlange haelt, seit wann und wer wartet, mit Ticket und Repo, auch als --json; Test
  proof: internal/cli/queue.go newQueueCmd; TestQueueShowsTheLineAndForgetsTheDead (--json and text)
- [ ] Laeuft auf Linux, macOS und Windows, ohne dass flock installiert sein muss; Test
- [x] Die Skills fuer Teamlead, Worker, Tester und PR sagen, welche Laeufe in die Schlange gehoeren und was bei 'kein Platz' zu tun ist; Prompts bleiben kurz
  proof: SKILL.md of jaira-teamlead ('When this machine is full'), jaira-worker ('Heavy runs go through the queue', exit 6/3), jaira-role-tester, jaira-role-pr step 3, jaira-dispatcher exit 6
- [x] docs/COMMANDS.md, README und core/release/notes/<ID>.md
  proof: docs/COMMANDS.md rows 'jaira queue', 'jaira queue run', 'jaira roles list'; README.md; core/release/notes/DPRT1V.md; TestEveryCommandIsDocumented
- [x] Ein Lane-Agent eines Tickets, dessen Worker schon einen Platz hat, wird nie abgelehnt (sonst warten alle Worker am Limit ewig auf ihren Review-Agenten); Test
  proof: spawn.sh take_place (holds, own_lane); TestWorkerLimitCountsAllRepositories 'a lane of a ticket with a place'
- [x] Ein 'jaira queue run' innerhalb eines anderen laeuft direkt durch statt sich selbst zu blockieren; Test
  proof: internal/cli/queue.go insideQueue; TestQueueRunIsTransparent 'inside a run'
- [x] Der Tab eines Workers, dessen Ticket laenger als das Cache-Fenster auf eine Antwort wartet (question gesetzt), wird geschlossen, sobald Branch und Bericht gesichert sind, und gibt seinen Platz frei; die naechste Runde startet einen neuen; done und signoff bleiben wie in close-tab.sh/reap.sh; Test (Entscheidung Alex 2026-12-24)
  proof: close-tab.sh (asked=), reap.sh; TestReapClosesAWorkerWaitingForAnAnswer, TestReapClosesAParkedTabOnceItsCacheIsCold 'open question'/'done with an open question' (core/role/closetab_test.go)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-24 09:38 · Sascha** — teamlead 2026-12-24, rules on this server: branch from master, not stacked. Push to origin (the fork) after every commit, never to upstream; no pull request. Do not touch core/web, internal/cli/web* or the cockpit's phone code: the release-0-7-0 stack works there. Only tests of what the change touches (nice -n 10 go test -p 2, TMPDIR=$HOME/.cache/go-tmp), no full suite; until this ticket is live the hand-made lock ~/.cache/heavy-tests.lock stays in use. Test with a JAIRA_HOME of your own and never install into ~/.local/bin: other teams run that binary and the installed skills. Never stop sessions or processes you did not start.
- **2026-12-24 09:38 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 09:39 · Sascha** — teamlead 2026-12-24: heavy runs on this server go through 'heavy <command>' (~/.local/bin/heavy) instead of a hand-written flock: same lock, low priority, output and exit code unchanged. 'heavy --status' shows who runs and waits. Affected tests need no heavy.
- **2026-12-24 09:39 · Sascha** — teamlead 2026-12-24: ~/.local/bin/heavy is the hand-made stopgap for this ticket (Alex asked for one until the release): read it for what was needed in practice, replace it, do not copy it. Its limits: Linux only, workers counted by tab name, a kill -9 on it frees the lock while its command still runs.
- **2026-12-24 09:39 · Sascha** — from practice (second teamlead, 2026-12-24): a stopped run must end its whole process group, or grandchildren of 'task test' go on after the queue is free; and a tab whose ticket is done still holds a worker slot until somebody closes it - count the ticket's lane, not only the tab.
- **2026-12-24 09:42 · Sascha** — decisions before the code (worker, none open for the person):
1) Setting: top-level "max-workers" in ~/.jaira/settings.json. Missing = no limit. Not a whole number >= 1 = spawn.sh stops with exit 2, never silently "no limit".
2) A place belongs to a ticket, not to a tab: dispatcher/worker plus the lane agents of the same ticket hold one place together. Otherwise N workers at the limit would all wait for a place for their review agent and nobody would ever finish. explain, discuss and pr never need a place (chats for a person, cockpit's Accept).
3) Places are files in ~/.jaira/workers, taken under a lock. Whether one is still open is asked of Herdr only when the limit looks reached: tab gone or no agent in it = free. Herdr not answering = still taken (a refused start is the smaller mistake than an overloaded machine).
4) Refusal: exit 3 from spawn.sh, 6 from run-lane.sh, --force starts anyway, any other failure 1: exactly what 05CSWX (code not on any remote here) describes. Text starts with "no room:" like server.sh.
5) Queue: 'jaira queue run [--ticket ID] -- <command>' and 'jaira queue [--json]'. Kernel locks in Go (flock / LockFileEx), so death frees it, no flock binary. A queue run inside a queue run goes straight through, else 'jaira queue run task test' deadlocks when the task queues too.
6) spawn.sh keeps its lock pattern flock -> perl -> say so: Git Bash and macOS ship perl.
known limit: kill -9 on jaira alone leaves the command running without the queue.
- **2026-12-24 09:55 · Sascha** — waiting: tests of core/role, core/settings, core/queue and scripts/shipped-history.sh --write (own background runs) since 09:55
- **2026-12-24 10:16 · Sascha** — DoD 11, decisions: reap.sh starts the window itself when it first sees the question (asked= in the pane record), so nothing hangs on the worker parking. 'Branch safe' means committed: the worktree and the branch stay when a tab closes, so no push is demanded - the same rule as for signoff. Practice notes taken in: a stopped queue run ends its process group (Unix, kill -9 included, through a guard process) or its job object (Windows); a done or filed ticket holds no place even with its tab open. This replaces the 'known limit' of the first note. DoD 6 stays open: only Linux ran here; macOS and Windows compile (go vet) and run in the CI of the pull request.
- **2026-12-24 10:17 · Sascha** — critique: nothing to send back. Let stand: worker places live in bash (spawn.sh) and the queue in Go - a place outlives the process that takes it and only Herdr knows whether it is still used, the queue belongs to a living process, so one mechanism for both would fit neither; the third flock/perl block in spawn.sh follows the two already there. Known limit: at a terminal (stdin is a tty) a SIGTERM to 'queue run' reaches the command itself, not its whole tree; Ctrl-C reaches all.
- **2026-12-24 10:18 · Sascha** — waiting: core/role package run and the bug hunter (background agent) since 10:18
