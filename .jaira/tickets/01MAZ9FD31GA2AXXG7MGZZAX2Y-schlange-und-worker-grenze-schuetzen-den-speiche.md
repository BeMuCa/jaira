---
id: 01MAZ9FD31GA2AXXG7MGZZAX2Y
title: "Schlange und Worker-Grenze schuetzen den Speicher nicht: am 2026-12-28 hat Linux Sessions beendet"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine volle Maschine macht langsamer, beendet aber keine Session."
context: |-
  Am 2026-12-28 um 21:26 UTC beendete der OOM-Killer von Linux mehrere Prozesse auf einem Rechner mit 16 GB und ohne Swap, darunter den Teamlead und den Worker von MRBFRQ. Gemessene Spitze der gemeinsamen Herdr-Unit: 15,1 GB.
  Was zusammenkam: mehrere Go-Testlaeufe, ein Seitenbau, 8 Worker zu je rund 250 MB, 3,3 GB in /tmp (tmpfs, also Arbeitsspeicher).
  Luecken: die Schlange zaehlt nur, was durch sie laeuft; der Teamlead startete Tests und Builds direkt daran vorbei. Geprueft wird der freie Speicher nur beim Start, nicht danach. Alle Tabs haengen in einer Unit, und Claude-Sessions sind fuer den Kernel nicht wertvoller als ein Test.
definition-of-done: "Was jaira queue startet, bekommt einen hoeheren oom_score_adj als die Sessions: im Notfall stirbt ein Test, nie ein Agent; Test unter Linux"
tags:
  - core
blocked-by: []
related:
  - 01MAY9FFTE3N2BF49QGX5KQQRJ
  - 01MAY96P52Z13MG9ZBH18TC0RA
commits: []
created-at: 2026-12-28T21:39:02Z
updated-at: 2026-12-29T01:44:55Z
updated-by: Sascha
claimed-by: NVV6MG-883559
claimed-at: 2026-12-28T23:57:02Z
outcome-what: "jaira queue run starts its command at oom_score_adj 900 and, where systemd can, with a memory limit (half of the machine, --memory for more) that ends the whole run with 137 and a line saying why. Below an eighth of free memory no run and no agent starts. jaira queue shows tmpfs, swap, the biggest container process and warnings. The cockpit tells the teamlead within two minutes of a worker that ended, and whether memory ran out. The roles send every test, build and npm run through the queue and ask for a limit on docker run."
outcome-why: "On 2026-12-28 Linux ended the teamlead and workers, because sessions had a higher oom score than the tests and containers that filled the memory, nothing held a run's memory, and nobody was told."
outcome-resolves: "DoD 1-3 by core/queue and spawn.sh with their tests, 4 and 8 by the role texts and 'jaira queue', 5 by its warning lines, 6 by wakeForDied in the cockpit, 7 by docs/COMMANDS.md and the release note."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "removed: the limit was worked out twice per run, systemd-run looked up twice; left: ReadMemory reads /proc/meminfo a second time for the swap, the line's own reading (Machine) is polled twice a second and needs none of it"
---

# Schlange und Worker-Grenze schuetzen den Speicher nicht: am 2026-12-28 hat Linux Sessions beendet

## Definition of Done

- [x] Was jaira queue startet, bekommt einen hoeheren oom_score_adj als die Sessions: im Notfall stirbt ein Test, nie ein Agent; Test unter Linux
  proof: TestQueueRunsDieBeforeSessions (internal/cli/queue_test.go), core/queue/limit_linux.go firstToDie: 900 against 200 of a session
- [x] Ein Lauf hat eine Speichergrenze (systemd-run --user --scope -p MemoryMax, wo es das gibt) und wird mit klarer Meldung beendet statt die Maschine; Test
  proof: TestQueueEndsARunOverItsLimit (internal/cli/queue_test.go), TestTheLimitOfARun, TestWhichMemoryRanOut (core/queue)
- [x] Unter einer Grenze an freiem Speicher startet nichts Neues, auch kein kleiner Lauf nach Wartezeit und kein Worker; Test
  proof: TestAdmit 'under the floor ...' (core/queue/queue_test.go), TestNoAgentStartsWithoutMemory (core/role/workerlimit_test.go)
- [x] Tests, Builds und npm-Laeufe, die Teamlead, Worker und ihre Unteragenten starten, gehen durch die Schlange; die Rollen sagen das ohne Ausnahme
  proof: SKILL.md of jaira-worker, jaira-teamlead, jaira-role-lane, -tester, -bughunt, -pr, -acceptance: every test, build and npm run through 'jaira queue run'
- [x] jaira queue zeigt freien Speicher, tmpfs-Belegung und ob Swap fehlt, und warnt
  proof: TestWarnings (core/queue/queue_test.go), core/queue/memory.go Warnings, 'memory' and 'warning' lines in internal/cli/queue.go
- [x] Wird ein Worker beendet, meldet jaira es dem Teamlead binnen 5 Minuten mit dem Grund (OOM); Test
  proof: board.test.ts 'a worker Linux ended for lack of memory is told of within two minutes, with the reason, once' and 'a teamlead ended along with its worker learns of it when it starts again'; wakeForDied in hooks/register.tsx, once a minute
- [x] docs/COMMANDS.md, core/release/notes/<ID>.md
  proof: docs/COMMANDS.md rows 'jaira queue' and 'jaira queue run', core/release/notes/ZZAX2Y.md
- [x] Auch was in Containern an der Schlange vorbei laeuft, ist erfasst: die Rollen verlangen fuer docker run eine Speichergrenze, und jaira queue nennt den groessten Container-Prozess
  proof: TestTheBiggestContainerProcess (core/queue/memory_linux_test.go); docker run --memory in the roles of DoD 4

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 21:41 · Sascha** — Aus dem Kernel-Log (teamlead 2026-12-28): 133 Prozesse mit 10,8 GB, davon drei node-Prozesse in einem Container zu je 2,5 GB und 12 claude mit zusammen 1,9 GB; dazu 3,3 GB tmpfs. Beendet wurden trotzdem vier claude-Prozesse zu je 160 bis 290 MB: sie haben oom_score_adj 200, die Container 0. Der Kernel nahm also die Sessions zuerst, nicht den Verursacher. Punkt 1 der DoD muss daher auch Container erfassen, die an der Schlange vorbei laufen (docker --memory, --oom-score-adj).
- **2026-12-28 23:41 · Sascha** — Seit 2026-12-28 abends hat der Rechner 8 GB Swap (vom Teamlead eines anderen Projekts mit Zustimmung von Alex eingerichtet). Frage nach dem Swap ist damit erledigt.
- **2026-12-28 23:57 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 00:00 · Sascha** — decisions (worker, no planning lane on this ticket): (1) oom_score_adj 900 for the run, set on jaira itself just before the start and put back, so no child is born without it. (2) limit per run = half of the machine's memory, --memory <MB> for a run that needs more; a kind measured above that keeps 1.25x its measure, at most 4/5; no swap for the run; the whole run ends (OOMPolicy=kill, without it on systemd before 253). Only where systemd-run --user --scope works; elsewhere no limit, and 'jaira queue' says so. (3) floor = 1/8 of the memory (2 GB of 16): nothing starts below it, not even out of patience, no setting for it; spawn.sh refuses with exit 3 like at max-workers, --force overrides. (6) the cockpit looks every minute, keeps who was alive in the store all sessions share, so a teamlead killed along with the worker still learns of it; reason from oom_kill in /proc/vmstat, because this user may not read the kernel log.
- **2026-12-29 00:00 · Sascha** — decision: 5KQQRJ told the roles to run a single quick test directly; this ticket says tests go through the queue without exception. So a quick test now goes through as a small run (no --as, starts at once); only formatters and linters of one file stay outside.
- **2026-12-29 00:10 · Sascha** — in-progress: code, roles, docs, note and tests are written, nothing committed yet; Go tests, the plugin test and the rebuild of core/web/ui/dist (built from the cockpit hooks) wait in 'heavy'. Found out: OOMPolicy=kill makes systemd end the whole run and Result=oom-kill stays readable after the end, so jaira can say why; without it only one process dies and the run may report success.
- **2026-12-29 00:10 · Sascha** — waiting: Go tests, plugin test, web build (heavy) since 00:10
- **2026-12-29 00:25 · Sascha** — waiting: cockpit tests in six parts, queue tests, web build (all in 'heavy' behind another project's 12 min run) since 00:25. Found out: board.test.ts as one file goes over the test runner's 600 s on this loaded machine, on master too, and single tests with 28+ minutes of clock time over their 5 s; so it is run here as six files.
- **2026-12-29 01:31 · Sascha** — in-progress done. Checked: Go tests of core/queue, core/shipped, internal/wintrap green, and of core/role and internal/cli those that touch this change; the cockpit's tests green, 49 of 926 only when run again apart, because they go over their 5 s on this loaded machine (load 10-18 on 4 cores; the standstill test does so on master too). Known limits: no reason for sessions without Herdr (claude --bg) and none on macOS; without lingering, systemd ends a limited run when the person logs out.
- **2026-12-29 01:31 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 01:31 · Sascha** — critique: nothing sent back. Let stand: each run asks systemd once with a trial scope (about 40 ms) whether a limit holds, because only the control group itself shows it; the docker paragraph stands in four roles, as the probes paragraph does, since each role is installed and read alone; 'jaira worker listen' already takes exit 3 of spawn.sh as 'waits for room'.
- **2026-12-29 01:31 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 01:41 · Sascha** — waiting: queue tests of internal/cli after the optimize edits (heavy) since 01:41
- **2026-12-29 01:44 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
